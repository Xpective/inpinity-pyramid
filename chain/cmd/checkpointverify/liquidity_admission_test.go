package main

import (
 "encoding/json"
 "strings"
 "testing"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

func TestLiquidityAdmissionPins(t *testing.T){
 initial:=monetary.LiquidityRiskReview{}
 pin,err:=liquidityAdmissionHash("inpinity.liquidity.prior-risk.review.v1",initial)
 if err!=nil||!knowledgeHash(pin){t.Fatal(pin,err)}
 changed:=initial;changed.Rate=3141
 other,err:=liquidityAdmissionHash("inpinity.liquidity.prior-risk.review.v1",changed)
 if err!=nil||other==pin{t.Fatal("state mutation did not change pin")}
 other,err=liquidityAdmissionHash("other",initial)
 if err!=nil||other==pin{t.Fatal("domain separation")}
 h:=strings.Repeat("a",64)
 args:=[]string{h,"fixture","2",h,h,"100",h,pin}
 for _,bad:=range []struct{i int;v string}{{0,"bad"},{2,"0"},{2,"02"},{5,"99"},{5,"0100"},{6,"bad"},{7,"bad"}}{
  a:=append([]string(nil),args...);a[bad.i]=bad.v
  var out strings.Builder
  if e:=runLiquidityAdmission(strings.NewReader("{}"),&out,a);e==nil||out.Len()!=0{t.Fatal("invalid arguments",bad)}
 }
 e:=liquidityAdmissionEvidence{Previous:changed,MarketEvidenceHash:h}
 raw,err:=json.Marshal(e);if err!=nil{t.Fatal(err)}
 var out strings.Builder
 if err=runLiquidityAdmission(strings.NewReader(string(raw)),&out,args);err==nil||!strings.Contains(err.Error(),"prior risk pin")||out.Len()!=0{t.Fatal("wrong prior pin",err)}
 for _,body:=range []string{"{} {}","{\"unknown\":1}","null"}{
  if err=runLiquidityAdmission(strings.NewReader(body),&out,args);err==nil||out.Len()!=0{t.Fatal("invalid body",body)}
 }
}
