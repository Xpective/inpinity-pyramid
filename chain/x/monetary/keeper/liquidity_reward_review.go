package keeper

import (
    "fmt"

    sdkmath "cosmossdk.io/math"
    sdk "github.com/cosmos/cosmos-sdk/types"
    "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// LiquidityRewardReview is a read-only candidate derived from the verified
// current monetary settlement. It does NOT represent funded vault coins,
// a historical membership proof, or authority to divert validator rewards.
type LiquidityRewardReview struct {
    ChainID, Root, Denom string
    Height int64
    Ordinal uint64
    Issued, ValidatorAllocation sdkmath.Int
    CandidateF1, CandidateLongTerm, CandidateHybrid, CandidateMatching sdkmath.Int
    RemainingAllocationCapacity sdkmath.Int
}

// ReviewLiquidityReward checks the existing bank/monetary invariant and
// computes a hypothetical variant-A allocation for this ordinal only.
// The capacity input is explicitly a review assumption, NOT trusted state.
// No store writes, bank sends, permission changes or Msg registration.
func (k Keeper) ReviewLiquidityReward(ctx sdk.Context, capacity sdkmath.Int) (LiquidityRewardReview, error) {
    var out LiquidityRewardReview
    limit, _ := monetary.Parse("14900000000")
    if capacity.IsNil() || capacity.IsNegative() || capacity.GT(amount(limit)) {
        return out, fmt.Errorf("invalid review allocation capacity")
    }
    settlement, err := k.VerifyBlockSettlement(ctx)
    if err != nil {
        return out, err
    }
    if settlement.Ordinal == 0 {
        return out, fmt.Errorf("no completed reward ordinal")
    }
    s, err := k.State(ctx)
    if err != nil {
        return out, err
    }
    before := monetary.Project(s.Ordinal-1, s.Genesis.BigInt())
    issued := settlement.Gross.Sub(amount(before.Gross))
    v := amount(monetary.Split(issued.BigInt())["validators"])
    liquidity := v.MulRaw(5).QuoRaw(100)
    if liquidity.GT(capacity) {
        liquidity = capacity
    }
    hybrid := liquidity.MulRaw(20).QuoRaw(100)
    matching := liquidity.MulRaw(10).QuoRaw(100)
    return LiquidityRewardReview{
        ChainID: k.config.ChainID, Root: k.config.Root, Denom: k.config.Denom,
        Height: settlement.Height, Ordinal: settlement.Ordinal,
        Issued: issued, ValidatorAllocation: v,
        CandidateF1: v.Sub(liquidity), CandidateLongTerm: liquidity.Sub(hybrid).Sub(matching),
        CandidateHybrid: hybrid, CandidateMatching: matching,
        RemainingAllocationCapacity: capacity.Sub(liquidity),
    }, nil
}
