package monetary

import (
 "reflect"
 "sort"
 "strings"
 "testing"
)

func globalRewardFixture(t *testing.T)(GlobalRewardPolicy,VaultIncentivePolicy,LiquidityPolicyManifest,[]LiquidityPolicyManifest,string,GlobalRewardState,LiquidityFundingState,LiquidityFundingBalances,LiquidityFundingBalances){
 t.Helper();v,base,f,b,a,ip:=vaultIncentiveFixture(t)
 second:=base.Identity;second.PoolID="second-pool";second.LPDenom="secondlp";second.LPCustody=strings.Repeat("8",40)
 route,e:=BuildPlannedLiquidityPolicyManifest(second,base.Budget);if e!=nil{t.Fatal(e)}
 routes:=[]LiquidityPolicyManifest{base,route}
 sort.Slice(routes,func(i,j int)bool{x,_:=LiquidityPolicyManifestPin(routes[i]);y,_:=LiquidityPolicyManifestPin(routes[j]);return x<y})
 p:=GlobalRewardPolicy{Schema:GlobalRewardSchema,IncentiveHash:ip}
 for i,r:=range routes{h,_:=LiquidityPolicyManifestPin(r);weight:=uint32(6000);if i==1{weight=4000};p.Programs=append(p.Programs,RewardProgram{h,weight})}
 pin,e:=GlobalRewardPolicyPin(p,v,base,routes);if e!=nil{t.Fatal(e)}
 s,e:=NewGlobalRewardState(p,v,base,routes,pin);if e!=nil{t.Fatal(e)}
 return p,v,base,routes,pin,s,f,b,a
}
func TestGlobalRewardConservation(t *testing.T){
 p,v,base,routes,pin,s,f,b,a:=globalRewardFixture(t)
 out,next,e:=ReviewGlobalRewardFunding(p,v,base,routes,pin,s,f,1,"100000000000000000000",b.Validators,b,a)
 if e!=nil||out.NativeFunded!="337500000000000000"||out.Protected!="900000000000000000"||out.Programs[0].Funded!="202500000000000000"||out.Programs[1].Funded!="135000000000000000"||next.LongFunded!=a.LongTerm{t.Fatal(out,e)}
 if s.Programs[0].Funded!="0"{t.Fatal("mutated input")}
 zero,final,e:=ReviewGlobalRewardFunding(p,v,base,routes,pin,out,next,2,"0","0",a,a)
 if e!=nil||zero.Ordinal!=2||zero.NativeFunded!=out.NativeFunded||!reflect.DeepEqual(zero.Programs,out.Programs)||final.RemainingCapacity!=next.RemainingCapacity{t.Fatal(zero,e)}
 if got,ff,e:=ReviewGlobalRewardFunding(p,v,base,routes,pin,out,next,1,"0","0",a,a);e==nil||!reflect.DeepEqual(got,out)||ff!=next{t.Fatal("replay accepted")}
 bad:=out;bad.Programs=append([]RewardProgramTotal{},out.Programs...);bad.Programs[0].Funded="202500000000000001";bad.Protected="899999999999999999"
 if _,_,e=ReviewGlobalRewardFunding(p,v,base,routes,pin,bad,next,2,"0","0",a,a);e==nil{t.Fatal("reallocated protected principal")}
}
func TestGlobalRewardPolicyAndFundingRejection(t *testing.T){
 p,v,base,routes,pin,s,f,b,a:=globalRewardFixture(t)
 for _,weights:=range [][2]uint32{{6000,4001},{5000,4000},{10000,0},{^uint32(0),1}}{
  bad:=p;bad.Programs=append([]RewardProgram{},p.Programs...);bad.Programs[0].WeightBPS=weights[0];bad.Programs[1].WeightBPS=weights[1]
  if _,e:=GlobalRewardPolicyPin(bad,v,base,routes);e==nil{t.Fatal("invalid weights",weights)}
 }
 bad:=p;bad.Programs=append([]RewardProgram{},p.Programs...);bad.Programs[0].WeightBPS=5000;bad.Programs[1].WeightBPS=5000
 if _,_,e:=ReviewGlobalRewardFunding(bad,v,base,routes,pin,s,f,1,"100000000000000000000",b.Validators,b,a);e==nil{t.Fatal("changed policy")}
 if _,e:=GlobalRewardPolicyPin(p,v,base,[]LiquidityPolicyManifest{routes[0],routes[0]});e==nil{t.Fatal("duplicate route")}
 a.LongTerm="1575000000000000001"
 if got,ff,e:=ReviewGlobalRewardFunding(p,v,base,routes,pin,s,f,1,"100000000000000000000",b.Validators,b,a);e==nil||!reflect.DeepEqual(got,s)||ff!=f{t.Fatal("unfunded reward")}
}
func TestGlobalRewardRoundingAndStart(t *testing.T){
 p,v,base,routes,_,_,f,b,a:=globalRewardFixture(t)
 v.StartOrdinal=2;ip,e:=VaultIncentivePolicyPin(v,base);if e!=nil{t.Fatal(e)};p.IncentiveHash=ip
 pin,e:=GlobalRewardPolicyPin(p,v,base,routes);if e!=nil{t.Fatal(e)}
 s,e:=NewGlobalRewardState(p,v,base,routes,pin);if e!=nil{t.Fatal(e)}
 got,_,e:=ReviewGlobalRewardFunding(p,v,base,routes,pin,s,f,1,"100000000000000000000",b.Validators,b,a)
 if e!=nil||got.Protected!=a.LongTerm||got.NativeFunded!="0"||got.Programs[0].Funded!="0"||got.Programs[1].Funded!="0"{t.Fatal(got,e)}
 // A final funding increment of 9 units: 1 LP unit, 1 native unit,
 // neither LP route receives enough for a whole unit; dust protected.
 p,v,base,routes,pin,s,f,b,a=globalRewardFixture(t)
 // Choose a valid small reward: 400 gross -> 180 validator -> 9 vault.
 b=LiquidityFundingBalances{"180","0","0","0","360"};a=LiquidityFundingBalances{"171","8","1","0","360"}
 got,_,e=ReviewGlobalRewardFunding(p,v,base,routes,pin,s,f,1,"400","180",b.Validators,b,a)
 if e!=nil||got.NativeFunded!="1"||got.Protected!="7"||got.Programs[0].Funded!="0"||got.Programs[1].Funded!="0"{t.Fatal(got,e)}
}
