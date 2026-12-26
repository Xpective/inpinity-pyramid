package monetary

import (
 "fmt"
 "math/big"
)

// The before view is AFTER issuance and BEFORE any validator payout.
// The after view includes both the vault funding and SDK distribution
// transfers. The five accounts must be independently identified by
// the host, with balances from one atomic bank context.
type ValidatorVaultRouteBalances struct {
 Funding LiquidityFundingBalances
 Distribution string
}

// ReconcileValidatorVaultRouting reuses the established 5% / 70-20-10
// calculation and funding cursor. No second credit is permitted from
// the same ordinal. This is a private accounting candidate, not an
// authorization to change current validator compensation or mint.
func ReconcileValidatorVaultRouting(p LiquidityBudgetPolicy,s LiquidityFundingState,ordinal uint64,gross,validatorAllocation string,before,after ValidatorVaultRouteBalances)(LiquidityFundingState,LiquiditySeedReview,error){
 fail:=func(e error)(LiquidityFundingState,LiquiditySeedReview,error){return s,LiquiditySeedReview{},e}
 plan,err:=ReviewLiquiditySeed(gross,validatorAllocation,s.RemainingCapacity,false);if err!=nil{return fail(err)}
 for _,view:=range []ValidatorVaultRouteBalances{before,after}{
  f:=view.Funding
  supply,err:=budgetInt(f.Supply);if err!=nil{return fail(err)}
  sum:=new(big.Int)
  for _,x:=range []string{f.Validators,f.LongTerm,f.Hybrid,f.Matching,view.Distribution}{
   n,err:=budgetInt(x);if err!=nil{return fail(err)};sum.Add(sum,n)
  }
  if sum.Cmp(supply)>0{return fail(fmt.Errorf("routed balances exceed supply"))}
 }
 start,_:=budgetInt(before.Funding.Validators);finish,_:=budgetInt(after.Funding.Validators)
 total,_:=budgetInt(validatorAllocation);net,_:=budgetInt(plan.ValidatorNet)
 oldD,_:=budgetInt(before.Distribution);newD,_:=budgetInt(after.Distribution)
 if start.Cmp(total)<0||budgetSub(start,total).Cmp(finish)!=0||
  budgetAdd(oldD,net).Cmp(newD)!=0||before.Funding.Supply!=after.Funding.Supply{return fail(fmt.Errorf("validator routing delta mismatch"))}
 // Reconstruct only the intermediate source balance. All three vault
 // credits and supply are taken from the actual ending observation.
 vaultOnly:=after.Funding
 vaultOnly.Validators=budgetAdd(finish,net).String()
 next,err:=ReconcileLiquidityFunding(p,s,ordinal,validatorAllocation,before.Funding,vaultOnly);if err!=nil{return fail(err)}
 if next.RemainingCapacity!=plan.RemainingCapacity{return fail(fmt.Errorf("routed capacity mismatch"))}
 return next,plan,nil
}
