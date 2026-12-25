package monetary

import (
 "strings"
 "testing"
)

func TestNativeCustodyCombinedCoverage(t *testing.T){
 v,a,b:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40)
 bank:=EVMNativeSnapshot{"100",map[string]string{v:"60",a:"40"}}
 claims:=[]NativeCustodyClaim{{"citizen/1","citizen",v,a,"20"},{"vault/2","vault",v,b,"40"}}
 if err:=ReviewNativeCustodyCoverage(bank,claims);err!=nil{t.Fatal(err)}
 for _,bad:=range [][]NativeCustodyClaim{
  {{claims[0].ID,"vault",v,b,"1"},claims[0]},
  {claims[0],{"vault/2","vault",v,b,"41"}},
  {{"bad","vault",b,a,"1"}},
  {{"bad","vault",v,v,"1"}},
  {{"bad","vault",v,b,"01"}},
  {{"bad","vault",v,b,"0"}},
 }{if ReviewNativeCustodyCoverage(bank,bad)==nil{t.Fatal("invalid combined claims accepted",bad)}}
 if ReviewNativeCustodyCoverage(EVMNativeSnapshot{"99",bank.Balances},claims)==nil{t.Fatal("invalid supply")}
}

func TestStaticNativePrecompileBoundary(t *testing.T){
 v,a,b:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40)
 before:=NativePrecompileSnapshot{EVMNativeSnapshot{"100",map[string]string{v:"60",a:"40"}},[]NativeCustodyClaim{{"citizen/1","citizen",v,a,"20"},{"vault/2","vault",v,b,"40"}},strings.Repeat("d",64)}
 after:=before
 after.Claims=[]NativeCustodyClaim{before.Claims[1],before.Claims[0]}
 if err:=ReviewStaticNativePrecompile(before,after);err!=nil{t.Fatal(err)}
 for _,mutate:=range []func(*NativePrecompileSnapshot){
  func(s *NativePrecompileSnapshot){s.ModuleStateHash=strings.Repeat("e",64)},
  func(s *NativePrecompileSnapshot){s.Bank=EVMNativeSnapshot{"100",map[string]string{v:"60",a:"39",b:"1"}}},
  func(s *NativePrecompileSnapshot){s.Claims[0].Owner=b},
  func(s *NativePrecompileSnapshot){s.Claims[0].Units="19"},
  func(s *NativePrecompileSnapshot){s.Claims=s.Claims[:1]},
 }{
  bad:=before;bad.Claims=append([]NativeCustodyClaim(nil),before.Claims...)
  mutate(&bad)
  if ReviewStaticNativePrecompile(before,bad)==nil{t.Fatal("static write accepted",bad)}
 }
}
