package replay

import("reflect";"testing")

func TestCompactBatchAggregateBudget(t *testing.T){
 records:=compactRecords(33)
 s:=memory{};if e:=InitCompactStore(s);e!=nil{t.Fatal(e)}
 begin:=func()(KV,func()){child:=newOverlay(s);return child,child.publish}
 empty:=s.cache()
 ample:=CompactWork{2000,1<<20,2000,1<<20}
 root,n,used,e:=RegisterCompactBatchBounded(begin,EmptyRoot(),0,records[:32],ample)
 if e!=nil||n!=32||!used.within(ample){t.Fatal(n,used,e)}
 ref,e:=BuildCompactArchive(records[:32]);if e!=nil||ref.Root()!=root{t.Fatal("root",e)}
 if e=ReviewCompactStore(s,root,records[:32],compactVisit(s));e!=nil{t.Fatal(e)}
 snapshot:=s.cache()
 _,_,_,e=RegisterCompactBatchBounded(begin,root,n,[]Record{records[32],records[0]},ample)
 if e==nil||!reflect.DeepEqual(s,snapshot){t.Fatal("late duplicate published")}
 // Exact measured allowance is deterministic for the same ordered input.
 s=empty.cache()
 got,count,actual,e:=RegisterCompactBatchBounded(begin,EmptyRoot(),0,records[:32],used)
 if e!=nil||got!=root||count!=n||actual!=used||!reflect.DeepEqual(s,snapshot){t.Fatal("exact budget",e)}
 // Reduce each resource individually by one; no partial batch may survive.
 for _,limit:=range []CompactWork{{used.Reads-1,used.ReadBytes,used.Writes,used.WriteBytes},{used.Reads,used.ReadBytes-1,used.Writes,used.WriteBytes},{used.Reads,used.ReadBytes,used.Writes-1,used.WriteBytes},{used.Reads,used.ReadBytes,used.Writes,used.WriteBytes-1}}{
  s=empty.cache()
  h,c,_,err:=RegisterCompactBatchBounded(begin,EmptyRoot(),0,records[:32],limit)
  if err==nil||h!=(Hash{})||c!=0||!reflect.DeepEqual(s,empty){t.Fatal("aggregate rollback",limit,err)}
 }
 t.Logf("32-record batch logical reads=%d bytes=%d writes=%d bytes=%d",used.Reads,used.ReadBytes,used.Writes,used.WriteBytes)
}
