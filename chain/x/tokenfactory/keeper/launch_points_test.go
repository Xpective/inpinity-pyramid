package keeper

import (
 "encoding/hex"
 "encoding/json"
 "fmt"
 "testing"

 dbm "github.com/cosmos/cosmos-db"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/stretchr/testify/require"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

func TestLaunchPointMigrationAndAtomicAppend(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,_,_,ctx,_:=open(t,db)
 k.authority=multiLaunchAuthority{}
 _,e:=k.Register(ctx,alice,operation(71),"pitrone","pitrone");require.NoError(t,e)
 ctx=ctx.WithBlockHeight(2)
 pin,e:=k.ReviewLaunchIndexSource(ctx);require.NoError(t,e)
 require.NoError(t,k.InstallLaunchIndex(ctx,2,pin))
 pin,e=k.ReviewLaunchPointSource(ctx);require.NoError(t,e)
 require.Error(t,k.InstallLaunchPoints(ctx,2,operation(1)))
 require.NoError(t,k.InstallLaunchPoints(ctx,2,pin))
 require.Error(t,k.InstallLaunchPoints(ctx,2,pin))
 first,e:=k.ReviewLaunchPoint(ctx,"project","pitrone");require.NoError(t,e);require.Equal(t,denom,first.State.Record.Denom)
 n,e:=k.ReviewLaunchPointCount(ctx,alice);require.NoError(t,e);require.EqualValues(t,1,n)
 child,_:=ctx.CacheContext()
 _,e=k.Register(child,alice,operation(72),"nova","nova");require.NoError(t,e)
 n,e=k.ReviewLaunchPointCount(child,alice);require.NoError(t,e);require.EqualValues(t,2,n)
 require.NoError(t,k.AuditLaunchIndex(child))
 n,e=k.ReviewLaunchPointCount(ctx,alice);require.NoError(t,e);require.EqualValues(t,1,n)
 _,e=k.ReviewLaunchPoint(ctx,"operation",operation(72));require.Error(t,e)
 _,e=k.Register(ctx,alice,operation(72),"nova","nova");require.NoError(t,e)
 require.NoError(t,k.AuditLaunchIndex(ctx))
 for _,key:=range []string{pointIndexMarker,pointOwner(hex.EncodeToString(alice)),pointKey("project","nova")}{
  damaged,_:=ctx.CacheContext()
  damaged.KVStore(k.key).Delete([]byte(key))
  require.Error(t,k.AuditLaunchIndex(damaged),key)
 }
}

func TestLaunchPointGasScaling(t *testing.T){
 var baselineCount,baselinePoint,previousFull uint64
 for _,size:=range []int{1,10,100,1000}{
  t.Run(fmt.Sprint(size),func(t *testing.T){
   db:=dbm.NewMemDB();defer db.Close()
   k,_,_,ctx,_:=open(t,db)
   owner:=hex.EncodeToString(alice)
   // Synthetic valid primary records: isolate storage query cost, not
   // signed public admission, bank execution or a real launch benchmark.
   kv:=ctx.KVStore(k.key)
   for i:=1;i<=size;i++{
    name:=fmt.Sprintf("project%04d",i)
    c,e:=policy.Create(owner,name,"1000",6,policy.CreatorView{ClaimOwner:owner});require.NoError(t,e)
    s:=State{Schema:Schema,ChainID:network,Root:creator.AssetRoot,Project:name,Slot:uint64(i),Record:c}
    r:=Receipt{ChainID:network,Operation:operation(i),Action:"register",Denom:c.Denom,Actor:owner,Units:"0",SupplyBefore:"0",SupplyAfter:"0",Height:1}
    raw,e:=json.Marshal(s);require.NoError(t,e);kv.Set(recordKey(c.Denom),raw)
    raw,e=json.Marshal(r);require.NoError(t,e);kv.Set(receiptKey(r.Operation),raw)
   }
   ctx=ctx.WithBlockHeight(2)
   pin,e:=k.ReviewLaunchIndexSource(ctx);require.NoError(t,e)
   require.NoError(t,k.InstallLaunchIndex(ctx,2,pin))
   pin,e=k.ReviewLaunchPointSource(ctx);require.NoError(t,e)
   require.NoError(t,k.InstallLaunchPoints(ctx,2,pin))
   countCtx:=ctx.WithGasMeter(storetypes.NewGasMeter(1000000000))
   count,e:=k.ReviewLaunchPointCount(countCtx,alice);require.NoError(t,e);require.EqualValues(t,size,count)
   countGas:=uint64(countCtx.GasMeter().GasConsumed())
   pointCtx:=ctx.WithGasMeter(storetypes.NewGasMeter(1000000000))
   row,e:=k.ReviewLaunchPoint(pointCtx,"project","project0001");require.NoError(t,e);require.Equal(t,"project0001",row.State.Project)
   pointGas:=uint64(pointCtx.GasMeter().GasConsumed())
   fullCtx:=ctx.WithGasMeter(storetypes.NewGasMeter(1000000000))
   history,e:=k.ReviewLaunchHistory(fullCtx,alice);require.NoError(t,e);require.Len(t,history.Registrations,size)
   fullGas:=uint64(fullCtx.GasMeter().GasConsumed())
   t.Logf("launch point gas: projects=%d count=%d point=%d full_history=%d",size,countGas,pointGas,fullGas)
   require.Positive(t,countGas);require.Positive(t,pointGas);require.Positive(t,fullGas)
   if size==1{baselineCount,baselinePoint=countGas,pointGas}else{
    require.Equal(t,baselineCount,countGas)
    require.Equal(t,baselinePoint,pointGas)
    require.Greater(t,fullGas,previousFull)
   }
   previousFull=fullGas
  })
 }
}
