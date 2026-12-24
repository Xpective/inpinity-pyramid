package store

import (
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

// PortfolioIndex reads the existing validated v2 journal and builds a v3
// candidate index without writing state. Unbound legacy reservations are
// preserved rather than silently discarded or given invented names.
// Drafts do not reserve names, slots or denominations and are not charters.
func(s Store) PortfolioIndex(ctx sdk.Context)(registry.PortfolioIndex,error){
 g,e:=s.load(ctx);if e!=nil{return registry.PortfolioIndex{},e}
 d,e:=g.directory();if e!=nil{return registry.PortfolioIndex{},e}
 rows:=map[string]registry.PortfolioRow{}
 for _,p:=range g.Registry.Projects{
  if _,ok:=rows[p.Charter.Denom];ok{return registry.PortfolioIndex{},fmt.Errorf("duplicate live charter")}
  rows[p.Charter.Denom]=registry.PortfolioRow{Project:p}
 }
 for name,v:=range d.projects{
  p:=v.Project
  prior,exists:=rows[p.Charter.Denom]
  if (v.ArchivedAt==0&&(!exists||prior.Project!=p||prior.Name!=""))||(v.ArchivedAt!=0&&exists){return registry.PortfolioIndex{},fmt.Errorf("portfolio source mismatch")}
  rows[p.Charter.Denom]=registry.PortfolioRow{Name:name,CreatorHandle:v.Creator,Controller:v.Controller,Project:p,ArchivedAt:v.ArchivedAt}
 }
 list:=make([]registry.PortfolioRow,0,len(rows))
 for _,row:=range rows{list=append(list,row)}
 return registry.BuildPortfolioIndex(list,g.Evidence.Now)
}
