package main

import(
 "strings"
 "testing"
)

func TestPrivateGenomeStateRejectInvalidEvidence(t *testing.T){
 pin:=strings.Repeat("a",64)
 args:=[]string{pin,"study",pin,"actor",pin,pin,"100","105"}
 for _,raw:=range []string{"{}","null","{} {}","{\"unexpected\":true}"}{
  var out strings.Builder
  if err:=runPrivateState(strings.NewReader(raw),&out,args);err==nil||out.Len()!=0{t.Fatal("invalid evidence accepted")}
 }
 for _,h:=range []string{"0","0105","9223372036854775807","-1"}{
  a:=append([]string(nil),args...);a[7]=h
  var out strings.Builder
  if err:=runPrivateState(strings.NewReader("{}"),&out,a);err==nil||out.Len()!=0{t.Fatal("invalid height accepted")}
 }
}
