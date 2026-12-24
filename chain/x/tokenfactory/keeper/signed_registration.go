package keeper

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

const SignedRegistrationVersion="inpinity.tokenfactory.signed-registration.fixture.v1"

// SignedRegistrationPosition is a consensus execution observation from
// the trusted ante-authenticated SDK fixture context. It is not a
// standalone signature, transaction inclusion or finality proof.
type SignedRegistrationPosition struct {
 Version,ChainID,GenesisHash,TxHash,Actor,IntentPin string
 Height,TxIndex,MsgIndex uint64
}

func signedRegistrationPosition(ctx sdk.Context,actor sdk.AccAddress,intent access.LaunchIntent)(SignedRegistrationPosition,error){
 var empty SignedRegistrationPosition
 if ctx.ExecMode()!=sdk.ExecModeFinalize||ctx.BlockHeight()<=0||
  ctx.TxIndex()<0||ctx.MsgIndex()<0||len(ctx.TxBytes())==0||len(actor)!=20||
  intent.Terms.Origin.Kind!=access.OriginPublic||
  ctx.ChainID()!=intent.Terms.Origin.ChainID||hex.EncodeToString(actor)!=intent.Terms.Origin.Owner{
  return empty,fmt.Errorf("invalid signed registration context")
 }
 pin,e:=access.LaunchIntentPin(intent);if e!=nil{return empty,e}
 if e=access.MatchLaunchIntent(intent,intent,uint64(ctx.BlockHeight()));e!=nil{return empty,e}
 tx:=sha256.Sum256(ctx.TxBytes())
 return SignedRegistrationPosition{Version:SignedRegistrationVersion,ChainID:ctx.ChainID(),
  GenesisHash:intent.Terms.Origin.GenesisHash,TxHash:hex.EncodeToString(tx[:]),Actor:hex.EncodeToString(actor),
  IntentPin:pin,Height:uint64(ctx.BlockHeight()),TxIndex:uint64(ctx.TxIndex()),MsgIndex:uint64(ctx.MsgIndex())},nil
}

func validateSignedRegistrationPosition(s State,r Receipt)error{
 p:=r.Funding
 if p==nil||p.Registration==nil{return fmt.Errorf("missing signed registration position")}
 v:=p.Registration
 pin,e:=access.LaunchIntentPin(p.Intent);if e!=nil{return e}
 if s.Schema!=PublicSchema||r.Action!="register"||r.Height<=0||
  v.Version!=SignedRegistrationVersion||v.ChainID!=s.ChainID||v.GenesisHash!=p.Intent.Terms.Origin.GenesisHash||
  !operationPattern.MatchString(v.TxHash)||v.TxHash==strings.Repeat("0",64)||v.TxHash==p.Allocation.TxHash||
  v.Actor!=r.Actor||v.IntentPin!=pin||v.Height!=uint64(r.Height)||
  v.TxIndex>uint64(1<<63-1)||v.MsgIndex>uint64(1<<63-1){
  return fmt.Errorf("signed registration position mismatch")
 }
 return nil
}

// Independent uniqueness checks in the existing factory receipt index:
// a message cannot produce two registrations, even under different
// operation references. No new ledger is required.
func signedRegistrationKeys(v SignedRegistrationPosition)[]string{
 return []string{
  fmt.Sprintf("registration/tx/%s/%s/%s/%d",v.ChainID,v.GenesisHash,v.TxHash,v.MsgIndex),
  fmt.Sprintf("registration/block/%s/%s/%d/%d/%d",v.ChainID,v.GenesisHash,v.Height,v.TxIndex,v.MsgIndex),
 }
}

// RegisterSignedPublicFixture is the adapter for an ante-authenticated
// SDK message handler, never for a caller-supplied execution position.
// Legacy host-only fixture registration retains its absent-field bytes.
func(k Keeper) RegisterSignedPublicFixture(ctx sdk.Context,source creator.Store,cfg creator.DraftFundingConfig,actor sdk.AccAddress,
 intent access.LaunchIntent,authorities creator.LaunchEvidenceAuthorities,funding,approval creator.SignedLaunchEvidence)(State,error){
 position,e:=signedRegistrationPosition(ctx,actor,intent);if e!=nil{return State{},e}
 return k.registerPublicFixture(ctx,source,cfg,actor,intent,authorities,funding,approval,&position)
}
