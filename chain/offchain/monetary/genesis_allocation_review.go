package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math/big"
)

const GenesisAllocationSchema = "inpinity.genesis-allocation.review.v1"

// A detached allocation manifest, not an account creator or a lock.
// Addresses are canonical raw 20-byte account IDs, not wallet labels.
// The separately accepted pin must bind the actual allocation decision.
type GenesisAllocationRow struct { Address, Role, Units string }
type GenesisAllocationManifest struct {
 Schema, ChainID, GenesisHash, PolicyHash, Denom string
 Accounts []GenesisAllocationRow
}
type GenesisBankBalance struct { Address, Units string }
type GenesisBankSnapshot struct {
 ChainID, GenesisHash, Denom, Supply string
 Balances []GenesisBankBalance
}
type GenesisAllocationReview struct {
 ManifestSHA256, Total, Bonded, Matching, Restricted, Other string
 GenesisCapReservation, RemainingLiquidityCapacity string
 BankAmountsMatched, CustodyLockVerified, AllocationAuthorized, ProductionAuthorized bool
}

// Canonical account order avoids multiple encodings of the same plan.
// Only the matching ceiling is fixed; the owner still chooses the exact
// account allocations. 'other' does not confer any spend authorization.
func GenesisAllocationPin(m GenesisAllocationManifest)(string,error){
 if m.Schema!=GenesisAllocationSchema||!liquidityID.MatchString(m.ChainID)||
  !liquidityHash.MatchString(m.GenesisHash)||!liquidityHash.MatchString(m.PolicyHash)||
  m.Denom!="uinpi"||len(m.Accounts)<2||len(m.Accounts)>10000{return "",fmt.Errorf("Genesis allocation identity or size")}
 plan,e:=PlannedGenesisFunding();if e!=nil{return "",e}
 total:=new(big.Int);roles:=map[string]bool{}
 matchingLimit,_:=budgetInt(plan.InitialMatchingCeiling)
 for i,row:=range m.Accounts{
  if !liquidityCustodyPattern.MatchString(row.Address)||(i>0&&m.Accounts[i-1].Address>=row.Address){return "",fmt.Errorf("noncanonical or duplicate Genesis account")}
  n,e:=budgetInt(row.Units);if e!=nil||n.Sign()==0{return "",fmt.Errorf("invalid Genesis allocation amount")}
  switch row.Role{
  case "bonded","matching","restricted":
   if roles[row.Role]{return "",fmt.Errorf("duplicate Genesis custody role")}
   roles[row.Role]=true
   if row.Role=="matching"&&n.Cmp(matchingLimit)>0{return "",fmt.Errorf("Genesis matching ceiling exceeded")}
   if row.Role=="bonded"&&n.Cmp(unit)<0{return "",fmt.Errorf("Genesis bonded amount below one power unit")}
  case "other":
  default:return "",fmt.Errorf("unknown Genesis allocation role")
  }
  total.Add(total,n)
 }
 if !roles["bonded"]||!roles["matching"]||total.String()!=plan.GenesisTotal{return "",fmt.Errorf("Genesis allocation total or mandatory role mismatch")}
 raw,e:=liquidityBytes(GenesisAllocationSchema+"\x00",m);if e!=nil{return "",e}
 h:=sha256.Sum256(raw);return hex.EncodeToString(h[:]),nil
}

// The caller obtains the complete bank snapshot independently from the
// exact Genesis bytes, and must separately verify SDK account types,
// ownership, bonded shares, custody permissions and enforced locks.
// No bank write, approval or new liquidity is implied by equality.
func ReviewGenesisAllocations(m GenesisAllocationManifest,expectedPin string,policy LiquidityPolicyManifest,bank GenesisBankSnapshot)(GenesisAllocationReview,error){
 var empty GenesisAllocationReview
 pin,e:=GenesisAllocationPin(m);if e!=nil{return empty,e}
 if pin!=expectedPin{return empty,fmt.Errorf("Genesis allocation pin mismatch")}
 policyPin,e:=LiquidityPolicyManifestPin(policy);if e!=nil{return empty,e}
 if policy.Version!=PlannedLiquidityPolicyVersion||policyPin!=m.PolicyHash||policy.Identity.ChainID!=m.ChainID||policy.Identity.GenesisHash!=m.GenesisHash||policy.Identity.BaseDenom!=m.Denom{return empty,fmt.Errorf("Genesis allocation policy mismatch")}
 if bank.ChainID!=m.ChainID||bank.GenesisHash!=m.GenesisHash||bank.Denom!=m.Denom||len(bank.Balances)!=len(m.Accounts){return empty,fmt.Errorf("Genesis bank snapshot identity or count mismatch")}
 if e=ValidatePlannedGenesisSupply(bank.Supply);e!=nil{return empty,e}
 balances:=make(map[string]string,len(bank.Balances))
 for _,b:=range bank.Balances{
  if !liquidityCustodyPattern.MatchString(b.Address){return empty,fmt.Errorf("invalid bank account ID")}
  if _,ok:=balances[b.Address];ok{return empty,fmt.Errorf("duplicate bank account")}
  n,e:=budgetInt(b.Units);if e!=nil||n.Sign()==0{return empty,fmt.Errorf("invalid bank amount")}
  balances[b.Address]=b.Units
 }
 totals:=map[string]*big.Int{"bonded":new(big.Int),"matching":new(big.Int),"restricted":new(big.Int),"other":new(big.Int)}
 for _,r:=range m.Accounts{
  if balances[r.Address]!=r.Units{return empty,fmt.Errorf("Genesis bank account allocation mismatch")}
  n,_:=budgetInt(r.Units);totals[r.Role].Add(totals[r.Role],n)
 }
 plan,e:=PlannedGenesisFunding();if e!=nil{return empty,e}
 return GenesisAllocationReview{ManifestSHA256:pin,Total:bank.Supply,Bonded:totals["bonded"].String(),Matching:totals["matching"].String(),Restricted:totals["restricted"].String(),Other:totals["other"].String(),GenesisCapReservation:plan.GenesisCapReservation,RemainingLiquidityCapacity:plan.RemainingLiquidityCapacity,BankAmountsMatched:true},nil
}
