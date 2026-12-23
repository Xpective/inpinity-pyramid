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

func TestLiquiditySeedWithinExistingHybrid(t *testing.T){
 for _,v:=range []struct{gross,validator,capacity,seed,vault,net,hybrid,unreserved string;enabled bool}{
  {"100000000000000000000","45000000000000000000","14900000000000000000000000000","1000000000000000","2250000000000000000","42750000000000000000","450000000000000000","449000000000000000",true},
  {"100000000000000000000","45000000000000000000","14900000000000000000000000000","0","2250000000000000000","42750000000000000000","450000000000000000","450000000000000000",false},
  {"50000000000000000000","22500000000000000000","14900000000000000000000000000","500000000000000","1125000000000000000","21375000000000000000","225000000000000000","224500000000000000",true},
  {"25000000000000000000","11250000000000000000","14900000000000000000000000000","250000000000000","562500000000000000","10687500000000000000","112500000000000000","112250000000000000",true},
  {"100000000000000000000","45000000000000000000","11","2","11","44999999999999999989","2","0",true},
  {"100000000000000000000","45000000000000000000","0","0","0","45000000000000000000","0","0",true},
  {"1","1","11","0","0","1","0","0",true},
  {"0","0","11","0","0","0","0","0",true},
 }{
  got,e:=ReviewLiquiditySeed(v.gross,v.validator,v.capacity,v.enabled)
  if e!=nil||got.SeedIntent!=v.seed||got.Vault!=v.vault||got.ValidatorNet!=v.net||got.Hybrid!=v.hybrid||got.HybridUnreserved!=v.unreserved{t.Fatal(v,got,e)}
  baseline,e:=ReviewLiquiditySeed(v.gross,v.validator,v.capacity,false)
  if e!=nil||got.ValidatorNet!=baseline.ValidatorNet||got.Vault!=baseline.Vault||got.RemainingCapacity!=baseline.RemainingCapacity||got.LongTerm!=baseline.LongTerm||got.Matching!=baseline.Matching{t.Fatal("seed changed existing funding",got,baseline,e)}
 }
 for _,v:=range [][3]string{{"100","46","11"},{"-1","0","11"},{"01","1","11"},{"100000000000000000001","45000000000000000000","11"},{"100","45","14900000000000000000000000001"}}{
  if _,e:=ReviewLiquiditySeed(v[0],v[1],v[2],true);e==nil{t.Fatal("accepted invalid seed review",v)}
 }
}

func TestLiquidityFundingRecoveryExactCapacity(t *testing.T){
 p:=LiquidityBudgetPolicy{Burst:"100",PerTx:"100"}
 start,e:=NewLiquidityFundingState("11");if e!=nil{t.Fatal(e)}
 before:=LiquidityFundingBalances{"1000","0","0","0","1000"}
 after:=LiquidityFundingBalances{"989","8","2","1","1000"}
 next,e:=ReconcileLiquidityFunding(p,start,1,"1000",before,after)
 if e!=nil{t.Fatal(e)}
 if e=ValidateLiquidityFundingRecovery(p,next,"11",1,after);e!=nil{t.Fatal(e)}
 for _,change:=range []func(*LiquidityFundingState){
  func(s *LiquidityFundingState){s.RemainingCapacity="1"},
  func(s *LiquidityFundingState){s.LongFunded="7"},
  func(s *LiquidityFundingState){s.MatchingFunded="0"},
  func(s *LiquidityFundingState){s.Budget.Ordinal=2},
 }{bad:=next;change(&bad);if ValidateLiquidityFundingRecovery(p,bad,"11",1,after)==nil{t.Fatal("corrupt recovery accepted",bad)}}
 for _,change:=range []func(*LiquidityFundingBalances){
  func(b *LiquidityFundingBalances){b.Hybrid="1"},
  func(b *LiquidityFundingBalances){b.LongTerm="7"},
  func(b *LiquidityFundingBalances){b.Matching="0"},
  func(b *LiquidityFundingBalances){b.Supply="999"},
 }{bad:=after;change(&bad);if ValidateLiquidityFundingRecovery(p,next,"11",1,bad)==nil{t.Fatal("unbacked recovery accepted",bad)}}
 if ValidateLiquidityFundingRecovery(p,next,"12",1,after)==nil{t.Fatal("wrong original cap")}
 if ValidateLiquidityFundingRecovery(p,next,"11",2,after)==nil{t.Fatal("wrong ordinal")}
 // Spending from Hybrid must not restore cumulative principal capacity.
 spent,e:=next.Budget.Spend(p,1,"1");if e!=nil{t.Fatal(e)}
 next.Budget=spent;after.Hybrid="1"
 if e=ValidateLiquidityFundingRecovery(p,next,"11",1,after);e!=nil{t.Fatal(e)}
}
