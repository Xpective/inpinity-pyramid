package registry

import (
 "fmt"
 "reflect"
 "regexp"
 "sort"

 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// PortfolioVersion is a versioned derived index candidate, not an installed
// registry migration. The existing journal remains the only state owner.
// Charter counts include pending and retired reservations; they are NOT
// authenticated counts of completed public token launches.
const PortfolioVersion = 3
const PortfolioLimit = 4096
var portfolioHandle = regexp.MustCompile("^[a-z][a-z0-9]{2,23}$")
var portfolioOwner = regexp.MustCompile("^[0-9a-f]{40}$")

type PortfolioRow struct {
 Name, CreatorHandle, Controller string
 Project Project
 ArchivedAt int64
}
type PortfolioIndex struct {
 Version int
 Rows []PortfolioRow // canonical order by immutable denomination
 ByOwner, LiveByOwner, ByController map[string][]string // denomination sets
 ByName map[string]string // bound project name -> denomination, including retired
 ByDenom map[string]uint64 // denomination -> zero-based row
 BySlot map[uint64][]string // historical provenance, not a new claim
}

// BuildPortfolioIndex is a deterministic projection of independently
// validated legacy charter/journal rows. It accepts multiple distinct
// charters per creator. It does NOT approve new charters or launch rights.
func BuildPortfolioIndex(rows []PortfolioRow,now int64)(PortfolioIndex,error){
 var empty PortfolioIndex
 if now<=0||len(rows)>PortfolioLimit{return empty,fmt.Errorf("portfolio review bounds")}
 out:=PortfolioIndex{Version:PortfolioVersion,Rows:append([]PortfolioRow{},rows...),
  ByOwner:map[string][]string{},LiveByOwner:map[string][]string{},ByController:map[string][]string{},
  ByName:map[string]string{},ByDenom:map[string]uint64{},BySlot:map[uint64][]string{}}
 sort.Slice(out.Rows,func(i,j int)bool{return out.Rows[i].Project.Charter.Denom<out.Rows[j].Project.Charter.Denom})
 liveSlots:=map[uint64]bool{}
 for i,row:=range out.Rows{
  p,c:=row.Project,row.Project.Charter
  if p.Slot==0||p.Slot>1000000||p.OpenedAt<=0||p.OpenedAt>now{return empty,fmt.Errorf("invalid claim provenance")}
  want,e:=factory.Create(c.Creator,c.Subdenom,c.Cap,c.Decimals,factory.CreatorView{ClaimOwner:c.Creator})
  if e!=nil||want!=c{return empty,fmt.Errorf("invalid original charter")}
  if _,ok:=out.ByDenom[c.Denom];ok{return empty,fmt.Errorf("duplicate portfolio denom")}
  if row.Name==""{
   if row.CreatorHandle!=""||row.Controller!=""||row.ArchivedAt!=0||p.Status!="pending"{return empty,fmt.Errorf("invalid unbound charter")}
  }else{
   if !portfolioHandle.MatchString(row.Name)||!portfolioHandle.MatchString(row.CreatorHandle)||!portfolioOwner.MatchString(row.Controller)||out.ByName[row.Name]!=""{return empty,fmt.Errorf("invalid or duplicate project name")}
   out.ByName[row.Name]=c.Denom
  }
  switch p.Status{
  case "pending","active","paused","disputed":
   if row.ArchivedAt!=0||liveSlots[p.Slot]{return empty,fmt.Errorf("duplicate live slot or archive time")}
   liveSlots[p.Slot]=true
   out.LiveByOwner[c.Creator]=append(out.LiveByOwner[c.Creator],c.Denom)
   if row.Controller!=""{out.ByController[row.Controller]=append(out.ByController[row.Controller],c.Denom)}
  case "archived":
   if row.Name==""||row.ArchivedAt<p.OpenedAt||row.ArchivedAt>now{return empty,fmt.Errorf("invalid archived charter")}
  default:return empty,fmt.Errorf("invalid portfolio status")
  }
  out.ByOwner[c.Creator]=append(out.ByOwner[c.Creator],c.Denom)
  out.ByDenom[c.Denom]=uint64(i)
  out.BySlot[p.Slot]=append(out.BySlot[p.Slot],c.Denom)
 }
 return out,nil
}

// VerifyPortfolioIndex requires independently reconstructed source rows.
// A consistently forged source and index is not an authenticated history.
func VerifyPortfolioIndex(expectedRows []PortfolioRow,now int64,index PortfolioIndex)error{
 want,e:=BuildPortfolioIndex(expectedRows,now);if e!=nil{return e}
 if !reflect.DeepEqual(want,index){return fmt.Errorf("portfolio index mismatch")}
 return nil
}
