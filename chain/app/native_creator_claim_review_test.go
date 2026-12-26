//go:build rarity_service

package app

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const creatorReviewStore = "creator-claim-review"

// Independent of completed draft funding. The event schedule is a test
// oracle, not a public transaction handler or Creator issuance policy.
type creatorClaimFixture struct {
	key *storetypes.KVStoreKey
	custody, recipient sdk.AccAddress
	events []monetary.CreatorClaimEvent
}

func newCreatorClaimFixture() creatorClaimFixture {
	vault := nativeFixtureAddress("creator-claim-vault")
	to := nativeFixtureAddress("creator-claim-recipient")
	first := monetary.NativeCustodyClaim{ID: "creator/first", Module: "creator",
		Custody: hex.EncodeToString(vault), Owner: hex.EncodeToString(to), Units: "12"}
	second := first
	second.ID, second.Units = "creator/second", "3"
	remaining := first
	remaining.Units = "7"
	return creatorClaimFixture{custody: vault, recipient: to, events: []monetary.CreatorClaimEvent{
		{Kind: "open", Claim: first, Units: "12", Pin: strings.Repeat("1", 64)},
		{Kind: "open", Claim: second, Units: "3", Pin: strings.Repeat("2", 64)},
		{Kind: "settle", Claim: first, Units: "5", Pin: strings.Repeat("3", 64)},
		{Kind: "settle", Claim: remaining, Units: "7", Pin: strings.Repeat("4", 64)},
		{Kind: "release", Claim: second, Units: "3", Pin: strings.Repeat("5", 64)},
	}}
}

func (f creatorClaimFixture) stage(t *testing.T, a *App, ctx sdk.Context, payer sdk.AccAddress, count int, publish bool) {
	t.Helper()
	key := []byte("journal")
	cache, commit := ctx.CacheContext()
	balance := func(c sdk.Context, addr sdk.AccAddress) string {
		return a.BankKeeper.GetBalance(c, addr, "uinpi").Amount.String()
	}
	send := func(from, to sdk.AccAddress, n int64) {
		require.NoError(t, a.BankKeeper.SendCoins(cache, from, to, sdk.NewCoins(sdk.NewCoin("uinpi", sdkmath.NewInt(n)))))
	}
	var events []monetary.CreatorClaimEvent
	if count == 2 {
		require.False(t, cache.KVStore(f.key).Has(key))
		send(payer, f.custody, 20)
		events = f.events[:2]
	} else {
		require.NoError(t, json.Unmarshal(cache.KVStore(f.key).Get(key), &events))
		require.Equal(t, f.events[:count-1], events)
		event := f.events[count-1]
		if event.Kind == "settle" {
			n, ok := sdkmath.NewIntFromString(event.Units)
			require.True(t, ok)
			send(f.custody, f.recipient, n.Int64())
		}
		events = append(events, event)
	}
	_, err := monetary.ReplayCreatorClaims(hex.EncodeToString(f.custody), "20", balance(cache, f.custody), events)
	require.NoError(t, err)
	raw, err := json.Marshal(events)
	require.NoError(t, err)
	cache.KVStore(f.key).Set(key, raw)
	if publish {
		commit()
		return
	}
	// The attempted first payout is discarded together with its journal.
	require.Equal(t, "5", balance(cache, f.recipient))
	require.Equal(t, "0", balance(ctx, f.recipient))
	require.Equal(t, "20", balance(ctx, f.custody))
	prior, err := json.Marshal(f.events[:2])
	require.NoError(t, err)
	require.Equal(t, prior, ctx.KVStore(f.key).Get(key))
}

func (f creatorClaimFixture) prove(t *testing.T, a *App, id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot) monetary.NativeCustodySource {
	t.Helper()
	key := []byte("journal")
	q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+creatorReviewStore+"/key", Height: id.StateHeight, Data: key, Prove: true})
	require.NoError(t, err)
	require.Zero(t, q.Code, q.Log)
	require.Equal(t, id.StateHeight, q.Height)
	root, err := hex.DecodeString(id.AppHash)
	require.NoError(t, err)
	row := money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}
	require.NoError(t, money.VerifyReviewMembership(root, creatorReviewStore, key, row))
	var events []monetary.CreatorClaimEvent
	require.NoError(t, json.Unmarshal(row.Value, &events))
	index := int(id.StateHeight - 112)
	expected, err := json.Marshal(f.events[:2+index])
	require.NoError(t, err)
	require.Equal(t, expected, row.Value)
	balance := bank.Balances[hex.EncodeToString(f.custody)]
	paid := bank.Balances[hex.EncodeToString(f.recipient)]
	if paid == "" {
		paid = "0"
	}
	require.Equal(t, []string{"0", "5", "12", "12"}[index], paid)
	claims, err := monetary.ReplayCreatorClaims(hex.EncodeToString(f.custody), "20", balance, events)
	require.NoError(t, err)
	require.Len(t, claims, []int{2, 2, 1, 0}[index])
	if index < 2 {
		require.Equal(t, []string{"12", "7"}[index], claims[0].Units)
	}
	if index < 3 {
		require.Equal(t, f.events[1].Claim, claims[len(claims)-1])
	}
	t.Logf("Creator H%d: open=%d paid=%s custody=%s", id.StateHeight, len(claims), paid, balance)
	return monetary.NativeCustodySource{Identity: id, Module: "creator", Claims: claims}
}
