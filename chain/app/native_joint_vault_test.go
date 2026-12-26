//go:build rarity_service

package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const vaultReviewStore = "vault-deposit-review"

type jointVaultFixture struct {
	key *storetypes.KVStoreKey
	account, depositor sdk.AccAddress
	deposit monetary.NativeCustodyClaim
	opening string
	returns []monetary.NativeVaultWithdrawal
}

func newJointVaultFixture() jointVaultFixture {
	account := nativeFixtureAddress("joint-vault-principal")
	depositor := nativeFixtureAddress("joint-vault-depositor")
	owner := hex.EncodeToString(depositor)
	return jointVaultFixture{
		account: account, depositor: depositor,
		deposit: monetary.NativeCustodyClaim{ID: "vault/joint", Module: "vault", Owner: owner, Custody: hex.EncodeToString(account), Units: "11"},
		opening: strings.Repeat("a", 64),
		returns: []monetary.NativeVaultWithdrawal{
			{Pin: strings.Repeat("b", 64), Recipient: owner, Units: "4"},
			{Pin: strings.Repeat("c", 64), Recipient: owner, Units: "7"},
		},
	}
}

type jointVaultJournal = money.NativeDepositJournal

func (v jointVaultFixture) journal(count int) ([]byte, error) {
	return json.Marshal(jointVaultJournal{Deposit: v.deposit, Opening: v.opening, Withdrawals: v.returns[:count]})
}

// A private SDK cache owns both movements and journal writes. The initial
// deposit is funded with existing test coins. No public payout handler.
func (v jointVaultFixture) stage(t *testing.T, a *App, ctx sdk.Context, payer sdk.AccAddress, count int, publish bool) {
	t.Helper()
	cache, commit := ctx.CacheContext()
	key := []byte("journal")
	store := cache.KVStore(v.key)
	send := func(from, to sdk.AccAddress, units int64) {
		require.NoError(t, a.BankKeeper.SendCoins(cache, from, to, sdk.NewCoins(sdk.NewCoin("uinpi", sdkmath.NewInt(units)))))
	}
	balance := func(c sdk.Context, addr sdk.AccAddress) string {
		return a.BankKeeper.GetBalance(c, addr, "uinpi").Amount.String()
	}
	if count == 0 {
		require.False(t, store.Has(key))
		send(payer, v.depositor, 11)
		send(v.depositor, v.account, 11)
	} else {
		prior, err := v.journal(count-1)
		require.NoError(t, err)
		require.Equal(t, prior, store.Get(key))
		n, ok := sdkmath.NewIntFromString(v.returns[count-1].Units)
		require.True(t, ok)
		send(v.account, v.depositor, n.Int64())
	}
	_, err := monetary.ReplayNativeVaultDeposit(v.deposit, v.opening, balance(cache, v.account), v.returns[:count])
	require.NoError(t, err)
	raw, err := v.journal(count)
	require.NoError(t, err)
	store.Set(key, raw)
	if publish {
		commit()
		return
	}
	require.Equal(t, "0", balance(cache, v.account))
	require.Equal(t, "11", balance(cache, v.depositor))
	require.Equal(t, "7", balance(ctx, v.account))
	require.Equal(t, "4", balance(ctx, v.depositor))
	prior, err := v.journal(1)
	require.NoError(t, err)
	require.Equal(t, prior, ctx.KVStore(v.key).Get(key))
}

// Read each owning journal independently of the reported claim lists.
// Host input is the complete proven bank inventory for this exact root.
type jointJournalReader struct {
	id monetary.NativeCheckpointIdentity
	bank monetary.EVMNativeSnapshot
	key *storetypes.KVStoreKey
	row money.MonetaryStateValue
	creator *creatorClaimFixture
	vault *jointVaultFixture
}

func (r jointJournalReader) ReviewNativeOwningSource(ctx sdk.Context, id monetary.NativeCheckpointIdentity) (monetary.NativeCustodySource, error) {
	var empty monetary.NativeCustodySource
	if r.id != id || ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight ||
		r.key == nil || (r.creator == nil) == (r.vault == nil) {
		return empty, fmt.Errorf("joint journal scope")
	}
	root, err := hex.DecodeString(id.AppHash)
	if err != nil {
		return empty, err
	}
	key := []byte("journal")
	if err := money.VerifyReviewMembership(root, r.key.Name(), key, r.row); err != nil {
		return empty, err
	}
	if !bytes.Equal(ctx.KVStore(r.key).Get(key), r.row.Value) {
		return empty, fmt.Errorf("joint journal differs from committed store")
	}
	balance := func(addr string) string {
		if n := r.bank.Balances[addr]; n != "" {
			return n
		}
		return "0"
	}
	source := monetary.NativeCustodySource{Identity: id}
	switch {
	case r.creator != nil && r.key.Name() == creatorReviewStore:
		var events []monetary.CreatorClaimEvent
		if err := json.Unmarshal(r.row.Value, &events); err != nil {
			return empty, err
		}
		account := hex.EncodeToString(r.creator.custody)
		source.Module = "creator"
		source.Claims, err = monetary.ReplayCreatorClaims(account, "20", balance(account), events)
	case r.vault != nil && r.key.Name() == vaultReviewStore:
		var events jointVaultJournal
		if err := json.Unmarshal(r.row.Value, &events); err != nil {
			return empty, err
		}
		v := r.vault
		if events.Deposit != v.deposit || events.Opening != v.opening {
			return empty, fmt.Errorf("vault opening mismatch")
		}
		source.Module = "vault"
		source.Claims, err = monetary.ReplayNativeVaultDeposit(v.deposit, v.opening, balance(v.deposit.Custody), events.Withdrawals)
	default:
		return empty, fmt.Errorf("wrong owning store")
	}
	if err != nil {
		return empty, err
	}
	return source, nil
}

func (v jointVaultFixture) check(t *testing.T, a *App, ctx sdk.Context, k money.Keeper, citizen money.CitizenEconomicReview,
	id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot, four []monetary.NativeCustodySource,
	point monetary.NativeCheckpointReview, pin4 string, creator creatorClaimFixture, liquidity money.NativeHybridOwningReader) string {
	t.Helper()
	read := func(key *storetypes.KVStoreKey) jointJournalReader {
		q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+key.Name()+"/key", Height: id.StateHeight, Data: []byte("journal"), Prove: true})
		require.NoError(t, err)
		require.Zero(t, q.Code, q.Log)
		require.Equal(t, id.StateHeight, q.Height)
		return jointJournalReader{id: id, bank: bank, key: key, row: money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}}
	}
	cr, vr := read(creator.key), read(v.key)
	cr.creator, vr.vault = &creator, &v
	owners := money.AdditionalNativeOwningSources{Creator: cr, Vault: vr, Liquidity: liquidity}
	index := int(id.StateHeight - 112)
	expected, err := v.journal([]int{0, 1, 1, 2}[index])
	require.NoError(t, err)
	require.Equal(t, expected, vr.row.Value)
	paid := bank.Balances[v.deposit.Owner]
	if paid == "" {
		paid = "0"
	}
	require.Equal(t, []string{"0", "4", "4", "11"}[index], paid)
	claim := v.deposit
	claim.Units = []string{"11", "7", "7", "0"}[index]
	five := append([]monetary.NativeCustodySource(nil), four...)
	if claim.Units != "0" {
		five[3].Claims = []monetary.NativeCustodyClaim{claim}
	}
	modules := []string{"citizen", "rarity", "creator", "vault", "liquidity"}
	pinFor := func(sources []monetary.NativeCustodySource) string {
		rows, err := monetary.ComposeNativeCustodyReview(bank, id, modules, sources)
		require.NoError(t, err)
		snapshot := point
		snapshot.State.Claims = rows
		pin, err := monetary.NativeCheckpointPin(snapshot)
		require.NoError(t, err)
		return pin
	}
	check := func(sources []monetary.NativeCustodySource, pin string, readers money.AdditionalNativeOwningSources) (monetary.NativeCheckpointReview, error) {
		return k.ReviewAllNativeOwningCustody(ctx, citizen, id, bank, sources, point.State.ModuleStateHash, pin, readers)
	}
	pin := pinFor(five)
	verified, err := check(five, pin, owners)
	require.NoError(t, err)
	require.NoError(t, monetary.VerifyNativeCheckpoint(verified, id, pin))
	// Cross-check the regular keeper against the independent fixture readers.
	bindings := money.NativeCustodyBindings{
		CreatorStore: creator.key, VaultStore: v.key,
		CreatorCustody: hex.EncodeToString(creator.custody), CreatorFunding: "20",
		Deposit: v.deposit, Opening: v.opening,
	}
	evidence := money.NativeJournalEvidence{Creator: cr.row, Vault: vr.row, Liquidity: liquidity}
	regular, err := k.ReviewNativeJournalCustody(ctx, citizen, id, five, pin, bindings, evidence)
	require.NoError(t, err)
	require.Equal(t, verified, regular)
	// The host must collect all proofs again without accepting the test's
	// bank map, keeper instance, journal rows or liquidity proof.
	profile := NativeCustodyProfile{Citizen: citizen, Bindings: bindings, Policy: liquidity.Policy,
		PolicyPin: liquidity.PolicyPin, Accounts: liquidity.Accounts, Ordinal: liquidity.Ordinal}
	header := cmtproto.Header{Height: ctx.BlockHeight(), ChainID: ctx.ChainID(), Time: ctx.BlockTime()}
	collected, err := a.ReviewCommittedNativeCustody(context.Background(), header, id, five, pin, profile)
	require.NoError(t, err)
	require.Equal(t, verified, collected)
	rejectHost := func(call context.Context, h cmtproto.Header, expected monetary.NativeCheckpointIdentity, p NativeCustodyProfile, digest string) {
		t.Helper()
		got, err := a.ReviewCommittedNativeCustody(call, h, expected, five, digest, p)
		require.Error(t, err)
		require.Empty(t, got)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	rejectHost(cancelled, header, id, profile, pin)
	stale := id
	stale.StateHeight--
	staleHeader := header
	staleHeader.Height--
	rejectHost(context.Background(), staleHeader, stale, profile, pin)
	stale = id
	stale.AppHash = strings.Repeat("0", 64)
	rejectHost(context.Background(), header, stale, profile, pin)
	stale = id
	stale.GenesisHash = strings.Repeat("0", 64)
	rejectHost(context.Background(), header, stale, profile, pin)
	swapped := profile
	swapped.Bindings.CreatorStore, swapped.Bindings.VaultStore = v.key, creator.key
	rejectHost(context.Background(), header, id, swapped, pin)
	rejectHost(context.Background(), header, id, profile, strings.Repeat("0", 64))
	t.Logf("app collected five-source evidence H%d, matched independent readers", id.StateHeight)
	reject := func(b money.NativeCustodyBindings, p money.NativeJournalEvidence, reason string) {
		t.Helper()
		got, err := k.ReviewNativeJournalCustody(ctx, citizen, id, five, pin, b, p)
		require.ErrorContains(t, err, reason)
		require.Empty(t, got)
	}
	wrong := bindings
	wrong.VaultStore = bindings.CreatorStore
	reject(wrong, evidence, "distinct mounted custody stores")
	wrong = bindings
	wrong.CreatorCustody = liquidity.Accounts.LongTerm
	reject(wrong, evidence, "dedicated custody account")
	wrong.CreatorCustody = v.deposit.Custody
	reject(wrong, evidence, "dedicated custody account")
	wrong = bindings
	wrong.Opening = strings.Repeat("d", 64)
	reject(wrong, evidence, "vault opening mismatch")
	wrong = bindings
	wrong.CreatorFunding = "21"
	reject(wrong, evidence, "creator bank mismatch")
	mixed := evidence
	mixed.Creator.Proof = vr.row.Proof
	reject(bindings, mixed, "creator journal")
	mixed = evidence
	mixed.Vault.Proof = cr.row.Proof
	reject(bindings, mixed, "vault journal")
	t.Logf("regular five-source keeper matched fixture H%d", id.StateHeight)
	if claim.Units != "0" {
		// Even a self-consistent re-pin must not conceal a missing liability.
		bad, err := k.ReviewNativeJournalCustody(ctx, citizen, id, four, pin4, bindings, evidence)
		require.ErrorContains(t, err, "incomplete owning liability roster: vault")
		require.Empty(t, bad)
		bad, err = check(four, pin4, owners)
		require.ErrorContains(t, err, "incomplete owning liability roster: vault")
		require.Empty(t, bad)
		wrong := claim
		wrong.Units = "1"
		altered := append([]monetary.NativeCustodySource(nil), five...)
		altered[3].Claims = []monetary.NativeCustodyClaim{wrong}
		bad, err = check(altered, pinFor(altered), owners)
		require.ErrorContains(t, err, "owning liability mismatch: vault")
		require.Empty(t, bad)
		altered[3].Claims = []monetary.NativeCustodyClaim{wrong, wrong}
		_, err = monetary.ComposeNativeCustodyReview(bank, id, modules, altered)
		require.Error(t, err)
	}
	missing := owners
	missing.Vault = nil
	bad, err := check(five, pin, missing)
	require.ErrorContains(t, err, "missing owning liability reader: vault")
	require.Empty(t, bad)
	vr.row.Proof = cr.row.Proof
	missing.Vault = vr
	bad, err = check(five, pin, missing)
	require.Error(t, err)
	require.Empty(t, bad)
	t.Logf("five private custody sources H%d: vault remaining=%s returned=%s", id.StateHeight, claim.Units, paid)
	return pin
}
