package replay

import (
 "encoding/hex"
 "crypto/sha256"
 "fmt"
 cmttypes "github.com/cometbft/cometbft/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const NativeEVMReplayFixtureStore="economic_evm_replay_fixture"

// VerifyNativeEVMReplayProof composes the existing pinned four-validator
// header/receipt/envelope verifier with an IAVL head proof and one sparse
// membership proof. The expected height/root/count come from the trusted
// coordinator's independent roster, not the proof. Only this disposable
// private fixture is admitted, not dynamic consensus or operator identity.
func VerifyNativeEVMReplayProof(genesis []byte,pin,tx string,height int64,root Hash,count uint64,receipt money.EVMReceiptProof,head money.MonetaryStateValue,path Proof)(Record,error){
 v,err:=money.VerifyNativeMonetaryEVMReceiptProof(genesis,pin,tx,receipt);if err!=nil{return Record{},err}
 if height!=v.Receipt.Height||count==0{return Record{},fmt.Errorf("economic replay height/count")}
 app,err:=hex.DecodeString(v.AppHash);if err!=nil{return Record{},err}
 if err=VerifyCompactRootMembership(app,NativeEVMReplayFixtureStore,root,count,head);err!=nil{return Record{},err}
 doc,err:=cmttypes.GenesisDocFromJSON(genesis);if err!=nil{return Record{},err}
 // Match the exact app-state pin used by the private runtime.
 sum:=sha256.Sum256(doc.AppState);g:=hex.EncodeToString(sum[:])
 record,err:=EVMReceiptRecord(v.Receipt.ChainID,g,receipt.Value);if err!=nil{return Record{},err}
 if !Verify(root,record,path){return Record{},fmt.Errorf("economic replay receipt membership")}
 return record,nil
}
