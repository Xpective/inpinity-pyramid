package store

import (
 "encoding/hex"
 "testing"

 "github.com/stretchr/testify/require"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

func TestPublicCharterNamespaceIncludesUnboundAndArchived(t *testing.T){
 s,ctx,alice,bob:=projectFixture(t)
 g,e:=s.load(ctx);require.NoError(t,e)
 require.NotEmpty(t,g.Registry.Projects)
 occupied:=g.Registry.Projects[0].Charter.Denom
 free,e:=factory.Denom(hex.EncodeToString(bob),"nova");require.NoError(t,e)
 require.Error(t,publicNamespaceAvailable(g,"nova",occupied))
 require.NoError(t,publicNamespaceAvailable(g,"nova",free))
 require.NoError(t,s.Manage(ctx,alice,bindAtlas(),action("activate")))
 g,e=s.load(ctx);require.NoError(t,e)
 require.Error(t,publicNamespaceAvailable(g,"atlas",free))
 require.NoError(t,s.Manage(ctx,alice,action("pause"),action("archive")))
 g,e=s.load(ctx);require.NoError(t,e)
 require.Error(t,publicNamespaceAvailable(g,"atlas",free))
 require.Error(t,publicNamespaceAvailable(g,"nova",occupied))
 require.NoError(t,publicNamespaceAvailable(g,"nova",free))
}
