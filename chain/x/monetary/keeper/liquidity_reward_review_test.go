package keeper

import (
    "testing"

    sdkmath "cosmossdk.io/math"
    dbm "github.com/cosmos/cosmos-db"
    "github.com/stretchr/testify/require"
    "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

func TestLiquidityRewardReviewReadOnly(t *testing.T) {
    for _, nearCap := range []bool{false,true} {
        db := dbm.NewMemDB()
        k,b,ctx,_ := open(t,db,false)
        genesis := sdkmath.ZeroInt()
        if nearCap { genesis = capAmount().SubRaw(31) }
        b.write(ctx,"supply",genesis)
        require.NoError(t,k.Init(ctx,genesis))
        capacity,err := monetary.Parse("14900000000")
        require.NoError(t,err)
        _,err = k.ReviewLiquidityReward(ctx,amount(capacity))
        require.Error(t,err)
        ctx=ctx.WithBlockHeight(2)
        require.NoError(t,k.EmitBlock(ctx))
        before,err:=k.State(ctx)
        require.NoError(t,err)
        supply:=b.read(ctx,"supply")
        validator:=k.balance(ctx,ModuleName+"_validators")
        for _,limit:=range []sdkmath.Int{amount(capacity),sdkmath.NewInt(11),sdkmath.ZeroInt()} {
            r,err:=k.ReviewLiquidityReward(ctx,limit)
            require.NoError(t,err)
            require.Equal(t,uint64(1),r.Ordinal)
            require.Equal(t,validator,r.ValidatorAllocation)
            require.Equal(t,r.ValidatorAllocation,r.CandidateF1.Add(r.CandidateLongTerm).Add(r.CandidateHybrid).Add(r.CandidateMatching))
            require.Equal(t,limit,r.RemainingAllocationCapacity.Add(r.CandidateLongTerm).Add(r.CandidateHybrid).Add(r.CandidateMatching))
            if !nearCap && limit.Equal(amount(capacity)) {
                h,_:=monetary.Parse("0.45")
                require.Equal(t,amount(h),r.CandidateHybrid)
            }
        }
        _,err=k.ReviewLiquidityReward(ctx.WithBlockHeight(3),amount(capacity))
        require.Error(t,err)
        _,err=k.ReviewLiquidityReward(ctx.WithChainID("wrong"),amount(capacity))
        require.Error(t,err)
        _,err=k.ReviewLiquidityReward(ctx,sdkmath.NewInt(-1))
        require.Error(t,err)
        cache,_:=ctx.CacheContext()
        b.write(cache,"supply",supply.AddRaw(1))
        _,err=k.ReviewLiquidityReward(cache,amount(capacity))
        require.Error(t,err)
        after,err:=k.State(ctx)
        require.NoError(t,err)
        require.Equal(t,before,after)
        require.Equal(t,supply,b.read(ctx,"supply"))
        require.Equal(t,validator,k.balance(ctx,ModuleName+"_validators"))
        if nearCap {
            ctx=ctx.WithBlockHeight(3)
            require.NoError(t,k.EmitBlock(ctx))
            r,err:=k.ReviewLiquidityReward(ctx,amount(capacity))
            require.NoError(t,err)
            require.True(t,r.Issued.IsZero())
            require.True(t,r.CandidateHybrid.IsZero())
        }
        require.NoError(t,db.Close())
    }
}
