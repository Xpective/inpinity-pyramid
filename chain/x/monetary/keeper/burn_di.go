package keeper

import(
 "fmt"
 "context"
 sdk "github.com/cosmos/cosmos-sdk/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"

 "cosmossdk.io/depinject"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// NativeBurnBindings is supplied only by the explicitly selected native
// runtime rehearsal. There is no ordinary daemon registration.
type NativeBurnBindings struct{
 Key *storetypes.KVStoreKey
 Config Config
}

// The provider outputs are the EXACT SDK consumer interface types,
// never a concrete wrapper satisfying many unrelated bank interfaces.
// This avoids ambiguous implicit interface resolution for other modules.
func ProvideStakingBurnBank(raw bankkeeper.BaseKeeper,b NativeBurnBindings)(stakingtypes.BankKeeper,error){
 gateway,err:=NewBurnGateway(b.Key,raw,b.Config)
 if err!=nil{return nil,err}
 return gateway.StakingPort(),nil
}
func ProvideGovernanceBurnBank(raw bankkeeper.BaseKeeper,b NativeBurnBindings)(govtypes.BankKeeper,error){
 gateway,err:=NewBurnGateway(b.Key,raw,b.Config)
 if err!=nil{return nil,err}
 return gateway.GovernancePort(),nil
}

// The disabled legacy mint module cannot mint through its DI consumer
// interface, even if a future MintFn accidentally calls MintCoins.
type legacyMintPort struct{minttypes.BankKeeper}
func(legacyMintPort) MintCoins(context.Context,string,sdk.Coins)error{return fmt.Errorf("legacy native mint disabled")}
func ProvideLegacyMintBank(raw bankkeeper.BaseKeeper,_ NativeBurnBindings)minttypes.BankKeeper{return legacyMintPort{raw}}

// NativeBurnDI must be composed BEFORE AppConfig registers the raw bank
// provider. The SDK's implicit resolver can otherwise bind these exact
// interfaces to the raw bank during provider registration. Other bank
// interfaces continue to resolve to the original BaseKeeper.
func NativeBurnDI(b NativeBurnBindings)depinject.Config{
 if b.Key==nil||b.Config.Denom!="uinpi"||b.Config.Root!=GenesisRoot||
  b.Config.ChainID==""||b.Config.StartHeight!=2{
  return depinject.Error(fmt.Errorf("invalid guarded native burn binding"))
 }
 return depinject.Configs(depinject.Supply(b),
  depinject.Provide(ProvideStakingBurnBank,ProvideGovernanceBurnBank,ProvideLegacyMintBank))
}
