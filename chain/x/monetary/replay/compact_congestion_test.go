package replay

import (
 "reflect"
 "testing"
)

// Deterministic clustered paths and conflicting candidates. This measures
// logical KV work, not SDK gas, signed tx delivery or consensus throughput.
func TestCompactClusteredCongestion(t *testing.T){
 records:=make([]Record,0,64)
 for i:=uint64(1);i<=100000&&len(records)<64;i++{
  r:=rec(i);k,err:=key(r);if err!=nil{t.Fatal(err)}
  if k[0]==0{records=append(records,r)}
 }
 if len(records)!=64{t.Fatal("cluster fixture bound")}
 one:=CompactStructuralLimit()
 limit:=CompactWork{one.Reads*64,one.ReadBytes*64,one.Writes*64,one.WriteBytes*64}
 s:=memory{};if err:=InitCompactStore(s);err!=nil{t.Fatal(err)}
 begin:=func()(KV,func()){child:=newOverlay(s);return child,child.publish}
 root,count:=EmptyRoot(),uint64(0)
 var maximum CompactWork
 for i:=0;i<64;i+=16{
  prior,priorCount:=root,count
  next,n,work,err:=RegisterCompactBatchBounded(begin,root,count,records[i:i+16],limit)
  if err!=nil||n!=count+16{t.Fatal("batch",i,err)}
  root,count=next,n
  if work.Reads>maximum.Reads{maximum.Reads=work.Reads};if work.ReadBytes>maximum.ReadBytes{maximum.ReadBytes=work.ReadBytes}
  if work.Writes>maximum.Writes{maximum.Writes=work.Writes};if work.WriteBytes>maximum.WriteBytes{maximum.WriteBytes=work.WriteBytes}
  snapshot:=s.cache()
  // Another candidate planned on the old state must not publish, even
  // if its identities do not collide. A late duplicate must also roll back.
  for _,attempt:=range []struct{root Hash;count uint64;rows []Record}{
   {prior,priorCount,[]Record{rec(100001)}},
   {root,count,[]Record{rec(100002),records[0]}},
  }{
   h,n,_,e:=RegisterCompactBatchBounded(begin,attempt.root,attempt.count,attempt.rows,limit)
   if e==nil||h!=(Hash{})||n!=0||!reflect.DeepEqual(snapshot,s){t.Fatal("conflicting batch mutated state",i,e)}
  }
  reference,e:=BuildCompactArchive(records[:i+16]);if e!=nil||reference.Root()!=root{t.Fatal("root",i,e)}
  if e=ReviewCompactStore(s,root,records[:i+16],compactVisit(s));e!=nil{t.Fatal(e)}
 }
 reversed:=memory{};if err:=InitCompactStore(reversed);err!=nil{t.Fatal(err)}
 order:=append([]Record(nil),records...);for i,j:=0,len(order)-1;i<j;i,j=i+1,j-1{order[i],order[j]=order[j],order[i]}
 other,n,_,err:=RegisterCompactBatchBounded(func()(KV,func()){child:=newOverlay(reversed);return child,child.publish},EmptyRoot(),0,order,limit)
 if err!=nil||other!=root||n!=count||!reflect.DeepEqual(reversed,s){t.Fatal("permutation",err)}
 t.Logf("64 clustered identities, 4x16 batches, 8 conflicts rejected; max batch logical work reads=%d read_bytes=%d writes=%d write_bytes=%d",maximum.Reads,maximum.ReadBytes,maximum.Writes,maximum.WriteBytes)
}
