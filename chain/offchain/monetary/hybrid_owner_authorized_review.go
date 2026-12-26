package monetary

import(
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
)

// Detached review intent, not Cosmos account authentication or a grant.
// The host independently binds the key to an admission authority for
// reserve, and the actual claim owner for settle/release. SourcePin is
// the separately verified funding/risk/LP-lock evidence, NOT evidence
// that this function can authenticate merely by matching a string.
type HybridOwnerIntent struct{
 ChainID,GenesisHash,PolicyPin,BeforePin,SourcePin,Role string
 Nonce,Ordinal uint64
 Kind string
 Claim NativeCustodyClaim
 Units string
}

func HybridOwnerIntentBytes(o HybridOwnerIntent)([]byte,error){
 if !liquidityID.MatchString(o.ChainID)||!validCheckpointHash(o.GenesisHash)||!validCheckpointHash(o.PolicyPin)||
  !validCheckpointHash(o.BeforePin)||!validCheckpointHash(o.SourcePin)||o.Nonce==0||o.Nonce==^uint64(0)||o.Ordinal==0{return nil,fmt.Errorf("hybrid intent identity")}
 amount,err:=nativeCustodyClaimAmount(o.Claim);if err!=nil{return nil,err}
 n,err:=budgetInt(o.Units);if err!=nil||n.Sign()==0||n.Cmp(amount)>0{return nil,fmt.Errorf("hybrid intent amount")}
 switch o.Kind{
 case "reserve":
  if o.Role!="admission"||o.Units!=o.Claim.Units{return nil,fmt.Errorf("hybrid reservation authority")}
 case "settle","release":
  if o.Role!="owner"||o.Kind=="release"&&o.Units!=o.Claim.Units{return nil,fmt.Errorf("hybrid owner authority")}
 default:return nil,fmt.Errorf("hybrid intent kind")
 }
 return liquidityBytes("inpinity.hybrid.owner.intent.review.v1\x00",o)
}

// VerifyHybridOwnerIntentPreflight checks the retained prior checkpoint
// and detached intent BEFORE any bank writes. The registered key and
// source evidence must be independently selected by the host. This
// returns a plan input only; no future AppHash is assumed.
func VerifyHybridOwnerIntentPreflight(before NativeCheckpointReview,beforePin,policyPin string,ordinal uint64,o HybridOwnerIntent,signature,registeredKey,expectedSourcePin string,nextNonce uint64)(NativeHybridEntitlementAction,error){
 var empty NativeHybridEntitlementAction
 if err:=VerifyNativeCheckpoint(before,before.BankIdentity,beforePin);err!=nil{return empty,err}
 raw,err:=HybridOwnerIntentBytes(o);if err!=nil{return empty,err}
 if o.ChainID!=before.BankIdentity.ChainID||o.GenesisHash!=before.BankIdentity.GenesisHash||
  o.PolicyPin!=policyPin||o.BeforePin!=beforePin||o.SourcePin!=expectedSourcePin||o.Ordinal!=ordinal||o.Nonce!=nextNonce||
  !validCheckpointHash(registeredKey){return empty,fmt.Errorf("hybrid intent context")}
 key,_:=hex.DecodeString(registeredKey)
 sig,err:=hex.DecodeString(signature)
 if err!=nil||len(sig)!=ed25519.SignatureSize||hex.EncodeToString(sig)!=signature||!ed25519.Verify(ed25519.PublicKey(key),raw,sig){return empty,fmt.Errorf("hybrid intent signature")}
 sum:=sha256.Sum256(raw)
 return NativeHybridEntitlementAction{Kind:o.Kind,Claim:o.Claim,Units:o.Units,EvidencePin:hex.EncodeToString(sum[:])},nil
}

// ReviewAuthorizedHybridOwnerTransition combines the existing full
// checkpoint/LP/funding review and retained owner book. A caller must
// independently authenticate the checkpoint, registered key, source
// evidence, exact next nonce, and complete owner roster. Return all
// candidates together; commit nonce, book, funding and bank in ONE cache.
// No live signer registration, risk/LP-lock proof or transfer authority.
func ReviewAuthorizedHybridOwnerTransition(book HybridOwnerBook,state LiquidityFundingState,before,after NativeCheckpointReview,beforePin,afterPin string,
 policy LiquidityPolicyManifest,policyPin string,accounts NativeVaultAccounts,o HybridOwnerIntent,signature,registeredKey,expectedSourcePin string,nextNonce uint64,
 lp LiquidityPoolSnapshot,lpSupply,lpCustody string)(HybridOwnerBook,LiquidityFundingState,uint64,error){
 fail:=func(err error)(HybridOwnerBook,LiquidityFundingState,uint64,error){return book,state,nextNonce,err}
 action,err:=VerifyHybridOwnerIntentPreflight(before,beforePin,policyPin,state.Budget.Ordinal,o,signature,registeredKey,expectedSourcePin,nextNonce);if err!=nil{return fail(err)}
 read:=func(p NativeCheckpointReview)string{if x:=p.State.Bank.Balances[accounts.Hybrid];x!=""{return x};return "0"}
 match:=func(b HybridOwnerBook,s LiquidityFundingState,p NativeCheckpointReview)error{
  claims,err:=ReviewHybridOwnerBook(b,policyPin,accounts.Hybrid,policy.Budget,s.Budget,read(p));if err!=nil{return err}
  expected:=map[string]NativeCustodyClaim{}
  for _,c:=range claims{expected[c.ID]=c}
  for _,c:=range p.State.Claims{
   if c.Custody!=accounts.Hybrid{continue}
   if v,ok:=expected[c.ID];!ok||v!=c{return fmt.Errorf("hybrid owner roster mismatch")}
   delete(expected,c.ID)
  }
  if len(expected)!=0{return fmt.Errorf("hybrid owner roster omitted")}
  return nil
 }
 if err=match(book,state,before);err!=nil{return fail(err)}
 candidate,budget,err:=PlanHybridOwnerAction(book,policyPin,accounts.Hybrid,policy.Budget,state.Budget,read(before),action);if err!=nil{return fail(err)}
 updated,err:=ReviewNativeHybridEntitlementTransition(before,after,beforePin,afterPin,policy,policyPin,accounts,state,action,lp,lpSupply,lpCustody);if err!=nil{return fail(err)}
 if updated.Budget!=budget{return fail(fmt.Errorf("hybrid book and bank budget mismatch"))}
 if err=match(candidate,updated,after);err!=nil{return fail(err)}
 return candidate,updated,nextNonce+1,nil
}
