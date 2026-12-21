package keypolicy

import (
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "encoding/hex"
 "testing"
)
func fixture(t *testing.T)(Epoch,[]*ecdsa.PrivateKey){
 t.Helper();e:=Epoch{Schema:Schema,Network:"fixture-1",GenesisRoot:Root,Fingerprint:Root,Version:1,From:100,Until:1000000}
 keys:=[]*ecdsa.PrivateKey{}
 for n,id:=range []string{"a","b","c","d"}{
  k,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if err!=nil{t.Fatal(err)}
  role:="treasury";if n==3{role="operator"}
  e.Keys=append(e.Keys,Key{id,role,hex.EncodeToString(elliptic.MarshalCompressed(k.Curve,k.X,k.Y))});keys=append(keys,k)
 }
 return e,keys
}
func signed(t *testing.T,e Epoch,k []*ecdsa.PrivateKey,nonce,units uint64)Entry{
 t.Helper()
 i:=Intent{RegistryHead:EpochHash(e),Network:e.Network,GenesisRoot:Root,Fingerprint:e.Fingerprint,Asset:"TEST_INPI",Recipient:"fixture-recipient",Purpose:"approved_treasury_review",PolicyHash:PolicyHash(e,"TEST_INPI",100,60),Nonce:nonce,Units:units,Proposed:e.From,NotBefore:e.From+Delay,Expires:e.Until}
 h:=SigningDigest(i);a:=[]Approval{}
 for n:=0;n<2;n++{sig,err:=ecdsa.SignASN1(rand.Reader,k[n],h[:]);if err!=nil{t.Fatal(err)};a=append(a,Approval{e.Keys[n].ID,hex.EncodeToString(sig)})}
 return Entry{i,a,i.NotBefore}
}
func TestTreasuryThresholdAndBudget(t *testing.T){
 e,k:=fixture(t);p:=EpochHash(e);a:=signed(t,e,k,1,60);b:=signed(t,e,k,2,40)
 run:=func(entries ...Entry)(Report,error){return Replay([]Epoch{e},p,"TEST_INPI",100,60,entries)}
 out,err:=run(a,b);if err!=nil||out.Remaining!=0||out.Accepted!=2||out.ExecutionEnabled{t.Fatalf("bad replay %+v %v",out,err)}
 again,err:=run(a,b);if err!=nil||again!=out{t.Fatal("replay drift")}
 for _,bad:=range []func(*Entry){
  func(x *Entry){x.Approvals=x.Approvals[:1]},
  func(x *Entry){x.Approvals[1]=x.Approvals[0]},
  func(x *Entry){x.Approvals[1].ID="d"},
  func(x *Entry){x.Intent.Recipient="other"},
  func(x *Entry){x.ObservedAt--},
  func(x *Entry){x.ObservedAt=x.Intent.Expires},
  func(x *Entry){x.Intent.Network="other"},
 }{
  c:=a;c.Approvals=append([]Approval(nil),a.Approvals...);bad(&c);if _,err=run(c);err==nil{t.Fatal("invalid intent accepted")}
 }
 if _,err=run(a,a);err==nil{t.Fatal("nonce replay")}
 if _,err=Replay([]Epoch{e},p,"TEST_INPI",101,60,[]Entry{a});err==nil{t.Fatal("signed budget context changed")}
 if _,err=Replay([]Epoch{e},p,"TEST_INPI",100,61,[]Entry{a});err==nil{t.Fatal("signed limit context changed")}
 if _,err=run(a,signed(t,e,k,2,41));err==nil{t.Fatal("overspend")}
}
func TestRotationRejectsOldAndReassignedKeys(t *testing.T){
 e,k:=fixture(t);next,_:=fixture(t);next.Version=2;next.From=e.Until;next.Until=next.From+1000000;next.Previous=EpochHash(e)
 history:=[]Epoch{e,next};pin:=EpochHash(next)
 if err:=Validate(history,pin);err!=nil{t.Fatal(err)}
 a:=signed(t,e,k,1,1);a.ObservedAt=next.From+Delay
 if _,err:=Replay(history,pin,"TEST_INPI",100,60,[]Entry{a});err==nil{t.Fatal("old intent after rotation")}
 third:=e;third.Version=3;third.From=next.Until;third.Until=third.From+1000000;third.Previous=pin
 if err:=Validate(append(history,third),EpochHash(third));err==nil{t.Fatal("retired key reactivated")}
 bad:=next;bad.Keys=append([]Key(nil),next.Keys...);bad.Keys[0].PublicKey=e.Keys[3].PublicKey
 if err:=Validate([]Epoch{e,bad},EpochHash(bad));err==nil{t.Fatal("role reassignment")}
}
