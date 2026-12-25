package monetary

import (
 "encoding/hex"
 "fmt"
 "sort"
)

// StorageJournalReview replays bounded, independently observed effects.
// It does not authenticate a VM trace or grant any account capability.
type EVMStorageCell struct { Address, Slot, Value string }
type EVMJournalEvent struct { Address string; Topics []string; Data string }
type EVMJournalOp struct { Kind string; Depth int; Cell EVMStorageCell; Event EVMJournalEvent }
type EVMJournalResult struct { Cells []EVMStorageCell; Events []EVMJournalEvent; Reverted bool }

const evmZeroWord = "0000000000000000000000000000000000000000000000000000000000000000"

func journalHex(s string, size int) bool {
 if len(s)!=size*2 {return false}; b,e:=hex.DecodeString(s);return e==nil&&hex.EncodeToString(b)==s
}

// Each frame has its own storage overlay and events. Commit merges into
// its parent; revert drops the frame. Only successful root effects escape.
func ReviewEVMStorageJournal(allowed []string, initial []EVMStorageCell, ops []EVMJournalOp)(EVMJournalResult,error){
 var out EVMJournalResult
 if len(allowed)==0||len(allowed)>256||len(initial)>4096||len(ops)>4096{return out,fmt.Errorf("journal bounds")}
 permit:=map[string]bool{}
 for _,a:=range allowed{if !journalHex(a,20)||permit[a]{return out,fmt.Errorf("journal address scope")};permit[a]=true}
 valid:=func(c EVMStorageCell)bool{return permit[c.Address]&&journalHex(c.Slot,32)&&journalHex(c.Value,32)}
 type frame struct{ cells map[string]EVMStorageCell; events []EVMJournalEvent }
 base:=map[string]EVMStorageCell{}
 for _,c:=range initial{if !valid(c){return out,fmt.Errorf("journal initial cell")};k:=c.Address+c.Slot;if _,ok:=base[k];ok{return out,fmt.Errorf("journal duplicate cell")};base[k]=c}
 stack:=[]frame{}
 closed:=false
 for _,op:=range ops{
  if closed{return EVMJournalResult{},fmt.Errorf("journal already closed")}
  switch op.Kind{
  case "enter":
   if op.Depth!=len(stack)||len(stack)>=64{return out,fmt.Errorf("journal frame depth")}
   stack=append(stack,frame{cells:map[string]EVMStorageCell{}})
  case "write","log","commit","revert":
   if len(stack)==0||op.Depth!=len(stack)-1{return out,fmt.Errorf("journal frame mismatch")}
   f:=&stack[len(stack)-1]
   switch op.Kind{
   case "write":
    if !valid(op.Cell){return out,fmt.Errorf("journal write scope")};f.cells[op.Cell.Address+op.Cell.Slot]=op.Cell
   case "log":
    e:=op.Event;if !permit[e.Address]||len(e.Topics)>4||len(e.Data)>8192||len(e.Data)%2!=0||!journalHex(e.Data,len(e.Data)/2){return out,fmt.Errorf("journal log scope")}
    for _,v:=range e.Topics{if !journalHex(v,32){return out,fmt.Errorf("journal log topic")}}
    e.Topics=append([]string(nil),e.Topics...);f.events=append(f.events,e)
   default:
    last:=*f;stack=stack[:len(stack)-1]
    if len(stack)==0{closed=true;out.Reverted=op.Kind=="revert";if !out.Reverted{for k,v:=range last.cells{base[k]=v};out.Events=last.events}}else if op.Kind=="commit"{
     parent:=&stack[len(stack)-1];for k,v:=range last.cells{parent.cells[k]=v};parent.events=append(parent.events,last.events...)
    }
   }
  default:return out,fmt.Errorf("journal operation")
  }
 }
 if !closed||len(stack)!=0{return EVMJournalResult{},fmt.Errorf("journal incomplete")}
 for _,v:=range base{if v.Value!=evmZeroWord{out.Cells=append(out.Cells,v)}}
 sort.Slice(out.Cells,func(i,j int)bool{return out.Cells[i].Address+out.Cells[i].Slot<out.Cells[j].Address+out.Cells[j].Slot})
 return out,nil
}
