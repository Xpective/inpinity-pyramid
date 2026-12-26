//go:build rarity_service

package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func jointBurnProof(t *testing.T, a *App, ctx sdk.Context, segment monetary.NativeFlowSegment,
	before, after money.BlockSettlement) (monetary.NativeFlowBurn, NativeFlowBurnProofs) {
	t.Helper()
	prefix := []byte("external-burn/v1/")
	stop := bytes.Clone(prefix)
	stop[len(stop)-1]++
	it := ctx.KVStore(a.nativeRelease.key).Iterator(prefix, stop)
	require.True(t, it.Valid())
	op := strings.TrimPrefix(string(it.Key()), string(prefix))
	it.Next()
	require.False(t, it.Valid())
	require.NoError(t, it.Close())
	read := func(store string, key []byte) money.MonetaryStateValue {
		q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+store+"/key",
			Data: key, Height: after.Height, Prove: true})
		require.NoError(t, err)
		require.Zero(t, q.Code, q.Log)
		require.Equal(t, after.Height, q.Height)
		return money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}
	}
	lk, sk, rk, err := money.NativeMonetaryProofKeys()
	require.NoError(t, err)
	proof := NativeFlowBurnProofs{Ledger: money.MonetaryStateProof{Ledger: read(money.ModuleName, lk),
		Supply: read(banktypes.StoreKey, sk), Rarity: read(banktypes.StoreKey, rk)},
		Passports: []money.MonetaryStateValue{read(money.ModuleName, []byte(string(prefix)+op))}}
	burn := monetary.NativeFlowBurn{Module: govtypes.ModuleName, Sequence: 1, OperationID: op, Units: "1000000000000000000"}
	segment.Burns = []monetary.NativeFlowBurn{burn}
	require.NoError(t, verifyFlowBurns(segment, before, after, proof))
	bad := segment
	bad.Burns = []monetary.NativeFlowBurn{burn}
	bad.Burns[0].Sequence++
	require.Error(t, verifyFlowBurns(bad, before, after, proof))
	bad.Burns[0] = burn
	bad.Burns[0].Module = "bonded_tokens_pool"
	require.Error(t, verifyFlowBurns(bad, before, after, proof))
	bad.Burns[0] = burn
	bad.Burns[0].Units = "1"
	require.Error(t, verifyFlowBurns(bad, before, after, proof))
	bad = segment
	bad.End.AppHash = strings.Repeat("0", 64)
	require.Error(t, verifyFlowBurns(bad, before, after, proof))
	require.Error(t, verifyFlowBurns(segment, before, after, NativeFlowBurnProofs{}))
	return burn, proof
}

// A direct write bypasses the send observer. Swap equal-denom balances in
// a disposable cache so even a complete supply check would still pass.
func (f *jointFlowAudit) checkDirectSwap(t *testing.T, a *App, ctx sdk.Context, left, right sdk.AccAddress) {
	t.Helper()
	cache, _ := ctx.CacheContext()
	store := cache.KVStore(a.GetKey(banktypes.StoreKey))
	x, y := hex.EncodeToString(left), hex.EncodeToString(right)
	kx, err := money.NativeCustodyBankKey(x)
	require.NoError(t, err)
	ky, err := money.NativeCustodyBankKey(y)
	require.NoError(t, err)
	vx, vy := bytes.Clone(store.Get(kx)), bytes.Clone(store.Get(ky))
	require.NotEmpty(t, vx)
	require.NotEmpty(t, vy)
	require.NotEqual(t, vx, vy)
	store.Set(kx, vy)
	store.Set(ky, vx)
	require.Equal(t, f.last.ActualSupply, a.BankKeeper.GetSupply(cache, "uinpi").Amount)
	require.Equal(t, f.balances[y], a.BankKeeper.GetBalance(cache, left, "uinpi").Amount.String())
	require.Equal(t, f.balances[x], a.BankKeeper.GetBalance(ctx, left, "uinpi").Amount.String())
	current := make(map[string]string)
	a.BankKeeper.IterateAllBalances(cache, func(addr sdk.AccAddress, c sdk.Coin) bool {
		if c.Denom == "uinpi" && c.Amount.IsPositive() {
			current[hex.EncodeToString(addr)] = c.Amount.String()
		}
		return false
	})
	segment, err := monetary.OpenNativeFlowSegment(f.dir, f.head)
	require.NoError(t, err)
	require.ErrorContains(t, reconcileNativeFlow(f.prior, f.last, f.priorBalances, current,
		segment.Start.Cursor, segment.Cursor, segment.Rows), "bank flow balance mismatch")
}
