package monetary

import (
 "fmt"
 "math/big"
)

// Review-only accounting. The caller must independently verify the reward
// receipt and obtain the before/after balances from the same atomic bank
// context. No credit from a projection alone, no mint or transfer authority.
type LiquidityFundingBalances struct {
 Validators, LongTerm, Hybrid, Matching, Supply string
}
type LiquidityFundingState struct {
 Budget LiquidityBudgetState
 LongFunded, MatchingFunded string
 RemainingCapacity string
}
func NewLiquidityFundingState(capacity string)(LiquidityFundingState,error){
 n,e:=budgetInt(capacity)
 if e!=nil{return LiquidityFundingState{},e}
 // 15B cumulative ceiling, with the original 100M principal counted.
 limit,_:=new(big.Int).SetString("14900000000000000000000000000",10)
 if n.Cmp(limit)>0{return LiquidityFundingState{},fmt.Errorf("capacity exceeds review ceiling")}
 return LiquidityFundingState{NewLiquidityBudget(),"0","0",capacity},nil
}

// ReconcileLiquidityFunding computes the existing A/70-20-10 split from
// the scheduled validator allocation in a completed reward receipt.
// Before is AFTER that issuance, but before the candidate transfers.
// This narrow candidate allows no LongTerm/Matching withdrawals.
func ReconcileLiquidityFunding(p LiquidityBudgetPolicy,s LiquidityFundingState,ordinal uint64,
 validatorAllocation string,before,after LiquidityFundingBalances)(LiquidityFundingState,error){
 if _,e:=s.Budget.validate(p);e!=nil{return s,e}
 raw:=[]string{s.LongFunded,s.MatchingFunded,s.RemainingCapacity,validatorAllocation,
  before.Validators,before.LongTerm,before.Hybrid,before.Matching,before.Supply,
  after.Validators,after.LongTerm,after.Hybrid,after.Matching,after.Supply}
 v:=make([]*big.Int,len(raw))
 for i,value:=range raw{n,e:=budgetInt(value);if e!=nil{return s,e};v[i]=n}
 limit,_:=new(big.Int).SetString("14900000000000000000000000000",10)
 funded,_:=budgetInt(s.Budget.Funded)
 total:=budgetAdd(budgetAdd(v[0],v[1]),budgetAdd(funded,v[2]))
 if total.Cmp(limit)>0||v[0].Cmp(v[5])!=0||v[1].Cmp(v[7])!=0||
  before.Hybrid!=s.Budget.Balance||v[4].Cmp(v[3])<0||v[8].Cmp(v[13])!=0{
  return s,fmt.Errorf("unbacked funding or capacity")
 }
 for _,b:=range [][]*big.Int{v[4:8],v[9:13]}{
  sum:=new(big.Int)
  for _,n:=range b{sum.Add(sum,n)}
  if sum.Cmp(v[8])>0{return s,fmt.Errorf("balances exceed supply")}
 }
 allocation,long,hybrid,matching:=splitValidatorVault(v[3],v[2])
 if budgetSub(v[4],allocation).Cmp(v[9])!=0||budgetAdd(v[5],long).Cmp(v[10])!=0||
  budgetAdd(v[6],hybrid).Cmp(v[11])!=0||budgetAdd(v[7],matching).Cmp(v[12])!=0{
  return s,fmt.Errorf("actual reward transfer delta mismatch")
 }
 next,e:=s.Budget.Fund(p,ordinal,hybrid.String());if e!=nil{return s,e}
 if next.Balance!=after.Hybrid{return s,fmt.Errorf("hybrid bank balance mismatch")}
 return LiquidityFundingState{next,v[10].String(),v[12].String(),budgetSub(v[2],allocation).String()},nil
}

// ReviewLiquidityLPCoverage reconciles actual LP token supply and custody
// balance with a recorded snapshot. Equal custody and supply do NOT prove
// a permanent lock; a separate enforced withdrawal restriction is required.
// A public share or a record/actual balance mismatch cannot enable hybrid.
func ReviewLiquidityLPCoverage(snapshot LiquidityPoolSnapshot,supply,custody string)(bool,error){
 if _,e:=LiquiditySnapshotPin(snapshot);e!=nil{return false,e}
 s,e:=budgetInt(supply);if e!=nil{return false,e}
 c,e:=budgetInt(custody);if e!=nil{return false,e}
 if s.Sign()==0||c.Cmp(s)>0||supply!=snapshot.Shares||custody!=snapshot.LockedShares{
  return false,fmt.Errorf("LP supply or custody mismatch")
 }
 if s.Cmp(c)!=0{return false,fmt.Errorf("hybrid requires full LP custody")}
 return true,nil
}

// Shared existing 5% validator / 70-20-10 split. No policy change.
func splitValidatorVault(validator,capacity *big.Int)(allocation,long,hybrid,matching *big.Int){
 allocation=budgetMin(capacity,new(big.Int).Quo(new(big.Int).Mul(validator,big.NewInt(5)),big.NewInt(100)))
 hybrid=new(big.Int).Quo(new(big.Int).Mul(allocation,big.NewInt(20)),big.NewInt(100))
 matching=new(big.Int).Quo(new(big.Int).Mul(allocation,big.NewInt(10)),big.NewInt(100))
 long=budgetSub(budgetSub(allocation,hybrid),matching)
 return
}

// LiquiditySeedReview is a proposed sub-allocation of the existing hybrid
// bucket, not an additional funding source, pool balance, or spend authority.
// It does not authenticate a reward receipt or persist a reservation.
type LiquiditySeedReview struct {
 Gross, ValidatorAllocation, ValidatorNet, Vault, LongTerm, Hybrid, Matching string
 SeedIntent, HybridUnreserved, RemainingCapacity string
}

// ReviewLiquiditySeed computes at most 10 ppm of the gross reward, within
// the funded hybrid bucket. disabled is the baseline. Do not separately
// credit SeedIntent to the cumulative cap or budget. Any future settlement
// must use the existing funded budget, risk, actual quote and LP checks.
func ReviewLiquiditySeed(gross,validatorAllocation,capacity string,enabled bool)(LiquiditySeedReview,error){
 var empty LiquiditySeedReview
 g,e:=budgetInt(gross);if e!=nil{return empty,e}
 v,e:=budgetInt(validatorAllocation);if e!=nil{return empty,e}
 c,e:=budgetInt(capacity);if e!=nil{return empty,e}
 if _,e=NewLiquidityFundingState(capacity);e!=nil{return empty,e}
 if g.Cmp(initial)>0||v.Cmp(Split(g)["validators"])!=0{return empty,fmt.Errorf("reward allocation mismatch")}
 allocation,long,hybrid,matching:=splitValidatorVault(v,c)
 seed:=new(big.Int)
 if enabled{seed=budgetMin(hybrid,new(big.Int).Quo(g,big.NewInt(100000)))}
 return LiquiditySeedReview{Gross:g.String(),ValidatorAllocation:v.String(),ValidatorNet:budgetSub(v,allocation).String(),
  Vault:allocation.String(),LongTerm:long.String(),Hybrid:hybrid.String(),Matching:matching.String(),
  SeedIntent:seed.String(),HybridUnreserved:budgetSub(hybrid,seed).String(),RemainingCapacity:budgetSub(c,allocation).String()},nil
}

// ValidateLiquidityFundingRecovery checks a restored review snapshot against
// separately supplied original capacity, expected ordinal and bank balances.
// It never trusts a restored remaining-cap field as the original limit.
// This narrow review disallows LongTerm/Matching withdrawals, as does
// ReconcileLiquidityFunding. It is not a storage owner or authenticity proof.
func ValidateLiquidityFundingRecovery(p LiquidityBudgetPolicy,s LiquidityFundingState,initialCapacity string,expectedOrdinal uint64,bank LiquidityFundingBalances)error{
 if _,e:=s.Budget.validate(p);e!=nil{return e}
 if _,e:=NewLiquidityFundingState(initialCapacity);e!=nil{return e}
 values:=[]string{initialCapacity,s.RemainingCapacity,s.LongFunded,s.MatchingFunded,s.Budget.Funded,
  bank.Validators,bank.LongTerm,bank.Hybrid,bank.Matching,bank.Supply}
 v:=make([]*big.Int,len(values))
 for i,x:=range values{n,e:=budgetInt(x);if e!=nil{return e};v[i]=n}
 total:=budgetAdd(budgetAdd(v[1],v[2]),budgetAdd(v[3],v[4]))
 if s.Budget.Ordinal!=expectedOrdinal||total.Cmp(v[0])!=0||
  (expectedOrdinal==0&&(v[2].Sign()!=0||v[3].Sign()!=0))||
  s.LongFunded!=bank.LongTerm||s.MatchingFunded!=bank.Matching||s.Budget.Balance!=bank.Hybrid{
  return fmt.Errorf("restored funding identity or capacity mismatch")
 }
 sum:=new(big.Int)
 for _,n:=range v[5:9]{sum.Add(sum,n)}
 if sum.Cmp(v[9])>0{return fmt.Errorf("restored balances exceed supply")}
 return nil
}
