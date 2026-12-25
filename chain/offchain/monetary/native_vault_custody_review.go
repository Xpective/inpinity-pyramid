package monetary

import(
 "fmt"
 "math/big"
 "strings"
)

// These addresses are supplied from independently selected configuration,
// not inferred from a bank balance or from the funding record. A real
// owner adapter must authenticate their identity at the same checkpoint.
type NativeVaultAccounts struct{ Validators,LongTerm,Hybrid,Matching string }

type NativeVaultCustodyReview struct{
 Balances LiquidityFundingBalances
 HybridObligations,HybridUncommitted,HybridCreditCeiling string
 PolicyPin string
}

// ReviewNativeVaultCustody reuses the existing policy, budget and exact
// recovery equations against one complete pinned native bank inventory.
// Claims are counted once. LongTerm/Matching are protected; the candidate
// cannot attach claims to them or to the validator allocation account.
// HybridCreditCeiling is a conservative accounting bound, NOT spend
// authorization, risk admission, verified LP lock or reward promise.
func ReviewNativeVaultCustody(p NativeCheckpointReview,checkpointPin string,policy LiquidityPolicyManifest,policyPin string,accounts NativeVaultAccounts,funding LiquidityFundingState,ordinal uint64)(NativeVaultCustodyReview,error){
 var empty NativeVaultCustodyReview
 if err:=VerifyNativeCheckpoint(p,p.BankIdentity,checkpointPin);err!=nil{return empty,err}
 got,err:=LiquidityPolicyManifestPin(policy)
 if err!=nil||got!=policyPin||!validCheckpointHash(policyPin)||policy.Identity.ChainID!=p.BankIdentity.ChainID||policy.Identity.GenesisHash!=p.BankIdentity.GenesisHash||policy.Identity.BaseDenom!="uinpi"{return empty,fmt.Errorf("native vault policy identity")}
 seen:=map[string]bool{policy.Identity.LPCustody:true}
 for _,a:=range []string{accounts.Validators,accounts.LongTerm,accounts.Hybrid,accounts.Matching}{
  if !evmNativeAddress.MatchString(a)||a==strings.Repeat("0",len(a))||seen[a]{return empty,fmt.Errorf("native vault account identity")}
  seen[a]=true
 }
 read:=func(a string)string{if n:=p.State.Bank.Balances[a];n!=""{return n};return "0"}
 b:=LiquidityFundingBalances{Validators:read(accounts.Validators),LongTerm:read(accounts.LongTerm),Hybrid:read(accounts.Hybrid),Matching:read(accounts.Matching),Supply:p.State.Bank.Supply}
 if err=ValidateLiquidityFundingRecovery(policy.Budget,funding,policy.InitialCapacity,ordinal,b);err!=nil{return empty,err}
 owed:=new(big.Int)
 for _,c:=range p.State.Claims{
  switch c.Custody{
  case accounts.Validators,accounts.LongTerm,accounts.Matching:return empty,fmt.Errorf("claim on protected vault allocation")
  case accounts.Hybrid:
   if c.Module!="liquidity"||!strings.HasPrefix(c.ID,"liquidity/"){return empty,fmt.Errorf("unrelated hybrid obligation")}
   n,_:=nativeCustodyClaimAmount(c);owed.Add(owed,n)
  }
 }
 balance,_:=budgetInt(b.Hybrid)
 free:=budgetSub(balance,owed)
 if free.Sign()<0{return empty,fmt.Errorf("hybrid obligation coverage")}
 v,err:=funding.Budget.validate(policy.Budget);if err!=nil{return empty,err}
 // Reserve both physical backing and aggregate funded spending headroom.
 // Policy rollover can leave an outstanding claim without immediate
 // budget capacity. Do not spend uncommitted funds in that case.
 ceiling:=budgetMin(free,v[9])
 for _,n:=range []*big.Int{v[3],budgetSub(v[4],v[5]),budgetSub(v[6],v[7])}{
  available:=budgetSub(n,owed)
  if available.Sign()<0{available=new(big.Int)}
  ceiling=budgetMin(ceiling,available)
 }
 return NativeVaultCustodyReview{b,owed.String(),free.String(),ceiling.String(),policyPin},nil
}
