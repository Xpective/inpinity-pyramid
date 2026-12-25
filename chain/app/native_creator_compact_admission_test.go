package app

import(
 "encoding/hex"
 "testing"

 "cosmossdk.io/log/v2"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

// The existing signed Creator fixture authenticates the projects store
// and matches the payment records to committed bank movements BEFORE
// this helper is called. Import only historical identities. Each of four
// independent SDK IAVL databases receives identical ordered input and
// reopens its committed prefix; there is deliberately no BankKeeper or
// payout callback in these replay databases. Not a CometBFT network.
func verifyCreatorCompactAdmission(t *testing.T,identity monetary.NativeCheckpointIdentity,cfg creator.DraftFundingConfig,expected []creator.DraftFundingRecord,proof money.MonetaryStateValue){
 t.Helper()
 asHash:=func(s string)replay.Hash{
  t.Helper();b,err:=hex.DecodeString(s);require.NoError(t,err);require.Len(t,b,32)
  var h replay.Hash;copy(h[:],b);return h
 }
 source:=replay.SourceCheckpoint{Chain:identity.ChainID,Genesis:asHash(identity.GenesisHash),AppHash:asHash(identity.AppHash),Height:identity.StateHeight}
 require.Len(t,expected,3)
 records:=make([]replay.Record,0,len(expected))
 for _,payment:=range expected{
  r,err:=replay.VerifyCreatorFundingRecord(source,cfg,payment,proof);require.NoError(t,err)
  require.Equal(t,"creator-funding",r.Kind);require.Equal(t,asHash(payment.ID),r.ID)
  records=append(records,r)
 }
 changed:=expected[0];changed.Allocation.Units="1"
 _,err:=replay.VerifyCreatorFundingRecord(source,cfg,changed,proof);require.Error(t,err)
 altered:=proof;altered.Value=append([]byte(nil),proof.Value...);altered.Value[0]^=1
 _,err=replay.VerifyCreatorFundingRecord(source,cfg,expected[0],altered);require.Error(t,err)
 foreign:=source;foreign.Genesis[0]^=1
 _,err=replay.VerifyCreatorFundingRecord(foreign,cfg,expected[0],proof);require.Error(t,err)
 wrongRoot:=source;wrongRoot.AppHash[0]^=1
 _,err=replay.VerifyCreatorFundingRecord(wrongRoot,cfg,expected[0],proof);require.Error(t,err)
 ref,err:=replay.BuildCompactArchive(records);require.NoError(t,err)
 var commonRoot replay.Hash
 var commonCommit storetypes.CommitID
 for i:=0;i<4;i++{
  dir:=t.TempDir()
  open:=func()(dbm.DB,storetypes.CommitMultiStore,sdk.Context,*storetypes.KVStoreKey){
   db,e:=dbm.NewGoLevelDB("creator-replay",dir,nil);require.NoError(t,e)
   key:=storetypes.NewKVStoreKey("creator_replay_review")
   ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
   ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil)
   require.NoError(t,ms.LoadLatestVersion())
   ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:source.Chain,Height:ms.LastCommitID().Version+1},false,log.NewNopLogger())
   return db,ms,ctx,key
  }
  visit:=func(ctx sdk.Context,key *storetypes.KVStoreKey)replay.VisitKV{return func(f func([]byte,[]byte)error)error{
   it:=ctx.KVStore(key).Iterator(nil,nil);defer it.Close()
   for ;it.Valid();it.Next(){if e:=f(it.Key(),it.Value());e!=nil{return e}}
   return nil
  }}
  db,ms,ctx,key:=open()
  require.NoError(t,replay.InitCompactStore(ctx.KVStore(key)))
  root,n:=replay.EmptyRoot(),uint64(0)
  for _,r:=range records[:2]{
   cache,write:=ctx.CacheContext()
   root,n,err=replay.StageCompactInsert(cache.KVStore(key),root,n,r);require.NoError(t,err)
   write()
  }
  discarded,_:=ctx.CacheContext()
  _,_,err=replay.StageCompactInsert(discarded.KVStore(key),root,n,records[2]);require.NoError(t,err)
  require.NoError(t,replay.ReviewCompactStore(ctx.KVStore(key),root,records[:2],visit(ctx,key)))
  id:=ms.Commit();require.NoError(t,db.Close())
  db,ms,ctx,key=open()
  require.Equal(t,id,ms.LastCommitID())
  require.NoError(t,replay.ReviewCompactStore(ctx.KVStore(key),root,records[:2],visit(ctx,key)))
  duplicate:=records[0];duplicate.Evidence[0]^=1
  rejected,_:=ctx.CacheContext()
  _,_,err=replay.StageCompactInsert(rejected.KVStore(key),root,n,duplicate);require.Error(t,err)
  cache,write:=ctx.CacheContext()
  root,n,err=replay.StageCompactInsert(cache.KVStore(key),root,n,records[2]);require.NoError(t,err);write()
  require.EqualValues(t,len(records),n);require.Equal(t,ref.Root(),root)
  require.NoError(t,replay.ReviewCompactStore(ctx.KVStore(key),root,records,visit(ctx,key)))
  for _,r:=range records{
   p,e:=replay.CompactStoreProof(ctx.KVStore(key),root,r);require.NoError(t,e);require.True(t,replay.Verify(root,r,p))
  }
  final:=ms.Commit();require.NoError(t,db.Close())
  if i==0{commonRoot,commonCommit=root,final}else{require.Equal(t,commonRoot,root);require.Equal(t,commonCommit,final)}
 }
 t.Log("Historical signed Creator payment memberships imported once in four independent reopened IAVL stores; equal compact roots and multistore commit IDs")
}
