package monetary

import (
 "strings"
 "testing"
)

func TestLiquidityPolicyManifest(t *testing.T){
 id:=LiquidityPolicyIdentity{
  ChainID:"fixture",GenesisHash:strings.Repeat("a",64),EngineHash:strings.Repeat("b",64),
  PoolID:"fixture-pool",BaseDenom:"nativefixture",QuoteDenom:"liquidityquote",LPDenom:"liquiditylp",
  LPCustody:strings.Repeat("c",40),RosterHash:strings.Repeat("d",64),
 }
 p:=LiquidityBudgetPolicy{Burst:"6480000000000000000000",PerTx:"6480000000000000000000"}
 m,e:=BuildLiquidityPolicyManifest(id,p,"14900000000000000000000000000");if e!=nil{t.Fatal(e)}
 pin,e:=LiquidityPolicyManifestPin(m);if e!=nil||!liquidityHash.MatchString(pin){t.Fatal(pin,e)}
 for _,change:=range []func(*LiquidityPolicyManifest){
  func(m *LiquidityPolicyManifest){m.TotalFeeBPS=31},
  func(m *LiquidityPolicyManifest){m.ProtocolFeeBPS=0},
  func(m *LiquidityPolicyManifest){m.RatesPPM[4]=31411},
  func(m *LiquidityPolicyManifest){m.QuoteFloors[0]="1"},
  func(m *LiquidityPolicyManifest){m.RiskCeilingsBPS[0]=101},
  func(m *LiquidityPolicyManifest){m.HybridPercent=21},
  func(m *LiquidityPolicyManifest){m.RequiresEnforcedLPLock=false},
  func(m *LiquidityPolicyManifest){m.ObservationWindow=99},
  func(m *LiquidityPolicyManifest){m.QuoteDecimals=18},
 }{bad:=m;change(&bad);if _,e=LiquidityPolicyManifestPin(bad);e==nil{t.Fatal("altered constants accepted")}}
 for _,change:=range []func(*LiquidityPolicyManifest){
  func(m *LiquidityPolicyManifest){m.Identity.EngineHash=strings.Repeat("e",64)},
  func(m *LiquidityPolicyManifest){m.Identity.RosterHash=strings.Repeat("e",64)},
  func(m *LiquidityPolicyManifest){m.Identity.LPCustody=strings.Repeat("e",40)},
  func(m *LiquidityPolicyManifest){m.Identity.LPDenom="otherlp"},
  func(m *LiquidityPolicyManifest){m.Budget.PerTx="1"},
  func(m *LiquidityPolicyManifest){m.InitialCapacity="0"},
 }{
  changed:=m;change(&changed)
  other,e:=LiquidityPolicyManifestPin(changed);if e!=nil||other==pin{t.Fatal("configuration not bound",other,e)}
 }
 bad:=m;bad.Identity.LPDenom=bad.Identity.BaseDenom
 if _,e=LiquidityPolicyManifestPin(bad);e==nil{t.Fatal("asset collision")}
}
