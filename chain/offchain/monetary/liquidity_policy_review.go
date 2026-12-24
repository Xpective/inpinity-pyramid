package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "regexp"
)

// Explicit policy identity candidate. EngineHash must pin independently
// reviewed executable semantics; a hash of this manifest alone cannot
// establish that a running binary enforces the declared rules.
type LiquidityPolicyIdentity struct {
 ChainID, GenesisHash, EngineHash, PoolID, BaseDenom, QuoteDenom, LPDenom, LPCustody, RosterHash string
}
type LiquidityPolicyManifest struct {
 Version string
 Identity LiquidityPolicyIdentity
 Budget LiquidityBudgetPolicy
 InitialCapacity string
 BaseDecimals, QuoteDecimals uint32
 TotalFeeBPS, ProtocolFeeBPS uint32
 RatesPPM [5]uint32
 QuoteFloors [4]string
 RiskCeilingsBPS [4]uint32
 DepegCeilingBPS, MinimumExecutionBPS uint32
 ObservationWindow, Confirmations uint32
 DayOrdinals, YearOrdinals uint64
 ValidatorVaultPercent, LongTermPercent, HybridPercent, MatchingPercent uint32
 RequiresFullProtocolLPCustody, RequiresEnforcedLPLock bool
}

var liquidityCustodyPattern=regexp.MustCompile("^[0-9a-f]{40}$")

func BuildLiquidityPolicyManifest(id LiquidityPolicyIdentity,p LiquidityBudgetPolicy,capacity string)(LiquidityPolicyManifest,error){
 var empty LiquidityPolicyManifest
 for _,s:=range []string{id.ChainID,id.PoolID,id.BaseDenom,id.QuoteDenom,id.LPDenom}{
  if !liquidityID.MatchString(s){return empty,fmt.Errorf("policy identity")}
 }
 for _,s:=range []string{id.GenesisHash,id.EngineHash,id.RosterHash}{
  if !liquidityHash.MatchString(s){return empty,fmt.Errorf("policy digest")}
 }
 if id.BaseDenom==id.QuoteDenom||id.LPDenom==id.BaseDenom||id.LPDenom==id.QuoteDenom||
 !liquidityCustodyPattern.MatchString(id.LPCustody){return empty,fmt.Errorf("policy asset or custody identity")}
 if _,e:=NewLiquidityBudget().validate(p);e!=nil{return empty,e}
 if _,e:=NewLiquidityFundingState(capacity);e!=nil{return empty,e}
 return LiquidityPolicyManifest{
  Version:"inpinity.liquidity-policy.review.v1",Identity:id,Budget:p,InitialCapacity:capacity,
  BaseDecimals:18,QuoteDecimals:6,TotalFeeBPS:30,ProtocolFeeBPS:5,
  RatesPPM:[5]uint32{0,3141,10000,16180,31410},
  QuoteFloors:[4]string{"20000000000","50000000000","100000000000","250000000000"},
  RiskCeilingsBPS:[4]uint32{100,75,50,25},DepegCeilingBPS:50,MinimumExecutionBPS:9000,
  ObservationWindow:100,Confirmations:3,DayOrdinals:LiquidityBudgetDay,YearOrdinals:LiquidityBudgetYear,
  ValidatorVaultPercent:5,LongTermPercent:70,HybridPercent:20,MatchingPercent:10,
  RequiresFullProtocolLPCustody:true,RequiresEnforcedLPLock:true,
 },nil
}

// Pin rejects modified constants rather than accepting a new fee/risk
// regime implicitly. Existing budget-only policy pins are not upgraded.
func LiquidityPolicyManifestPin(m LiquidityPolicyManifest)(string,error){
 var expected LiquidityPolicyManifest
 var e error
 if m.Version==PlannedLiquidityPolicyVersion{
  expected,e=BuildPlannedLiquidityPolicyManifest(m.Identity,m.Budget)
 }else{
  expected,e=BuildLiquidityPolicyManifest(m.Identity,m.Budget,m.InitialCapacity)
 }
 if e!=nil{return "",e}
 if m!=expected{return "",fmt.Errorf("unapproved policy parameters")}
 raw,e:=liquidityBytes("inpinity.liquidity-policy.manifest.review.v1\x00",m)
 if e!=nil{return "",e}
 sum:=sha256.Sum256(raw);return hex.EncodeToString(sum[:]),nil
}
