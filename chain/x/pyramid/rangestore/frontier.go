package rangestore

import (
 "bytes"
 "encoding/json"
 "fmt"

 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)

// VerifyPrefix reconstructs a bounded, contiguous prefix from Genesis.
// The caller retains the expected final manifest pin independently.
// This authenticates supplied digit bytes, not mathematical digit sources.
func VerifyPrefix(segments []Segment,expectedHead string)(Cursor,error){
 c:=Cursor{1000000,Root,0}
 if !hashOK(expectedHead)||len(segments)>64{return Cursor{},fmt.Errorf("prefix budget or pin")}
 var total uint64
 for _,s:=range segments{
  m:=s.Manifest
  if c.Last==^uint64(0)||m.First!=c.Last+1||m.Previous!=c.Head||
   m.Count==0||m.Count>MaxRange||total>MaxRange-m.Count{
   return Cursor{},fmt.Errorf("prefix gap, fork or budget")
  }
  derived,err:=Build(m.First,m.Last,s.Pi,s.Phi,m.Previous,m.SourceSHA256)
  if err!=nil||derived!=m||m.Pin()!=s.Pin{return Cursor{},fmt.Errorf("prefix segment content")}
  total+=m.Count
  c=Cursor{m.Last,s.Pin,c.Segments+1}
 }
 if c.Head!=expectedHead{return Cursor{},fmt.Errorf("prefix head mismatch")}
 return c,nil
}

// VerifyCommittedPrefix binds the reconstructed full bounded prefix to
// the exact cursor membership at a separately authenticated AppHash.
// It does not assert source correctness, admission authority or rewards.
// Large prefixes need a future incremental checkpoint protocol.
func VerifyCommittedPrefix(appHash []byte,store string,segments []Segment,expectedHead string,value StateValue)(Cursor,error){
 c,err:=VerifyPrefix(segments,expectedHead);if err!=nil{return Cursor{},err}
 key:=[]byte("cursor/v1")
 if c.Segments==0||len(appHash)!=32||!storePattern.MatchString(store)||!bytes.Equal(key,value.Key)||
  len(value.Value)==0||len(value.Value)>512||value.Proof==nil||len(value.Proof.Ops)!=2{
  return Cursor{},fmt.Errorf("cursor membership identity")
 }
 for _,op:=range value.Proof.Ops{if len(op.Data)>4*1024*1024{return Cursor{},fmt.Errorf("cursor proof budget")}}
 if value.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||value.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{
  return Cursor{},fmt.Errorf("cursor proof type")
 }
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 if err=rootmulti.DefaultProofRuntime().VerifyValue(value.Proof,appHash,path.String(),value.Value);err!=nil{return Cursor{},err}
 raw,err:=json.Marshal(c);if err!=nil||!bytes.Equal(raw,value.Value){return Cursor{},fmt.Errorf("committed cursor differs from prefix")}
 return c,nil
}
