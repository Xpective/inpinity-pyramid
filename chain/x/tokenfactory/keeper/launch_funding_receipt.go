package keeper

import (
 "encoding/hex"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

const LaunchFundingReceiptVersion="inpinity.tokenfactory.launch-funding.fixture.v1"

// LaunchFundingReceipt extends only a new registration receipt. Legacy
// receipt encoding is unchanged when Funding is absent. Stored attestations
// can be rechecked, but are not independent historical settlement proof.
type LaunchFundingReceipt struct{
 Version string
 Intent access.LaunchIntent
 Allocation access.NativeFundingAllocation
 Destination,Minimum string
 Authorities creator.LaunchEvidenceAuthorities
 Funding,Approval creator.SignedLaunchEvidence
 Registration *SignedRegistrationPosition `json:",omitempty"`
 Citizen *CitizenAdmission `json:",omitempty"`
}

// launchFundingSource is a host-injected, read-only isolated fixture port.
// A real implementation must independently reconstruct original project
// identity, exact terms, committed successful own-funds transfer, stable
// transfer position, approved policy and reviewer keys. No candidate,
// caller-provided digest/boolean or network IO may substitute for that.
// No production implementation or registered message uses this port.
type launchFundingSource interface{
 ResolveLaunchFunding(sdk.Context,sdk.AccAddress,string)(LaunchFundingReceipt,error)
}

func validateFundingReceipt(s State,r Receipt)error{
 p:=r.Funding
 if p==nil||p.Version!=LaunchFundingReceiptVersion||r.Action!="register"||r.Height<=0{
  return fmt.Errorf("invalid funding receipt")
 }
 t,o:=p.Intent.Terms,p.Intent.Terms.Origin
 if (s.Schema==Schema&&o.Kind!=access.OriginPyramid)||(s.Schema==PublicSchema&&o.Kind!=access.OriginPublic)||
  o.ChainID!=s.ChainID||o.Owner!=s.Record.Creator||
  o.Project!=s.Project||o.PyramidRoot!=s.Root||o.Slot!=s.Slot||
  t.Denom!=s.Record.Denom||t.Subdenom!=s.Record.Subdenom||t.Cap!=s.Record.Cap||
  t.Decimals!=s.Record.Decimals||t.Operation!=r.Operation||r.Actor!=o.Owner{
  return fmt.Errorf("funding receipt charter mismatch")
 }
 if p.Registration!=nil{if e:=validateSignedRegistrationPosition(s,r);e!=nil{return e}}
 if p.Citizen!=nil{if e:=validateCitizenAdmission(s,r);e!=nil{return e}}
 height:=uint64(r.Height)
 if s.Schema==PublicSchema&&p.Allocation.Height>=height{return fmt.Errorf("public funding must precede registration")}
 if p.Funding.Statement.ObservedHeight<p.Allocation.Height{return fmt.Errorf("funding attestation predates transfer")}
 if e:=access.ReviewNativeFundingAllocation(p.Allocation,p.Allocation,p.Intent,p.Destination,p.Minimum,height);e!=nil{return e}
 return creator.ReviewSignedLaunchEvidence(p.Intent,height,p.Authorities,p.Funding,p.Approval)
}

func addFundingRefs(seen map[string]bool,p *LaunchFundingReceipt)error{
 if p==nil{return nil}
 for _,ref:=range []string{p.Intent.FundingRef,p.Intent.ApprovalRef}{
  if seen[ref]{return fmt.Errorf("launch funding or approval already consumed")}
  seen[ref]=true
 }
 if p.Registration!=nil{
  for _,key:=range signedRegistrationKeys(*p.Registration){
   if seen[key]{return fmt.Errorf("signed registration position already consumed")}
   seen[key]=true
  }
 }
 return nil
}

func reviewUnusedFunding(rows []RegisteredLaunch,p *LaunchFundingReceipt)error{
 seen:=map[string]bool{}
 for _,row:=range rows{
  if e:=addFundingRefs(seen,row.Registration.Funding);e!=nil{return e}
 }
 return addFundingRefs(seen,p)
}

// registerFundedFixture composes the existing claim-linked registration,
// independent host evidence, lifetime access review and durable consumption
// in one outer SDK cache. No transfer or mint happens here: the source
// would have to prove a previously committed funding allocation. Legacy
// Register remains a separate fixture path; neither is a public launch.
func(k Keeper) registerFundedFixture(ctx sdk.Context,actor sdk.AccAddress,candidate access.LaunchIntent,source launchFundingSource)(State,error){
 var empty State
 cache,publish:=ctx.CacheContext()
 if e:=k.checkContext(cache);e!=nil{return empty,e}
 if source==nil||len(actor)!=20||candidate.Terms.Origin.Owner!=hex.EncodeToString(actor)||candidate.Terms.Origin.Kind!=access.OriginPyramid{
  return empty,fmt.Errorf("invalid funded fixture context")
 }
 if e:=k.begin(cache,actor,candidate.Terms.Operation);e!=nil{return empty,e}
 if e:=k.AuditLaunchIndex(cache);e!=nil{return empty,e}
 p,e:=source.ResolveLaunchFunding(cache,actor,candidate.Terms.Operation);if e!=nil{return empty,e}
 if e=access.MatchLaunchIntent(p.Intent,candidate,uint64(cache.BlockHeight()));e!=nil{return empty,e}
 idx,installed,e:=k.readLaunchIndex(cache);if e!=nil{return empty,e}
 if !installed{return empty,fmt.Errorf("launch index required")}
 rows,e:=k.indexedLaunches(cache,idx);if e!=nil{return empty,e}
 if e=reviewUnusedFunding(rows,&p);e!=nil{return empty,e}
 // Explicitly check evidence before passing true to the existing review.
 if p.Version!=LaunchFundingReceiptVersion||p.Funding.Statement.ObservedHeight<p.Allocation.Height{
  return empty,fmt.Errorf("invalid funding evidence")
 }
 if e=access.ReviewNativeFundingAllocation(p.Allocation,p.Allocation,p.Intent,p.Destination,p.Minimum,uint64(cache.BlockHeight()));e!=nil{return empty,e}
 if e=creator.ReviewSignedLaunchEvidence(p.Intent,uint64(cache.BlockHeight()),p.Authorities,p.Funding,p.Approval);e!=nil{return empty,e}
 if e=k.ReviewNextLaunch(cache,actor,true,true);e!=nil{return empty,e}
 t:=p.Intent.Terms
 s,e:=k.register(cache,actor,t.Operation,t.Origin.Project,t.Subdenom,&p);if e!=nil{return empty,e}
 if e=k.AuditLaunchIndex(cache);e!=nil{return empty,e}
 publish()
 return s,nil
}
