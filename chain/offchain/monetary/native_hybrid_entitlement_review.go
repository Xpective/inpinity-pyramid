package monetary

import (
 "fmt"
 "math/big"
 "strings"
)

// NativeHybridEntitlementAction describes one independently authorized
// transition, not an authorization. EvidencePin must be independently
// retained and authenticated by the host. The owner store, signer,
// trade/risk/LP-lock admission and replay guard are outside this review.
type NativeHybridEntitlementAction struct {
 Kind string // reserve, release, settle
 Claim NativeCustodyClaim // full new claim or exact prior claim
 Units, EvidencePin string
}

// ReviewNativeHybridEntitlementTransition checks one narrow transfer-only
// boundary. Reserve/release do not move funds. Settlement pays only the
// existing owner, consumes the existing funding budget and reduces the
// exact claim. A new reservation must also fit aggregate unspent credit,
// day and year capacity (not just the physical balance). This is a
// conservative current-ordinal admission rule, not a future payout
// guarantee: policy rollover can still constrain later settlement.
// Caller independently authenticates the checkpoints and owner evidence.
// No new mint, bank authority, or consensus registration.
func ReviewNativeHybridEntitlementTransition(before,after NativeCheckpointReview,beforePin,afterPin string,policy LiquidityPolicyManifest,policyPin string,accounts NativeVaultAccounts,state LiquidityFundingState,action NativeHybridEntitlementAction,lp LiquidityPoolSnapshot,lpSupply,lpCustody string)(LiquidityFundingState,error){
 fail:=func(message string)(LiquidityFundingState,error){return state,fmt.Errorf("%s",message)}
 if err:=nativeVaultCheckpoints(before,after,beforePin,afterPin);err!=nil{return state,err}
 old,err:=ReviewNativeVaultCustody(before,beforePin,policy,policyPin,accounts,state,state.Budget.Ordinal);if err!=nil{return state,err}
 c:=action.Claim
 amount,err:=nativeCustodyClaimAmount(c)
 if err!=nil||c.Module!="liquidity"||c.Custody!=accounts.Hybrid||!strings.HasPrefix(c.ID,"liquidity/")||c.ID=="liquidity/"||!validCheckpointHash(action.EvidencePin){return fail("hybrid entitlement identity")}
 if c.Owner==accounts.Validators||c.Owner==accounts.LongTerm||c.Owner==accounts.Hybrid||c.Owner==accounts.Matching||c.Owner==policy.Identity.LPCustody{return fail("hybrid entitlement recipient aliases reserve")}
 n,err:=budgetInt(action.Units);if err!=nil||n.Sign()==0||n.Cmp(amount)>0{return fail("hybrid entitlement amount")}
 if action.Kind=="reserve"||action.Kind=="settle"{
  full,err:=ReviewLiquidityLPCoverage(lp,lpSupply,lpCustody);if err!=nil||!full{return fail("hybrid entitlement LP coverage")}
 }
 expected:=make(map[string]NativeCustodyClaim,len(before.State.Claims)+1)
 for _,v:=range before.State.Claims{expected[v.ID]=v}
 prior,exists:=expected[c.ID]
 next:=state
 var moves []EVMNativeTransfer
 switch action.Kind{
 case "reserve":
  if exists||action.Units!=c.Units||state.Budget.Ordinal==0{return fail("duplicate or incomplete reservation")}
  v,err:=state.Budget.validate(policy.Budget);if err!=nil{return state,err}
  owed,err:=budgetInt(old.HybridObligations);if err!=nil{return state,err}
  // Aggregate reservation headroom. PerTx applies separately to the
  // new claim; not every outstanding claim is the same transaction.
  limit:=budgetMin(v[2],v[3])
  for _,x:=range []*big.Int{budgetSub(v[4],v[5]),budgetSub(v[6],v[7])}{limit=budgetMin(limit,x)}
  if n.Cmp(v[9])>0||budgetAdd(owed,n).Cmp(limit)>0{return fail("hybrid entitlement overcommits funded budget")}
  expected[c.ID]=c
 case "release":
  if !exists||prior!=c||action.Units!=c.Units{return fail("hybrid release requires exact full prior claim")}
  delete(expected,c.ID)
 case "settle":
  if !exists||prior!=c{return fail("hybrid settlement requires exact prior claim")}
  budget,err:=state.Budget.Spend(policy.Budget,state.Budget.Ordinal,action.Units);if err!=nil{return state,err}
  next.Budget=budget
  moves=[]EVMNativeTransfer{{From:c.Custody,To:c.Owner,Amount:action.Units}}
  remaining:=budgetSub(amount,n)
  if remaining.Sign()==0{delete(expected,c.ID)}else{c.Units=remaining.String();expected[c.ID]=c}
 default:return fail("unknown hybrid entitlement action")
 }
 if len(expected)!=len(after.State.Claims){return fail("hybrid entitlement roster mismatch")}
 for _,claim:=range after.State.Claims{if v,ok:=expected[claim.ID];!ok||v!=claim{return fail("unexpected hybrid entitlement change")}}
 if err=ReviewEVMNativeConservation(before.State.Bank,after.State.Bank,moves);err!=nil{return state,err}
 if _,err=ReviewNativeVaultCustody(after,afterPin,policy,policyPin,accounts,next,state.Budget.Ordinal);err!=nil{return state,err}
 return next,nil
}
