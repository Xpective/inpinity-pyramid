package main

import (
 "strings"
 "testing"
)

func TestKnowledgeHeadRejectInvalidEvidence(t *testing.T){
 pin:=strings.Repeat("a",64)
 args:=[]string{pin,"study",pin,"actor","2026-01-01T00:00:00Z","86400","108"}
 for _,raw:=range []string{"{}","null","{} {}","{\"unexpected\":true}"}{
  var out strings.Builder
  if err:=runKnowledgeHead(strings.NewReader(raw),&out,args);err==nil||out.Len()!=0{t.Fatal("invalid observation accepted")}
 }
 for _,value:=range []string{"0","-1","0108","9223372036854775808"}{
  a:=append([]string(nil),args...);a[6]=value
  if err:=runKnowledgeHead(strings.NewReader("{}"),&strings.Builder{},a);err==nil{t.Fatal("invalid height accepted")}
 }
}
