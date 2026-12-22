package app

import (
 "fmt"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 icahosttypes "github.com/cosmos/ibc-go/v11/modules/apps/27-interchain-accounts/host/types"
 icacontrollertypes "github.com/cosmos/ibc-go/v11/modules/apps/27-interchain-accounts/controller/types"
)

// ArchitectureProfile is intended only for a newly constructed disposable app.
// It does not open a node home, read the live upgrade store or register modules.
type ArchitectureProfile struct {
 Schema string `json:"schema"`
 Modules []string `json:"registered_modules"`
 Versions map[string]uint64 `json:"compiled_versions"`
 Genesis []string `json:"default_genesis_modules"`
 StoreProbes []string `json:"verified_store_probes"`
 AccountPermissions map[string][]string `json:"configured_module_permissions"`
 Prefix string `json:"account_prefix"`
 CoinType uint32 `json:"coin_type"`
 DefaultBondDenom string `json:"default_bond_denom"`
}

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
  p.AccountPermissions[m.Account]=append([]string{},m.Permissions...)
  sort.Strings(p.AccountPermissions[m.Account])
 }
 sort.Strings(p.Modules);sort.Strings(p.Genesis);sort.Strings(p.StoreProbes)
 return p,nil
}
