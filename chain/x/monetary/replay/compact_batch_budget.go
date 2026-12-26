package replay

import "errors"

const CompactBatchRecordLimit = 64

func compactWorkMin(a,b CompactWork)CompactWork{
 min:=func(x,y uint64)uint64{if x<y{return x};return y}
 return CompactWork{min(a.Reads,b.Reads),min(a.ReadBytes,b.ReadBytes),min(a.Writes,b.Writes),min(a.WriteBytes,b.WriteBytes)}
}

// RegisterCompactBatchBounded adapts the per-record allowance to the
// remaining deterministic aggregate allowance. It counts only insertion
// KV work (not cache markers, signature checks, CPU hashing or SDK gas).
// The host supplies an actual isolated child cache and independent root.
// A late replay or exhausted allowance discards the entire batch.
func RegisterCompactBatchBounded(begin func()(KV,func()),expected Hash,count uint64,records []Record,limit CompactWork)(Hash,uint64,CompactWork,error){
 one:=CompactStructuralLimit()
 maximum:=CompactWork{one.Reads*CompactBatchRecordLimit,one.ReadBytes*CompactBatchRecordLimit,one.Writes*CompactBatchRecordLimit,one.WriteBytes*CompactBatchRecordLimit}
 if len(records)==0||len(records)>CompactBatchRecordLimit||limit.Reads==0||limit.ReadBytes==0||limit.Writes==0||limit.WriteBytes==0||!limit.within(maximum){return Hash{},0,CompactWork{},errors.New("compact batch budget")}
 root,n:=expected,count
 var work CompactWork
 err:=WithEconomicCache(begin,func(s KV)error{
  for _,record:=range records{
   left:=CompactWork{limit.Reads-work.Reads,limit.ReadBytes-work.ReadBytes,limit.Writes-work.Writes,limit.WriteBytes-work.WriteBytes}
   next,newCount,used,err:=StageCompactInsertBounded(s,root,n,record,compactWorkMin(left,one))
   work.Reads+=used.Reads;work.ReadBytes+=used.ReadBytes;work.Writes+=used.Writes;work.WriteBytes+=used.WriteBytes
   if err!=nil{return err}
   if !work.within(limit){return errors.New("compact aggregate budget exceeded")}
   root,n=next,newCount
  }
  return nil
 })
 if err!=nil{return Hash{},0,work,err}
 return root,n,work,nil
}
