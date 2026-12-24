package monetary

import (
 "bytes"
 "encoding/binary"
 "encoding/hex"
 "strings"
 "testing"
)

func bitcoinFixture(t *testing.T)(RevenuePolicy,BitcoinRevenueBinding,string,BitcoinRevenueAnchor,string,RevenueReceipt,BitcoinRevenueProof){
 t.Helper()
 p:=RevenuePolicy{RevenueReviewSchema,"fixture",strings.Repeat("a",64),strings.Repeat("b",64),[]RevenueAsset{{"btc","bitcoin-mainnet","native",strings.Repeat("1",40),8}}}
 pin,e:=RevenuePolicyPin(p);if e!=nil{t.Fatal(e)}
 script:=append([]byte{0,20},bytes.Repeat([]byte{0x42},20)...)
 b:=BitcoinRevenueBinding{pin,"btc",hex.EncodeToString(script),6}
 bp,e:=BitcoinRevenueBindingPin(p,b);if e!=nil{t.Fatal(e)}
 // Synthetic non-witness transaction and a one-leaf synthetic header.
 // No real deposit, private key or valid PoW chain is claimed.
 var tx bytes.Buffer
 tx.Write([]byte{2,0,0,0,1});tx.Write(bytes.Repeat([]byte{1},32));tx.Write([]byte{0,0,0,0,0,255,255,255,255,2})
 for _,n:=range []uint64{97,5}{if e=binary.Write(&tx,binary.LittleEndian,n);e!=nil{t.Fatal(e)};tx.WriteByte(byte(len(script)));tx.Write(script)}
 tx.Write([]byte{0,0,0,0})
 hash:=bitcoinHash(tx.Bytes());header:=make([]byte,80);copy(header[36:68],hash[:])
 a:=BitcoinRevenueAnchor{bp,bitcoinDisplay(bitcoinHash(header)),strings.Repeat("c",64),100,105,1}
 ap,e:=BitcoinRevenueAnchorPin(a);if e!=nil{t.Fatal(e)}
 proof:=BitcoinRevenueProof{hex.EncodeToString(header),hex.EncodeToString(tx.Bytes()),0,[]string{}}
 ev,e:=BitcoinRevenueEvidenceHash(ap,proof);if e!=nil{t.Fatal(e)}
 r:=RevenueReceipt{pin,"btc","bitcoin-mainnet","native",bitcoinDisplay(hash),ev,0,"100","3","97",1,10}
 return p,b,bp,a,ap,r,proof
}
func TestBitcoinRevenueCheckpointAndOutput(t *testing.T){
 p,b,bp,a,ap,r,proof:=bitcoinFixture(t)
 got,e:=ReviewBitcoinRevenue(p,b,bp,a,ap,r,proof);if e!=nil||!got.InclusionVerified||!got.OutputMatched||got.ConfirmationsReported!=6||got.ExternalFinalityVerified||got.SpendabilityVerified||got.ProductionAuthorized{t.Fatal(got,e)}
 for name,change:=range map[string]func(*RevenueReceipt,*BitcoinRevenueProof){
  "wrong output":func(r *RevenueReceipt,p *BitcoinRevenueProof){r.EventIndex=1},
  "wrong net":func(r *RevenueReceipt,p *BitcoinRevenueProof){r.Net="96";r.Costs="4"},
  "wrong txid":func(r *RevenueReceipt,p *BitcoinRevenueProof){r.TxHash=strings.Repeat("d",64)},
  "wrong evidence":func(r *RevenueReceipt,p *BitcoinRevenueProof){r.EvidenceHash=strings.Repeat("d",64)},
  "wrong header":func(r *RevenueReceipt,p *BitcoinRevenueProof){p.Header="01"+p.Header[2:]},
  "wrong index":func(r *RevenueReceipt,p *BitcoinRevenueProof){p.TxIndex=1},
  "extra sibling":func(r *RevenueReceipt,p *BitcoinRevenueProof){p.Siblings=[]string{r.TxHash}},
  "other network":func(r *RevenueReceipt,p *BitcoinRevenueProof){r.SourceNetwork="bitcoin-testnet"},
 }{t.Run(name,func(t *testing.T){rr,pp:=r,proof;change(&rr,&pp);if _,e:=ReviewBitcoinRevenue(p,b,bp,a,ap,rr,pp);e==nil{t.Fatal("bad evidence accepted")}})}
 a.ObservedTip=104;ap,e=BitcoinRevenueAnchorPin(a);if e!=nil{t.Fatal(e)};if _,e=ReviewBitcoinRevenue(p,b,bp,a,ap,r,proof);e==nil{t.Fatal("short confirmation window")}
}
func TestBitcoinMerkleAndParser(t *testing.T){
 _,_,_,_,_,_,proof:=bitcoinFixture(t);raw,_:=hex.DecodeString(proof.StrippedTx)
 tx:=bitcoinHash(raw);other:=bitcoinHash([]byte("other"));third:=bitcoinHash([]byte("third"))
 pair:=func(a,b [32]byte)[32]byte{return bitcoinHash(append(append([]byte{},a[:]...),b[:]...))}
 left:=pair(other,third);want:=pair(left,pair(tx,tx))
 got,e:=bitcoinMerkle(tx,2,3,[]string{bitcoinDisplay(tx),bitcoinDisplay(left)});if e!=nil||got!=want{t.Fatal(got,e)}
 for _,path:=range [][]string{{bitcoinDisplay(other),bitcoinDisplay(left)},{bitcoinDisplay(tx)},{bitcoinDisplay(tx),bitcoinDisplay(left),bitcoinDisplay(other)}}{if _,e=bitcoinMerkle(tx,2,3,path);e==nil{t.Fatal("bad odd path")}}
 if _,e=bitcoinMerkle(tx,0,2,[]string{bitcoinDisplay(tx)});e==nil{t.Fatal("mutated path")}
 for i:=0;i<len(raw);i++{if _,_,e=bitcoinOutput(raw[:i],0);e==nil{t.Fatal("truncated tx",i)}}
 bad:=append(append([]byte{},raw[:4]...),append([]byte{253,1,0},raw[5:]...)...);if _,_,e=bitcoinOutput(bad,0);e==nil{t.Fatal("noncanonical count")}
 bad=append([]byte{},raw...);clear(bad[5:37]);if _,_,e=bitcoinOutput(bad,0);e==nil{t.Fatal("coinbase")}
}

func TestBitcoinGenesisHeaderVector(t *testing.T){
 // Historical header vector only, not a revenue receipt or finality proof.
 header,e:=hex.DecodeString("01000000"+strings.Repeat("00",32)+"3ba3edfd7a7b12b27ac72c3e67768f617fc81bc3888a51323a9fb8aa4b1e5e4a29ab5f49ffff001d1dac2b7c")
 if e!=nil||len(header)!=80{t.Fatal(e)}
 if bitcoinDisplay(bitcoinHash(header))!="000000000019d6689c085ae165831e934ff763ae46a2a6c172b3f1b60a8ce26f"{t.Fatal("header byte order")}
 tx,e:=bitcoinInternal("4a5e1e4baab89f3a32518a88c31bc87f618f76673e2cc77ab2127b7afdeda33b");if e!=nil||!bytes.Equal(tx[:],header[36:68]){t.Fatal("Merkle byte order",e)}
}
