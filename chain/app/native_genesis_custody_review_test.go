package app

import(
 "encoding/hex"
 "encoding/json"
 "sort"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

func TestDetachedGenesisCustodyAccountTypes(t *testing.T){
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 vals,e:=config.ValidatorSet();require.NoError(t,e)
 key:=secp256k1.GenPrivKey()
 owner:=sdk.AccAddress(key.PubKey().Address())
 require.NoError(t,withNativeRelease(func(a *App)error{
  unit:=sdkmath.NewInt(1000000000000000000)
  coin:=func(n sdkmath.Int)sdk.Coins{return sdk.NewCoins(sdk.NewCoin("uinpi",n))}
  target,ok:=sdkmath.NewIntFromString(monetary.PlannedGenesisUnits);require.True(t,ok)
  matching:=unit.MulRaw(100000000)
  state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
   []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,key.PubKey(),0,0)},
   banktypes.Balance{Address:owner.String(),Coins:coin(unit)})
  require.NoError(t,e)
  var bank banktypes.GenesisState
  var auth authtypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state["bank"],&bank)
  a.AppCodec().MustUnmarshalJSON(state["auth"],&auth)
  original,e:=authtypes.UnpackAccounts(auth.Accounts);require.NoError(t,e)
  bondedAddr:=authtypes.NewModuleAddress(stakingtypes.BondedPoolName)
  matchingAddr:=authtypes.NewModuleAddress(genesisMatchingReviewAccount)
  restrictedAddr:=authtypes.NewModuleAddress(genesisRestrictedReviewAccount)
  prior:=sdkmath.ZeroInt()
  for _,row:=range bank.Balances{prior=prior.Add(row.Coins.AmountOf("uinpi"))}
  restricted:=target.Sub(prior).Sub(matching);require.True(t,restricted.IsPositive())
  bank.Balances=append(bank.Balances,banktypes.Balance{Address:matchingAddr.String(),Coins:coin(matching)},banktypes.Balance{Address:restrictedAddr.String(),Coins:coin(restricted)})
  bank.Supply=coin(target)
  state["bank"]=a.AppCodec().MustMarshalJSON(&bank)
  setAuth:=func(match authtypes.GenesisAccount,include bool){
   accounts:=append(authtypes.GenesisAccounts{},original...)
   accounts=append(accounts,authtypes.NewEmptyModuleAccount(genesisRestrictedReviewAccount))
   if include{accounts=append(accounts,match)}
   state["auth"]=a.AppCodec().MustMarshalJSON(authtypes.NewGenesisState(auth.Params,accounts))
  }
  good:=authtypes.NewEmptyModuleAccount(genesisMatchingReviewAccount)
  setAuth(good,true)
  account,e:=a.nativeGenesisAccountsReview(state,nil,true);require.NoError(t,e)
  require.Equal(t,target.String(),account.Supply)
  account.Network="fixture";account.GenesisSHA256=strings.Repeat("a",64)
  id:=monetary.LiquidityPolicyIdentity{ChainID:account.Network,GenesisHash:account.GenesisSHA256,EngineHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"liquidityquote",LPDenom:"liquiditylp",LPCustody:strings.Repeat("c",40),RosterHash:strings.Repeat("d",64)}
  policy,e:=monetary.BuildPlannedLiquidityPolicyManifest(id,monetary.LiquidityBudgetPolicy{Burst:"100",PerTx:"10"});require.NoError(t,e)
  ph,e:=monetary.LiquidityPolicyManifestPin(policy);require.NoError(t,e)
  roles:=map[string]string{bondedAddr.String():"bonded",matchingAddr.String():"matching",restrictedAddr.String():"restricted",owner.String():"other"}
  plan:=monetary.GenesisAllocationManifest{Schema:monetary.GenesisAllocationSchema,ChainID:account.Network,GenesisHash:account.GenesisSHA256,PolicyHash:ph,Denom:"uinpi"}
  for _,row:=range bank.Balances{
   addr,e:=sdk.AccAddressFromBech32(row.Address);require.NoError(t,e)
   plan.Accounts=append(plan.Accounts,monetary.GenesisAllocationRow{Address:hex.EncodeToString(addr),Role:roles[row.Address],Units:row.Coins.AmountOf("uinpi").String()})
  }
  sort.Slice(plan.Accounts,func(i,j int)bool{return plan.Accounts[i].Address<plan.Accounts[j].Address})
  pin,e:=monetary.GenesisAllocationPin(plan);require.NoError(t,e)
  got,e:=a.reviewGenesisCustody(state,account,plan,pin,policy);require.NoError(t,e)
  require.True(t,got.SDKAccountTypesMatched&&got.Allocation.BankAmountsMatched)
  require.False(t,got.StartupProfileEnabled||got.ProductionAuthorized||got.Allocation.CustodyLockVerified)
  // Rehashed plan cannot substitute an ordinary wallet for matching.
  changed:=plan;changed.Accounts=append([]monetary.GenesisAllocationRow{},plan.Accounts...)
  for i:=range changed.Accounts{
   switch changed.Accounts[i].Role{case "matching":changed.Accounts[i].Role="other";case "other":changed.Accounts[i].Role="matching"}
  }
  alt,e:=monetary.GenesisAllocationPin(changed);require.NoError(t,e)
  _,e=a.reviewGenesisCustody(state,account,changed,alt,policy);require.Error(t,e)
  _,e=a.nativeGenesisAccounts(state,nil);require.Error(t,e)
  setAuth(authtypes.NewEmptyModuleAccount(genesisMatchingReviewAccount,authtypes.Minter),true)
  _,e=a.nativeGenesisAccountsReview(state,nil,true);require.ErrorContains(t,e,"module account permission")
  setAuth(authtypes.NewEmptyModuleAccount(genesisMatchingReviewAccount,authtypes.Burner),true)
  _,e=a.nativeGenesisAccountsReview(state,nil,true);require.ErrorContains(t,e,"module account permission")
  setAuth(authtypes.NewBaseAccount(matchingAddr,nil,5,0),true)
  _,e=a.nativeGenesisAccountsReview(state,nil,true);require.ErrorContains(t,e,"base account occupies module address")
  setAuth(good,false)
  _,e=a.nativeGenesisAccountsReview(state,nil,true);require.ErrorContains(t,e,"unexpected initial module balance")
  setAuth(good,true)
  // Actual startup guard remains closed, not a second release profile.
  genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
  var mg minttypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state["mint"],&mg);mg.Params.MintDenom="uinpi"
  state["mint"]=a.AppCodec().MustMarshalJSON(&mg)
  raw,e:=json.Marshal(state);require.NoError(t,e)
  require.ErrorContains(t,a.validateNativeReviewGenesis(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,AppStateBytes:raw}),"detached Genesis custody account not enabled")
  return nil
 }))
}
