package monetary

import("os";"path/filepath";"strings";"testing")

func TestNativeEconomicRegistryRecoveryAndMigration(t *testing.T){
 a,b:=strings.Repeat("a",40),strings.Repeat("b",64)
 claim:=NativeCustodyClaim{"citizen/"+a,"citizen",b,a,"10"}
 makePoint:=func(h int64,root string,bank EVMNativeSnapshot,claims []NativeCustodyClaim)NativeCheckpointReview{
  id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat(root,64),h}
  return NativeCheckpointReview{id,id,NativePrecompileSnapshot{bank,claims,strings.Repeat("2",64)}}
 }
 before:=makePoint(8,"3",EVMNativeSnapshot{"100",map[string]string{a:"100"}},nil)
 after:=makePoint(9,"4",EVMNativeSnapshot{"100",map[string]string{a:"90",b:"10"}},[]NativeCustodyClaim{claim})
 pin:=func(p NativeCheckpointReview)string{t.Helper();s,e:=NativeCheckpointPin(p);if e!=nil{t.Fatal(e)};return s}
 opening,err:=NativeClaimCycleID(pin(before),1,claim);if err!=nil{t.Fatal(err)}
 keeperCycle:=strings.Repeat("5",64)
 entry:=NativeInvariantEntry{Sequence:1,Previous:pin(before),Supply:"100",Transfers:[]EVMNativeTransfer{{a,b,"10"}},Observed:after.State.Bank.Balances,Claim:&NativeInvariantClaimChange{"fund",claim,"10",opening}}
 link,linkPin,err:=ReviewNativeClaimOpeningLink(before,after,pin(before),pin(after),entry,nil,keeperCycle)
 if err!=nil{t.Fatal(err)}
 if err=VerifyNativeClaimOpeningLink(before,after,pin(before),pin(after),entry,nil,keeperCycle,linkPin,link);err!=nil{t.Fatal(err)}
 keeper,journal:=map[string]string{claim.ID:keeperCycle},map[string]string{claim.ID:opening}
 r:=NativeEconomicRegistryReview{pin(after),map[string]NativeClaimOccurrenceLink{claim.ID:link}}
 rp,err:=NativeEconomicRegistryPin(r,after,pin(after),keeper,journal);if err!=nil{t.Fatal(err)}
 dir:=t.TempDir();if err=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 path:=filepath.Join(dir,"registry.json")
 if err=SaveNativeEconomicRegistry(path,r,after,pin(after),rp,keeper,journal);err!=nil{t.Fatal(err)}
 if err=SaveNativeEconomicRegistry(path,r,after,pin(after),rp,keeper,journal);err==nil{t.Fatal("overwrite accepted")}
 got,err:=OpenNativeEconomicRegistry(path,after,pin(after),rp,keeper,journal)
 if err!=nil||got.Links[claim.ID]!=link{t.Fatal("registry recovery",err)}
 if _,err=OpenNativeEconomicRegistry(path,after,pin(after),rp,map[string]string{claim.ID:strings.Repeat("6",64)},journal);err==nil{t.Fatal("stale keeper DNA")}
 successor:=after;successor.BankIdentity.AppHash=strings.Repeat("7",64);successor.ClaimsIdentity=successor.BankIdentity
 successor.State.ModuleStateHash=strings.Repeat("8",64)
 next:=NativeEconomicRegistryReview{pin(successor),r.Links}
 np,err:=NativeEconomicRegistryPin(next,successor,pin(successor),keeper,journal);if err!=nil{t.Fatal(err)}
 sc,tc:=strings.Repeat("9",64),strings.Repeat("a",64)
 upgrade:=NativeUpgradeExpectation{after.BankIdentity,successor.BankIdentity,pin(after),pin(successor),sc,tc}
 if err=ReviewNativeEconomicRegistryUpgrade(r,next,after,successor,upgrade,sc,tc,rp,np,keeper,journal);err!=nil{t.Fatal(err)}
 altered:=link;altered.EntryPin=strings.Repeat("b",64)
 bad:=NativeEconomicRegistryReview{pin(successor),map[string]NativeClaimOccurrenceLink{claim.ID:altered}}
 bp,err:=NativeEconomicRegistryPin(bad,successor,pin(successor),keeper,journal);if err!=nil{t.Fatal(err)}
 if err=ReviewNativeEconomicRegistryUpgrade(r,bad,after,successor,upgrade,sc,tc,rp,bp,keeper,journal);err==nil{t.Fatal("migration rewrote provenance")}
 // Close the active claim after the no-economic-change migration.
 end:=makePoint(10,"c",EVMNativeSnapshot{"100",map[string]string{a:"100"}},nil)
 closure:=NativeInvariantEntry{Sequence:1,Previous:pin(successor),Supply:"100",Transfers:[]EVMNativeTransfer{{b,a,"10"}},Observed:map[string]string{a:"100",b:"0"},Claim:&NativeInvariantClaimChange{"settle",claim,"10",opening}}
 closed,cp,err:=ReviewNativeClaimClosure(successor,end,pin(successor),pin(end),next,np,keeper,journal,closure)
 if err!=nil||closed.Opening!=link||closed.Kind!="settle"{t.Fatal("closure",err)}
 closedPath:=filepath.Join(dir,"closed.json")
 if err=SaveNativeClosedClaim(closedPath,closed,cp);err!=nil{t.Fatal(err)}
 if err=SaveNativeClosedClaim(closedPath,closed,cp);err==nil{t.Fatal("closure overwrite")}
 restored,err:=OpenNativeClosedClaim(closedPath,cp);if err!=nil||restored!=closed{t.Fatal("closed receipt recovery",err)}
 if _,err=OpenNativeClosedClaim(closedPath,strings.Repeat("d",64));err==nil{t.Fatal("wrong closed pin")}
 badClosure:=closure;badChange:=*closure.Claim;badChange.Cycle=keeperCycle;badClosure.Claim=&badChange
 if _,_,err=ReviewNativeClaimClosure(successor,end,pin(successor),pin(end),next,np,keeper,journal,badClosure);err==nil{t.Fatal("stale closure identity")}
 badChange=*closure.Claim;badChange.Units="9";badClosure.Claim=&badChange
 if _,_,err=ReviewNativeClaimClosure(successor,end,pin(successor),pin(end),next,np,keeper,journal,badClosure);err==nil{t.Fatal("partial closure accepted")}
 records,err:=NativeClosedClaimReplayRecords(closed,cp);if err!=nil||len(records)!=2{t.Fatal("closed replay keys",err)}
 history:=NativeEconomicReplayReview{Identity:successor.BankIdentity,CheckpointPin:pin(successor)}
 hp,err:=NativeEconomicReplayPin(history);if err!=nil{t.Fatal(err)}
 nextHistory,nh,err:=AdvanceNativeEconomicReplay(history,hp,successor,end,pin(successor),pin(end),records)
 if err!=nil||len(nextHistory.Records)!=2{t.Fatal("closed identity retention",err)}
 later:=makePoint(11,"e",end.State.Bank,nil)
 if _,_,err=AdvanceNativeEconomicReplay(nextHistory,nh,end,later,pin(end),pin(later),records);err==nil{t.Fatal("replayed closure")}
 // A new opening on the same stable claim key is a distinct occurrence.
 relock,err:=NativeClaimCycleID(pin(end),1,claim);if err!=nil||relock==closed.Opening.JournalCycle{t.Fatal("relock occurrence",err)}

}
