package app

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "math/rand"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// Real signed SDK messages, BankKeeper, ABCI commits and snapshot image;
// disposable ordinary app with synthetic funds, no chaind routes.
func TestSignedNativeDraftFundingRecovery(t *testing.T){
 ownerKey,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(ownerKey.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 cfg:=creator.DraftFundingConfig{ChainID:restoreChain,Destination:peer,Minimum:"100"}
 start:=time.Unix(1700000000,0).UTC()
 last:=start
 open:=func(db dbm.DB)(*App,creator.Keeper){
  t.Helper()
  t.Cleanup(func(){require.NoError(t,db.Close())})
  claims:=creator.Keeper{Store:creator.Store{Key:storetypes.NewKVStoreKey(creator.ModuleName)}}
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(claims.Store.Key)})
  fixtureServer{escrow.Keeper{},claims}.registerWithFunding(a,func(ctx sdk.Context,addr sdk.AccAddress,name,units string)error{
   _,e:=claims.FundDraftFromSDK(ctx,a.BankKeeper,cfg,addr,name,units);return e
  })
  return a,claims
 }
 db:=dbm.NewMemDB()
 a,claims:=open(db)
 startup:=simtestutil.DefaultStartUpConfig();defer startup.DB.Close()
 vals,e:=startup.ValidatorSet();require.NoError(t,e)
 native:=func(n int64)sdk.Coin{return sdk.NewInt64Coin(lock.NativeDenom,n)}
 state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,ownerKey.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(native(1000))},
  banktypes.Balance{Address:peer.String(),Coins:sdk.NewCoins(native(1))})
 require.NoError(t,e)
 genesis,expected:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,e:=json.Marshal(state);require.NoError(t,e)
 pin:=sha256.Sum256(raw);cfg.GenesisHash=hex.EncodeToString(pin[:])
 params:=*simtestutil.DefaultConsensusParams
 _,e=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight(),Time:last})}
 step:=func(h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  last=start.Add(time.Duration(h)*time.Second)
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:last,NextValidatorsHash:vals.Hash(),Txs:txs})
  require.NoError(t,e);require.Len(t,res.TxResults,len(txs))
  _,e=a.Commit();require.NoError(t,e);assertBankSupply(t,a);return res.TxResults
 }
 step(1)
 mod:=creator.AppModule{Store:claims.Store};mod.InitGenesis(view(),nil,mod.DefaultGenesis(nil))
 supply:=a.BankKeeper.GetSupply(view(),lock.NativeDenom)
 check:=func(o,p int64){
  t.Helper();require.Equal(t,native(o),a.BankKeeper.GetBalance(view(),owner,lock.NativeDenom))
  require.Equal(t,native(p),a.BankKeeper.GetBalance(view(),peer,lock.NativeDenom))
  require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))
 }
 sign:=func(key *secp256k1.PrivKey,addr sdk.AccAddress,msgs ...sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(),addr);require.NotNil(t,acc)
  tx,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)),a.TxConfig(),msgs,nil,1000000,restoreChain,
   []uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key);require.NoError(t,e)
  bz,e:=a.TxConfig().TxEncoder()(tx);require.NoError(t,e);return bz
 }
 tx:=func(msgs ...sdk.Msg)[]byte{return sign(ownerKey,owner,msgs...)}
 draft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"pitrone"}
 fund:=&MsgFundCreatorDraft{Owner:owner.String(),Name:"pitrone",Units:"100"}
 success:=func(h int64,bz []byte){t.Helper();out:=step(h,bz)[0];require.Zero(t,out.Code,out.Log)}
 fail:=func(h int64,bz []byte){t.Helper();require.NotZero(t,step(h,bz)[0].Code)}
 success(2,tx(draft))
 initial,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 fail(3,sign(peerKey,owner,fund));check(1000,1)
 bad:=*fund;bad.Units="1001";fail(4,tx(&bad));check(1000,1)
 bad=*fund;bad.Units="99";fail(5,tx(&bad));check(1000,1)
 // First message transfers funds and records evidence, second fails.
 // SDK transaction rollback must discard both; ante sequence can advance.
 fail(6,tx(fund,draft));check(1000,1)
 after,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,initial,after)
 signed:=tx(fund)
 success(7,signed);check(900,101)
 origin,e:=claims.Store.ReviewProjectOrigin(view(),owner,"pitrone",access.OriginPublic,cfg.GenesisHash);require.NoError(t,e)
 hash:=sha256.Sum256(signed)
 allocation:=access.NativeFundingAllocation{ChainID:restoreChain,GenesisHash:cfg.GenesisHash,TxHash:hex.EncodeToString(hash[:]),MsgIndex:0,TransferIndex:0,
  Source:hex.EncodeToString(owner),Destination:hex.EncodeToString(peer),Denom:lock.NativeDenom,Units:"100",Height:7}
 id,e:=access.FundingAllocationID(allocation);require.NoError(t,e)
 _,e=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.Error(t,e)
 fail(8,signed);check(900,101)
 record,e:=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.NoError(t,e)
 require.Equal(t,origin,record.Origin);require.Equal(t,allocation,record.Allocation)
 _,e=claims.Store.ReviewDraftFunding(view(),cfg,peer,"pitrone",id);require.Error(t,e)
 other:=cfg;other.GenesisHash=hex.EncodeToString(make([]byte,32))
 _,e=claims.Store.ReviewDraftFunding(view(),other,owner,"pitrone",id);require.Error(t,e)
 // A plain bank transfer does not create dedicated project evidence.
 success(9,tx(banktypes.NewMsgSend(owner,peer,sdk.NewCoins(native(10)))));check(890,111)
 exported,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 var g creator.Genesis;require.NoError(t,json.Unmarshal(exported,&g));require.Len(t,g.DraftFunding,1)
 _,e=claims.Store.Project(view(),"pitrone");require.Error(t,e)
 denom:="factory/"+hex.EncodeToString(owner)+"/pitrone"
 require.True(t,a.BankKeeper.GetSupply(view(),denom).IsZero())
 image:=recoveryImage(t,db)
 restored,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e)
 a,claims=open(restored)
 require.EqualValues(t,9,a.LastBlockHeight());check(890,111)
 got,e:=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.NoError(t,e);require.Equal(t,record,got)
 recovered,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,exported,recovered)
 pyramid,_:=exportPyramidGenesis(t,a);assertProductionGenesisEquivalent(t,expected,pyramid)
}
