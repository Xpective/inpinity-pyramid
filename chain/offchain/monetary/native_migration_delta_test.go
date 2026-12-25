package monetary

import "testing"

func TestNativeMigrationDelta(t *testing.T){
 before:=NativeMonetaryCounters{"1000","100","0","900","20"}
 after:=NativeMonetaryCounters{"1200","120","0","1080","24"}
 want:=NativeMonetaryCounters{"200","20","0","180","4"}
 if e:=ReviewNativeMigrationDelta(before,after,want);e!=nil{t.Fatal(e)}
 bad:=after;bad.Gross="1201";bad.Supply="1081"
 if ReviewNativeMigrationDelta(before,bad,want)==nil{t.Fatal("unapproved issuance")}
 bad=after;bad.ExternalBurned="1";bad.Supply="1079"
 if ReviewNativeMigrationDelta(before,bad,want)==nil{t.Fatal("unapproved external burn")}
 bad=after;bad.RarityReserve="23"
 if ReviewNativeMigrationDelta(before,bad,want)==nil{t.Fatal("reserve delta")}
 bad=after;bad.Supply="1081"
 if ReviewNativeMigrationDelta(before,bad,want)==nil{t.Fatal("inconsistent supply")}
}
func TestNativeCheckpointMonetaryBinding(t *testing.T){
 s:=checkpointFixture()
 pin,e:=NativeCheckpointPin(s);if e!=nil{t.Fatal(e)}
 account:=s.State.Claims[0].Custody
 if e=ReviewNativeCheckpointMonetary(s,s.BankIdentity,pin,"100",account,"60");e!=nil{t.Fatal(e)}
 if ReviewNativeCheckpointMonetary(s,s.BankIdentity,pin,"101",account,"60")==nil{t.Fatal("foreign supply")}
 if ReviewNativeCheckpointMonetary(s,s.BankIdentity,pin,"100",account,"59")==nil{t.Fatal("foreign reserve")}
}
