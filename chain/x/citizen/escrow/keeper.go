// Package escrow rehearses one fixed Citizen deposit per account in a test
// app. It has no withdrawal policy and must not be installed in chaind.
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
	GetBalance(context.Context, sdk.AccAddress, string) sdk.Coin
}

type Keeper struct {
	Key  *storetypes.KVStoreKey
	Bank Bank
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
	if len(from) != 20 || !to.Equals(Vault(from)) {
		return to, nil
	}
	ctx := sdk.UnwrapSDKContext(c)
	kv := ctx.KVStore(k.Key)
	at := ctx.BlockTime().Unix()
	if at <= 0 || !coins.Equal(sdk.NewCoins(Deposit())) || kv.Has(from) {
		return nil, fmt.Errorf("invalid or duplicate citizen deposit")
	}
	kv.Set(from, binary.BigEndian.AppendUint64(nil, uint64(at)))
	return to, nil
}

// Eligible requires both the recorded deposit and current bank coverage.
// Excess transfers confer no additional duration, stake or voting rights.
func (k Keeper) Eligible(ctx sdk.Context, owner sdk.AccAddress) (lock.History, error) {
	if len(owner) != 20 {
		return lock.History{}, fmt.Errorf("invalid citizen address")
	}
	raw := ctx.KVStore(k.Key).Get(owner)
	if len(raw) != 8 || k.Bank.GetBalance(ctx, Vault(owner), sdk.DefaultBondDenom).Amount.LT(Deposit().Amount) {
		return lock.History{}, fmt.Errorf("missing or underfunded citizen deposit")
	}
	h := lock.History{
		Owner: hex.EncodeToString(owner), Budget: lock.Minimum,
		Events: []lock.Event{{At: int64(binary.BigEndian.Uint64(raw)), Purpose: lock.Citizen, Amount: lock.Minimum}},
	}
	state, err := lock.Replay(h, ctx.BlockTime().Unix())
	if err != nil || !state.Eligible {
		return lock.History{}, fmt.Errorf("citizen deposit not mature")
	}
	return h, nil
}
