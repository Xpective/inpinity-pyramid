// Package revenueevm is a detached, bounded evidence review, not a bridge.
package revenueevm

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"

 "github.com/ethereum/go-ethereum/rlp"
 "golang.org/x/crypto/sha3"
 m "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const Schema = "inpinity.ethereum-revenue.review.v1"
// Receipt-local log indices are used for tokens, never RPC global logIndex.
// Native direct value transfers use a disjoint reserved index.
const NativeEventIndex = ^uint32(0)

type Binding struct{ PolicyHash, Denom, Asset, Destination string }
type Anchor struct {
 BindingHash, BlockHash, FinalityEvidenceHash string
 Height, ReportedFinalizedHeight uint64
}
type Proof struct {
 Header string
 TxIndex uint32
 Transaction, Receipt string
 TxNodes, ReceiptNodes []string
}
type Review struct {
 EventID, EvidenceHash string
 TransactionIncluded, ReceiptIncluded, PaymentMatched bool
 ExternalFinalityVerified, SpendabilityVerified, ProductionAuthorized bool
}

func decode(s string,min,max int)([]byte,error){
 if len(s)<2*min||len(s)>2*max||len(s)%2!=0{return nil,fmt.Errorf("EVM hex bounds")}
 b,e:=hex.DecodeString(s);if e!=nil||hex.EncodeToString(b)!=s{return nil,fmt.Errorf("noncanonical EVM hex")};return b,nil
}
func hexSize(s string,n int)bool{_,e:=decode(s,n,n);return e==nil}
func hash(b []byte)[]byte{h:=sha3.NewLegacyKeccak256();h.Write(b);return h.Sum(nil)}
func pin(domain string,v any)(string,error){
 b,e:=json.Marshal(v);if e!=nil{return "",e};h:=sha256.Sum256(append([]byte(Schema+"/"+domain+"\x00"),b...));return hex.EncodeToString(h[:]),nil
}
func BindingPin(p m.RevenuePolicy,b Binding)(string,error){
 h,e:=m.RevenuePolicyPin(p)
 if e!=nil||h!=b.PolicyHash||!hexSize(b.Destination,20)||b.Destination==string(bytes.Repeat([]byte{'0'},40)){return "",fmt.Errorf("EVM policy binding")}
 for _,a:=range p.Assets{
  if a.Denom==b.Denom&&a.SourceNetwork=="ethereum-mainnet"&&a.SourceAsset==b.Asset&&
   ((b.Asset=="native"&&a.Decimals==18)||(hexSize(b.Asset,20)&&b.Asset!=string(bytes.Repeat([]byte{'0'},40))&&a.Decimals==6)){
   return pin("binding",b)
  }
 }
 return "",fmt.Errorf("EVM asset not approved")
}
func AnchorPin(a Anchor)(string,error){
 if !hexSize(a.BindingHash,32)||!hexSize(a.BlockHash,32)||!hexSize(a.FinalityEvidenceHash,32)||a.Height==0||a.ReportedFinalizedHeight<a.Height{return "",fmt.Errorf("EVM anchor")}
 return pin("anchor",a)
}
func proofBounds(p Proof)error{
 if _,e:=decode(p.Header,1,4096);e!=nil{return e}
 if _,e:=decode(p.Transaction,2,256*1024);e!=nil{return e}
 if _,e:=decode(p.Receipt,2,256*1024);e!=nil{return e}
 for _,nodes:=range [][]string{p.TxNodes,p.ReceiptNodes}{
  if len(nodes)==0||len(nodes)>64{return fmt.Errorf("EVM node count")}
  total:=0
  for _,node:=range nodes{
   if len(node)>2*1024*1024-total{return fmt.Errorf("EVM proof bytes")}
   total+=len(node)
   if _,e:=decode(node,1,1024*1024);e!=nil{return e}
  }
 }
 return nil
}
func EvidenceHash(anchor string,p Proof)(string,error){
 if !hexSize(anchor,32){return "",fmt.Errorf("EVM evidence anchor")}
 if e:=proofBounds(p);e!=nil{return "",e}
 return pin("proof",struct{Anchor string;Proof Proof}{anchor,p})
}

// Canonical RLP and bounded Merkle-Patricia path verification for the
// transaction and receipt tries only. Hash-referenced nodes are supplied
// in traversal order; embedded nodes are consumed from their parent.
// No proof of absence, arbitrary storage proof, or consensus validation.
func list(raw []byte)([]rlp.RawValue,error){var v []rlp.RawValue;e:=rlp.DecodeBytes(raw,&v);return v,e}
func str(raw []byte)([]byte,error){var v []byte;e:=rlp.DecodeBytes(raw,&v);return v,e}
func nibbles(b []byte)[]byte{
 n:=make([]byte,0,len(b)*2);for _,v:=range b{n=append(n,v>>4,v&15)};return n
}
func compact(raw []byte)([]byte,bool,error){
 if len(raw)==0||raw[0]>>4>3{return nil,false,fmt.Errorf("EVM compact path")}
 n:=nibbles(raw);odd:=n[0]&1==1;leaf:=n[0]&2==2
 if odd{return n[1:],leaf,nil}
 if n[1]!=0{return nil,false,fmt.Errorf("EVM compact padding")}
 return n[2:],leaf,nil
}
func verifyPath(root,key,want []byte,nodes []string)error{
 if len(root)!=32||len(want)==0||len(nodes)==0||len(nodes)>64{return fmt.Errorf("EVM trie bounds")}
 path:=nibbles(key);pos,used:=0,0
 expected:=root;embedded:=false
 for steps:=0;steps<64;steps++{
  var raw []byte
  if embedded{raw=expected}else{
   if used>=len(nodes){return fmt.Errorf("EVM missing proof node")}
   var e error;raw,e=decode(nodes[used],1,1024*1024);if e!=nil{return e}
   if !bytes.Equal(hash(raw),expected)||(used>0&&len(raw)<32){return fmt.Errorf("EVM node hash or encoding mismatch")};used++
  }
  fields,e:=list(raw);if e!=nil{return e}
  finish:=func(field []byte)error{
   v,e:=str(field);if e!=nil||!bytes.Equal(v,want)||used!=len(nodes){return fmt.Errorf("EVM trie value or unused node")};return nil
  }
  var child []byte
  switch len(fields){
  case 17:
   if pos==len(path){return finish(fields[16])}
   child=fields[path[pos]];pos++
  case 2:
   v,e:=str(fields[0]);if e!=nil{return e}
   part,leaf,e:=compact(v);if e!=nil||len(part)>len(path)-pos||!bytes.Equal(part,path[pos:pos+len(part)]){return fmt.Errorf("EVM trie path mismatch")}
   pos+=len(part)
   if leaf{if pos!=len(path){return fmt.Errorf("EVM incomplete leaf")};return finish(fields[1])}
   if len(part)==0||pos==len(path){return fmt.Errorf("EVM invalid extension")}
   child=fields[1]
  default:return fmt.Errorf("EVM invalid trie node")
  }
  if len(child)==0{return fmt.Errorf("EVM empty child")}
  if child[0]>=0xc0{
   if len(child)>=32{return fmt.Errorf("EVM oversized inline node")}
   expected=child;embedded=true
  }else{
   v,e:=str(child);if e!=nil||len(v)!=32{return fmt.Errorf("EVM invalid child reference")}
   expected=v;embedded=false
  }
 }
 return fmt.Errorf("EVM trie depth exceeded")
}

type type2Tx struct{
 ChainID *big.Int
 Nonce uint64
 Tip,Fee *big.Int
 Gas uint64
 To []byte
 Value *big.Int
 Data []byte
 AccessList []rlp.RawValue
 V,R,S *big.Int
}
type receiptLog struct{ Address [20]byte; Topics [][32]byte; Data []byte }
type type2Receipt struct{
 Status uint64
 CumulativeGas uint64
 Bloom [256]byte
 Logs []receiptLog
}
var transferTopic=hash([]byte("Transfer(address,address,uint256)"))

func ReviewEvidence(policy m.RevenuePolicy,b Binding,expectedBinding string,a Anchor,expectedAnchor string,r m.RevenueReceipt,p Proof)(Review,error){
 var empty Review
 bp,e:=BindingPin(policy,b);if e!=nil||bp!=expectedBinding||bp!=a.BindingHash{return empty,fmt.Errorf("EVM binding pin")}
 ap,e:=AnchorPin(a);if e!=nil||ap!=expectedAnchor{return empty,fmt.Errorf("EVM checkpoint pin")}
 if _,e=m.RevenueReceiptBytes(r);e!=nil||r.PolicyHash!=b.PolicyHash||r.Denom!=b.Denom||r.SourceNetwork!="ethereum-mainnet"||r.SourceAsset!=b.Asset{return empty,fmt.Errorf("EVM receipt identity")}
 ev,e:=EvidenceHash(ap,p);if e!=nil||ev!=r.EvidenceHash{return empty,fmt.Errorf("EVM evidence pin")}
 header,_:=decode(p.Header,1,4096)
 if hex.EncodeToString(hash(header))!=a.BlockHash{return empty,fmt.Errorf("EVM block hash")}
 fields,e:=list(header);if e!=nil||len(fields)<15||len(fields)>24{return empty,fmt.Errorf("EVM header fields")}
 var height uint64;if e=rlp.DecodeBytes(fields[8],&height);e!=nil||height!=a.Height{return empty,fmt.Errorf("EVM block height")}
 txRoot,e:=str(fields[4]);if e!=nil||len(txRoot)!=32{return empty,fmt.Errorf("EVM transaction root")}
 receiptRoot,e:=str(fields[5]);if e!=nil||len(receiptRoot)!=32{return empty,fmt.Errorf("EVM receipt root")}
 tx,_:=decode(p.Transaction,2,256*1024);rec,_:=decode(p.Receipt,2,256*1024)
 if tx[0]!=2||rec[0]!=2||hex.EncodeToString(hash(tx))!=r.TxHash{return empty,fmt.Errorf("EVM transaction identity or unsupported type")}
 key,e:=rlp.EncodeToBytes(uint64(p.TxIndex));if e!=nil{return empty,e}
 if e=verifyPath(txRoot,key,tx,p.TxNodes);e!=nil{return empty,e}
 if e=verifyPath(receiptRoot,key,rec,p.ReceiptNodes);e!=nil{return empty,e}
 var t type2Tx;var rr type2Receipt
 if e=rlp.DecodeBytes(tx[1:],&t);e!=nil||t.ChainID==nil||t.ChainID.Cmp(big.NewInt(1))!=0{return empty,fmt.Errorf("EVM transaction chain")}
 if e=rlp.DecodeBytes(rec[1:],&rr);e!=nil||rr.Status!=1{return empty,fmt.Errorf("EVM execution not successful")}
 dst,_:=decode(b.Destination,20,20)
 if b.Asset=="native"{
  if r.EventIndex!=NativeEventIndex||!bytes.Equal(t.To,dst)||len(t.Data)!=0||t.Value==nil||t.Value.String()!=r.Net{return empty,fmt.Errorf("EVM direct value mismatch")}
 }else{
  if r.EventIndex==NativeEventIndex||uint64(r.EventIndex)>=uint64(len(rr.Logs)){return empty,fmt.Errorf("EVM receipt-local log index")}
  log:=rr.Logs[r.EventIndex];asset,_:=decode(b.Asset,20,20)
  var zero [32]byte
  if !bytes.Equal(log.Address[:],asset)||len(log.Topics)!=3||!bytes.Equal(log.Topics[0][:],transferTopic)||!bytes.Equal(log.Topics[1][:12],zero[:12])||!bytes.Equal(log.Topics[2][:12],zero[:12])||log.Topics[1]==zero||log.Topics[1]==log.Topics[2]||!bytes.Equal(log.Topics[2][12:],dst)||len(log.Data)!=32||new(big.Int).SetBytes(log.Data).String()!=r.Net{
   return empty,fmt.Errorf("EVM token transfer mismatch")
  }
 }
 event,e:=m.RevenueEventID(r);if e!=nil{return empty,e}
 return Review{EventID:event,EvidenceHash:ev,TransactionIncluded:true,ReceiptIncluded:true,PaymentMatched:true},nil
}
