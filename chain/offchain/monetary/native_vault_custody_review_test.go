package monetary

import("strings";"testing")

func TestNativeVaultCustodyReview(t *testing.T){
 a,b,c,d,owner,lp:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40),strings.Repeat("d",40),strings.Repeat("e",40),strings.Repeat("f",40)
 id:=NativeCheckpointIdentity{"fixture",strings.Repeat("1",64),strings.Repeat("2",64),9}
 identity:=LiquidityPolicyIdentity{ChainID:id.ChainID,GenesisHash:id.GenesisHash,EngineHash:strings.Repeat("3",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"quote",LPDenom:"lp",LPCustody:lp,RosterHash:strings.Repeat("4",64)}
 policy,err:=BuildLiquidityPolicyManifest(identity,LiquidityBudgetPolicy{Burst:"100",PerTx:"100"},"100");if err!=nil{t.Fatal(err)}
 pp,err:=LiquidityPolicyManifestPin(policy);if err!=nil{t.Fatal(err)}
 start,err:=NewLiquidityFundingState("100");if err!=nil{t.Fatal(err)}
 before:=LiquidityFundingBalances{"2000","0","0","0","2000"}
 after:=LiquidityFundingBalances{"1900","70","20","10","2000"}
 state,err:=ReconcileLiquidityFunding(policy.Budget,start,1,"2000",before,after);if err!=nil{t.Fatal(err)}
 bank:=EVMNativeSnapshot{"2000",map[string]string{a:"1900",b:"70",c:"20",d:"10"}}
 claim:=NativeCustodyClaim{"liquidity/1","liquidity",c,owner,"7"}
 p:=NativeCheckpointReview{id,id,NativePrecompileSnapshot{bank,[]NativeCustodyClaim{claim},strings.Repeat("5",64)}}
 pin,err:=NativeCheckpointPin(p);if err!=nil{t.Fatal(err)}
 accounts:=NativeVaultAccounts{a,b,c,d}
 got,err:=ReviewNativeVaultCustody(p,pin,policy,pp,accounts,state,1)
 if err!=nil||got.HybridObligations!="7"||got.HybridUncommitted!="13"||got.HybridCreditCeiling!="13"{t.Fatal(got,err)}
 // A physical reserve of 20 with an outstanding 7 cannot expose the
 // full remaining credit of 12. Reserve the same aggregate budget once.
 limited,err:=BuildLiquidityPolicyManifest(identity,LiquidityBudgetPolicy{Burst:"12",PerTx:"10"},"100");if err!=nil{t.Fatal(err)}
 lpPin,err:=LiquidityPolicyManifestPin(limited);if err!=nil{t.Fatal(err)}
 limitedState,err:=ReconcileLiquidityFunding(limited.Budget,start,1,"2000",before,after);if err!=nil{t.Fatal(err)}
 constrained,err:=ReviewNativeVaultCustody(p,pin,limited,lpPin,accounts,limitedState,1)
 if err!=nil||constrained.HybridUncommitted!="13"||constrained.HybridCreditCeiling!="5"{t.Fatal("reserved budget reused",constrained,err)}
 exhausted:=limitedState;exhausted.Budget.Credit="3"
 constrained,err=ReviewNativeVaultCustody(p,pin,limited,lpPin,accounts,exhausted,1)
 if err!=nil||constrained.HybridCreditCeiling!="0"{t.Fatal("insufficient settlement budget was exposed",constrained,err)}

 if _,err=ReviewNativeVaultCustody(p,pin,policy,pp,NativeVaultAccounts{a,b,c,c},state,1);err==nil{t.Fatal("aliased reserves")}
 if _,err=ReviewNativeVaultCustody(p,pin,policy,pp,accounts,state,2);err==nil{t.Fatal("wrong ordinal")}
 bad:=p;protected:=claim;protected.Custody=b;bad.State.Claims=[]NativeCustodyClaim{protected}
 badPin,err:=NativeCheckpointPin(bad);if err!=nil{t.Fatal(err)}
 if _,err=ReviewNativeVaultCustody(bad,badPin,policy,pp,accounts,state,1);err==nil{t.Fatal("protected reserve double committed")}
 unrelated:=claim;unrelated.Module="creator";unrelated.ID="creator/1";bad.State.Claims=[]NativeCustodyClaim{unrelated}
 badPin,err=NativeCheckpointPin(bad);if err!=nil{t.Fatal(err)}
 if _,err=ReviewNativeVaultCustody(bad,badPin,policy,pp,accounts,state,1);err==nil{t.Fatal("unrelated obligation accepted")}
 changed:=state;changed.LongFunded="69"
 if _,err=ReviewNativeVaultCustody(p,pin,policy,pp,accounts,changed,1);err==nil{t.Fatal("fabricated backing")}
}
