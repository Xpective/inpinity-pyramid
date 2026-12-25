package replay

import (
 "errors"
 "testing"

 "cosmossdk.io/log/v2"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

// Actual SDK IAVL multistore, committed/reopened from LevelDB. The second
// store is a synthetic companion marker, not actual BankKeeper custody.
// No mounted daemon store, source admission or production migration.
func TestCompactSDKCacheAndReopen(t *testing.T){
 dir:=t.TempDir()
 open:=func()(dbm.DB,storetypes.CommitMultiStore,sdk.Context,*storetypes.KVStoreKey,*storetypes.KVStoreKey){
  t.Helper()
  db,err:=dbm.NewGoLevelDB("compact-review",dir,nil);require.NoError(t,err)
  key,side:=storetypes.NewKVStoreKey("economic_compact_review"),storetypes.NewKVStoreKey("economic_companion_review")
  ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
  ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil);ms.MountStoreWithDB(side,storetypes.StoreTypeIAVL,nil)
  require.NoError(t,ms.LoadLatestVersion())
  ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:"economic-compact-review",Height:ms.LastCommitID().Version+1},false,log.NewNopLogger())
  return db,ms,ctx,key,side
 }
 visit:=func(ctx sdk.Context,key *storetypes.KVStoreKey)VisitKV{return func(f func([]byte,[]byte)error)error{
  it:=ctx.KVStore(key).Iterator(nil,nil);defer it.Close()
  for ;it.Valid();it.Next(){if err:=f(it.Key(),it.Value());err!=nil{return err}}
  return nil
 }}
 db,ms,ctx,key,side:=open()
 require.NoError(t,InitCompactStore(ctx.KVStore(key)))
 records:=compactRecords(33)
 root,count:=EmptyRoot(),uint64(0)
 for _,r:=range records[:32]{
  cache,write:=ctx.CacheContext()
  next,n,err:=StageCompactInsert(cache.KVStore(key),root,count,r);require.NoError(t,err)
  cache.KVStore(side).Set([]byte("observed"),[]byte{byte(n)})
  write();root,count=next,n
 }
 require.NoError(t,ReviewCompactStore(ctx.KVStore(key),root,records[:32],visit(ctx,key)))
 trial,_:=ctx.CacheContext()
 _,_,err:=StageCompactInsert(trial.KVStore(key),root,count,records[32]);require.NoError(t,err)
 trial.KVStore(side).Set([]byte("observed"),[]byte{33})
 // Late validation failure: never publish the child cache.
 failure:=errors.New("disposable late companion rejection");require.Error(t,failure)
 got,n,err:=CompactStoreRoot(ctx.KVStore(key));require.NoError(t,err);require.Equal(t,root,got);require.Equal(t,count,n)
 require.Equal(t,[]byte{32},ctx.KVStore(side).Get([]byte("observed")))
 id:=ms.Commit();require.NoError(t,db.Close())
 db,ms,ctx,key,side=open();defer db.Close()
 require.Equal(t,id,ms.LastCommitID());require.NoError(t,ReviewCompactStore(ctx.KVStore(key),root,records[:32],visit(ctx,key)))
 require.Equal(t,[]byte{32},ctx.KVStore(side).Get([]byte("observed")))
 cache,write:=ctx.CacheContext()
 next,n,err:=StageCompactInsert(cache.KVStore(key),root,count,records[32]);require.NoError(t,err);require.EqualValues(t,33,n)
 cache.KVStore(side).Set([]byte("observed"),[]byte{33});write()
 require.NoError(t,ReviewCompactStore(ctx.KVStore(key),next,records,visit(ctx,key)))
 duplicate,_:=ctx.CacheContext()
 _,_,err=StageCompactInsert(duplicate.KVStore(key),next,n,records[32]);require.Error(t,err)
 require.Equal(t,[]byte{33},ctx.KVStore(side).Get([]byte("observed")))
 ref,err:=BuildCompactArchive(records);require.NoError(t,err);require.Equal(t,ref.Root(),next)
}
