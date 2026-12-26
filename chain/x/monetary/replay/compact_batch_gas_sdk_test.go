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

// Measure actual SDK gas (including the economic cache marker) on
// deterministic batches at a nonempty root. These are review measurements,
// not a gas price, worst-case bound or BaseApp consensus block scheduler.
func TestCompactSDKBatchGasReview(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 key:=storetypes.NewKVStoreKey("compact_batch_gas_review")
 ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil);require.NoError(t,ms.LoadLatestVersion())
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:"compact-batch-gas-review",Height:1},false,log.NewNopLogger())
 require.NoError(t,InitCompactStore(ctx.KVStore(key)))
 records:=compactRecords(320)
 root,count:=EmptyRoot(),uint64(0)
 for _,r:=range records[:256]{
  next,n,err:=StageCompactInsert(ctx.KVStore(key),root,count,r);require.NoError(t,err);root,count=next,n
 }
 // Establish committed baseline rather than relying on a populated cache.
 ms.Commit()
 ctx=sdk.NewContext(ms,cmtproto.Header{ChainID:"compact-batch-gas-review",Height:2},false,log.NewNopLogger())
 limit:=CompactWork{Reads:260*64,ReadBytes:1<<26,Writes:258*64,WriteBytes:1<<26}
 for _,size:=range []int{1,8,32,64}{
  batch:=records[256:256+size]
  run:=func(parent sdk.Context)(Hash,uint64,CompactWork,error){
   return RegisterCompactBatchBounded(func()(KV,func()){child,write:=parent.CacheContext();return child.KVStore(key),write},root,count,batch,limit)
  }
  parent,_:=ctx.CacheContext();parent=parent.WithGasMeter(storetypes.NewGasMeter(100000000))
  got,n,work,e:=run(parent);require.NoError(t,e);require.Equal(t,count+uint64(size),n)
  gas:=parent.GasMeter().GasConsumed();require.Positive(t,gas)
  expected,e:=BuildCompactArchive(records[:256+size]);require.NoError(t,e);require.Equal(t,expected.Root(),got)
  // Re-run the exact same input and base state at the measured allowance.
  exact,_:=ctx.CacheContext();exact=exact.WithGasMeter(storetypes.NewGasMeter(gas))
  same,sameCount,sameWork,e:=run(exact);require.NoError(t,e);require.Equal(t,got,same);require.Equal(t,n,sameCount);require.Equal(t,work,sameWork);require.Equal(t,gas,exact.GasMeter().GasConsumed())
  // Exhaust gas just before the successful path would finish. The
  // child cannot publish any partial root or the transaction marker.
  denied,_:=ctx.CacheContext();denied=denied.WithGasMeter(storetypes.NewGasMeter(gas-1))
  require.Panics(t,func(){_,_,_,_=run(denied)})
  require.True(t,denied.GasMeter().IsOutOfGas())
  inspection:=denied.WithGasMeter(storetypes.NewGasMeter(10000000))
  unchanged,unchangedCount,e:=CompactStoreRoot(inspection.KVStore(key));require.NoError(t,e);require.Equal(t,root,unchanged);require.Equal(t,count,unchangedCount)
  require.Nil(t,inspection.KVStore(key).Get(activeKey))
  // Check all stored KV bytes, not just the head, after failed batch.
  visit:=func(emit func([]byte,[]byte)error)(err error){
   it:=inspection.KVStore(key).Iterator(nil,nil)
   defer func(){if e:=it.Close();err==nil{err=e}}()
   // SDK v0.55 cacheMergeIterator.Error reports invalidity even at
   // normal exhaustion. Check while valid; ReviewCompactStore separately
   // requires the exact full expected keyspace (no missing/extra nodes).
   for ;it.Valid();it.Next(){
    if e:=it.Error();e!=nil{return e}
    if e:=emit(it.Key(),it.Value());e!=nil{return e}
   }
   return nil
  }
  require.NoError(t,ReviewCompactStore(inspection.KVStore(key),root,records[:256],visit))
  t.Logf("SDK batch KV gas: size=%d baseline=%d gas=%d per_record=%d reads=%d writes=%d",size,count,gas,gas/uint64(size),work.Reads,work.Writes)
 }
}
