// Package escrow rehearses one fixed Citizen deposit per account in a test
// app. It must not be installed in chaind.
package escrow

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/address"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

type Bank interface {
	SendCoins(context.Context, sdk.AccAddress, sdk.AccAddress, sdk.Coins) error
	GetBalance(context.Context, sdk.AccAddress, string) sdk.Coin
}

type Keeper struct {
	Key  *storetypes.KVStoreKey
	Bank Bank
	nativeChain string // explicit isolated native profile; legacy fixture stays unchanged
}

func Vault(owner sdk.AccAddress) sdk.AccAddress {
	return address.Module("citizen_fixture", owner)
}

func Deposit() sdk.Coin {
	return sdk.NewInt64Coin(sdk.DefaultBondDenom, int64(lock.Minimum))
}

// Observe is a test-only bank send restriction. It runs before the debit,
// so it requires the SDK transaction cache to roll back on later failure.
// Unrelated transfers do not confer rights, even if sent to another vault.
func (k Keeper) Observe(c context.Context, from, to sdk.AccAddress, coins sdk.Coins) (sdk.AccAddress, error) {
	if k.nativeChain != "" { return k.nativeObserve(c,from,to,coins) }
	ctx := sdk.UnwrapSDKContext(c)
	kv := ctx.KVStore(k.Key)
	if len(from) == 32 && kv.Has(from) {
		owner := sdk.AccAddress(kv.Get(from))
		if ctx.Value(refundKey{}) != string(owner) || !to.Equals(owner) || !coins.Equal(sdk.NewCoins(Deposit())) {
			return nil, fmt.Errorf("unauthorized vault debit")
		}
		return to, nil
	}
	if len(from) != 20 || !to.Equals(Vault(from)) {
		return to, nil
	}
	raw := kv.Get(from)
	at := ctx.BlockTime().Unix()
	if at <= 0 || !coins.Equal(sdk.NewCoins(Deposit())) || len(raw)%16 != 0 ||
		(len(raw) > 0 && uint64(at) < binary.BigEndian.Uint64(raw[len(raw)-8:])) {
		return nil, fmt.Errorf("invalid or duplicate citizen deposit")
	}
	kv.Set(to, from)
	kv.Set(from, binary.BigEndian.AppendUint64(append([]byte(nil), raw...), uint64(at)))
	return to, nil
}

// Eligible requires both the recorded deposit and current bank coverage.
// Excess transfers confer no additional duration, stake or voting rights.
func (k Keeper) Eligible(ctx sdk.Context, owner sdk.AccAddress) (lock.History, error) {
	if k.nativeChain != "" { return k.nativeEligible(ctx,owner) }
	if len(owner) != 20 {
		return lock.History{}, fmt.Errorf("invalid citizen address")
	}
	kv := ctx.KVStore(k.Key)
	vault := Vault(owner)
	if !owner.Equals(sdk.AccAddress(kv.Get(vault))) {
		return lock.History{}, fmt.Errorf("missing or inconsistent vault binding")
	}
	raw := kv.Get(owner)
	if len(raw)%16 != 8 || k.Bank.GetBalance(ctx, vault, sdk.DefaultBondDenom).Amount.LT(Deposit().Amount) {
		return lock.History{}, fmt.Errorf("missing or underfunded citizen deposit")
	}
	h := lock.History{
		Owner: hex.EncodeToString(owner), Budget: lock.Minimum,
		Events: make([]lock.Event, len(raw)/8),
	}
	for i := range h.Events {
		h.Events[i] = lock.Event{At: int64(binary.BigEndian.Uint64(raw[i*8:])), Purpose: lock.Citizen, Amount: lock.Minimum, Release: i%2 == 1}
	}
	state, err := lock.Replay(h, ctx.BlockTime().Unix())
	if err != nil || !state.Eligible {
		return lock.History{}, fmt.Errorf("citizen deposit not mature")
	}
	return h, nil
}

type refundKey struct{}

// Release is called with the authenticated SDK signer. No alternate payee.
// The bank restriction admits exactly the fixed refund in this cache.
func (k Keeper) Release(ctx sdk.Context, owner sdk.AccAddress) error {
	if k.nativeChain != "" { return k.nativeMove(ctx,owner,true) }
	cache, publish := ctx.CacheContext()
	if _, err := k.Eligible(cache, owner); err != nil {
		return err
	}
	kv := cache.KVStore(k.Key)
	vault := Vault(owner)
	if !owner.Equals(sdk.AccAddress(kv.Get(vault))) {
		return fmt.Errorf("missing vault binding")
	}
	raw := append([]byte(nil), kv.Get(owner)...)
	kv.Set(owner, binary.BigEndian.AppendUint64(raw, uint64(ctx.BlockTime().Unix())))
	if err := k.Bank.SendCoins(cache.WithValue(refundKey{}, string(owner)), vault, owner, sdk.NewCoins(Deposit())); err != nil {
		return err
	}
	publish()
	return nil
}
