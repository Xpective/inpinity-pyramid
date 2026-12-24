package monetary

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "io"
 "strconv"
)

// Inclusion relative to an independently accepted checkpoint only. Neither
// Bitcoin header-chain/PoW validation nor custody spendability is established.
const BitcoinRevenueSchema = "inpinity.bitcoin-revenue.review.v1"
const bitcoinMaxMoney uint64 = 21000000 * 100000000

type BitcoinRevenueBinding struct {
 PolicyHash, Denom, CustodyScript string
 MinConfirmations uint64
}
type BitcoinRevenueAnchor struct {
 BindingHash, BlockHash, ChainEvidenceHash string
 Height, ObservedTip uint64
 TxCount uint32
}
type BitcoinRevenueProof struct {
 Header, StrippedTx string
 TxIndex uint32
 Siblings []string // display-order hashes, one per level, including odd duplication
}
type BitcoinRevenueReview struct {
 EventID, EvidenceHash string
 ConfirmationsReported uint64
 InclusionVerified, OutputMatched bool
 ExternalFinalityVerified, SpendabilityVerified, ProductionAuthorized bool
}

func bitcoinHex(s string, min,max int)([]byte,error){
 if len(s)<2*min||len(s)>2*max||len(s)%2!=0{return nil,fmt.Errorf("invalid Bitcoin hex size")}
 b,e:=hex.DecodeString(s);if e!=nil||hex.EncodeToString(b)!=s{return nil,fmt.Errorf("noncanonical Bitcoin hex")};return b,nil
}
func bitcoinHash(b []byte)[32]byte{a:=sha256.Sum256(b);return sha256.Sum256(a[:])}
func bitcoinDisplay(h [32]byte)string{for i:=0;i<16;i++{h[i],h[31-i]=h[31-i],h[i]};return hex.EncodeToString(h[:])}
func bitcoinInternal(s string)([32]byte,error){var h [32]byte;b,e:=bitcoinHex(s,32,32);if e!=nil{return h,e};for i:=range h{h[i]=b[31-i]};return h,nil}

func BitcoinRevenueBindingPin(p RevenuePolicy,b BitcoinRevenueBinding)(string,error){
 pin,e:=RevenuePolicyPin(p);if e!=nil||pin!=b.PolicyHash||b.MinConfirmations<6||b.MinConfirmations>10000{return "",fmt.Errorf("Bitcoin policy binding")}
 found:=false;for _,a:=range p.Assets{if a.Denom==b.Denom&&a.SourceNetwork=="bitcoin-mainnet"&&a.SourceAsset=="native"&&a.Decimals==8{found=true}}
 if !found{return "",fmt.Errorf("Bitcoin native asset mapping required")}
 script,e:=bitcoinHex(b.CustodyScript,1,10000);if e!=nil{return "",e}
 // Only standard P2WPKH or P2WSH outputs in this first adapter. The
 // separately approved binding must establish ownership of this script.
 if !((len(script)==22&&script[0]==0&&script[1]==20)||(len(script)==34&&script[0]==0&&script[1]==32)){return "",fmt.Errorf("unsupported Bitcoin custody script")}
 return revenuePin(BitcoinRevenueSchema+"/binding",b)
}
func BitcoinRevenueAnchorPin(a BitcoinRevenueAnchor)(string,error){
 if !liquidityHash.MatchString(a.BindingHash)||!liquidityHash.MatchString(a.BlockHash)||!liquidityHash.MatchString(a.ChainEvidenceHash)||a.Height==0||a.ObservedTip<a.Height||a.TxCount==0||a.TxCount>1000000{return "",fmt.Errorf("invalid Bitcoin anchor")}
 return revenuePin(BitcoinRevenueSchema+"/anchor",a)
}

// Canonical CompactSize, bounded by the bytes remaining before allocation.
func bitcoinVarInt(r *bytes.Reader)(uint64,error){
 p,e:=r.ReadByte();if e!=nil{return 0,e};if p<253{return uint64(p),nil}
 var n uint64
 switch p{case 253:var v uint16;e=binary.Read(r,binary.LittleEndian,&v);n=uint64(v);if e==nil&&n<253{e=fmt.Errorf("noncanonical CompactSize")}
 case 254:var v uint32;e=binary.Read(r,binary.LittleEndian,&v);n=uint64(v);if e==nil&&n<=65535{e=fmt.Errorf("noncanonical CompactSize")}
 case 255:e=binary.Read(r,binary.LittleEndian,&n);if e==nil&&n<=4294967295{e=fmt.Errorf("noncanonical CompactSize")}}
 return n,e
}
func bitcoinSkip(r *bytes.Reader,n uint64)error{if n>uint64(r.Len()){return io.ErrUnexpectedEOF};_,e:=r.Seek(int64(n),io.SeekCurrent);return e}
func bitcoinOutput(raw []byte,index uint32)(uint64,[]byte,error){
 r:=bytes.NewReader(raw);fail:=func()(uint64,[]byte,error){return 0,nil,fmt.Errorf("invalid stripped Bitcoin transaction")}
 if bitcoinSkip(r,4)!=nil{return fail()}
 inputs,e:=bitcoinVarInt(r);if e!=nil||inputs==0||inputs>100000||inputs>uint64(r.Len()/41){return fail()}
 for i:=uint64(0);i<inputs;i++{
  var prev [36]byte;if _,e=io.ReadFull(r,prev[:]);e!=nil{return fail()}
  // Coinbase/null prevout cannot be treated as an ordinary payment.
  if bytes.Equal(prev[:32],make([]byte,32)){return fail()}
  size,e:=bitcoinVarInt(r);if e!=nil||size>10000||bitcoinSkip(r,size)!=nil||bitcoinSkip(r,4)!=nil{return fail()}
 }
 outputs,e:=bitcoinVarInt(r);if e!=nil||outputs==0||outputs>100000||outputs>uint64(r.Len()/9)||uint64(index)>=outputs{return fail()}
 var total,amount uint64;var script []byte
 for i:=uint64(0);i<outputs;i++{
  var n uint64;if binary.Read(r,binary.LittleEndian,&n)!=nil||n>bitcoinMaxMoney-total{return fail()};total+=n
  size,e:=bitcoinVarInt(r);if e!=nil||size>10000||size>uint64(r.Len()){return fail()}
  if i==uint64(index){amount=n;script=make([]byte,int(size));if _,e=io.ReadFull(r,script);e!=nil{return fail()}}else if bitcoinSkip(r,size)!=nil{return fail()}
 }
 if r.Len()!=4||bitcoinSkip(r,4)!=nil||amount==0{return fail()};return amount,script,nil
}

func bitcoinMerkle(tx [32]byte,index,count uint32,siblings []string)([32]byte,error){
 if count==0||index>=count||len(siblings)>32{return [32]byte{},fmt.Errorf("invalid Merkle position")}
 current:=tx;level:=0
 for count>1{
  if level>=len(siblings){return [32]byte{},fmt.Errorf("short Merkle path")}
  sibling,e:=bitcoinInternal(siblings[level]);if e!=nil{return [32]byte{},e}
  odd:=index%2==0&&index==count-1
  if (odd&&sibling!=current)||(!odd&&sibling==current){return [32]byte{},fmt.Errorf("invalid or mutated Merkle path")}
  var pair [64]byte
  if index%2==0{copy(pair[:32],current[:]);copy(pair[32:],sibling[:])}else{copy(pair[:32],sibling[:]);copy(pair[32:],current[:])}
  current=bitcoinHash(pair[:]);index/=2;count=count/2+count%2;level++
 }
 if level!=len(siblings){return [32]byte{},fmt.Errorf("extra Merkle nodes")};return current,nil
}

// Bind the entire proof, excluding receipt.EvidenceHash to avoid a cycle.
func BitcoinRevenueEvidenceHash(anchorPin string,proof BitcoinRevenueProof)(string,error){
 if !liquidityHash.MatchString(anchorPin)||len(proof.Header)!=160||len(proof.StrippedTx)>2000000||len(proof.Siblings)>32{return "",fmt.Errorf("Bitcoin evidence bounds")}
 for _,s:=range proof.Siblings{if !liquidityHash.MatchString(s){return "",fmt.Errorf("Bitcoin sibling hash")}}
 return revenuePin(BitcoinRevenueSchema+"/proof",struct{Anchor string;Proof BitcoinRevenueProof}{anchorPin,proof})
}

func ReviewBitcoinRevenue(p RevenuePolicy,b BitcoinRevenueBinding,expectedBinding string,a BitcoinRevenueAnchor,expectedAnchor string,r RevenueReceipt,proof BitcoinRevenueProof)(BitcoinRevenueReview,error){
 var out BitcoinRevenueReview
 bp,e:=BitcoinRevenueBindingPin(p,b);if e!=nil||bp!=expectedBinding||a.BindingHash!=bp{return out,fmt.Errorf("Bitcoin binding pin mismatch")}
 ap,e:=BitcoinRevenueAnchorPin(a);if e!=nil||ap!=expectedAnchor{return out,fmt.Errorf("Bitcoin checkpoint pin mismatch")}
 confirmations:=a.ObservedTip-a.Height+1
 if confirmations<b.MinConfirmations{return out,fmt.Errorf("reported confirmations insufficient")}
 if _,e=RevenueReceiptBytes(r);e!=nil||r.PolicyHash!=b.PolicyHash||r.Denom!=b.Denom||r.SourceNetwork!="bitcoin-mainnet"||r.SourceAsset!="native"{return out,fmt.Errorf("Bitcoin receipt mismatch")}
 h,e:=bitcoinHex(proof.Header,80,80);if e!=nil||bitcoinDisplay(bitcoinHash(h))!=a.BlockHash{return out,fmt.Errorf("Bitcoin header mismatch")}
 tx,e:=bitcoinHex(proof.StrippedTx,10,1000000);if e!=nil||bitcoinDisplay(bitcoinHash(tx))!=r.TxHash{return out,fmt.Errorf("Bitcoin transaction hash mismatch")}
 n,script,e:=bitcoinOutput(tx,r.EventIndex);if e!=nil||hex.EncodeToString(script)!=b.CustodyScript||strconv.FormatUint(n,10)!=r.Net{return out,fmt.Errorf("Bitcoin output mismatch")}
 root,e:=bitcoinMerkle(bitcoinHash(tx),proof.TxIndex,a.TxCount,proof.Siblings);if e!=nil||!bytes.Equal(root[:],h[36:68]){return out,fmt.Errorf("Bitcoin Merkle root mismatch")}
 evidence,e:=BitcoinRevenueEvidenceHash(ap,proof);if e!=nil||evidence!=r.EvidenceHash{return out,fmt.Errorf("Bitcoin evidence pin mismatch")}
 event,e:=RevenueEventID(r);if e!=nil{return out,e}
 return BitcoinRevenueReview{EventID:event,EvidenceHash:evidence,ConfirmationsReported:confirmations,InclusionVerified:true,OutputMatched:true},nil
}
