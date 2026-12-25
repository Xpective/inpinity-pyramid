package monetary

import "fmt"

// Narrow transfer-only review. All snapshots, reward evidence, configured
// addresses and existing claims must be independently authenticated.
// Issuance is reconciled separately before the funding transition.
func nativeVaultCheckpoints(before,after NativeCheckpointReview,beforePin,afterPin string)error{
 a,b:=before.BankIdentity,after.BankIdentity
 if a.ChainID!=b.ChainID||a.GenesisHash!=b.GenesisHash||b.StateHeight<2||a.StateHeight!=b.StateHeight-1||a.AppHash==b.AppHash{return fmt.Errorf("vault checkpoint continuity")}
 if err:=VerifyNativeCheckpoint(before,a,beforePin);err!=nil{return err}
 if err:=VerifyNativeCheckpoint(after,b,afterPin);err!=nil{return err}
 return nil
}

func nativeVaultBoundary(before,after NativeCheckpointReview,beforePin,afterPin string)error{
 if err:=nativeVaultCheckpoints(before,after,beforePin,afterPin);err!=nil{return err}
 if len(before.State.Claims)!=len(after.State.Claims){return fmt.Errorf("vault claim roster changed")}
 expected:=map[string]NativeCustodyClaim{}
 for _,c:=range before.State.Claims{expected[c.ID]=c}
 for _,c:=range after.State.Claims{if expected[c.ID]!=c{return fmt.Errorf("vault claim changed")}}
 return nil
}

// ReviewNativeVaultFundingTransition reconciles the complete bank, not
// only the four reserve accounts. It uses the existing policy split and
// budget funding, including a zero reward ordinal. The caller must prove
// the actual validator allocation separately. No funding authority.
func ReviewNativeVaultFundingTransition(before,after NativeCheckpointReview,beforePin,afterPin string,policy LiquidityPolicyManifest,policyPin string,accounts NativeVaultAccounts,state LiquidityFundingState,ordinal uint64,validatorAllocation string)(LiquidityFundingState,error){
 if err:=nativeVaultBoundary(before,after,beforePin,afterPin);err!=nil{return state,err}
 old,err:=ReviewNativeVaultCustody(before,beforePin,policy,policyPin,accounts,state,state.Budget.Ordinal);if err!=nil{return state,err}
 read:=func(a string)string{if n:=after.State.Bank.Balances[a];n!=""{return n};return "0"}
 observed:=LiquidityFundingBalances{read(accounts.Validators),read(accounts.LongTerm),read(accounts.Hybrid),read(accounts.Matching),after.State.Bank.Supply}
 next,err:=ReconcileLiquidityFunding(policy.Budget,state,ordinal,validatorAllocation,old.Balances,observed);if err!=nil{return state,err}
 v,err:=budgetInt(validatorAllocation);if err!=nil{return state,err}
 capacity,err:=budgetInt(state.RemainingCapacity);if err!=nil{return state,err}
 _,long,hybrid,matching:=splitValidatorVault(v,capacity)
 moves:=[]EVMNativeTransfer{}
 for _,row:=range []struct{account,units string}{{accounts.LongTerm,long.String()},{accounts.Hybrid,hybrid.String()},{accounts.Matching,matching.String()}}{
  if row.units!="0"{moves=append(moves,EVMNativeTransfer{accounts.Validators,row.account,row.units})}
 }
 if err=ReviewEVMNativeConservation(before.State.Bank,after.State.Bank,moves);err!=nil{return state,err}
 if _,err=ReviewNativeVaultCustody(after,afterPin,policy,policyPin,accounts,next,ordinal);err!=nil{return state,err}
 return next,nil
}

// ReviewNativeHybridDebit checks one proposed accounting leg, with no
// claim creation or release. LP supply coverage is necessary but does NOT
// establish an enforced lock, approved risk, valid quote or trade. The
// caller must separately authenticate LP evidence and all those conditions.
// This function is not a swap executor or a payment authorization.
func ReviewNativeHybridDebit(before,after NativeCheckpointReview,beforePin,afterPin string,policy LiquidityPolicyManifest,policyPin string,accounts NativeVaultAccounts,state LiquidityFundingState,recipient,units string,lp LiquidityPoolSnapshot,lpSupply,lpCustody string)(LiquidityFundingState,error){
 if err:=nativeVaultBoundary(before,after,beforePin,afterPin);err!=nil{return state,err}
 old,err:=ReviewNativeVaultCustody(before,beforePin,policy,policyPin,accounts,state,state.Budget.Ordinal);if err!=nil{return state,err}
 full,err:=ReviewLiquidityLPCoverage(lp,lpSupply,lpCustody);if err!=nil||!full{return state,fmt.Errorf("hybrid LP coverage")}
 if recipient==accounts.Validators||recipient==accounts.LongTerm||recipient==accounts.Hybrid||recipient==accounts.Matching||recipient==policy.Identity.LPCustody{return state,fmt.Errorf("hybrid recipient aliases reserve")}
 n,err:=budgetInt(units);if err!=nil||n.Sign()==0{return state,fmt.Errorf("hybrid debit amount")}
 limit,err:=budgetInt(old.HybridCreditCeiling);if err!=nil||n.Cmp(limit)>0{return state,fmt.Errorf("hybrid debit exceeds free funded credit")}
 budget,err:=state.Budget.Spend(policy.Budget,state.Budget.Ordinal,units);if err!=nil{return state,err}
 next:=state;next.Budget=budget
 if err=ReviewEVMNativeConservation(before.State.Bank,after.State.Bank,[]EVMNativeTransfer{{accounts.Hybrid,recipient,units}});err!=nil{return state,err}
 if _,err=ReviewNativeVaultCustody(after,afterPin,policy,policyPin,accounts,next,state.Budget.Ordinal);err!=nil{return state,err}
 return next,nil
}
