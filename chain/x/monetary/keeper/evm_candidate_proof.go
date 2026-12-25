package keeper

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
 cmttypes "github.com/cometbft/cometbft/types"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// This proof profile is deliberately restricted to the disposable EVM
// fixture. The independently supplied genesis pin is the trust anchor.
// No dynamic validator transitions, freshness, operator identity or
// production authorization is asserted.
const EVMReceiptFixtureChain="inpinity-pyramid-production-genesis-test"
const EVMReceiptFixtureStore="evm_contract_candidate_fixture"

type EVMReceiptProof struct{
 Schema,GenesisSHA256 string
 First,Following,EnvelopeProof json.RawMessage
 Key,Value []byte
 Proof *cmtcrypto.ProofOps
}
type EVMReceiptVerified struct{
 Schema,GenesisSHA256,BlockHash,FollowingBlockHash,AppHash string
 Receipt monetary.EVMReceiptReview
 ReceiptMembershipVerified,EnvelopeInclusionVerified,FixedGenesisQuorumVerified bool
 IndependentOperatorsAuthenticated,ProductionAuthorized bool
}

// VerifyEVMFixtureMembership verifies a value at the selected fixture
// store and exact key. The caller must independently authenticate root.
func VerifyEVMFixtureMembership(root []byte,store string,key,value []byte,ops *cmtcrypto.ProofOps)error{
 if len(root)!=32||store!=EVMReceiptFixtureStore||len(key)==0||len(key)>33||len(value)==0||len(value)>4096||ops==nil||len(ops.Ops)!=2{return fmt.Errorf("candidate membership envelope")}
 if ops.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||ops.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fmt.Errorf("candidate proof type")}
 for _,op:=range ops.Ops{if len(op.Data)==0||len(op.Data)>4*1024*1024{return fmt.Errorf("candidate proof budget")}}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 return rootmulti.DefaultProofRuntime().VerifyValue(ops,root,path.String(),value)
}

func VerifyEVMReceiptProof(genesis []byte,pin,expectedTx string,p EVMReceiptProof)(EVMReceiptVerified,error){
 return verifyEVMReceiptProofProfile(genesis,pin,expectedTx,EVMReceiptFixtureChain,p)
}

// Explicit separate private Monetary profile, never a production proof.
func VerifyNativeMonetaryEVMReceiptProof(genesis []byte,pin,expectedTx string,p EVMReceiptProof)(EVMReceiptVerified,error){
 return verifyEVMReceiptProofProfile(genesis,pin,expectedTx,"inpinity-native-release-review",p)
}
func verifyEVMReceiptProofProfile(genesis []byte,pin,expectedTx,chain string,p EVMReceiptProof)(EVMReceiptVerified,error){
 var out EVMReceiptVerified
 digest:=sha256.Sum256(genesis)
 if len(genesis)==0||len(genesis)>64*1024*1024||pin!=hex.EncodeToString(digest[:])||p.GenesisSHA256!=pin||p.Schema!="inpinity.evm-candidate-proof.v1"{return out,fmt.Errorf("EVM proof genesis pin")}
 hash,e:=hex.DecodeString(expectedTx)
 if e!=nil||len(hash)!=32||hex.EncodeToString(hash)!=expectedTx||bytes.Equal(hash,make([]byte,32)){return out,fmt.Errorf("EVM proof transaction pin")}
 h,next,e:=verifyFixedEVMHeaderPair(genesis,chain,p.First,p.Following);if e!=nil{return out,e}
 key:=append([]byte{4},hash...)
 if !bytes.Equal(p.Key,key){return out,fmt.Errorf("EVM receipt key")}
 if e=VerifyEVMFixtureMembership(next.AppHash,EVMReceiptFixtureStore,key,p.Value,p.Proof);e!=nil{return out,e}
 r,e:=monetary.DecodeEVMReceipt(p.Value);if e!=nil{return out,e}
 if r.TxHash!=expectedTx||r.ChainID!=chain||r.Height!=h.Height{return out,fmt.Errorf("EVM receipt identity mismatch")}
 var tx cmttypes.TxProof
 if len(p.EnvelopeProof)==0||len(p.EnvelopeProof)>128*1024{return out,fmt.Errorf("EVM envelope proof size")}
 if e=cmtjson.Unmarshal(p.EnvelopeProof,&tx);e!=nil{return out,e}
 if len(tx.Data)==0||len(tx.Data)>65536||tx.Proof.Index!=int64(r.TxIndex)||hex.EncodeToString(tx.Data.Hash())!=r.EnvelopeHash{return out,fmt.Errorf("EVM envelope binding")}
 if e=tx.Validate(h.DataHash);e!=nil{return out,e}
 return EVMReceiptVerified{Schema:"inpinity.evm-candidate-verified.v1",GenesisSHA256:pin,BlockHash:hex.EncodeToString(h.Hash()),FollowingBlockHash:hex.EncodeToString(next.Hash()),AppHash:hex.EncodeToString(next.AppHash),Receipt:r,ReceiptMembershipVerified:true,EnvelopeInclusionVerified:true,FixedGenesisQuorumVerified:true},nil
}

// Caller must authenticate the bounded Genesis bytes against an external pin
// before invoking this shared fixed-set verifier.
func verifyFixedEVMHeaderPair(genesis []byte,chain string,first,following json.RawMessage)(cmttypes.SignedHeader,cmttypes.SignedHeader,error){
 var empty cmttypes.SignedHeader
 doc,e:=cmttypes.GenesisDocFromJSON(genesis);if e!=nil{return empty,empty,e}
 if doc.ChainID!=chain||doc.InitialHeight!=1||len(doc.Validators)!=4{return empty,empty,fmt.Errorf("EVM fixed four-validator genesis required")}
 vals:=[]*cmttypes.Validator{}
 seen:=map[string]bool{}
 for _,v:=range doc.Validators{
  if v.PubKey==nil||v.Power!=1||!bytes.Equal(v.Address,v.PubKey.Address())||seen[string(v.Address)]{return empty,empty,fmt.Errorf("EVM genesis validator identity")}
  seen[string(v.Address)]=true;vals=append(vals,cmttypes.NewValidator(v.PubKey,1))
 }
 set:=cmttypes.NewValidatorSet(vals)
 decode:=func(raw json.RawMessage)(cmttypes.SignedHeader,error){
  var h cmttypes.SignedHeader
  if len(raw)==0||len(raw)>128*1024{return h,fmt.Errorf("EVM header size")}
  if e:=cmtjson.Unmarshal(raw,&h);e!=nil{return h,e}
  if e:=h.ValidateBasic(doc.ChainID);e!=nil{return h,e}
  if !bytes.Equal(h.ValidatorsHash,set.Hash())||!bytes.Equal(h.NextValidatorsHash,set.Hash())||!bytes.Equal(h.Hash(),h.Commit.BlockID.Hash){return h,fmt.Errorf("EVM validator set mismatch")}
  return h,set.VerifyCommit(doc.ChainID,h.Commit.BlockID,h.Height,h.Commit)
 }
 h,e:=decode(first);if e!=nil{return empty,empty,e}
 next,e:=decode(following);if e!=nil{return empty,empty,e}
 if h.Height<2||h.Height==int64(1<<63-1)||next.Height!=h.Height+1||!next.LastBlockID.Equals(h.Commit.BlockID)||!bytes.Equal(next.LastCommitHash,h.Commit.Hash())||!next.Time.After(h.Time)||len(next.AppHash)!=32{return empty,empty,fmt.Errorf("EVM adjacent header linkage")}
 return h,next,nil
}
