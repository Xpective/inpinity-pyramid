package keeper

import(
 "bytes"
 "context"
 "fmt"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
)

// These are privileged candidate keeper methods. The caller must enforce
// authenticated account authorization or approved governance/fee settlement.
// None are registered as messages or automatic handlers in the live app.
type settlementBank interface{
 SendCoinsFromAccountToModule(context.Context,sdk.AccAddress,string,sdk.Coins)error
 SendCoinsFromModuleToAccount(context.Context,string,sdk.AccAddress,sdk.Coins)error
}
func(k Keeper) settlement()(settlementBank,error){
 b,ok:=k.bank.(settlementBank);if !ok{return nil,fmt.Errorf("settlement bank unavailable")};return b,nil
}

type burnBalanceCheck struct{account sdk.AccAddress;expected sdkmath.Int}

func(k Keeper) burnAccountBalance(c sdk.Context,addr sdk.AccAddress,supply sdkmath.Int)(sdkmath.Int,error){
 n:=k.bank.GetBalance(c,addr,k.config.Denom).Amount
 if supply.IsNil()||supply.IsNegative()||n.IsNil()||n.IsNegative()||n.GT(supply){
  return sdkmath.ZeroInt(),fmt.Errorf("invalid burn account balance")
 }
 return amount(n.BigInt()),nil
}

// Check the supply AND all named accounts after each operation, using
// the same cache as applyBurn. These checks do not replace signer or
// governance authentication or prove every unrelated account unchanged.
func(k Keeper) checkBurnSettlement(c sdk.Context,supply sdkmath.Int,checks ...burnBalanceCheck)error{
 actual:=k.bank.GetSupply(c,k.config.Denom).Amount
 if actual.IsNil()||!actual.Equal(supply){return fmt.Errorf("burn settlement supply mismatch")}
 for _,check:=range checks{
  n,e:=k.burnAccountBalance(c,check.account,supply)
  if e!=nil{return e}
  if !n.Equal(check.expected){return fmt.Errorf("burn settlement account delta mismatch")}
 }
 return nil
}

// Debit the exact approved source, stage in the Monetary account, burn,
// then recheck the original source and the emptied staging account.
func(k Keeper) settleBurnDebit(c sdk.Context,source sdk.AccAddress,n sdkmath.Int,transfer func()error)(sdkmath.Int,error){
 zero:=sdkmath.ZeroInt()
 staging:=authtypes.NewModuleAddress(ModuleName)
 if bytes.Equal(source,staging){return zero,fmt.Errorf("burn source aliases staging account")}
 supply:=k.bank.GetSupply(c,k.config.Denom).Amount
 before,e:=k.burnAccountBalance(c,source,supply);if e!=nil{return zero,e}
 if before.LT(n){return zero,fmt.Errorf("unfunded burn source")}
 remaining:=before.Sub(n)
 if e=transfer();e!=nil{return zero,e}
 if e=k.checkBurnSettlement(c,supply,burnBalanceCheck{source,remaining},burnBalanceCheck{staging,n});e!=nil{return zero,e}
 if e=k.bank.BurnCoins(c,ModuleName,k.coins(n));e!=nil{return zero,e}
 if e=k.checkBurnSettlement(c,supply.Sub(n),burnBalanceCheck{source,remaining},burnBalanceCheck{staging,zero});e!=nil{return zero,e}
 return n,nil
}

func(k Keeper) BurnOwn(ctx sdk.Context,id string,authenticatedOwner sdk.AccAddress,n sdkmath.Int)error{
 if len(authenticatedOwner)!=20||n.IsNil()||!n.IsPositive(){return fmt.Errorf("invalid voluntary burn")}
 b,err:=k.settlement();if err!=nil{return err}
 _,err=k.applyBurn(ctx,"voluntary",id,func(c sdk.Context)(sdkmath.Int,error){
  return k.settleBurnDebit(c,authenticatedOwner,n,func()error{
   return b.SendCoinsFromAccountToModule(c,authenticatedOwner,ModuleName,k.coins(n))
  })
 })
 return err
}
func(k Keeper) SettleHumanity(ctx sdk.Context,id string,recipient sdk.AccAddress,n sdkmath.Int)error{
 if len(recipient)!=20||n.IsNil()||!n.IsPositive(){return fmt.Errorf("invalid humanity settlement")}
 b,err:=k.settlement();if err!=nil{return err}
 _,err=k.applyBurn(ctx,"humanity",id,func(c sdk.Context)(sdkmath.Int,error){
  zero:=sdkmath.ZeroInt()
  source:=ModuleName+"_humanity"
  sourceAddr,staging:=authtypes.NewModuleAddress(source),authtypes.NewModuleAddress(ModuleName)
  if bytes.Equal(recipient,sourceAddr)||bytes.Equal(recipient,staging){return zero,fmt.Errorf("humanity recipient aliases reserve or staging")}
  supply:=k.bank.GetSupply(c,k.config.Denom).Amount
  before,e:=k.burnAccountBalance(c,sourceAddr,supply);if e!=nil{return zero,e}
  receiver,e:=k.burnAccountBalance(c,recipient,supply);if e!=nil{return zero,e}
  if before.LT(n)||receiver.GT(supply.Sub(before)){return zero,fmt.Errorf("unfunded or invalid humanity balances")}
  burn:=n.QuoRaw(10);pay:=n.Sub(burn)
  credited:=receiver.Add(pay)
  if e=b.SendCoinsFromModuleToAccount(c,source,recipient,k.coins(pay));e!=nil{return zero,e}
  if e=k.checkBurnSettlement(c,supply,burnBalanceCheck{sourceAddr,before.Sub(pay)},burnBalanceCheck{recipient,credited},burnBalanceCheck{staging,zero});e!=nil{return zero,e}
  remaining:=before.Sub(n)
  if burn.IsPositive(){
   if e=k.bank.SendCoinsFromModuleToModule(c,source,ModuleName,k.coins(burn));e!=nil{return zero,e}
   if e=k.checkBurnSettlement(c,supply,burnBalanceCheck{sourceAddr,remaining},burnBalanceCheck{recipient,credited},burnBalanceCheck{staging,burn});e!=nil{return zero,e}
   if e=k.bank.BurnCoins(c,ModuleName,k.coins(burn));e!=nil{return zero,e}
  }
  if e=k.checkBurnSettlement(c,supply.Sub(burn),burnBalanceCheck{sourceAddr,remaining},burnBalanceCheck{recipient,credited},burnBalanceCheck{staging,zero});e!=nil{return zero,e}
  return burn,nil
 })
 return err
}
// BurnApprovedModuleFunds is for an already-approved fee or governance
// settlement. It does NOT decide which deposits/fees are forfeitable.
func(k Keeper) BurnApprovedModuleFunds(ctx sdk.Context,id,source string,n sdkmath.Int)error{
 if (source!=govtypes.ModuleName&&source!=authtypes.FeeCollectorName)||n.IsNil()||!n.IsPositive(){return fmt.Errorf("invalid approved module burn")}
 _,err:=k.applyBurn(ctx,source,id,func(c sdk.Context)(sdkmath.Int,error){
  return k.settleBurnDebit(c,authtypes.NewModuleAddress(source),n,func()error{
   return k.bank.SendCoinsFromModuleToModule(c,source,ModuleName,k.coins(n))
  })
 })
 return err
}
