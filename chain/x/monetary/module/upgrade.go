package module

import(
 "context"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 sdkmodule "github.com/cosmos/cosmos-sdk/types/module"
)

// UpgradeV2 is the candidate successor of the registered V1 module.
// Construct only for the explicitly scheduled same-chain upgrade. It
// refuses block execution before the agreed activation height or with
// a missing/legacy state schema. No automatic activation in chaind.
type UpgradeV2 struct{
 AppModule
 activationHeight int64
}
var (
 _ sdkmodule.AppModule=UpgradeV2{}
 _ sdkmodule.HasServices=UpgradeV2{}
 _ sdkmodule.HasConsensusVersion=UpgradeV2{}
)
func NewV2(base AppModule,height int64)(UpgradeV2,error){
 if height<=1{return UpgradeV2{},fmt.Errorf("invalid V2 activation height")}
 return UpgradeV2{base,height},nil
}
func(UpgradeV2) ConsensusVersion()uint64{return 2}

func(m UpgradeV2) RegisterServices(cfg sdkmodule.Configurator){
 if err:=cfg.RegisterMigration(m.Name(),1,func(ctx sdk.Context)error{
  return m.money.MigrateV1ToV2(ctx,m.activationHeight)
 });err!=nil{panic(err)}
}
func(m UpgradeV2) BeginBlock(c context.Context)error{
 ctx:=sdk.UnwrapSDKContext(c)
 if ctx.BlockHeight()<m.activationHeight{return fmt.Errorf("premature monetary V2")}
 if err:=m.money.RequireStateV2(ctx);err!=nil{return err}
 return m.AppModule.BeginBlock(c)
}
func(m UpgradeV2) EndBlock(c context.Context)error{
 ctx:=sdk.UnwrapSDKContext(c)
 if ctx.BlockHeight()<m.activationHeight{return fmt.Errorf("premature monetary V2")}
 if err:=m.money.RequireStateV2(ctx);err!=nil{return err}
 return m.AppModule.EndBlock(c)
}

// RunScheduledMigration is an explicit scoped upgrade entry point.
// Invoke ONLY from the authenticated x/upgrade handler. The configurator
// must already have this module's registered migration. Other SDK modules'
// versions are retained; their upgrades are not implied.
func(m UpgradeV2) RunScheduledMigration(ctx sdk.Context,cfg sdkmodule.Configurator,from sdkmodule.VersionMap)(sdkmodule.VersionMap,error){
 if ctx.BlockHeight()!=m.activationHeight||from[m.Name()]!=1{return nil,fmt.Errorf("unexpected monetary migration plan height or version")}
 cache,write:=ctx.CacheContext()
 // x/upgrade runs before BeginBlock: the source ledger must represent H-1,
 // not a skipped or already emitted activation block. No conversion.
 prior:=cache.WithBlockHeight(m.activationHeight-1)
 before,err:=m.money.VerifyBlockSettlement(prior);if err!=nil{return nil,err}
 manager:=sdkmodule.NewManager(m)
 version,err:=manager.RunMigrations(cache,cfg,sdkmodule.VersionMap{m.Name():1})
 if err!=nil{return nil,err}
 if version[m.Name()]!=2{return nil,fmt.Errorf("unexpected SDK migration result")}
 if err=m.money.RequireStateV2(cache);err!=nil{return nil,err}
 after,err:=m.money.VerifyBlockSettlement(prior);if err!=nil{return nil,err}
 if before.Height!=after.Height||before.Ordinal!=after.Ordinal||!before.Gross.Equal(after.Gross)||
  !before.Net.Equal(after.Net)||!before.RegularBurned.Equal(after.RegularBurned)||!before.ExternalBurned.Equal(after.ExternalBurned)||
  !before.ActualSupply.Equal(after.ActualSupply)||!before.RarityHeld.Equal(after.RarityHeld)||!before.RarityReserve.Equal(after.RarityReserve){
  return nil,fmt.Errorf("monetary migration settlement changed")
 }
 next:=make(sdkmodule.VersionMap,len(from))
 for name,v:=range from{next[name]=v}
 next[m.Name()]=version[m.Name()]
 write();return next,nil
}
