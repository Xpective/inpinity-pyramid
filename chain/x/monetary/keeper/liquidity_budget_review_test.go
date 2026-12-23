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

// Test-only adapter: no real BankKeeper, module permissions or app wiring.
// The source is the validator bucket of the isolated emission fixture.
// No caller-supplied reward amount or arbitrary funding is accepted.
const reviewBudgetKey = "fixture/liquidity-budget/v1"
const reviewVault = "fixture_hybrid_vault"

type budgetReviewRecord struct {
 Policy monetary.LiquidityBudgetPolicy
 State monetary.LiquidityBudgetState
 Capacity sdkmath.Int
}
func fixtureCredit(k Keeper,b fixtureBank,ctx sdk.Context,p monetary.LiquidityBudgetPolicy,fail bool)(budgetReviewRecord,error){
 cache,write:=ctx.CacheContext()
 var rec budgetReviewRecord
 raw:=cache.KVStore(k.key).Get([]byte(reviewBudgetKey))
 if raw==nil {
  cap,_:=monetary.Parse("14900000000")
  rec=budgetReviewRecord{p,monetary.NewLiquidityBudget(),amount(cap)}
 }else if err:=json.Unmarshal(raw,&rec);err!=nil{return rec,err}
 if rec.Policy!=p{return rec,fmt.Errorf("policy changed")}
 r,err:=k.ReviewLiquidityReward(cache,rec.Capacity);if err!=nil{return rec,err}
 next,err:=rec.State.Fund(p,r.Ordinal,r.CandidateHybrid.String());if err!=nil{return rec,err}
 source:=bankKey(ModuleName+"_validators");target:=bankKey(reviewVault)
 before:=b.read(cache,source);vault:=b.read(cache,target);supply:=b.read(cache,"supply")
 if vault.String()!=rec.State.Balance||before.LT(r.CandidateHybrid){return rec,fmt.Errorf("unbacked fixture")}
 b.write(cache,source,before.Sub(r.CandidateHybrid))
 if fail{return rec,fmt.Errorf("injected fixture transfer failure")}
 b.write(cache,target,vault.Add(r.CandidateHybrid))
 if !b.read(cache,"supply").Equal(supply)||b.read(cache,target).String()!=next.Balance||
    !b.read(cache,source).Equal(before.Sub(r.CandidateHybrid)){return rec,fmt.Errorf("bank delta mismatch")}
 rec.State=next;rec.Capacity=r.RemainingAllocationCapacity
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
 before:=b.read(ctx,bankKey(ModuleName+"_validators"))
 supply:=b.read(ctx,"supply")
 _,err=fixtureCredit(k,b,ctx,p,true);require.Error(t,err)
 require.Equal(t,before,b.read(ctx,bankKey(ModuleName+"_validators")))
 require.False(t,ctx.KVStore(k.key).Has([]byte(reviewBudgetKey)))
 rec,err:=fixtureCredit(k,b,ctx,p,false);require.NoError(t,err)
 h,_:=monetary.Parse("0.45")
 require.Equal(t,h.String(),rec.State.Balance)
 require.Equal(t,amount(h),b.read(ctx,bankKey(reviewVault)))
 require.Equal(t,supply,b.read(ctx,"supply"))
 _,err=fixtureCredit(k,b,ctx,p,false);require.Error(t,err)
 id:=ms.Commit();require.NoError(t,db.Close())
 db,err=dbm.NewGoLevelDB("liquidity-review",dir,nil);require.NoError(t,err);defer db.Close()
 k,b,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(2)
 _,err=fixtureCredit(k,b,ctx,p,false);require.Error(t,err)
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
 rec2,err:=fixtureCredit(k,b,ctx,p,false);require.NoError(t,err)
 require.Equal(t,uint64(2),rec2.State.Ordinal)
 require.Equal(t,amount(h).MulRaw(2).String(),rec2.State.Balance)
 require.Equal(t,rec2.State.Balance,b.read(ctx,bankKey(reviewVault)).String())
 _,err=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
}
