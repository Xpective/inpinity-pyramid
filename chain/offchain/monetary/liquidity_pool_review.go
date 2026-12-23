package monetary

import (
 "fmt"
 "math/big"
)

// Normal swap is the existing 30/5 bps candidate without any vault spend.
// The fee is denominated in the input asset. This review has no bank,
// order-authentication or execution authority.
type LiquiditySwapReview struct {
 Direction,Input,Output,ProtocolFee string
 Pool LiquidityPoolSnapshot
}
func ReviewNormalLiquiditySwap(s LiquidityPoolSnapshot,direction,input,minimum string)(LiquiditySwapReview,error){
 var empty LiquiditySwapReview
 if _,e:=LiquiditySnapshotPin(s);e!=nil{return empty,e}
 n,e:=budgetInt(input);if e!=nil||n.Sign()==0{return empty,fmt.Errorf("invalid input")}
 min,e:=budgetInt(minimum);if e!=nil||min.Sign()==0{return empty,fmt.Errorf("invalid minimum")}
 x,_:=budgetInt(s.BaseReserve);y,_:=budgetInt(s.QuoteReserve)
 rin,rout:=y,x
 if direction=="sell_base"{rin,rout=x,y}else if direction!="buy_base"{return empty,fmt.Errorf("invalid direction")}
 out:=liquidityQuote(rout,rin,n)
 if out.Cmp(min)<0||out.Cmp(rout)>=0{return empty,fmt.Errorf("slippage or insufficient output")}
 fee:=new(big.Int).Quo(new(big.Int).Mul(n,big.NewInt(5)),big.NewInt(10000))
 a,b:=budgetAdd(rin,budgetSub(n,fee)),budgetSub(rout,out)
 if new(big.Int).Mul(a,b).Cmp(new(big.Int).Mul(x,y))<0{return empty,fmt.Errorf("constant product decreased")}
 next:=s
 if direction=="buy_base"{next.BaseReserve,next.QuoteReserve=b.String(),a.String()}else{next.BaseReserve,next.QuoteReserve=a.String(),b.String()}
 if _,e=LiquiditySnapshotPin(next);e!=nil{return empty,e}
 return LiquiditySwapReview{direction,input,out.String(),fee.String(),next},nil
}

// LP plans reuse the existing snapshot, not an independent reserve or
// share ledger. Actual balance/supply/custody and owner rights must be
// obtained from one atomic bank context. Lock enforcement remains separate.
type LiquidityLPReview struct{
 Action,Base,Quote,Shares string
 Locked bool
 Pool LiquidityPoolSnapshot
}
func checkedLPSnapshot(s LiquidityPoolSnapshot,supply,custody string)([]*big.Int,error){
 if _,e:=LiquiditySnapshotPin(s);e!=nil{return nil,e}
 if supply!=s.Shares||custody!=s.LockedShares{return nil,fmt.Errorf("LP bank mismatch")}
 v:=make([]*big.Int,4)
 for i,raw:=range []string{s.BaseReserve,s.QuoteReserve,s.Shares,s.LockedShares}{v[i],_=budgetInt(raw)}
 return v,nil
}
func ReviewLiquidityLPAdd(s LiquidityPoolSnapshot,supply,custody,base,quote,minimumShares string,lock bool)(LiquidityLPReview,error){
 var empty LiquidityLPReview
 v,e:=checkedLPSnapshot(s,supply,custody);if e!=nil{return empty,e}
 x,y,shares,locked:=v[0],v[1],v[2],v[3]
 a,e:=budgetInt(base);if e!=nil||a.Sign()==0{return empty,fmt.Errorf("invalid base deposit")}
 b,e:=budgetInt(quote);if e!=nil||b.Sign()==0{return empty,fmt.Errorf("invalid quote deposit")}
 min,e:=budgetInt(minimumShares);if e!=nil||min.Sign()==0{return empty,fmt.Errorf("invalid minimum shares")}
 if new(big.Int).Mul(a,y).Cmp(new(big.Int).Mul(b,x))!=0{return empty,fmt.Errorf("deposit must be proportional")}
 issued:=new(big.Int).Quo(new(big.Int).Mul(a,shares),x)
 if issued.Cmp(min)<0{return empty,fmt.Errorf("LP slippage")}
 next:=LiquidityPoolSnapshot{budgetAdd(x,a).String(),budgetAdd(y,b).String(),budgetAdd(shares,issued).String(),locked.String()}
 if lock{next.LockedShares=budgetAdd(locked,issued).String()}
 if _,e=LiquiditySnapshotPin(next);e!=nil{return empty,e}
 return LiquidityLPReview{"add",base,quote,issued.String(),lock,next},nil
}
func ReviewLiquidityLPWithdraw(s LiquidityPoolSnapshot,supply,custody,holderSpendable,redeem,minBase,minQuote string)(LiquidityLPReview,error){
 var empty LiquidityLPReview
 v,e:=checkedLPSnapshot(s,supply,custody);if e!=nil{return empty,e}
 x,y,shares,locked:=v[0],v[1],v[2],v[3]
 n,e:=budgetInt(redeem);if e!=nil||n.Sign()==0{return empty,fmt.Errorf("invalid redeem")}
 held,e:=budgetInt(holderSpendable);if e!=nil||held.Cmp(budgetSub(shares,locked))>0||n.Cmp(held)>0||n.Cmp(shares)>=0{return empty,fmt.Errorf("insufficient public LP")}
 a,e:=budgetInt(minBase);if e!=nil||a.Sign()==0{return empty,fmt.Errorf("invalid minimum base")}
 b,e:=budgetInt(minQuote);if e!=nil||b.Sign()==0{return empty,fmt.Errorf("invalid minimum quote")}
 dx:=new(big.Int).Quo(new(big.Int).Mul(x,n),shares)
 dy:=new(big.Int).Quo(new(big.Int).Mul(y,n),shares)
 if dx.Cmp(a)<0||dy.Cmp(b)<0{return empty,fmt.Errorf("LP withdrawal slippage")}
 next:=LiquidityPoolSnapshot{budgetSub(x,dx).String(),budgetSub(y,dy).String(),budgetSub(shares,n).String(),locked.String()}
 if _,e=LiquiditySnapshotPin(next);e!=nil{return empty,e}
 return LiquidityLPReview{"withdraw",dx.String(),dy.String(),redeem,false,next},nil
}

// VerifyLiquidityLPDelta is a narrow settlement check. It requires the
// actual post-transfer pool and total LP supply and custody. It does NOT
// establish holder debit, token provenance, ownership or enforced locks.
func VerifyLiquidityLPDelta(plan LiquidityLPReview,actual LiquidityPoolSnapshot,supply,custody string)error{
 if _,e:=checkedLPSnapshot(actual,supply,custody);e!=nil{return e}
 if actual!=plan.Pool{return fmt.Errorf("LP settlement mismatch")}
 return nil
}

// Funded seed is review only. It consumes the SAME hybrid budget and
// cumulative allocation, never a separate capacity. The externally pinned
// policy and reward receipt still need authentication by the host. A
// proportional real quote deposit is mandatory; no synthetic USDC.
type LiquiditySeedDepositReview struct{
 Funding LiquidityFundingState
 Seed LiquiditySeedReview
 LP LiquidityLPReview
 FundedBefore LiquidityFundingBalances // funded balances immediately before LP transfer
 PoolBefore LiquidityPoolSnapshot
}
func ReviewFundedSeedDeposit(p LiquidityBudgetPolicy,prior LiquidityFundingState,initialCapacity string,ordinal uint64,
 gross,validatorAllocation string,before,after LiquidityFundingBalances,pool LiquidityPoolSnapshot,
 shares,custody,quote,minimumShares string,enabled,approved bool)(LiquiditySeedDepositReview,error){
 var empty LiquiditySeedDepositReview
 if ordinal==0||!enabled||!approved{return empty,fmt.Errorf("seed disabled or unapproved")}
 if e:=ValidateLiquidityFundingRecovery(p,prior,initialCapacity,ordinal-1,before);e!=nil{return empty,e}
 seed,e:=ReviewLiquiditySeed(gross,validatorAllocation,prior.RemainingCapacity,enabled);if e!=nil{return empty,e}
 next,e:=ReconcileLiquidityFunding(p,prior,ordinal,validatorAllocation,before,after);if e!=nil{return empty,e}
 if e=ValidateLiquidityFundingRecovery(p,next,initialCapacity,ordinal,after);e!=nil{return empty,e}
 if ok,e:=ReviewLiquidityLPCoverage(pool,shares,custody);e!=nil||!ok{return empty,fmt.Errorf("seed requires full protocol LP custody")}
 lp,e:=ReviewLiquidityLPAdd(pool,shares,custody,seed.SeedIntent,quote,minimumShares,true);if e!=nil{return empty,e}
 next.Budget,e=next.Budget.Spend(p,ordinal,seed.SeedIntent);if e!=nil{return empty,e}
 return LiquiditySeedDepositReview{next,seed,lp,after,pool},nil
}

// SeedQuoteBalances reports a separately authorized quote account and
// total quote-asset bank supply. All accounts must be independently bound
// and distinct in the host, with snapshots from the same atomic context.
type SeedQuoteBalances struct { Source, Supply string }

// VerifySeedDepositDelta compares actual bank deltas against a locally
// recomputed plan. Never accept a plan from an untrusted caller. This does
// not prove source authorization, custody address binding or lock enforcement.
func VerifySeedDepositDelta(p LiquidityBudgetPolicy,plan LiquiditySeedDepositReview,initialCapacity string,
 actualPool LiquidityPoolSnapshot,shares,custody string,actualFunding LiquidityFundingBalances,quoteBefore,quoteAfter SeedQuoteBalances)error{
 if e:=VerifyLiquidityLPDelta(plan.LP,actualPool,shares,custody);e!=nil{return e}
 if e:=ValidateLiquidityFundingRecovery(p,plan.Funding,initialCapacity,plan.Funding.Budget.Ordinal,actualFunding);e!=nil{return e}
 f:=plan.FundedBefore
 if actualFunding.Validators!=f.Validators||actualFunding.LongTerm!=f.LongTerm||
  actualFunding.Matching!=f.Matching||actualFunding.Supply!=f.Supply||quoteBefore.Supply!=quoteAfter.Supply{
  return fmt.Errorf("unrelated balance or supply changed")
 }
 values:=[]string{f.Hybrid,actualFunding.Hybrid,plan.LP.Base,plan.LP.Quote,quoteBefore.Source,quoteAfter.Source,quoteBefore.Supply,
  plan.PoolBefore.BaseReserve,actualPool.BaseReserve,plan.PoolBefore.QuoteReserve,actualPool.QuoteReserve,
  f.Validators,f.LongTerm,f.Matching,f.Supply}
 v:=make([]*big.Int,len(values))
 for i,raw:=range values{n,e:=budgetInt(raw);if e!=nil{return e};v[i]=n}
 if v[2].Sign()==0||v[3].Sign()==0||budgetSub(v[0],v[2]).Cmp(v[1])!=0||
  budgetSub(v[4],v[3]).Cmp(v[5])!=0||budgetAdd(v[7],v[2]).Cmp(v[8])!=0||
  budgetAdd(v[9],v[3]).Cmp(v[10])!=0||budgetAdd(v[4],v[9]).Cmp(v[6])>0||
  budgetAdd(v[5],v[10]).Cmp(v[6])>0{
  return fmt.Errorf("seed source or pool delta mismatch")
 }
 others:=budgetAdd(budgetAdd(v[11],v[12]),v[13])
 if budgetAdd(others,budgetAdd(v[0],v[7])).Cmp(v[14])>0||
  budgetAdd(others,budgetAdd(v[1],v[8])).Cmp(v[14])>0{return fmt.Errorf("base balances exceed supply")}
 return nil
}
