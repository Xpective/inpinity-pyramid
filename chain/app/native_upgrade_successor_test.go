//go:build native_upgrade_review && native_upgrade_successor

package app

import (
 "context"
 "fmt"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/module"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 moneymodule "github.com/xpective/inpinity-pyramid/chain/x/monetary/module"
)

const nativeUpgradeRole="successor-v2"

// Exists only in the tagged test binary. Reuse the registered module's
// keeper and lifecycle, and replace only that entry in the module manager.
func installNativeUpgradeReview(a *App,k money.Keeper)error{
 if a.nativeRelease==nil||a.nativeRelease.network!=nativeReleaseNetwork||a.LastBlockHeight()<nativeUpgradeHeight-1{
  return fmt.Errorf("invalid successor activation boundary")
 }
 base,ok:=a.ModuleManager.Modules[money.ModuleName].(moneymodule.AppModule)
 if !ok{return fmt.Errorf("native V1 module required")}
 next,err:=moneymodule.NewV2(base,nativeUpgradeHeight);if err!=nil{return err}
 cfg:=module.NewConfigurator(a.AppCodec(),a.MsgServiceRouter(),a.GRPCQueryRouter())
 manager:=module.NewManager(next)
 if err=manager.RegisterServices(cfg);err!=nil{return err}
 a.ModuleManager.Modules[money.ModuleName]=next
 a.UpgradeKeeper.SetUpgradeHandler(nativeUpgradePlan,func(c context.Context,p upgradetypes.Plan,from module.VersionMap)(module.VersionMap,error){
  if p.Name!=nativeUpgradePlan||p.Height!=nativeUpgradeHeight{return nil,fmt.Errorf("unexpected native review upgrade plan")}
  return next.RunScheduledMigration(sdk.UnwrapSDKContext(c),cfg,from)
 })
 return nil
}
