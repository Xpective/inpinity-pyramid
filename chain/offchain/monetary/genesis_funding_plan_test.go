package monetary

import (
 "math/big"
 "strings"
 "testing"
)

func TestPlannedGenesisFunding(t *testing.T){
 plan,e:=PlannedGenesisFunding();if e!=nil{t.Fatal(e)}
 if plan.GenesisTotal!="133029919700542365143803014"||plan.ScheduledEmission!="99866970080299457634856196986"||plan.GrossCap!="100000000000000000000000000000"||plan.LiquidityCap!="15000000000000000000000000000"||plan.RemainingLiquidityCapacity!="14866970080299457634856196986"||plan.GenesisCapReservation!=plan.GenesisTotal||plan.InitialMatchingCeiling!="100000000000000000000000000"||plan.UnallocatedAboveMatchingCeiling!="33029919700542365143803014"||plan.ProductionAuthorized{t.Fatal(plan)}
 n,_:=new(big.Int).SetString(plan.GenesisTotal,10)
 p:=Project(^uint64(0),n)
 if p.Gross.Cmp(capUnits)!=0||p.Unissued.Sign()!=0{t.Fatal("lifetime cap",p)}
 if ValidatePlannedGenesisSupply(plan.GenesisTotal)!=nil{t.Fatal("exact Genesis refused")}
 for _,bad:=range []string{"0","100000000000000000000000000","0"+plan.GenesisTotal,new(big.Int).Add(n,big.NewInt(1)).String(),new(big.Int).Sub(n,big.NewInt(1)).String()}{if ValidatePlannedGenesisSupply(bad)==nil{t.Fatal("incorrect Genesis accepted",bad)}}
 start,e:=NewPlannedLiquidityFundingState();if e!=nil||start.RemainingCapacity!=plan.RemainingLiquidityCapacity||start.Budget.Balance!="0"||start.Budget.Funded!="0"{t.Fatal(start,e)}
}

func TestPlannedLiquidityPolicyBinding(t *testing.T){
 id:=LiquidityPolicyIdentity{ChainID:"fixture",GenesisHash:strings.Repeat("a",64),EngineHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"liquidityquote",LPDenom:"liquiditylp",LPCustody:strings.Repeat("c",40),RosterHash:strings.Repeat("d",64)}
 p:=LiquidityBudgetPolicy{Burst:"100",PerTx:"10"}
 m,e:=BuildPlannedLiquidityPolicyManifest(id,p);if e!=nil{t.Fatal(e)}
 if m.Version!=PlannedLiquidityPolicyVersion||m.InitialCapacity!="14866970080299457634856196986"{t.Fatal(m)}
 pin,e:=LiquidityPolicyManifestPin(m);if e!=nil{t.Fatal(e)}
 legacy,e:=BuildLiquidityPolicyManifest(id,p,"14900000000000000000000000000");if e!=nil{t.Fatal(e)}
 old,e:=LiquidityPolicyManifestPin(legacy);if e!=nil||old==pin{t.Fatal("legacy pin",e)}
 for _,capacity:=range []string{"14900000000000000000000000000","14866970080299457634856196987","0"}{bad:=m;bad.InitialCapacity=capacity;if _,e=LiquidityPolicyManifestPin(bad);e==nil{t.Fatal("changed planned capacity",capacity)}}
 bad:=m;bad.Identity.BaseDenom="stake";if _,e=LiquidityPolicyManifestPin(bad);e==nil{t.Fatal("wrong native denom")}
 bad=m;bad.RequiresEnforcedLPLock=false;if _,e=LiquidityPolicyManifestPin(bad);e==nil{t.Fatal("unlocked policy")}
}
