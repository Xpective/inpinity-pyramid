package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math/big"
)

// A proposed sub-allocation of NEW validator-vault funding, not a second
// budget, reward entitlement, withdrawal, or live staking policy. The
// existing 70/20/10 ledger remains the owner of the actual bank funds.
const VaultIncentiveSchema = "inpinity.vault-incentives.review.v1"
const VaultIncentiveMaxBPS uint32 = 3000

type VaultIncentivePolicy struct {
 Schema, LiquidityPolicyHash string
 StartOrdinal uint64
 StakingBPS, LPBPS uint32
}

type VaultIncentiveReview struct {
 PolicySHA256 string
 Ordinal uint64
 Vault, LongProtected, StakingIntent, LPIntent, Hybrid, Matching string
 RemainingCapacity string
 FundingReconciled, PayoutAuthorized, ProductionAuthorized bool
}

// Pin independently selected rates and start ordinal to the exact v2
// liquidity policy. The two reward domains share ONE 30% ceiling.
func VaultIncentivePolicyPin(p VaultIncentivePolicy,base LiquidityPolicyManifest)(string,error){
 pin,e:=LiquidityPolicyManifestPin(base);if e!=nil{return "",e}
 if base.Version!=PlannedLiquidityPolicyVersion||p.Schema!=VaultIncentiveSchema||p.LiquidityPolicyHash!=pin||p.StartOrdinal==0||p.StakingBPS>VaultIncentiveMaxBPS||p.LPBPS>VaultIncentiveMaxBPS-p.StakingBPS{return "",fmt.Errorf("invalid vault incentive policy")}
 raw,e:=liquidityBytes(VaultIncentiveSchema+"\x00",p);if e!=nil{return "",e}
 sum:=sha256.Sum256(raw);return hex.EncodeToString(sum[:]),nil
}

func splitVaultIncentives(vault,long *big.Int,stakingBPS,lpBPS uint32)(protected,staking,lp *big.Int){
 share:=func(bps uint32)*big.Int{return new(big.Int).Quo(new(big.Int).Mul(vault,new(big.Int).SetUint64(uint64(bps))),big.NewInt(10000))}
 staking,lp=share(stakingBPS),share(lpBPS)
 protected=budgetSub(budgetSub(long,staking),lp)
 return
}

// Reuse the actual funding delta reviewer and exact planned cap. The
// caller independently authenticates the completed issuance receipt and
// bank snapshots, and must atomically persist funding once per ordinal.
// This review only earmarks part of the existing LongTerm increment; the
// current no-withdrawal funding model cannot disburse these intents.
func ReviewVaultIncentiveFunding(p VaultIncentivePolicy,expectedPin string,base LiquidityPolicyManifest,
 prior LiquidityFundingState,ordinal uint64,gross,validatorAllocation string,before,after LiquidityFundingBalances)(VaultIncentiveReview,LiquidityFundingState,error){
 var empty VaultIncentiveReview
 pin,e:=VaultIncentivePolicyPin(p,base);if e!=nil{return empty,prior,e}
 if pin!=expectedPin{return empty,prior,fmt.Errorf("vault incentive policy pin mismatch")}
 if e=ValidateLiquidityFundingRecovery(base.Budget,prior,base.InitialCapacity,prior.Budget.Ordinal,before);e!=nil{return empty,prior,e}
 seed,e:=ReviewLiquiditySeed(gross,validatorAllocation,prior.RemainingCapacity,false);if e!=nil{return empty,prior,e}
 next,e:=ReconcileLiquidityFunding(base.Budget,prior,ordinal,validatorAllocation,before,after);if e!=nil{return empty,prior,e}
 if e=ValidateLiquidityFundingRecovery(base.Budget,next,base.InitialCapacity,ordinal,after);e!=nil{return empty,prior,e}
 vault,_:=budgetInt(seed.Vault);long,_:=budgetInt(seed.LongTerm)
 stakingBPS,lpBPS:=p.StakingBPS,p.LPBPS
 if ordinal<p.StartOrdinal{stakingBPS,lpBPS=0,0}
 protected,staking,lp:=splitVaultIncentives(vault,long,stakingBPS,lpBPS)
 if protected.Sign()<0||next.RemainingCapacity!=seed.RemainingCapacity{return empty,prior,fmt.Errorf("vault sub-allocation mismatch")}
 return VaultIncentiveReview{PolicySHA256:pin,Ordinal:ordinal,Vault:seed.Vault,LongProtected:protected.String(),StakingIntent:staking.String(),LPIntent:lp.String(),Hybrid:seed.Hybrid,Matching:seed.Matching,RemainingCapacity:next.RemainingCapacity,FundingReconciled:true},next,nil
}
