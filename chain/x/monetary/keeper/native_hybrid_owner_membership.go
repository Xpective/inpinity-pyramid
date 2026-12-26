package keeper

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Exact owning-state shape of the existing private SDK writer. This is
// not an installed production module or a new claim authority.
const NativeHybridOwnerReviewStore="native_hybrid_writer_review"
func NativeHybridOwnerReviewKey()[]byte{return []byte("owner-state")}
type NativeHybridOwnerState struct{
 Book monetary.HybridOwnerBook
 Funding monetary.LiquidityFundingState
 Nonce uint64
}
type NativeHybridMembershipReview struct{
 State NativeHybridOwnerState
 Liquidity monetary.NativeCustodySource
 Vault monetary.NativeVaultCustodyReview
 Checkpoint monetary.NativeCheckpointReview
 Pin string
}

// Derive every open liability from the exact complete owning row and
// prove its backing against the independently authenticated SAME root.
// Validate the actual budget and restricted allocation buckets as well.
// The host supplies the independent policy, account identities and
// expected ordinal. The fixed store/key cannot be selected by an RPC.
// No other module's liabilities, LP lock, historical funding source,
// risk admission or production authority is inferred from this proof.
func VerifyNativeHybridOwnerMembership(id monetary.NativeCheckpointIdentity,bankProof NativeBankEvidence,row MonetaryStateValue,policy monetary.LiquidityPolicyManifest,policyPin string,accounts monetary.NativeVaultAccounts,ordinal uint64)(NativeHybridMembershipReview,error){
 var empty NativeHybridMembershipReview
 bank,err:=VerifyNativeCustodyBank(id,bankProof);if err!=nil{return empty,err}
 root,err:=hex.DecodeString(id.AppHash);if err!=nil{return empty,err}
 if err=VerifyReviewMembership(root,NativeHybridOwnerReviewStore,NativeHybridOwnerReviewKey(),row);err!=nil{return empty,err}
 var state NativeHybridOwnerState
 if err=json.Unmarshal(row.Value,&state);err!=nil{return empty,err}
 raw,err:=json.Marshal(state)
 if err!=nil||!bytes.Equal(raw,row.Value)||state.Nonce!=uint64(len(state.Book.Operations))+1{return empty,fmt.Errorf("native hybrid owner encoding or nonce")}
 actual:=bank.Balances[accounts.Hybrid];if actual==""{actual="0"}
 claims,err:=monetary.ReviewHybridOwnerBook(state.Book,policyPin,accounts.Hybrid,policy.Budget,state.Funding.Budget,actual);if err!=nil{return empty,err}
 h:=sha256.Sum256(row.Value)
 point:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:claims,ModuleStateHash:hex.EncodeToString(h[:])}}
 pin,err:=monetary.NativeCheckpointPin(point);if err!=nil{return empty,err}
 vault,err:=monetary.ReviewNativeVaultCustody(point,pin,policy,policyPin,accounts,state.Funding,ordinal);if err!=nil{return empty,err}
 return NativeHybridMembershipReview{State:state,Liquidity:monetary.NativeCustodySource{Identity:id,Module:"liquidity",Claims:claims},Vault:vault,Checkpoint:point,Pin:pin},nil
}
