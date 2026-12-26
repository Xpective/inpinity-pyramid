package keeper

import (
 "bytes"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

// Candidate identities for a private vault rehearsal. Not included in
// PermissionPlan or the ordinary daemon/native release profiles.
const (
 ProtectedVaultLongTerm = "inpinity_vault_longterm"
 ProtectedVaultHybrid = "inpinity_vault_hybrid"
 ProtectedVaultMatching = "inpinity_vault_matching"
)

func ProtectedVaultModuleNames() []string {
 return []string{ProtectedVaultLongTerm,ProtectedVaultHybrid,ProtectedVaultMatching}
}

// VerifyProtectedVaultAccount checks the actual SDK account identity and
// configured recipient restriction. Empty permissions confer no mint,
// burn or staking authority. The raw BankKeeper can still move balances;
// this check is NOT a general bank-send firewall or release authority.
func VerifyProtectedVaultAccount(name string,account sdk.ModuleAccountI,blocked bool)error{
 switch name{
 case ProtectedVaultLongTerm,ProtectedVaultHybrid,ProtectedVaultMatching:
 default:return fmt.Errorf("unknown protected vault")
 }
 if account==nil||account.GetName()!=name||!bytes.Equal(account.GetAddress(),authtypes.NewModuleAddress(name))||
  account.GetPubKey()!=nil||len(account.GetPermissions())!=0||!blocked{return fmt.Errorf("protected vault account mismatch")}
 return nil
}
