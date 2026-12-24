package store

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "reflect"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

const unifiedPortfolioMarker="unified-portfolio-version"

// Rebuild the derived V4 index from the authoritative V3 journal.
// Public rows are reconstructed from the same primary journal. The
// actual context height is checked independently by checkNetwork.
func(g Genesis) buildInstalledUnifiedPortfolio()(registry.UnifiedPortfolioIndex,error){
 var empty registry.UnifiedPortfolioIndex
 if g.Registry.Version!=registry.MultiVersion||g.Portfolio==nil||g.Portfolio.Version!=registry.PortfolioVersion{
  return empty,fmt.Errorf("unified portfolio requires V3 registry and portfolio")
 }
 legacy,e:=g.buildPortfolio();if e!=nil{return empty,e}
 pin,e:=registry.UnifiedPortfolioSourcePin(legacy,g.Evidence.Now);if e!=nil{return empty,e}
 height:=uint64(1)
 for _,row:=range g.PublicCharters{if row.RegisteredHeight>height{height=row.RegisteredHeight}}
 return registry.PreviewUnifiedPortfolio(legacy,pin,g.PublicCharters,g.Evidence.Now,height)
}

func(g Genesis) validateInstalledUnifiedPortfolio()error{
 if g.UnifiedPortfolio==nil{return nil}
 want,e:=g.buildInstalledUnifiedPortfolio();if e!=nil{return e}
 if !reflect.DeepEqual(want,*g.UnifiedPortfolio){return fmt.Errorf("installed unified portfolio mismatch")}
 return nil
}

// InstallUnifiedPortfolio is a host-only transition in the existing
// unregistered Creator fixture, not a consensus upgrade or new authority.
// Retains V3 primary data and index; V4 is a derived view of the same
// journal. Expected must independently pin the exact prior export.
func(s Store) InstallUnifiedPortfolio(ctx sdk.Context,height int64,expected string)error{
 if s.Key==nil||s.Key.Name()!=ModuleName||height<=1||ctx.BlockHeight()!=height||ctx.ChainID()==""{
  return fmt.Errorf("invalid unified portfolio transition context")
 }
 cache,publish:=ctx.CacheContext()
 g,e:=s.load(cache);if e!=nil{return e}
 if g.UnifiedPortfolio!=nil||ctx.BlockTime().Unix()<g.Evidence.Now{
  return fmt.Errorf("unified portfolio already installed or stale context")
 }
 raw,e:=json.Marshal(g);if e!=nil{return e}
 hash:=sha256.Sum256(raw)
 if hex.EncodeToString(hash[:])!=expected{return fmt.Errorf("unified portfolio prior export pin mismatch")}
 idx,e:=g.buildInstalledUnifiedPortfolio();if e!=nil{return e}
 g.UnifiedPortfolio=&idx
 if e=s.save(cache,g);e!=nil{return e}
 if _,e=s.load(cache);e!=nil{return e}
 publish()
 return nil
}

// InstalledUnifiedPortfolio is a reconciled V4 view, not
// a hypothetical public launch preview or factory registration count.
func(s Store) InstalledUnifiedPortfolio(ctx sdk.Context)(registry.UnifiedPortfolioIndex,error){
 var empty registry.UnifiedPortfolioIndex
 g,e:=s.load(ctx);if e!=nil{return empty,e}
 if g.UnifiedPortfolio==nil{return empty,fmt.Errorf("unified portfolio not installed")}
 return *g.UnifiedPortfolio,nil
}
