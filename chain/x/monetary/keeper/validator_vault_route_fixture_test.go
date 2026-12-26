package keeper

import (
 "encoding/json"
 "fmt"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

type fixtureValidatorRoute struct {
 Ordinal uint64
 Funding monetary.LiquidityFundingState
 Plan monetary.LiquiditySeedReview
}

// Test-only adapter using the existing fixture bank (not actual SDK
// Distribution keeper). Both vault funding and net reward transfer
// share one parent cache. A private sentinel blocks the old full-share
// writer in this fixture; it is deliberately not a production schema.
func routeValidatorVaultFixture(k Keeper,b fixtureBank,ctx sdk.Context,p monetary.LiquidityBudgetPolicy,capacity string,lateFailure bool)(fixtureValidatorRoute,error){
 var empty fixtureValidatorRoute
 cache,write:=ctx.CacheContext()
 settled,err:=k.VerifyBlockSettlement(cache);if err!=nil{return empty,err}
 ordinal:=settled.Ordinal
 marker:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",ordinal))
 routeKey:=[]byte(fmt.Sprintf("fixture/validator-route/v1/%020d",ordinal))
 store:=cache.KVStore(k.key)
 if store.Has(marker)||store.Has(routeKey){return empty,fmt.Errorf("validator route already settled")}
 state,err:=k.State(cache);if err!=nil{return empty,err}
 gross:=state.Gross.Sub(amount(monetary.Project(ordinal-1,state.Genesis.BigInt()).Gross))
 before:=monetary.ValidatorVaultRouteBalances{Funding:reviewBalances(b,cache),Distribution:b.read(cache,bankKey(distrtypes.ModuleName)).String()}
 var prior monetary.LiquidityFundingState
 if raw:=store.Get([]byte(reviewBudgetKey));raw!=nil{
  var r budgetReviewRecord
  if err=json.Unmarshal(raw,&r);err!=nil{return empty,err};prior=r.State
 }else{
  prior,err=monetary.NewLiquidityFundingState(capacity);if err!=nil{return empty,err}
 }
 plan,err:=monetary.ReviewLiquiditySeed(gross.String(),monetary.Split(gross.BigInt())["validators"].String(),prior.RemainingCapacity,false);if err!=nil{return empty,err}
 funded,err:=fixtureCredit(k,b,cache,p,capacity,false);if err!=nil{return empty,err}
 net,ok:=sdkmath.NewIntFromString(plan.ValidatorNet);if !ok{return empty,fmt.Errorf("net reward")}
 source,target:=bankKey(ModuleName+"_validators"),bankKey(distrtypes.ModuleName)
 if b.read(cache,source).LT(net){return empty,fmt.Errorf("unfunded net reward")}
 b.write(cache,source,b.read(cache,source).Sub(net))
 b.write(cache,target,b.read(cache,target).Add(net))
 after:=monetary.ValidatorVaultRouteBalances{Funding:reviewBalances(b,cache),Distribution:b.read(cache,target).String()}
 verified,expected,err:=monetary.ReconcileValidatorVaultRouting(p,prior,ordinal,gross.String(),plan.ValidatorAllocation,before,after)
 if err!=nil{return empty,err}
 if verified!=funded.State||expected!=plan{return empty,fmt.Errorf("route accounting disagreement")}
 if err=k.invariant(cache,state);err!=nil{return empty,err}
 result:=fixtureValidatorRoute{Ordinal:ordinal,Funding:verified,Plan:plan}
 raw,err:=json.Marshal(result);if err!=nil{return empty,err}
 store.Set(routeKey,raw)
 // Not a V1 numeric allocation proof. Legacy writer sees occupied
 // key; legacy reader must fail instead of certifying a full payout.
 store.Set(marker,[]byte("private-routed"))
 if lateFailure{return empty,fmt.Errorf("late validator route failure")}
 write();return result,nil
}

func TestValidatorVaultAtomicRouteFixture(t *testing.T){
 for _,capacity:=range []string{"100000000000000000000","11","0"}{
  t.Run(capacity,func(t *testing.T){
   dir:=t.TempDir();db,err:=dbm.NewGoLevelDB("route-review",dir,nil);require.NoError(t,err)
   k,b,ctx,ms:=open(t,db,false);require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
   p:=monetary.LiquidityBudgetPolicy{Burst:"1000000000000000000",PerTx:"1000000000000000000"}
   ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
   before:=reviewBalances(b,ctx)
   _,err=routeValidatorVaultFixture(k,b,ctx,p,capacity,true);require.Error(t,err)
   require.Equal(t,before,reviewBalances(b,ctx));require.True(t,b.read(ctx,bankKey(distrtypes.ModuleName)).IsZero())
   require.False(t,ctx.KVStore(k.key).Has([]byte(reviewBudgetKey)))
   result,err:=routeValidatorVaultFixture(k,b,ctx,p,capacity,false);require.NoError(t,err)
   require.Equal(t,"45000000000000000000",result.Plan.ValidatorAllocation)
   require.Equal(t,"0",reviewBalances(b,ctx).Validators)
   require.Equal(t,before.Supply,reviewBalances(b,ctx).Supply)
   require.Equal(t,result.Plan.ValidatorNet,b.read(ctx,bankKey(distrtypes.ModuleName)).String())
   prior,err:=monetary.NewLiquidityFundingState(capacity);require.NoError(t,err)
   observed:=monetary.ValidatorVaultRouteBalances{Funding:reviewBalances(b,ctx),Distribution:b.read(ctx,bankKey(distrtypes.ModuleName)).String()}
   start:=monetary.ValidatorVaultRouteBalances{Funding:before,Distribution:"0"}
   for _,bad:=range []monetary.ValidatorVaultRouteBalances{
    {Funding:observed.Funding,Distribution:"0"},
    {Funding:observed.Funding,Distribution:result.Plan.ValidatorAllocation+"1"},
   }{
    unchanged,_,e:=monetary.ReconcileValidatorVaultRouting(p,prior,1,result.Plan.Gross,result.Plan.ValidatorAllocation,start,bad);require.Error(t,e);require.Equal(t,prior,unchanged)
   }
   bad:=observed;bad.Funding.Supply="0"
   _,_,err=monetary.ReconcileValidatorVaultRouting(p,prior,1,result.Plan.Gross,result.Plan.ValidatorAllocation,start,bad);require.Error(t,err)
   if capacity=="11"{require.Equal(t,"8",result.Plan.LongTerm);require.Equal(t,"2",result.Plan.Hybrid);require.Equal(t,"1",result.Plan.Matching)}
   if capacity=="0"{require.Equal(t,"0",result.Plan.Vault)}
   _,err=routeValidatorVaultFixture(k,b,ctx,p,capacity,false);require.Error(t,err)
   require.ErrorContains(t,k.AllocateValidatorReward(ctx,func(sdk.Context,sdk.Coins)error{return nil}),"replay")
   _,err=k.ValidatorRewardAllocated(ctx,1);require.Error(t,err)
   committed:=ms.Commit();require.NoError(t,db.Close())
   db,err=dbm.NewGoLevelDB("route-review",dir,nil);require.NoError(t,err);defer db.Close()
   k,b,ctx,ms=open(t,db,false);require.Equal(t,committed,ms.LastCommitID());ctx=ctx.WithBlockHeight(2)
   _,err=routeValidatorVaultFixture(k,b,ctx,p,capacity,false);require.Error(t,err)
   ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
   second,err:=routeValidatorVaultFixture(k,b,ctx,p,capacity,false);require.NoError(t,err)
   require.Equal(t,uint64(2),second.Funding.Budget.Ordinal);require.Equal(t,"0",reviewBalances(b,ctx).Validators)
   if capacity=="11"||capacity=="0"{require.Equal(t,"0",second.Plan.Vault);require.Equal(t,second.Plan.ValidatorAllocation,second.Plan.ValidatorNet)}
   _,err=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
  })
 }
}
