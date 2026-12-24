package monetary

import (
 "math/big"
 "testing"
)

// Golden totals independently derived with Python isqrt and integer
// largest-remainder arithmetic, not from Go Project or Reward.
func scheduleInteger(t *testing.T,s string)*big.Int{
 t.Helper();n,ok:=new(big.Int).SetString(s,10);if !ok{t.Fatal("bad vector")};return n
}

func TestEmissionLifetimeAndZeroReward(t *testing.T){
 gross:=scheduleInteger(t,"99866970080299457634856196986")
 burn:=scheduleInteger(t,"9986697008029945766281580798")
 last:=uint64(33454604836)
 if Boundary(67).Uint64()!=last||Reward(last).Cmp(big.NewInt(1))!=0||Reward(last+1).Sign()!=0{t.Fatal("last reward boundary")}
 for _,ordinal:=range []uint64{last,last+1,^uint64(0)}{
  p:=Project(ordinal,new(big.Int))
  if p.Gross.Cmp(gross)!=0||p.Burned.Cmp(burn)!=0||p.Net.Cmp(new(big.Int).Sub(gross,burn))!=0||p.RewardBlocks!=last{t.Fatalf("lifetime projection %d: %+v",ordinal,p)}
  sum:=new(big.Int);for _,v:=range p.Buckets{sum.Add(sum,v)};if sum.Cmp(gross)!=0{t.Fatal("allocation conservation")}
 }
 threshold:=scheduleInteger(t,"133029919700542365143803014")
 if new(big.Int).Sub(capUnits,gross).Cmp(threshold)!=0{t.Fatal("genesis threshold")}
 for _,delta:=range []int64{-1,0,1}{
  genesis:=new(big.Int).Add(threshold,big.NewInt(delta))
  p:=Project(^uint64(0),genesis)
  want:=new(big.Int).Set(capUnits);if delta<0{want.Add(want,big.NewInt(delta))}
  if p.Gross.Cmp(want)!=0||p.Unissued.Cmp(new(big.Int).Sub(capUnits,want))!=0{t.Fatal("genesis threshold projection",delta)}
 }
}

func TestEmissionEveryHalvingAndCapTail(t *testing.T){
 for k:=uint64(1);k<=67;k++{
  b:=Boundary(k).Uint64()
  for _,ordinal:=range []uint64{b,b+1}{
   prev,next:=Project(ordinal-1,new(big.Int)),Project(ordinal,new(big.Int))
   want:=new(big.Int).Rsh(initial,uint(k-1));if ordinal==b+1{want.Rsh(want,1)}
   if Reward(ordinal).Cmp(want)!=0||new(big.Int).Sub(next.Gross,prev.Gross).Cmp(want)!=0{t.Fatal("halving projection delta",k,ordinal)}
   parts:=Split(want);for name,v:=range parts{if new(big.Int).Sub(next.Buckets[name],prev.Buckets[name]).Cmp(v)!=0{t.Fatal("bucket projection delta",k,name)}}
  }
 }
 for tail:=int64(0);tail<=200;tail++{
  genesis:=new(big.Int).Sub(capUnits,new(big.Int).Add(initial,big.NewInt(tail)))
  p,q:=Project(1,genesis),Project(2,genesis);r:=Project(3,genesis)
  if new(big.Int).Sub(q.Gross,p.Gross).Cmp(big.NewInt(tail))!=0||q.Gross.Cmp(capUnits)!=0||r.Gross.Cmp(q.Gross)!=0||r.Burned.Cmp(q.Burned)!=0{t.Fatal("partial cap tail",tail)}
  parts:=Split(big.NewInt(tail));for name,v:=range parts{if new(big.Int).Sub(q.Buckets[name],p.Buckets[name]).Cmp(v)!=0||r.Buckets[name].Cmp(q.Buckets[name])!=0{t.Fatal("cap tail bucket",tail,name)}}
 }
}
