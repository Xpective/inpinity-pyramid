package app

import(
 "context"
 "encoding/json"
 "encoding/hex"
 "fmt"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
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
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

type nativeCitizenFaultBank struct{escrow.NativeBank}
func(b nativeCitizenFaultBank) SendCoins(c context.Context,from,to sdk.AccAddress,coins sdk.Coins)error{
 if e:=b.NativeBank.SendCoins(c,from,to,coins);e!=nil{return e}
 return fmt.Errorf("injected post-transfer error")
}

// Replay the same private permit after a successful bank send. The second
// attempt must be denied before a second debit, and the outer cache discarded.
type nativeCitizenReplayBank struct{escrow.NativeBank; firstOK bool}
func(b *nativeCitizenReplayBank) SendCoins(c context.Context,from,to sdk.AccAddress,coins sdk.Coins)error{
 if e:=b.NativeBank.SendCoins(c,from,to,coins);e!=nil{return e}
 b.firstOK=true
 return b.NativeBank.SendCoins(c,from,to,coins)
}

// Alter the execution context before the real bank restriction observes it.
type nativeCitizenContextBank struct{escrow.NativeBank; mutate func(sdk.Context)sdk.Context}
func(b nativeCitizenContextBank) SendCoins(c context.Context,from,to sdk.AccAddress,coins sdk.Coins)error{
 return b.NativeBank.SendCoins(b.mutate(sdk.UnwrapSDKContext(c)),from,to,coins)
}

func TestNativeCitizenCustodyBankFixture(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,nil)
}

func runNativeCitizenCustodyBankFixture(t *testing.T, candidate func(*testing.T,*App,sdk.Context,sdk.AccAddress,*storetypes.KVStoreKey), recovery ...func(*testing.T,*App,dbm.DB,sdk.Context,sdk.AccAddress,*storetypes.KVStoreKey,[]byte)){
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
 contractKey:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key);if candidate!=nil||len(recovery)>0{b.MountStores(contractKey)}})
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,e:=cfg.ValidatorSet();require.NoError(t,e)
 pk,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(pk.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 principal:=escrow.NativeDeposit();require.Equal(t,lock.NativeDepositUnits,principal.Amount.String())
 funds:=sdk.NewCoin(lock.NativeDenom,principal.Amount.MulRaw(2))
 extra:=sdk.NewInt64Coin(lock.NativeDenom,7)
 state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,[]authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,pk.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(funds)},banktypes.Balance{Address:peer.String(),Coins:sdk.NewCoins(extra)})
 require.NoError(t,e)
 genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,e:=json.Marshal(state);require.NoError(t,e)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,e=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
 _,e=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:1,Time:start,NextValidatorsHash:vals.Hash()});require.NoError(t,e)
 _,e=a.Commit();require.NoError(t,e)
 ctx,_:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2,Time:start}).CacheContext()
 k,e:=escrow.NewNativeFixture(key,a.BankKeeper,restoreChain);require.NoError(t,e)
 require.NoError(t,k.InitNativeFixture(ctx));require.Error(t,k.InitNativeFixture(ctx))
 a.BankKeeper.AppendSendRestriction(k.Observe)
 vault:=escrow.NativeVault(owner);require.NotEqual(t,escrow.Vault(owner),vault)
 supply:=a.BankKeeper.GetSupply(ctx,lock.NativeDenom)
 _,found,e:=k.ReviewNativeVaultOwner(ctx,vault);require.NoError(t,e);require.False(t,found)
 require.NoError(t,a.BankKeeper.SendCoins(ctx,peer,vault,sdk.NewCoins(extra)))
 _,e=k.Eligible(ctx.WithBlockTime(start.Add(time.Duration(lock.Year)*time.Second)),owner);require.Error(t,e)
 require.Error(t,a.BankKeeper.SendCoins(ctx,owner,vault,sdk.NewCoins(principal)))
 require.Error(t,k.LockNative(ctx.WithChainID("wrong"),owner))
 require.Error(t,k.LockNative(ctx,peer))
 damaged:=k;damaged.Bank=nativeCitizenFaultBank{a.BankKeeper}
 require.Error(t,damaged.LockNative(ctx,owner))
 for _,mutate:=range []func(sdk.Context)sdk.Context{
  func(c sdk.Context)sdk.Context{return c.WithBlockHeight(c.BlockHeight()+1)},
  func(c sdk.Context)sdk.Context{return c.WithTxBytes([]byte("different fixture transaction"))},
  func(c sdk.Context)sdk.Context{return c.WithTxIndex(c.TxIndex()+1)},
  func(c sdk.Context)sdk.Context{return c.WithBlockTime(c.BlockTime().Add(time.Second))},
  func(c sdk.Context)sdk.Context{return c.WithExecMode(sdk.ExecModeFinalize)},
 }{
  attempt:=k;attempt.Bank=nativeCitizenContextBank{a.BankKeeper,mutate}
  // Explicit simulation mode makes the final mutation non-identical.
  bound:=ctx.WithExecMode(sdk.ExecModeSimulate).WithTxBytes([]byte("original fixture transaction"))
  require.ErrorContains(t,attempt.LockNative(bound,owner),"native citizen transfer permit mismatch")
  require.Equal(t,funds,a.BankKeeper.GetBalance(ctx,owner,lock.NativeDenom))
  require.Equal(t,extra,a.BankKeeper.GetBalance(ctx,vault,lock.NativeDenom))
  require.False(t,ctx.KVStore(key).Has(owner))
 }
 require.Equal(t,funds,a.BankKeeper.GetBalance(ctx,owner,lock.NativeDenom))
 require.Equal(t,extra,a.BankKeeper.GetBalance(ctx,vault,lock.NativeDenom))
 require.False(t,ctx.KVStore(key).Has(owner))
 require.NoError(t,k.LockNative(ctx,owner))
 require.Error(t,k.LockNative(ctx,owner))
 require.Equal(t,principal.Amount.AddRaw(7),a.BankKeeper.GetBalance(ctx,vault,lock.NativeDenom).Amount)
 resolved,found,e:=k.ReviewNativeVaultOwner(ctx,vault);require.NoError(t,e);require.True(t,found);require.Equal(t,owner,resolved)
 _,found,e=k.ReviewNativeVaultOwner(ctx,escrow.NativeVault(peer));require.NoError(t,e);require.False(t,found)
 checkEVMFixtureBalances(t,a,ctx,owner,peer,vault)
 if candidate!=nil{candidate(t,a,ctx,owner,contractKey)}
 // Sequential reservations use the existing journal and actual bank in
 // a shared outer cache. The first deposit consumes the last free principal;
 // a duplicate or another unfunded deposit cannot reserve it again.
 reservations,_:=ctx.CacheContext()
 require.NoError(t,a.BankKeeper.SendCoins(reservations,owner,peer,sdk.NewCoins(principal)))
 require.NoError(t,k.LockNative(reservations,peer))
 require.Error(t,k.LockNative(reservations,peer))
 require.Error(t,k.LockNative(reservations,owner))
 bank:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(reservations,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
 a.BankKeeper.IterateAllBalances(reservations,func(addr sdk.AccAddress,coin sdk.Coin)bool{
  if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){bank.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
  return false
 })
 claims:=[]monetary.NativeCustodyClaim{}
 for _,addr:=range []sdk.AccAddress{owner,peer}{
  h,e:=k.ReviewNativeHistory(reservations,addr);require.NoError(t,e)
  state,e:=lock.Replay(h,reservations.BlockTime().Unix());require.NoError(t,e)
  require.EqualValues(t,lock.Minimum,state.Citizen)
  who:=hex.EncodeToString(addr)
  claims=append(claims,monetary.NativeCustodyClaim{ID:"citizen/"+who,Module:"citizen",Owner:who,Custody:hex.EncodeToString(escrow.NativeVault(addr)),Units:principal.Amount.String()})
 }
 derived,e:=k.ReviewNativeLiabilities(reservations,nil);require.NoError(t,e)
 require.ElementsMatch(t,claims,derived)
 // Exhaustion is normal, but a malformed reverse binding remains fatal.
 corrupt,_:=reservations.CacheContext()
 corrupt.KVStore(key).Set(escrow.NativeVault(peer),owner)
 _,e=k.ReviewNativeLiabilities(corrupt,nil);require.Error(t,e)

 require.NoError(t,monetary.ReviewNativeCustodyCoverage(bank,derived))
 for _,module:=range []string{"credit","rewards","staking"}{
  extraClaim:=monetary.NativeCustodyClaim{ID:module+"/1",Module:module,Owner:hex.EncodeToString(peer),Custody:hex.EncodeToString(vault),Units:"1"}
  _,e=k.ReviewNativeLiabilities(reservations,[]monetary.NativeCustodyClaim{extraClaim})
  require.ErrorContains(t,e,"Citizen custody reserved for principal")
 }
 require.NoError(t,monetary.ReviewNativeCustodyCoverage(bank,claims))
 over:=claims[1];over.ID="review/extra-reservation"
 require.Error(t,monetary.ReviewNativeCustodyCoverage(bank,append(claims,over)))
 require.Equal(t,principal.Amount,a.BankKeeper.GetBalance(ctx,owner,lock.NativeDenom).Amount)
 require.False(t,ctx.KVStore(key).Has(peer))
 require.Equal(t,supply,a.BankKeeper.GetSupply(ctx,lock.NativeDenom))

 require.Error(t,a.BankKeeper.SendCoins(ctx,vault,peer,sdk.NewCoins(extra)))
 mature:=ctx.WithBlockTime(start.Add(time.Duration(lock.Year)*time.Second))
 require.Error(t,k.Release(mature.WithBlockTime(mature.BlockTime().Add(-time.Second)),owner))
 _,e=k.Eligible(mature,owner);require.NoError(t,e)
 view,e:=k.ReviewNativeLifecycle(mature,owner);require.NoError(t,e)
 require.Equal(t,"decision-window",view.Status);require.True(t,view.Eligible);require.True(t,view.RefundAvailable)
 // No claim during the decision window: remain eligible without writes.
 continuing,_:=mature.CacheContext()
 continuing=continuing.WithBlockTime(mature.BlockTime().Add(time.Duration(lock.NativeRetentionWindow)*time.Second))
 journal:=append([]byte(nil),continuing.KVStore(key).Get(owner)...)
 view,e=k.ReviewNativeLifecycle(continuing,owner);require.NoError(t,e)
 require.Equal(t,"continuing",view.Status);require.True(t,view.Eligible);require.True(t,view.RefundAvailable)
 require.Equal(t,journal,continuing.KVStore(key).Get(owner))
 require.NoError(t,k.Release(continuing,owner))
 view,e=k.ReviewNativeLifecycle(continuing,owner);require.NoError(t,e)
 require.Equal(t,"unlocked",view.Status);require.False(t,view.Eligible)
 releasedClaims,e:=k.ReviewNativeLiabilities(continuing,nil);require.NoError(t,e);require.Empty(t,releasedClaims)
 _,e=k.ReviewNativeLiabilities(continuing,[]monetary.NativeCustodyClaim{{ID:"credit/1",Module:"credit",Owner:hex.EncodeToString(peer),Custody:hex.EncodeToString(vault),Units:"1"}})
 require.Error(t,e)

 require.Equal(t,funds,a.BankKeeper.GetBalance(continuing,owner,lock.NativeDenom))
 require.NoError(t,k.LockNative(continuing,owner))
 view,e=k.ReviewNativeLifecycle(continuing,owner);require.NoError(t,e)
 require.Equal(t,"maturing",view.Status);require.False(t,view.Eligible);require.Equal(t,1,view.CompletedCycles)
 require.Equal(t,supply,a.BankKeeper.GetSupply(continuing,lock.NativeDenom))
 require.Equal(t,journal,mature.KVStore(key).Get(owner))
 broken,_:=mature.CacheContext();broken.KVStore(key).Set(vault,peer)
 _,e=k.Eligible(broken,owner);require.Error(t,e);require.Error(t,k.Release(broken,owner))
 _,_,e=k.ReviewNativeVaultOwner(broken,vault);require.Error(t,e)
 // Seed enough surplus for two refunds in a discarded trial so insufficient
 // balance cannot explain the second rejection.
 trial,_:=mature.CacheContext()
 require.NoError(t,a.BankKeeper.SendCoins(trial,owner,peer,sdk.NewCoins(principal)))
 require.NoError(t,a.BankKeeper.SendCoins(trial,peer,vault,sdk.NewCoins(principal)))
 held:=a.BankKeeper.GetBalance(trial,vault,lock.NativeDenom)
 history,e:=k.ReviewNativeHistory(trial,owner);require.NoError(t,e)
 replay:=&nativeCitizenReplayBank{NativeBank:a.BankKeeper}; attempt:=k;attempt.Bank=replay
 require.ErrorContains(t,attempt.Release(trial,owner),"native citizen transfer permit mismatch")
 require.True(t,replay.firstOK)
 require.Equal(t,held,a.BankKeeper.GetBalance(trial,vault,lock.NativeDenom))
 require.Equal(t,supply,a.BankKeeper.GetSupply(trial,lock.NativeDenom))
 after,e:=k.ReviewNativeHistory(trial,owner);require.NoError(t,e);require.Equal(t,history,after)
 require.Error(t,damaged.Release(mature,owner))
 _,e=k.Eligible(mature,owner);require.NoError(t,e)
 require.NoError(t,k.Release(mature,owner));require.Error(t,k.Release(mature,owner))
 require.Equal(t,funds,a.BankKeeper.GetBalance(mature,owner,lock.NativeDenom))
 require.Equal(t,extra,a.BankKeeper.GetBalance(mature,vault,lock.NativeDenom))
 resolved,found,e=k.ReviewNativeVaultOwner(mature,vault);require.NoError(t,e);require.True(t,found);require.Equal(t,owner,resolved)
 require.Equal(t,supply,a.BankKeeper.GetSupply(mature,lock.NativeDenom))
 require.NoError(t,k.LockNative(mature,owner))
 _,e=k.Eligible(mature,owner);require.Error(t,e)
 _,e=k.Eligible(mature.WithBlockTime(mature.BlockTime().Add(time.Duration(lock.Year)*time.Second)),owner);require.NoError(t,e)
 require.Equal(t,sdkmath.NewInt(0),a.BankKeeper.GetBalance(mature,escrow.Vault(owner),lock.NativeDenom).Amount)
 // Everything after the committed setup block is an unpublished cache.
 committed:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:1,Time:start})
 require.False(t,committed.KVStore(key).Has(owner))
 require.Equal(t,funds,a.BankKeeper.GetBalance(committed,owner,lock.NativeDenom))
 if len(recovery)>0{
  require.Len(t,recovery,1)
  root:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2,Time:start.Add(time.Second)})
  require.NoError(t,k.InitNativeFixture(root))
  recovery[0](t,a,db,root,owner,contractKey,vals.Hash())
 }
}
