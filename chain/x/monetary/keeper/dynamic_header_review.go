package keeper

import (
 "bytes"
 "encoding/hex"
 "fmt"
 "time"

 "github.com/cometbft/cometbft/light"
 cmttypes "github.com/cometbft/cometbft/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Host-retained weak-subjectivity checkpoint, not a peer's observation.
// UnbondingPeriod, AsOf and MinStateHeight must come from trusted policy
// and local clock/retained state. Genesis binds the external chain identity.
type DynamicHeaderAnchor struct{
 ChainID,GenesisHash,HeaderHash string
 Height int64
}
type DynamicHeaderPolicy struct{
 AsOf time.Time
 TrustPeriod,UnbondingPeriod,MaxClockDrift time.Duration
 MinStateHeight int64
}
type DynamicHeaderStep struct{
 Header *cmttypes.SignedHeader
 Validators []*cmttypes.Validator
}

func reviewDynamicSet(rows []*cmttypes.Validator)(*cmttypes.ValidatorSet,error){
 if len(rows)<1||len(rows)>100{return nil,fmt.Errorf("validator roster bound")}
 vals:=make([]*cmttypes.Validator,0,len(rows))
 seen:=map[string]bool{}
 var total int64
 for _,v:=range rows{
  if v==nil||v.PubKey==nil{return nil,fmt.Errorf("nil validator")}
  if err:=v.ValidateBasic();err!=nil{return nil,err}
  if !bytes.Equal(v.Address,v.PubKey.Address())||seen[string(v.Address)]||v.VotingPower<=0||v.VotingPower>cmttypes.MaxTotalVotingPower-total{return nil,fmt.Errorf("validator identity or power")}
  seen[string(v.Address)]=true;total+=v.VotingPower
  vals=append(vals,cmttypes.NewValidator(v.PubKey,v.VotingPower))
 }
 return cmttypes.NewValidatorSet(vals),nil
}

// VerifyDynamicHeaderWindow uses upstream CometBFT VerifyAdjacent for
// every consecutive header. No skipping, untrusted initial bootstrap,
// fork detection, witness network, automatic trust renewal or live IBC
// client mutation. Return state H only from authenticated header H+1.
// A caller must persist a successful new anchor monotonically itself.
func VerifyDynamicHeaderWindow(a DynamicHeaderAnchor,p DynamicHeaderPolicy,target int64,steps []DynamicHeaderStep)(monetary.NativeCheckpointIdentity,error){
 var empty monetary.NativeCheckpointIdentity
 if a.ChainID==""||len(a.ChainID)>50||!validBurnID(a.GenesisHash)||!validBurnID(a.HeaderHash)||
  a.GenesisHash==fmt.Sprintf("%064d",0)||a.HeaderHash==fmt.Sprintf("%064d",0)||
  a.Height<2||a.Height>int64(1<<63-1)-256||p.AsOf.IsZero()||p.TrustPeriod<=0||p.UnbondingPeriod<=p.TrustPeriod||
  p.MaxClockDrift<=0||p.MaxClockDrift>time.Minute||p.MinStateHeight<1||target<p.MinStateHeight||
  len(steps)<2||len(steps)>256||target!=a.Height+int64(len(steps))-2{return empty,fmt.Errorf("dynamic header policy/window")}
 var previous *cmttypes.SignedHeader
 for i,s:=range steps{
  h:=s.Header
  if h==nil||h.Header==nil||h.Commit==nil||h.Height!=a.Height+int64(i)||len(h.Commit.Signatures)>100||
   len(h.AppHash)!=32||len(h.ValidatorsHash)!=32||len(h.NextValidatorsHash)!=32{return empty,fmt.Errorf("dynamic header shape")}
  if err:=h.ValidateBasic(a.ChainID);err!=nil{return empty,err}
  vals,err:=reviewDynamicSet(s.Validators);if err!=nil{return empty,err}
  if !bytes.Equal(vals.Hash(),h.ValidatorsHash)||!bytes.Equal(h.Hash(),h.Commit.BlockID.Hash){return empty,fmt.Errorf("dynamic header commitment")}
  if !h.Time.Before(p.AsOf.Add(p.MaxClockDrift))||light.HeaderExpired(h,p.TrustPeriod,p.AsOf){return empty,fmt.Errorf("dynamic header expired or future")}
  if i==0{
   if hex.EncodeToString(h.Hash())!=a.HeaderHash{return empty,fmt.Errorf("dynamic header anchor mismatch")}
   if err=vals.VerifyCommit(a.ChainID,h.Commit.BlockID,h.Height,h.Commit);err!=nil{return empty,err}
  }else{
   if !h.LastBlockID.Equals(previous.Commit.BlockID)||!bytes.Equal(h.LastCommitHash,previous.Commit.Hash()){return empty,fmt.Errorf("dynamic adjacent commit linkage")}
   if err=light.VerifyAdjacent(previous,h,vals,p.TrustPeriod,p.AsOf,p.MaxClockDrift);err!=nil{return empty,err}
  }
  previous=h
 }
 return monetary.NativeCheckpointIdentity{ChainID:a.ChainID,GenesisHash:a.GenesisHash,StateHeight:target,AppHash:hex.EncodeToString(previous.AppHash)},nil
}
