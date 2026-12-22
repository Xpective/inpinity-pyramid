package keeper

import(
 "fmt"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)
// AllocateValidatorReward transfers exactly the current ordinal's validator
// share into SDK distribution, then invokes a privileged F1 adapter in
// the same cache. The adapter must allocate this amount using an approved
// validator/vote rule. This is not a public message or automatic hook.
func(k Keeper) AllocateValidatorReward(ctx sdk.Context,allocate func(sdk.Context,sdk.Coins)error)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return err}
 if allocate==nil||!k.currentOrdinal(cache,s)||s.Ordinal==0{return fmt.Errorf("invalid validator reward context")}
 if err=k.invariant(cache,s);err!=nil{return err}
 key:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",s.Ordinal))
 store:=cache.KVStore(k.key)
 if store.Has(key){return fmt.Errorf("validator reward replay")}
 previous:=monetary.Project(s.Ordinal-1,s.Genesis.BigInt())
 gross:=s.Gross.Sub(amount(previous.Gross))
 if gross.IsNegative(){return fmt.Errorf("invalid reward delta")}
 n:=amount(monetary.Split(gross.BigInt())["validators"])
 source:=ModuleName+"_validators"
 before:=k.balance(cache,source)
 distrBefore:=k.balance(cache,distrtypes.ModuleName)
 if before.LT(n){return fmt.Errorf("unfunded validator reserve")}
 if n.IsPositive(){
  coins:=k.coins(n)
  if err=k.bank.SendCoinsFromModuleToModule(cache,source,distrtypes.ModuleName,coins);err!=nil{return err}
  if err=allocate(cache,coins);err!=nil{return err}
 }
 if !k.balance(cache,source).Equal(before.Sub(n))||!k.balance(cache,distrtypes.ModuleName).Equal(distrBefore.Add(n)){return fmt.Errorf("distribution balance mismatch")}
 if err=k.invariant(cache,s);err!=nil{return err}
 store.Set(key,[]byte(n.String()));write();return nil
}
// ValidatorRewardAllocated reports the persistently recorded allocation.
func(k Keeper) ValidatorRewardAllocated(ctx sdk.Context,ordinal uint64)(sdkmath.Int,error){
 if err:=k.checkContext(ctx);err!=nil{return sdkmath.ZeroInt(),err}
 raw:=ctx.KVStore(k.key).Get([]byte(fmt.Sprintf("validator-reward/v1/%020d",ordinal)))
 n,ok:=sdkmath.NewIntFromString(string(raw));if !ok||n.IsNegative(){return sdkmath.ZeroInt(),fmt.Errorf("unknown allocation")}
 return n,nil
}
