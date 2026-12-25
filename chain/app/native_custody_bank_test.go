package app

import (
	"context"
	"encoding/hex"
	"strings"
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
