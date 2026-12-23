package keeper

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "regexp"
 "time"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmttypes "github.com/cometbft/cometbft/types"
)

// A portable proof, not a trust root. The exact local Genesis file and
// its independently retained pin must be supplied to the verifier.
type LocalNativeProof struct {
 Schema,GenesisSHA256 string
 First,Following json.RawMessage
 Memberships MonetaryStateProof
}
type LocalNativeVerified struct {
 Schema,Network,GenesisSHA256,BlockHash,FollowingBlockHash,AppHash,FollowingTime string
 Height int64
 Amounts map[string]string
 MembershipsVerified int
 HeldClaimsVerified,IndependentOperatorsAuthenticated,ProductionAuthorized bool
}

var localProofNetwork=regexp.MustCompile("^inpinity-local-[a-f0-9]{24}$")

var fourProofNetwork=regexp.MustCompile("^inpinity-testnet-review-[a-f0-9]{12}$")

func VerifyLocalNativeProof(genesis []byte,pin string,b LocalNativeProof)(LocalNativeVerified,error){
 return verifyFixedNativeProof(genesis,pin,b,false)
}
// VerifyFourNativeProof verifies a fixed equal-power review set only.
// This is not a dynamic light client, operator identity or freshness proof.
func VerifyFourNativeProof(genesis []byte,pin string,b LocalNativeProof)(LocalNativeVerified,error){
 return verifyFixedNativeProof(genesis,pin,b,true)
}
func verifyFixedNativeProof(genesis []byte,pin string,b LocalNativeProof,four bool)(LocalNativeVerified,error){
 var out LocalNativeVerified
 sum:=sha256.Sum256(genesis)
 if len(genesis)==0||len(genesis)>64*1024*1024||hex.EncodeToString(sum[:])!=pin||
  b.Schema!="inpinity.local-native-proof.v1"||b.GenesisSHA256!=pin{
  return out,fmt.Errorf("local proof genesis pin mismatch")
 }
 doc,err:=cmttypes.GenesisDocFromJSON(genesis);if err!=nil{return out,err}
 count:=1;pattern:=localProofNetwork
 if four{count=4;pattern=fourProofNetwork}
 if !pattern.MatchString(doc.ChainID)||doc.InitialHeight!=1||len(doc.Validators)!=count{return out,fmt.Errorf("fixed local genesis set required")}
 // Never accept a validator set from the observation.
 list:=[]*cmttypes.Validator{};seen:=map[string]bool{}
 for _,v:=range doc.Validators{
  if v.PubKey==nil||v.Power!=1||!bytes.Equal(v.Address,v.PubKey.Address())||seen[string(v.Address)]{return out,fmt.Errorf("genesis validator identity")}
  seen[string(v.Address)]=true;list=append(list,cmttypes.NewValidator(v.PubKey,1))
 }
 vals:=cmttypes.NewValidatorSet(list)
 decode:=func(raw json.RawMessage)(cmttypes.SignedHeader,error){
  var h cmttypes.SignedHeader
  if len(raw)==0||len(raw)>128*1024{return h,fmt.Errorf("signed header size")}
  if err:=cmtjson.Unmarshal(raw,&h);err!=nil{return h,err}
  if err:=h.ValidateBasic(doc.ChainID);err!=nil{return h,err}
  if !bytes.Equal(h.ValidatorsHash,vals.Hash())||!bytes.Equal(h.NextValidatorsHash,vals.Hash()){
   return h,fmt.Errorf("local fixed validator set mismatch")
  }
  return h,vals.VerifyCommit(doc.ChainID,h.Commit.BlockID,h.Height,h.Commit)
 }
 h,err:=decode(b.First);if err!=nil{return out,err}
 next,err:=decode(b.Following);if err!=nil{return out,err}
 if h.Height<2||h.Height==int64(1<<63-1)||next.Height!=h.Height+1||
  !next.LastBlockID.Equals(h.Commit.BlockID)||!bytes.Equal(next.LastCommitHash,h.Commit.Hash())||
  !next.Time.After(h.Time)||len(next.AppHash)!=32{
  return out,fmt.Errorf("local adjacent header linkage")
 }
 s,err:=VerifyNativeMonetaryMemberships(next.AppHash,Config{ChainID:doc.ChainID,Denom:"uinpi",Root:GenesisRoot,StartHeight:2},h.Height,b.Memberships)
 if err!=nil{return out,err}
 out=LocalNativeVerified{Schema:"inpinity.local-native-verified.v1",Network:doc.ChainID,GenesisSHA256:pin,
  BlockHash:hex.EncodeToString(h.Hash()),FollowingBlockHash:hex.EncodeToString(next.Hash()),
  AppHash:hex.EncodeToString(next.AppHash),FollowingTime:next.Time.UTC().Format(time.RFC3339Nano),Height:h.Height,
  Amounts:map[string]string{"Gross":s.Gross.String(),"RegularBurned":s.RegularBurned.String(),
   "ExternalBurned":s.ExternalBurned.String(),"Net":s.Net.String(),"ActualSupply":s.ActualSupply.String(),
   "RarityReserve":s.RarityReserve.String()},MembershipsVerified:3}
 if four{out.Schema="inpinity.four-native-verified.v1"}
 return out,nil
}
