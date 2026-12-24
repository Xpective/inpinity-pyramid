package keeper

import (
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// AuditPublicRegistrations reconciles existing primary Creator journal
// and TokenFactory records/receipts. No new economic ledger is created.
// Host must authenticate the committed state independently.
func(k Keeper) AuditPublicRegistrations(ctx sdk.Context,source creator.Store)error{
 if source.Key==nil||source.Key.Name()!=creator.ModuleName{return fmt.Errorf("invalid public charter source")}
 if e:=k.AuditLaunchIndex(ctx);e!=nil{return e}
 if _,e:=source.InstalledUnifiedPortfolio(ctx);e!=nil{return e}
 rows,e:=source.PublicCharterRecords(ctx);if e!=nil{return e}
 byDenom:=map[string]creator.PublicCharterRecord{}
 for _,row:=range rows{byDenom[row.Source.Intent.Terms.Denom]=row}
 idx,installed,e:=k.readLaunchIndex(ctx);if e!=nil{return e}
 if !installed{return fmt.Errorf("public launch index not installed")}
 launches,e:=k.indexedLaunches(ctx,idx);if e!=nil{return e}
 for _,launch:=range launches{
  if launch.State.Schema!=PublicSchema{continue}
  denom:=launch.State.Record.Denom
  row,ok:=byDenom[denom]
  p:=launch.Registration.Funding
  if !ok||p==nil||row.Source.Intent!=p.Intent||row.Funding.Allocation!=p.Allocation||
   row.Source.RegisteredHeight!=uint64(launch.Registration.Height)||
   launch.Registration.Operation!=row.Source.Intent.Terms.Operation{
   return fmt.Errorf("public charter and factory receipt mismatch")
  }
  delete(byDenom,denom)
 }
 if len(byDenom)!=0{return fmt.Errorf("orphan public charter")}
 return nil
}

// RegisterPublicFixture joins the existing read-only admission and two
// authoritative stores in one cache. The actor and reviewer config are
// trusted host inputs; this is deliberately not yet a signed SDK route.
// No native transfer, fee, mint, close or public lifecycle action occurs.
func(k Keeper) RegisterPublicFixture(ctx sdk.Context,source creator.Store,cfg creator.DraftFundingConfig,actor sdk.AccAddress,
 intent access.LaunchIntent,authorities creator.LaunchEvidenceAuthorities,funding,approval creator.SignedLaunchEvidence)(State,error){
 return k.registerPublicFixture(ctx,source,cfg,actor,intent,authorities,funding,approval,nil)
}

func(k Keeper) registerPublicFixture(ctx sdk.Context,source creator.Store,cfg creator.DraftFundingConfig,actor sdk.AccAddress,
 intent access.LaunchIntent,authorities creator.LaunchEvidenceAuthorities,funding,approval creator.SignedLaunchEvidence,position *SignedRegistrationPosition)(State,error){
 var empty State
 cache,publish:=ctx.CacheContext()
 if e:=k.AuditPublicRegistrations(cache,source);e!=nil{return empty,e}
 review,e:=k.ReviewPublicLaunch(cache,source,cfg,actor,intent,authorities,funding,approval);if e!=nil{return empty,e}
 if e=source.StagePublicCharterFixture(cache,cfg,actor,intent,authorities,funding,approval);e!=nil{return empty,e}
 s:=State{Schema:PublicSchema,ChainID:k.chainID,Project:review.Charter.Origin.Project,Record:review.Charter.Record}
 receipt:=Receipt{ChainID:k.chainID,Operation:intent.Terms.Operation,Action:"register",Denom:s.Record.Denom,Actor:s.Record.Creator,
  Units:"0",SupplyBefore:"0",SupplyAfter:"0",Height:cache.BlockHeight(),Funding:&review.Evidence}
 receipt.Funding.Registration=position
 if position!=nil{if e=validateSignedRegistrationPosition(s,receipt);e!=nil{return empty,e}}
 if e=k.save(cache,s,receipt);e!=nil{return empty,e}
 if _,e=k.Operation(cache,receipt.Operation);e!=nil{return empty,e}
 if e=k.AuditPublicRegistrations(cache,source);e!=nil{return empty,e}
 publish()
 return s,nil
}
