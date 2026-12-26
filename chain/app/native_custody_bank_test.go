package app

import (
	"context"
	"encoding/hex"
	"strings"
	"sort"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Local committed SDK root, never a remote trust anchor. Compare the
// keeper scan with a separate ABCI proof for each positive account.
func provenFixtureInventory(t *testing.T, a *App, ctx sdk.Context, genesis string) (monetary.NativeCheckpointIdentity, monetary.EVMNativeSnapshot, money.NativeBankEvidence) {
	t.Helper()
	commit := a.LastCommitID()
	require.Equal(t, ctx.BlockHeight(), commit.Version)
	id := monetary.NativeCheckpointIdentity{
		ChainID: ctx.ChainID(), GenesisHash: genesis, StateHeight: commit.Version,
		AppHash: hex.EncodeToString(commit.Hash),
	}
	read := func(key []byte) money.MonetaryStateValue {
		t.Helper()
		r, err := a.Query(context.Background(), &abci.RequestQuery{
			Path: "/store/" + banktypes.StoreKey + "/key", Data: key, Height: commit.Version, Prove: true,
		})
		require.NoError(t, err)
		require.Zero(t, r.Code, r.Log)
		require.Equal(t, commit.Version, r.Height)
		return money.MonetaryStateValue{Key: r.Key, Value: r.Value, Proof: r.ProofOps}
	}
	_, supplyKey, _, err := money.NativeMonetaryProofKeys()
	require.NoError(t, err)
	evidence := money.NativeBankEvidence{Identity: id, Supply: read(supplyKey), Accounts: map[string]money.MonetaryStateValue{}}
	scan := monetary.EVMNativeSnapshot{Supply: a.BankKeeper.GetSupply(ctx, lock.NativeDenom).Amount.String(), Balances: map[string]string{}}
	a.BankKeeper.IterateAllBalances(ctx, func(addr sdk.AccAddress, coin sdk.Coin) bool {
		if coin.Denom == lock.NativeDenom && coin.Amount.IsPositive() {
			scan.Balances[hex.EncodeToString(addr)] = coin.Amount.String()
		}
		return false
	})
	for addr := range scan.Balances {
		key, err := money.NativeCustodyBankKey(addr)
		require.NoError(t, err)
		evidence.Accounts[addr] = read(key)
	}
	bank, err := money.VerifyNativeCustodyBank(id, evidence)
	require.NoError(t, err)
	require.Equal(t, scan, bank)
	// Exercise the streaming verifier with real SDK memberships, one row
	// per page to force cross-page checks even on small fixtures.
	var addresses []string
	for address := range evidence.Accounts { addresses = append(addresses, address) }
	sort.Strings(addresses)
	pages := make([]money.NativeBankProofPage, 0, len(addresses))
	for i, address := range addresses {
		pages = append(pages, money.NativeBankProofPage{Identity:id, Offset:uint64(i), Final:i==len(addresses)-1,
			Accounts:[]money.NativeBankProofAccount{{Address:address, Row:evidence.Accounts[address]}}})
	}
	verifyPages := func(input []money.NativeBankProofPage) (monetary.EVMNativeSnapshot,error) {
		cursor:=0
		return money.VerifyNativeCustodyBankPages(id,evidence.Supply,func()(money.NativeBankProofPage,error){
			if cursor>=len(input){return money.NativeBankProofPage{},fmt.Errorf("missing page")}
			p:=input[cursor];cursor++;return p,nil
		})
	}
	paged,err:=verifyPages(pages);require.NoError(t,err);require.Equal(t,bank,paged)
	require.GreaterOrEqual(t,len(pages),2)
	for _,mutate:=range []func([]money.NativeBankProofPage){
		func(p []money.NativeBankProofPage){p[0].Final=true},
		func(p []money.NativeBankProofPage){p[1].Offset++},
		func(p []money.NativeBankProofPage){p[1].Identity.StateHeight++},
		func(p []money.NativeBankProofPage){p[1].Accounts=p[0].Accounts},
		func(p []money.NativeBankProofPage){p[0].Accounts=nil},
		func(p []money.NativeBankProofPage){p[0].Accounts=make([]money.NativeBankProofAccount,money.NativeBankProofPageLimit+1)},
		func(p []money.NativeBankProofPage){p[len(p)-1].Final=false},
	}{
		bad:=append([]money.NativeBankProofPage(nil),pages...);mutate(bad)
		result,e:=verifyPages(bad);require.Error(t,e);require.Empty(t,result)
	}

	reject := func(expected monetary.NativeCheckpointIdentity, bad money.NativeBankEvidence) {
		t.Helper()
		partial, err := money.VerifyNativeCustodyBank(expected, bad)
		require.Error(t, err)
		require.Empty(t, partial)
	}
	stale := id
	stale.StateHeight++
	reject(stale, evidence)
	bad := evidence
	bad.Identity.AppHash = strings.Repeat("a", 64)
	reject(bad.Identity, bad)
	bad = evidence
	bad.Supply.Value = []byte("1")
	reject(id, bad)
	require.GreaterOrEqual(t, len(evidence.Accounts), 2)
	for addr, row := range evidence.Accounts {
		delete(evidence.Accounts, addr)
		reject(id, evidence)
		evidence.Accounts[addr] = evidence.Supply
		reject(id, evidence)
		evidence.Accounts[addr] = row
		break
	}
	return id, bank, evidence
}

// Reopen three adjacent, committed SDK transitions. The middle block
// rejected a signed replay. Neither its nonce nor its failed payment
// may create an additional native movement in the diagnostic journal.
func replayFundingSegments(t *testing.T, points []monetary.NativeCheckpointReview, results []*abci.ExecTxResult, plans [][]monetary.EVMNativeTransfer) {
	t.Helper()
	require.Len(t, points, 4)
	require.Len(t, results, 3)
	require.Len(t, plans, 3)
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	pin := func(p monetary.NativeCheckpointReview) string {
		v, err := monetary.NativeCheckpointPin(p)
		require.NoError(t, err)
		return v
	}
	var anchors []monetary.NativeSegmentAnchor
	for i, result := range results {
		start, end := points[i], points[i+1]
		require.NoError(t, money.ReviewNativeSendEvents(result, plans[i]))
		initial := pin(start)
		head := initial
		j := monetary.NativeInvariantJournal{Initial: start}
		if len(plans[i]) != 0 {
			observed := map[string]string{}
			for _, move := range plans[i] {
				for _, addr := range []string{move.From, move.To} {
					v, ok := end.State.Bank.Balances[addr]
					if !ok {
						v = "0"
					}
					observed[addr] = v
				}
			}
			entry := monetary.NativeInvariantEntry{Sequence: 1, Previous: initial, Supply: end.State.Bank.Supply, Transfers: plans[i], Observed: observed}
			var err error
			head, err = monetary.NativeInvariantEntryPin(entry)
			require.NoError(t, err)
			j.Entries = []monetary.NativeInvariantEntry{entry}
		}
		path := filepath.Join(dir, fmt.Sprintf("height-%d.json", end.BankIdentity.StateHeight))
		require.NoError(t, monetary.SaveNativeInvariantJournal(path, j, start.BankIdentity, initial, head, end.State.Bank, end.State.Claims))
		anchors = append(anchors, monetary.NativeSegmentAnchor{Path: path, Start: start.BankIdentity, End: end.BankIdentity, StartPin: initial, Head: head, EndPin: pin(end)})
	}
	idx, err := monetary.RecoverNativeInvariantSegments(anchors, points[1:], pin(points[0]), pin(points[3]))
	require.NoError(t, err)
	require.NoError(t, idx.Reconcile(points[3].State.Bank, points[3].State.Claims))
	require.Error(t, money.ReviewNativeSendEvents(results[0], nil))
	require.Error(t, money.ReviewNativeSendEvents(results[1], plans[0]))
	require.Error(t, money.ReviewNativeSendEvents(results[2], plans[0]))
	duplicate := *results[0]
	duplicate.Events = append(append([]abci.Event(nil), duplicate.Events...), duplicate.Events...)
	require.Error(t, money.ReviewNativeSendEvents(&duplicate, plans[0]))
	// Net zero would satisfy a balance-only comparison. Extra events must fail.
	roundTrip := append([]monetary.EVMNativeTransfer{}, plans[0]...)
	m := plans[0][0]
	roundTrip = append(roundTrip, m, monetary.EVMNativeTransfer{From: m.To, To: m.From, Amount: m.Amount})
	require.NoError(t, monetary.ReviewEVMNativeConservation(points[0].State.Bank, points[1].State.Bank, roundTrip))
	require.Error(t, money.ReviewNativeSendEvents(results[0], roundTrip))
	t.Log("Committed Creator transfers, rejected replay and ordinary payment reconciled after journal reopen")
}
