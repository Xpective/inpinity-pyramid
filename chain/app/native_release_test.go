package app

import (
 "encoding/json"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func TestRegularNativeReleaseProfileIsolated(t *testing.T) {
 beforePerms:=GetMaccPerms()
 beforeBlocked:=BlockedAddresses()
 denom,power:=sdk.DefaultBondDenom,sdk.DefaultPowerReduction
 p,err:=InspectNativeRelease();require.NoError(t,err)
 require.Equal(t,"uinpi",p.Denom)
 require.Equal(t,"1000000000000000000",p.PowerReduction)
 require.Contains(t,p.Architecture.Modules,money.ModuleName)
 require.Contains(t,p.Architecture.StoreProbes,money.ModuleName)
 require.Empty(t,p.Architecture.AccountPermissions["mint"])
 for name,permissions:=range money.PermissionPlan(){
  require.Contains(t,p.Architecture.AccountPermissions,name)
  require.ElementsMatch(t,permissions,p.Architecture.AccountPermissions[name])
 }
 require.False(t,p.LiveStartupEnabled);require.False(t,p.RarityMessagesEnabled);require.False(t,p.ProductionAuthorized)
 require.Equal(t,beforePerms,GetMaccPerms())
 require.Equal(t,beforeBlocked,BlockedAddresses())
 require.Equal(t,denom,sdk.DefaultBondDenom);require.Equal(t,power,sdk.DefaultPowerReduction)
 a,_:=newPyramidGenesisTestApp(t)
 require.NotContains(t,a.ModuleManager.Modules,money.ModuleName)
 require.Nil(t,a.GetKey(money.ModuleName))
}

func TestRegularNativeReleaseBlockLifecycle(t *testing.T){
 require.NoError(t,withNativeRelease(func(a *App)error{
  config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
  vals,err:=config.ValidatorSet();require.NoError(t,err);require.Len(t,vals.Validators,1)
  unit:=sdkmath.NewInt(1000000000000000000)
  coins:=func(n int64)sdk.Coins{return sdk.NewCoins(sdk.NewCoin("uinpi",unit.MulRaw(n)))}
  priv:=secp256k1.GenPrivKey();owner:=sdk.AccAddress(priv.PubKey().Address())
  state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
   []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,priv.PubKey(),0,0)},
   banktypes.Balance{Address:owner.String(),Coins:coins(10)})
  require.NoError(t,err)
  var mg minttypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[minttypes.ModuleName],&mg);mg.Params.MintDenom="uinpi"
  state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
  var gg govv1.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[govtypes.ModuleName],&gg)
  gg.Params.MinDeposit=coins(1);gg.Params.ExpeditedMinDeposit=coins(4)
  state[govtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&gg)
  genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
  raw,err:=json.Marshal(state);require.NoError(t,err)
  start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
  _,err=a.InitChain(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params})
  require.NoError(t,err)
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  step:=func(h int64)money.BlockSettlement{
   t.Helper()
   req:=&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:vals.Hash()}
   if h>1{req.DecidedLastCommit=abci.CommitInfo{Votes:[]abci.VoteInfo{{
    Validator:abci.Validator{Address:vals.Validators[0].Address,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit,
   }}}}
   _,err:=a.FinalizeBlock(req);require.NoError(t,err)
   _,err=a.Commit();require.NoError(t,err)
   ctx:=a.NewUncachedContext(false,cmtproto.Header{ChainID:nativeReleaseNetwork,Height:h,Time:req.Time})
   report,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
   require.Equal(t,report.Net,a.BankKeeper.GetSupply(ctx,"uinpi").Amount)
   return report
  }
  initial:=step(1);require.Zero(t,initial.Ordinal);require.True(t,initial.RegularBurned.IsZero())
  first:=step(2);require.Equal(t,uint64(1),first.Ordinal)
  require.Equal(t,initial.Gross.Add(unit.MulRaw(100)),first.Gross)
  require.Equal(t,initial.Net.Add(unit.MulRaw(90)),first.Net)
  require.Equal(t,unit.MulRaw(10),first.RegularBurned)
  require.Equal(t,unit.MulRaw(2),first.RarityReserve)
  require.True(t,first.ExternalBurned.IsZero())
  return nil
 }))
}
