package monetary

import (
 "math/big"
 "testing"
)
func TestLiquidityBuyReview(t *testing.T){
 p:=LiquidityBudgetPolicy{"6480000000000000000000","6480000000000000000000"}
 s:=NewLiquidityBudget()
 for i:=uint64(1);i<=14000;i++{var err error;s,err=s.Fund(p,i,"450000000000000000");if err!=nil{t.Fatal(err)}}
 x:="40000000000000000000000000";y:="20000000000"
 for _,n:=range []string{"100000000","1000000000"}{
  ordinary,e:=ReviewLiquidityBuy(p,s,s.Ordinal,x,y,n,"1",0,false);if e!=nil{t.Fatal(e)}
  for _,rate:=range liquidityRates{
   b,e:=ReviewLiquidityBuy(p,s,s.Ordinal,x,y,n,"1",rate,true);if e!=nil{t.Fatal(e)}
   if b.Output!=ordinary.Output||b.ProtocolFee!=ordinary.ProtocolFee||b.Rate>rate{t.Fatal(b)}
   if rate==3141{
    expected:=map[string][3]string{
     "100000000":{"198410921556043125021766","620127080987329105389","50000"},
     "1000000000":{"1899318950326237081487831","5683336394010047066735","500000"},
    }[n]
    if b.Rate!=rate||b.Output!=expected[0]||b.VaultOutput!=expected[1]||b.ProtocolFee!=expected[2]{t.Fatal("independent Python vector mismatch",b)}
   }
   a,_:=new(big.Int).SetString(b.PoolOutput,10);v,_:=new(big.Int).SetString(b.VaultOutput,10)
   if a.Add(a,v).String()!=b.Output{t.Fatal("output conservation")}
  }
 }
 if _,e:=ReviewLiquidityBuy(p,s,s.Ordinal,x,y,"100000000",x,3141,true);e==nil{t.Fatal("minOut")}
 if _,e:=ReviewLiquidityBuy(p,s,s.Ordinal,x,y,"100000000","1",999,true);e==nil{t.Fatal("factor")}
 empty:=NewLiquidityBudget();empty,e:=empty.Fund(p,1,"0");if e!=nil{t.Fatal(e)}
 b,e:=ReviewLiquidityBuy(p,empty,1,x,y,"100000000","1",31410,true)
 if e!=nil||b.Rate!=0||b.Budget!=empty{t.Fatal(b,e)}
}
