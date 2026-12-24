// Package store exercises a dedicated Cosmos SDK store with synthetic creator
// evidence. It is not mounted by chaind and does not authorize signers or mint.
package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

const (
	evidenceKey = "evidence"
	claimsKey   = "claims"
	projectsKey = "projects"
	portfolioVersionKey = "portfolio-version"
 multiRegistryKey="registry-multi-version"
)

// Genesis contains primary evidence and a versioned registry. The derived
// slot index is rebuilt on import and independently checked on export.
type Genesis struct {
	Evidence registry.Evidence
	Registry registry.Snapshot
	Actions  []ProjectEvent `json:",omitempty"`
	Drafts []ProjectDraft `json:",omitempty"`
	Portfolio *registry.PortfolioIndex `json:",omitempty"`
	DraftFunding []DraftFundingRecord `json:",omitempty"`
	UnifiedPortfolio *registry.UnifiedPortfolioIndex `json:",omitempty"`
	PublicCharters []registry.PublicPortfolioSource `json:",omitempty"`
}

type Store struct {
	Key *storetypes.KVStoreKey
}

func (g Genesis) validate() (map[uint64]registry.Claim, error) {
	if err := validateDrafts(g.Drafts,g.Evidence.Now); err != nil { return nil,err }
	if err := g.validateDraftFunding(); err != nil { return nil,err }
	if err := g.validatePublicCharters(); err != nil { return nil,err }
 if g.Registry.Version==registry.MultiVersion && g.Portfolio==nil{return nil,fmt.Errorf("multi registry requires portfolio")}
 if g.Registry.Version!=registry.MultiVersion && len(g.Evidence.LastArchivedSlots)!=0{return nil,fmt.Errorf("unexpected slot archive index")}
	for owner, h := range g.Evidence.Locks {
		if _, err := lock.Replay(h, g.Evidence.Now); err != nil || h.Owner != owner {
			return nil, fmt.Errorf("invalid lock evidence")
		}
	}
	view, err := registry.HistoricalContext(g.Evidence, g.Registry)
	if err != nil {
		return nil, err
	}
	if err := registry.Check(view, g.Registry); err != nil {
		return nil, err
	}
	if _, err := g.directory(); err != nil {
		return nil, err
	}
	return view.Claims, nil
}

// decode accepts only the exact encoding used by this test format.
func decode(raw []byte, dst any) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return err
	}
	canonical, err := json.Marshal(dst)
	if err != nil || !bytes.Equal(raw, canonical) {
		return fmt.Errorf("noncanonical creator data")
	}
	return nil
}

// Embedded fields preserve legacy project bytes until the first binding.
type projectData struct {
	registry.Snapshot
	Actions []ProjectEvent `json:",omitempty"`
	Drafts []ProjectDraft `json:",omitempty"`
	Portfolio *registry.PortfolioIndex `json:",omitempty"`
	DraftFunding []DraftFundingRecord `json:",omitempty"`
	UnifiedPortfolio *registry.UnifiedPortfolioIndex `json:",omitempty"`
	PublicCharters []registry.PublicPortfolioSource `json:",omitempty"`
}

func (g Genesis) checkNetwork(ctx sdk.Context) error {
	for _, row := range g.PublicCharters { if row.Intent.Terms.Origin.ChainID!=ctx.ChainID()||ctx.BlockHeight()<=0||row.RegisteredHeight>uint64(ctx.BlockHeight()){return fmt.Errorf("public charter network or height mismatch")} }
	for _, row := range g.DraftFunding { if row.Allocation.ChainID != ctx.ChainID() { return fmt.Errorf("funding belongs to another chain") } }
	for _, draft := range g.Drafts { if draft.ChainID != ctx.ChainID() { return fmt.Errorf("draft belongs to another chain") } }
	for _, event := range g.Actions {
		if p := event.Action.Publication; p != nil && p.Revision.ChainID != ctx.ChainID() {
			return fmt.Errorf("publication belongs to another chain")
		}
	}
	return nil
}

func (s Store) save(ctx sdk.Context, g Genesis) error {
	if err := g.checkNetwork(ctx); err != nil {
		return err
	}
	claims, err := g.validate()
	if err != nil {
		return err
	}
	if g.Portfolio != nil {
		if g.Portfolio.Version != registry.PortfolioVersion { return fmt.Errorf("invalid portfolio version") }
		idx,e:=g.buildPortfolio();if e!=nil{return e};g.Portfolio=&idx
	}
	if g.UnifiedPortfolio!=nil {
		if g.UnifiedPortfolio.Version!=registry.UnifiedPortfolioVersion{return fmt.Errorf("invalid unified portfolio version")}
		idx,e:=g.buildInstalledUnifiedPortfolio();if e!=nil{return e};g.UnifiedPortfolio=&idx
	}
	cache,publish:=ctx.CacheContext()
	kv := cache.KVStore(s.Key)
	if kv.Has([]byte(unifiedPortfolioMarker))&&(g.UnifiedPortfolio==nil||string(kv.Get([]byte(unifiedPortfolioMarker)))!="4"){return fmt.Errorf("unified portfolio downgrade or invalid marker")}
	if kv.Has([]byte(draftFundingMarker)) && (len(g.DraftFunding)==0 || string(kv.Get([]byte(draftFundingMarker)))!="1"){return fmt.Errorf("draft funding downgrade or invalid marker")}
	if kv.Has([]byte(multiRegistryKey)) && (g.Registry.Version!=registry.MultiVersion || string(kv.Get([]byte(multiRegistryKey)))!="3"){return fmt.Errorf("multi registry downgrade or invalid marker")}
 if kv.Has([]byte(portfolioVersionKey)) && (g.Portfolio==nil || string(kv.Get([]byte(portfolioVersionKey)))!="3") { return fmt.Errorf("portfolio downgrade or invalid version marker") }
	for _, entry := range []struct {
		key string
		val any
	}{{evidenceKey, g.Evidence}, {claimsKey, claims}, {projectsKey, projectData{Snapshot:g.Registry, Actions:g.Actions, Drafts:g.Drafts, Portfolio:g.Portfolio, DraftFunding:g.DraftFunding, UnifiedPortfolio:g.UnifiedPortfolio, PublicCharters:g.PublicCharters}}} {
		data, err := json.Marshal(entry.val)
		if err != nil {
			return err
		}
		kv.Set([]byte(entry.key), data)
	}
	if g.Portfolio!=nil { kv.Set([]byte(portfolioVersionKey),[]byte("3")) }
	if len(g.DraftFunding)>0 { kv.Set([]byte(draftFundingMarker),[]byte("1")) }
	if g.UnifiedPortfolio!=nil { kv.Set([]byte(unifiedPortfolioMarker),[]byte("4")) }
 if g.Registry.Version==registry.MultiVersion {kv.Set([]byte(multiRegistryKey),[]byte("3"))}
	publish()
	return nil
}

func (s Store) load(ctx sdk.Context) (Genesis, error) {
	var g Genesis
	var projects projectData
	var index map[uint64]registry.Claim
	kv := ctx.KVStore(s.Key)
	for _, entry := range []struct {
		key string
		dst any
	}{{evidenceKey, &g.Evidence}, {claimsKey, &index}, {projectsKey, &projects}} {
		if err := decode(kv.Get([]byte(entry.key)), entry.dst); err != nil {
			return Genesis{}, fmt.Errorf("%s: %w", entry.key, err)
		}
	}
	g.Registry, g.Actions, g.Drafts, g.Portfolio, g.DraftFunding = projects.Snapshot, projects.Actions, projects.Drafts, projects.Portfolio, projects.DraftFunding
	g.UnifiedPortfolio=projects.UnifiedPortfolio
	g.PublicCharters=projects.PublicCharters
	unifiedMarker:=kv.Get([]byte(unifiedPortfolioMarker))
	if (g.UnifiedPortfolio==nil&&unifiedMarker!=nil)||(g.UnifiedPortfolio!=nil&&string(unifiedMarker)!="4"){return Genesis{},fmt.Errorf("unified portfolio marker mismatch")}
	fundingMarker:=kv.Get([]byte(draftFundingMarker))
	if (len(g.DraftFunding)==0 && fundingMarker!=nil)||(len(g.DraftFunding)>0 && string(fundingMarker)!="1"){return Genesis{},fmt.Errorf("draft funding marker mismatch")}
	multiMarker:=kv.Get([]byte(multiRegistryKey))
 if (g.Registry.Version==registry.MultiVersion && string(multiMarker)!="3") || (g.Registry.Version!=registry.MultiVersion && multiMarker!=nil){return Genesis{},fmt.Errorf("multi registry marker mismatch")}
 marker:=kv.Get([]byte(portfolioVersionKey))
	if (g.Portfolio==nil && marker!=nil)||(g.Portfolio!=nil && string(marker)!="3"){return Genesis{},fmt.Errorf("portfolio marker mismatch")}
	if err := g.checkNetwork(ctx); err != nil {
		return Genesis{}, err
	}
	claims, err := g.validate()
	if err != nil {
		return Genesis{}, err
	}
	if index == nil || !maps.Equal(index, claims) {
		return Genesis{}, fmt.Errorf("claim index mismatch")
	}
	if err:=g.validatePortfolio();err!=nil{return Genesis{},err}
	return g, nil
}

func (s Store) InitGenesis(ctx sdk.Context, raw []byte) error {
	cache, publish := ctx.CacheContext()
	kv := cache.KVStore(s.Key)
	for _, key := range []string{evidenceKey, claimsKey, projectsKey, portfolioVersionKey,multiRegistryKey,draftFundingMarker,unifiedPortfolioMarker} {
		if kv.Has([]byte(key)) {
			return fmt.Errorf("creator store already populated")
		}
	}
	var g Genesis
	if err := decode(raw, &g); err != nil {
		return err
	}
	if g.Registry.Version == 1 {
		view, err := registry.HistoricalContext(g.Evidence, g.Registry)
		if err != nil {
			return err
		}
		g.Registry, err = registry.Migrate(view, g.Registry)
		if err != nil {
			return err
		}
	}
	if err:=g.validatePortfolio();err!=nil{return err}
	if err := s.save(cache, g); err != nil {
		return err
	}
	publish()
	return nil
}

func (s Store) ExportGenesis(ctx sdk.Context) ([]byte, error) {
	g, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	return json.Marshal(g)
}

// Apply appends later synthetic claim transactions to the fixed lock fixture.
// Stage claims before checking projects so a late failure exercises SDK rollback.
func (s Store) Apply(ctx sdk.Context, now int64, txs []registry.ClaimTx, requests []registry.Request) error {
	cache, publish := ctx.CacheContext()
	g, err := s.load(cache)
	if err != nil {
		return err
	}
	if now < g.Evidence.Now || (len(txs) == 0 && len(requests) == 0) {
		return fmt.Errorf("invalid transition")
	}
	for _, tx := range txs {
		if tx.Time <= g.Evidence.Now {
			return fmt.Errorf("retroactive claim")
		}
	}
	g.Evidence.Now = now
	g.Evidence.Transactions = append(g.Evidence.Transactions, txs...)
	if err := s.save(cache, g); err != nil {
		return err
	}
	if len(requests) > 0 {
		g.Registry, err = registry.OpenFromHistory(g.Evidence, g.Registry, requests)
		if err != nil {
			return err
		}
		if err := s.save(cache, g); err != nil {
			return err
		}
	}
	publish()
	return nil
}
