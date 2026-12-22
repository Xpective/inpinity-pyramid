package keeper

import(
 "fmt"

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
  depinject.Provide(ProvideStakingBurnBank,ProvideGovernanceBurnBank))
}
