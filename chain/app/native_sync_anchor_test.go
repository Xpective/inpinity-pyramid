//go:build native_network_review

package app

import(
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "time"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmttypes "github.com/cometbft/cometbft/types"
)

type nativeSyncWitness struct{
 NodeID string
 Header json.RawMessage
}
type nativeSyncAnchor struct{
 Schema,Network,GenesisSHA256,TrustHash,AppHash,TrustTime string
 TrustHeight int64
 Witnesses int
 P2PStateSyncVerified,IndependentOperatorsAuthenticated,ProductionAuthorized bool
}

// This prepares a trust anchor only. It never writes config or starts a
// follower. The fixed Genesis set must sign every witness header. This
// is not a general light client for evolving validator sets.
func nativeStateSyncAnchor(genesis []byte,pin string,expectedHeight int64,expectedHash string,witnesses []nativeSyncWitness,now time.Time)(nativeSyncAnchor,error){
 var out nativeSyncAnchor
 if len(genesis)==0||len(genesis)>64*1024*1024||reviewSHA(genesis)!=pin||expectedHeight<2||
  !localPinPattern.MatchString(expectedHash)||len(witnesses)<2||len(witnesses)>4{return out,fmt.Errorf("state sync anchor identity")}
 doc,err:=cmttypes.GenesisDocFromJSON(genesis);if err!=nil{return out,err}
 if (doc.ChainID!=nativeReleaseNetwork&&!nativeTestnetReviewPattern.MatchString(doc.ChainID))||doc.InitialHeight!=1||len(doc.Validators)!=4{return out,fmt.Errorf("state sync review genesis")}
 list:=[]*cmttypes.Validator{};signers:=map[string]bool{}
 for _,v:=range doc.Validators{
  if v.PubKey==nil||v.Power!=1||!bytes.Equal(v.Address,v.PubKey.Address())||signers[string(v.Address)]{return out,fmt.Errorf("state sync genesis validators")}
  signers[string(v.Address)]=true;list=append(list,cmttypes.NewValidator(v.PubKey,1))
 }
 vals:=cmttypes.NewValidatorSet(list);seen:=map[string]bool{}
 for _,w:=range witnesses{
  raw,e:=hex.DecodeString(w.NodeID)
  if e!=nil||len(raw)!=20||hex.EncodeToString(raw)!=w.NodeID||seen[w.NodeID]||len(w.Header)==0||len(w.Header)>128*1024{return out,fmt.Errorf("state sync witness identity")}
  seen[w.NodeID]=true
  var h cmttypes.SignedHeader
  if err=cmtjson.Unmarshal(w.Header,&h);err!=nil{return out,err}
  if err=h.ValidateBasic(doc.ChainID);err!=nil{return out,err}
  if h.Height!=expectedHeight||hex.EncodeToString(h.Hash())!=expectedHash||
   !bytes.Equal(h.ValidatorsHash,vals.Hash())||!bytes.Equal(h.NextValidatorsHash,vals.Hash())||len(h.AppHash)!=32||
   now.Sub(h.Time)>time.Hour||h.Time.After(now.Add(2*time.Second)){return out,fmt.Errorf("state sync signed anchor mismatch")}
  if err=vals.VerifyCommit(doc.ChainID,h.Commit.BlockID,h.Height,h.Commit);err!=nil{return out,err}
  app:=hex.EncodeToString(h.AppHash);stamp:=h.Time.UTC().Format(time.RFC3339Nano)
  if out.TrustHeight!=0&&(out.AppHash!=app||out.TrustTime!=stamp){return out,fmt.Errorf("state sync witness disagreement")}
  out=nativeSyncAnchor{Schema:"inpinity.native-state-sync-anchor.study.v1",Network:doc.ChainID,GenesisSHA256:pin,
   TrustHash:expectedHash,AppHash:app,TrustTime:stamp,TrustHeight:expectedHeight,Witnesses:len(witnesses)}
 }
 return out,nil
}
