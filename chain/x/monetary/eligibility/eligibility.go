// Package eligibility checks candidate Rarity admission against a trusted
// committed-state resolver. The resolver is not implemented by a remote
// user, and these signatures are not transaction inclusion proofs.
package eligibility

import(
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"

 sdkmath "cosmossdk.io/math"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
const Domain="inpinity.rarity-admission.study.v1"
type Fund struct{
 Chain,Root,BlockHash,Policy string
 Height,Ordinal,Slot uint64
}
type Receipt struct{
 Fund Fund
 TxHash,Owner string
 TxIndex uint64
}
type Signed struct{Receipt Receipt;PublicKey,Signature []byte}
type Observed struct{
 Receipt Receipt
 Code uint32
 PaidFee sdkmath.Int
 FeeDenom string
 SingleAuthenticatedSigner bool
}
type Resolver interface{
 // Score must derive from verified immutable row data, never a request.
 Score(Fund)(uint32,error)
 // Transaction must come from committed execution evidence and authenticated
 // signer/fee accounting. No RPC event-attribute inference.
 Transaction(Fund,uint64)(Observed,error)
}
type Result struct{Owner,TxHash string;TxIndex uint64}
func canonical(s string,size int)bool{
 b,e:=hex.DecodeString(s);return e==nil&&len(b)==size&&hex.EncodeToString(b)==s
}
func (r Receipt) SignBytes()([]byte,error){
 f:=r.Fund
 if f.Chain==""||len(f.Chain)>128||!canonical(f.Root,32)||!canonical(f.BlockHash,32)||f.Policy!=rarity.PolicyV1||
 f.Height==0||f.Ordinal==0||f.Slot!=f.Ordinal||!canonical(r.Owner,20)||!canonical(r.TxHash,32){return nil,fmt.Errorf("invalid receipt")}
 return json.Marshal(struct{Domain string;Receipt Receipt}{Domain,r})
}
// Admit accepts at most one receipt per authenticated owner and tx. It
// does not prove common control or prevent Sybil identities. No award.
func Admit(resolver Resolver,expected Fund,denom string,minimum sdkmath.Int,claims []Signed)([]Result,error){
 if resolver==nil||expected.Ordinal==0||expected.Slot!=expected.Ordinal||minimum.IsNil()||!minimum.IsPositive()||denom==""||len(claims)==0||len(claims)>1000{return nil,fmt.Errorf("invalid admission")}
 score,err:=resolver.Score(expected);if err!=nil||score<=190||score>rarity.MaxScoreV1{return nil,fmt.Errorf("unverified or nonqualifying rarity")}
 seenOwner,seenTx:=map[string]bool{},map[string]bool{}
 seenIndex:=map[uint64]bool{}
 out:=make([]Result,0,len(claims))
 for _,c:=range claims{
  r:=c.Receipt
  if r.Fund!=expected||len(c.PublicKey)!=33||(c.PublicKey[0]!=2&&c.PublicKey[0]!=3)||len(c.Signature)!=64||
   seenOwner[r.Owner]||seenTx[r.TxHash]||seenIndex[r.TxIndex]{return nil,fmt.Errorf("duplicate or mismatched claim")}
  raw,err:=r.SignBytes();if err!=nil{return nil,err}
  key:=&secp256k1.PubKey{Key:c.PublicKey}
  if hex.EncodeToString(key.Address())!=r.Owner||!key.VerifySignature(raw,c.Signature){return nil,fmt.Errorf("invalid signer")}
  v,err:=resolver.Transaction(expected,r.TxIndex)
  if err!=nil||v.Receipt!=r||v.Code!=0||!v.SingleAuthenticatedSigner||v.FeeDenom!=denom||v.PaidFee.IsNil()||v.PaidFee.LT(minimum){return nil,fmt.Errorf("ineligible committed transaction")}
  seenOwner[r.Owner]=true;seenTx[r.TxHash]=true;seenIndex[r.TxIndex]=true
  out=append(out,Result{r.Owner,r.TxHash,r.TxIndex})
 }
 sort.Slice(out,func(i,j int)bool{return out[i].TxIndex<out[j].TxIndex})
 return out,nil
}
func FundEpoch(f Fund)uint64{if f.Ordinal==0{return 0};return monetary.Epoch(f.Ordinal)}
