package keeper

import (
 "encoding/hex"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestSignedRegistrationPositionValidationAndUniqueness(t *testing.T){
 owner:=hex.EncodeToString(alice)
 origin:=access.LaunchOrigin{Kind:access.OriginPublic,ChainID:network,GenesisHash:strings.Repeat("a",64),Owner:owner,Project:"pitrone",At:1,Height:2}
 intent:=access.LaunchIntent{Terms:access.LaunchTerms{Origin:origin,Subdenom:"pitrone",Denom:"factory/"+owner+"/pitrone",Cap:"1000",Decimals:6,Operation:operation(81),ValidUntilHeight:20},FundingRef:operation(82),ApprovalRef:operation(83)}
 pin,e:=access.LaunchIntentPin(intent);require.NoError(t,e)
 pos:=SignedRegistrationPosition{Version:SignedRegistrationVersion,ChainID:network,GenesisHash:origin.GenesisHash,TxHash:operation(84),Actor:owner,IntentPin:pin,Height:10}
 s:=State{Schema:PublicSchema,ChainID:network}
 p:=LaunchFundingReceipt{Intent:intent,Allocation:access.NativeFundingAllocation{TxHash:operation(85)},Registration:&pos}
 r:=Receipt{Action:"register",Height:10,Actor:owner,Funding:&p}
 require.NoError(t,validateSignedRegistrationPosition(s,r))
 for _,change:=range []func(*SignedRegistrationPosition){
  func(x *SignedRegistrationPosition){x.Version="other"},
  func(x *SignedRegistrationPosition){x.ChainID="other"},
  func(x *SignedRegistrationPosition){x.GenesisHash=operation(86)},
  func(x *SignedRegistrationPosition){x.TxHash=operation(85)},
  func(x *SignedRegistrationPosition){x.TxHash=strings.Repeat("0",64)},
  func(x *SignedRegistrationPosition){x.Actor=hex.EncodeToString(bob)},
  func(x *SignedRegistrationPosition){x.IntentPin=operation(87)},
  func(x *SignedRegistrationPosition){x.Height++},
  func(x *SignedRegistrationPosition){x.MsgIndex=1<<63},
 }{
  bad:=pos;change(&bad)
  candidate:=p;candidate.Registration=&bad
  rr:=r;rr.Funding=&candidate
  require.Error(t,validateSignedRegistrationPosition(s,rr))
 }
 seen:=map[string]bool{}
 require.NoError(t,addFundingRefs(seen,&p))
 // New funding and approval refs do not make a used execution position fresh.
 for _,change:=range []func(*SignedRegistrationPosition){
  func(x *SignedRegistrationPosition){x.Height++;x.TxIndex++},
  func(x *SignedRegistrationPosition){x.TxHash=operation(90)},
 }{
  other:=pos;change(&other)
  second:=p;second.Registration=&other
  second.Intent.FundingRef=operation(88);second.Intent.ApprovalRef=operation(89)
  local:=map[string]bool{};for k,v:=range seen{local[k]=v}
  require.ErrorContains(t,addFundingRefs(local,&second),"position already consumed")
 }
}
