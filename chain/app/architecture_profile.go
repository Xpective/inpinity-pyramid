package app

import (
 "fmt"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 icahosttypes "github.com/cosmos/ibc-go/v11/modules/apps/27-interchain-accounts/host/types"
 icacontrollertypes "github.com/cosmos/ibc-go/v11/modules/apps/27-interchain-accounts/controller/types"
)

// InspectArchitecture is intended only for a newly constructed disposable app.
func (a *App) InspectArchitecture() (ArchitectureProfile,error) {
 p:=ArchitectureProfile{Schema:"inpinity.architecture-profile.v1",Versions:map[string]uint64{},
 AccountPermissions:map[string][]string{},Prefix:sdk.GetConfig().GetBech32AccountAddrPrefix(),
 CoinType:ChainCoinType,DefaultBondDenom:sdk.DefaultBondDenom}
 for k:=range a.ModuleManager.Modules{p.Modules=append(p.Modules,k)}
 for k,v:=range a.ModuleManager.GetVersionMap(){p.Versions[k]=v}
 for k:=range a.DefaultGenesis(){p.Genesis=append(p.Genesis,k)}
 // Explicit probes, not a claim that every mounted store is enumerated.
 for _,k:=range []string{"acc","bank","staking","mint","distribution","gov","upgrade","pyramid","chain",
 ibcexported.StoreKey,ibctransfertypes.StoreKey,icahosttypes.StoreKey,icacontrollertypes.StoreKey}{
  if a.GetKey(k)==nil{return ArchitectureProfile{},fmt.Errorf("required store missing: %s",k)}
  p.StoreProbes=append(p.StoreProbes,k)
 }
 permissions:=moduleAccPerms
 if a.nativeRelease!=nil{
  permissions=a.nativeRelease.permissions
  if a.GetKey(a.nativeRelease.key.Name())==nil{return ArchitectureProfile{},fmt.Errorf("native monetary store missing")}
  p.StoreProbes=append(p.StoreProbes,a.nativeRelease.key.Name())
 }
 for _,m:=range permissions{
  if _,exists:=p.AccountPermissions[m.Account];exists{return ArchitectureProfile{},fmt.Errorf("duplicate module account configuration: %s",m.Account)}
  p.AccountPermissions[m.Account]=append([]string{},m.Permissions...)
  sort.Strings(p.AccountPermissions[m.Account])
 }
 sort.Strings(p.Modules);sort.Strings(p.Genesis);sort.Strings(p.StoreProbes)
 if err:=validateArchitectureBoundary(p,a.nativeRelease!=nil,money.ModuleName,[]string{"transfer","gov",stakingtypes.BondedPoolName,stakingtypes.NotBondedPoolName,stakingtypes.KeyRotationFeePoolName});err!=nil{return ArchitectureProfile{},err}
 return p,nil
}
