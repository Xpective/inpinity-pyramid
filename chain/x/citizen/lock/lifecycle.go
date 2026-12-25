package lock

// NativeRetentionWindow is a fixed 30-day informational decision window.
// It is not a deadline, new lock term, or permission to move principal.
const NativeRetentionWindow int64 = 30 * 86400

type NativeLifecycle struct {
 Status string
 LockSince, MatureAt, DecisionUntil int64
 Eligible, RefundAvailable, Continuing bool
 CompletedCycles int
 FirstDepositAt, LastRefundAt int64
 LifetimeLockedSeconds, LifetimeEligibleSeconds, CurrentEligibleSeconds int64
}

// ReviewNativeLifecycle derives the timeline from the existing journal.
// Eligibility here is historical only; actual custody must be checked by
// the keeper before granting Citizen access or authorizing any refund.
func ReviewNativeLifecycle(owner string, raw []byte, now int64)(NativeLifecycle,error){
 h,b,e:=NativeHistory(owner,raw,now);if e!=nil{return NativeLifecycle{},e}
 out:=NativeLifecycle{Status:"unlocked",CompletedCycles:len(h.Events)/2}
 // Validated intervals are disjoint and bounded by now, so sums fit int64.
 for i:=0;i<len(h.Events);i+=2{
  start:=h.Events[i].At
  if i==0{out.FirstDepositAt=start}
  end:=now
  if i+1<len(h.Events){end=h.Events[i+1].At;out.LastRefundAt=end}
  duration:=end-start;out.LifetimeLockedSeconds+=duration
  if duration>=Year{out.LifetimeEligibleSeconds+=duration-Year}
 }
 if b.Citizen==0{return out,nil}
 out.Status="maturing";out.LockSince=b.Since
 // Saturate informational timestamps rather than overflowing int64.
 const max=int64(1<<63-1)
 add:=func(a,d int64)int64{if a>max-d{return max};return a+d}
 out.MatureAt=add(b.Since,Year);out.DecisionUntil=add(out.MatureAt,NativeRetentionWindow)
 out.Eligible=b.Eligible;out.RefundAvailable=b.Eligible
 if b.Eligible{
  out.CurrentEligibleSeconds=now-b.Since-Year
  out.Status="decision-window"
  if now-out.MatureAt>=NativeRetentionWindow{out.Status="continuing";out.Continuing=true}
 }
 return out,nil
}
