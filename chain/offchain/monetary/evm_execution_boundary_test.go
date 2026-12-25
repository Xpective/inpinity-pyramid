package monetary

import (
 "strings"
 "testing"
)

func TestEVMExecutionBoundaryOrderedLocks(t *testing.T){
 a,b,c:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40)
 before:=EVMNativeSnapshot{"10",map[string]string{a:"8",b:"2"}}
 changes:=[]EVMNativeBalanceChange{{a,"8","6","6",false},{b,"2","2","0",false},{c,"0","2","0",false}}
 trace:=[]EVMNativeTransfer{{a,b,"2"},{b,c,"2"}}
 if e:=ReviewEVMExecutionBoundary(before,changes,trace);e!=nil{t.Fatal(e)}
 // Net effects are identical, but the first debit violates a lock.
 bad:=[]EVMNativeTransfer{{a,b,"3"},{b,a,"1"},{b,c,"2"}}
 if ReviewEVMExecutionBoundary(before,changes,bad)==nil{t.Fatal("temporary lock violation")}
 protected:=append([]EVMNativeBalanceChange(nil),changes...);protected[1].Protected=true
 if ReviewEVMExecutionBoundary(before,protected,trace)==nil{t.Fatal("temporary protected transfer")}
 if ReviewEVMExecutionBoundary(before,changes,[]EVMNativeTransfer{{a,c,"1"}})==nil{t.Fatal("incomplete trace")}
 stale:=append([]EVMNativeBalanceChange(nil),changes...);stale[0].Before="9";stale[0].After="7"
 if ReviewEVMExecutionBoundary(before,stale,trace)==nil{t.Fatal("stale balance")}
 if before.Balances[a]!="8"||before.Balances[b]!="2"{t.Fatal("mutated input")}
}
