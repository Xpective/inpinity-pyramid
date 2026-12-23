package keeper

import (
 "encoding/json"
 "fmt"
 "testing"

 dbm "github.com/cosmos/cosmos-db"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Test-only adapter: fixed fixture bank accounts in the same SDK cache.
// No real BankKeeper, module permissions or application registration.
const reviewBudgetKey = "fixture/liquidity-funding/v2"
const reviewVault = "fixture_hybrid_vault"
const reviewLong = "fixture_long_vault"
const reviewMatching = "fixture_matching_vault"

type budgetReviewRecord struct {
 Policy monetary.LiquidityBudgetPolicy
 State monetary.LiquidityFundingState
}

func reviewBalances(b fixtureBank,ctx sdk.Context)monetary.LiquidityFundingBalances{
 return monetary.LiquidityFundingBalances{
  Validators:b.read(ctx,bankKey(ModuleName+"_validators")).String(),
  LongTerm:b.read(ctx,bankKey(reviewLong)).String(),
  Hybrid:b.read(ctx,bankKey(reviewVault)).String(),
  Matching:b.read(ctx,bankKey(reviewMatching)).String(),
  Supply:b.read(ctx,"supply").String(),
 }
}

// initialCapacity and policy are test constants independent of restored
// state. Actual current reward is derived from keeper settlement.
func fixtureCredit(k Keeper,b fixtureBank,ctx sdk.Context,p monetary.LiquidityBudgetPolicy,initialCapacity string,fail bool)(budgetReviewRecord,error){
 cache,write:=ctx.CacheContext()
 var rec budgetReviewRecord
 raw:=cache.KVStore(k.key).Get([]byte(reviewBudgetKey))
 if raw==nil {
  s,e:=monetary.NewLiquidityFundingState(initialCapacity);if e!=nil{return rec,e}
  rec=budgetReviewRecord{p,s}
 }else if err:=json.Unmarshal(raw,&rec);err!=nil{return rec,err}
 if rec.Policy!=p{return rec,fmt.Errorf("policy changed")}
 cap,ok:=sdkmath.NewIntFromString(rec.State.RemainingCapacity);if !ok{return rec,fmt.Errorf("invalid restored cap")}
 reward,err:=k.ReviewLiquidityReward(cache,cap);if err!=nil{return rec,err}
 before:=reviewBalances(b,cache)
 if err=monetary.ValidateLiquidityFundingRecovery(p,rec.State,initialCapacity,reward.Ordinal-1,before);err!=nil{return rec,err}
 source:=bankKey(ModuleName+"_validators")
 for i,item:=range []struct{name string;value sdkmath.Int}{
  {reviewLong,reward.CandidateLongTerm},{reviewVault,reward.CandidateHybrid},{reviewMatching,reward.CandidateMatching},
 }{
  current:=b.read(cache,source)
  if current.LT(item.value){return rec,fmt.Errorf("unbacked fixture")}
  target:=bankKey(item.name)
  b.write(cache,source,current.Sub(item.value))
  b.write(cache,target,b.read(cache,target).Add(item.value))
  if fail&&i==0{return rec,fmt.Errorf("injected fixture transfer failure")}
 }
 after:=reviewBalances(b,cache)
 next,err:=monetary.ReconcileLiquidityFunding(p,rec.State,reward.Ordinal,reward.ValidatorAllocation.String(),before,after)
 if err!=nil{return rec,err}
 if err=monetary.ValidateLiquidityFundingRecovery(p,next,initialCapacity,reward.Ordinal,after);err!=nil{return rec,err}
 rec.State=next
 raw,err=json.Marshal(rec);if err!=nil{return rec,err}
 cache.KVStore(k.key).Set([]byte(reviewBudgetKey),raw)
 write();return rec,nil
}

func TestLiquidityBudgetSDKFixtureRecovery(t *testing.T){
 dir:=t.TempDir()
 db,err:=dbm.NewGoLevelDB("liquidity-review",dir,nil);require.NoError(t,err)
 k,b,ctx,ms:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 burst,_:=monetary.Parse("3141")
 p:=monetary.LiquidityBudgetPolicy{Burst:burst.String(),PerTx:burst.String()}
 capacity,_:=monetary.Parse("14900000000")
 initial:=capacity.String()
 before:=reviewBalances(b,ctx)
 _,err=fixtureCredit(k,b,ctx,p,initial,true);require.Error(t,err)
 require.Equal(t,before,reviewBalances(b,ctx))
 require.False(t,ctx.KVStore(k.key).Has([]byte(reviewBudgetKey)))
 rec,err:=fixtureCredit(k,b,ctx,p,initial,false);require.NoError(t,err)
 require.Equal(t,"1575000000000000000",rec.State.LongFunded)
 require.Equal(t,"450000000000000000",rec.State.Budget.Balance)
 require.Equal(t,"225000000000000000",rec.State.MatchingFunded)
 require.Equal(t,"42750000000000000000",reviewBalances(b,ctx).Validators)
 require.Equal(t,before.Supply,reviewBalances(b,ctx).Supply)
 _,err=fixtureCredit(k,b,ctx,p,initial,false);require.Error(t,err)
 id:=ms.Commit();require.NoError(t,db.Close())
 db,err=dbm.NewGoLevelDB("liquidity-review",dir,nil);require.NoError(t,err);defer db.Close()
 k,b,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(2)
 _,err=fixtureCredit(k,b,ctx,p,initial,false);require.Error(t,err)
 require.NoError(t,monetary.ValidateLiquidityFundingRecovery(p,rec.State,initial,1,reviewBalances(b,ctx)))
 // Existing Monetary schema migration preserves the separate test record
 // and all bank balances; no production import or upgrade is authorized.
 ctx=ctx.WithBlockHeight(3)
 rawBefore:=append([]byte(nil),ctx.KVStore(k.key).Get([]byte(reviewBudgetKey))...)
 balances:=reviewBalances(b,ctx)
 require.NoError(t,k.MigrateV1ToV2(ctx,3))
 require.NoError(t,k.RequireStateV2(ctx))
 require.Equal(t,rawBefore,ctx.KVStore(k.key).Get([]byte(reviewBudgetKey)))
 require.Equal(t,balances,reviewBalances(b,ctx))
 require.Error(t,k.MigrateV1ToV2(ctx,3))
 require.NoError(t,k.EmitBlock(ctx))
 rec2,err:=fixtureCredit(k,b,ctx,p,initial,false);require.NoError(t,err)
 require.Equal(t,uint64(2),rec2.State.Budget.Ordinal)
 require.Equal(t,"900000000000000000",rec2.State.Budget.Balance)
 require.Equal(t,"3150000000000000000",rec2.State.LongFunded)
 require.Equal(t,"450000000000000000",rec2.State.MatchingFunded)
 require.Equal(t,"85500000000000000000",reviewBalances(b,ctx).Validators)
 _,err=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
}

func TestLiquidityBudgetSDKFixtureCapTail(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 p:=monetary.LiquidityBudgetPolicy{Burst:"100",PerTx:"100"}
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 rec,err:=fixtureCredit(k,b,ctx,p,"11",false);require.NoError(t,err)
 require.Equal(t,"0",rec.State.RemainingCapacity)
 require.Equal(t,"8",rec.State.LongFunded)
 require.Equal(t,"2",rec.State.Budget.Balance)
 require.Equal(t,"1",rec.State.MatchingFunded)
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
 rec2,err:=fixtureCredit(k,b,ctx,p,"11",false);require.NoError(t,err)
 require.Equal(t,uint64(2),rec2.State.Budget.Ordinal)
 require.Equal(t,rec.State.Budget.Funded,rec2.State.Budget.Funded)
 require.Equal(t,rec.State.LongFunded,rec2.State.LongFunded)
 require.Equal(t,rec.State.MatchingFunded,rec2.State.MatchingFunded)
}
