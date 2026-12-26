package replay

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const OwnerArchiveFixtureStore="native_hybrid_writer_review"

func OwnerArchiveCommitmentKey()[]byte{return []byte("owner-archive-commitment/v1")}

// Commit the prior source checkpoint and retained archive binding in the
// following state. The source must already be independently authenticated.
// Never include the as-yet unknown destination AppHash in stored bytes.
func OwnerArchiveCommitmentBytes(source monetary.NativeCheckpointReview,b OwnerArchiveCheckpoint)([]byte,error){
 pin,err:=OwnerArchiveCheckpointPin(source,b);if err!=nil{return nil,err}
 return json.Marshal(struct{
  Source monetary.NativeCheckpointIdentity
  Binding OwnerArchiveCheckpoint
  BindingPin string
 }{source.BankIdentity,b,pin})
}

// VerifyOwnerArchiveCommitmentAtState verifies the exact fixture store
// membership under an independently authenticated following state root.
// It proves the commitment was stored, not that the full archive exists,
// signer authority, correct archive generation or a production writer.
func VerifyOwnerArchiveCommitmentAtState(source monetary.NativeCheckpointReview,b OwnerArchiveCheckpoint,id monetary.NativeCheckpointIdentity,row money.MonetaryStateValue)error{
 raw,err:=OwnerArchiveCommitmentBytes(source,b);if err!=nil{return err}
 origin:=source.BankIdentity
 if origin.StateHeight>=int64(1<<63-1)||id.StateHeight!=origin.StateHeight+1||id.ChainID!=origin.ChainID||id.GenesisHash!=origin.GenesisHash||id.AppHash==origin.AppHash{return fmt.Errorf("owner archive state continuity")}
 root,err:=hex.DecodeString(id.AppHash)
 if err!=nil||len(root)!=32||hex.EncodeToString(root)!=id.AppHash||bytes.Equal(root,make([]byte,32)){return fmt.Errorf("owner archive root")}
 if !bytes.Equal(raw,row.Value){return fmt.Errorf("owner archive commitment bytes")}
 return money.VerifyReviewMembership(root,OwnerArchiveFixtureStore,OwnerArchiveCommitmentKey(),row)
}

// Compose the existing upstream adjacent signed-header verifier with
// membership. Host supplies the independently retained trust anchor,
// clock and source checkpoint. No witness selection or fork handling.
func VerifyDynamicOwnerArchiveCommitment(source monetary.NativeCheckpointReview,b OwnerArchiveCheckpoint,a money.DynamicHeaderAnchor,p money.DynamicHeaderPolicy,steps []money.DynamicHeaderStep,row money.MonetaryStateValue)(monetary.NativeCheckpointIdentity,error){
 var empty monetary.NativeCheckpointIdentity
 origin:=source.BankIdentity
 if origin.StateHeight>=int64(1<<63-1)||a.Height!=origin.StateHeight+1||len(steps)!=2{return empty,fmt.Errorf("owner archive signed window")}
 id,err:=money.VerifyDynamicHeaderWindow(a,p,origin.StateHeight+1,steps);if err!=nil{return empty,err}
 if hex.EncodeToString(steps[0].Header.AppHash)!=origin.AppHash{return empty,fmt.Errorf("owner archive source root")}
 if err=VerifyOwnerArchiveCommitmentAtState(source,b,id,row);err!=nil{return empty,err}
 return id,nil
}
