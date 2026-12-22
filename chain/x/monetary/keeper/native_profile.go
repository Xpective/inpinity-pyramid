package keeper

import(
 "context"
 "fmt"
 "sort"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
)

// NativeProfileVersion labels the proposed native module contract. It
// does not select a release profile in the ordinary chaind application.
const NativeProfileVersion="inpinity.native-profile.candidate.v1"
type ModuleAccounts interface{
 GetModuleAccount(context.Context,string)sdk.ModuleAccountI
}
func(k Keeper) nativeParameters(ctx sdk.Context)error{
 if err:=k.checkContext(ctx);err!=nil{return err}
 if k.config.Denom!="uinpi"||!sdk.DefaultPowerReduction.Equal(sdkmath.NewInt(1000000000000000000)){
  return fmt.Errorf("native denomination or power reduction mismatch")
 }
 return nil
}
// InitNative validates the exact monetary permissions and removes any
// expectation of legacy mint permission before opening the ledger.
func(k Keeper) InitNative(ctx sdk.Context,accounts ModuleAccounts)error{
 if err:=k.nativeParameters(ctx);err!=nil{return err}
 if accounts==nil{return fmt.Errorf("module accounts unavailable")}
 cache,write:=ctx.CacheContext()
 plan:=PermissionPlan()
 names:=make([]string,0,len(plan));for name:=range plan{names=append(names,name)};sort.Strings(names)
 for _,name:=range names{
  acc:=accounts.GetModuleAccount(cache,name)
  if acc==nil{return fmt.Errorf("missing native module account: %s",name)}
  got:=append([]string{},acc.GetPermissions()...);want:=append([]string{},plan[name]...)
  sort.Strings(got);sort.Strings(want)
  if len(got)!=len(want){return fmt.Errorf("native module permissions: %s",name)}
  for i:=range got{if got[i]!=want[i]{return fmt.Errorf("native module permissions: %s",name)}}
 }
 legacy:=accounts.GetModuleAccount(cache,"mint")
 if legacy==nil||len(legacy.GetPermissions())!=0{return fmt.Errorf("legacy mint authority not disabled")}
 if err:=k.Init(cache,k.bank.GetSupply(cache,k.config.Denom).Amount);err!=nil{return err}
 write();return nil
}
// SettleNativeBlock is the shared native MintFn candidate, replacing the
// inline overlay callback. Both emission and actual F1 allocation succeed
// or roll back together. The normal daemon never calls this function.
func(k Keeper) SettleNativeBlock(ctx sdk.Context,staking VotingStaking,distribution VotingDistribution)error{
 if err:=k.nativeParameters(ctx);err!=nil{return err}
 cache,write:=ctx.CacheContext()
 if err:=k.EmitBlock(cache);err!=nil{return err}
 if err:=k.AllocateDecidedCommit(cache,staking,distribution);err!=nil{return err}
 if _,err:=k.ProcessRarityExpiries(cache,NativeExpiryBatch);err!=nil{return err}
 write();return nil
}
