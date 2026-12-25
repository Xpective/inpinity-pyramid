package monetary

import("os";"path/filepath";"strings";"testing")

func TestNativeEconomicReplayArchive(t *testing.T){
 a:=strings.Repeat("a",40)
 point:=func(h int64,root string)NativeCheckpointReview{
  id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat(root,64),h}
  return NativeCheckpointReview{id,id,NativePrecompileSnapshot{EVMNativeSnapshot{"100",map[string]string{a:"100"}},nil,strings.Repeat("9",64)}}
 }
 p,q,r:=point(10,"2"),point(11,"3"),point(12,"4")
 pin:=func(p NativeCheckpointReview)string{t.Helper();v,e:=NativeCheckpointPin(p);if e!=nil{t.Fatal(e)};return v}
 initial:=NativeEconomicReplayReview{Identity:p.BankIdentity,CheckpointPin:pin(p),Records:[]NativeEconomicReplayRecord{}}
 head,err:=NativeEconomicReplayPin(initial);if err!=nil{t.Fatal(err)}
 burn:=NativeEconomicReplayRecord{"burn",strings.Repeat("5",64),strings.Repeat("6",64)}
 funding:=NativeEconomicReplayRecord{"creator-funding",strings.Repeat("7",64),strings.Repeat("8",64)}
 next,np,err:=AdvanceNativeEconomicReplay(initial,head,p,q,pin(p),pin(q),[]NativeEconomicReplayRecord{funding,burn})
 if err!=nil||len(next.Records)!=2||len(initial.Records)!=0{t.Fatal("advance",err)}
 dir:=t.TempDir();if err=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 path:=filepath.Join(dir,"replay.json")
 if err=SaveNativeEconomicReplay(path,next,np);err!=nil{t.Fatal(err)}
 restored,err:=OpenNativeEconomicReplay(path,np);if err!=nil{t.Fatal(err)}
 changed:=burn;changed.EvidencePin=funding.EvidencePin
 if _,_,err=AdvanceNativeEconomicReplay(restored,np,q,r,pin(q),pin(r),[]NativeEconomicReplayRecord{changed});err==nil{t.Fatal("replayed burn with new evidence")}
 if _,err=OpenNativeEconomicReplay(path,head);err==nil{t.Fatal("wrong head")}
 successor:=q;successor.BankIdentity.AppHash=strings.Repeat("b",64);successor.ClaimsIdentity=successor.BankIdentity
 sc,tc:=strings.Repeat("c",64),strings.Repeat("d",64)
 expected:=NativeUpgradeExpectation{q.BankIdentity,successor.BankIdentity,pin(q),pin(successor),sc,tc}
 migrated,mp,err:=MigrateNativeEconomicReplay(restored,np,q,successor,expected,sc,tc)
 if err!=nil||len(migrated.Records)!=2||migrated.PreviousPin!=np{t.Fatal("migration",err)}
 if _,_,err=AdvanceNativeEconomicReplay(migrated,mp,successor,r,pin(successor),pin(r),[]NativeEconomicReplayRecord{funding});err==nil{t.Fatal("funding replay after migration")}
 if _,_,err=AdvanceNativeEconomicReplay(migrated,mp,successor,r,pin(successor),pin(r),nil);err!=nil{t.Fatal("empty rotation",err)}
}
