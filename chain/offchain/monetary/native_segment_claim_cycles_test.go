package monetary

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestNativeClaimCyclesAcrossSegments(t *testing.T) {
 dir:=t.TempDir();if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 owner,vault:=strings.Repeat("a",40),strings.Repeat("b",64)
 claim:=NativeCustodyClaim{ID:"citizen/"+owner,Module:"citizen",Custody:vault,Owner:owner,Units:"10"}
 remaining:=claim;remaining.Units="6"
 point:=func(h int64,root,av,vv string,claims []NativeCustodyClaim)NativeCheckpointReview{
  id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat(root,64),h}
  balances:=map[string]string{owner:av};if vv!="0"{balances[vault]=vv}
  return NativeCheckpointReview{id,id,NativePrecompileSnapshot{EVMNativeSnapshot{"100",balances},claims,strings.Repeat("9",64)}}
 }
 first:=point(89,"2","90","10",[]NativeCustodyClaim{claim})
 partial:=point(90,"3","94","6",[]NativeCustodyClaim{remaining})
 retained:=point(91,"4","94","6",[]NativeCustodyClaim{remaining})
 released:=point(92,"5","100","0",nil)
 relocked:=point(93,"6","90","10",[]NativeCustodyClaim{claim})
 pin:=func(p NativeCheckpointReview)string{t.Helper();s,e:=NativeCheckpointPin(p);if e!=nil{t.Fatal(e)};return s}
 opening:=strings.Repeat("d",64) // independent seed fixture, not keeper proof
 seed:=map[string]string{claim.ID:opening}
 write:=func(name string,start,end NativeCheckpointReview,kind string,c NativeCustodyClaim,units,cycle string,active map[string]string)(NativeSegmentAnchor,map[string]string){
  t.Helper()
  path:=filepath.Join(dir,name)
  j:=NativeInvariantJournal{Initial:start};head:=pin(start)
  if kind!=""{
   from,to:=vault,owner;if kind=="fund"{from,to=owner,vault}
   observed:=map[string]string{}
   for _,address:=range []string{from,to}{v:=end.State.Bank.Balances[address];if v==""{v="0"};observed[address]=v}
   e:=NativeInvariantEntry{Sequence:1,Previous:head,Supply:"100",Transfers:[]EVMNativeTransfer{{From:from,To:to,Amount:units}},Observed:observed,
    Claim:&NativeInvariantClaimChange{Kind:kind,Claim:c,Units:units,Cycle:cycle}}
   var err error;head,err=NativeInvariantEntryPin(e);if err!=nil{t.Fatal(err)}
   j.Entries=[]NativeInvariantEntry{e}
  }
  next,err:=SaveNativeInvariantJournalWithCycles(path,j,start.BankIdentity,pin(start),head,end.State.Bank,end.State.Claims,active)
  if err!=nil{t.Fatal(err)}
  return NativeSegmentAnchor{path,start.BankIdentity,end.BankIdentity,pin(start),head,pin(end)},next
 }
 a,active:=write("partial",first,partial,"settle",claim,"4",opening,seed)
 if active[claim.ID]!=opening||seed[claim.ID]!=opening{t.Fatal("partial changed identity")}
 b,active:=write("empty",partial,retained,"",claim,"","",active)
 if active[claim.ID]!=opening{t.Fatal("empty changed identity")}
 c,active:=write("release",retained,released,"settle",remaining,"6",opening,active)
 if len(active)!=0{t.Fatal("closed identity retained")}
 reopened,err:=NativeClaimCycleID(pin(released),1,claim);if err!=nil||reopened==opening{t.Fatal("relock cycle",err)}
 d,active:=write("relock",released,relocked,"fund",claim,"10",reopened,active)
 if active[claim.ID]!=reopened{t.Fatal("relock identity")}
 anchors:=[]NativeSegmentAnchor{a,b,c,d};ends:=[]NativeCheckpointReview{partial,retained,released,relocked}
 idx,got,err:=RecoverNativeInvariantSegmentsWithCycles(anchors,ends,pin(first),pin(relocked),seed)
 if err!=nil||got[claim.ID]!=reopened||idx.Reconcile(relocked.State.Bank,relocked.State.Claims)!=nil{t.Fatal("rotation recovery",err)}
 if idx,err:=RecoverNativeInvariantSegments(anchors,ends,pin(first),pin(relocked));err==nil||idx!=nil{t.Fatal("legacy recovery accepted dynamic segments")}
 reject:=func(rows []NativeSegmentAnchor,points []NativeCheckpointReview,s map[string]string){
  t.Helper();x,cycles,err:=RecoverNativeInvariantSegmentsWithCycles(rows,points,pin(first),pin(relocked),s)
  if err==nil||x!=nil||cycles!=nil{t.Fatal("invalid rotation exposed partial state")}
 }
 reject(anchors,ends,nil)
 reject(anchors,ends,map[string]string{claim.ID:strings.Repeat("e",64)})
 reject(anchors[:3],ends[:3],seed)
 // A standalone segment can use a locally re-anchored identity, but
 // that identity must not settle an existing occurrence during rotation.
 local,err:=NativeClaimCycleID(pin(retained),0,remaining);if err!=nil{t.Fatal(err)}
 e:=NativeInvariantEntry{Sequence:1,Previous:pin(retained),Supply:"100",Transfers:[]EVMNativeTransfer{{From:vault,To:owner,Amount:"6"}},Observed:map[string]string{vault:"0",owner:"100"},Claim:&NativeInvariantClaimChange{Kind:"settle",Claim:remaining,Units:"6",Cycle:local}}
 badHead,err:=NativeInvariantEntryPin(e);if err!=nil{t.Fatal(err)}
 badJournal:=NativeInvariantJournal{Initial:retained,Entries:[]NativeInvariantEntry{e}}
 badPath:=filepath.Join(dir,"reanchored")
 if err:=SaveNativeInvariantJournal(badPath,badJournal,retained.BankIdentity,pin(retained),badHead,released.State.Bank,nil);err!=nil{t.Fatal(err)}
 bad:=append([]NativeSegmentAnchor(nil),anchors...);bad[2].Path=badPath;bad[2].Head=badHead
 reject(bad,ends,seed)
 got[claim.ID]="mutated"
 if seed[claim.ID]!=opening{t.Fatal("seed alias")}
}
