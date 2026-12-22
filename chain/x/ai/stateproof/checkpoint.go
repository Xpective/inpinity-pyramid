// Package stateproof verifies committed knowledge records without trusting a
// gRPC response. The caller must independently authenticate the AppHash.
package stateproof

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "strconv"

 "cosmossdk.io/collections"
 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const schema="inpinity.ai.knowledge-checkpoint.candidate.v1"

type Evidence struct{
 Key []byte
 Value []byte
 Proof *cmtcrypto.ProofOps
}

// Identity must come from the caller, not from an untrusted proof envelope.
type Identity struct{
 Network,GenesisRoot,Authority,IndexSHA256,RecordSHA256 string
 WindowEnd,IncludedHeight uint64
}

func Key(window uint64)([]byte,error){
 if window==0||window%100!=0{return nil,fmt.Errorf("invalid checkpoint window")}
 return collections.EncodeKeyWithPrefix(types.KnowledgeCheckpointsKey.Bytes(),collections.Uint64Key,window)
}

func hashOK(s string)bool{
 b,err:=hex.DecodeString(s)
 return err==nil&&len(b)==32&&hex.EncodeToString(b)==s
}

// Verify proves the exact record at its declared inclusion height relative
// to the retained AppHash and independently verifies its research witness.
// It does not prove first appearance, earlier absence, or scientific truth.
func Verify(appHash []byte,stateHeight uint64,id Identity,e Evidence,witness []byte)(keeper.KnowledgeCheckpoint,error){
 if stateHeight!=id.IncludedHeight{return keeper.KnowledgeCheckpoint{},fmt.Errorf("actual inclusion height required")}
 return verifyAt(appHash,stateHeight,id,e,witness)
}

func verifyAt(appHash []byte,stateHeight uint64,id Identity,e Evidence,witness []byte)(keeper.KnowledgeCheckpoint,error){
 fail:=func(s string)(keeper.KnowledgeCheckpoint,error){return keeper.KnowledgeCheckpoint{},fmt.Errorf("%s",s)}
 key,err:=Key(id.WindowEnd)
 if err!=nil||len(appHash)!=32||stateHeight==0||id.IncludedHeight>stateHeight||id.IncludedHeight<=id.WindowEnd||
  stateHeight>uint64(1<<63-1)||stateHeight<=id.WindowEnd||id.Network==""||len(id.Network)>96||
  id.Authority==""||len(id.Authority)>255||!hashOK(id.GenesisRoot)||!hashOK(id.IndexSHA256)||!hashOK(id.RecordSHA256)||
  !bytes.Equal(key,e.Key)||len(e.Value)==0||len(e.Value)>4096||e.Proof==nil||len(e.Proof.Ops)!=2{
  return fail("invalid knowledge state proof envelope")
 }
 if e.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||e.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{
  return fail("invalid knowledge proof type")
 }
 for _,op:=range e.Proof.Ops{
  if len(op.Data)==0||len(op.Data)>4*1024*1024{return fail("knowledge proof budget")}
 }
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(types.StoreKey),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 if err=rootmulti.DefaultProofRuntime().VerifyValue(e.Proof,appHash,path.String(),e.Value);err!=nil{return fail("knowledge KV membership mismatch")}
 var r keeper.KnowledgeCheckpoint
 if err=json.Unmarshal(e.Value,&r);err!=nil{return fail("checkpoint decoding")}
 raw,err:=json.Marshal(r)
 if err!=nil||!bytes.Equal(raw,e.Value)||r.Schema!=schema||r.ChainID!=id.Network||
  r.GenesisRoot!=id.GenesisRoot||r.Authority!=id.Authority||r.WindowEnd!=id.WindowEnd||
  r.IncludedHeight!=id.IncludedHeight||r.IndexSHA256!=id.IndexSHA256||r.RecordSHA256!=id.RecordSHA256||
  r.PreviousWindow>=r.WindowEnd||r.PreviousWindow%100!=0||
  r.MissingWindows!=(r.WindowEnd-r.PreviousWindow)/100-1||
  (r.PreviousWindow==0&&r.PreviousRecordSHA256!="")||
  (r.PreviousWindow!=0&&!hashOK(r.PreviousRecordSHA256)){
  return fail("checkpoint identity or lineage fields")
 }
 check:=r;check.RecordSHA256=""
 raw,err=json.Marshal(check);if err!=nil{return fail("checkpoint digest encoding")}
 sum:=sha256.Sum256(append([]byte(schema+"\x00"),raw...))
 if hex.EncodeToString(sum[:])!=r.RecordSHA256{return fail("checkpoint digest mismatch")}
 verified,err:=commitment.VerifyStudyIndexProof(bytes.NewReader(witness),id.IndexSHA256,strconv.FormatUint(id.WindowEnd,10))
 if err!=nil{return fail("invalid study witness")}
 var profile struct{
  Manifest struct{
   Chain string `json:"chain_id"`
   Genesis string `json:"genesis_root"`
  } `json:"manifest"`
 }
 if json.Unmarshal(witness,&profile)!=nil||profile.Manifest.Chain!=id.Network||profile.Manifest.Genesis!=id.GenesisRoot||
  verified["passport_sha256"]!=r.PassportSHA256||verified["content_sha256"]!=r.ContentSHA256||
  verified["page_sha256"]!=r.PageSHA256||verified["tail_page_sha256"]!=r.TailPageSHA256{
  return fail("study witness does not match stored record")
 }
 return r,nil
}


// HeadKey is the reserved collections key for the committed head pointer.
func HeadKey()([]byte,error){
 return collections.EncodeKeyWithPrefix(types.KnowledgeCheckpointsKey.Bytes(),collections.Uint64Key,uint64(0))
}

// VerifyHead proves both the nonempty head pointer and selected record at
// one retained state root. It does not authenticate absence or a newer tip.
// Record identity is derived from the proven value, not an RPC assertion.
func VerifyHead(appHash []byte,stateHeight uint64,network,genesis,authority string,head,record Evidence,witness []byte)(keeper.KnowledgeCheckpoint,error){
 fail:=func(s string)(keeper.KnowledgeCheckpoint,error){return keeper.KnowledgeCheckpoint{},fmt.Errorf("%s",s)}
 key,err:=HeadKey()
 if err!=nil||len(appHash)!=32||len(head.Value)!=8||!bytes.Equal(key,head.Key)||head.Proof==nil||len(head.Proof.Ops)!=2{
  return fail("invalid nonempty head proof")
 }
 if head.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||head.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fail("head proof types")}
 for _,op:=range head.Proof.Ops{if len(op.Data)==0||len(op.Data)>4*1024*1024{return fail("head proof budget")}}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(types.StoreKey),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 if err=rootmulti.DefaultProofRuntime().VerifyValue(head.Proof,appHash,path.String(),head.Value);err!=nil{return fail("head membership mismatch")}
 window:=binary.BigEndian.Uint64(head.Value)
 var r keeper.KnowledgeCheckpoint
 if len(record.Value)==0||len(record.Value)>4096||json.Unmarshal(record.Value,&r)!=nil{return fail("head record encoding")}
 id:=Identity{Network:network,GenesisRoot:genesis,Authority:authority,IndexSHA256:r.IndexSHA256,RecordSHA256:r.RecordSHA256,WindowEnd:window,IncludedHeight:r.IncludedHeight}
 return verifyAt(appHash,stateHeight,id,record,witness)
}
