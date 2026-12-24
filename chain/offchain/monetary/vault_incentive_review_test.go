package monetary

import (
 "math/big"
 "strings"
 "testing"
)

func vaultIncentiveFixture(t *testing.T)(VaultIncentivePolicy,LiquidityPolicyManifest,LiquidityFundingState,LiquidityFundingBalances,LiquidityFundingBalances,string){
 t.Helper()
 id:=LiquidityPolicyIdentity{ChainID:"fixture",GenesisHash:strings.Repeat("a",64),EngineHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"liquidityquote",LPDenom:"liquiditylp",LPCustody:strings.Repeat("c",40),RosterHash:strings.Repeat("d",64)}
 base,e:=BuildPlannedLiquidityPolicyManifest(id,LiquidityBudgetPolicy{Burst:"100000000000000000000",PerTx:"100000000000000000000"});if e!=nil{t.Fatal(e)}
 ph,e:=LiquidityPolicyManifestPin(base);if e!=nil{t.Fatal(e)}
 p:=VaultIncentivePolicy{VaultIncentiveSchema,ph,1,1500,1500}
 pin,e:=VaultIncentivePolicyPin(p,base);if e!=nil{t.Fatal(e)}
 start,e:=NewPlannedLiquidityFundingState();if e!=nil{t.Fatal(e)}
 before:=LiquidityFundingBalances{"45000000000000000000","0","0","0","90000000000000000000"}
 after:=LiquidityFundingBalances{"42750000000000000000","1575000000000000000","450000000000000000","225000000000000000",before.Supply}
 return p,base,start,before,after,pin
}

func TestVaultIncentiveFundingNoDoubleCount(t *testing.T){
 p,base,start,before,after,pin:=vaultIncentiveFixture(t)
 got,next,e:=ReviewVaultIncentiveFunding(p,pin,base,start,1,"100000000000000000000",before.Validators,before,after)
 if e!=nil||got.Vault!="2250000000000000000"||got.LongProtected!="900000000000000000"||got.StakingIntent!="337500000000000000"||got.LPIntent!="337500000000000000"||got.Hybrid!=after.Hybrid||got.Matching!=after.Matching||!got.FundingReconciled||got.PayoutAuthorized||got.ProductionAuthorized{t.Fatal(got,e)}
 if next.LongFunded!=after.LongTerm||next.Budget.Balance!=after.Hybrid||got.RemainingCapacity!=next.RemainingCapacity{t.Fatal(next)}
 if _,s,e:=ReviewVaultIncentiveFunding(p,pin,base,next,1,"100000000000000000000",before.Validators,before,after);e==nil||s!=next{t.Fatal("replay accepted")}
 zero,final,e:=ReviewVaultIncentiveFunding(p,pin,base,next,2,"0","0",after,after)
 if e!=nil||zero.StakingIntent!="0"||zero.LPIntent!="0"||final.RemainingCapacity!=next.RemainingCapacity{t.Fatal(zero,final,e)}
 p.StartOrdinal=2;pin,e=VaultIncentivePolicyPin(p,base);if e!=nil{t.Fatal(e)}
 paused,_,e:=ReviewVaultIncentiveFunding(p,pin,base,start,1,"100000000000000000000",before.Validators,before,after)
 if e!=nil||paused.StakingIntent!="0"||paused.LPIntent!="0"||paused.LongProtected!=after.LongTerm{t.Fatal(paused,e)}
}

func TestVaultIncentiveRejectsPolicyAndFundingSubstitution(t *testing.T){
 p,base,start,before,after,pin:=vaultIncentiveFixture(t)
 for _,rates:=range [][2]uint32{{3001,0},{1500,1501},{0,3001},{^uint32(0),1}}{
  bad:=p;bad.StakingBPS,bad.LPBPS=rates[0],rates[1];if _,e:=VaultIncentivePolicyPin(bad,base);e==nil{t.Fatal("over-cap rates",rates)}
 }
 bad:=p;bad.StakingBPS=1000
 if _,_,e:=ReviewVaultIncentiveFunding(bad,pin,base,start,1,"100000000000000000000",before.Validators,before,after);e==nil{t.Fatal("modified rate accepted")}
 bad=p;bad.StartOrdinal=0;if _,e:=VaultIncentivePolicyPin(bad,base);e==nil{t.Fatal("zero start")}
 altered:=after;altered.LongTerm="1575000000000000001"
 if _,s,e:=ReviewVaultIncentiveFunding(p,pin,base,start,1,"100000000000000000000",before.Validators,before,altered);e==nil||s!=start{t.Fatal("unfunded intent")}
 if _,_,e:=ReviewVaultIncentiveFunding(p,pin,base,start,1,"100000000000000000000","45000000000000000001",before,after);e==nil{t.Fatal("wrong validator reward")}
 corrupt:=start;corrupt.RemainingCapacity="1"
 if _,_,e:=ReviewVaultIncentiveFunding(p,pin,base,corrupt,1,"100000000000000000000",before.Validators,before,after);e==nil{t.Fatal("wrong cap")}
}

func TestVaultIncentiveIntegerTails(t *testing.T){
 for n:=int64(0);n<=200;n++{
  v,long,h,m:=splitValidatorVault(big.NewInt(100000),big.NewInt(n))
  for _,rates:=range [][2]uint32{{0,0},{3000,0},{0,3000},{1500,1500},{1234,1766}}{
   protected,s,l:=splitVaultIncentives(v,long,rates[0],rates[1])
   sum:=budgetAdd(budgetAdd(protected,s),budgetAdd(l,budgetAdd(h,m)))
   if protected.Sign()<0||sum.Cmp(v)!=0||budgetAdd(s,l).Cmp(new(big.Int).Quo(new(big.Int).Mul(v,big.NewInt(3)),big.NewInt(10)))>0{t.Fatal(n,rates)}
  }
 }
}
