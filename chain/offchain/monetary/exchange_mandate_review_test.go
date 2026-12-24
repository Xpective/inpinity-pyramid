package monetary

import (
 "crypto/ed25519"
 "encoding/hex"
 "reflect"
 "strings"
 "testing"
)

func TestExchangeReservationSharedProtectedBudget(t *testing.T){
 g,v,base,routes,gpin,initial,f,b,a:=globalRewardFixture(t)
 reward,funding,e:=ReviewGlobalRewardFunding(g,v,base,routes,gpin,initial,f,1,"100000000000000000000",b.Validators,b,a)
 if e!=nil{t.Fatal(e)}
 _,_,roster,keys,_,_,_,_:=releaseFixture(t)
 rp,e:=LiquidityRosterPin(roster);if e!=nil{t.Fatal(e)}
 p:=ExchangeMandatePolicy{Schema:ExchangeMandateSchema,RewardHash:gpin,RosterHash:rp,ReserveFloor:"400000000000000000",Ceiling:"600000000000000000",PerTx:"200000000000000000",StartOrdinal:1,Venues:[]ExchangeVenue{
  {"cex-fixture","cex",strings.Repeat("1",40),"quote",strings.Repeat("a",64),"300000000000000000"},
  {"dex-fixture","dex",strings.Repeat("2",40),"quote",strings.Repeat("b",64),"300000000000000000"},
 }}
 pin,e:=ExchangeMandatePolicyPin(p,g,v,base,routes);if e!=nil{t.Fatal(e)}
 s,e:=NewExchangeReservationState(p,g,v,base,routes,pin);if e!=nil{t.Fatal(e)}
 sign:=func(o ExchangeMandate)[]LiquidityObservationSignature{
  raw,e:=ExchangeMandateBytes(o);if e!=nil{t.Fatal(e)}
  out:=[]LiquidityObservationSignature{}
  for _,k:=range roster.Keys[:2]{out=append(out,LiquidityObservationSignature{k,hex.EncodeToString(ed25519.Sign(keys[k],raw))})}
  return out
 }
 reserve:=func(s ExchangeReservationState,o ExchangeMandate,sigs []LiquidityObservationSignature)(ExchangeReservationState,error){
  return ReserveExchangeMandate(p,g,v,base,routes,pin,roster,s,reward,funding,a,o,sigs)
 }
 first:=ExchangeMandate{pin,"cex-fixture",strings.Repeat("c",64),"200000000000000000",1,1,1}
 next,e:=reserve(s,first,sign(first));if e!=nil{t.Fatal(e)}
 if len(s.Records)!=0{t.Fatal("mutated prior")}
 second:=ExchangeMandate{pin,"dex-fixture",strings.Repeat("d",64),"200000000000000000",2,1,1}
 two,e:=reserve(next,second,sign(second));if e!=nil{t.Fatal(e)}
 check,e:=ReviewExchangeReservations(p,g,v,base,routes,pin,roster,two,reward,funding,a)
 if e!=nil||check.Reserved!="400000000000000000"||check.ProtectedUnreserved!="500000000000000000"||check.NextNonce!=3||check.TransferAuthorized||check.ProductionAuthorized{t.Fatal(check,e)}
 // Freshly signed mandates still cannot exceed the venue or common floor.
 for _,o:=range []ExchangeMandate{
  {pin,"cex-fixture",strings.Repeat("e",64),"100000000000000001",3,1,1},
  {pin,"dex-fixture",strings.Repeat("d",64),"1",3,1,1},
  {pin,"dex-fixture",strings.Repeat("e",64),"1",2,1,1},
  {pin,"dex-fixture",strings.Repeat("e",64),"1",3,2,2},
  {pin,"unknown",strings.Repeat("e",64),"1",3,1,1},
 }{got,e:=reserve(two,o,sign(o));if e==nil||!reflect.DeepEqual(got,two){t.Fatal("accepted invalid mandate",o,e)}}
 third:=ExchangeMandate{pin,"cex-fixture",strings.Repeat("e",64),"100000000000000000",3,1,1}
 sigs:=sign(third)
 for _,bad:=range [][]LiquidityObservationSignature{sigs[:1],{sigs[0],sigs[0]}}{
  if _,e=reserve(two,third,bad);e==nil{t.Fatal("bad quorum")}
 }
 changed:=third;changed.Units="1"
 if _,e=reserve(two,changed,sigs);e==nil{t.Fatal("modified order")}
 three,e:=reserve(two,third,sigs);if e!=nil{t.Fatal(e)}
 fourth:=ExchangeMandate{pin,"dex-fixture",strings.Repeat("f",64),"1",4,1,1}
 if _,e=reserve(three,fourth,sign(fourth));e==nil{t.Fatal("protected floor breached")}
 badBank:=a;badBank.LongTerm="1"
 if _,e=ReviewExchangeReservations(p,g,v,base,routes,pin,roster,three,reward,funding,badBank);e==nil{t.Fatal("unbacked budget")}
 bad:=p;bad.Venues=append([]ExchangeVenue{},p.Venues...);bad.Venues[1].Destination=bad.Venues[0].Destination
 if _,e=ExchangeMandatePolicyPin(bad,g,v,base,routes);e==nil{t.Fatal("aliased venue")}
 later,lf,e:=ReviewGlobalRewardFunding(g,v,base,routes,gpin,reward,funding,2,"0","0",a,a)
 if e!=nil{t.Fatal(e)}
 check,e=ReviewExchangeReservations(p,g,v,base,routes,pin,roster,three,later,lf,a)
 if e!=nil||check.Reserved!="500000000000000000"{t.Fatal("expired reservation reopened",check,e)}
}
