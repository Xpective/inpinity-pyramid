package keeper

import (
 "fmt"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// Only the exact canonical project denom can reach the module bank port.
// This is an adapter guard, not a proof of all application-wide bank paths.
func publicProjectCoin(r policy.Record,units string)(sdk.Coin,error){
 d,e:=policy.Denom(r.Creator,r.Subdenom)
 if e!=nil||d!=r.Denom||d==lock.NativeDenom{return sdk.Coin{},fmt.Errorf("native monetary firewall: non-project denomination")}
 n,ok:=sdkmath.NewIntFromString(units)
 if !ok||n.String()!=units||!n.IsPositive(){return sdk.Coin{},fmt.Errorf("invalid project bank amount")}
 return sdk.NewCoin(d,n),nil
}

// Existing policy provides all amount/cap arithmetic. Recheck exact
// module settlement, holder balance and native supply/balances. Bank
// mutations must be inside the caller-owned SDK cache.
func(k Keeper) settlePublicPlan(ctx sdk.Context,actor sdk.AccAddress,plan policy.PublicLifecyclePlan)error{
 d:=plan.Next.Denom
 expected,e:=policy.Denom(plan.Next.Creator,plan.Next.Subdenom)
 if e!=nil||expected!=d||d==lock.NativeDenom{return fmt.Errorf("native monetary firewall")}
 if e=policy.ValidateRecord(plan.Next,plan.SupplyAfter);e!=nil{return e}
 if k.supply(ctx,d).String()!=plan.SupplyBefore||!k.moduleBalance(ctx,d).IsZero(){return fmt.Errorf("public settlement precondition")}
 native:=k.supply(ctx,lock.NativeDenom)
 nativeActor:=k.bank.GetBalance(ctx,actor,lock.NativeDenom).Amount
 nativeModule:=k.moduleBalance(ctx,lock.NativeDenom)
 balance:=k.bank.GetBalance(ctx,actor,d).Amount
 afterBalance:=balance
 switch plan.Action{
 case "mint","burn":
  c,e:=publicProjectCoin(plan.Next,plan.Units);if e!=nil{return e}
  coins:=sdk.NewCoins(c)
  bank:=projectSettlementBank{bank:k.bank,denom:d,actor:actor,action:plan.Action}
  if plan.Action=="mint"{
   if e=bank.MintCoins(ctx,ModuleName,coins);e!=nil{return e}
   if k.supply(ctx,d).String()!=plan.SupplyAfter||!k.moduleBalance(ctx,d).Equal(c.Amount){return fmt.Errorf("public mint delta mismatch")}
   if e=bank.SendCoinsFromModuleToAccount(ctx,ModuleName,actor,coins);e!=nil{return e}
   afterBalance=balance.Add(c.Amount)
  }else{
   if e=bank.SendCoinsFromAccountToModule(ctx,actor,ModuleName,coins);e!=nil{return e}
   afterBalance=balance.Sub(c.Amount)
   if k.supply(ctx,d).String()!=plan.SupplyBefore||!k.moduleBalance(ctx,d).Equal(c.Amount)||
    !k.bank.GetBalance(ctx,actor,d).Amount.Equal(afterBalance){return fmt.Errorf("public burn transfer delta mismatch")}
   if e=bank.BurnCoins(ctx,ModuleName,coins);e!=nil{return e}
  }
 case "pause","resume","close","archive":
 default:return fmt.Errorf("unsupported public settlement")
 }
 if k.supply(ctx,d).String()!=plan.SupplyAfter||!k.moduleBalance(ctx,d).IsZero()||
  !k.bank.GetBalance(ctx,actor,d).Amount.Equal(afterBalance){return fmt.Errorf("public settlement delta mismatch")}
 if !k.supply(ctx,lock.NativeDenom).Equal(native)||!k.moduleBalance(ctx,lock.NativeDenom).Equal(nativeModule)||
  !k.bank.GetBalance(ctx,actor,lock.NativeDenom).Amount.Equal(nativeActor){return fmt.Errorf("native monetary firewall delta")}
 return nil
}

// ExecutePublicFixture is the isolated host-only coordinator. It never
// accepts a detached plan, arbitrary bank permission, or user-supplied
// charter. No production app/Msg/module account is installed here.
// Existing Execute remains fail-closed for every public record.
func(k Keeper) ExecutePublicFixture(ctx sdk.Context,source creator.Store,actor sdk.AccAddress,id,denom,action,units string)(Receipt,error){
 return k.executePublicFixture(ctx,source,actor,id,denom,action,units,nil)
}

func(k Keeper) executePublicFixture(ctx sdk.Context,source creator.Store,actor sdk.AccAddress,id,denom,action,units string,position *SignedLifecyclePosition)(Receipt,error){
 var empty Receipt
 cache,publish:=ctx.CacheContext()
 review,e:=k.ReviewPublicLifecycle(cache,source,actor,id,denom,action,units);if e!=nil{return empty,e}
 s,e:=k.State(cache,denom);if e!=nil{return empty,e}
 plan:=review.Plan
 now:=cache.BlockTime().Unix()
 head:=PublicLifecycleHead{Version:PublicLifecycleHistoryVersion,Status:"active",LastOperation:review.RegistrationOperation,StartedAt:now,At:now}
 if s.Lifecycle!=nil{head=*s.Lifecycle}
 if now<head.At||head.Sequence>=LaunchAuditLimit||head.Status!=plan.StatusBefore{return empty,fmt.Errorf("public lifecycle head transition")}
 evidence:=PublicLifecycleReceipt{Version:PublicLifecycleHistoryVersion,PreviousOperation:head.LastOperation,StatusBefore:plan.StatusBefore,
  StatusAfter:plan.StatusAfter,Sequence:head.Sequence+1,At:now}
 if position!=nil{
  pos:=*position
  pos.IntentPin=review.IntentPin
  evidence.Position=&pos
 }
 if e=k.settlePublicPlan(cache,actor,plan);e!=nil{return empty,e}
 if plan.StatusAfter!=plan.StatusBefore{
  if e=source.StagePublicLifecycleStatus(cache,actor,denom,review.IntentPin,action);e!=nil{return empty,e}
 }
 head.Sequence++;head.Status=plan.StatusAfter;head.LastOperation=id;head.At=now
 if action=="archive"{head.ArchivedAt=now}
 s.Record=plan.Next;s.Lifecycle=&head
 receipt:=Receipt{ChainID:k.chainID,Operation:id,Action:action,Denom:denom,Actor:plan.Actor,Units:plan.Units,
  SupplyBefore:plan.SupplyBefore,SupplyAfter:plan.SupplyAfter,Height:cache.BlockHeight(),Lifecycle:&evidence}
 if e=k.save(cache,s,receipt);e!=nil{return empty,e}
 if _,e=k.Operation(cache,id);e!=nil{return empty,e}
 if e=k.AuditPublicRegistrations(cache,source);e!=nil{return empty,e}
 publish()
 return receipt,nil
}
