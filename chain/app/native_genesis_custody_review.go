package app

import(
 "encoding/hex"
 "encoding/json"
 "fmt"

 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Proposed names reserved for detached inspection only. Neither account
// is registered with the SDK application or has a release/send handler.
const genesisMatchingReviewAccount="inpinity_genesis_matching"
const genesisRestrictedReviewAccount="inpinity_genesis_restricted"
func genesisReviewReserveNames()[]string{
 return []string{genesisMatchingReviewAccount,genesisRestrictedReviewAccount}
}
func genesisReviewReserveName(s string)bool{
 return s==genesisMatchingReviewAccount||s==genesisRestrictedReviewAccount
}

type NativeGenesisCustodyReview struct{
 AccountReview NativeGenesisAccountReview
 Allocation monetary.GenesisAllocationReview
 SDKAccountTypesMatched bool
 StartupProfileEnabled bool
 ProductionAuthorized bool
}

// Compare the pinned roles with the SDK-derived account addresses and
// complete native bank inventory. The caller has already checked the
// direct-bonded profile in nativeGenesisAccountsReview. No state writes.
func(a *App) reviewGenesisCustody(state GenesisState,account NativeGenesisAccountReview,
 plan monetary.GenesisAllocationManifest,expectedPin string,policy monetary.LiquidityPolicyManifest)(NativeGenesisCustodyReview,error){
 var empty NativeGenesisCustodyReview
 var bank banktypes.GenesisState
 if err:=a.AppCodec().UnmarshalJSON(state["bank"],&bank);err!=nil{return empty,err}
 var auth authtypes.GenesisState
 if err:=a.AppCodec().UnmarshalJSON(state["auth"],&auth);err!=nil{return empty,err}
 accounts,err:=authtypes.UnpackAccounts(auth.Accounts);if err!=nil{return empty,err}
 bases:=map[string]bool{}
 for _,acc:=range accounts{
  if _,ok:=acc.(*authtypes.BaseAccount);ok{bases[hex.EncodeToString(acc.GetAddress())]=true}
 }
 roleAddresses:=map[string]string{
  "bonded":hex.EncodeToString(authtypes.NewModuleAddress(stakingtypes.BondedPoolName)),
  "matching":hex.EncodeToString(authtypes.NewModuleAddress(genesisMatchingReviewAccount)),
  "restricted":hex.EncodeToString(authtypes.NewModuleAddress(genesisRestrictedReviewAccount)),
 }
 for _,row:=range plan.Accounts{
  if addr,ok:=roleAddresses[row.Role];ok{
   if row.Address!=addr{return empty,fmt.Errorf("Genesis custody role address mismatch")}
  }else if row.Role!="other"||!bases[row.Address]{
   return empty,fmt.Errorf("Genesis other allocation must be a declared base account")
  }
 }
 snapshot:=monetary.GenesisBankSnapshot{ChainID:account.Network,GenesisHash:account.GenesisSHA256,Denom:"uinpi",Supply:account.Supply}
 for _,row:=range bank.Balances{
  addr,err:=sdk.AccAddressFromBech32(row.Address);if err!=nil{return empty,err}
  if len(row.Coins)!=1||row.Coins[0].Denom!="uinpi"||row.Coins[0].Amount.IsNil(){return empty,fmt.Errorf("Genesis bank snapshot coin")}
  snapshot.Balances=append(snapshot.Balances,monetary.GenesisBankBalance{Address:hex.EncodeToString(addr),Units:row.Coins[0].Amount.String()})
 }
 allocation,err:=monetary.ReviewGenesisAllocations(plan,expectedPin,policy,snapshot);if err!=nil{return empty,err}
 if allocation.Bonded!=account.Bonded{return empty,fmt.Errorf("Genesis bonded allocation mismatch")}
 return NativeGenesisCustodyReview{AccountReview:account,Allocation:allocation,SDKAccountTypesMatched:true},nil
}

// Inspect exact public Genesis bytes under a disposable SDK profile.
// Account-level review only, NOT full Genesis validation, InitChain,
// permission installation, lock verification or release authorization.
// The allocation/policy pins must be accepted independently by the caller.
func InspectNativeGenesisCustody(raw []byte,plan monetary.GenesisAllocationManifest,expectedPin string,policy monetary.LiquidityPolicyManifest)(NativeGenesisCustodyReview,error){
 var out NativeGenesisCustodyReview
 if len(raw)==0||len(raw)>64*1024*1024{return out,fmt.Errorf("Genesis custody review size")}
 doc,err:=cmttypes.GenesisDocFromJSON(raw);if err!=nil{return out,err}
 if doc.InitialHeight!=1||len(doc.Validators)==0||len(doc.AppHash)!=0||doc.ChainID!=plan.ChainID||reviewSHA(raw)!=plan.GenesisHash{
  return out,fmt.Errorf("fresh Genesis custody identity mismatch")
 }
 err=withNativeRelease(func(a *App)error{
  var state GenesisState
  if err:=json.Unmarshal(doc.AppState,&state);err!=nil{return err}
  if _,ok:=state[money.ModuleName];ok{return fmt.Errorf("native monetary import not supported")}
  var staking stakingtypes.GenesisState
  if err:=a.AppCodec().UnmarshalJSON(state["staking"],&staking);err!=nil{return err}
  if staking.Params.BondDenom!="uinpi"{return fmt.Errorf("Genesis custody staking denomination")}
  account,err:=a.nativeGenesisAccountsReview(state,doc.Validators,true);if err!=nil{return err}
  account.Network=doc.ChainID;account.GenesisSHA256=reviewSHA(raw)
  out,err=a.reviewGenesisCustody(state,account,plan,expectedPin,policy);return err
 })
 return out,err
}
