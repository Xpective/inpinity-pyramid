//go:build inpinity_evm_candidate || (native_upgrade_review && native_upgrade_successor)

package app

import (
 "context"
 "fmt"
 "cosmossdk.io/core/appmodule"
 upgrade "github.com/cosmos/cosmos-sdk/x/upgrade"
 upgradekeeper "github.com/cosmos/cosmos-sdk/x/upgrade/keeper"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/module"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 moneymodule "github.com/xpective/inpinity-pyramid/chain/x/monetary/module"
)


// Exists only in the tagged test binary. Reuse the registered module's
// keeper and lifecycle, and replace only that entry in the module manager.
func installPrivateMonetaryMigration(a *App,k money.Keeper,height int64,plan string)error{
 return registerPrivateMonetaryMigration(a,k,height,plan,false)
}

// A replacement worker may join before the scheduled height. Retain the
// original lifecycle until H, then require the migrated V2 state.
type privateScheduledMonetaryLifecycle struct{
 moneymodule.UpgradeV2
 source moneymodule.AppModule
 height int64
}
func(m privateScheduledMonetaryLifecycle) BeginBlock(c context.Context)error{
 if sdk.UnwrapSDKContext(c).BlockHeight()<m.height{return m.source.BeginBlock(c)}
 return m.UpgradeV2.BeginBlock(c)
}
func(m privateScheduledMonetaryLifecycle) EndBlock(c context.Context)error{
 if sdk.UnwrapSDKContext(c).BlockHeight()<m.height{return m.source.EndBlock(c)}
 return m.UpgradeV2.EndBlock(c)
}
// Cosmos SDK v0.55.2 rejects an installed handler before its scheduled
// height. An early replacement must replay V1 blocks with no handler,
// then install it immediately before the ORIGINAL upgrade PreBlock at H.
// This is a private test-only lifecycle wrapper, not an unsafe-skip path.
type privateScheduledUpgradePreBlock struct{
 upgrade.AppModule
 keeper *upgradekeeper.Keeper
 height int64
 plan string
 handler upgradetypes.UpgradeHandler
}
func(m privateScheduledUpgradePreBlock) PreBlock(c context.Context)(appmodule.ResponsePreBlock,error){
 h:=sdk.UnwrapSDKContext(c).HeaderInfo().Height
 if h<m.height&&m.keeper.HasHandler(m.plan){return nil,fmt.Errorf("premature native review handler")}
 if h==m.height{
  p,e:=m.keeper.GetUpgradePlan(c);if e!=nil{return nil,e}
  if p.Name!=m.plan||p.Height!=m.height||m.keeper.IsSkipHeight(h){return nil,fmt.Errorf("native review activation plan mismatch")}
  if !m.keeper.HasHandler(m.plan){m.keeper.SetUpgradeHandler(m.plan,m.handler)}
 }
 if h>m.height&&!m.keeper.HasHandler(m.plan){return nil,fmt.Errorf("missing native review activation")}
 return m.AppModule.PreBlock(c)
}
func registerPrivateMonetaryMigration(a *App,k money.Keeper,height int64,plan string,early bool)error{
 if a==nil||height<=1||plan==""||a.nativeRelease==nil||(a.nativeRelease.network!=nativeReleaseNetwork&&!(plan=="native-four-owner-monetary-v2-review"&&nativeTestnetReviewPattern.MatchString(a.nativeRelease.network)))||(!early&&a.LastBlockHeight()<height-1)||(early&&(a.LastBlockHeight()<1||a.LastBlockHeight()>=height)){
  return fmt.Errorf("invalid successor activation boundary")
 }
 base,ok:=a.ModuleManager.Modules[money.ModuleName].(moneymodule.AppModule)
 if !ok{return fmt.Errorf("native V1 module required")}
 next,err:=moneymodule.NewV2(base,height);if err!=nil{return err}
 cfg:=module.NewConfigurator(a.AppCodec(),a.MsgServiceRouter(),a.GRPCQueryRouter())
 manager:=module.NewManager(next)
 if err=manager.RegisterServices(cfg);err!=nil{return err}
 handler:=func(c context.Context,p upgradetypes.Plan,from module.VersionMap)(module.VersionMap,error){
  if p.Name!=plan||p.Height!=height{return nil,fmt.Errorf("unexpected native review upgrade plan")}
  return next.RunScheduledMigration(sdk.UnwrapSDKContext(c),cfg,from)
 }
 if early{
  original,ok:=a.ModuleManager.Modules[upgradetypes.ModuleName].(upgrade.AppModule)
  if !ok||a.UpgradeKeeper.HasHandler(plan){return fmt.Errorf("unmodified SDK upgrade preblock required")}
  a.ModuleManager.Modules[money.ModuleName]=privateScheduledMonetaryLifecycle{next,base,height}
  a.ModuleManager.Modules[upgradetypes.ModuleName]=privateScheduledUpgradePreBlock{original,a.UpgradeKeeper,height,plan,handler}
 }else{
  a.ModuleManager.Modules[money.ModuleName]=next
  a.UpgradeKeeper.SetUpgradeHandler(plan,handler)
 }
 return nil
}
