package store

import (
 "fmt"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

// PortfolioIndex reads the existing validated v2 journal and builds a v3
// candidate index without writing state. Unbound legacy reservations are
// preserved rather than silently discarded or given invented names.
// Drafts do not reserve names, slots or denominations and are not charters.
func(s Store) PortfolioIndex(ctx sdk.Context)(registry.PortfolioIndex,error){
 g,e:=s.load(ctx);if e!=nil{return registry.PortfolioIndex{},e}
 return g.buildPortfolio()
}

func(g Genesis) buildPortfolio()(registry.PortfolioIndex,error){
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

func(g Genesis) validatePortfolio()error{
 if g.Portfolio!=nil{
  want,e:=g.buildPortfolio();if e!=nil{return e}
  if e=registry.VerifyPortfolioIndex(want.Rows,g.Evidence.Now,*g.Portfolio);e!=nil{return e}
 }
 return g.validateInstalledUnifiedPortfolio()
}

// InstallPortfolioIndex is an explicit isolated-store transition. The
// independently pinned exact prior export protects against accidental
// state substitution; it does not authorize an upgrade or prove history.
// V2 charter rules remain in force. No new authoritative ownership store.
func(s Store) InstallPortfolioIndex(ctx sdk.Context,height int64,expected string)error{
 if height<=1||ctx.BlockHeight()!=height||ctx.ChainID()==""{return fmt.Errorf("invalid portfolio transition context")}
 cache,publish:=ctx.CacheContext()
 g,e:=s.load(cache);if e!=nil{return e}
 if g.Portfolio!=nil{return fmt.Errorf("portfolio already installed")}
 raw,e:=json.Marshal(g);if e!=nil{return e}
 digest:=sha256.Sum256(raw)
 if hex.EncodeToString(digest[:])!=expected{return fmt.Errorf("portfolio prior export pin mismatch")}
 idx,e:=g.buildPortfolio();if e!=nil{return e};g.Portfolio=&idx
 if e=s.save(cache,g);e!=nil{return e}
 if _,e=s.load(cache);e!=nil{return e}
 publish();return nil
}

// InstallMultiRegistry is a pinned disposable transition of the existing
// authoritative reservation registry. It grants no public launch or mint
// permission, and is not registered as a chain upgrade.
func(s Store) InstallMultiRegistry(ctx sdk.Context,height int64,expected string)error{
 if height<=1||ctx.BlockHeight()!=height||ctx.ChainID()==""{return fmt.Errorf("invalid multi transition context")}
 cache,publish:=ctx.CacheContext()
 g,e:=s.load(cache);if e!=nil{return e}
 if g.Registry.Version!=registry.Version||g.Portfolio==nil||ctx.BlockTime().Unix()<g.Evidence.Now{return fmt.Errorf("multi transition prerequisites")}
 raw,e:=json.Marshal(g);if e!=nil{return e};sum:=sha256.Sum256(raw)
 if hex.EncodeToString(sum[:])!=expected{return fmt.Errorf("multi transition pin mismatch")}
 d,e:=g.directory();if e!=nil{return e}
 if len(d.lastSlots)>0{g.Evidence.LastArchivedSlots=d.lastSlots}
 view,e:=registry.HistoricalContext(g.Evidence,g.Registry);if e!=nil{return e}
 g.Registry,e=registry.PromoteMulti(view,g.Registry);if e!=nil{return e}
 if e=s.save(cache,g);e!=nil{return e}
 if _,e=s.load(cache);e!=nil{return e}
 publish();return nil
}
