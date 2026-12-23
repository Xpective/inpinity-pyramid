package monetary

import (
 "fmt"
 "math/big"
)

// Offline candidate: all integer strings are base units. Funding must be
// supplied by a trusted, atomic bank adapter; this type cannot authenticate it.
const LiquidityBudgetDay uint64 = 14400
const LiquidityBudgetYear uint64 = 5256000

type LiquidityBudgetPolicy struct { Burst, PerTx string }
type LiquidityBudgetState struct {
 Ordinal uint64
 Funded, Spent, Balance, Credit string
 DayFunded, DaySpent, YearFunded, YearSpent string
}

func budgetInt(s string) (*big.Int,error) {
 if !liquidityAmount.MatchString(s) { return nil,fmt.Errorf("invalid budget amount") }
 v,_:=new(big.Int).SetString(s,10)
 if v.BitLen()>256 { return nil,fmt.Errorf("budget overflow") };return v,nil
}
func budgetAdd(a,b *big.Int)*big.Int{return new(big.Int).Add(a,b)}
func budgetSub(a,b *big.Int)*big.Int{return new(big.Int).Sub(a,b)}
func budgetMin(a,b *big.Int)*big.Int{if a.Cmp(b)<0{return new(big.Int).Set(a)};return new(big.Int).Set(b)}
func NewLiquidityBudget() LiquidityBudgetState {return LiquidityBudgetState{0,"0","0","0","0","0","0","0","0"}}
func (s LiquidityBudgetState) validate(p LiquidityBudgetPolicy)([]*big.Int,error){
 fields:=[]string{s.Funded,s.Spent,s.Balance,s.Credit,s.DayFunded,s.DaySpent,s.YearFunded,s.YearSpent,p.Burst,p.PerTx}
 v:=make([]*big.Int,len(fields));for i,f:=range fields{n,e:=budgetInt(f);if e!=nil{return nil,e};v[i]=n}
 if v[8].Sign()==0||v[9].Sign()==0||v[9].Cmp(v[8])>0||budgetAdd(v[1],v[2]).Cmp(v[0])!=0||v[3].Cmp(v[2])>0||v[3].Cmp(v[8])>0||v[5].Cmp(v[4])>0||v[7].Cmp(v[6])>0||v[4].Cmp(v[6])>0||v[6].Cmp(v[0])>0||v[5].Cmp(v[7])>0||v[7].Cmp(v[1])>0|| (s.Ordinal==0 && v[0].Sign()!=0){return nil,fmt.Errorf("budget invariant")};return v,nil
}
// Fund requires each ordinal exactly once, including zero-reward ordinals.
// Overflow of burst credit remains in the reserve, never creates new credit.
func(s LiquidityBudgetState) Fund(p LiquidityBudgetPolicy,ordinal uint64,backed string)(LiquidityBudgetState,error){
 v,e:=s.validate(p);if e!=nil{return s,e};n,e:=budgetInt(backed);if e!=nil{return s,e}
 if ordinal==0||ordinal<=s.Ordinal||ordinal-s.Ordinal!=1{return s,fmt.Errorf("reward gap or replay")}
 next:=s;next.Ordinal=ordinal
 next.Funded=budgetAdd(v[0],n).String();next.Balance=budgetAdd(v[2],n).String();next.Credit=budgetMin(v[8],budgetAdd(v[3],n)).String()
 if s.Ordinal==0||(s.Ordinal-1)/LiquidityBudgetDay!=(ordinal-1)/LiquidityBudgetDay{v[4]=new(big.Int);v[5]=new(big.Int)}
 if s.Ordinal==0||(s.Ordinal-1)/LiquidityBudgetYear!=(ordinal-1)/LiquidityBudgetYear{v[6]=new(big.Int);v[7]=new(big.Int)}
 next.DayFunded=budgetAdd(v[4],n).String();next.DaySpent=v[5].String();next.YearFunded=budgetAdd(v[6],n).String();next.YearSpent=v[7].String()
 if _,e=next.validate(p);e!=nil{return s,e};return next,nil
}
// Spend consumes credit and all aggregate caps. The caller must commit the
// returned state with the actual transfer in the same transaction.
func(s LiquidityBudgetState) Spend(p LiquidityBudgetPolicy,ordinal uint64,value string)(LiquidityBudgetState,error){
 v,e:=s.validate(p);if e!=nil{return s,e};n,e:=budgetInt(value);if e!=nil{return s,e}
 if ordinal==0||ordinal!=s.Ordinal{return s,fmt.Errorf("wrong spend ordinal")}
 limit:=budgetMin(v[2],v[3]);for _,x:=range []*big.Int{v[9],budgetSub(v[4],v[5]),budgetSub(v[6],v[7])}{limit=budgetMin(limit,x)}
 if n.Cmp(limit)>0{return s,fmt.Errorf("insufficient funded burst")}
 next:=s;next.Spent=budgetAdd(v[1],n).String();next.Balance=budgetSub(v[2],n).String();next.Credit=budgetSub(v[3],n).String();next.DaySpent=budgetAdd(v[5],n).String();next.YearSpent=budgetAdd(v[7],n).String()
 if _,e=next.validate(p);e!=nil{return s,e};return next,nil
}
