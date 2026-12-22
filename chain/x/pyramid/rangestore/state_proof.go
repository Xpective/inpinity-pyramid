package rangestore

import(
 "bytes"
 "encoding/json"
 "fmt"
 "regexp"

 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
type StateValue struct{
 Key []byte
 Value []byte
 Proof *cmtcrypto.ProofOps
}
var storePattern=regexp.MustCompile("^[a-zA-Z0-9_]{1,128}$")
// VerifyStateRange verifies two exact KV memberships against a retained
// AppHash: row index -> segment key, segment key -> full canonical bytes.
// The caller must separately authenticate chain, height and AppHash.
func VerifyStateRange(appHash []byte,store string,slot uint64,index,value StateValue)(SlotRarityState,error){
 fail:=func()(SlotRarityState,error){return SlotRarityState{},fmt.Errorf("invalid range state proof")}
 if len(appHash)!=32||!storePattern.MatchString(store)||slot<=1000000||len(value.Value)>2*MaxRange+4096||len(index.Value)>64{return fail()}
 verify:=func(v StateValue,key []byte)error{
  if !bytes.Equal(v.Key,key)||v.Proof==nil||len(v.Proof.Ops)!=2{return fmt.Errorf("proof key or depth")}
  for _,op:=range v.Proof.Ops{if len(op.Data)>4*1024*1024{return fmt.Errorf("proof budget")}}
  if v.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||v.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fmt.Errorf("proof type")}
  path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
  return rootmulti.DefaultProofRuntime().VerifyValue(v.Proof,appHash,path.String(),v.Value)
 }
 row,pos:=geometry.FromGlobalIndex(slot-1)
 if err:=verify(index,rowKey(row));err!=nil{return fail()}
 var s Segment
 if err:=json.Unmarshal(value.Value,&s);err!=nil{return fail()}
 m:=s.Manifest
 if slot<m.First||slot>m.Last||!bytes.Equal(index.Value,segKey(m.First)){return fail()}
 if err:=verify(value,segKey(m.First));err!=nil{return fail()}
 derived,err:=Build(m.First,m.Last,s.Pi,s.Phi,m.Previous,m.SourceSHA256)
 if err!=nil||derived!=m||m.Pin()!=s.Pin{return fail()}
 first:=(row-1)*(row-1)+1;width,err:=geometry.PositionCount(row)
 if err!=nil||first<m.First||width>m.Last-first+1{return fail()}
 off:=first-m.First
 score,err:=rarity.AnalyzeCompleteRowV1(row,pos,[]byte(s.Pi[off:off+width]),[]byte(s.Phi[off:off+width]))
 if err!=nil{return fail()}
 i:=slot-m.First
 return SlotRarityState{slot,row,pos,s.Pin,m.RangeRoot,s.Pi[i]-'0',s.Phi[i]-'0',score.Score},nil
}
type SlotRarityState struct{
 Slot,Row,Position uint64
 ManifestPin,RangeRoot string
 Pi,Phi byte
 Score uint32
}
