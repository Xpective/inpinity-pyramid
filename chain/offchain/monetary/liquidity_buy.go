package monetary

import (
 "fmt"
 "math/big"
)

// Candidate for the isolated laboratory only. Reserves and funded budget
// must be obtained from the same atomic bank context by the caller.
type LiquidityBuyReview struct {
 Output, PoolOutput, VaultOutput, ProtocolFee, BaseAfter, QuoteAfter string
 Rate uint32
 Budget LiquidityBudgetState
}

var liquidityRates = []uint32{0,3141,10000,16180,31410}

func liquidityQuote(x,y,n *big.Int)*big.Int{
 e:=new(big.Int).Mul(n,big.NewInt(9970))
 return new(big.Int).Quo(new(big.Int).Mul(x,e),new(big.Int).Add(new(big.Int).Mul(y,big.NewInt(10000)),e))
}

// ReviewLiquidityBuy uses full-input 30 bps pricing, with 5 bps transferred
// separately to the protocol. approved and ceiling are trusted fixture
// inputs, not evidence or policy admission. Never invoke as a public Msg.
func ReviewLiquidityBuy(p LiquidityBudgetPolicy,s LiquidityBudgetState,ordinal uint64,
 base,quote,input,minimum string,ceiling uint32,approved bool)(LiquidityBuyReview,error){
 var empty LiquidityBuyReview
 if _,e:=s.validate(p);e!=nil{return empty,e}
 if ordinal==0||ordinal!=s.Ordinal{return empty,fmt.Errorf("wrong ordinal")}
 values:=[]*big.Int{}
 for _,raw:=range []string{base,quote,input,minimum}{
  v,e:=budgetInt(raw);if e!=nil{return empty,e};if v.Sign()==0{return empty,fmt.Errorf("zero input")}
  values=append(values,v)
 }
 valid:=false;for _,r:=range liquidityRates{if r==ceiling{valid=true}}
 if !valid{return empty,fmt.Errorf("unknown ceiling")}
 x,y,n,min:=values[0],values[1],values[2],values[3]
 normal:=liquidityQuote(x,y,n)
 if normal.Cmp(min)<0||normal.Cmp(x)>=0{return empty,fmt.Errorf("slippage")}
 fee:=new(big.Int).Quo(new(big.Int).Mul(n,big.NewInt(5)),big.NewInt(10000))
 a,v:=normal,new(big.Int);rate:=uint32(0);next:=s
 if approved{
  for i:=len(liquidityRates)-1;i>0;i--{
   r:=liquidityRates[i];if r>ceiling{continue}
   q:=new(big.Int).Quo(new(big.Int).Mul(n,big.NewInt(int64(r))),big.NewInt(1000000))
   if q.Sign()==0{continue}
   partial:=liquidityQuote(x,y,budgetSub(n,q));diff:=budgetSub(normal,partial)
   if partial.Sign()==0||diff.Sign()<=0{continue}
   candidate,e:=s.Spend(p,ordinal,diff.String());if e!=nil{continue}
   a,v,rate,next=partial,diff,r,candidate;break
  }
 }
 xx,yy:=budgetSub(x,a),budgetSub(budgetAdd(y,n),fee)
 if xx.Sign()<=0||yy.Sign()<=0||new(big.Int).Mul(xx,yy).Cmp(new(big.Int).Mul(x,y))<0||
  budgetAdd(a,v).Cmp(normal)!=0{return empty,fmt.Errorf("settlement invariant")}
 for _,z:=range []*big.Int{xx,yy,normal,v,fee}{if z.BitLen()>256{return empty,fmt.Errorf("settlement overflow")}}
 return LiquidityBuyReview{normal.String(),a.String(),v.String(),fee.String(),xx.String(),yy.String(),rate,next},nil
}
