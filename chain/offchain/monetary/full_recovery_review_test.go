package monetary

import (
 "math/big"
 "strings"
 "testing"
)

// Reuse the exact previously tested monetary checkpoint rather than
// constructing an unrelated funding ledger.
func checkFullRecovery(t *testing.T,core MonetaryRecoveryPolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,stake TimeStakePolicy,exchange ExchangeMandatePolicy,corePin string,roster LiquidityObservationRoster,s MonetaryRecoverySnapshot){
 t.Helper()
 _,_,releaseRoster,keys,_,_,_,_:=releaseFixture(t)
 bp,e:=LiquidityPolicyManifestPin(base);if e!=nil{t.Fatal(e)}
 target,_:=budgetInt(PlannedGenesisUnits)
 restricted:=new(big.Int).Sub(target,new(big.Int).Add(unit,big.NewInt(1000))).String()
 allocation:=GenesisAllocationManifest{GenesisAllocationSchema,base.Identity.ChainID,base.Identity.GenesisHash,bp,"uinpi",[]GenesisAllocationRow{
  {strings.Repeat("a",40),"bonded",unit.String()},
  {strings.Repeat("b",40),"matching","1000"},
  {strings.Repeat("d",40),"restricted",restricted},
 }}
 ap,e:=GenesisAllocationPin(allocation);if e!=nil{t.Fatal(e)}
 release,e:=BuildGenesisReleasePolicy(allocation,ap,base,releaseRoster,strings.Repeat("e",40),"100",1);if e!=nil{t.Fatal(e)}
 rp,e:=GenesisReleasePolicyPin(release);if e!=nil{t.Fatal(e)}
 revenue:=RevenuePolicy{Schema:RevenueReviewSchema,ChainID:allocation.ChainID,GenesisHash:allocation.GenesisHash,RosterHash:release.RosterHash,Assets:[]RevenueAsset{{base.Identity.QuoteDenom,"fixture","issuer",strings.Repeat("f",40),6}}}
 vp,e:=RevenuePolicyPin(revenue);if e!=nil{t.Fatal(e)}
 p:=FullRecoveryPolicy{FullRecoverySchema,corePin,ap,rp,vp,[]string{strings.Repeat("10",20),strings.Repeat("12",20)}}
 pin,e:=FullRecoveryPolicyPin(p,core,g,v,base,routes,stake,exchange,allocation,release,revenue,releaseRoster);if e!=nil{t.Fatal(e)}
 gs:=GenesisBankSnapshot{allocation.ChainID,allocation.GenesisHash,"uinpi",PlannedGenesisUnits,nil}
 for _,x:=range allocation.Accounts{gs.Balances=append(gs.Balances,GenesisBankBalance{x.Address,x.Units})}
 state,e:=NewGenesisReleaseState(release,rp);if e!=nil{t.Fatal(e)}
 before:=GenesisReleaseBalances{"1000",restricted,"0",s.Supply.Actual}
 after:=GenesisReleaseBalances{"900",restricted,"100",s.Supply.Actual}
 // The existing LP snapshot is public; make a separate fully locked
 // candidate for pending matching and update the stake custody snapshot.
 s.LP=append([]RecoveryLP{},s.LP...);s.LP[0].Locked="1000";s.LP[0].Pool.LockedShares="1000"
 s.StakeBank=append([]TimeStakeSnapshot{},s.StakeBank...);s.StakeBank[1].ProtocolLocked="1000"
 entry:=RevenueEntry{strings.Repeat("a",64),strings.Repeat("b",64),base.Identity.QuoteDenom,"100"}
 intent:=SharedMatchingIntent{entry.EventID,s.LP[0].PoolPolicyHash,"100","100",s.LP[0].Pool}
 ev,e:=SharedMatchingEvidencePin(intent);if e!=nil{t.Fatal(e)}
 order:=GenesisReleaseOrder{rp,entry.ReceiptHash,ev,"100",1,1,1}
 sigs:=signRelease(t,order,releaseRoster,keys)
 state,e=ReviewGenesisStaging(release,rp,releaseRoster,state,order,sigs,1,before,after);if e!=nil{t.Fatal(e)}
 full:=FullRecoverySnapshot{Monetary:s,Genesis:gs,Release:state,Reserve:after,Revenue:RevenueState{vp,[]RevenueEntry{entry}},QuoteBank:[]RevenueBalance{{entry.Denom,revenue.Assets[0].Custody,"100"}},QuoteSupply:[]RecoveryQuoteSupply{{entry.Denom,"2100"}},Mandates:[]SharedMatchingMandate{{intent,order,sigs,1}}}
 for i,x:=range s.LP{full.Pools=append(full.Pools,RecoveryPoolBank{x.PoolPolicyHash,p.PoolAccounts[i],x.Pool.BaseReserve,x.Pool.QuoteReserve})}
 run:=func(x FullRecoverySnapshot)(FullRecoveryReport,error){return ReviewFullRecovery(p,core,g,v,base,routes,stake,exchange,allocation,release,revenue,pin,releaseRoster,roster,x)}
 got,e:=run(full)
 if e!=nil||!got.AccountingMatched||got.ProductionAuthorized||got.HistoricalExecutionVerified||got.Staged!="100"||len(got.Matching.Deposits)!=1||got.Matching.SettlementAuthorized{t.Fatal(got,e)}
 expected:=new(big.Int)
 // Native accounted = Genesis minus historical bonded + 45 INPI + two 1000-unit pool reserves.
 expected.Sub(target,unit);expected.Add(expected,new(big.Int).Mul(big.NewInt(45),unit));expected.Add(expected,big.NewInt(2000))
 if got.NativeAccounted!=expected.String(){t.Fatal("combined accounting",got.NativeAccounted,expected)}
 for _,fault:=range []string{"genesis","staged","receipt","quote","pool","mandate","stale"}{
  bad:=full
  switch fault{
  case "genesis":bad.Genesis.Balances=append([]GenesisBankBalance{},full.Genesis.Balances...);bad.Genesis.Balances[0].Units="1"
  case "staged":bad.Reserve.Staging="99"
  case "receipt":bad.Revenue.Entries=nil
  case "quote":bad.QuoteSupply=[]RecoveryQuoteSupply{{entry.Denom,"2099"}}
  case "pool":bad.Pools=append([]RecoveryPoolBank{},full.Pools...);bad.Pools[0].Base="999"
  case "mandate":bad.Mandates=nil
  case "stale":
   bad.Monetary.LP=append([]RecoveryLP{},s.LP...);bad.Monetary.LP[0].Pool.BaseReserve="1001"
   bad.Pools=append([]RecoveryPoolBank{},full.Pools...);bad.Pools[0].Base="1001"
  }
  if _,e:=run(bad);e==nil{t.Fatal("invalid combined recovery",fault)}
 }
 alias:=p;alias.PoolAccounts=append([]string{},p.PoolAccounts...);alias.PoolAccounts[0]=revenue.Assets[0].Custody
 if _,e=FullRecoveryPolicyPin(alias,core,g,v,base,routes,stake,exchange,allocation,release,revenue,releaseRoster);e==nil{t.Fatal("cross-domain account alias")}
 // Regression for the actual CI failure: repeating "11" twenty times
 // is the same address as repeating "1" forty times (native stake escrow).
 alias.PoolAccounts[0]=p.PoolAccounts[0]
 alias.PoolAccounts[1]=strings.Repeat("11",20)
 if alias.PoolAccounts[1]!=stake.Bindings[0].Custody{t.Fatal("fixture no longer reproduces native escrow alias")}
 if _,e=FullRecoveryPolicyPin(alias,core,g,v,base,routes,stake,exchange,allocation,release,revenue,releaseRoster);e==nil{t.Fatal("native stake alias accepted")}
}
