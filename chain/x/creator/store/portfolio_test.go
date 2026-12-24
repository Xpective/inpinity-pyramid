package store

import (
 "testing"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "strings"
 "time"

 dbm "github.com/cosmos/cosmos-db"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestPortfolioProjectionPreservesArchivedAndUnbound(t *testing.T){
 s,ctx,alice,_:=projectFixture(t)
 initial,e:=s.PortfolioIndex(ctx);require.NoError(t,e)
 require.Len(t,initial.Rows,1);require.Empty(t,initial.Rows[0].Name)
 require.NoError(t,s.Manage(ctx,alice,bindAtlas(),action("activate"),action("pause"),action("archive")))
 _,req:=inputs();req[0].Name="beta"
 require.NoError(t,s.Apply(ctx,now+policy.Wait,nil,req))
 ctx=ctx.WithBlockTime(time.Unix(now+policy.Wait,0))
 require.NoError(t,s.Manage(ctx,alice,ProjectAction{Kind:"bind",Project:"nova",Creator:"studio"}))
 before,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 idx,e:=s.PortfolioIndex(ctx);require.NoError(t,e)
 require.Len(t,idx.Rows,2);require.Len(t,idx.ByOwner[owner],2);require.Len(t,idx.LiveByOwner[owner],1)
 require.NotEmpty(t,idx.ByName["atlas"]);require.NotEmpty(t,idx.ByName["nova"])
 require.Equal(t,"archived",idx.Rows[idx.ByDenom[idx.ByName["atlas"]]].Project.Status)
 require.Equal(t,"pending",idx.Rows[idx.ByDenom[idx.ByName["nova"]]].Project.Status)
 after,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,before,after)
 restored,next,_:=mount(t,dbm.NewMemDB())
 next=next.WithBlockTime(ctx.BlockTime())
 require.NoError(t,restored.InitGenesis(next,before))
 got,e:=restored.PortfolioIndex(next);require.NoError(t,e);require.Equal(t,idx,got)
}

func TestPersistentPortfolioIndexTransition(t *testing.T){
 s,ctx,alice,_:=projectFixture(t)
 ctx=ctx.WithChainID("portfolio-fixture").WithBlockHeight(100)
 raw,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 sum:=sha256.Sum256(raw);pin:=hex.EncodeToString(sum[:])
 require.Error(t,s.InstallPortfolioIndex(ctx,99,pin))
 require.Error(t,s.InstallPortfolioIndex(ctx,100,strings.Repeat("0",64)))
 before,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,raw,before)
 require.NoError(t,s.InstallPortfolioIndex(ctx,100,pin))
 require.Error(t,s.InstallPortfolioIndex(ctx,100,pin))
 require.Equal(t,[]byte("3"),ctx.KVStore(s.Key).Get([]byte(portfolioVersionKey)))
 require.NoError(t,s.Manage(ctx,alice,bindAtlas(),action("activate")))
 idx,e:=s.PortfolioIndex(ctx);require.NoError(t,e);require.Equal(t,"active",idx.Rows[0].Project.Status)
 require.NoError(t,s.Manage(ctx,alice,action("pause"),action("archive")))
 _,req:=inputs();req[0].Name="beta"
 require.NoError(t,s.Apply(ctx,now+policy.Wait,nil,req))
 ctx=ctx.WithBlockTime(time.Unix(now+policy.Wait,0))
 require.NoError(t,s.Manage(ctx,alice,ProjectAction{Kind:"bind",Project:"nova",Creator:"studio"}))
 raw,e=s.ExportGenesis(ctx);require.NoError(t,e)
 var g Genesis;require.NoError(t,json.Unmarshal(raw,&g));require.NotNil(t,g.Portfolio)
 require.Len(t,g.Portfolio.ByOwner[owner],2);require.Len(t,g.Portfolio.LiveByOwner[owner],1)
 idx,e=s.PortfolioIndex(ctx);require.NoError(t,e);require.Equal(t,*g.Portfolio,idx)
 restored,next,_:=mount(t,dbm.NewMemDB());next=next.WithChainID(ctx.ChainID()).WithBlockTime(ctx.BlockTime())
 require.NoError(t,restored.InitGenesis(next,raw))
 after,e:=restored.ExportGenesis(next);require.NoError(t,e);require.Equal(t,raw,after)
 // Independent derived index must match the validated source journal.
 delete(g.Portfolio.ByName,"atlas")
 bad,e:=json.Marshal(g);require.NoError(t,e)
 require.Error(t,(AppModule{}).ValidateGenesis(nil,nil,bad))
 empty,emptyCtx,_:=mount(t,dbm.NewMemDB());emptyCtx=emptyCtx.WithChainID(ctx.ChainID())
 require.Error(t,empty.InitGenesis(emptyCtx,bad))
 corrupted,_:=ctx.CacheContext()
 var stored projectData
 require.NoError(t,decode(corrupted.KVStore(s.Key).Get([]byte(projectsKey)),&stored))
 delete(stored.Portfolio.ByName,"atlas")
 encoded,e:=json.Marshal(stored);require.NoError(t,e)
 corrupted.KVStore(s.Key).Set([]byte(projectsKey),encoded)
 _,e=s.ExportGenesis(corrupted);require.Error(t,e)
 require.Error(t,s.Manage(corrupted,alice,ProjectAction{Kind:"activate",Project:"nova"}))
 missing,_:=ctx.CacheContext();missing.KVStore(s.Key).Delete([]byte(portfolioVersionKey))
 _,e=s.PortfolioIndex(missing);require.Error(t,e)
 good,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,raw,good)
}
