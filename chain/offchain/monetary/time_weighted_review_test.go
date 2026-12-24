package monetary

import (
 "reflect"
 "strings"
 "testing"
)

func TestTimeWeightedProspectiveAndConservation(t *testing.T){
 g,v,base,routes,gpin,gs,f,b,a:=globalRewardFixture(t)
 p:=TimeStakePolicy{TimeWeightedSchema,gpin,[]TimeStakeBinding{{"native","uinpi",strings.Repeat("1",40)}}}
 for i,r:=range routes{p.Bindings=append(p.Bindings,TimeStakeBinding{g.Programs[i].PoolPolicyHash,r.Identity.LPDenom,strings.Repeat(string(rune('2'+i)),40)})}
 pin,e:=TimeStakePolicyPin(p,g,v,base,routes);if e!=nil{t.Fatal(e)}
 s,e:=NewTimeStakeState(p,g,v,base,routes,pin);if e!=nil{t.Fatal(e)}
 alice,bob:=strings.Repeat("a",40),strings.Repeat("b",40)
 snap:=func(nativeSupply string,rows []TimeStakePosition,held string)[]TimeStakeSnapshot{
  out:=[]TimeStakeSnapshot{};for i,x:=range p.Bindings{supply,locked:=nativeSupply,"0";if i>0{supply,locked="1000","100"};out=append(out,TimeStakeSnapshot{x,held,supply,locked,rows})};return out
 }
 gross:="100000000000000000000"
 empty:=snap(b.Supply,nil,"0");one:=snap(b.Supply,[]TimeStakePosition{{alice,"100"}},"100")
 s1,g1,f1,e:=ReviewTimeWeightedFunding(p,g,v,base,routes,pin,s,gs,f,1,gross,b.Validators,b,a,empty,one)
 if e!=nil{t.Fatal(e)}
 for _,x:=range s1.Programs{if x.Unassigned!=x.Funded||x.Accounts[0].Accrued!="0"{t.Fatal("retroactive credit",x)}}
 // A second completed issuance; old participants earn the increment,
 // the newly added participant is eligible only for the third ordinal.
 b2:=LiquidityFundingBalances{"87750000000000000000",a.LongTerm,a.Hybrid,a.Matching,"180000000000000000000"}
 a2:=LiquidityFundingBalances{"85500000000000000000","3150000000000000000","900000000000000000","450000000000000000",b2.Supply}
 one=snap(b2.Supply,[]TimeStakePosition{{alice,"100"}},"100")
 two:=snap(b2.Supply,[]TimeStakePosition{{alice,"100"},{bob,"100"}},"200")
 s2,g2,f2,e:=ReviewTimeWeightedFunding(p,g,v,base,routes,pin,s1,g1,f1,2,gross,"45000000000000000000",b2,a2,one,two)
 if e!=nil{t.Fatal(e)}
 if s2.Programs[0].Accounts[0].Accrued!="337500000000000000"||s2.Programs[0].Accounts[1].Accrued!="0"{t.Fatal(s2)}
 b3:=LiquidityFundingBalances{"130500000000000000000",a2.LongTerm,a2.Hybrid,a2.Matching,"270000000000000000000"}
 a3:=LiquidityFundingBalances{"128250000000000000000","4725000000000000000","1350000000000000000","675000000000000000",b3.Supply}
 two=snap(b3.Supply,[]TimeStakePosition{{alice,"100"},{bob,"100"}},"200")
 exit:=snap(b3.Supply,[]TimeStakePosition{{bob,"100"}},"100")
 s3,g3,f3,e:=ReviewTimeWeightedFunding(p,g,v,base,routes,pin,s2,g2,f2,3,gross,"45000000000000000000",b3,a3,two,exit)
 if e!=nil{t.Fatal(e)}
 n:=s3.Programs[0];if n.Accounts[0].Accrued!="506250000000000000"||n.Accounts[0].Stake!="0"||n.Accounts[1].Accrued!="168750000000000000"||n.Unassigned!="337500000000000000"{t.Fatal(n)}
 // zero-reward ordinal preserves accrued positions, even after exit.
 s4,_,_,e:=ReviewTimeWeightedFunding(p,g,v,base,routes,pin,s3,g3,f3,4,"0","0",a3,a3,exit,exit)
 if e!=nil||!reflect.DeepEqual(s4.Programs,s3.Programs){t.Fatal(s4,e)}
 if _,_,_,e=ReviewTimeWeightedFunding(p,g,v,base,routes,pin,s3,g3,f3,3,"0","0",a3,a3,exit,exit);e==nil{t.Fatal("replay")}
 for _,fault:=range []string{"prior","duplicate","coverage","locked","funding","state"}{
  prev,next:=snap(b3.Supply,[]TimeStakePosition{{alice,"100"},{bob,"100"}},"200"),snap(b3.Supply,[]TimeStakePosition{{bob,"100"}},"100")
  bad:=s2;aa:=a3
  switch fault{
  case "prior":prev[0].Positions=[]TimeStakePosition{{alice,"200"}}
  case "duplicate":next[0].Positions=[]TimeStakePosition{{bob,"50"},{bob,"50"}}
  case "coverage":next[0].Held="101"
  case "locked":next[1].ProtocolLocked="901"
  case "funding":aa.LongTerm="1"
  case "state":bad.Programs=append([]TimeStakeProgram{},s2.Programs...);bad.Programs[0].Unassigned="0"
  }
  got,gg,ff,e:=ReviewTimeWeightedFunding(p,g,v,base,routes,pin,bad,g2,f2,3,gross,"45000000000000000000",b3,aa,prev,next)
  if e==nil||!reflect.DeepEqual(got,bad)||!reflect.DeepEqual(gg,g2)||ff!=f2{t.Fatal("bad transition",fault,e)}
 }
}
