package monetary

import "testing"

func TestLiquidityFundingReconciliation(t *testing.T){
 p:=LiquidityBudgetPolicy{Burst:"6480000000000000000000",PerTx:"6480000000000000000000"}
 initial,e:=NewLiquidityFundingState("14900000000000000000000000000");if e!=nil{t.Fatal(e)}
 before:=LiquidityFundingBalances{Validators:"45000000000000000000",LongTerm:"0",Hybrid:"0",Matching:"0",Supply:"90000000000000000000"}
 after:=LiquidityFundingBalances{Validators:"42750000000000000000",LongTerm:"1575000000000000000",Hybrid:"450000000000000000",Matching:"225000000000000000",Supply:before.Supply}
 next,e:=ReconcileLiquidityFunding(p,initial,1,before.Validators,before,after)
 if e!=nil||next.Budget.Balance!=after.Hybrid||next.LongFunded!=after.LongTerm||next.MatchingFunded!=after.Matching||
 next.RemainingCapacity!="14899999997750000000000000000"{t.Fatal(next,e)}
 for _,change:=range []func(*LiquidityFundingBalances){
  func(b *LiquidityFundingBalances){b.Hybrid="0"},
  func(b *LiquidityFundingBalances){b.Hybrid="450000000000000001"},
  func(b *LiquidityFundingBalances){b.LongTerm="0"},
  func(b *LiquidityFundingBalances){b.Matching="0"},
  func(b *LiquidityFundingBalances){b.Validators=before.Validators},
  func(b *LiquidityFundingBalances){b.Supply="90000000000000000001"},
 }{
  bad:=after;change(&bad)
  got,err:=ReconcileLiquidityFunding(p,initial,1,before.Validators,before,bad)
  if err==nil||got!=initial{t.Fatal("unbacked delta accepted",bad)}
 }
 if _,e=ReconcileLiquidityFunding(p,initial,2,before.Validators,before,after);e==nil{t.Fatal("reward gap")}
 if _,e=ReconcileLiquidityFunding(p,next,1,before.Validators,before,after);e==nil{t.Fatal("reward replay")}
 // Zero allocation still advances the ordinal, but never funds credit.
 zero,e:=ReconcileLiquidityFunding(p,next,2,"0",after,after)
 if e!=nil||zero.Budget.Ordinal!=2||zero.Budget.Funded!=next.Budget.Funded||zero.RemainingCapacity!=next.RemainingCapacity{t.Fatal(zero,e)}
 // Remaining cap tail: 11 base units split 8/2/1.
 tail,e:=NewLiquidityFundingState("11");if e!=nil{t.Fatal(e)}
 final:=LiquidityFundingBalances{"44999999999999999989","8","2","1",before.Supply}
 got,e:=ReconcileLiquidityFunding(p,tail,1,before.Validators,before,final)
 if e!=nil||got.RemainingCapacity!="0"||got.Budget.Funded!="2"||got.LongFunded!="8"||got.MatchingFunded!="1"{t.Fatal(got,e)}
 if _,e=NewLiquidityFundingState("14900000000000000000000000001");e==nil{t.Fatal("cap overflow")}
}
func TestLiquidityLPCoverage(t *testing.T){
 snapshot:=LiquidityPoolSnapshot{BaseReserve:"40000000000000000000000000",QuoteReserve:"20000000000",Shares:"100000",LockedShares:"100000"}
 ok,e:=ReviewLiquidityLPCoverage(snapshot,"100000","100000")
 if e!=nil||!ok{t.Fatal(ok,e)}
 for _,row:=range [][2]string{{"100001","100000"},{"100000","99999"},{"100000","100001"},{"0","0"},{"01","01"}}{
  ok,e=ReviewLiquidityLPCoverage(snapshot,row[0],row[1]);if e==nil||ok{t.Fatal(row)}
 }
 snapshot.LockedShares="99999"
 ok,e=ReviewLiquidityLPCoverage(snapshot,"100000","99999")
 if e!=nil||ok{t.Fatal("public LP must not enable hybrid",ok,e)}
}
