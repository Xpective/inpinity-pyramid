package replay

import(
 "testing"
 "cosmossdk.io/log/v2"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

// Disposable serial shared-meter review. Real SDK KV gas is charged
// once per accepted batch; no BaseApp mempool or consensus policy is
// installed. The allowance is intentionally conservative fixture input.
func TestCompactBlockCapacitySDKReview(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 key:=storetypes.NewKVStoreKey("compact_block_capacity_review")
 ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil);require.NoError(t,ms.LoadLatestVersion())
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:"compact-block-review",Height:1},false,log.NewNopLogger())
 require.NoError(t,InitCompactStore(ctx.KVStore(key)))
 const limit uint64=10000000
 meter:=storetypes.NewGasMeter(limit)
 p:=CompactBlockPolicy{SafetyReserve:3000000,BatchOverhead:20000,PerRecord:500000}
 work:=CompactWork{Reads:260*64,ReadBytes:1<<26,Writes:258*64,WriteBytes:1<<26}
 records:=compactRecords(192);root,count:=EmptyRoot(),uint64(0)
 for i:=0;i<3;i++{
  n,budget,err:=PlanCompactBlockBatch(limit,meter.GasConsumed(),p,32);require.NoError(t,err);require.Positive(t,n)
  tx,publish:=ctx.CacheContext();tx=tx.WithGasMeter(storetypes.NewGasMeter(budget))
  next,total,_,err:=RegisterCompactBatchBounded(func()(KV,func()){child,write:=tx.CacheContext();return child.KVStore(key),write},root,count,records[int(count):int(count)+n],work)
  require.NoError(t,err)
  used:=tx.GasMeter().GasConsumed();require.Positive(t,used);require.LessOrEqual(t,used,budget)
  meter.ConsumeGas(used,"private economic batch")
  require.LessOrEqual(t,meter.GasConsumed(),limit-p.SafetyReserve)
  publish();root,count=next,total
  if i==0{
   // A conflicting candidate reaches a late duplicate after one staged
   // insertion. Charge the real work even when its state is discarded.
   n,budget,err:=PlanCompactBlockBatch(limit,meter.GasConsumed(),p,2);require.NoError(t,err);require.Equal(t,2,n)
   failed,_:=ctx.CacheContext();failed=failed.WithGasMeter(storetypes.NewGasMeter(budget))
   h,m,_,err:=RegisterCompactBatchBounded(func()(KV,func()){child,write:=failed.CacheContext();return child.KVStore(key),write},root,count,[]Record{records[191],records[0]},work)
   require.Error(t,err);require.Equal(t,Hash{},h);require.Zero(t,m)
   charged:=failed.GasMeter().GasConsumed();require.Positive(t,charged);require.LessOrEqual(t,charged,budget)
   meter.ConsumeGas(charged,"rejected private economic batch")
   require.LessOrEqual(t,meter.GasConsumed(),limit-p.SafetyReserve)
   unchanged,unchangedCount,err:=CompactStoreRoot(ctx.KVStore(key));require.NoError(t,err);require.Equal(t,root,unchanged);require.Equal(t,count,unchangedCount)
   require.Nil(t,ctx.KVStore(key).Get(activeKey))
   t.Logf("shared meter rejected batch gas=%d cumulative=%d",charged,meter.GasConsumed())
  }
  t.Logf("shared meter batch=%d records=%d actual=%d cumulative=%d",i+1,n,used,meter.GasConsumed())
 }
 archive,err:=BuildCompactArchive(records[:int(count)]);require.NoError(t,err);require.Equal(t,archive.Root(),root)
 // Other work may consume the remaining economic allowance. No batch
 // can then be admitted, even though the block itself still has gas.
 meter.ConsumeGas(limit-p.SafetyReserve-meter.GasConsumed(),"fixture other work")
 n,budget,err:=PlanCompactBlockBatch(limit,meter.GasConsumed(),p,1);require.NoError(t,err);require.Zero(t,n);require.Zero(t,budget)
 actual,actualCount,err:=CompactStoreRoot(ctx.KVStore(key));require.NoError(t,err);require.Equal(t,root,actual);require.Equal(t,count,actualCount)
}
