package keeper

import (
 "fmt"
 "encoding/hex"

 sdkmath "cosmossdk.io/math"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// RarityBudgetAt returns the exact allocation to the Rarity bucket at
// one historical ordinal, including partial issuance at the gross cap.
// This is a ceiling for new candidate funds, not a right to payment.
func RarityBudgetAt(ordinal uint64, genesis sdkmath.Int)(sdkmath.Int,error){
 if ordinal==0||genesis.IsNil()||genesis.IsNegative()||genesis.GT(capAmount()){
  return sdkmath.ZeroInt(),fmt.Errorf("invalid rarity budget inputs")
 }
 before:=monetary.Project(ordinal-1,genesis.BigInt())
 after:=monetary.Project(ordinal,genesis.BigInt())
 return amount(after.Buckets["rarity"]).Sub(amount(before.Buckets["rarity"])),nil
}

// ValidateRarityEntitlements verifies the stored equal-share arithmetic
// and lifecycle. The caller must separately authenticate the fund identity,
// the original roster/order and the state proof. No new state encoding.
// Expired, still-open funds are allowed while the expiry queue drains.
func ValidateRarityEntitlements(f RarityFund,currentOrdinal uint64)(sdkmath.Int,error){
 zero:=sdkmath.ZeroInt()
 if f.Fund.Ordinal==0||f.Fund.Ordinal>=currentOrdinal||f.Fund.Slot!=f.Fund.Ordinal||
  f.Expiry<=f.Fund.Ordinal||f.Remaining.IsNil()||f.Remaining.IsNegative()||
  f.Closed!=f.Remaining.IsZero()||len(f.Claims)==0||len(f.Claims)>1000{
  return zero,fmt.Errorf("invalid rarity entitlement lifecycle")
 }
 total,unclaimed:=zero,zero
 seen:=map[string]bool{}
 for _,c:=range f.Claims{
  addr,err:=hex.DecodeString(c.Owner)
  if err!=nil||len(addr)!=20||hex.EncodeToString(addr)!=c.Owner||seen[c.Owner]||
   c.Amount.IsNil()||!c.Amount.IsPositive()||c.Amount.GT(capAmount().Sub(total)){
   return zero,fmt.Errorf("invalid rarity entitlement owner or amount")
  }
  seen[c.Owner]=true;total=total.Add(c.Amount)
  if !c.Claimed{unclaimed=unclaimed.Add(c.Amount)}
 }
 count:=int64(len(f.Claims))
 each:=total.QuoRaw(count)
 remainder:=total.Sub(each.MulRaw(count)).Int64()
 for i,c:=range f.Claims{
  want:=each
  if int64(i)<remainder{want=want.AddRaw(1)}
  if !c.Amount.Equal(want){return zero,fmt.Errorf("noncanonical rarity share")}
 }
 if !f.Closed&&!f.Remaining.Equal(unclaimed)||
  f.Closed&&unclaimed.IsPositive()&&currentOrdinal<f.Expiry{
  return zero,fmt.Errorf("rarity remaining or closure mismatch")
 }
 return total,nil
}
