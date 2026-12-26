package replay

import (
 "testing"
 "cosmossdk.io/log/v2"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

// Real SDK KV gas measurement on a disposable IAVL cache, not EVM gas,
// fee quote, consensus block throughput or a production limit.
func TestCompactSDKGasReview(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 key:=storetypes.NewKVStoreKey("compact_gas_review")
 ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil);require.NoError(t,ms.LoadLatestVersion())
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:"compact-gas-review",Height:1},false,log.NewNopLogger())
 require.NoError(t,InitCompactStore(ctx.KVStore(key)))
 root,n:=EmptyRoot(),uint64(0)
 var total,max uint64
 records:=compactRecords(129)
 for _,r:=range records[:128]{
  cache,write:=ctx.CacheContext()
  cache=cache.WithGasMeter(storetypes.NewGasMeter(10000000))
  next,count,work,err:=StageCompactInsertBounded(cache.KVStore(key),root,n,r,CompactStructuralLimit())
  require.NoError(t,err);require.Positive(t,work.Writes)
  gas:=cache.GasMeter().GasConsumed();require.Positive(t,gas)
  total+=gas;if gas>max{max=gas}
  write();root,n=next,count
 }
 cache,_:=ctx.CacheContext()
 cache=cache.WithGasMeter(storetypes.NewGasMeter(10000000))
 _,_,_,err:=StageCompactInsertBounded(cache.KVStore(key),root,n,records[128],CompactWork{Reads:260,ReadBytes:1<<20,Writes:1,WriteBytes:1<<20});require.Error(t,err)
 got,count,err:=CompactStoreRoot(cache.KVStore(key));require.NoError(t,err);require.Equal(t,root,got);require.Equal(t,n,count)
 // Deliberately tiny gas allowance inside a discarded SDK cache. No
 // publication on gas exhaustion; this is not a full BaseApp tx test.
 exhausted,_:=ctx.CacheContext()
 exhausted=exhausted.WithGasMeter(storetypes.NewGasMeter(1))
 require.Panics(t,func(){_,_,_,_=StageCompactInsertBounded(exhausted.KVStore(key),root,n,records[128],CompactStructuralLimit())})
 require.True(t,exhausted.GasMeter().IsOutOfGas())
 actual,actualCount,err:=CompactStoreRoot(ctx.KVStore(key));require.NoError(t,err);require.Equal(t,root,actual);require.Equal(t,n,actualCount)
 t.Logf("SDK compact KV gas: n=%d total=%d mean=%d max=%d",n,total,total/n,max)
}
