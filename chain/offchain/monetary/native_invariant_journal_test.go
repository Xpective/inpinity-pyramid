package monetary

import(
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestNativeInvariantJournalRecovery(t *testing.T){
 a,b,v:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40)
 id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat("2",64),7}
 claims:=[]NativeCustodyClaim{{"citizen/1","citizen",v,a,"40"}}
 before:=EVMNativeSnapshot{"100",map[string]string{a:"50",v:"50"}}
 initial:=NativeCheckpointReview{id,id,NativePrecompileSnapshot{before,claims,strings.Repeat("3",64)}}
 pin,e:=NativeCheckpointPin(initial);if e!=nil{t.Fatal(e)}
 first:=NativeInvariantEntry{1,pin,"100",[]EVMNativeTransfer{{a,b,"10"}},map[string]string{a:"40",b:"10"}, nil, nil}
 p,e:=NativeInvariantEntryPin(first);if e!=nil{t.Fatal(e)}
 second:=NativeInvariantEntry{2,p,"100",[]EVMNativeTransfer{{b,a,"1"}},map[string]string{a:"41",b:"9"}, nil, nil}
 head,e:=NativeInvariantEntryPin(second);if e!=nil{t.Fatal(e)}
 j:=NativeInvariantJournal{initial,[]NativeInvariantEntry{first,second}}
 end:=EVMNativeSnapshot{"100",map[string]string{a:"41",b:"9",v:"50"}}
 dir:=t.TempDir();if e=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 path:=filepath.Join(dir,"segment.json")
 if e=SaveNativeInvariantJournal(path,j,id,pin,head,end,claims);e!=nil{t.Fatal(e)}
 x,e:=OpenNativeInvariantJournal(path,id,pin,head);if e!=nil{t.Fatal(e)}
 if e=x.Reconcile(end,claims);e!=nil{t.Fatal(e)}
 if e=SaveNativeInvariantJournal(path,j,id,pin,head,end,claims);e==nil{t.Fatal("overwrote archive")}
 for _,bad:=range []NativeInvariantJournal{{initial,[]NativeInvariantEntry{first}},{initial,[]NativeInvariantEntry{second,first}},{initial,[]NativeInvariantEntry{first,first}}}{
  if _,e=ReplayNativeInvariantJournal(bad,id,pin,head);e==nil{t.Fatal("invalid replay")}
 }
 if _,e=OpenNativeInvariantJournal(path,id,pin,p);e==nil{t.Fatal("wrong head")}
 raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(path,append(raw,' '),0600);e!=nil{t.Fatal(e)}
 if _,e=OpenNativeInvariantJournal(path,id,pin,head);e==nil{t.Fatal("noncanonical archive")}
}
