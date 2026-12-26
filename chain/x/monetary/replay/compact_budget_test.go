package replay

import("reflect";"testing")

func TestCompactBoundedWork(t *testing.T){
 records:=compactRecords(129)
 store:=memory{};if e:=InitCompactStore(store);e!=nil{t.Fatal(e)}
 root,n:=EmptyRoot(),uint64(0)
 var max CompactWork
 for _,r:=range records[:128]{
  reference:=store.cache()
  want,count,e:=StageCompactInsert(reference,root,n,r);if e!=nil{t.Fatal(e)}
  next,got,w,e:=StageCompactInsertBounded(store,root,n,r,CompactStructuralLimit())
  if e!=nil||next!=want||got!=count||!reflect.DeepEqual(store,reference){t.Fatal("bounded insert differs",e)}
  if w.Reads>max.Reads{max.Reads=w.Reads};if w.ReadBytes>max.ReadBytes{max.ReadBytes=w.ReadBytes}
  if w.Writes>max.Writes{max.Writes=w.Writes};if w.WriteBytes>max.WriteBytes{max.WriteBytes=w.WriteBytes}
  root,n=next,got
 }
 before:=store.cache()
 for _,limit:=range []CompactWork{{1,1<<20,258,1<<20},{260,1,258,1<<20},{260,1<<20,1,1<<20},{260,1<<20,258,1}}{
  h,c,_,err:=StageCompactInsertBounded(store,root,n,records[128],limit)
  if err==nil||h!=(Hash{})||c!=0||!reflect.DeepEqual(before,store){t.Fatal("budget failure mutated store",limit,err)}
 }
 if _,_,_,e:=StageCompactInsertBounded(store,root,n,records[0],CompactStructuralLimit());e==nil||!reflect.DeepEqual(before,store){t.Fatal("replay")}
 t.Logf("128 records: max logical reads=%d read bytes=%d writes=%d write bytes=%d",max.Reads,max.ReadBytes,max.Writes,max.WriteBytes)
}
