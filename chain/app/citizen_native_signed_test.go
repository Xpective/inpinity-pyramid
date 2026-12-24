package app

import (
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
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// Signed SDK messages and committed ABCI blocks on a disposable ordinary
// app with synthetic uinpi balances; not the native release profile.
func TestSignedNativeCitizenCustodyRecovery(t *testing.T) {
 pk,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(pk.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 vault:=escrow.NativeVault(owner)
 principal:=escrow.NativeDeposit()
 funds:=sdk.NewCoin(lock.NativeDenom,principal.Amount.MulRaw(2))
 extra:=sdk.NewInt64Coin(lock.NativeDenom,7)
 foreign:=sdk.NewInt64Coin(sdk.DefaultBondDenom,2000)
 require.NotEqual(t,lock.NativeDenom,foreign.Denom)
 start:=time.Unix(1700000000,0).UTC()
 lastTime:=start
 open:=func(db dbm.DB, restored bool)(*App,escrow.Keeper,creator.Keeper){
  t.Helper()
  t.Cleanup(func(){require.NoError(t,db.Close())})
  key:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  claims:=creator.Keeper{Store:creator.Store{Key:storetypes.NewKVStoreKey(creator.ModuleName)}}
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key,claims.Store.Key)})
  k,e:=escrow.NewNativeFixture(key,a.BankKeeper,restoreChain);require.NoError(t,e)
  fixtureServer{k,claims}.register(a)
  if restored {a.BankKeeper.AppendSendRestriction(k.Observe)}
  return a,k,claims
 }
 db:=dbm.NewMemDB()
 a,k,claims:=open(db,false)
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,e:=cfg.ValidatorSet();require.NoError(t,e)
 state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,pk.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(funds)},
  banktypes.Balance{Address:peer.String(),Coins:sdk.NewCoins(extra,foreign)})
 require.NoError(t,e)
 genesis,expected:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,e:=json.Marshal(state);require.NoError(t,e)
 params:=*simtestutil.DefaultConsensusParams
 _,e=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight(),Time:lastTime})}
 step:=func(h int64,at time.Time,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:at,NextValidatorsHash:vals.Hash(),Txs:txs})
  require.NoError(t,e);require.Len(t,res.TxResults,len(txs))
  _,e=a.Commit();require.NoError(t,e);lastTime=at
  assertBankSupply(t,a)
  return res.TxResults
 }
 step(1,start)
 require.NoError(t,k.InitNativeFixture(view()))
 m:=creator.AppModule{Store:claims.Store};m.InitGenesis(view(),nil,m.DefaultGenesis(nil))
 a.BankKeeper.AppendSendRestriction(k.Observe)
 supply:=a.BankKeeper.GetSupply(view(),lock.NativeDenom)
 balance:=func(addr sdk.AccAddress)sdk.Coin{return a.BankKeeper.GetBalance(view(),addr,lock.NativeDenom)}
 check:=func(o,v sdk.Coin){t.Helper();require.Equal(t,o,balance(owner));require.Equal(t,v,balance(vault));require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))}
 zero:=sdk.NewInt64Coin(lock.NativeDenom,0)
 sign:=func(addr sdk.AccAddress,key *secp256k1.PrivKey,chain string,gas uint64,msgs ...sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(),addr);require.NotNil(t,acc)
  signed,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)),a.TxConfig(),msgs,nil,gas,chain,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key)
  require.NoError(t,e)
  bz,e:=a.TxConfig().TxEncoder()(signed);require.NoError(t,e);return bz
 }
 const gas=1000000
 tx:=func(msgs ...sdk.Msg)[]byte{return sign(owner,pk,restoreChain,gas,msgs...)}
 deposit:=&MsgLockNativeCitizen{Owner:owner.String()}
 refund:=&MsgReleaseCitizen{Owner:owner.String()}
 claim:=&MsgClaimSlot{Owner:owner.String(),Row:2,Position:1}
 fail:=func(h int64,at time.Time,bz []byte){t.Helper();require.NotZero(t,step(h,at,bz)[0].Code)}
 success:=func(h int64,at time.Time,bz []byte){t.Helper();out:=step(h,at,bz)[0];require.Zero(t,out.Code,out.Log)}
 at:=func(n int64)time.Time{return start.Add(time.Duration(n)*time.Second)}
 fail(2,at(2),tx(deposit,deposit))
 check(funds,zero);require.False(t,view().KVStore(k.Key).Has(owner))
 fail(3,at(3),sign(owner,pk,"wrong-chain",gas,deposit))
 fail(4,at(4),sign(owner,peerKey,restoreChain,gas,deposit))
 check(funds,zero)
 peerDeposit:=&MsgLockNativeCitizen{Owner:peer.String()}
 fail(5,at(5),sign(peer,peerKey,restoreChain,gas,peerDeposit))
 require.Equal(t,foreign,a.BankKeeper.GetBalance(view(),peer,foreign.Denom))
 require.False(t,view().KVStore(k.Key).Has(peer))
 success(6,at(6),sign(peer,peerKey,restoreChain,gas,banktypes.NewMsgSend(peer,vault,sdk.NewCoins(extra))))
 check(funds,extra)
 _,e=k.Eligible(view(),owner);require.Error(t,e)
 fail(7,at(7),tx(banktypes.NewMsgSend(owner,vault,sdk.NewCoins(principal))))
 check(funds,extra)
 signed:=tx(deposit)
 success(8,at(8),signed)
 check(funds.Sub(principal),principal.Add(extra))
 fail(9,at(9),signed)
 check(funds.Sub(principal),principal.Add(extra))
 fail(10,at(10),tx(refund))
 image:=recoveryImage(t,db)
 restored,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e)
 a,k,claims=open(restored,true)
 require.EqualValues(t,10,a.LastBlockHeight())
 check(funds.Sub(principal),principal.Add(extra))
 mature:=at(8).Add(time.Duration(lock.Year)*time.Second)
 fail(11,mature.Add(-time.Second),tx(claim))
 fail(12,mature,tx(claim,refund))
 check(funds.Sub(principal),principal.Add(extra))
 _,e=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],2);require.Error(t,e)
 success(13,mature.Add(time.Second),tx(claim))
 receipt,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],2);require.NoError(t,e)
 require.Equal(t,hex.EncodeToString(owner),receipt.Owner);require.EqualValues(t,13,receipt.Height)
 fail(14,mature.Add(2*time.Second),tx(refund,refund))
 check(funds.Sub(principal),principal.Add(extra))
 success(15,mature.Add(3*time.Second),tx(refund))
 check(funds,extra)
 _,e=k.Eligible(view(),owner);require.Error(t,e)
 success(16,mature.Add(4*time.Second),tx(deposit))
 check(funds.Sub(principal),principal.Add(extra))
 laterClaim:=&MsgClaimSlot{Owner:owner.String(),Row:2,Position:2}
 fail(17,mature.Add(5*time.Second),tx(laterClaim))
 saved:=recoveryImage(t,restored)
 finalDB,e:=restoreImage(saved,sha256.Sum256(saved));require.NoError(t,e)
 a,k,claims=open(finalDB,true)
 require.EqualValues(t,17,a.LastBlockHeight())
 check(funds.Sub(principal),principal.Add(extra))
 got,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],2);require.NoError(t,e);require.Equal(t,receipt,got)
 _,e=k.Eligible(view(),owner);require.Error(t,e)
 nextMaturity:=mature.Add(4*time.Second+time.Duration(lock.Year)*time.Second)
 fail(18,nextMaturity.Add(-time.Second),tx(laterClaim))
 success(19,nextMaturity,tx(laterClaim))
 h,e:=k.Eligible(view(),owner);require.NoError(t,e);require.Len(t,h.Events,3)
 final,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],3);require.NoError(t,e)
 require.Equal(t,hex.EncodeToString(owner),final.Owner);require.EqualValues(t,19,final.Height)
 check(funds.Sub(principal),principal.Add(extra))
 pyramid,_:=exportPyramidGenesis(t,a);assertProductionGenesisEquivalent(t,expected,pyramid)
}
