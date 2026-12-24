package store

import (
 "fmt"
 "encoding/hex"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

const PublicCharterReviewVersion="inpinity.creator.public-charter.review.v1"

// PublicCharterReview is a detached, zero-supply candidate, not an
// installed charter or permission. Public identity is explicit and has
// no claim reference. Existing Pyramid reservation encoding is unchanged.
type PublicCharterReview struct {
 Version,TermsPin,IntentPin string
 Origin access.LaunchOrigin
 Record factory.Record
 Funding DraftFundingRecord
 Height int64
}

// publicNamespaceAvailable protects the existing global bound project
// namespace and denomination history, including unbound reservations.
// A wallet-scoped draft alone does not reserve anything.
func publicNamespaceAvailable(g Genesis,project,denom string)error{
 d,e:=g.directory();if e!=nil{return e}
 if d.projects[project]!=nil||d.denoms[denom]!=""||g.Evidence.Unavailable[denom]{
  return fmt.Errorf("occupied or retired creator namespace")
 }
 if _,ok:=g.Registry.ByDenom[denom];ok{return fmt.Errorf("occupied creator reservation")}
 for _,row:=range g.PublicCharters{t:=row.Intent.Terms;if t.Origin.Project==project||t.Denom==denom{return fmt.Errorf("occupied public charter namespace")}}
 return nil
}

// ReviewPublicCharter binds the original public draft and its actual
// dedicated BankKeeper observation to exact independently signed terms.
// cfg and authorities are trusted host policy, NOT message fields.
// Caller must supply the authenticated wallet and trusted SDK state.
// This is read-only: no lifetime admission, bank denomination availability,
// durable consumption, state transition or mint permission is granted.
func(s Store) ReviewPublicCharter(ctx sdk.Context,cfg DraftFundingConfig,actor sdk.AccAddress,intent access.LaunchIntent,
 authorities LaunchEvidenceAuthorities,funding,approval SignedLaunchEvidence)(PublicCharterReview,error){
 var empty PublicCharterReview
 if len(actor)!=20||ctx.ChainID()!=cfg.ChainID||ctx.BlockHeight()<=0||
  intent.Terms.Origin.Kind!=access.OriginPublic||intent.Terms.Origin.Owner!=hex.EncodeToString(actor){
  return empty,fmt.Errorf("invalid public charter context")
 }
 t:=intent.Terms
 row,e:=s.ReviewDraftFunding(ctx,cfg,actor,t.Origin.Project,intent.FundingRef);if e!=nil{return empty,e}
 if e=access.MatchLaunchOrigin(row.Origin,t.Origin);e!=nil{return empty,e}
 expected:=intent
 expected.Terms.Origin=row.Origin
 expected.FundingRef=row.ID
 height:=uint64(ctx.BlockHeight())
 if e=access.MatchLaunchIntent(expected,intent,height);e!=nil{return empty,e}
 if funding.Statement.ObservedHeight<row.Allocation.Height{return empty,fmt.Errorf("funding attestation predates transfer")}
 if e=access.ReviewNativeFundingAllocation(row.Allocation,row.Allocation,expected,hex.EncodeToString(cfg.Destination),cfg.Minimum,height);e!=nil{return empty,e}
 if e=ReviewSignedLaunchEvidence(expected,height,authorities,funding,approval);e!=nil{return empty,e}
 record:=factory.Record{Denom:t.Denom,Creator:row.Origin.Owner,Subdenom:t.Subdenom,Decimals:t.Decimals,Cap:t.Cap,GrossMinted:"0",Burned:"0"}
 if e=factory.ValidateRecord(record,"0");e!=nil{return empty,e}
 g,e:=s.load(ctx);if e!=nil{return empty,e}
 if e=publicNamespaceAvailable(g,t.Origin.Project,t.Denom);e!=nil{return empty,e}
 terms,e:=access.LaunchTermsPin(t);if e!=nil{return empty,e}
 pin,e:=access.LaunchIntentPin(expected);if e!=nil{return empty,e}
 return PublicCharterReview{Version:PublicCharterReviewVersion,TermsPin:terms,IntentPin:pin,Origin:row.Origin,Record:record,Funding:row,Height:ctx.BlockHeight()},nil
}
