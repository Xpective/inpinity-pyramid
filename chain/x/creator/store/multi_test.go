package store

import(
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

func TestMultiRegistryMigrationAndIndependentArchive(t *testing.T){
 s,ctx,alice,bob:=projectFixture(t)
 ctx=ctx.WithChainID("multi-fixture").WithBlockHeight(100)
 require.NoError(t,s.Manage(ctx,alice,bindAtlas(),action("activate")))
 pin:=func()string{raw,e:=s.ExportGenesis(ctx);require.NoError(t,e);h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
 require.Error(t,s.InstallMultiRegistry(ctx,100,pin()))
 require.NoError(t,s.InstallPortfolioIndex(ctx,100,pin()))
 before,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 require.Error(t,s.InstallMultiRegistry(ctx,99,pin()))
 require.Error(t,s.InstallMultiRegistry(ctx,100,"wrong"))
 after,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,before,after)
 require.NoError(t,s.InstallMultiRegistry(ctx,100,pin()))
 require.Error(t,s.InstallMultiRegistry(ctx,100,pin()))
 require.Equal(t,[]byte("3"),ctx.KVStore(s.Key).Get([]byte(multiRegistryKey)))
 _,req:=inputs();req[0].Name="beta";req[0].Slot=4
 require.NoError(t,s.Apply(ctx,now,nil,req))
 g,e:=s.load(ctx);require.NoError(t,e)
 require.Equal(t,registry.MultiVersion,g.Registry.Version);require.Len(t,g.Registry.ByOwnerSet[owner],2)
 one,e:=s.Project(ctx,"atlas");require.NoError(t,e)
 denom:=g.Registry.Projects[1].Charter.Denom
 bind:=ProjectAction{Kind:"bind",Project:"nova",Creator:"studio",Denom:denom}
 implicit:=bind;implicit.Denom=""
 require.Error(t,s.Manage(ctx,alice,implicit))
 require.Error(t,s.Manage(ctx,bob,bind))
 require.NoError(t,s.Manage(ctx,alice,bind,ProjectAction{Kind:"activate",Project:"nova"}))
 _,e=s.reviewTokenAuthority(ctx,alice,"atlas",one.Project.Charter.Denom);require.NoError(t,e)
 _,e=s.reviewTokenAuthority(ctx,alice,"nova",denom);require.NoError(t,e)
 _,e=s.reviewTokenAuthority(ctx,alice,"atlas",denom);require.Error(t,e)
 ctx=ctx.WithBlockTime(time.Unix(now+1,0))
 require.NoError(t,s.Manage(ctx,alice,action("pause"),action("archive")))
 _,e=s.reviewTokenAuthority(ctx,alice,"nova",denom);require.NoError(t,e)
 _,e=s.reviewTokenAuthority(ctx,alice,"atlas",one.Project.Charter.Denom);require.Error(t,e)
 idx,e:=s.PortfolioIndex(ctx);require.NoError(t,e)
 require.Len(t,idx.ByOwner[owner],2);require.Equal(t,[]string{denom},idx.LiveByOwner[owner])
 _,req=inputs();req[0].Name="gamma"
 require.Error(t,s.Apply(ctx,now+policy.Wait,nil,req))
 ctx=ctx.WithBlockTime(time.Unix(now+1+policy.Wait,0))
 req[0].Name="alpha";require.Error(t,s.Apply(ctx,ctx.BlockTime().Unix(),nil,req))
 req[0].Name="gamma";require.NoError(t,s.Apply(ctx,ctx.BlockTime().Unix(),nil,req))
 require.NoError(t,s.Manage(ctx,alice,ProjectAction{Kind:"bind",Project:"third",Creator:"studio",Denom:"factory/"+owner+"/gamma"}))
 raw,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 restored,next,_:=mount(t,dbm.NewMemDB());next=next.WithChainID(ctx.ChainID()).WithBlockHeight(101).WithBlockTime(ctx.BlockTime())
 require.NoError(t,restored.InitGenesis(next,raw))
 after,e=restored.ExportGenesis(next);require.NoError(t,e);require.Equal(t,raw,after)
 _,e=restored.reviewTokenAuthority(next,alice,"nova",denom);require.NoError(t,e)
 require.NoError(t,json.Unmarshal(raw,&g));delete(g.Evidence.LastArchivedSlots,2)
 require.Error(t,(AppModule{}).ValidateGenesis(nil,nil,encode(t,g)))
 damaged,_:=ctx.CacheContext();damaged.KVStore(s.Key).Delete([]byte(multiRegistryKey))
 _,e=s.ExportGenesis(damaged);require.Error(t,e)
 after,e=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,raw,after)
}


func TestMultiMigrationRetainsLegacyArchiveCooldown(t *testing.T){
 s,ctx,alice,_:=projectFixture(t)
 ctx=ctx.WithChainID("archive-migration-fixture").WithBlockHeight(100)
 require.NoError(t,s.Manage(ctx,alice,bindAtlas(),action("activate"),action("pause"),action("archive")))
 pin:=func()string{raw,e:=s.ExportGenesis(ctx);require.NoError(t,e);h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
 require.NoError(t,s.InstallPortfolioIndex(ctx,100,pin()))
 require.NoError(t,s.InstallMultiRegistry(ctx,100,pin()))
 g,e:=s.load(ctx);require.NoError(t,e)
 require.EqualValues(t,now,g.Evidence.LastArchivedSlots[2])
 _,req:=inputs();req[0].Name="beta"
 require.Error(t,s.Apply(ctx,now+policy.Wait-1,nil,req))
 // The independently claimed slot 4 has already matured, so the old
 // slot 2 archive does not prevent reserving a different project.
 req[0].Slot=4
 require.NoError(t,s.Apply(ctx,now,nil,req))
 require.NoError(t,s.Manage(ctx,alice,ProjectAction{Kind:"bind",Project:"nova",Creator:"studio",Denom:"factory/"+owner+"/beta"}))
 ctx=ctx.WithBlockTime(time.Unix(now+policy.Wait,0))
 req[0].Slot=2;req[0].Name="gamma"
 require.NoError(t,s.Apply(ctx,ctx.BlockTime().Unix(),nil,req))
 require.NoError(t,s.Manage(ctx,alice,ProjectAction{Kind:"bind",Project:"third",Creator:"studio",Denom:"factory/"+owner+"/gamma"}))
 idx,e:=s.PortfolioIndex(ctx);require.NoError(t,e)
 require.Len(t,idx.ByOwner[owner],3);require.Len(t,idx.LiveByOwner[owner],2)
 require.Len(t,idx.BySlot[2],2)
}
