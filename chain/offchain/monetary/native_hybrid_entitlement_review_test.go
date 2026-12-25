package monetary

import("strings";"testing")

func TestNativeHybridEntitlementLifecycle(t *testing.T){
 a,b,c,d,owner,lp,other:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40),strings.Repeat("d",40),strings.Repeat("e",40),strings.Repeat("f",40),strings.Repeat("7",40)
 point:=func(h int64,root string,balances map[string]string,claims []NativeCustodyClaim)NativeCheckpointReview{
  id:=NativeCheckpointIdentity{ChainID:"fixture",GenesisHash:strings.Repeat("1",64),AppHash:strings.Repeat(root,64),StateHeight:h}
  return NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:NativePrecompileSnapshot{Bank:EVMNativeSnapshot{Supply:"2000",Balances:balances},Claims:claims,ModuleStateHash:strings.Repeat("9",64)}}
 }
 pin:=func(p NativeCheckpointReview)string{t.Helper();s,e:=NativeCheckpointPin(p);if e!=nil{t.Fatal(e)};return s}
 before:=point(8,"2",map[string]string{a:"2000"},nil)
 funded:=point(9,"3",map[string]string{a:"1900",b:"70",c:"20",d:"10"},nil)
 identity:=LiquidityPolicyIdentity{ChainID:"fixture",GenesisHash:before.BankIdentity.GenesisHash,EngineHash:strings.Repeat("4",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"quote",LPDenom:"lp",LPCustody:lp,RosterHash:strings.Repeat("5",64)}
 // Burst below physical Hybrid balance exposes budget overcommit even
 // when the bank can physically cover all proposed obligations.
 policy,err:=BuildLiquidityPolicyManifest(identity,LiquidityBudgetPolicy{Burst:"12",PerTx:"10"},"100");if err!=nil{t.Fatal(err)}
 pp,err:=LiquidityPolicyManifestPin(policy);if err!=nil{t.Fatal(err)}
 state,err:=NewLiquidityFundingState("100");if err!=nil{t.Fatal(err)}
 accounts:=NativeVaultAccounts{Validators:a,LongTerm:b,Hybrid:c,Matching:d}
 state,err=ReviewNativeVaultFundingTransition(before,funded,pin(before),pin(funded),policy,pp,accounts,state,1,"2000");if err!=nil{t.Fatal(err)}
 claim:=NativeCustodyClaim{ID:"liquidity/one",Module:"liquidity",Custody:c,Owner:owner,Units:"7"}
 snapshot:=LiquidityPoolSnapshot{BaseReserve:"40000000000000000000000000",QuoteReserve:"20000000000",Shares:"100000",LockedShares:"100000"}
 action:=func(kind string,c NativeCustodyClaim,n string)NativeHybridEntitlementAction{return NativeHybridEntitlementAction{Kind:kind,Claim:c,Units:n,EvidencePin:strings.Repeat("a",64)}}
 run:=func(x,y NativeCheckpointReview,s LiquidityFundingState,v NativeHybridEntitlementAction)(LiquidityFundingState,error){return ReviewNativeHybridEntitlementTransition(x,y,pin(x),pin(y),policy,pp,accounts,s,v,snapshot,"100000","100000")}
 reserve:=point(10,"6",funded.State.Bank.Balances,[]NativeCustodyClaim{claim})
 next,err:=run(funded,reserve,state,action("reserve",claim,"7"));if err!=nil||next!=state{t.Fatal("reserve",err)}
 another:=claim;another.ID="liquidity/two";another.Owner=other;another.Units="6"
 overbook:=point(11,"7",funded.State.Bank.Balances,[]NativeCustodyClaim{claim,another})
 if got,err:=run(reserve,overbook,state,action("reserve",another,"6"));err==nil||got!=state{t.Fatal("budget overbook despite bank coverage")}
 another.Units="5"
 both:=point(11,"7",funded.State.Bank.Balances,[]NativeCustodyClaim{claim,another})
 next,err=run(reserve,both,state,action("reserve",another,"5"));if err!=nil||next!=state{t.Fatal("second reserve",err)}
 released:=point(12,"8",funded.State.Bank.Balances,[]NativeCustodyClaim{claim})
 next,err=run(both,released,state,action("release",another,"5"));if err!=nil||next!=state{t.Fatal("release",err)}
 if got,err:=run(both,released,state,action("release",another,"4"));err==nil||got!=state{t.Fatal("partial release")}
 remaining:=claim;remaining.Units="3"
 partial:=point(13,"b",map[string]string{a:"1900",b:"70",c:"16",d:"10",owner:"4"},[]NativeCustodyClaim{remaining})
 next,err=run(released,partial,state,action("settle",claim,"4"));if err!=nil||next.Budget.Balance!="16"||next.Budget.Spent!="4"{t.Fatal("partial",next,err)}
 final:=point(14,"c",map[string]string{a:"1900",b:"70",c:"13",d:"10",owner:"7"},nil)
 done,err:=run(partial,final,next,action("settle",remaining,"3"));if err!=nil||done.Budget.Spent!="7"||done.Budget.Balance!="13"{t.Fatal("final",done,err)}
 if got,err:=run(partial,final,next,action("settle",claim,"3"));err==nil||got!=next{t.Fatal("stale claim")}
 unrelated:=final;unrelated.State.Bank.Balances=map[string]string{a:"1899",b:"70",c:"13",d:"10",owner:"8"}
 if _,err=run(partial,unrelated,next,action("settle",remaining,"3"));err==nil{t.Fatal("unrelated debit")}
 wrongRecipient:=final;wrongRecipient.State.Bank.Balances=map[string]string{a:"1900",b:"70",c:"13",d:"10",owner:"4",other:"3"}
 if _,err=run(partial,wrongRecipient,next,action("settle",remaining,"3"));err==nil{t.Fatal("wrong recipient")}
 wrong:=action("settle",remaining,"3");wrong.EvidencePin=strings.Repeat("0",64)
 if _,err=run(partial,final,next,wrong);err==nil{t.Fatal("missing source pin")}
 stale:=final;stale.BankIdentity.StateHeight++;stale.ClaimsIdentity=stale.BankIdentity
 if _,err=run(partial,stale,next,action("settle",remaining,"3"));err==nil{t.Fatal("checkpoint gap")}
 if _,err=ReviewNativeHybridEntitlementTransition(partial,final,pin(partial),pin(final),policy,pp,accounts,next,action("settle",remaining,"3"),snapshot,"100000","99999");err==nil{t.Fatal("LP mismatch")}
}
