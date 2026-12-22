package keeper

import(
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
func(k Keeper) BurnOwn(ctx sdk.Context,id string,authenticatedOwner sdk.AccAddress,n sdkmath.Int)error{
 if len(authenticatedOwner)!=20||n.IsNil()||!n.IsPositive(){return fmt.Errorf("invalid voluntary burn")}
 b,err:=k.settlement();if err!=nil{return err}
 _,err=k.applyBurn(ctx,"voluntary",id,func(c sdk.Context)(sdkmath.Int,error){
  if err:=b.SendCoinsFromAccountToModule(c,authenticatedOwner,ModuleName,k.coins(n));err!=nil{return sdkmath.ZeroInt(),err}
  return n,k.bank.BurnCoins(c,ModuleName,k.coins(n))
 })
 return err
}
func(k Keeper) SettleHumanity(ctx sdk.Context,id string,recipient sdk.AccAddress,n sdkmath.Int)error{
 if len(recipient)!=20||n.IsNil()||!n.IsPositive(){return fmt.Errorf("invalid humanity settlement")}
 b,err:=k.settlement();if err!=nil{return err}
 _,err=k.applyBurn(ctx,"humanity",id,func(c sdk.Context)(sdkmath.Int,error){
  source:=ModuleName+"_humanity"
  if k.balance(c,source).LT(n){return sdkmath.ZeroInt(),fmt.Errorf("unfunded humanity settlement")}
  burn:=n.QuoRaw(10);pay:=n.Sub(burn)
  if err:=b.SendCoinsFromModuleToAccount(c,source,recipient,k.coins(pay));err!=nil{return sdkmath.ZeroInt(),err}
  if burn.IsPositive(){
   if err:=k.bank.SendCoinsFromModuleToModule(c,source,ModuleName,k.coins(burn));err!=nil{return sdkmath.ZeroInt(),err}
   if err:=k.bank.BurnCoins(c,ModuleName,k.coins(burn));err!=nil{return sdkmath.ZeroInt(),err}
  }
  return burn,nil
 })
 return err
}
// BurnApprovedModuleFunds is for an already-approved fee or governance
// settlement. It does NOT decide which deposits/fees are forfeitable.
func(k Keeper) BurnApprovedModuleFunds(ctx sdk.Context,id,source string,n sdkmath.Int)error{
 if (source!=govtypes.ModuleName&&source!=authtypes.FeeCollectorName)||n.IsNil()||!n.IsPositive(){return fmt.Errorf("invalid approved module burn")}
 _,err:=k.applyBurn(ctx,source,id,func(c sdk.Context)(sdkmath.Int,error){
  if err:=k.bank.SendCoinsFromModuleToModule(c,source,ModuleName,k.coins(n));err!=nil{return sdkmath.ZeroInt(),err}
  return n,k.bank.BurnCoins(c,ModuleName,k.coins(n))
 })
 return err
}
