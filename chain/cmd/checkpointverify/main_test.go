package main
import (
 "strings"
 "testing"
)
func TestMissingEvidence(t *testing.T){
 for _,s:=range []string{"{}","null","{\"network\":\"test\",\"headers\":[{}]}"}{
  if err:=run(strings.NewReader(s),&strings.Builder{});err==nil{t.Fatal("missing proof accepted")}
 }
}
