package registry

import(
 "testing"
 "github.com/stretchr/testify/require"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestMultiRegistryDistinctClaims(t *testing.T){
 ctx,s,a,_:=setup(t)
 first,e:=OpenBatch(ctx,s,[]Request{a});require.NoError(t,e)
 v3,e:=PromoteMulti(ctx,first);require.NoError(t,e)
 require.Equal(t,MultiVersion,v3.Version);require.Empty(t,v3.ByOwner)
 b:=Request{alice,2,"second","200",6}
 next,e:=OpenBatch(ctx,v3,[]Request{b});require.NoError(t,e)
 require.Len(t,next.ByOwnerSet[alice],2);require.Len(t,next.Projects,2)
 require.Len(t,v3.Projects,1)
 for _,bad:=range []Request{{alice,1,"other","1",6},{alice,2,"alpha","1",6},{bob,2,"other","1",6}}{
  got,e:=OpenBatch(ctx,v3,[]Request{bad});require.Error(t,e);require.Equal(t,v3,got)
 }
 ctx.Eligible[alice]=false
 _,e=OpenBatch(ctx,v3,[]Request{b});require.Error(t,e)
 require.NoError(t,Check(ctx,next))
 ctx.Eligible[alice]=true
 ctx.LastArchivedSlots=map[uint64]int64{2:ctx.Now}
 got,e:=OpenBatch(ctx,v3,[]Request{b});require.Error(t,e);require.Equal(t,v3,got)
 ctx.Now+=creator.Wait
 _,e=OpenBatch(ctx,v3,[]Request{b});require.NoError(t,e)
 next.ByOwnerSet[alice]=next.ByOwnerSet[alice][:1]
 require.Error(t,Check(ctx,next))
}
