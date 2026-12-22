// Package module provides the native Monetary SDK lifecycle candidate.
// It is registered only by the explicitly guarded disposable network
// build. The regular daemon does not import or register this module.
package module

import (
 "context"
 "fmt"

 "cosmossdk.io/core/appmodule"
 "github.com/cosmos/cosmos-sdk/client"
 "github.com/cosmos/cosmos-sdk/codec"
 codectypes "github.com/cosmos/cosmos-sdk/codec/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 sdkmodule "github.com/cosmos/cosmos-sdk/types/module"
 "github.com/grpc-ecosystem/grpc-gateway/runtime"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const ConsensusVersion uint64=1
const SettlementEvent="inpinity_monetary_settlement"

// AppModule owns the block lifecycle; the existing keeper remains the
// sole accounting implementation. Fresh fixture genesis starts at 1,
// issuance starts at 2. Arbitrary-height import/activation is NOT supported.
// Full monetary Genesis export/import and upgrade activation are separate
// requirements; recovery for this candidate is through the SDK store.
type AppModule struct {
 money keeper.Keeper
 accounts keeper.ModuleAccounts
 staking keeper.VotingStaking
 distribution keeper.VotingDistribution
}

var (
 _ sdkmodule.AppModule=AppModule{}
 _ sdkmodule.HasConsensusVersion=AppModule{}
 _ appmodule.HasBeginBlocker=AppModule{}
 _ appmodule.HasEndBlocker=AppModule{}
)
func New(k keeper.Keeper, accounts keeper.ModuleAccounts, staking keeper.VotingStaking, distribution keeper.VotingDistribution)(AppModule,error){
 if accounts==nil||staking==nil||distribution==nil{return AppModule{},fmt.Errorf("native module dependencies unavailable")}
 return AppModule{k,accounts,staking,distribution},nil
}

func(AppModule) IsOnePerModuleType(){}
func(AppModule) IsAppModule(){}
func(AppModule) Name()string{return keeper.ModuleName}
func(AppModule) ConsensusVersion()uint64{return ConsensusVersion}
func(AppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino){}
func(AppModule) RegisterInterfaces(codectypes.InterfaceRegistry){}
func(AppModule) RegisterGRPCGatewayRoutes(client.Context,*runtime.ServeMux){}

// BeginBlock runs in the explicit SDK module order, after the disabled
// legacy mint callback and before distribution/slashing. Real decided
// commit votes are consumed only by the existing privileged keeper.
func(m AppModule) BeginBlock(c context.Context)error{
 ctx:=sdk.UnwrapSDKContext(c)
 if ctx.ExecMode()!=sdk.ExecModeFinalize||ctx.BlockHeight()<1{return fmt.Errorf("invalid native begin block")}
 if ctx.BlockHeight()==1{return m.money.InitNative(ctx,m.accounts)}
 return m.money.SettleNativeBlock(ctx,m.staking,m.distribution)
}

// EndBlock must be LAST in the SDK module order, after tx execution,
// governance, staking and the chain module. No arbitrary reconciliation.
// An invariant failure is a block error. This deliberately fails closed;
// unattended production activation before complete burn wiring is unsafe.
func(m AppModule) EndBlock(c context.Context)error{
 ctx:=sdk.UnwrapSDKContext(c)
 if ctx.ExecMode()!=sdk.ExecModeFinalize{return fmt.Errorf("invalid native end block")}
 report,err:=m.money.VerifyBlockSettlement(ctx)
 if err!=nil{return err}
 ctx.EventManager().EmitEvent(sdk.NewEvent(SettlementEvent,
  sdk.NewAttribute("height",fmt.Sprint(report.Height)),
  sdk.NewAttribute("ordinal",fmt.Sprint(report.Ordinal)),
  sdk.NewAttribute("gross",report.Gross.String()),
  sdk.NewAttribute("net",report.Net.String()),
  sdk.NewAttribute("external_burned",report.ExternalBurned.String()),
  sdk.NewAttribute("regular_burned",report.RegularBurned.String()),
  sdk.NewAttribute("rarity_held",report.RarityHeld.String())))
 return nil
}
