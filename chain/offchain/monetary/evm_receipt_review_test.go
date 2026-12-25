package monetary

import (
 "strings"
 "testing"
)

func TestEVMReceiptReview(t *testing.T){
 z:=strings.Repeat("0",64)
 r:=EVMReceiptReview{ChainID:"fixture",Height:2,TxIndex:3,TxHash:strings.Repeat("1",64),EnvelopeHash:strings.Repeat("2",64),Sender:strings.Repeat("a",40),Relayer:strings.Repeat("b",40),Contract:strings.Repeat("c",40),Nonce:1,Kind:"call",Status:"success",CodeHash:strings.Repeat("3",64),SlotBefore:z,SlotAfter:strings.Repeat("4",64),GasLimit:100,GasUsed:40,FeeCap:"5",TipCap:"2",BasePrice:"1",Fee:"120"}
 raw,e:=CanonicalEVMReceipt(r);if e!=nil{t.Fatal(e)}
 got,e:=DecodeEVMReceipt(raw);if e!=nil||got!=r{t.Fatal(got,e)}
 for _,mutate:=range []func(*EVMReceiptReview){
  func(v *EVMReceiptReview){v.Fee="121"},
  func(v *EVMReceiptReview){v.GasUsed=101},
  func(v *EVMReceiptReview){v.Status="reverted"},
  func(v *EVMReceiptReview){v.Kind="create"},
  func(v *EVMReceiptReview){v.Relayer=v.Sender},
  func(v *EVMReceiptReview){v.TxIndex=-1},
 }{bad:=r;mutate(&bad);if _,e:=CanonicalEVMReceipt(bad);e==nil{t.Fatal("accepted invalid receipt",bad)}}
 if _,e:=DecodeEVMReceipt(append(raw,' '));e==nil{t.Fatal("accepted noncanonical receipt")}
 r.Status="reverted";r.SlotAfter=z
 if _,e:=CanonicalEVMReceipt(r);e!=nil{t.Fatal(e)}
 r.Kind="create";r.Status="success"
 if _,e:=CanonicalEVMReceipt(r);e!=nil{t.Fatal(e)}
}
