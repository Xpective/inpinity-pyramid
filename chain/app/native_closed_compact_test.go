package app

import(
 "testing"
 "cosmossdk.io/log/v2"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

// Actual SDK cache registration of a pair reconstructed by the signed
// principal fixture. The owning refund has already happened; this store
// never calls BankKeeper or makes another economic transfer.
func reviewClosedCitizenCompact(t *testing.T,pair [2]replay.Record){
 t.Helper()
 db:=dbm.NewMemDB();defer db.Close()
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 key:=storetypes.NewKVStoreKey("closed_citizen_review")
 ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil);require.NoError(t,ms.LoadLatestVersion())
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:"closed-citizen-review",Height:1},false,log.NewNopLogger())
 require.NoError(t,replay.InitCompactStore(ctx.KVStore(key)))
 begin:=func()(replay.KV,func()){cache,write:=ctx.CacheContext();return cache.KVStore(key),write}
 root,n,err:=replay.RegisterCompactClosure(begin,replay.EmptyRoot(),0,pair);require.NoError(t,err);require.EqualValues(t,2,n)
 _,_,err=replay.RegisterCompactClosure(begin,root,n,pair);require.Error(t,err)
 mixed:=pair;mixed[0].ID[0]^=1
 _,_,err=replay.RegisterCompactClosure(begin,root,n,mixed);require.Error(t,err)
 visit:=func(f func([]byte,[]byte)error)error{it:=ctx.KVStore(key).Iterator(nil,nil);defer it.Close();for ;it.Valid();it.Next(){if e:=f(it.Key(),it.Value());e!=nil{return e}};return it.Error()}
 require.NoError(t,replay.ReviewCompactStore(ctx.KVStore(key),root,pair[:],visit))
 for _,record:=range pair{proof,err:=replay.CompactStoreProof(ctx.KVStore(key),root,record);require.NoError(t,err);require.True(t,replay.Verify(root,record,proof))}
}
