package store

import (
 "fmt"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

// PublicCharterRecord is a derived read of the original journal row and
// original dedicated bank observation. The actual funding is stored once
// in DraftFunding; the factory retains the signed registration receipt.
type PublicCharterRecord struct {
 Source registry.PublicPortfolioSource
 Funding DraftFundingRecord
}

func(g Genesis) publicCharterRecords()([]PublicCharterRecord,error){
 out:=[]PublicCharterRecord{}
 if len(g.PublicCharters)==0{return out,nil}
 if g.UnifiedPortfolio==nil||len(g.PublicCharters)>registry.PortfolioLimit{return nil,fmt.Errorf("public charter index prerequisite")}
 byID:=map[string]DraftFundingRecord{}
 for _,row:=range g.DraftFunding{byID[row.ID]=row}
 for i,row:=range g.PublicCharters{
  t,o:=row.Intent.Terms,row.Intent.Terms.Origin
  if i>0&&g.PublicCharters[i-1].Intent.Terms.Denom>=t.Denom{return nil,fmt.Errorf("unordered public charters")}
  f,ok:=byID[row.Intent.FundingRef]
  if !ok||f.Origin!=o||o.Kind!=access.OriginPublic||f.Allocation.Height>=row.RegisteredHeight||
   f.At>row.OpenedAt||row.OpenedAt>g.Evidence.Now||g.Evidence.Unavailable[t.Denom]||
   row.Controller!=o.Owner{
   return nil,fmt.Errorf("invalid public charter funding or lifecycle")
  }
  switch row.Status{
  case "active","paused":if row.ArchivedAt!=0{return nil,fmt.Errorf("unexpected public archive time")}
  case "archived":if row.ArchivedAt<row.OpenedAt||row.ArchivedAt>g.Evidence.Now{return nil,fmt.Errorf("invalid public archive time")}
  default:return nil,fmt.Errorf("invalid public charter status")
  }
  if e:=access.MatchLaunchIntent(row.Intent,row.Intent,row.RegisteredHeight);e!=nil{return nil,e}
  out=append(out,PublicCharterRecord{Source:row,Funding:f})
 }
 return out,nil
}

func(g Genesis) validatePublicCharters()error{
 _,e:=g.publicCharterRecords()
 return e
}

func(s Store) PublicCharterRecords(ctx sdk.Context)([]PublicCharterRecord,error){
 g,e:=s.load(ctx);if e!=nil{return nil,e}
 return g.publicCharterRecords()
}

// InstalledPublicCharterRecords combines the installed V4 prerequisite
// and authoritative journal read in one validated load, rather than
// reloading and reconstructing the same portfolio twice.
func(s Store) InstalledPublicCharterRecords(ctx sdk.Context)([]PublicCharterRecord,error){
 g,e:=s.load(ctx);if e!=nil{return nil,e}
 if g.UnifiedPortfolio==nil{return nil,fmt.Errorf("unified portfolio not installed")}
 return g.publicCharterRecords()
}

// StagePublicCharterFixture is a trusted host-only staging port for the
// existing TokenFactory coordinator. It is not a signed message handler.
// The caller MUST own the outer SDK cache, reconcile both stores and
// publish only after the factory receipt/index have been written. Calling
// this port alone is not launch admission and would produce an orphan,
// which the cross-store audit rejects. No production caller is registered.
func(s Store) StagePublicCharterFixture(ctx sdk.Context,cfg DraftFundingConfig,actor sdk.AccAddress,intent access.LaunchIntent,
 authorities LaunchEvidenceAuthorities,funding,approval SignedLaunchEvidence)error{
 if s.Key==nil||s.Key.Name()!=ModuleName{return fmt.Errorf("invalid creator fixture store")}
 review,e:=s.ReviewPublicCharter(ctx,cfg,actor,intent,authorities,funding,approval);if e!=nil{return e}
 g,e:=s.load(ctx);if e!=nil{return e}
 if g.UnifiedPortfolio==nil||ctx.BlockTime().Unix()<g.Evidence.Now{return fmt.Errorf("public charter requires installed V4")}
 row:=registry.PublicPortfolioSource{Intent:intent,OpenedAt:ctx.BlockTime().Unix(),RegisteredHeight:uint64(ctx.BlockHeight()),Controller:review.Origin.Owner,Status:"active"}
 g.PublicCharters=append(g.PublicCharters,row)
 sort.Slice(g.PublicCharters,func(i,j int)bool{return g.PublicCharters[i].Intent.Terms.Denom<g.PublicCharters[j].Intent.Terms.Denom})
 g.Evidence.Now=row.OpenedAt
 return s.save(ctx,g)
}


// StagePublicLifecycleStatus is the trusted host-only status port for the
// public factory coordinator. It does NOT grant mint/close authority.
// Caller must atomically publish matching factory receipts and perform
// cross-store reconciliation; standalone status edits fail that audit.
func(s Store) StagePublicLifecycleStatus(ctx sdk.Context,actor sdk.AccAddress,denom,intentPin,action string)error{
 g,e:=s.load(ctx);if e!=nil{return e}
 if g.UnifiedPortfolio==nil||len(actor)!=20||ctx.BlockTime().Unix()<g.Evidence.Now{return fmt.Errorf("invalid public lifecycle status context")}
 for i,row:=range g.PublicCharters{
  if row.Intent.Terms.Denom!=denom{continue}
  pin,e:=access.LaunchIntentPin(row.Intent);if e!=nil{return e}
  if pin!=intentPin||row.Controller!=fmt.Sprintf("%x",[]byte(actor))||row.Controller!=row.Intent.Terms.Origin.Owner{return fmt.Errorf("public lifecycle status authority")}
  switch action{
  case "pause":if row.Status!="active"{return fmt.Errorf("public pause requires active project")};row.Status="paused"
  case "resume":if row.Status!="paused"{return fmt.Errorf("public resume requires paused project")};row.Status="active"
  case "archive":
   // The factory coordinator validates permanent mint closure; the
   // independent cross-store replay verifies it again before publication.
   if row.Status!="paused"{return fmt.Errorf("public archive requires paused project")}
   row.Status="archived";row.ArchivedAt=ctx.BlockTime().Unix()
  default:return fmt.Errorf("unknown public status action")
  }
  g.PublicCharters[i]=row;g.Evidence.Now=ctx.BlockTime().Unix()
  return s.save(ctx,g)
 }
 return fmt.Errorf("public charter not found")
}
