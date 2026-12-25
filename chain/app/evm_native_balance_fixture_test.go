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
	"github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
)

// Test-only adapter for final, independently authorized VM effects. It is not
// an EVM BankKeeper implementation, not a signed message, and not registered.
// This fixture intentionally excludes gas, precompiles, virtual fees and burns.
type evmFixtureTarget struct {
	address sdk.AccAddress
	final   string
}

// Read existing configured and observed account identities, not a second
// custody store. This resolver is ONLY for the disposable no-fee EVM review.
// Fixed LP addresses are review fixtures, not production vaults. Unknown
// 20-byte dynamic custody accounts cannot be identified by this resolver.
func evmFixtureProtection(a *App, ctx sdk.Context, addr sdk.AccAddress) string {
	if len(addr) != 20 {
		return "non-EVM-address"
	}
	if addr.Equals(liquidityproof.PoolAddress()) || addr.Equals(liquidityproof.LPCustodyAddress()) {
		return "liquidity-review-custody"
	}
	if a.nativeRelease != nil {
        for _, name := range genesisReviewReserveNames() {
            if addr.Equals(authtypes.NewModuleAddress(name)) { return "detached-genesis-custody" }
        }
		for _, p := range a.nativeRelease.permissions {
			if addr.Equals(authtypes.NewModuleAddress(p.Account)) {
				return "configured-module"
			}
		}
	} else {
		for name := range GetMaccPerms() {
			if addr.Equals(authtypes.NewModuleAddress(name)) {
				return "configured-module"
			}
		}
	}
	if _, ok := a.AuthKeeper.GetAccount(ctx, addr).(sdk.ModuleAccountI); ok {
		return "observed-module"
	}
	if a.BankKeeper.BlockedAddr(addr) {
		return "blocked-recipient"
	}
	return ""
}

// Allow only the two existing private review profiles. The native
// release message router remains disabled; this is a direct test adapter.
func evmFixtureChain(a *App,ctx sdk.Context)bool{
 if a==nil{return false}
 if a.nativeRelease==nil{return ctx.ChainID()==restoreChain}
 return a.nativeRelease.network==nativeReleaseNetwork&&ctx.ChainID()==nativeReleaseNetwork
}

// Only SendCoins is available to the ordered value adapter. No mint,
// burn, module transfer, account mutation or arbitrary context argument.
type evmValueBank interface {
 SendCoins(context.Context,sdk.AccAddress,sdk.AccAddress,sdk.Coins)error
}
type evmOrderedValuePort struct {
 next int
 failed bool
 plan []monetary.EVMNativeTransfer
 send func(monetary.EVMNativeTransfer)error
}
func(p *evmOrderedValuePort) Move(v monetary.EVMNativeTransfer)error{
 if p.failed||p.next>=len(p.plan)||p.plan[p.next]!=v{p.failed=true;return fmt.Errorf("EVM value capability mismatch")}
 p.next++
 if e:=p.send(v);e!=nil{p.failed=true;return e}
 return nil
}
func(p *evmOrderedValuePort) Complete()error{
 if p.failed||p.next!=len(p.plan){return fmt.Errorf("EVM value capability incomplete")}
 return nil
}

func applyEVMFixtureBalances(a *App, ctx sdk.Context, bank evmValueBank, targets []evmFixtureTarget, ordered ...[]monetary.EVMNativeTransfer) error {
	if !evmFixtureChain(a,ctx) || ctx.BlockHeight() < 1 || len(targets) > 256 {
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
	changes := make([]monetary.EVMNativeBalanceChange, 0, len(targets))
	for _, r := range targets {
		changes = append(changes, monetary.EVMNativeBalanceChange{Address: hex.EncodeToString(r.address), Before: a.BankKeeper.GetBalance(cache, r.address, lock.NativeDenom).Amount.String(), After: r.final, Locked: a.BankKeeper.LockedCoins(cache, r.address).AmountOf(lock.NativeDenom).String(), Protected: evmFixtureProtection(a, cache, r.address) != ""})
	}
	plan, e := monetary.PlanEVMNativeBalanceChanges(changes)
	if e != nil {
		return e
	}
	if len(ordered) > 1 {
		return fmt.Errorf("one ordered execution trace required")
	}
	if len(ordered) == 1 {
		plan = ordered[0]
	}
	if e = monetary.ReviewEVMExecutionBoundary(before, changes, plan); e != nil {
		return e
	}
	port:=evmOrderedValuePort{plan:append([]monetary.EVMNativeTransfer(nil),plan...),send:func(r monetary.EVMNativeTransfer)error{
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
		if evmFixtureProtection(a,cache,sdk.AccAddress(from))!=""||evmFixtureProtection(a,cache,sdk.AccAddress(to))!=""{return fmt.Errorf("EVM value capability protected")}
		return bank.SendCoins(cache, sdk.AccAddress(from), sdk.AccAddress(to), sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,n)))
	}}
	for _,r:=range plan{if e=port.Move(r);e!=nil{return e}}
	if e=port.Complete();e!=nil{return e}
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

// Inject a failure only after both SDK bank writes have succeeded in the
// unpublished cache. The parent must not retain the first or second write.
type evmFixtureLateFaultBank struct {
	escrow.NativeBank
	calls int
}

func (b *evmFixtureLateFaultBank) SendCoins(ctx context.Context, from, to sdk.AccAddress, coins sdk.Coins) error {
	if err := b.NativeBank.SendCoins(ctx, from, to, coins); err != nil {
		return err
	}
	b.calls++
	if b.calls == 2 {
		return fmt.Errorf("injected late EVM fixture fault")
	}
	return nil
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
	// Test the policy matrix against actual fixture account identities.
	require.Empty(t, evmFixtureProtection(a, ctx, owner))
	require.Empty(t, evmFixtureProtection(a, ctx, peer))
	require.Equal(t, "configured-module", evmFixtureProtection(a, ctx, fee))
	require.Equal(t, "configured-module", evmFixtureProtection(a, ctx, authtypes.NewModuleAddress("gov")))
	require.NotEmpty(t, evmFixtureProtection(a, ctx, vault))
	// Unlike the 32-byte Citizen vault, the LP addresses are 20-byte
	// accounts. A generic EVM net-balance transfer must not touch either.
	// Seed synthetic native balances only inside a discarded child cache.
	for _, protected := range []sdk.AccAddress{liquidityproof.PoolAddress(), liquidityproof.LPCustodyAddress()} {
		require.Len(t, protected, 20)
		require.Equal(t, "liquidity-review-custody", evmFixtureProtection(a, ctx, protected))
		trial, _ := ctx.CacheContext()
		require.NoError(t, a.BankKeeper.SendCoins(trial, owner, protected, sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom, 1))))
		startOwner, startPeer, startHeld := balance(trial, owner), balance(trial, peer), balance(trial, protected)
		require.ErrorContains(t, applyEVMFixtureBalances(a, trial, a.BankKeeper, []evmFixtureTarget{
			{protected, startHeld.Amount.SubRaw(1).String()}, {peer, startPeer.Amount.AddRaw(1).String()},
		}), "protected native account change")
		require.ErrorContains(t, applyEVMFixtureBalances(a, trial, a.BankKeeper, []evmFixtureTarget{
			{owner, startOwner.Amount.SubRaw(1).String()}, {protected, startHeld.Amount.AddRaw(1).String()},
		}), "protected native account change")
		require.NoError(t, applyEVMFixtureBalances(a, trial, a.BankKeeper, []evmFixtureTarget{
			{protected, startHeld.Amount.String()},
		}))
		require.Equal(t, startOwner, balance(trial, owner))
		require.Equal(t, startPeer, balance(trial, peer))
		require.Equal(t, startHeld, balance(trial, protected))
		require.Equal(t, supply, a.BankKeeper.GetSupply(trial, lock.NativeDenom))
	}
	require.Error(t, applyEVMFixtureBalances(a, ctx, nativeCitizenFaultBank{a.BankKeeper}, targets))
	// Require two successful raw transfers before injecting a late error.
	// Also observe AuthKeeper: a newly funded account must not survive.
	receiver := sdk.AccAddress([]byte("evm-fixture-receiver"))
	require.Len(t, receiver, 20)
	require.NotEqual(t, owner, receiver)
	require.NotEqual(t, peer, receiver)
	receiverBefore := balance(ctx, receiver)
	accountBefore := a.AuthKeeper.GetAccount(ctx, receiver)
	// Rehearse a VM-like two-hop trace rather than silently netting it.
	// The actual VM reference executes the same kind of ordered value flow;
	// this local SDK fixture supplies the trace and does not run bytecode.
	orderedTargets := []evmFixtureTarget{
		{owner, o.Amount.SubRaw(2).String()},
		{peer, p.Amount.AddRaw(1).String()},
		{receiver, receiverBefore.Amount.AddRaw(1).String()},
	}
	trace := []monetary.EVMNativeTransfer{
		{From: hex.EncodeToString(owner), To: hex.EncodeToString(peer), Amount: "2"},
		{From: hex.EncodeToString(peer), To: hex.EncodeToString(receiver), Amount: "1"},
	}
	orderedChild, _ := ctx.CacheContext()
	require.NoError(t, applyEVMFixtureBalances(a, orderedChild, a.BankKeeper, orderedTargets, trace))
	require.Equal(t, p.Amount.AddRaw(1), balance(orderedChild, peer).Amount)
	require.Equal(t, receiverBefore.Amount.AddRaw(1), balance(orderedChild, receiver).Amount)
	require.Equal(t, supply, a.BankKeeper.GetSupply(orderedChild, lock.NativeDenom))
	require.Equal(t, receiverBefore, balance(ctx, receiver))
	require.Equal(t, p, balance(ctx, peer))
 // Fee price=2, used=3, limit=5: charge 6, retain 4 unused.
 // Targets represent post-fee balance. Revert discards value/account effects.
 for _,reverted:=range []bool{false,true}{
  feeTrial,_:=ctx.CacheContext()
  feeTargets:=[]evmFixtureTarget{{owner,o.Amount.SubRaw(7).String()},{receiver,receiverBefore.Amount.AddRaw(1).String()}}
  feeTrace:=[]monetary.EVMNativeTransfer{{From:hex.EncodeToString(owner),To:hex.EncodeToString(receiver),Amount:"1"}}
  require.NoError(t,applyEVMFixtureFeeTransaction(a,feeTrial,owner,5,3,"2",feeTargets,feeTrace,reverted))
  require.Equal(t,feeBefore.Amount.AddRaw(6),balance(feeTrial,fee).Amount)
  require.Equal(t,v,balance(feeTrial,vault))
  require.Equal(t,supply,a.BankKeeper.GetSupply(feeTrial,lock.NativeDenom))
  if reverted{
   require.Equal(t,o.Amount.SubRaw(6),balance(feeTrial,owner).Amount)
   require.Equal(t,receiverBefore,balance(feeTrial,receiver))
   require.Equal(t,accountBefore,a.AuthKeeper.GetAccount(feeTrial,receiver))
  }else{
   require.Equal(t,o.Amount.SubRaw(7),balance(feeTrial,owner).Amount)
   require.Equal(t,receiverBefore.Amount.AddRaw(1),balance(feeTrial,receiver).Amount)
  }
  require.Error(t,applyEVMFixtureFeeTransaction(a,ctx,owner,5,6,"2",feeTargets,feeTrace,false))
  badTargets:=[]evmFixtureTarget{{owner,o.Amount.SubRaw(7).String()},{vault,v.Amount.AddRaw(1).String()}}
  badTrace:=[]monetary.EVMNativeTransfer{{From:hex.EncodeToString(owner),To:hex.EncodeToString(vault),Amount:"1"}}
  require.Error(t,applyEVMFixtureFeeTransaction(a,ctx,owner,5,3,"2",badTargets,badTrace,false))
  require.Equal(t,feeBefore,balance(ctx,fee))
  require.Equal(t,o,balance(ctx,owner))
 }

	require.True(t, o.Amount.GT(sdkmath.NewInt(3)))
	late := &evmFixtureLateFaultBank{NativeBank: a.BankKeeper}
	lateTargets := []evmFixtureTarget{
		{owner, o.Amount.SubRaw(3).String()},
		{peer, p.Amount.AddRaw(1).String()},
		{receiver, receiverBefore.Amount.AddRaw(2).String()},
	}
	require.Error(t, applyEVMFixtureBalances(a, ctx, late, lateTargets))
	require.Equal(t, 2, late.calls)
	require.Equal(t, receiverBefore, balance(ctx, receiver))
	require.Equal(t, accountBefore, a.AuthKeeper.GetAccount(ctx, receiver))
	// Redirect a debit back to its sender instead of the expected recipient.
	// Even if this bank operation succeeds, the expected final balances fail.
	require.Error(t, applyEVMFixtureBalances(a, ctx, evmFixtureRedirectBank{a.BankKeeper, owner}, targets))
	require.Equal(t, feeBefore, balance(ctx, fee))
	require.Equal(t, o, balance(ctx, owner))
	require.Equal(t, p, balance(ctx, peer))
	require.Equal(t, v, balance(ctx, vault))
	require.Equal(t, supply, a.BankKeeper.GetSupply(ctx, lock.NativeDenom))
}

// Fixed-price test transaction: fee and message caches are separate.
// Explicit VM revert discards attempted value effects but keeps the fee;
// unexpected settlement failure discards both. This is not an ante handler,
// does not assign a nonce or measure real VM gas.
func applyEVMFixtureFeeTransaction(a *App, ctx sdk.Context, payer sdk.AccAddress, limit, used uint64, price string, targets []evmFixtureTarget, trace []monetary.EVMNativeTransfer, reverted bool) error {
 q,e:=monetary.ReviewEVMGasQuote(limit,used,price);if e!=nil{return e}
 return applyEVMFixtureQuotedTransaction(a,ctx,payer,q.Maximum,q.Charged,targets,trace,reverted)
}

// Test-only common settlement boundary for independently calculated quotes.
func applyEVMFixtureQuotedTransaction(a *App,ctx sdk.Context,payer sdk.AccAddress,maximum,charge string,targets []evmFixtureTarget,trace []monetary.EVMNativeTransfer,reverted bool)error{
 if !evmFixtureChain(a,ctx)||ctx.BlockHeight()<1||evmFixtureProtection(a,ctx,payer)!=""{return fmt.Errorf("fee fixture scope")}
 max,ok:=sdkmath.NewIntFromString(maximum);if !ok{return fmt.Errorf("fee bound")}
 charged,ok:=sdkmath.NewIntFromString(charge);if !ok||!charged.IsPositive()||max.LT(charged){return fmt.Errorf("fee charge")}
 var e error
 cache,write:=ctx.CacheContext()
 inventory:=func(c sdk.Context)monetary.EVMNativeSnapshot{
  out:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(c,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
  a.BankKeeper.IterateAllBalances(c,func(addr sdk.AccAddress,coin sdk.Coin)bool{
   if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){out.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
   return false
  });return out
 }
 before:=inventory(cache)
 total:=a.BankKeeper.GetBalance(cache,payer,lock.NativeDenom).Amount
 locked:=a.BankKeeper.LockedCoins(cache,payer).AmountOf(lock.NativeDenom)
 if total.LT(locked)||total.Sub(locked).LT(max){return fmt.Errorf("maximum fee not funded")}
 collector:=authtypes.NewModuleAddress(authtypes.FeeCollectorName)
 // Reserve the entire maximum in the canonical collector, then return
 // unused funds in the same unpublished outer cache. Reconcile both legs.
 payerID,collectorID:=hex.EncodeToString(payer),hex.EncodeToString(collector)
 if e=a.BankKeeper.SendCoinsFromAccountToModule(cache,payer,authtypes.FeeCollectorName,sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,max)));e!=nil{return e}
 expected:=[]monetary.EVMNativeTransfer{{From:payerID,To:collectorID,Amount:max.String()}}
 if e=monetary.ReviewEVMNativeConservation(before,inventory(cache),expected);e!=nil{return e}
 unused:=max.Sub(charged)
 if unused.IsPositive(){
  if e=a.BankKeeper.SendCoinsFromModuleToAccount(cache,authtypes.FeeCollectorName,payer,sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,unused)));e!=nil{return e}
  expected=append(expected,monetary.EVMNativeTransfer{From:collectorID,To:payerID,Amount:unused.String()})
 }
 if e=monetary.ReviewEVMNativeConservation(before,inventory(cache),expected);e!=nil{return e}
 message,commitMessage:=cache.CacheContext()
 if e=applyEVMFixtureBalances(a,message,a.BankKeeper,targets,trace);e!=nil{return e}
 if !reverted{commitMessage();expected=append(expected,trace...)}
 if e=monetary.ReviewEVMNativeConservation(before,inventory(cache),expected);e!=nil{return e}
 write();return nil
}

func TestEVMOrderedValueCapability(t *testing.T){
 a:=monetary.EVMNativeTransfer{From:"a",To:"b",Amount:"1"}
 b:=monetary.EVMNativeTransfer{From:"b",To:"c",Amount:"1"}
 calls:=0
 fresh:=func()evmOrderedValuePort{return evmOrderedValuePort{plan:[]monetary.EVMNativeTransfer{a,b},send:func(monetary.EVMNativeTransfer)error{calls++;return nil}}}
 p:=fresh();require.Error(t,p.Move(b));require.Error(t,p.Move(a));require.Error(t,p.Complete());require.Zero(t,calls)
 p=fresh();require.NoError(t,p.Move(a));require.Error(t,p.Complete());require.NoError(t,p.Move(b));require.NoError(t,p.Complete());require.Error(t,p.Move(b));require.Equal(t,2,calls)
 p=fresh();p.send=func(monetary.EVMNativeTransfer)error{return fmt.Errorf("injected")}
 require.Error(t,p.Move(a));require.Error(t,p.Move(b));require.Error(t,p.Complete())
}
