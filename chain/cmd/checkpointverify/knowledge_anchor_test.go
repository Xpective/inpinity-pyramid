package main

import (
 "strings"
 "testing"
)

func TestKnowledgeAnchorRejectBeforeOutput(t *testing.T) {
 pin:=strings.Repeat("a",64)
 for _,window:=range []string{"0","99","0100","-100","9223372036854775808","100"} {
  var out strings.Builder
  if err:=runKnowledgeAnchor(strings.NewReader("{}"),&out,pin,pin,"study",pin,window);err==nil||out.Len()!=0{
   t.Fatalf("invalid evidence accepted for %s",window)
  }
 }
 for _,raw:=range []string{`null`,`{} {}`,`{"extra":true}`}{
  var out strings.Builder
  if err:=runKnowledgeAnchor(strings.NewReader(raw),&out,pin,pin,"study",pin,"100");err==nil||out.Len()!=0{
   t.Fatal("invalid envelope accepted")
  }
 }
}
