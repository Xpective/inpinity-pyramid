//go:build inpinity_evm_candidate || (native_upgrade_review && native_upgrade_successor)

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


// Exists only in the tagged test binary. Reuse the registered module's
// keeper and lifecycle, and replace only that entry in the module manager.
func installPrivateMonetaryMigration(a *App,k money.Keeper,height int64,plan string)error{
 if height<=1||plan==""||a.nativeRelease==nil||a.nativeRelease.network!=nativeReleaseNetwork||a.LastBlockHeight()<height-1{
  return fmt.Errorf("invalid successor activation boundary")
 }
 base,ok:=a.ModuleManager.Modules[money.ModuleName].(moneymodule.AppModule)
 if !ok{return fmt.Errorf("native V1 module required")}
 next,err:=moneymodule.NewV2(base,height);if err!=nil{return err}
 cfg:=module.NewConfigurator(a.AppCodec(),a.MsgServiceRouter(),a.GRPCQueryRouter())
 manager:=module.NewManager(next)
 if err=manager.RegisterServices(cfg);err!=nil{return err}
 a.ModuleManager.Modules[money.ModuleName]=next
 a.UpgradeKeeper.SetUpgradeHandler(plan,func(c context.Context,p upgradetypes.Plan,from module.VersionMap)(module.VersionMap,error){
  if p.Name!=plan||p.Height!=height{return nil,fmt.Errorf("unexpected native review upgrade plan")}
  return next.RunScheduledMigration(sdk.UnwrapSDKContext(c),cfg,from)
 })
 return nil
}
