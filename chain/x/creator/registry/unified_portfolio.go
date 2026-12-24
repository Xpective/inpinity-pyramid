package registry

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "reflect"
 "sort"

 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// UnifiedPortfolioVersion is the candidate successor to the derived V3
// portfolio. This is not a new state owner, registry install or launch
// count. Source rows must be reconstructed from authoritative journals.
const UnifiedPortfolioVersion = 4

// PublicPortfolioSource describes a future admitted public charter.
// Intent binds its original draft, terms and evidence references. The
// record is derived at zero supply, not a balance. Source authenticity,
// historical authorization and actual registration are NOT proved here.
type PublicPortfolioSource struct {
 Intent access.LaunchIntent
 OpenedAt, ArchivedAt int64
 RegisteredHeight uint64
 Controller, Status string
}

// Explicit origin union: legacy Pyramid rows retain exact old provenance;
// public rows contain no synthetic slot or invented claim/creator handle.
type UnifiedPortfolioRow struct {
 Kind string
 Pyramid *PortfolioRow `json:",omitempty"`
 Public *PublicPortfolioSource `json:",omitempty"`
 Charter factory.Record
}

type UnifiedPortfolioIndex struct {
 Version int
 Rows []UnifiedPortfolioRow
 ByOwner, LiveByOwner, ByController map[string][]string
 ByName map[string]string
 ByDenom map[string]uint64
 BySlot map[uint64][]string
 ByOrigin map[string][]string
 PublicByOperation, PublicByEvidence map[string]string
}

func UnifiedPortfolioSourcePin(legacy PortfolioIndex, now int64)(string,error){
 if e:=VerifyPortfolioIndex(legacy.Rows,now,legacy);e!=nil{return "",e}
 raw,e:=json.Marshal(legacy);if e!=nil{return "",e}
 digest:=sha256.Sum256(append([]byte("inpinity.creator.portfolio.v3-source.v1\x00"),raw...))
 return hex.EncodeToString(digest[:]),nil
}

// PreviewUnifiedPortfolio checks a pinned legacy index and projects
// additional explicit public rows. It never mutates the input or state.
// The pin must be independently derived from the validated legacy
// journal; a matching pin does not itself authenticate that journal.
func PreviewUnifiedPortfolio(legacy PortfolioIndex, expected string, public []PublicPortfolioSource, now int64,height uint64)(UnifiedPortfolioIndex,error){
 var empty UnifiedPortfolioIndex
 pin,e:=UnifiedPortfolioSourcePin(legacy,now);if e!=nil{return empty,e}
 if pin!=expected||height==0||len(public)>PortfolioLimit-len(legacy.Rows){
  return empty,fmt.Errorf("unified portfolio source or bounds")
 }
 out:=UnifiedPortfolioIndex{Version:UnifiedPortfolioVersion,Rows:[]UnifiedPortfolioRow{},
  ByOwner:map[string][]string{},LiveByOwner:map[string][]string{},ByController:map[string][]string{},
  ByName:map[string]string{},ByDenom:map[string]uint64{},BySlot:map[uint64][]string{},ByOrigin:map[string][]string{},
  PublicByOperation:map[string]string{},PublicByEvidence:map[string]string{}}
 for _,row:=range legacy.Rows{
  copyRow:=row
  out.Rows=append(out.Rows,UnifiedPortfolioRow{Kind:access.OriginPyramid,Pyramid:&copyRow,Charter:row.Project.Charter})
 }
 originSeen:=map[string]bool{}
 for _,row:=range public{
  t,o:=row.Intent.Terms,row.Intent.Terms.Origin
  if o.Kind!=access.OriginPublic||row.RegisteredHeight>height||
   row.OpenedAt<o.At||row.OpenedAt>now||row.Controller!=o.Owner||
   row.Intent.FundingRef==row.Intent.ApprovalRef{
   return empty,fmt.Errorf("invalid public portfolio provenance")
  }
  if e=access.MatchLaunchIntent(row.Intent,row.Intent,row.RegisteredHeight);e!=nil{return empty,e}
  originPin,e:=access.LaunchOriginPin(o);if e!=nil{return empty,e}
  if originSeen[originPin]{return empty,fmt.Errorf("duplicate public origin")}
  originSeen[originPin]=true
  // No public lifecycle transitions or controller rotation are authorized
  // by the projection. Validate shape of future authoritative rows only.
  switch row.Status{
  case "pending","active","paused","disputed":
   if row.ArchivedAt!=0{return empty,fmt.Errorf("live public archive time")}
  case "archived":
   if row.ArchivedAt<row.OpenedAt||row.ArchivedAt>now{return empty,fmt.Errorf("invalid public archive time")}
  default:return empty,fmt.Errorf("invalid public charter status")
  }
  c:=factory.Record{Denom:t.Denom,Creator:o.Owner,Subdenom:t.Subdenom,Decimals:t.Decimals,Cap:t.Cap,GrossMinted:"0",Burned:"0"}
  if e=factory.ValidateRecord(c,"0");e!=nil{return empty,e}
  if _,ok:=out.PublicByOperation[t.Operation];ok{return empty,fmt.Errorf("duplicate public registration operation")}
  out.PublicByOperation[t.Operation]=c.Denom
  for _,ref:=range []string{row.Intent.FundingRef,row.Intent.ApprovalRef}{
   if _,ok:=out.PublicByEvidence[ref];ok{return empty,fmt.Errorf("duplicate public funding or approval")}
   out.PublicByEvidence[ref]=c.Denom
  }
  copyRow:=row
  out.Rows=append(out.Rows,UnifiedPortfolioRow{Kind:access.OriginPublic,Public:&copyRow,Charter:c})
 }
 sort.Slice(out.Rows,func(i,j int)bool{return out.Rows[i].Charter.Denom<out.Rows[j].Charter.Denom})
 for i,row:=range out.Rows{
  c:=row.Charter
  if _,ok:=out.ByDenom[c.Denom];ok{return empty,fmt.Errorf("duplicate unified denomination")}
  var name,controller,status string
  if row.Kind==access.OriginPyramid{
   p:=row.Pyramid
   name,controller,status=p.Name,p.Controller,p.Project.Status
   out.BySlot[p.Project.Slot]=append(out.BySlot[p.Project.Slot],c.Denom)
  }else{
   p:=row.Public
   name,controller,status=p.Intent.Terms.Origin.Project,p.Controller,p.Status
  }
  if name!=""{
   if _,ok:=out.ByName[name];ok{return empty,fmt.Errorf("duplicate unified project name")}
   out.ByName[name]=c.Denom
  }
  out.ByDenom[c.Denom]=uint64(i)
  out.ByOwner[c.Creator]=append(out.ByOwner[c.Creator],c.Denom)
  out.ByOrigin[row.Kind]=append(out.ByOrigin[row.Kind],c.Denom)
  if status!="archived"{
   out.LiveByOwner[c.Creator]=append(out.LiveByOwner[c.Creator],c.Denom)
   if controller!=""{out.ByController[controller]=append(out.ByController[controller],c.Denom)}
  }
 }
 return out,nil
}

// VerifyUnifiedPortfolio checks against separately reconstructed source
// rows. V4 is not installed; public refs here are derived observations,
// not a replacement for the existing factory consumption index.
func VerifyUnifiedPortfolio(legacy PortfolioIndex, expected string, public []PublicPortfolioSource, now int64,height uint64,index UnifiedPortfolioIndex)error{
 want,e:=PreviewUnifiedPortfolio(legacy,expected,public,now,height);if e!=nil{return e}
 if !reflect.DeepEqual(want,index){return fmt.Errorf("unified portfolio mismatch")}
 return nil
}
