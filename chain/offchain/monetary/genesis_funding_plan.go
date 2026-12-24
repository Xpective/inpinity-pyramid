package monetary

import (
 "fmt"
 "math/big"
)

// Owner-selected target for a future fresh Genesis; not a Genesis file,
// allocation approval, mint operation or live release permission.
const PlannedGenesisUnits = "133029919700542365143803014"
const PlannedLiquidityPolicyVersion = "inpinity.liquidity-policy.review.v2"

type GenesisFundingPlan struct {
 GenesisTotal, ScheduledEmission, GrossCap, LiquidityCap string
 GenesisCapReservation, RemainingLiquidityCapacity string
 InitialMatchingCeiling, UnallocatedAboveMatchingCeiling string
 ProductionAuthorized bool
}

// Reserve the entire planned Genesis amount against the protocol liquidity
// cap conservatively until the actual bonded and custody allocations are
// reconciled. This is a cap reservation, NOT a bank balance or an LP asset.
func PlannedGenesisFunding() (GenesisFundingPlan,error) {
 var empty GenesisFundingPlan
 scheduled := Project(^uint64(0),new(big.Int)).Gross
 target := new(big.Int).Sub(capUnits,scheduled)
 if target.String()!=PlannedGenesisUnits{return empty,fmt.Errorf("approved Genesis target differs from emission schedule")}
 ceiling:=new(big.Int).Mul(big.NewInt(15000000000),unit)
 first:=new(big.Int).Mul(big.NewInt(100000000),unit)
 if target.Cmp(first)<0||target.Cmp(ceiling)>0{return empty,fmt.Errorf("invalid Genesis allocation ceilings")}
 return GenesisFundingPlan{target.String(),scheduled.String(),capUnits.String(),ceiling.String(),
  target.String(),new(big.Int).Sub(ceiling,target).String(),first.String(),new(big.Int).Sub(target,first).String(),false},nil
}

// Fresh release planning must check the actual complete bank supply; do
// not add this target on top of existing balances or validator stakes.
func ValidatePlannedGenesisSupply(actual string)error{
 plan,e:=PlannedGenesisFunding();if e!=nil{return e}
 if actual!=plan.GenesisTotal{return fmt.Errorf("fresh Genesis supply differs from approved target")}
 return nil
}

// Existing v1 review fixtures stay reproducible. The v2 plan reserves the
// full new Genesis target and fixes the maximum additional allocation.
// This review is not wired to live startup or an actual bank transfer.
func BuildPlannedLiquidityPolicyManifest(id LiquidityPolicyIdentity,p LiquidityBudgetPolicy)(LiquidityPolicyManifest,error){
 if id.BaseDenom!="uinpi"{return LiquidityPolicyManifest{},fmt.Errorf("planned liquidity requires native denomination")}
 plan,e:=PlannedGenesisFunding();if e!=nil{return LiquidityPolicyManifest{},e}
 m,e:=BuildLiquidityPolicyManifest(id,p,plan.RemainingLiquidityCapacity);if e!=nil{return m,e}
 m.Version=PlannedLiquidityPolicyVersion
 return m,nil
}

func NewPlannedLiquidityFundingState()(LiquidityFundingState,error){
 plan,e:=PlannedGenesisFunding();if e!=nil{return LiquidityFundingState{},e}
 return NewLiquidityFundingState(plan.RemainingLiquidityCapacity)
}
