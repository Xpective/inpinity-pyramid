package monetary

import("strings";"testing")

func TestNativeSupplyJournalTotals(t *testing.T){
 a:=strings.Repeat("a",40)
 p:=NativeCheckpointReview{State:NativePrecompileSnapshot{Bank:EVMNativeSnapshot{Supply:"100"}}}
 prev:=strings.Repeat("1",64)
 mint:=NativeInvariantEntry{Sequence:1,Previous:prev,Supply:"110",SupplyChange:&NativeSupplyChange{"mint",a,"10",strings.Repeat("2",64)},Observed:map[string]string{a:"110"}}
 head,err:=NativeInvariantEntryPin(mint);if err!=nil{t.Fatal(err)}
 burn:=NativeInvariantEntry{Sequence:2,Previous:head,Supply:"100",SupplyChange:&NativeSupplyChange{"burn",a,"10",strings.Repeat("3",64)},Observed:map[string]string{a:"100"}}
 j:=NativeInvariantJournal{p,[]NativeInvariantEntry{mint,burn}}
 before:=NativeSupplyCounters{"110","8","2"};after:=NativeSupplyCounters{"120","12","8"}
 if err=ReviewNativeSupplyJournalTotals(j,before,after,"100");err!=nil{t.Fatal(err)}
 // An unauthorized offsetting mint/burn must not disappear as net zero.
 if err=ReviewNativeSupplyJournalTotals(j,before,before,"100");err==nil{t.Fatal("offsetting issuance accepted")}
 if err=ReviewNativeSupplyJournalTotals(NativeInvariantJournal{Initial:p},before,after,"100");err==nil{t.Fatal("missing gross operations accepted")}
 if err=ReviewNativeSupplyJournalTotals(j,before,NativeSupplyCounters{"120","7","13"},"100");err==nil{t.Fatal("regressing regular burns")}
}
