package keeper

import(
 "crypto/sha256"
 "encoding/hex"
 "testing"
 "time"

 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
 cmttypes "github.com/cometbft/cometbft/types"
 "github.com/cometbft/cometbft/version"
 "github.com/stretchr/testify/require"
)

func TestDynamicHeaderRotationReview(t *testing.T){
 chain:="dynamic-economic-review"
 stamp:=time.Unix(1700000000,0).UTC()
 hash:=func(s string)[]byte{x:=sha256.Sum256([]byte(s));return x[:]}
 keys:=map[string]cmttypes.PrivValidator{}
 set:=func(powers ...int64)*cmttypes.ValidatorSet{
  vals:=[]*cmttypes.Validator{}
  for _,power:=range powers{
   key:=cmttypes.NewMockPV();pub,err:=key.GetPubKey();require.NoError(t,err)
   keys[string(pub.Address())]=key
   vals=append(vals,cmttypes.NewValidator(pub,power))
  }
  return cmttypes.NewValidatorSet(vals)
 }
 old,next:=set(1,1,1,1),set(3,2,2,1,1)
 makeStep:=func(height int64,at time.Time,vals,future *cmttypes.ValidatorSet,prior *cmttypes.SignedHeader)DynamicHeaderStep{
  h:=&cmttypes.Header{Version:cmtversion.Consensus{Block:version.BlockProtocol},ChainID:chain,Height:height,Time:at,
   ValidatorsHash:vals.Hash(),NextValidatorsHash:future.Hash(),AppHash:hash(at.String()),ProposerAddress:vals.Proposer.Address}
  if prior!=nil{h.LastBlockID=prior.Commit.BlockID;h.LastCommitHash=prior.Commit.Hash()}
  id:=cmttypes.BlockID{Hash:h.Hash(),PartSetHeader:cmttypes.PartSetHeader{Total:1,Hash:hash("parts"+at.String())}}
  votes:=cmttypes.NewVoteSet(chain,height,0,cmtproto.PrecommitType,vals)
  signers:=make([]cmttypes.PrivValidator,0,len(vals.Validators))
  for _,v:=range vals.Validators{signers=append(signers,keys[string(v.Address)])}
  commit,err:=cmttypes.MakeExtCommit(id,height,0,votes,signers,at,false);require.NoError(t,err)
  return DynamicHeaderStep{Header:&cmttypes.SignedHeader{Header:h,Commit:commit.ToCommit()},Validators:vals.Validators}
 }
 a:=makeStep(10,stamp,old,next,nil)
 b:=makeStep(11,stamp.Add(time.Second),next,next,a.Header)
 c:=makeStep(12,stamp.Add(2*time.Second),next,next,b.Header)
 anchor:=DynamicHeaderAnchor{ChainID:chain,GenesisHash:hex.EncodeToString(hash("genesis")),HeaderHash:hex.EncodeToString(a.Header.Hash()),Height:10}
 policy:=DynamicHeaderPolicy{AsOf:stamp.Add(3*time.Second),TrustPeriod:time.Hour,UnbondingPeriod:24*time.Hour,MaxClockDrift:time.Second,MinStateHeight:11}
 steps:=[]DynamicHeaderStep{a,b,c}
 got,err:=VerifyDynamicHeaderWindow(anchor,policy,11,steps);require.NoError(t,err);require.Equal(t,int64(11),got.StateHeight);require.Equal(t,hex.EncodeToString(c.Header.AppHash),got.AppHash)
 bad:=policy;bad.AsOf=stamp.Add(time.Hour);_,err=VerifyDynamicHeaderWindow(anchor,bad,11,steps);require.Error(t,err)
 bad=policy;bad.AsOf=stamp;_,err=VerifyDynamicHeaderWindow(anchor,bad,11,steps);require.Error(t,err)
 bad=policy;bad.MinStateHeight=12;_,err=VerifyDynamicHeaderWindow(anchor,bad,11,steps);require.Error(t,err)
 wrong:=anchor;wrong.HeaderHash=hex.EncodeToString(hash("other"));_,err=VerifyDynamicHeaderWindow(wrong,policy,11,steps);require.Error(t,err)
 changed:=append([]DynamicHeaderStep(nil),steps...);changed[1].Validators=old.Validators;_,err=VerifyDynamicHeaderWindow(anchor,policy,11,changed);require.Error(t,err)
 changed=append([]DynamicHeaderStep(nil),steps...);changed[1].Header=nil;_,err=VerifyDynamicHeaderWindow(anchor,policy,11,changed);require.Error(t,err)
 _,err=VerifyDynamicHeaderWindow(anchor,policy,11,[]DynamicHeaderStep{a,c});require.Error(t,err)
 // A self-signed new set with valid signatures cannot replace the
 // NextValidatorsHash authenticated by the retained old header.
 rogue:=set(1,1,1)
 evil:=makeStep(11,stamp.Add(time.Second),rogue,rogue,a.Header)
 evilNext:=makeStep(12,stamp.Add(2*time.Second),rogue,rogue,evil.Header)
 _,err=VerifyDynamicHeaderWindow(anchor,policy,11,[]DynamicHeaderStep{a,evil,evilNext});require.Error(t,err)
}
