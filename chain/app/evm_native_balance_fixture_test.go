package app

import (
	"context"
	"encoding/hex"
	"fmt"
	"testing"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Test-only adapter for final, independently authorized VM effects. It is not
// an EVM BankKeeper implementation, not a signed message, and not registered.
// This fixture intentionally excludes gas, precompiles, virtual fees and burns.
type evmFixtureTarget struct {
	address sdk.AccAddress
	final   string
}

func applyEVMFixtureBalances(a *App, ctx sdk.Context, bank escrow.NativeBank, targets []evmFixtureTarget) error {
	if ctx.ChainID() != restoreChain || ctx.BlockHeight() < 1 || len(targets) > 256 {
		return fmt.Errorf("EVM balance fixture scope")
	}
	cache, write := ctx.CacheContext()
	inventory := func() monetary.EVMNativeSnapshot {
		out := monetary.EVMNativeSnapshot{Supply: a.BankKeeper.GetSupply(cache, lock.NativeDenom).Amount.String(), Balances: map[string]string{}}
		a.BankKeeper.IterateAllBalances(cache, func(addr sdk.AccAddress, c sdk.Coin) bool {
			if c.Denom == lock.NativeDenom && c.Amount.IsPositive() {
				out.Balances[hex.EncodeToString(addr)] = c.Amount.String()
			}
			return false
		})
		return out
	}
	before := inventory()
	protected := map[string]bool{}
	for name := range GetMaccPerms() {
		protected[string(authtypes.NewModuleAddress(name))] = true
	}
	changes := make([]monetary.EVMNativeBalanceChange, 0, len(targets))
	for _, r := range targets {
		_, module := a.AuthKeeper.GetAccount(cache, r.address).(sdk.ModuleAccountI)
		changes = append(changes, monetary.EVMNativeBalanceChange{Address: hex.EncodeToString(r.address), Before: a.BankKeeper.GetBalance(cache, r.address, lock.NativeDenom).Amount.String(), After: r.final, Locked: a.BankKeeper.LockedCoins(cache, r.address).AmountOf(lock.NativeDenom).String(), Protected: module || protected[string(r.address)] || a.BankKeeper.BlockedAddr(r.address)})
	}
	plan, e := monetary.PlanEVMNativeBalanceChanges(changes)
	if e != nil {
		return e
	}
	for _, r := range plan {
		from, e := hex.DecodeString(r.From)
		if e != nil {
			return e
		}
		to, e := hex.DecodeString(r.To)
		if e != nil {
			return e
		}
		n, ok := sdkmath.NewIntFromString(r.Amount)
		if !ok {
			return fmt.Errorf("native fixture amount")
		}
		if e = bank.SendCoins(cache, sdk.AccAddress(from), sdk.AccAddress(to), sdk.NewCoins(sdk.NewCoin(lock.NativeDenom, n))); e != nil {
			return e
		}
	}
	if e = monetary.ReviewEVMNativeConservation(before, inventory(), plan); e != nil {
		return e
	}
	write()
	return nil
}

// A bank port can return success despite sending to the wrong account.
// The full inventory reconciliation must still reject the cached state.
type evmFixtureRedirectBank struct {
	escrow.NativeBank
	recipient sdk.AccAddress
}

func (b evmFixtureRedirectBank) SendCoins(ctx context.Context, from, to sdk.AccAddress, coins sdk.Coins) error {
	return b.NativeBank.SendCoins(ctx, from, b.recipient, coins)
}

// Exercise the real SDK bank while the Citizen principal is locked. All
// changes remain in the existing disposable test cache.
func checkEVMFixtureBalances(t *testing.T, a *App, ctx sdk.Context, owner, peer, vault sdk.AccAddress) {
	t.Helper()
	balance := func(c sdk.Context, addr sdk.AccAddress) sdk.Coin {
		return a.BankKeeper.GetBalance(c, addr, lock.NativeDenom)
	}
	o, p, v := balance(ctx, owner), balance(ctx, peer), balance(ctx, vault)
	supply := a.BankKeeper.GetSupply(ctx, lock.NativeDenom)
	fee := authtypes.NewModuleAddress(authtypes.FeeCollectorName)
	feeBefore := balance(ctx, fee)
	require.True(t, o.Amount.GT(sdkmath.NewInt(2)))
	targets := []evmFixtureTarget{{owner, o.Amount.SubRaw(2).String()}, {peer, p.Amount.AddRaw(2).String()}, {vault, v.Amount.String()}}
	child, _ := ctx.CacheContext()
	require.NoError(t, applyEVMFixtureBalances(a, child, a.BankKeeper, targets))
	require.Equal(t, o.Amount.SubRaw(2), balance(child, owner).Amount)
	require.Equal(t, p.Amount.AddRaw(2), balance(child, peer).Amount)
	require.Equal(t, v, balance(child, vault))
	require.Equal(t, supply, a.BankKeeper.GetSupply(child, lock.NativeDenom))
	for _, bad := range [][]evmFixtureTarget{
		{{owner, o.Amount.AddRaw(1).String()}},
		{{owner, o.Amount.SubRaw(1).String()}},
		{{vault, v.Amount.SubRaw(1).String()}, {peer, p.Amount.AddRaw(1).String()}},
		{{owner, o.Amount.SubRaw(1).String()}, {vault, v.Amount.AddRaw(1).String()}},
		{{owner, o.Amount.SubRaw(1).String()}, {fee, feeBefore.Amount.AddRaw(1).String()}},
	} {
		require.Error(t, applyEVMFixtureBalances(a, ctx, a.BankKeeper, bad))
	}
	require.Error(t, applyEVMFixtureBalances(a, ctx, nativeCitizenFaultBank{a.BankKeeper}, targets))
	// Redirect a debit back to its sender instead of the expected recipient.
	// Even if this bank operation succeeds, the expected final balances fail.
	require.Error(t, applyEVMFixtureBalances(a, ctx, evmFixtureRedirectBank{a.BankKeeper, owner}, targets))
	require.Equal(t, feeBefore, balance(ctx, fee))
	require.Equal(t, o, balance(ctx, owner))
	require.Equal(t, p, balance(ctx, peer))
	require.Equal(t, v, balance(ctx, vault))
	require.Equal(t, supply, a.BankKeeper.GetSupply(ctx, lock.NativeDenom))
}
