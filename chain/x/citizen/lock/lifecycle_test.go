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

func TestNativeContinuityAcrossCycles(t *testing.T){
 owner:=strings.Repeat("1",40);start:=int64(100)
 raw:=binary.BigEndian.AppendUint64(nil,uint64(start))
 refund:=start+2*Year
 raw=binary.BigEndian.AppendUint64(raw,uint64(refund))
 redeposit:=refund+100
 raw=binary.BigEndian.AppendUint64(raw,uint64(redeposit))
 for _,row:=range []struct{at,locked,eligible,current int64;active bool}{
  {redeposit,2*Year,Year,0,false},
  {redeposit+Year,3*Year,Year,0,true},
  {redeposit+Year+NativeRetentionWindow,3*Year+NativeRetentionWindow,Year+NativeRetentionWindow,NativeRetentionWindow,true},
 }{
  v,e:=ReviewNativeLifecycle(owner,raw,row.at)
  if e!=nil||v.FirstDepositAt!=start||v.LastRefundAt!=refund||v.CompletedCycles!=1||v.Eligible!=row.active||v.LifetimeLockedSeconds!=row.locked||v.LifetimeEligibleSeconds!=row.eligible||v.CurrentEligibleSeconds!=row.current{t.Fatal(v,e)}
 }
 // Completed histories retain reputation durations, not active rights.
 raw=raw[:16]
 v,e:=ReviewNativeLifecycle(owner,raw,redeposit+Year)
 if e!=nil||v.Eligible||v.LifetimeEligibleSeconds!=Year||v.CurrentEligibleSeconds!=0||v.Status!="unlocked"{t.Fatal(v,e)}
}
