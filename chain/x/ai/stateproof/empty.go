package stateproof

import (
 "bytes"
 "fmt"

 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// EmptyPrefixKey is the lower bound of the entire checkpoint namespace,
// not just its head pointer. An adjacent nonmembership proof with no
// right neighbor in this prefix proves absence of all checkpoint keys.
func EmptyPrefixKey()[]byte{
 return bytes.Clone(types.KnowledgeCheckpointsKey.Bytes())
}

// VerifyEmpty proves an empty checkpoint namespace at a retained AppHash.
// It requires an actual IAVL nonmembership proof in a provable AI store.
// A missing store, unprovable empty tree, query error, or nil proof is
// not an empty-keeper certificate. It never authenticates the root itself.
func VerifyEmpty(appHash []byte,stateHeight uint64,e Evidence)error{
 return verifyEmptyPrefix(appHash,stateHeight,e,EmptyPrefixKey())
}

func verifyEmptyPrefix(appHash []byte,stateHeight uint64,e Evidence,key []byte)error{
 if len(appHash)!=32||stateHeight==0||stateHeight>uint64(1<<63-1)||
  !bytes.Equal(e.Key,key)||len(e.Value)!=0||e.Proof==nil||len(e.Proof.Ops)!=2{
  return fmt.Errorf("invalid empty checkpoint evidence")
 }
 first,second:=e.Proof.Ops[0],e.Proof.Ops[1]
 if first.Type!=storetypes.ProofOpIAVLCommitment||second.Type!=storetypes.ProofOpSimpleMerkleCommitment||
  !bytes.Equal(first.Key,key)||!bytes.Equal(second.Key,[]byte(types.StoreKey)){
  return fmt.Errorf("empty checkpoint proof types or keys")
 }
 for _,op:=range e.Proof.Ops{
  if len(op.Data)==0||len(op.Data)>4*1024*1024{return fmt.Errorf("absence proof budget")}
 }
 decoded,err:=storetypes.CommitmentOpDecoder(first)
 if err!=nil{return err}
 op,ok:=decoded.(storetypes.CommitmentOp)
 if !ok||op.Proof==nil{return fmt.Errorf("invalid IAVL proof")}
 absent:=op.Proof.GetNonexist()
 if absent==nil||!bytes.Equal(absent.Key,key)||absent.Left==nil&&absent.Right==nil{
  return fmt.Errorf("direct adjacent nonmembership required")
 }
 // The SDK validates ordering, adjacency and edge paths. Explicitly
 // reject neighbors from this namespace, including malformed keys.
 if absent.Left!=nil&&(bytes.Compare(absent.Left.Key,key)>=0||bytes.HasPrefix(absent.Left.Key,key)){
  return fmt.Errorf("invalid lower boundary")
 }
 if absent.Right!=nil&&(bytes.Compare(absent.Right.Key,key)<=0||bytes.HasPrefix(absent.Right.Key,key)){
  return fmt.Errorf("checkpoint namespace is populated")
 }
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(types.StoreKey),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 if err=rootmulti.DefaultProofRuntime().VerifyAbsence(e.Proof,appHash,path.String());err!=nil{
  return fmt.Errorf("checkpoint namespace nonmembership: %w",err)
 }
 return nil
}
