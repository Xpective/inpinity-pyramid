package store

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "testing"
 "time"

 dbm "github.com/cosmos/cosmos-db"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

func TestInstalledUnifiedPortfolioMigrationAndLegacyWrites(t *testing.T){
 s,ctx,alice,_:=projectFixture(t)
 ctx=ctx.WithChainID("unified-fixture").WithBlockHeight(100)
 pin:=func()string{t.Helper();raw,e:=s.ExportGenesis(ctx);require.NoError(t,e);h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
 require.Error(t,s.InstallUnifiedPortfolio(ctx,100,pin()))
 require.NoError(t,s.Manage(ctx,alice,bindAtlas(),action("activate")))
 require.NoError(t,s.InstallPortfolioIndex(ctx,100,pin()))
 require.Error(t,s.InstallUnifiedPortfolio(ctx,100,pin()))
 require.NoError(t,s.InstallMultiRegistry(ctx,100,pin()))
 before,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 source:=pin()
 require.Error(t,s.InstallUnifiedPortfolio(ctx,99,source))
 require.Error(t,s.InstallUnifiedPortfolio(ctx,100,"wrong"))
 after,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,before,after)
 abandoned,_:=ctx.CacheContext()
 require.NoError(t,s.InstallUnifiedPortfolio(abandoned,100,source))
 _,e=s.InstalledUnifiedPortfolio(abandoned);require.NoError(t,e)
 _,e=s.InstalledUnifiedPortfolio(ctx);require.Error(t,e)
 require.NoError(t,s.InstallUnifiedPortfolio(ctx,100,source))
 require.Error(t,s.InstallUnifiedPortfolio(ctx,100,source))
 require.Equal(t,[]byte("4"),ctx.KVStore(s.Key).Get([]byte(unifiedPortfolioMarker)))
 after,e=s.ExportGenesis(ctx);require.NoError(t,e)
 var original,installed Genesis
 require.NoError(t,json.Unmarshal(before,&original))
 require.NoError(t,json.Unmarshal(after,&installed))
 require.NotNil(t,installed.UnifiedPortfolio)
 installed.UnifiedPortfolio=nil
 preserved,e:=json.Marshal(installed);require.NoError(t,e);require.Equal(t,before,preserved)
 idx,e:=s.InstalledUnifiedPortfolio(ctx);require.NoError(t,e)
 require.Equal(t,registry.UnifiedPortfolioVersion,idx.Version)
 require.Len(t,idx.Rows,1)
 require.Len(t,idx.ByOrigin[policy.OriginPyramid],1)
 require.Empty(t,idx.ByOrigin[policy.OriginPublic])
 require.Empty(t,idx.PublicByEvidence)
 require.Equal(t,original.Portfolio.ByName,idx.ByName)
 denom:=idx.ByName["atlas"]
 ctx=ctx.WithBlockTime(time.Unix(now+1,0))
 require.NoError(t,s.Manage(ctx,alice,action("pause"),action("archive")))
 idx,e=s.InstalledUnifiedPortfolio(ctx);require.NoError(t,e)
 require.Empty(t,idx.LiveByOwner[owner])
 require.Equal(t,"archived",idx.Rows[idx.ByDenom[denom]].Pyramid.Project.Status)
 require.Equal(t,denom,idx.ByName["atlas"])
 raw,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 restarted,next,_:=mount(t,dbm.NewMemDB());next=next.WithChainID(ctx.ChainID()).WithBlockHeight(101).WithBlockTime(ctx.BlockTime())
 require.NoError(t,restarted.InitGenesis(next,raw))
 got,e:=restarted.InstalledUnifiedPortfolio(next);require.NoError(t,e);require.Equal(t,idx,got)
 recovered,e:=restarted.ExportGenesis(next);require.NoError(t,e);require.Equal(t,raw,recovered)
 missing,_:=ctx.CacheContext();missing.KVStore(s.Key).Delete([]byte(unifiedPortfolioMarker))
 _,e=s.ExportGenesis(missing);require.Error(t,e)
 damaged,_:=ctx.CacheContext()
 var stored projectData
 require.NoError(t,decode(damaged.KVStore(s.Key).Get([]byte(projectsKey)),&stored))
 delete(stored.UnifiedPortfolio.ByName,"atlas")
 encoded,e:=json.Marshal(stored);require.NoError(t,e)
 damaged.KVStore(s.Key).Set([]byte(projectsKey),encoded)
 _,e=s.InstalledUnifiedPortfolio(damaged);require.Error(t,e)
 require.NoError(t,json.Unmarshal(raw,&installed))
 delete(installed.UnifiedPortfolio.ByName,"atlas")
 invalid,e:=json.Marshal(installed);require.NoError(t,e)
 require.Error(t,(AppModule{}).ValidateGenesis(nil,nil,invalid))
 downgrade,e:=s.load(ctx);require.NoError(t,e);downgrade.UnifiedPortfolio=nil
 require.Error(t,s.save(ctx,downgrade))
 unchanged,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,raw,unchanged)
}
