package monetary

import (
 "strings"
 "testing"
)

func TestSharedGenesisMatching(t *testing.T){
 release,pin,roster,keys,initial,order,before,after:=releaseFixture(t)
 _,base,_,_:=genesisAllocationFixture(t)
 second:=base;second.Identity.PoolID="second-pool";second.Identity.LPDenom="secondlp";second.Identity.LPCustody=strings.Repeat("8",40)
 second,e:=BuildPlannedLiquidityPolicyManifest(second.Identity,base.Budget);if e!=nil{t.Fatal(e)}
 bp,_:=LiquidityPolicyManifestPin(base);sp,_:=LiquidityPolicyManifestPin(second)
 routes:=[]LiquidityPolicyManifest{base,second};pins:=[]string{bp,sp}
 rev:=RevenuePolicy{Schema:RevenueReviewSchema,ChainID:release.ChainID,GenesisHash:release.GenesisHash,RosterHash:release.RosterHash,Assets:[]RevenueAsset{{Denom:base.Identity.QuoteDenom,SourceNetwork:"fixture",SourceAsset:"issuer",Custody:strings.Repeat("7",40),Decimals:6}}}
 revPin,e:=RevenuePolicyPin(rev);if e!=nil{t.Fatal(e)}
 entries:=RevenueState{PolicyHash:revPin,Entries:[]RevenueEntry{{strings.Repeat("a",64),strings.Repeat("e",64),base.Identity.QuoteDenom,"50"},{strings.Repeat("b",64),strings.Repeat("d",64),base.Identity.QuoteDenom,"50"}}}
 quote:=[]RevenueBalance{{base.Identity.QuoteDenom,rev.Assets[0].Custody,"100"}}
 pool:=LiquidityPoolSnapshot{"1000","500","1000","1000"}
 mandate:=func(i int,o GenesisReleaseOrder,at uint64)SharedMatchingMandate{
  t.Helper();intent:=SharedMatchingIntent{entries.Entries[i].EventID,pins[i],"50","100",pool}
  o.QuoteReceiptHash=entries.Entries[i].ReceiptHash;o.PoolEvidenceHash,e=SharedMatchingEvidencePin(intent);if e!=nil{t.Fatal(e)}
  return SharedMatchingMandate{intent,o,signRelease(t,o,roster,keys),at}
 }
 one:=mandate(0,order,5)
 mid,e:=ReviewGenesisStaging(release,pin,roster,initial,one.Order,one.Signatures,5,before,after);if e!=nil{t.Fatal(e)}
 order.Nonce=2;two:=mandate(1,order,6)
 bank:=after;n,_:=budgetInt(after.Matching);hundred,_:=budgetInt("100");bank.Matching=budgetSub(n,hundred).String();bank.Staging="200"
 final,e:=ReviewGenesisStaging(release,pin,roster,mid,two.Order,two.Signatures,6,after,bank);if e!=nil{t.Fatal(e)}
 run:=func(ms []SharedMatchingMandate,s GenesisReleaseState,b GenesisReleaseBalances,q []RevenueBalance)(SharedMatchingReview,error){return ReviewSharedGenesisMatching(release,pin,roster,base,routes,pins,rev,revPin,entries,q,s,b,6,ms)}
 good,e:=run([]SharedMatchingMandate{one,two},final,bank,quote);if e!=nil||good.Staged!="200"||len(good.Deposits)!=2||good.Deposits[0].Shares!="100"||good.SettlementAuthorized||good.ProductionAuthorized{t.Fatal(good,e)}
 reject:=func(ms []SharedMatchingMandate,s GenesisReleaseState,b GenesisReleaseBalances,q []RevenueBalance){t.Helper();if _,e:=run(ms,s,b,q);e==nil{t.Fatal("bad matching batch accepted")}}
 reject([]SharedMatchingMandate{one},final,bank,quote)
 reject([]SharedMatchingMandate{one,one},final,bank,quote)
 changed:=two;changed.Intent.EventID=one.Intent.EventID;reject([]SharedMatchingMandate{one,changed},final,bank,quote)
 changed=two;changed.Intent.PoolPolicyHash=bp;reject([]SharedMatchingMandate{one,changed},final,bank,quote)
 changed=two;changed.Intent.Quote="51";reject([]SharedMatchingMandate{one,changed},final,bank,quote)
 changed=two;changed.Signatures=changed.Signatures[:1];reject([]SharedMatchingMandate{one,changed},final,bank,quote)
 badBank:=bank;badBank.Staging="199";reject([]SharedMatchingMandate{one,two},final,badBank,quote)
 badBank=bank;badBank.Restricted="0";reject([]SharedMatchingMandate{one,two},final,badBank,quote)
 reject([]SharedMatchingMandate{one,two},final,bank,[]RevenueBalance{{base.Identity.QuoteDenom,rev.Assets[0].Custody,"99"}})
 // Even a freshly signed overbooking cannot spend more than the receipt.
 changed=two;changed.Intent.Quote="51";changed.Order.PoolEvidenceHash,e=SharedMatchingEvidencePin(changed.Intent);if e!=nil{t.Fatal(e)};changed.Signatures=signRelease(t,changed.Order,roster,keys);reject([]SharedMatchingMandate{one,changed},final,bank,quote)
 // Re-pinned alias and incompatible decimals must fail even with no mandates.
 alias:=second;alias.Identity.LPCustody=base.Identity.LPCustody
 alias,e=BuildPlannedLiquidityPolicyManifest(alias.Identity,base.Budget);if e!=nil{t.Fatal(e)}
 aliasPin,_:=LiquidityPolicyManifestPin(alias)
 if _,e=ReviewSharedGenesisMatching(release,pin,roster,base,[]LiquidityPolicyManifest{base,alias},[]string{bp,aliasPin},rev,revPin,entries,quote,initial,before,6,nil);e==nil{t.Fatal("aliased LP custody")}
 wrong:=rev;wrong.Assets=append([]RevenueAsset{},rev.Assets...);wrong.Assets[0].Decimals=8
 wrongPin,_:=RevenuePolicyPin(wrong);wrongEntries:=entries;wrongEntries.PolicyHash=wrongPin
 if _,e=ReviewSharedGenesisMatching(release,pin,roster,base,routes,pins,wrong,wrongPin,wrongEntries,quote,initial,before,6,nil);e==nil{t.Fatal("unsupported quote precision")}
 empty,e:=run(nil,initial,before,quote);if e!=nil||empty.Staged!="0"{t.Fatal(empty,e)}
}
