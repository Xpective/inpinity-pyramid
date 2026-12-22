//go:build p0_integration && migration_binary && migration_successor

package app

import (
 "context"
 "fmt"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/module"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 moneyModule "github.com/xpective/inpinity-pyramid/chain/x/monetary/module"
)

const migrationBinaryRole = "successor-v2"

func installBinaryMigration(a *App,k money.Keeper)error{
 base,err:=moneyModule.New(k,a.AuthKeeper,a.StakingKeeper,a.DistrKeeper);if err!=nil{return err}
 successor,err:=moneyModule.NewV2(base,migrationBinaryHeight);if err!=nil{return err}
 manager:=module.NewManager(successor)
 cfg:=module.NewConfigurator(a.AppCodec(),a.MsgServiceRouter(),a.GRPCQueryRouter())
 if err=manager.RegisterServices(cfg);err!=nil{return err}
 a.UpgradeKeeper.SetUpgradeHandler(migrationBinaryPlan,func(c context.Context,p upgradetypes.Plan,from module.VersionMap)(module.VersionMap,error){
  if p.Name!=migrationBinaryPlan||p.Height!=migrationBinaryHeight{return nil,fmt.Errorf("unexpected migration binary plan")}
  return successor.RunScheduledMigration(sdk.UnwrapSDKContext(c),cfg,from)
 })
 return nil
}
