package monetary

import (
 "strings"
 "testing"
)
func TestLiquidityCircuitLatchAndProtectedRate(t *testing.T){
 id:=LiquidityOrderIdentity{"fixture",strings.Repeat("a",64),strings.Repeat("b",64),"pool","uinpi","quote","governance"}
 c:=LiquidityCircuit{Identity:id}
 p:=LiquidityPoolSnapshot{"500000000000000000000000000","250000000000","100000","100000"}
 rc:=LiquidityObservationContext{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,PoolID:id.PoolID,BaseDenom:id.BaseDenom,QuoteDenom:id.QuoteDenom,EndOrdinal:100}
 risk:=LiquidityRiskReview{Cursor:&rc,Rate:3141}
 view:=LiquidityProtectionView{true,true,true,true,true}
 rate:=func(c LiquidityCircuit,v LiquidityProtectionView,n uint64)uint32{return c.ProtectedRate(id,n,risk,p,p.QuoteReserve,"100000","100000",v)}
 // Use an adequately small trade; a high notional must fail on depth.
 check:=func(c LiquidityCircuit,v LiquidityProtectionView,n uint64)uint32{return c.ProtectedRate(id,n,risk,p,"1000000000","100000","100000",v)}
 if rate(c,view,101)!=0||check(c,view,101)!=3141{t.Fatal("depth or initial rate")}
 for _,v:=range []LiquidityProtectionView{{false,true,true,true,true},{true,false,true,true,true},{true,true,false,true,true},{true,true,true,false,true},{true,true,true,true,false}}{
  if check(c,v,101)!=0{t.Fatal("missing gate",v)}
 }
 if _,e:=c.Trip(id,101,false);e==nil{t.Fatal("unverified trip")}
 c,e:=c.Trip(id,101,true);if e!=nil||!c.Paused||check(c,view,102)!=0{t.Fatal(c,e)}
 for _,end:=range []uint64{200,300,400,500}{
  c,e=c.ObserveHealthy(id,end,true,true);if e!=nil{t.Fatal(e)}
 }
 if c.Healthy!=3||!c.Paused{t.Fatal("automatic resume",c)}
 if _,e=c.Resume(id,501,false);e==nil{t.Fatal("missing approval")}
 if _,e=c.Resume(id,601,true);e==nil{t.Fatal("stale recovery")}
 if _,e=c.ObserveHealthy(id,500,true,true);e==nil{t.Fatal("replayed window")}
 recovered,e:=c.Resume(id,501,true);if e!=nil||recovered.Paused{t.Fatal(recovered,e)}
 rc.EndOrdinal=500
 if check(recovered,view,501)!=3141{t.Fatal("fresh rate")}
 c,e=c.ObserveHealthy(id,700,true,true);if e!=nil||c.Healthy!=0{t.Fatal("gap not reset",c,e)}
}
func TestPublicExitReconciliationAndTermLock(t *testing.T){
 prior:=LiquidityPoolSnapshot{"1100000","550000","110000","100000"}
 plan,e:=ReviewLiquidityLPWithdraw(prior,"110000","100000","10000","10000","1","1")
 if e!=nil{t.Fatal(e)}
 before:=LiquidityExitBalances{"10000","0","0","2000000","1000000"}
 after:=LiquidityExitBalances{"0","100000","50000","2000000","1000000"}
 verify:=func(a LiquidityExitBalances)error{return VerifyPublicLiquidityExit(plan,prior,plan.Pool,"100000","100000",before,a)}
 if e=verify(after);e!=nil{t.Fatal(e)}
 for _,a:=range []LiquidityExitBalances{
  before,{"1","100000","50000","2000000","1000000"},{"0","100001","50000","2000000","1000000"},
  {"0","100000","50000","2000001","1000000"},{"0","100000","50000","2000000","1000001"},
 }{if verify(a)==nil{t.Fatal("bad exit",a)}}
 for _,days:=range []int64{180,365}{
  lock:=LiquidityTermLock{ChainID:"fixture",PolicyHash:strings.Repeat("a",64),PoolID:"pool",LPDenom:"lp",Owner:strings.Repeat("b",40),ID:strings.Repeat("c",64),Shares:"10000",OpenedAt:1,UnlockAt:1+days*86400}
  if _,e=ReviewLiquidityTermRelease(lock,lock,lock.Owner,lock.UnlockAt-1);e==nil{t.Fatal("early release")}
  if _,e=ReviewLiquidityTermRelease(lock,lock,strings.Repeat("d",40),lock.UnlockAt);e==nil{t.Fatal("foreign release")}
  changed:=lock;changed.UnlockAt--
  if _,e=ReviewLiquidityTermRelease(changed,lock,lock.Owner,lock.UnlockAt);e==nil{t.Fatal("substituted lock")}
  released,e:=ReviewLiquidityTermRelease(lock,lock,lock.Owner,lock.UnlockAt)
  if e!=nil||!released.Released{t.Fatal(released,e)}
  if _,e=ReviewLiquidityTermRelease(released,released,lock.Owner,lock.UnlockAt+1);e==nil{t.Fatal("double release")}
 }
}
