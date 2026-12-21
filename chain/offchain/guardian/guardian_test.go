package guardian

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "strings"
 "testing"
)
func fixture(epoch uint32,from int64,previous string)(Registry,[]ed25519.PrivateKey){
 r:=Registry{Schema:Schema,Network:"test",Root:Root,Fingerprint:strings.Repeat("a",64),Epoch:epoch,
  From:from,Until:from+Rotation,Previous:previous}
 keys:=[]ed25519.PrivateKey{}
 for i:=0;i<12;i++{
  seed:=sha256.Sum256([]byte(fmt.Sprintf("test-only:%d:%d",epoch,i)))
  k:=ed25519.NewKeyFromSeed(seed[:]);keys=append(keys,k)
  r.Members=append(r.Members,Member{fmt.Sprintf("g-%02d",i),uint8(i/4),hex.EncodeToString(k.Public().(ed25519.PublicKey)),
   from-Qualification,true,fmt.Sprintf("%064x",i+1)})
 }
 return r,keys
}
func target(r Registry)Target{return Target{r.Network,r.Root,r.Fingerprint,1000,r.From,strings.Repeat("b",64)}}
func votes(r Registry,t Target,keys []ed25519.PrivateKey,ids ...int)[]Vote{
 out:=[]Vote{}
 for _,i:=range ids{out=append(out,Vote{r.Members[i].ID,hex.EncodeToString(ed25519.Sign(keys[i],Message(r,t,r.Members[i].ID)))})}
 return out
}
func TestThresholds(t *testing.T){
 r,k:=fixture(1,10*Year,"");q:=target(r);pin:=RegistryHash(r)
 for _,tc:=range []struct{ids []int;ok bool;groups int}{
  {nil,false,0},{[]int{0,1,2,3,4,5},false,1},{[]int{0,1,4,5,8,9},false,0},
  {[]int{0,1,2,4,5,6},true,2},{[]int{0,1,2,4,5,6,8,9,10},true,3},
 }{
  got,err:=Verify(Bundle{[]Registry{r},q,votes(r,q,k,tc.ids...)},pin,q.Checkpoint)
  if err!=nil||got.Attested!=tc.ok||got.QualifiedGroups!=tc.groups||got.ConsensusAuthority||got.ChainFinalityProven{
   t.Fatalf("%+v %v",got,err)
  }
 }
 // Exhaustive 4096 possible signer subsets, with expected group threshold.
 for mask:=0;mask<4096;mask++{
  var groups [3]int;var ids []int
  for i:=0;i<12;i++{if mask&(1<<i)!=0{ids=append(ids,i);groups[i/4]++}}
  n:=0;for _,g:=range groups{if g>=3{n++}}
  got,err:=Verify(Bundle{[]Registry{r},q,votes(r,q,k,ids...)},pin,q.Checkpoint)
  if err!=nil||got.Attested!=(n>=2){t.Fatalf("mask %d: %+v %v",mask,got,err)}
 }
}
func TestReplayRotationAndQualification(t *testing.T){
 r,k:=fixture(1,10*Year,"");q:=target(r);p:=RegistryHash(r)
 r2,k2:=fixture(2,r.Until,p);head:=RegistryHash(r2)
 b:=Bundle{[]Registry{r,r2},q,votes(r,q,k,0,1,2,4,5,6)}
 if x,e:=Verify(b,head,q.Checkpoint);e!=nil||!x.Attested||x.RegistryEpoch!=1{t.Fatalf("%+v %v",x,e)}
 b.Target.BlockTime=r.Until
 if _,e:=Verify(b,head,q.Checkpoint);e==nil{t.Fatal("old vote replayed after rotation")}
 b.Votes=votes(r2,b.Target,k2,0,1,2,4,5,6)
 if x,e:=Verify(b,head,q.Checkpoint);e!=nil||!x.Attested||x.RegistryEpoch!=2{t.Fatalf("%+v %v",x,e)}
 if _,e:=Verify(b,p,q.Checkpoint);e==nil{t.Fatal("untrusted successor")}
 b.History[1].Members[0].CitizenSince++
 if e:=ValidateHistory(b.History,RegistryHash(b.History[1]));e==nil{t.Fatal("underqualified member")}
}
func TestConflictsAndTamper(t *testing.T){
 r,k:=fixture(1,10*Year,"");q:=target(r);p:=RegistryHash(r)
 a:=Bundle{[]Registry{r},q,votes(r,q,k,0,1,2,4,5,6)}
 b:=a;b.Target.Checkpoint=strings.Repeat("c",64)
 b.Votes=votes(r,b.Target,k,1,2,3,8,9,10)
 got,e:=Conflicts(a,b,p)
 if e!=nil||fmt.Sprint(got)!="[g-01 g-02]"{t.Fatalf("%v %v",got,e)}
 b.Votes=a.Votes
 if _,e=Verify(b,p,b.Target.Checkpoint);e==nil{t.Fatal("cross-checkpoint replay")}
 a.Votes=append(a.Votes,a.Votes[0])
 if _,e=Verify(a,p,q.Checkpoint);e==nil{t.Fatal("duplicate signature")}
 r.Members[1].PublicKey=r.Members[0].PublicKey
 if e=ValidateHistory([]Registry{r},RegistryHash(r));e==nil{t.Fatal("duplicate key")}
}

func TestContextAndHistoricalKeyReassignment(t *testing.T){
 r,k:=fixture(1,10*Year,"");q:=target(r);pin:=RegistryHash(r)
 b:=Bundle{[]Registry{r},q,votes(r,q,k,0,1,2,4,5,6)}
 for _,change:=range []func(*Target){
  func(t *Target){t.Height+=1000},func(t *Target){t.BlockTime++},
  func(t *Target){t.Network="other"},func(t *Target){t.Fingerprint=strings.Repeat("d",64)},
 }{
  c:=b;change(&c.Target)
  if _,e:=Verify(c,pin,q.Checkpoint);e==nil{t.Fatal("context replay")}
 }
 r2,_:=fixture(2,r.Until,pin)
 r2.Members[1].PublicKey=r.Members[0].PublicKey
 if e:=ValidateHistory([]Registry{r,r2},RegistryHash(r2));e==nil{t.Fatal("historic key reassigned")}
 c:=b;c.Votes=votes(r,q,k,0,1,2)
 if got,e:=Verify(c,pin,q.Checkpoint);e!=nil||got.Attested{t.Fatal("one compromised group qualifies")}
}
