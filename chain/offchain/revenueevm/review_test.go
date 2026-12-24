package revenueevm

import (
 "bytes"
 "encoding/hex"
 "math/big"
 "strings"
 "testing"

 "github.com/ethereum/go-ethereum/rlp"
 m "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)
func enc(t *testing.T,v any)[]byte{t.Helper();b,e:=rlp.EncodeToBytes(v);if e!=nil{t.Fatal(e)};return b}
func h(b []byte)string{return hex.EncodeToString(b)}
func leaf(t *testing.T,key,value []byte)[]byte{
 // Test keys are byte-aligned; compact leaf prefix 0x20.
 return enc(t,[][]byte{append([]byte{0x20},key...),value})
}
func TestEVMPatriciaPath(t *testing.T){
 if h(hash(nil))!="c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470"{t.Fatal("Keccak vector")}
 key:=enc(t,uint64(0));value:=bytes.Repeat([]byte{7},64)
 node:=leaf(t,key,value);root:=hash(node)
 if e:=verifyPath(root,key,value,[]string{h(node)});e!=nil{t.Fatal(e)}
 for _,bad:=range []struct{k,v []byte;nodes []string}{
  {[]byte{1},value,[]string{h(node)}},{key,[]byte{1},[]string{h(node)}},
  {key,value,[]string{h(node),h(node)}},{key,value,[]string{"c0"}},
 }{if verifyPath(root,bad.k,bad.v,bad.nodes)==nil{t.Fatal("bad path accepted")}}
 // Root branch with embedded leaf for second nibble of key 0x80.
 inline:=enc(t,[][]byte{{0x30},{7}})
 fields:=make([]rlp.RawValue,17);for i:=range fields{fields[i]=rlp.RawValue{0x80}}
 fields[8]=inline;branch:=enc(t,fields)
 if e:=verifyPath(hash(branch),key,[]byte{7},[]string{h(branch)});e!=nil{t.Fatal("embedded leaf",e)}
 // Extension with a hashed leaf at the remaining nibble.
 deep:=enc(t,[][]byte{{0x30},value})
 extension:=enc(t,[][]byte{{0x18},hash(deep)})
 if e:=verifyPath(hash(extension),key,value,[]string{h(extension),h(deep)});e!=nil{t.Fatal("extension",e)}
}
func fixture(t *testing.T,token bool,failed bool)(m.RevenuePolicy,Binding,string,Anchor,string,m.RevenueReceipt,Proof){
 t.Helper();asset,denom,decimals,index:="native","eth",uint32(18),NativeEventIndex
 if token{asset,denom,decimals,index=strings.Repeat("3",40),"usdc",6,0}
 p:=m.RevenuePolicy{Schema:m.RevenueReviewSchema,ChainID:"fixture",GenesisHash:strings.Repeat("a",64),RosterHash:strings.Repeat("b",64),Assets:[]m.RevenueAsset{{Denom:denom,SourceNetwork:"ethereum-mainnet",SourceAsset:asset,Custody:strings.Repeat("1",40),Decimals:decimals}}}
 pp,e:=m.RevenuePolicyPin(p);if e!=nil{t.Fatal(e)}
 b:=Binding{pp,denom,asset,strings.Repeat("2",40)}
 bp,e:=BindingPin(p,b);if e!=nil{t.Fatal(e)}
 dst,_:=hex.DecodeString(b.Destination)
 tx:=type2Tx{ChainID:big.NewInt(1),Tip:big.NewInt(1),Fee:big.NewInt(2),Gas:21000,To:dst,Value:big.NewInt(97),V:big.NewInt(0),R:big.NewInt(1),S:big.NewInt(1)}
 rr:=type2Receipt{Status:1,CumulativeGas:21000}
 if failed{rr.Status=0}
 if token{
  contract,_:=hex.DecodeString(asset);tx.To=contract;tx.Value=big.NewInt(0)
  log:=receiptLog{Topics:make([][32]byte,3),Data:make([]byte,32)}
  copy(log.Address[:],contract);copy(log.Topics[0][:],transferTopic)
  log.Topics[1][31]=1;copy(log.Topics[2][12:],dst);log.Data[31]=97;rr.Logs=[]receiptLog{log}
 }
 txBytes:=append([]byte{2},enc(t,tx)...);rrBytes:=append([]byte{2},enc(t,rr)...)
 key:=enc(t,uint64(0));tn,rn:=leaf(t,key,txBytes),leaf(t,key,rrBytes)
 // Synthetic header only: roots and height are the fields reviewed.
 header:=make([]rlp.RawValue,15);for i:=range header{header[i]=rlp.RawValue{0x80}}
 header[4]=enc(t,hash(tn));header[5]=enc(t,hash(rn));header[8]=enc(t,uint64(100))
 raw:=enc(t,header)
 a:=Anchor{bp,h(hash(raw)),strings.Repeat("c",64),100,101}
 ap,e:=AnchorPin(a);if e!=nil{t.Fatal(e)}
 proof:=Proof{h(raw),0,h(txBytes),h(rrBytes),[]string{h(tn)},[]string{h(rn)}}
 ev,e:=EvidenceHash(ap,proof);if e!=nil{t.Fatal(e)}
 r:=m.RevenueReceipt{PolicyHash:pp,Denom:denom,SourceNetwork:"ethereum-mainnet",SourceAsset:asset,TxHash:h(hash(txBytes)),EvidenceHash:ev,EventIndex:index,Gross:"100",Costs:"3",Net:"97",ValidFrom:1,Deadline:10}
 return p,b,bp,a,ap,r,proof
}
func TestEVMReceiptAndTransactionBound(t *testing.T){
 for _,token:=range []bool{false,true}{
  p,b,bp,a,ap,r,proof:=fixture(t,token,false)
  got,e:=ReviewEvidence(p,b,bp,a,ap,r,proof)
  if e!=nil||!got.TransactionIncluded||!got.ReceiptIncluded||!got.PaymentMatched||got.ExternalFinalityVerified||got.SpendabilityVerified||got.ProductionAuthorized{t.Fatal(got,e)}
  for _,change:=range []func(*m.RevenueReceipt,*Proof){
   func(r *m.RevenueReceipt,p *Proof){r.Net="96";r.Costs="4"},
   func(r *m.RevenueReceipt,p *Proof){r.EventIndex=1},
   func(r *m.RevenueReceipt,p *Proof){p.TxIndex=1},
   func(r *m.RevenueReceipt,p *Proof){p.ReceiptNodes=[]string{"c0"}},
   func(r *m.RevenueReceipt,p *Proof){p.TxNodes=[]string{"c0"}},
   func(r *m.RevenueReceipt,p *Proof){r.TxHash=strings.Repeat("f",64)},
  }{
   rr,pp:=r,proof;change(&rr,&pp);rr.EvidenceHash,e=EvidenceHash(ap,pp);if e!=nil{t.Fatal(e)}
   if _,e=ReviewEvidence(p,b,bp,a,ap,rr,pp);e==nil{t.Fatal("mutated evidence accepted")}
  }
  p,b,bp,a,ap,r,proof=fixture(t,token,true)
  if _,e=ReviewEvidence(p,b,bp,a,ap,r,proof);e==nil{t.Fatal("failed receipt accepted")}
 }
}
