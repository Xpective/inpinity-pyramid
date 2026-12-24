package keeper

import (
 "testing"
 "encoding/json"

 dbm "github.com/cosmos/cosmos-db"
 "github.com/stretchr/testify/require"
)

func TestLaunchIndexPinnedMigrationAtomicAppendAndRecovery(t *testing.T){
 dir:=t.TempDir()
 db,e:=dbm.NewGoLevelDB("launch-index",dir,nil);require.NoError(t,e)
 k,b,_,ctx,ms:=open(t,db)
 k.authority=multiLaunchAuthority{}
 first,e:=k.Register(ctx,alice,operation(71),"pitrone","pitrone");require.NoError(t,e)
 legacy,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Len(t,legacy.Registrations,1)
 source,e:=k.ReviewLaunchIndexSource(ctx);require.NoError(t,e)
 ms.Commit()
 ctx=ctx.WithBlockHeight(2)
 require.Error(t,k.InstallLaunchIndex(ctx,3,source))
 require.Error(t,k.InstallLaunchIndex(ctx,2,operation(1)))
 require.False(t,ctx.KVStore(k.key).Has([]byte(launchIndexMarker)))
 require.NoError(t,k.InstallLaunchIndex(ctx,2,source))
 require.Error(t,k.InstallLaunchIndex(ctx,2,source))
 require.NoError(t,k.AuditLaunchIndex(ctx))
 after,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,legacy,after)
 restored,e:=k.State(ctx,denom);require.NoError(t,e);require.Equal(t,first,restored)
 outer,_:=ctx.CacheContext()
 _,e=k.Register(outer,alice,operation(72),"nova","nova");require.NoError(t,e)
 staged,e:=k.ReviewLaunchHistory(outer,alice);require.NoError(t,e);require.Len(t,staged.Registrations,2)
 require.NoError(t,k.AuditLaunchIndex(outer))
 after,e=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,legacy,after)
 _,e=k.Operation(ctx,operation(72));require.Error(t,e)
 _,e=k.Register(ctx,alice,operation(72),"nova","nova");require.NoError(t,e)
 _,e=k.Execute(ctx,alice,operation(73),denom,"close","");require.NoError(t,e)
 require.NoError(t,k.AuditLaunchIndex(ctx))
 want,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Len(t,want.Registrations,2)
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 commit:=ms.Commit();require.NoError(t,db.Close())
 db,e=dbm.NewGoLevelDB("launch-index",dir,nil);require.NoError(t,e);defer db.Close()
 k,_,_,ctx,ms=open(t,db);require.Equal(t,commit,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(3)
 require.NoError(t,k.AuditLaunchIndex(ctx))
 got,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,want,got)
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,true))
 for _,fault:=range []string{"marker","record","receipt","index"}{
  child,_:=ctx.CacheContext();kv:=child.KVStore(k.key)
  switch fault{
  case "marker":kv.Delete([]byte(launchIndexMarker))
  case "record":kv.Delete(recordKey(denom))
  case "receipt":kv.Delete(receiptKey(operation(71)))
  case "index":kv.Set([]byte(launchIndexKey),[]byte("{}"))
  }
  _,e=k.ReviewLaunchHistory(child,alice);require.Error(t,e,fault)
  require.Error(t,k.AuditLaunchIndex(child),fault)
 }
 // An independently altered but internally valid shorter index cannot
 // authenticate completeness by itself. Full reconciliation rejects it.
 child,_:=ctx.CacheContext()
 idx,ok,e:=k.readLaunchIndex(child);require.NoError(t,e);require.True(t,ok)
 idx.Entries=idx.Entries[:1]
 raw,e:=json.Marshal(idx);require.NoError(t,e)
 child.KVStore(k.key).Set([]byte(launchIndexKey),raw)
 require.Error(t,k.AuditLaunchIndex(child))
 require.NoError(t,k.AuditLaunchIndex(ctx))
}
