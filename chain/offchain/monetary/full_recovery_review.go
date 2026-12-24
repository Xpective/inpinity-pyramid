package monetary

import (
 "fmt"
 "math/big"
)

const FullRecoverySchema = "inpinity.pending-matching-recovery.review.v1"

type FullRecoveryPolicy struct {
 Schema, MonetaryHash, AllocationHash, ReleaseHash, RevenueHash string
 PoolAccounts []string // same canonical route order as the reward policy
}
type RecoveryPoolBank struct { PolicyHash, Account, Base, Quote string }
type RecoveryQuoteSupply struct { Denom, Supply string }
type FullRecoverySnapshot struct {
 Monetary MonetaryRecoverySnapshot
 Genesis GenesisBankSnapshot
 Release GenesisReleaseState
 Reserve GenesisReleaseBalances
 Revenue RevenueState
 QuoteBank []RevenueBalance
 QuoteSupply []RecoveryQuoteSupply
 Pools []RecoveryPoolBank
 Mandates []SharedMatchingMandate
}
type FullRecoveryReport struct {
 CheckpointHash, NativeAccounted, NativeUnaccounted, GenesisHeld, Staged string
 Monetary MonetaryRecoveryReport
 Matching SharedMatchingReview
 AccountingMatched, HistoricalExecutionVerified, ProductionAuthorized bool
}

// This policy binds the existing review domains, not a new account or
// authorization. Historical bonded/other Genesis balances are not counted
// as current balances. Conservatively forbid aliases with those addresses.
func FullRecoveryPolicyPin(p FullRecoveryPolicy,core MonetaryRecoveryPolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,stake TimeStakePolicy,exchange ExchangeMandatePolicy,allocation GenesisAllocationManifest,release GenesisReleasePolicy,revenue RevenuePolicy,releaseRoster LiquidityObservationRoster)(string,error){
 cp,e:=MonetaryRecoveryPolicyPin(core,g,v,base,routes,stake,exchange);if e!=nil{return "",e}
 ap,e:=GenesisAllocationPin(allocation);if e!=nil{return "",e}
 rp,e:=GenesisReleasePolicyPin(release);if e!=nil{return "",e}
 vp,e:=RevenuePolicyPin(revenue);if e!=nil{return "",e}
 rebuilt,e:=BuildGenesisReleasePolicy(allocation,ap,base,releaseRoster,release.StagingAccount,release.PerTx,release.StartOrdinal)
 if e!=nil||rebuilt!=release||p.Schema!=FullRecoverySchema||p.MonetaryHash!=cp||p.AllocationHash!=ap||p.ReleaseHash!=rp||p.RevenueHash!=vp||len(routes)==0||len(p.PoolAccounts)!=len(routes)||revenue.ChainID!=release.ChainID||revenue.GenesisHash!=release.GenesisHash{return "",fmt.Errorf("full recovery policy binding")}
 seen:=map[string]bool{}
 add:=func(x string)error{
  if !liquidityCustodyPattern.MatchString(x)||x=="0000000000000000000000000000000000000000"||seen[x]{return fmt.Errorf("full recovery account alias")};seen[x]=true;return nil
 }
 for _,x:=range core.FundingAccounts{if e=add(x);e!=nil{return "",e}}
 for _,x:=range stake.Bindings{if e=add(x.Custody);e!=nil{return "",e}}
 for _,x:=range exchange.Venues{if e=add(x.Destination);e!=nil{return "",e}}
 bp,_:=LiquidityPolicyManifestPin(base);found:=false
 for _,x:=range routes{if e=add(x.Identity.LPCustody);e!=nil{return "",e};h,_:=LiquidityPolicyManifestPin(x);if h==bp{found=true}}
 if !found{if e=add(base.Identity.LPCustody);e!=nil{return "",e}}
 for _,x:=range allocation.Accounts{if e=add(x.Address);e!=nil{return "",e}}
 if e=add(release.StagingAccount);e!=nil{return "",e}
 assets:=map[string]uint32{}
 for _,x:=range revenue.Assets{if e=add(x.Custody);e!=nil{return "",e};assets[x.Denom]=x.Decimals}
 for i,x:=range routes{
  if e=add(p.PoolAccounts[i]);e!=nil{return "",e}
  decimals,ok:=assets[x.Identity.QuoteDenom]
  if !ok||decimals!=6||x.QuoteDecimals!=6{return "",fmt.Errorf("unsupported recovery quote")}
  if _,ok=assets[x.Identity.LPDenom];ok{return "",fmt.Errorf("LP denomination aliases revenue")}
 }
 return revenuePin(FullRecoverySchema+"/policy",p)
}

// Only pending, unspent staging is supported. Quote and pool balance
// observations must come from an independently authenticated common
// checkpoint. No historical or external finality proof is established.
func ReviewFullRecovery(p FullRecoveryPolicy,core MonetaryRecoveryPolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,stake TimeStakePolicy,exchange ExchangeMandatePolicy,allocation GenesisAllocationManifest,release GenesisReleasePolicy,revenue RevenuePolicy,expected string,releaseRoster,exchangeRoster LiquidityObservationRoster,s FullRecoverySnapshot)(FullRecoveryReport,error){
 var empty FullRecoveryReport
 pin,e:=FullRecoveryPolicyPin(p,core,g,v,base,routes,stake,exchange,allocation,release,revenue,releaseRoster)
 if e!=nil||pin!=expected{return empty,fmt.Errorf("full recovery policy pin")}
 report,e:=ReviewMonetaryRecovery(core,g,v,base,routes,stake,exchange,p.MonetaryHash,exchangeRoster,s.Monetary);if e!=nil{return empty,e}
 if _,e=ReviewGenesisAllocations(allocation,p.AllocationHash,base,s.Genesis);e!=nil{return empty,e}
 if s.Reserve.Supply!=s.Monetary.Supply.Actual||len(s.Pools)!=len(routes)||len(s.QuoteSupply)!=len(revenue.Assets){return empty,fmt.Errorf("full recovery snapshot identity")}
 pins:=[]string{}
 for _,x:=range routes{h,_:=LiquidityPolicyManifestPin(x);pins=append(pins,h)}
 matching,e:=ReviewSharedGenesisMatching(release,p.ReleaseHash,releaseRoster,base,routes,pins,revenue,p.RevenueHash,s.Revenue,s.QuoteBank,s.Release,s.Reserve,s.Monetary.Supply.Ordinal,s.Mandates);if e!=nil{return empty,e}
 seenReceipts:=map[string]bool{}
 for _,row:=range s.Revenue.Entries{if seenReceipts[row.ReceiptHash]{return empty,fmt.Errorf("duplicate receipt digest")};seenReceipts[row.ReceiptHash]=true}
 accounted,_:=budgetInt(report.NativeBankAccounted)
 genesisHeld:=new(big.Int)
 for _,x:=range []string{s.Reserve.Matching,s.Reserve.Restricted,s.Reserve.Staging}{n,e:=budgetInt(x);if e!=nil{return empty,e};genesisHeld.Add(genesisHeld,n)}
 accounted.Add(accounted,genesisHeld)
 quotes:=map[string]*big.Int{}
 for _,x:=range s.QuoteBank{n,_:=budgetInt(x.Held);quotes[x.Denom]=n}
 pools:=map[string]LiquidityPoolSnapshot{}
 for i,x:=range s.Pools{
  lp:=s.Monetary.LP[i];route:=routes[i]
  if x.PolicyHash!=pins[i]||x.Account!=p.PoolAccounts[i]||x.Base!=lp.Pool.BaseReserve||x.Quote!=lp.Pool.QuoteReserve{return empty,fmt.Errorf("pool bank reserve mismatch")}
  b,e:=budgetInt(x.Base);if e!=nil{return empty,e};q,e:=budgetInt(x.Quote);if e!=nil{return empty,e}
  accounted.Add(accounted,b);quotes[route.Identity.QuoteDenom].Add(quotes[route.Identity.QuoteDenom],q)
  pools[x.PolicyHash]=lp.Pool
 }
 // Pending deposits require fresh re-authorization if their pool changes.
 for _,x:=range s.Mandates{if pools[x.Intent.PoolPolicyHash]!=x.Intent.Pool{return empty,fmt.Errorf("pending matching pool changed")}}
 for i,x:=range s.QuoteSupply{
  supply,e:=budgetInt(x.Supply)
  if e!=nil||x.Denom!=revenue.Assets[i].Denom||quotes[x.Denom].Cmp(supply)>0{return empty,fmt.Errorf("quote account coverage")}
 }
 supply,_:=budgetInt(s.Monetary.Supply.Actual)
 if accounted.Cmp(supply)>0{return empty,fmt.Errorf("combined native account coverage")}
 digest,e:=revenuePin(FullRecoverySchema+"/checkpoint",struct{Policy string;Snapshot FullRecoverySnapshot}{pin,s});if e!=nil{return empty,e}
 return FullRecoveryReport{CheckpointHash:digest,NativeAccounted:accounted.String(),NativeUnaccounted:budgetSub(supply,accounted).String(),GenesisHeld:genesisHeld.String(),Staged:matching.Staged,Monetary:report,Matching:matching,AccountingMatched:true},nil
}
