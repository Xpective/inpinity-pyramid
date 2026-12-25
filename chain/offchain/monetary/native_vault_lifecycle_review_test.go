package monetary

import("strings";"testing")

func TestNativeVaultLifecycleReview(t *testing.T){
 a,b,c,d,owner,lp:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40),strings.Repeat("d",40),strings.Repeat("e",40),strings.Repeat("f",40)
 point:=func(h int64,root string,balances map[string]string,claims []NativeCustodyClaim)NativeCheckpointReview{
  id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat(root,64),h}
  return NativeCheckpointReview{id,id,NativePrecompileSnapshot{EVMNativeSnapshot{"2000",balances},claims,strings.Repeat("9",64)}}
 }
 before:=point(8,"2",map[string]string{a:"2000"},nil)
 funded:=point(9,"3",map[string]string{a:"1900",b:"70",c:"20",d:"10"},nil)
 pin:=func(p NativeCheckpointReview)string{t.Helper();s,e:=NativeCheckpointPin(p);if e!=nil{t.Fatal(e)};return s}
 id:=LiquidityPolicyIdentity{ChainID:"fixture",GenesisHash:before.BankIdentity.GenesisHash,EngineHash:strings.Repeat("4",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"quote",LPDenom:"lp",LPCustody:lp,RosterHash:strings.Repeat("5",64)}
 policy,err:=BuildLiquidityPolicyManifest(id,LiquidityBudgetPolicy{Burst:"100",PerTx:"100"},"100");if err!=nil{t.Fatal(err)}
 pp,err:=LiquidityPolicyManifestPin(policy);if err!=nil{t.Fatal(err)}
 state,err:=NewLiquidityFundingState("100");if err!=nil{t.Fatal(err)}
 accounts:=NativeVaultAccounts{a,b,c,d}
 next,err:=ReviewNativeVaultFundingTransition(before,funded,pin(before),pin(funded),policy,pp,accounts,state,1,"2000")
 if err!=nil||next.Budget.Balance!="20"||next.RemainingCapacity!="0"{t.Fatal(next,err)}
 if got,err:=ReviewNativeVaultFundingTransition(before,funded,pin(before),pin(funded),policy,pp,accounts,state,2,"2000");err==nil||got!=state{t.Fatal("ordinal gap")}
 claim:=NativeCustodyClaim{"liquidity/1","liquidity",c,owner,"7"}
 // Entitlement comes from an independently checked owner source; this
 // synthetic fixture does not authorize creation of that entitlement.
 reserved:=point(10,"6",funded.State.Bank.Balances,[]NativeCustodyClaim{claim})
 spent:=point(11,"7",map[string]string{a:"1900",b:"70",c:"7",d:"10",owner:"13"},[]NativeCustodyClaim{claim})
 snapshot:=LiquidityPoolSnapshot{BaseReserve:"40000000000000000000000000",QuoteReserve:"20000000000",Shares:"100000",LockedShares:"100000"}
 after,err:=ReviewNativeHybridDebit(reserved,spent,pin(reserved),pin(spent),policy,pp,accounts,next,owner,"13",snapshot,"100000","100000")
 if err!=nil||after.Budget.Balance!="7"||after.RemainingCapacity!="0"{t.Fatal(after,err)}
 if got,err:=ReviewNativeHybridDebit(reserved,spent,pin(reserved),pin(spent),policy,pp,accounts,next,owner,"14",snapshot,"100000","100000");err==nil||got!=next{t.Fatal("held reserve spent")}
 snapshot.LockedShares="99999"
 if _,err=ReviewNativeHybridDebit(reserved,spent,pin(reserved),pin(spent),policy,pp,accounts,next,owner,"13",snapshot,"100000","99999");err==nil{t.Fatal("public LP")}
 snapshot.LockedShares="100000"
 bad:=spent;bad.State.Bank.Balances=map[string]string{a:"1899",b:"70",c:"7",d:"10",owner:"14"}
 if _,err=ReviewNativeHybridDebit(reserved,bad,pin(reserved),pin(bad),policy,pp,accounts,next,owner,"13",snapshot,"100000","100000");err==nil{t.Fatal("unrelated debit")}
 bad=spent;bad.State.Claims=nil
 if _,err=ReviewNativeHybridDebit(reserved,bad,pin(reserved),pin(bad),policy,pp,accounts,next,owner,"13",snapshot,"100000","100000");err==nil{t.Fatal("unapproved release")}
}
