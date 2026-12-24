package registry

import (
 "fmt"
 "reflect"
 "slices"
 "sort"

 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// RebuildMulti reconstructs live reservation indexes for the explicit V3
// fixture. Each live charter requires its own historical claim slot, not
// a second Citizen deposit. This is not a public launch or mint approval.
func RebuildMulti(ctx Context,projects []Project)(Snapshot,error){
 var empty Snapshot
 if ctx.Now<=0||ctx.Claims==nil||ctx.Unavailable==nil||ctx.LastArchived==nil||len(projects)>PortfolioLimit{return empty,fmt.Errorf("invalid multi registry context")}
 next:=Snapshot{Version:MultiVersion,Projects:slices.Clone(projects),ByOwner:map[string]string{},ByDenom:map[string]uint64{}}
 slots:=map[uint64]bool{}
 for _,p:=range projects{
  c:=p.Charter
  switch p.Status{case "pending","active","paused","disputed":default:return empty,fmt.Errorf("invalid live charter status")}
  claim,e:=claimFor(ctx,c.Creator,p.Slot);if e!=nil{return empty,e}
  last:=ctx.LastArchivedSlots[p.Slot]
  if last<0||last>ctx.Now||p.OpenedAt>ctx.Now||p.OpenedAt<max(claim.At,last)||p.OpenedAt-max(claim.At,last)<creator.Wait||slots[p.Slot]{return empty,fmt.Errorf("invalid or duplicate slot reservation")}
  want,e:=factory.Create(c.Creator,c.Subdenom,c.Cap,c.Decimals,factory.CreatorView{ClaimOwner:claim.Owner,DenomExists:ctx.Unavailable[c.Denom]||next.ByDenom[c.Denom]!=0})
  if e!=nil||want!=c{return empty,fmt.Errorf("invalid multi charter")}
  slots[p.Slot]=true
  if next.ByOwnerSet==nil{next.ByOwnerSet=map[string][]string{}}
  next.ByOwnerSet[c.Creator]=append(next.ByOwnerSet[c.Creator],c.Denom)
  next.ByDenom[c.Denom]=p.Slot
 }
 for _,ds:=range next.ByOwnerSet{sort.Strings(ds)}
 return next,nil
}

func checkMulti(ctx Context,s Snapshot)error{
 if s.ByOwner==nil||len(s.ByOwner)!=0||s.ByDenom==nil{return fmt.Errorf("invalid multi index shape")}
 want,e:=RebuildMulti(ctx,s.Projects);if e!=nil{return e}
 if !reflect.DeepEqual(want,s){return fmt.Errorf("multi registry index mismatch")}
 return nil
}

// PromoteMulti preserves the exact validated V2 reservation rows.
func PromoteMulti(ctx Context,s Snapshot)(Snapshot,error){
 if s.Version!=Version{return s,fmt.Errorf("expected v2 registry")}
 if e:=Check(ctx,s);e!=nil{return s,e}
 next,e:=RebuildMulti(ctx,s.Projects);if e!=nil{return s,e}
 return next,nil
}

func openMulti(ctx Context,s Snapshot,requests []Request)(Snapshot,error){
 if len(requests)==0||ctx.Eligible==nil||len(requests)>PortfolioLimit-len(s.Projects){return s,fmt.Errorf("invalid multi request count")}
 rows:=slices.Clone(s.Projects)
 for _,req:=range requests{
  claim,e:=claimFor(ctx,req.Caller,req.Slot);if e!=nil{return s,e}
  last:=ctx.LastArchivedSlots[req.Slot];if last<claim.At{last=0}
  if e=creator.CanOpen(creator.CreationView{Now:ctx.Now,ClaimAt:claim.At,LastArchivedAt:last,CitizenEligible:ctx.Eligible[req.Caller]});e!=nil{return s,e}
  denom,e:=factory.Denom(req.Caller,req.Name);if e!=nil{return s,e}
  c,e:=factory.Create(req.Caller,req.Name,req.Cap,req.Decimals,factory.CreatorView{ClaimOwner:claim.Owner,DenomExists:ctx.Unavailable[denom]});if e!=nil{return s,e}
  rows=append(rows,Project{req.Slot,ctx.Now,"pending",c})
 }
 next,e:=RebuildMulti(ctx,rows);if e!=nil{return s,e}
 return next,nil
}
