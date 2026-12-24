package monetary

import (
 "fmt"
 "math/big"
)

const GlobalRewardSchema = "inpinity.global-reward.review.v1"

// Programs partition the existing LP incentive, never the gross reward.
// Native staking is a separate single bucket. No claim or payout authority.
type RewardProgram struct { PoolPolicyHash string; WeightBPS uint32 }
type GlobalRewardPolicy struct {
 Schema, IncentiveHash string
 Programs []RewardProgram
}
type RewardProgramTotal struct { PoolPolicyHash, Funded string }
type GlobalRewardState struct {
 PolicyHash string
 Ordinal uint64
 Protected, NativeFunded string
 Programs []RewardProgramTotal
}

func GlobalRewardPolicyPin(p GlobalRewardPolicy,incentive VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest)(string,error){
 ip,e:=VaultIncentivePolicyPin(incentive,base)
 if e!=nil||p.Schema!=GlobalRewardSchema||p.IncentiveHash!=ip||len(p.Programs)!=len(routes)||len(routes)>16{return "",fmt.Errorf("reward policy identity")}
 // Only the existing stable-quote policy family is eligible for this review.
 // Actual pool activation, price evidence and LP eligibility remain external.
 ids,denoms,custody:=map[string]bool{},map[string]bool{},map[string]bool{}
 var weight uint32
 for i,r:=range routes{
  h,e:=LiquidityPolicyManifestPin(r);id:=r.Identity;v:=p.Programs[i]
  if e!=nil||r.Version!=PlannedLiquidityPolicyVersion||r.Budget!=base.Budget||id.ChainID!=base.Identity.ChainID||id.GenesisHash!=base.Identity.GenesisHash||id.EngineHash!=base.Identity.EngineHash||r.QuoteDecimals!=6||h!=v.PoolPolicyHash||v.WeightBPS==0||v.WeightBPS>10000-weight||ids[id.PoolID]||denoms[id.LPDenom]||custody[id.LPCustody]||(i>0&&p.Programs[i-1].PoolPolicyHash>=h){return "",fmt.Errorf("invalid reward program")}
  ids[id.PoolID]=true;denoms[id.LPDenom]=true;custody[id.LPCustody]=true;weight+=v.WeightBPS
 }
 if (incentive.LPBPS==0&&len(routes)!=0)||(incentive.LPBPS>0&&weight!=10000){return "",fmt.Errorf("LP weights must partition one envelope")}
 return revenuePin(GlobalRewardSchema,p)
}

func NewGlobalRewardState(p GlobalRewardPolicy,incentive VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expectedPin string)(GlobalRewardState,error){
 pin,e:=GlobalRewardPolicyPin(p,incentive,base,routes);if e!=nil||pin!=expectedPin{return GlobalRewardState{},fmt.Errorf("reward policy pin mismatch")}
 s:=GlobalRewardState{PolicyHash:pin,Protected:"0",NativeFunded:"0",Programs:[]RewardProgramTotal{}}
 for _,v:=range p.Programs{s.Programs=append(s.Programs,RewardProgramTotal{v.PoolPolicyHash,"0"})}
 return s,nil
}
func rewardFraction(n *big.Int,bps uint32)*big.Int{return new(big.Int).Quo(new(big.Int).Mul(n,new(big.Int).SetUint64(uint64(bps))),big.NewInt(10000))}

// Cumulative subledger of the original LongTerm balance, not another
// asset balance. Recovery proves arithmetic consistency, not historic
// allocation authenticity; the host must persist/replay accepted funding.
func validateGlobalReward(p GlobalRewardPolicy,incentive VaultIncentivePolicy,s GlobalRewardState,pin string,base LiquidityPolicyManifest,f LiquidityFundingState)error{
 if s.PolicyHash!=pin||s.Ordinal!=f.Budget.Ordinal||len(s.Programs)!=len(p.Programs){return fmt.Errorf("reward state identity")}
 protected,e:=budgetInt(s.Protected);if e!=nil{return e}
 native,e:=budgetInt(s.NativeFunded);if e!=nil{return e}
 lp:=new(big.Int)
 for i,v:=range s.Programs{
  n,e:=budgetInt(v.Funded);if e!=nil||v.PoolPolicyHash!=p.Programs[i].PoolPolicyHash{return fmt.Errorf("reward program state")};lp.Add(lp,n)
 }
 long,e:=budgetInt(f.LongFunded);if e!=nil{return e}
 cap,e:=budgetInt(base.InitialCapacity);if e!=nil{return e};remaining,e:=budgetInt(f.RemainingCapacity);if e!=nil||remaining.Cmp(cap)>0{return fmt.Errorf("reward capacity")}
 funded:=budgetSub(cap,remaining)
 if budgetAdd(budgetAdd(protected,native),lp).Cmp(long)!=0||native.Cmp(rewardFraction(funded,incentive.StakingBPS))>0||lp.Cmp(rewardFraction(funded,incentive.LPBPS))>0||(s.Ordinal<incentive.StartOrdinal&&(native.Sign()!=0||lp.Sign()!=0)){return fmt.Errorf("reward conservation")}
 for i,v:=range s.Programs{n,_:=budgetInt(v.Funded);if n.Cmp(rewardFraction(rewardFraction(funded,incentive.LPBPS),p.Programs[i].WeightBPS))>0{return fmt.Errorf("program envelope exceeded")}}
 return nil
}

// Recompute the funded incentive from the existing monetary review. No
// supplied reward projection is trusted as funding. Unallocated rounding
// dust remains protected. There is intentionally no spend/claim method.
func ReviewGlobalRewardFunding(p GlobalRewardPolicy,incentive VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expectedPin string,s GlobalRewardState,prior LiquidityFundingState,ordinal uint64,gross,validatorAllocation string,before,after LiquidityFundingBalances)(GlobalRewardState,LiquidityFundingState,error){
 pin,e:=GlobalRewardPolicyPin(p,incentive,base,routes);if e!=nil||pin!=expectedPin{return s,prior,fmt.Errorf("reward policy pin mismatch")}
 if e=validateGlobalReward(p,incentive,s,pin,base,prior);e!=nil{return s,prior,e}
 review,next,e:=ReviewVaultIncentiveFunding(incentive,p.IncentiveHash,base,prior,ordinal,gross,validatorAllocation,before,after);if e!=nil{return s,prior,e}
 lp,_:=budgetInt(review.LPIntent);native,_:=budgetInt(review.StakingIntent);protected,_:=budgetInt(review.LongProtected)
 out:=s;out.Ordinal=ordinal;out.Programs=append([]RewardProgramTotal{},s.Programs...)
 used:=new(big.Int)
 for i,v:=range p.Programs{
  n:=rewardFraction(lp,v.WeightBPS);used.Add(used,n);prev,_:=budgetInt(s.Programs[i].Funded);out.Programs[i].Funded=budgetAdd(prev,n).String()
 }
 prev,_:=budgetInt(s.NativeFunded);out.NativeFunded=budgetAdd(prev,native).String()
 prev,_=budgetInt(s.Protected);out.Protected=budgetAdd(prev,budgetAdd(protected,budgetSub(lp,used))).String()
 if e=validateGlobalReward(p,incentive,out,pin,base,next);e!=nil{return s,prior,e}
 return out,next,nil
}
