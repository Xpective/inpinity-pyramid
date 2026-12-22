package stateproof

import (
 "bytes"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "regexp"

 "cosmossdk.io/collections"
 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const privateSchema="inpinity.ai.private-genome.record.candidate.v1"
var privateNetwork=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$")
var privateActor=regexp.MustCompile("^[a-z0-9]{1,255}$")

// All expected identity fields are supplied independently by the caller.
type PrivateIdentity struct{
 Network,GenesisRoot,Authority,CommitmentSHA256,RecordSHA256 string
 WindowEnd,IncludedHeight uint64
}

func PrivateKey(window uint64)([]byte,error){
 if window==0||window%100!=0{return nil,fmt.Errorf("invalid private window")}
 return collections.EncodeKeyWithPrefix(types.PrivateGenomeCommitmentsKey.Bytes(),collections.Uint64Key,window)
}

func PrivateHeadKey()([]byte,error){
 return collections.EncodeKeyWithPrefix(types.PrivateGenomeCommitmentsKey.Bytes(),collections.Uint64Key,uint64(0))
}

func PrivateEmptyPrefixKey()[]byte{
 return bytes.Clone(types.PrivateGenomeCommitmentsKey.Bytes())
}

func VerifyPrivateEmpty(appHash []byte,stateHeight uint64,e Evidence)error{
 return verifyEmptyPrefix(appHash,stateHeight,e,PrivateEmptyPrefixKey())
}

func privateMember(appHash,key []byte,e Evidence)error{
 if len(appHash)!=32||!bytes.Equal(key,e.Key)||len(e.Value)==0||len(e.Value)>2048||
  e.Proof==nil||len(e.Proof.Ops)!=2{return fmt.Errorf("private proof envelope")}
 a,b:=e.Proof.Ops[0],e.Proof.Ops[1]
 if a.Type!=storetypes.ProofOpIAVLCommitment||b.Type!=storetypes.ProofOpSimpleMerkleCommitment||
  !bytes.Equal(a.Key,key)||!bytes.Equal(b.Key,[]byte(types.StoreKey)){return fmt.Errorf("private proof type or key")}
 for _,op:=range e.Proof.Ops{
  if len(op.Data)==0||len(op.Data)>4*1024*1024{return fmt.Errorf("private proof budget")}
 }
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(types.StoreKey),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 return rootmulti.DefaultProofRuntime().VerifyValue(e.Proof,appHash,path.String(),e.Value)
}

func decodePrivate(raw []byte)(keeper.PrivateGenomeRecord,error){
 var r keeper.PrivateGenomeRecord
 if len(raw)==0||len(raw)>2048||json.Unmarshal(raw,&r)!=nil{return r,fmt.Errorf("private record encoding")}
 canonical,err:=json.Marshal(r)
 if err!=nil||!bytes.Equal(raw,canonical){return r,fmt.Errorf("private record not canonical")}
 return r,nil
}

// VerifyPrivateRecord authenticates membership at the claimed inclusion
// height. It does not prove first appearance, successful transaction
// inclusion, the hidden opening, backup availability or learning truth.
func VerifyPrivateRecord(appHash []byte,stateHeight uint64,id PrivateIdentity,e Evidence)(keeper.PrivateGenomeRecord,error){
 if stateHeight!=id.IncludedHeight{return keeper.PrivateGenomeRecord{},fmt.Errorf("private inclusion height required")}
 return verifyPrivateAt(appHash,stateHeight,id,e)
}

func verifyPrivateAt(appHash []byte,stateHeight uint64,id PrivateIdentity,e Evidence)(keeper.PrivateGenomeRecord,error){
 fail:=func(s string)(keeper.PrivateGenomeRecord,error){return keeper.PrivateGenomeRecord{},fmt.Errorf("%s",s)}
 key,err:=PrivateKey(id.WindowEnd)
 if err!=nil||stateHeight==0||stateHeight>uint64(1<<63-1)||id.IncludedHeight>stateHeight||
  id.IncludedHeight<=id.WindowEnd||id.IncludedHeight-id.WindowEnd>100||
  !privateNetwork.MatchString(id.Network)||!privateActor.MatchString(id.Authority)||
  !hashOK(id.GenesisRoot)||!hashOK(id.CommitmentSHA256)||!hashOK(id.RecordSHA256){
  return fail("private state identity")
 }
 if err=privateMember(appHash,key,e);err!=nil{return fail("private record membership mismatch")}
 r,err:=decodePrivate(e.Value)
 if err!=nil||r.Schema!=privateSchema||r.ChainID!=id.Network||r.GenesisRoot!=id.GenesisRoot||
  r.Authority!=id.Authority||r.WindowEnd!=id.WindowEnd||r.IncludedHeight!=id.IncludedHeight||
  r.CommitmentSHA256!=id.CommitmentSHA256||r.RecordSHA256!=id.RecordSHA256||
  r.PreviousWindow>=r.WindowEnd||r.PreviousWindow%100!=0||
  r.MissingWindows!=(r.WindowEnd-r.PreviousWindow)/100-1||
  (r.PreviousWindow==0&&r.PreviousRecordSHA256!="")||
  (r.PreviousWindow!=0&&!hashOK(r.PreviousRecordSHA256)){
  return fail("private record identity or lineage fields")
 }
 check:=r;check.RecordSHA256=""
 raw,err:=json.Marshal(check)
 if err!=nil||commitment.PrivateGenomeHash(privateSchema,raw)!=r.RecordSHA256{
  return fail("private record digest mismatch")
 }
 return r,nil
}

// VerifyPrivateHead binds a committed pointer and its selected record at
// one root. It does not independently prove that no newer orphan row
// exists or that the selected observation is the current network tip.
func VerifyPrivateHead(appHash []byte,stateHeight uint64,network,genesis,authority string,head,record Evidence)(keeper.PrivateGenomeRecord,error){
 var zero keeper.PrivateGenomeRecord
 key,err:=PrivateHeadKey()
 if err!=nil||len(head.Value)!=8{return zero,fmt.Errorf("private head encoding")}
 if err=privateMember(appHash,key,head);err!=nil{return zero,err}
 window:=binary.BigEndian.Uint64(head.Value)
 r,err:=decodePrivate(record.Value)
 if err!=nil{return zero,err}
 id:=PrivateIdentity{Network:network,GenesisRoot:genesis,Authority:authority,
  WindowEnd:window,IncludedHeight:r.IncludedHeight,CommitmentSHA256:r.CommitmentSHA256,RecordSHA256:r.RecordSHA256}
 return verifyPrivateAt(appHash,stateHeight,id,record)
}
