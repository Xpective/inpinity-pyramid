package monetary

import (
 "strings"
 "testing"
)

func TestUnifiedNativeCustodySources(t *testing.T){
 v,a:=strings.Repeat("a",40),strings.Repeat("b",40)
 bank:=EVMNativeSnapshot{"100",map[string]string{v:"80",a:"20"}}
 id:=NativeCheckpointIdentity{"fixture",strings.Repeat("c",64),strings.Repeat("d",64),12}
 roster:=[]string{"citizen","vault","rarity","liquidity","creator"}
 sources:=make([]NativeCustodySource,0,len(roster))
 for _,m:=range roster{sources=append(sources,NativeCustodySource{id,m,[]NativeCustodyClaim{{m+"/1",m,v,a,"16"}}})}
 claims,e:=ComposeNativeCustodyReview(bank,id,roster,sources);if e!=nil||len(claims)!=5||claims[0].ID!="citizen/1"{t.Fatal(claims,e)}
 for i,j:=0,len(sources)-1;i<j;i,j=i+1,j-1{sources[i],sources[j]=sources[j],sources[i]}
 again,e:=ComposeNativeCustodyReview(bank,id,roster,sources);if e!=nil||len(again)!=len(claims){t.Fatal(e)}
 for i:=range claims{if claims[i]!=again[i]{t.Fatal("unstable order")}}
 if _,e=ComposeNativeCustodyReview(bank,id,roster,sources[:4]);e==nil{t.Fatal("missing source accepted")}
 bad:=append([]NativeCustodySource(nil),sources...);bad[0].Identity.StateHeight++
 if _,e=ComposeNativeCustodyReview(bank,id,roster,bad);e==nil{t.Fatal("mixed checkpoint")}
 bad=append([]NativeCustodySource(nil),sources...);bad[0]=bad[1]
 if _,e=ComposeNativeCustodyReview(bank,id,roster,bad);e==nil{t.Fatal("duplicate source")}
 bad=append([]NativeCustodySource(nil),sources...);bad[0].Claims=append([]NativeCustodyClaim(nil),bad[0].Claims...);bad[0].Claims[0].Units="17"
 if _,e=ComposeNativeCustodyReview(bank,id,roster,bad);e==nil{t.Fatal("shared balance overbooked")}
 bad[0].Claims[0].Module="other"
 if _,e=ComposeNativeCustodyReview(bank,id,roster,bad);e==nil{t.Fatal("wrong source owner")}
}

func TestNativeCustodyIncrementalReview(t *testing.T){
 v,a,b,c:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40),strings.Repeat("d",40)
 initial:=EVMNativeSnapshot{"100",map[string]string{v:"60",a:"40"}}
 claims:=[]NativeCustodyClaim{{"citizen/1","citizen",v,a,"20"},{"vault/1","vault",v,b,"30"}}
 x,e:=NewNativeCustodyReviewIndex(initial,claims);if e!=nil{t.Fatal(e)}
 tx:=[]EVMNativeTransfer{{a,b,"10"},{b,c,"10"}}
 observed:=map[string]string{a:"30",b:"0",c:"10"}
 for _,bad:=range []map[string]string{{a:"30",c:"10"},{a:"29",b:"0",c:"11"},{a:"30",b:"0",c:"10",v:"60"}}{
  if x.ApplyTransfers("100",tx,bad)==nil{t.Fatal("bad observation")}
  if e=x.Reconcile(initial,claims);e!=nil{t.Fatal("failed batch mutated index",e)}
 }
 if x.ApplyTransfers("101",tx,observed)==nil{t.Fatal("supply changed")}
 if x.ApplyTransfers("100",[]EVMNativeTransfer{{v,a,"11"},{a,v,"11"}},map[string]string{v:"60",a:"40"})==nil{t.Fatal("temporary underfunding")}
 if e=x.ApplyTransfers("100",tx,observed);e!=nil{t.Fatal(e)}
 final:=EVMNativeSnapshot{"100",map[string]string{v:"60",a:"30",c:"10"}}
 if e=ReviewEVMNativeConservation(initial,final,tx);e!=nil{t.Fatal(e)}
 if e=x.Reconcile(final,claims);e!=nil{t.Fatal(e)}
 omitted:=EVMNativeSnapshot{"100",map[string]string{v:"59",a:"31",c:"10"}}
 if x.Reconcile(omitted,claims)==nil{t.Fatal("omitted write undetected")}
 changed:=append([]NativeCustodyClaim(nil),claims...);changed[0].Units="19"
 if x.Reconcile(final,changed)==nil{t.Fatal("claim drift")}
 if x.ApplyTransfers("100",tx,observed)==nil{t.Fatal("stale replay accepted")}
 if e=x.Reconcile(final,claims);e!=nil{t.Fatal("failed replay mutated index")}
}
