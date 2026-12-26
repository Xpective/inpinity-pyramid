//go:build rarity_service

package app

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	sdkmath "cosmossdk.io/math"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Private pre-block setup only. No public payment authority or LP admission.
// Stage the transfer, observation and budget together, discard once and
// then publish the same operation. The next SDK commit proves the result.
func (j *jointMovements) settleHybrid(t *testing.T, a *App, ctx sdk.Context, key *storetypes.KVStoreKey,
	reader money.NativeHybridOwningReader, claim monetary.NativeCustodyClaim, recipient sdk.AccAddress, units int64) {
	t.Helper()
	vault := nativeFixtureAddress("joint-hybrid")
	require.Equal(t, reader.Accounts.Hybrid, hex.EncodeToString(vault))
	require.Equal(t, claim.Owner, hex.EncodeToString(recipient))
	stateKey := money.NativeHybridOwnerReviewKey()
	headKey := []byte("movements")
	before := bytes.Clone(ctx.KVStore(key).Get(stateKey))
	head := bytes.Clone(ctx.KVStore(j.key).Get(headKey))
	balance := func(c sdk.Context, who sdk.AccAddress) sdkmath.Int {
		return a.BankKeeper.GetBalance(c, who, "uinpi").Amount
	}
	funds, paid := balance(ctx, vault), balance(ctx, recipient)
	supply := a.BankKeeper.GetSupply(ctx, "uinpi").Amount
	n := sdkmath.NewInt(units)
	action := monetary.NativeHybridEntitlementAction{Kind: "settle", Claim: claim, Units: n.String(),
		EvidencePin: fmt.Sprintf("%064x", ctx.BlockHeight())}
	stage := func() func() {
		cache, publish := ctx.CacheContext()
		var state money.NativeHybridOwnerState
		require.NoError(t, json.Unmarshal(cache.KVStore(key).Get(stateKey), &state))
		book, budget, err := monetary.PlanHybridOwnerAction(state.Book, reader.PolicyPin, reader.Accounts.Hybrid,
			reader.Policy.Budget, state.Funding.Budget, funds.String(), action)
		require.NoError(t, err)
		require.NoError(t, a.BankKeeper.SendCoins(cache, vault, recipient, vaultCoins(n)))
		state.Book, state.Funding.Budget = book, budget
		state.Nonce++
		require.NoError(t, nativeFixtureWrite(cache, key, stateKey, state))
		require.NotEqual(t, head, cache.KVStore(j.key).Get(headKey))
		require.NotEqual(t, before, cache.KVStore(key).Get(stateKey))
		require.Equal(t, funds.Sub(n), balance(cache, vault))
		require.Equal(t, paid.Add(n), balance(cache, recipient))
		require.Equal(t, supply, a.BankKeeper.GetSupply(cache, "uinpi").Amount)
		_, _, err = monetary.PlanHybridOwnerAction(book, reader.PolicyPin, reader.Accounts.Hybrid,
			reader.Policy.Budget, budget, balance(cache, vault).String(), action)
		require.ErrorContains(t, err, "owner operation replay")
		stale := action
		stale.EvidencePin = fmt.Sprintf("%064x", ctx.BlockHeight()+1000)
		_, _, err = monetary.PlanHybridOwnerAction(book, reader.PolicyPin, reader.Accounts.Hybrid,
			reader.Policy.Budget, budget, balance(cache, vault).String(), stale)
		require.ErrorContains(t, err, "owner stale claim")
		return publish
	}
	stage() // discard after all three writes
	require.Equal(t, before, ctx.KVStore(key).Get(stateKey))
	require.Equal(t, head, ctx.KVStore(j.key).Get(headKey))
	require.Equal(t, funds, balance(ctx, vault))
	require.Equal(t, paid, balance(ctx, recipient))
	publish := stage()
	publish()
	require.Equal(t, funds.Sub(n), balance(ctx, vault))
	require.Equal(t, paid.Add(n), balance(ctx, recipient))
}
