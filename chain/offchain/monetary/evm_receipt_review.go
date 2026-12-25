package monetary

import (
 "bytes"
 "encoding/json"
 "fmt"
 "regexp"
 "strings"
)

// EVMReceiptReview is an isolated execution receipt, not an Ethereum RPC
// receipt, log trie or proof of consensus. Rejected transactions have no
// receipt. Explicit VM reverts do, and preserve the observed slot.
type EVMReceiptReview struct {
 ChainID string
 Height int64
 TxIndex int
 TxHash, EnvelopeHash, Sender, Relayer, Contract string
 Nonce uint64
 Kind, Status, CodeHash, SlotBefore, SlotAfter string
 GasLimit, GasUsed uint64
 FeeCap, TipCap, BasePrice, Fee string
}

var receiptAddress=regexp.MustCompile("^[0-9a-f]{40}$")
var receiptHash=regexp.MustCompile("^[0-9a-f]{64}$")

func CanonicalEVMReceipt(r EVMReceiptReview)([]byte,error){
 if r.ChainID==""||len(r.ChainID)>128||r.Height<1||r.TxIndex<0||r.Nonce==^uint64(0){return nil,fmt.Errorf("receipt identity")}
 for _,a:=range []string{r.Sender,r.Relayer,r.Contract}{
  if !receiptAddress.MatchString(a)||a==strings.Repeat("0",40){return nil,fmt.Errorf("receipt address")}
 }
 if r.Sender==r.Relayer||r.Sender==r.Contract{return nil,fmt.Errorf("receipt identities overlap")}
 for _,h:=range []string{r.TxHash,r.EnvelopeHash,r.CodeHash}{
  if !receiptHash.MatchString(h)||h==strings.Repeat("0",64){return nil,fmt.Errorf("receipt hash")}
 }
 if !receiptHash.MatchString(r.SlotBefore)||!receiptHash.MatchString(r.SlotAfter){return nil,fmt.Errorf("receipt storage")}
 if r.Kind!="create"&&r.Kind!="call"||r.Status!="success"&&r.Status!="reverted"{return nil,fmt.Errorf("receipt outcome")}
 if r.Kind=="create"&&(r.Status!="success"||r.SlotBefore!=strings.Repeat("0",64)||r.SlotAfter!=r.SlotBefore)||r.Status=="reverted"&&r.SlotAfter!=r.SlotBefore{return nil,fmt.Errorf("receipt storage outcome")}
 q,e:=ReviewEVMDynamicFee(r.GasLimit,r.GasUsed,r.FeeCap,r.TipCap,r.BasePrice);if e!=nil{return nil,e}
 if q.Charged!=r.Fee{return nil,fmt.Errorf("receipt fee mismatch")}
 return json.Marshal(r)
}

func DecodeEVMReceipt(raw []byte)(EVMReceiptReview,error){
 var r EVMReceiptReview
 if len(raw)==0||len(raw)>4096{return r,fmt.Errorf("receipt size")}
 if e:=json.Unmarshal(raw,&r);e!=nil{return EVMReceiptReview{},e}
 canonical,e:=CanonicalEVMReceipt(r);if e!=nil{return EVMReceiptReview{},e}
 if !bytes.Equal(raw,canonical){return EVMReceiptReview{},fmt.Errorf("noncanonical receipt")}
 return r,nil
}
