package app

import (
 "fmt"
 "slices"
 "strings"
)

// ArchitectureProfile reports compiled wiring, not live state or authority reachability.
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

// validateArchitectureBoundary is a read-only review gate. It does not
// enumerate every store, authenticate Genesis or prove runtime reachability.
// A future approved module requires an explicit update of this contract.
func validateArchitectureBoundary(p ArchitectureProfile, native bool, monetaryName string, sdkBurners []string) error {
 for _, group := range []struct{name string; values []string}{
  {"module",p.Modules},{"genesis",p.Genesis},{"store probe",p.StoreProbes},
 } {
  seen:=map[string]bool{}
  for _,name:=range group.values {
   if name==""||seen[name]{return fmt.Errorf("invalid or duplicate %s: %s",group.name,name)}
   seen[name]=true
  }
 }
 for _,name:=range []string{"auth","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer","interchainaccounts"} {
  if !slices.Contains(p.Modules,name)||!slices.Contains(p.Genesis,name){return fmt.Errorf("required module or genesis missing: %s",name)}
 }
 for _,name:=range []string{"pyramid","chain"}{
  if p.Versions[name]!=1||!slices.Contains(p.StoreProbes,name){return fmt.Errorf("core version or store mismatch: %s",name)}
 }
 for _,name:=range []string{"ai","citizen","creator","creator_fixture","tokenfactory","recovery","guardian","evolution","poc","subbatch","validator","evm","wasm","svm","feemarket","erc20"}{
  if slices.Contains(p.Modules,name)||slices.Contains(p.Genesis,name)||slices.Contains(p.StoreProbes,name)||p.Versions[name]!=0{return fmt.Errorf("unapproved candidate wiring: %s",name)}
  if _,ok:=p.AccountPermissions[name];ok{return fmt.Errorf("unapproved candidate account: %s",name)}
 }
 mintName:="mint"
 if native {
  mintName=monetaryName
  if p.DefaultBondDenom!="uinpi"||!slices.Contains(p.Modules,monetaryName)||p.Versions[monetaryName]!=1||!slices.Contains(p.StoreProbes,monetaryName){return fmt.Errorf("native monetary profile mismatch")}
  if perms,ok:=p.AccountPermissions["mint"];!ok||len(perms)!=0{return fmt.Errorf("legacy mint not disabled")}
 } else if slices.Contains(p.Modules,monetaryName)||slices.Contains(p.Genesis,monetaryName)||slices.Contains(p.StoreProbes,monetaryName)||p.Versions[monetaryName]!=0 {
  return fmt.Errorf("native monetary wiring in ordinary profile")
 }
 expectedMinters:=map[string]bool{mintName:true,"transfer":true}
 expectedBurners:=map[string]bool{}
 for _,name:=range sdkBurners{expectedBurners[name]=true}
 if native{expectedBurners[monetaryName]=true}
 for name,perms:=range p.AccountPermissions{
  if !native&&(name==monetaryName||strings.HasPrefix(name,monetaryName+"_")){return fmt.Errorf("native account in ordinary profile: %s",name)}
  seen:=map[string]bool{}
  for _,perm:=range perms{if perm==""||seen[perm]{return fmt.Errorf("invalid or duplicate permission: %s",name)};seen[perm]=true}
  if seen["minter"]!=expectedMinters[name]||seen["burner"]!=expectedBurners[name]{return fmt.Errorf("supply permission mismatch: %s",name)}
 }
 for name:=range expectedMinters{if _,ok:=p.AccountPermissions[name];!ok{return fmt.Errorf("missing mint account: %s",name)}}
 for name:=range expectedBurners{if _,ok:=p.AccountPermissions[name];!ok{return fmt.Errorf("missing burn account: %s",name)}}
 return nil
}
