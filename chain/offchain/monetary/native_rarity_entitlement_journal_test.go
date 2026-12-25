package monetary

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestNativeRarityEntitlementJournal(t *testing.T){
 owner,other,reserve:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40)
 initialBank:=EVMNativeSnapshot{"100",map[string]string{owner:"50",reserve:"50"}}
 claim:=NativeCustodyClaim{"rarity/108/"+owner,"rarity",reserve,owner,"30"}
 second:=NativeCustodyClaim{"rarity/108/"+other,"rarity",reserve,other,"21"}
 idx,err:=NewNativeCustodyReviewIndex(initialBank,nil);if err!=nil{t.Fatal(err)}
 observed:=map[string]string{reserve:"50"}
 if err=idx.ApplyRarityReservation("100",claim,observed);err!=nil{t.Fatal(err)}
 if err=idx.ApplyRarityReservation("100",second,observed);err==nil{t.Fatal("overbooked existing reserve")}
 if err=idx.ApplyRarityReservation("100",claim,observed);err==nil{t.Fatal("duplicate reservation")}
 if err=idx.ApplyRarityExpiry("100",claim,map[string]string{reserve:"49"});err==nil{t.Fatal("incorrect expiry observation")}
 if err=idx.Reconcile(initialBank,[]NativeCustodyClaim{claim});err!=nil{t.Fatal("rejected operation mutated state",err)}
 wrong:=claim;wrong.Module="citizen";wrong.ID="citizen/"+owner
 if err=idx.ApplyRarityExpiry("100",wrong,observed);err==nil{t.Fatal("wrong module accepted")}
 if err=idx.ApplyRarityExpiry("100",claim,observed);err!=nil{t.Fatal(err)}
 if err=idx.Reconcile(initialBank,nil);err!=nil{t.Fatal(err)}
 id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat("2",64),7}
 point:=NativeCheckpointReview{id,id,NativePrecompileSnapshot{initialBank,nil,strings.Repeat("3",64)}}
 pin,err:=NativeCheckpointPin(point);if err!=nil{t.Fatal(err)}
 cycle,err:=NativeClaimCycleID(pin,1,claim);if err!=nil{t.Fatal(err)}
 reserveEntry:=NativeInvariantEntry{Sequence:1,Previous:pin,Supply:"100",Observed:observed,Claim:&NativeInvariantClaimChange{"reserve",claim,"30",cycle}}
 head,err:=NativeInvariantEntryPin(reserveEntry);if err!=nil{t.Fatal(err)}
 expireEntry:=NativeInvariantEntry{Sequence:2,Previous:head,Supply:"100",Observed:observed,Claim:&NativeInvariantClaimChange{"expire",claim,"30",cycle}}
 end,err:=NativeInvariantEntryPin(expireEntry);if err!=nil{t.Fatal(err)}
 j:=NativeInvariantJournal{point,[]NativeInvariantEntry{reserveEntry,expireEntry}}
 dir:=t.TempDir();if err=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 path:=filepath.Join(dir,"rarity.json")
 if err=SaveNativeInvariantJournal(path,j,id,pin,end,initialBank,nil);err!=nil{t.Fatal(err)}
 idx,err=OpenNativeInvariantJournal(path,id,pin,end);if err!=nil||idx.Reconcile(initialBank,nil)!=nil{t.Fatal("reserve/expiry replay",err)}
 // A payout is distinct: one real transfer, not a release of liability
 // alone. The Rarity reserve decreases exactly once.
 payout:=NativeInvariantEntry{Sequence:2,Previous:head,Supply:"100",Transfers:[]EVMNativeTransfer{{reserve,owner,"30"}},Observed:map[string]string{reserve:"20",owner:"80"},Claim:&NativeInvariantClaimChange{"settle",claim,"30",cycle}}
 paidHead,err:=NativeInvariantEntryPin(payout);if err!=nil{t.Fatal(err)}
 paid,err:=ReplayNativeInvariantJournal(NativeInvariantJournal{point,[]NativeInvariantEntry{reserveEntry,payout}},id,pin,paidHead)
 if err!=nil||paid.Reconcile(EVMNativeSnapshot{"100",map[string]string{reserve:"20",owner:"80"}},nil)!=nil{t.Fatal("payout replay",err)}
 bad:=reserveEntry;bad.Transfers=[]EVMNativeTransfer{{owner,reserve,"30"}}
 if _,err=NativeInvariantEntryPin(bad);err==nil{t.Fatal("fabricated owner transfer accepted")}
 bad=expireEntry;c:=*bad.Claim;c.Cycle=strings.Repeat("9",64);bad.Claim=&c
 badHead,err:=NativeInvariantEntryPin(bad);if err!=nil{t.Fatal(err)}
 if partial,err:=ReplayNativeInvariantJournal(NativeInvariantJournal{point,[]NativeInvariantEntry{reserveEntry,bad}},id,pin,badHead);err==nil||partial!=nil{t.Fatal("stale expiry accepted")}
 bad=reserveEntry;bad.Claim=nil
 if _,err=NativeInvariantEntryPin(bad);err==nil{t.Fatal("empty transfer entry accepted")}
}
