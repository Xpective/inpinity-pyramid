package monetary

import "testing"

func TestLiquidityBudgetAccumulation(t *testing.T){
 // One unit here is a centi-INPI, for an exact 0.45 INPI refill.
 p:=LiquidityBudgetPolicy{"314100","314100"};s:=NewLiquidityBudget()
 for n:=uint64(1);n<=7000;n++ {var e error;s,e=s.Fund(p,n,"45");if e!=nil{t.Fatal(e)}}
 if s.Balance!="315000"||s.Credit!="314100"{t.Fatal(s)}
 before:=s
 if _,e:=s.Fund(p,7000,"45");e==nil{t.Fatal("replay")}
 if _,e:=s.Fund(p,7002,"45");e==nil{t.Fatal("gap")}
 if _,e:=s.Spend(p,7000,"314101");e==nil{t.Fatal("burst overflow")}
 if _,e:=s.Spend(p,6999,"1");e==nil{t.Fatal("stale spend")}
 if s!=before{t.Fatal("failed operation changed state")}
 var e error;s,e=s.Spend(p,7000,"197437");if e!=nil{t.Fatal(e)}
 if s.Credit!="116663"||s.Balance!="117563"{t.Fatal(s)}
 if _,e=s.Spend(p,7000,"116664");e==nil{t.Fatal("shared burst exceeded")}
 s,e=s.Fund(p,7001,"0");if e!=nil||s.Credit!="116663"{t.Fatal(s,e)}
 s,e=s.Fund(p,7002,"22");if e!=nil||s.Credit!="116685"{t.Fatal(s,e)}
}
func TestLiquidityBudgetPeriods(t *testing.T){
 p:=LiquidityBudgetPolicy{"100","100"};s:=LiquidityBudgetState{Ordinal:LiquidityBudgetYear,Funded:"1000",Spent:"900",Balance:"100",Credit:"100",DayFunded:"100",DaySpent:"90",YearFunded:"1000",YearSpent:"900"}
 var e error;s,e=s.Fund(p,LiquidityBudgetYear+1,"5");if e!=nil{t.Fatal(e)}
 if s.DaySpent!="0"||s.YearSpent!="0"||s.DayFunded!="5"||s.YearFunded!="5"||s.Credit!="100"{t.Fatal(s)}
 if _,e=s.Spend(p,s.Ordinal,"6");e==nil{t.Fatal("new period cap")}
 s,e=s.Spend(p,s.Ordinal,"5");if e!=nil||s.Balance!="100"||s.Spent!="905"{t.Fatal(s,e)}
 bad:=s;bad.Balance="101";if _,e=bad.Fund(p,s.Ordinal+1,"5");e==nil{t.Fatal("corruption")}
 for _,v:=range []string{"-1","01","1.0",""}{if _,e=s.Spend(p,s.Ordinal,v);e==nil{t.Fatal(v)}}
}
