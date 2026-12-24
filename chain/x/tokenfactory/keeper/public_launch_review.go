package keeper

import (
 "encoding/hex"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

const PublicLaunchReviewVersion="inpinity.tokenfactory.public-launch.review.v1"

// PublicLaunchReview is an isolated read model. Evidence is the candidate
// receipt payload, NOT a stored receipt or an authorization to register.
// The eventual public state schema must validate this explicitly, not
// route it through the claim-only Register/authorize methods.
type PublicLaunchReview struct{
 Version string
 Charter creator.PublicCharterReview
 Evidence LaunchFundingReceipt
 PriorLaunches uint64
 // Hypothetical post-registration portfolio; never committed state.
 PortfolioPreview registry.UnifiedPortfolioIndex
}

// ReviewPublicLaunch joins the existing Creator bank-backed observation,
// exact signed terms, bank namespace and indexed lifetime consumption.
// Host must authenticate actor and supply trusted store/config/reviewers.
// All checks must run again within a future atomic registration cache.
// No bank/store mutation or public mint/registration route is introduced.
func(k Keeper) ReviewPublicLaunch(ctx sdk.Context,source creator.Store,cfg creator.DraftFundingConfig,actor sdk.AccAddress,
 intent access.LaunchIntent,authorities creator.LaunchEvidenceAuthorities,funding,approval creator.SignedLaunchEvidence)(PublicLaunchReview,error){
 rows,e:=k.auditLaunchRows(ctx);if e!=nil{return PublicLaunchReview{},e}
 return k.reviewPublicLaunchRows(ctx,source,cfg,actor,intent,authorities,funding,approval,rows)
}

// Only used with rows independently reconciled in the current call/cache.
func(k Keeper) reviewPublicLaunchRows(ctx sdk.Context,source creator.Store,cfg creator.DraftFundingConfig,actor sdk.AccAddress,
 intent access.LaunchIntent,authorities creator.LaunchEvidenceAuthorities,funding,approval creator.SignedLaunchEvidence,rows []RegisteredLaunch)(PublicLaunchReview,error){
 var empty PublicLaunchReview
 if source.Key==nil||source.Key.Name()!=creator.ModuleName||cfg.ChainID!=k.chainID{return empty,fmt.Errorf("invalid public launch source")}
 if e:=k.begin(ctx,actor,intent.Terms.Operation);e!=nil{return empty,e}
 charter,e:=source.ReviewPublicCharter(ctx,cfg,actor,intent,authorities,funding,approval);if e!=nil{return empty,e}
 denom:=charter.Record.Denom
 if e=sdk.ValidateDenom(denom);e!=nil{return empty,e}
 if ctx.KVStore(k.key).Has(recordKey(denom))||!k.supply(ctx,denom).IsZero()||!k.moduleBalance(ctx,denom).IsZero(){
  return empty,fmt.Errorf("occupied factory denom")
 }
 if _,found:=k.bank.GetDenomMetaData(ctx,denom);found{return empty,fmt.Errorf("occupied bank metadata")}
 evidence:=LaunchFundingReceipt{Version:LaunchFundingReceiptVersion,Intent:intent,Allocation:charter.Funding.Allocation,
  Destination:hex.EncodeToString(cfg.Destination),Minimum:cfg.Minimum,Authorities:authorities,Funding:funding,Approval:approval}
 if e=reviewUnusedFunding(rows,&evidence);e!=nil{return empty,e}
 var prior uint64
 for _,row:=range rows{
  if row.State.Project==charter.Origin.Project{return empty,fmt.Errorf("occupied factory project")}
  if row.State.Record.Creator==charter.Origin.Owner{prior++}
 }
 history,e:=k.reviewLaunchCount(ctx,actor,prior,true,true);if e!=nil{return empty,e}
 if prior>0{
  evidence.Citizen,e=k.captureCitizenAdmission(ctx,actor,prior,history);if e!=nil{return empty,e}
 }
 preview,e:=source.PreviewPublicPortfolio(ctx,charter,intent);if e!=nil{return empty,e}
 return PublicLaunchReview{Version:PublicLaunchReviewVersion,Charter:charter,Evidence:evidence,PriorLaunches:prior,PortfolioPreview:preview},nil
}
