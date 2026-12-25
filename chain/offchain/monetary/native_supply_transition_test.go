package monetary

import(
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestNativeSupplyTransitionJournal(t *testing.T){
 a,b:=strings.Repeat("a",40),strings.Repeat("b",40)
 claim:=NativeCustodyClaim{ID:"rarity/1/"+a,Module:"rarity",Custody:b,Owner:a,Units:"30"}
 bank:=EVMNativeSnapshot{"100",map[string]string{a:"60",b:"40"}}
 x,err:=NewNativeCustodyReviewIndex(bank,[]NativeCustodyClaim{claim});if err!=nil{t.Fatal(err)}
 mint:=NativeSupplyChange{"mint",a,"10",strings.Repeat("1",64)}
 burn:=NativeSupplyChange{"burn",b,"11",strings.Repeat("2",64)}
 if err=x.ApplySupplyChange("89",burn,map[string]string{b:"29"});err==nil{t.Fatal("burn consumed held funds")}
 if err=x.ApplySupplyChange("111",mint,map[string]string{a:"70"});err==nil{t.Fatal("wrong supply accepted")}
 if err=x.ApplySupplyChange("110",mint,map[string]string{a:"71"});err==nil{t.Fatal("wrong credit accepted")}
 if err=x.Reconcile(bank,[]NativeCustodyClaim{claim});err!=nil{t.Fatal("failed delta mutated index",err)}
 id:=NativeCheckpointIdentity{"fixture",strings.Repeat("3",64),strings.Repeat("4",64),8}
 start:=NativeCheckpointReview{id,id,NativePrecompileSnapshot{bank,[]NativeCustodyClaim{claim},strings.Repeat("5",64)}}
 pin,err:=NativeCheckpointPin(start);if err!=nil{t.Fatal(err)}
 entries:=[]NativeInvariantEntry{}
 head:=pin
 appendEntry:=func(e NativeInvariantEntry){t.Helper();e.Sequence=uint64(len(entries)+1);e.Previous=head;var err error;head,err=NativeInvariantEntryPin(e);if err!=nil{t.Fatal(err)};entries=append(entries,e)}
 appendEntry(NativeInvariantEntry{Supply:"110",SupplyChange:&mint,Observed:map[string]string{a:"70"}})
 appendEntry(NativeInvariantEntry{Supply:"110",Transfers:[]EVMNativeTransfer{{a,b,"2"}},Observed:map[string]string{a:"68",b:"42"}})
 burn.Units="12"
 appendEntry(NativeInvariantEntry{Supply:"98",SupplyChange:&burn,Observed:map[string]string{b:"30"}})
 final:=EVMNativeSnapshot{"98",map[string]string{a:"68",b:"30"}}
 j:=NativeInvariantJournal{start,entries}
 dir:=t.TempDir();if err=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 path:=filepath.Join(dir,"supply.json")
 if err=SaveNativeInvariantJournal(path,j,id,pin,head,final,[]NativeCustodyClaim{claim});err!=nil{t.Fatal(err)}
 got,err:=OpenNativeInvariantJournal(path,id,pin,head);if err!=nil||got.Reconcile(final,[]NativeCustodyClaim{claim})!=nil{t.Fatal("supply recovery",err)}
 dup:=entries[2];duplicate:=burn;duplicate.SourcePin=mint.SourcePin;dup.SupplyChange=&duplicate
 dupHead,err:=NativeInvariantEntryPin(dup);if err!=nil{t.Fatal(err)}
 altered:=NativeInvariantJournal{start,[]NativeInvariantEntry{entries[0],entries[1],dup}}
 if partial,err:=ReplayNativeInvariantJournal(altered,id,pin,dupHead);err==nil||partial!=nil{t.Fatal("duplicate supply evidence accepted")}
 mixed:=entries[0];mixed.Transfers=entries[1].Transfers
 if _,err=NativeInvariantEntryPin(mixed);err==nil{t.Fatal("mixed supply and transfer accepted")}
}
