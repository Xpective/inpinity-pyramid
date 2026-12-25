package monetary

import "testing"

func TestEVMGasQuoteExact(t *testing.T){
 q,e:=ReviewEVMGasQuote(100,21,"3");if e!=nil||q!=(EVMGasQuote{"300","63","237"}){t.Fatal(q,e)}
 q,e=ReviewEVMGasQuote(100,100,"3");if e!=nil||q.Unused!="0"{t.Fatal(q,e)}
 for _,x:=range []struct{limit,used uint64;price string}{
  {0,0,"1"},{100,0,"1"},{100,101,"1"},{100,10,"0"},{100,10,"01"},
  {2,1,"115792089237316195423570985008687907853269984665640564039457584007913129639935"},
 }{if _,e:=ReviewEVMGasQuote(x.limit,x.used,x.price);e==nil{t.Fatal("invalid gas quote",x)}}
}
