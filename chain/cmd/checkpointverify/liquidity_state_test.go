package main

import (
 "strings"
 "testing"
)

func TestLiquidityStateRejectInvalidEvidence(t *testing.T){
 pin:=strings.Repeat("a",64)
 args:=[]string{pin,"fixture", "2",pin,pin,"14000"}
 for _,raw:=range []string{"{}","null","{} {}","{\"unexpected\":true}"}{
  var out strings.Builder
  if err:=runLiquidityState(strings.NewReader(raw),&out,args);err==nil||out.Len()!=0{t.Fatal("invalid evidence accepted")}
 }
 for _,bad:=range []struct{index int;value string}{
  {0,"wrong"},{2,"0"},{2,"02"},{2,"9223372036854775807"},{3,"bad"},{4,"bad"},{5,"0"},{5,"014000"},{5,"-1"},
 }{
  a:=append([]string(nil),args...);a[bad.index]=bad.value
  var out strings.Builder
  if err:=runLiquidityState(strings.NewReader("{}"),&out,a);err==nil||out.Len()!=0{t.Fatal("invalid arguments accepted",bad)}
 }
}
