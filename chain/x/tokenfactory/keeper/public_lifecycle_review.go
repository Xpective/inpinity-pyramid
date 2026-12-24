package keeper

import (
 "encoding/hex"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

const PublicLifecycleReviewVersion="inpinity.tokenfactory.public-lifecycle.review.v1"

// PublicLifecycleReview is a read-only candidate for an isolated signed
// public project. No execution route accepts this plan as authority.
// Current public State/Execute still enforce zero supply and deny writes.
type PublicLifecycleReview struct{
 Version,Operation,RegistrationOperation,IntentPin string
 Height int64
 Plan policy.PublicLifecyclePlan
}

// ReviewPublicLifecycle resolves the actual installed Creator journal,
// original signed registration and bank state using the existing full
// cross-store audit. All inputs except the requested action/amount/actor
// are reconstructed; actor is a trusted host-authenticated identity.
// A later executable adapter must repeat checks within its own cache,
// not accept a detached review or plan from a message.
func(k Keeper) ReviewPublicLifecycle(ctx sdk.Context,source creator.Store,actor sdk.AccAddress,id,denom,action,units string)(PublicLifecycleReview,error){
 var empty PublicLifecycleReview
 if e:=k.begin(ctx,actor,id);e!=nil{return empty,e}
 if e:=sdk.ValidateDenom(denom);e!=nil{return empty,e}
 snapshot,e:=k.auditPublicSnapshot(ctx,source);if e!=nil{return empty,e}
 var launch *RegisteredLaunch
 for i:=range snapshot.launches{
  if snapshot.launches[i].State.Record.Denom==denom{launch=&snapshot.launches[i];break}
 }
 if launch==nil||launch.State.Schema!=PublicSchema||launch.Registration.Funding==nil||
  launch.Registration.Funding.Registration==nil{return empty,fmt.Errorf("signed public registration required")}
 var charter *creator.PublicCharterRecord
 for i:=range snapshot.charters{
  if snapshot.charters[i].Source.Intent.Terms.Denom==denom{charter=&snapshot.charters[i];break}
 }
 if charter==nil{return empty,fmt.Errorf("public charter required")}
 pin,e:=access.LaunchIntentPin(charter.Source.Intent);if e!=nil{return empty,e}
 if pin!=launch.Registration.Funding.Registration.IntentPin{return empty,fmt.Errorf("public lifecycle original intent mismatch")}
 // A launch intent's expiry limits registration, not historical receipt
 // validity. No new mint or bank permission is derived from this read.
 plan,e:=policy.PreviewPublicLifecycle(launch.State.Record,charter.Source.Controller,charter.Source.Status,
  hex.EncodeToString(actor),action,units,k.supply(ctx,denom).String(),k.bank.SpendableCoins(ctx,actor).AmountOf(denom).String())
 if e!=nil{return empty,e}
 return PublicLifecycleReview{Version:PublicLifecycleReviewVersion,Operation:id,RegistrationOperation:launch.Registration.Operation,
  IntentPin:pin,Height:ctx.BlockHeight(),Plan:plan},nil
}
