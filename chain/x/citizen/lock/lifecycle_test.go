package lock

import (
 "encoding/binary"
 "strings"
 "testing"
)

func TestNativeLifecycleRetention(t *testing.T){
 owner:=strings.Repeat("1",40);start:=int64(100)
 raw:=binary.BigEndian.AppendUint64(nil,uint64(start))
 for _,row:=range []struct{at int64;status string;eligible bool}{
  {start+Year-1,"maturing",false},
  {start+Year,"decision-window",true},
  {start+Year+NativeRetentionWindow-1,"decision-window",true},
  {start+Year+NativeRetentionWindow,"continuing",true},
  {start+100*Year,"continuing",true},
 }{
  v,e:=ReviewNativeLifecycle(owner,raw,row.at)
  if e!=nil||v.Status!=row.status||v.Eligible!=row.eligible||v.RefundAvailable!=row.eligible||v.LockSince!=start||v.CompletedCycles!=0{t.Fatal(v,e)}
 }
 // No writes or synthetic renewals. A late refund is still valid.
 at:=start+2*Year
 raw=binary.BigEndian.AppendUint64(raw,uint64(at))
 v,e:=ReviewNativeLifecycle(owner,raw,at)
 if e!=nil||v.Eligible||v.RefundAvailable||v.Status!="unlocked"||v.CompletedCycles!=1{t.Fatal(v,e)}
 raw=binary.BigEndian.AppendUint64(raw,uint64(at))
 v,e=ReviewNativeLifecycle(owner,raw,at)
 if e!=nil||v.Eligible||v.LockSince!=at||v.CompletedCycles!=1{t.Fatal(v,e)}
 v,e=ReviewNativeLifecycle(owner,raw,at+Year)
 if e!=nil||!v.Eligible||v.Status!="decision-window"{t.Fatal(v,e)}
}
