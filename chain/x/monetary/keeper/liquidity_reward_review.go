package keeper

import (
    "fmt"
    "encoding/json"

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
    return reviewLiquidityRewardFromState(k.config, settlement, s, capacity)
}

// ReviewLiquidityRewardProof derives the same hypothetical allocation from
// committed monetary ledger, bank supply and Rarity reserve memberships.
// The caller must independently authenticate the AppHash, config, height,
// schema version and remaining capacity. It proves no vault transfer,
// actual validator credit, claim or right to redirect any native rewards.
func ReviewLiquidityRewardProof(root []byte, c Config, height int64, version uint64,
    p MonetaryStateProof, capacity sdkmath.Int) (LiquidityRewardReview, error) {
    var out LiquidityRewardReview
    settlement, err := VerifyNativeMonetaryMembershipsVersion(root, c, height, version, p)
    if err != nil { return out, err }
    var s State
    if version == 1 {
        if err = json.Unmarshal(p.Ledger.Value, &s); err != nil { return out, err }
    } else {
        var env stateEnvelope
        if err = json.Unmarshal(p.Ledger.Value, &env); err != nil { return out, err }
        s = env.State
    }
    return reviewLiquidityRewardFromState(c, settlement, s, capacity)
}

// Shared calculation only: the cap is an explicit assumption, not a
// persisted funding balance. The planned Genesis ceiling is separately
// enforced by the planned-policy/funding owner when that exists.
func reviewLiquidityRewardFromState(c Config, settlement BlockSettlement, s State,
    capacity sdkmath.Int) (LiquidityRewardReview, error) {
    var out LiquidityRewardReview
    limit, _ := monetary.Parse("14900000000")
    if capacity.IsNil() || capacity.IsNegative() || capacity.GT(amount(limit)) {
        return out, fmt.Errorf("invalid review allocation capacity")
    }
    if s.Ordinal == 0 || s.Ordinal != settlement.Ordinal || s.Config != c {
        return out, fmt.Errorf("reward review state mismatch")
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
        ChainID: c.ChainID, Root: c.Root, Denom: c.Denom,
        Height: settlement.Height, Ordinal: settlement.Ordinal,
        Issued: issued, ValidatorAllocation: v,
        CandidateF1: v.Sub(liquidity), CandidateLongTerm: liquidity.Sub(hybrid).Sub(matching),
        CandidateHybrid: hybrid, CandidateMatching: matching,
        RemainingAllocationCapacity: capacity.Sub(liquidity),
    }, nil
}
