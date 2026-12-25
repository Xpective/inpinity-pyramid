package monetary

import (
 "strings"
 "testing"
)

func checkpointFixture()NativeCheckpointReview{
 v,a,b:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40)
 id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat("2",64),7}
 return NativeCheckpointReview{id,id,NativePrecompileSnapshot{EVMNativeSnapshot{"100",map[string]string{v:"60",a:"40"}},[]NativeCustodyClaim{{"citizen/1","citizen",v,a,"20"},{"reward/2","rewards",v,b,"30"}},strings.Repeat("3",64)}}
}
func TestNativeCheckpointBinding(t *testing.T){
 s:=checkpointFixture();pin,err:=NativeCheckpointPin(s);if err!=nil{t.Fatal(err)}
 if err=VerifyNativeCheckpoint(s,s.BankIdentity,pin);err!=nil{t.Fatal(err)}
 reordered:=s;reordered.State.Claims=[]NativeCustodyClaim{s.State.Claims[1],s.State.Claims[0]}
 if p,e:=NativeCheckpointPin(reordered);e!=nil||p!=pin{t.Fatal(p,e)}
 stale:=s;stale.ClaimsIdentity.StateHeight--
 if _,err=NativeCheckpointPin(stale);err==nil{t.Fatal("mixed heights")}
 stale=s;stale.ClaimsIdentity.AppHash=strings.Repeat("4",64)
 if _,err=NativeCheckpointPin(stale);err==nil{t.Fatal("mixed roots")}
 changed:=s;changed.State.Claims=append([]NativeCustodyClaim{},s.State.Claims...);changed.State.Claims[0].Units="19"
 if VerifyNativeCheckpoint(changed,s.BankIdentity,pin)==nil{t.Fatal("claim tampering")}
 other:=s.BankIdentity;other.StateHeight++
 if VerifyNativeCheckpoint(s,other,pin)==nil{t.Fatal("unexpected height")}
}
func TestNativeReservationCombined(t *testing.T){
 s:=checkpointFixture();pin,err:=NativeCheckpointPin(s);if err!=nil{t.Fatal(err)}
 c:=NativeCustodyClaim{"loan/3","credit",s.State.Claims[0].Custody,s.State.Claims[0].Owner,"10"}
 if err=ReviewNativeReservation(s,s.BankIdentity,pin,[]NativeCustodyClaim{c});err!=nil{t.Fatal(err)}
 c.Units="6";d:=c;d.ID="loan/4"
 if ReviewNativeReservation(s,s.BankIdentity,pin,[]NativeCustodyClaim{c,d})==nil{t.Fatal("batch overcommit")}
 if ReviewNativeReservation(s,s.BankIdentity,pin,[]NativeCustodyClaim{s.State.Claims[0]})==nil{t.Fatal("duplicate claim")}
 if p,e:=NativeCheckpointPin(s);e!=nil||p!=pin{t.Fatal("mutated source",e)}
}
func TestNativeUpgradeCompatibility(t *testing.T){
 s:=checkpointFixture();next:=s;next.BankIdentity.AppHash=strings.Repeat("4",64);next.ClaimsIdentity=next.BankIdentity;next.State.ModuleStateHash=strings.Repeat("5",64)
 p,err:=NativeCheckpointPin(s);if err!=nil{t.Fatal(err)};q,err:=NativeCheckpointPin(next);if err!=nil{t.Fatal(err)}
 a,b:=strings.Repeat("6",64),strings.Repeat("7",64)
 expected:=NativeUpgradeExpectation{s.BankIdentity,next.BankIdentity,p,q,a,b}
 if err=ReviewNativeUpgrade(s,next,expected,a,b);err!=nil{t.Fatal(err)}
 if ReviewNativeUpgrade(s,next,expected,a,a)==nil{t.Fatal("unapproved capability drift")}
 // Even a separately pinned changed claim cannot pass this no-economic-change gate.
 next.State.Claims=append([]NativeCustodyClaim{},s.State.Claims...);next.State.Claims[0].Units="19"
 expected.SuccessorPin,err=NativeCheckpointPin(next);if err!=nil{t.Fatal(err)}
 if ReviewNativeUpgrade(s,next,expected,a,b)==nil{t.Fatal("economic change accepted")}
}
