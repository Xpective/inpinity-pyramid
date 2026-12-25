package monetary

import (
 "reflect"
 "strings"
 "testing"
)

func TestEVMStorageJournal(t *testing.T){
 a,b:=strings.Repeat("a",40),strings.Repeat("b",40)
 word:=func(v string)string{return strings.Repeat(v,64)}
 first:=EVMStorageCell{a,word("0"),word("1")}
 second:=EVMStorageCell{b,word("2"),word("3")}
 changed:=EVMStorageCell{a,word("0"),word("4")}
 event:=EVMJournalEvent{a,[]string{word("5")},"abcd"}
 ops:=[]EVMJournalOp{
  {Kind:"enter"},{Kind:"write",Cell:changed},{Kind:"log",Event:event},
  {Kind:"enter",Depth:1},{Kind:"write",Depth:1,Cell:second},{Kind:"log",Depth:1,Event:event},{Kind:"revert",Depth:1},
  {Kind:"enter",Depth:1},{Kind:"write",Depth:1,Cell:EVMStorageCell{b,word("3"),word("6")}},{Kind:"commit",Depth:1},
  {Kind:"commit"},
 }
 got,e:=ReviewEVMStorageJournal([]string{b,a},[]EVMStorageCell{first},ops)
 if e!=nil||got.Reverted||!reflect.DeepEqual(got.Cells,[]EVMStorageCell{changed,{b,word("3"),word("6")}})||!reflect.DeepEqual(got.Events,[]EVMJournalEvent{event}){t.Fatal(got,e)}
 ops[len(ops)-1].Kind="revert"
 got,e=ReviewEVMStorageJournal([]string{a,b},[]EVMStorageCell{first},ops)
 if e!=nil||!got.Reverted||len(got.Events)!=0||!reflect.DeepEqual(got.Cells,[]EVMStorageCell{first}){t.Fatal(got,e)}
 deleted:=[]EVMJournalOp{{Kind:"enter"},{Kind:"write",Cell:EVMStorageCell{a,word("0"),word("0")}},{Kind:"commit"}}
 got,e=ReviewEVMStorageJournal([]string{a},[]EVMStorageCell{first},deleted);if e!=nil||len(got.Cells)!=0{t.Fatal(got,e)}
 for _,bad:=range [][]EVMJournalOp{nil,ops[:len(ops)-1],append(append([]EVMJournalOp(nil),ops...),EVMJournalOp{Kind:"enter"}),{{Kind:"enter",Depth:1}},{{Kind:"enter"},{Kind:"write",Cell:second},{Kind:"commit"}}}{
  if _,e:=ReviewEVMStorageJournal([]string{a},nil,bad);e==nil{t.Fatal("accepted invalid journal",bad)}
 }
}
