package monetary

import (
 "fmt"
 "math/big"
 "regexp"
 "strings"
)

// NativeCustodyClaim is an independently observed obligation from an
// owning module. ID must be globally unique in the reviewed claim set.
// It is not a new ledger, payout right, or evidence of complete claims.
type NativeCustodyClaim struct {
 ID, Module, Custody, Owner, Units string
}

var custodyClaimID=regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_./:-]{0,127}$")
var custodyStateHash=regexp.MustCompile("^[0-9a-f]{64}$")

// nativeCustodyClaimAmount shares canonical identity and amount checks
// between full reconciliation and the incremental claim lifecycle.
func nativeCustodyClaimAmount(c NativeCustodyClaim) (*big.Int, error) {
	if !custodyClaimID.MatchString(c.ID) || !custodyClaimID.MatchString(c.Module) ||
		!evmNativeAddress.MatchString(c.Custody) || !evmNativeAddress.MatchString(c.Owner) ||
		c.Custody == strings.Repeat("0", len(c.Custody)) || c.Owner == strings.Repeat("0", len(c.Owner)) ||
		c.Owner == c.Custody {
		return nil, fmt.Errorf("invalid custody claim identity")
	}
	n, err := evmNativeInt(c.Units)
	if err != nil || n.Sign() == 0 {
		return nil, fmt.Errorf("invalid custody claim amount")
	}
	return n, nil
}

// ReviewNativeCustodyCoverage uses the existing native bank inventory
// validator. Claims sharing a custody account consume the SAME balance.
// The caller authenticates all claim identities and snapshot completeness.
// Only native units; no projected rewards, LP vouchers or external assets.
func ReviewNativeCustodyCoverage(bank EVMNativeSnapshot,claims []NativeCustodyClaim)error{
 if len(claims)>100000{return fmt.Errorf("custody claim bound")}
 _,balances,err:=evmNativeInventory(bank);if err!=nil{return err}
 seen:=map[string]bool{}
 owed:=map[string]*big.Int{}
 for _,c:=range claims{
  if seen[c.ID]{return fmt.Errorf("invalid custody claim identity")}
  n,e:=nativeCustodyClaimAmount(c);if e!=nil{return e}
  seen[c.ID]=true
  if owed[c.Custody]==nil{owed[c.Custody]=new(big.Int)}
  owed[c.Custody].Add(owed[c.Custody],n)
  if balances[c.Custody]==nil||owed[c.Custody].Cmp(balances[c.Custody])>0{return fmt.Errorf("combined custody underfunded")}
 }
 return nil
}

// NativePrecompileSnapshot is a read-only acceptance input at a static
// subcall boundary, AFTER any outer fee processing. ModuleStateHash is an
// independently observed digest of the relevant non-bank module state;
// this helper cannot authenticate it or establish its completeness.
type NativePrecompileSnapshot struct{
 Bank EVMNativeSnapshot
 Claims []NativeCustodyClaim
 ModuleStateHash string
}

// ReviewStaticNativePrecompile rejects durable effects in a static call
// review. It does NOT implement a precompile, check caller permissions,
// meter gas, detect temporary writes, or authorize a production call.
func ReviewStaticNativePrecompile(before,after NativePrecompileSnapshot)error{
 if !custodyStateHash.MatchString(before.ModuleStateHash)||before.ModuleStateHash==strings.Repeat("0",64)||
  before.ModuleStateHash!=after.ModuleStateHash{return fmt.Errorf("static module state changed or invalid")}
 if err:=ReviewNativeCustodyCoverage(before.Bank,before.Claims);err!=nil{return err}
 if err:=ReviewNativeCustodyCoverage(after.Bank,after.Claims);err!=nil{return err}
 if err:=ReviewEVMNativeConservation(before.Bank,after.Bank,nil);err!=nil{return err}
 if len(before.Claims)!=len(after.Claims){return fmt.Errorf("static custody claims changed")}
 expected:=make(map[string]NativeCustodyClaim,len(before.Claims))
 for _,c:=range before.Claims{expected[c.ID]=c}
 for _,c:=range after.Claims{if v,ok:=expected[c.ID];!ok||v!=c{return fmt.Errorf("static custody claims changed")}}
 return nil
}
