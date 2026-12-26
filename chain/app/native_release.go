package app

import (
 "fmt"
 "os"
 "sort"

 authmodulev1 "cosmossdk.io/api/cosmos/auth/module/v1"
 runtimev1alpha1 "cosmossdk.io/api/cosmos/app/runtime/v1alpha1"
 "cosmossdk.io/depinject"
 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 sdk "github.com/cosmos/cosmos-sdk/types"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
)

const nativeReleaseNetwork = "inpinity-native-release-review"

// This type is intentionally private. No CLI/app option can construct it.
// A fresh temporary home and in-memory database are allocated internally.
type nativeReleaseOptions struct {
 home string
 network string
 key *storetypes.KVStoreKey
 permissions []*authmodulev1.ModuleAccountPermission
 blocked []string
 rarityAuthority sdk.AccAddress // explicit private fixture only
 genesisPin string // optional exact app-state hash for pinned persistent rehearsal
 reviewInitHook func(sdk.Context) error // private test fixture only, never populated by a CLI
 reviewCustody bool // private pinned database only; never supplied by CLI or environment
 reviewRangeKey *storetypes.KVStoreKey // private test fixture only; no public module or Msg
 reviewRangeBlockHook func(sdk.Context) error // private scheduled fixture only
}

func (n *nativeReleaseOptions) Get(key string) any {
 if key=="home" {return n.home}
 return nil
}

func (n *nativeReleaseOptions) monetaryConfig() money.Config {
 return money.Config{ChainID:n.network,Denom:"uinpi",Root:money.GenesisRoot,StartHeight:2}
}

func newNativeReleaseOptions(home string)(*nativeReleaseOptions,error) {
 perms:=map[string][]string{}
 for name,values:=range GetMaccPerms(){perms[name]=append([]string(nil),values...)}
 perms["mint"]=nil
 blocked:=BlockedAddresses()
 for name,values:=range money.PermissionPlan(){
  if _,exists:=perms[name];exists{return nil,fmt.Errorf("unexpected native account in ordinary profile: %s",name)}
  perms[name]=append([]string(nil),values...)
  blocked[name]=true
 }
 if err:=validateNativeCandidatePermissions(perms,blocked);err!=nil{return nil,err}
 n:=&nativeReleaseOptions{home:home,network:nativeReleaseNetwork,key:storetypes.NewKVStoreKey(money.ModuleName)}
 names:=make([]string,0,len(perms))
 for name:=range perms{names=append(names,name)};sort.Strings(names)
 for _,name:=range names{n.permissions=append(n.permissions,&authmodulev1.ModuleAccountPermission{Account:name,Permissions:perms[name]})}
 for name,yes:=range blocked{if yes{n.blocked=append(n.blocked,name)}}
 sort.Strings(n.blocked)
 return n,nil
}

func configureNativeBlockOrder(r *runtimev1alpha1.Module) {
 // Preserve all ordinary relative orders. Monetary runs after disabled
 // mint, before distribution/slashing; its conservation check is last.
 begin:=make([]string,0,len(r.BeginBlockers)+1)
 for _,name:=range r.BeginBlockers{
  begin=append(begin,name)
  if name=="mint"{begin=append(begin,money.ModuleName)}
 }
 r.BeginBlockers=begin
 r.EndBlockers=append(r.EndBlockers,money.ModuleName)
}

func (n *nativeReleaseOptions) config() depinject.Config {
 // The scoped SDK interface providers must precede the raw bank provider.
 return depinject.Configs(
  money.NativeBurnDI(money.NativeBurnBindings{Key:n.key,Config:n.monetaryConfig()}),
  withModuleBasics(composeAppConfig(n.permissions,n.blocked,true)),
  depinject.Supply(mintkeeper.MintFn(func(ctx sdk.Context,_ *mintkeeper.Keeper)error{
   if ctx.ChainID()!=n.network{return fmt.Errorf("native review chain mismatch")}
   return nil
  })),
 )
}

func (a *App) installNativeRelease() error {
 n:=a.nativeRelease
 if n==nil||n.key==nil||n.key.Name()!=money.ModuleName||sdk.DefaultBondDenom!="uinpi"||
   !sdk.DefaultPowerReduction.Equal(sdkmath.NewInt(1000000000000000000)){
  return fmt.Errorf("invalid native release assembly")
 }
 if err:=a.RegisterStores(n.key);err!=nil{return err}
 if n.reviewRangeBlockHook!=nil&&n.reviewRangeKey==nil{return fmt.Errorf("range block hook requires review store")}
 if n.reviewRangeKey!=nil{
  if n.network!=nativeReleaseNetwork||n.reviewRangeKey.Name()!="native_range_review"||n.reviewInitHook==nil{return fmt.Errorf("invalid range review fixture")}
  if err:=a.RegisterStores(n.reviewRangeKey);err!=nil{return err}
 }
 if n.reviewCustody {
  if err:=a.installNativeCustodyStores();err!=nil{return err}
 }
 if err:=a.registerNativeMonetary(n.key,n.network);err!=nil{return err}
 // Record only successful supported SDK transfers. No public settlement
 // message is registered; the historical roster policy remains a candidate.
 recorder,err:=eligibility.NewRecorder(n.key,a.BankKeeper,money.GenesisRoot,"uinpi",2)
 if err!=nil{return err}
 a.SetAnteHandler(recorder.Ante(a.AnteHandler()))
 a.SetPostHandler(recorder.Post)
 if len(n.rarityAuthority)>0{return a.installNativeRarityService()}
 return nil
}

// withNativeRelease may only be used in a dedicated inspection process or
// a serial test. SDK default denom/reduction are process globals; do NOT
// construct or use any other app concurrently. No app escapes the callback.
func withNativeRelease(fn func(*App)error) error {
 home,err:=os.MkdirTemp("","inpinity-native-release-review-")
 if err!=nil{return err}
 defer os.RemoveAll(home)
 db:=dbm.NewMemDB();defer db.Close()
 return withNativeReviewDB(home,db,fn)
}

// Private serial review helper. Production callers cannot select a database
// through CLI, environment or app options. Tests own their temporary DBs.
func withNativeReviewDB(home string, db dbm.DB, fn func(*App)error) error {
 n,err:=newNativeReleaseOptions(home);if err!=nil{return err}
 return withNativeReviewOptions(n,db,fn)
}

func withNativeReviewOptions(n *nativeReleaseOptions,db dbm.DB,fn func(*App)error,options ...func(*baseapp.BaseApp))error{
 oldDenom,oldPower:=sdk.DefaultBondDenom,sdk.DefaultPowerReduction
 sdk.DefaultBondDenom="uinpi";sdk.DefaultPowerReduction=sdkmath.NewInt(1000000000000000000)
 defer func(){sdk.DefaultBondDenom=oldDenom;sdk.DefaultPowerReduction=oldPower}()
 options=append([]func(*baseapp.BaseApp){baseapp.SetChainID(n.network)},options...)
 a:=New(log.NewNopLogger(),db,true,n,options...)
 return fn(a)
}

// NativeReleaseProfile is evidence of compiled wiring, not a launch
// certificate. In particular no public Rarity registration/claim Msg
// or native Genesis import/export/upgrade is activated by inspection.
type NativeReleaseProfile struct {
 Schema string `json:"schema"`
 Network string `json:"network"`
 Root string `json:"genesis_root"`
 Denom string `json:"denom"`
 Decimals uint32 `json:"decimals"`
 PowerReduction string `json:"power_reduction"`
 StartHeight int64 `json:"candidate_start_height"`
 Architecture ArchitectureProfile `json:"architecture"`
 Scope string `json:"scope"`
 LiveStartupEnabled bool `json:"live_startup_enabled"`
 ReceiptRecorderEnabled bool `json:"receipt_recorder_enabled"`
 RarityMessagesEnabled bool `json:"rarity_messages_enabled"`
 ProductionAuthorized bool `json:"production_authorized"`
}

func InspectNativeRelease() (NativeReleaseProfile,error) {
 var p NativeReleaseProfile
 err:=withNativeRelease(func(a *App)error{
  arch,err:=a.InspectArchitecture();if err!=nil{return err}
  if arch.Versions[money.ModuleName]!=1||a.LastBlockHeight()!=0||arch.DefaultBondDenom!="uinpi"{
   return fmt.Errorf("native release architecture mismatch")
  }
  p=NativeReleaseProfile{Schema:"inpinity.native-release-profile.study.v1",Network:nativeReleaseNetwork,
   Root:money.GenesisRoot,Denom:sdk.DefaultBondDenom,Decimals:18,
   PowerReduction:sdk.DefaultPowerReduction.String(),StartHeight:2,Architecture:arch,
   Scope:"regular_compiled_in_memory_app_no_live_state",ReceiptRecorderEnabled:true}
  return nil
 })
 return p,err
}
