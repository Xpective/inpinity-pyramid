package store

import (
 "testing"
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
