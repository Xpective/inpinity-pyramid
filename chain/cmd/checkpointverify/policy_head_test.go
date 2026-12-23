package main

import (
 "strings"
 "testing"
)

func TestPolicyHeadRejectInvalidEvidence(t *testing.T){
 pin:=strings.Repeat("a",64)
 args:=[]string{pin,"study",pin,strings.Repeat("b",40),"2026-01-01T00:00:00Z","86400","108"}
 for _,raw:=range []string{"{}","null","{} {}","{\"unexpected\":true}","{\"entries\":[],\"head\":null,\"current\":null,\"previous\":null}"}{
  var out strings.Builder
  if err:=runPolicyHead(strings.NewReader(raw),&out,args);err==nil||out.Len()!=0{t.Fatal("invalid observation accepted")}
 }
 for _,value:=range []string{"","actor",strings.Repeat("B",40)}{
  a:=append([]string(nil),args...);a[3]=value
  if err:=runPolicyHead(strings.NewReader("{}"),&strings.Builder{},a);err==nil{t.Fatal("invalid principal accepted")}
 }
}
