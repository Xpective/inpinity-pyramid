package replay

import (
 "bytes"
 "errors"
)

// Counts logical KV operations and key/value bytes, not IAVL disk bytes,
// wall time or gas. The host still needs the SDK gas meter and block limit.
type CompactWork struct {
 Reads, ReadBytes, Writes, WriteBytes uint64
}

func (w CompactWork) within(limit CompactWork) bool {
 return w.Reads<=limit.Reads && w.ReadBytes<=limit.ReadBytes && w.Writes<=limit.Writes && w.WriteBytes<=limit.WriteBytes
}

// Conservative structural ceilings for one sparse 256-bit path. These
// are private review limits, not selected Mainnet gas prices.
func CompactStructuralLimit() CompactWork {
 return CompactWork{Reads:260,ReadBytes:1<<20,Writes:258,WriteBytes:1<<20}
}

type compactStagedWrite struct{key,value []byte}
type compactMeteredKV struct{
 base KV
 limit,work CompactWork
 writes []compactStagedWrite
 exceeded bool
}

func(m *compactMeteredKV)Get(key []byte)[]byte{
 if m.exceeded{return nil}
 m.work.Reads++
 // The existing insertion plans every write before applying it.
 // If that contract changes, fail rather than read stale staged state.
 if len(m.writes)!=0{m.exceeded=true;return nil}
 if !m.work.within(m.limit){m.exceeded=true;return nil}
 v:=m.base.Get(key)
 m.work.ReadBytes+=uint64(len(key))+uint64(len(v))
 if !m.work.within(m.limit){m.exceeded=true;return nil}
 return v
}
func(m *compactMeteredKV)Set(k,v []byte){
 if m.exceeded{return}
 m.work.Writes++
 m.work.WriteBytes+=uint64(len(k))+uint64(len(v))
 if !m.work.within(m.limit){m.exceeded=true;return}
 m.writes=append(m.writes,compactStagedWrite{bytes.Clone(k),bytes.Clone(v)})
}
func(m *compactMeteredKV)Delete([]byte){m.exceeded=true}

// StageCompactInsertBounded does not publish any writes on a logical
// work-budget error. Preserve original write ordering after acceptance.
// Actual SDK out-of-gas panics must discard the enclosing transaction
// cache, including any previously staged bank or contract writes.
func StageCompactInsertBounded(s KV,expected Hash,count uint64,r Record,limit CompactWork)(Hash,uint64,CompactWork,error){
 if s==nil||limit.Reads==0||limit.ReadBytes==0||limit.Writes==0||limit.WriteBytes==0||!limit.within(CompactStructuralLimit()){
  return Hash{},0,CompactWork{},errors.New("invalid compact work budget")
 }
 m:=&compactMeteredKV{base:s,limit:limit}
 root,n,err:=StageCompactInsert(m,expected,count,r)
 if m.exceeded{return Hash{},0,m.work,errors.New("compact work budget exceeded")}
 if err!=nil{return Hash{},0,m.work,err}
 for _,w:=range m.writes{s.Set(w.key,w.value)}
 return root,n,m.work,nil
}
