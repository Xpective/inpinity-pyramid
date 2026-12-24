package monetary

import (
 "fmt"
 "math/big"
)

const SharedMatchingSchema = "inpinity.shared-genesis-matching.review.v1"

// A complete pending staging batch, not a second funding ledger. No
// withdrawal, actual LP deposit, quote authentication or live authority.
type SharedMatchingIntent struct {
 EventID, PoolPolicyHash, Quote, MinimumShares string
 Pool LiquidityPoolSnapshot
}
type SharedMatchingMandate struct {
 Intent SharedMatchingIntent
 Order GenesisReleaseOrder
 Signatures []LiquidityObservationSignature
 Ordinal uint64
}
type SharedMatchingReview struct {
 Staged, Unstaged, GenesisCapReservation, AdditionalCapacityCeiling string
 Deposits []LiquidityLPReview
 SettlementAuthorized, ProductionAuthorized bool
}

// Signed staging evidence commits the exact destination pool policy,
// source event, quote amount, slippage limit and prior pool snapshot.
func SharedMatchingEvidencePin(i SharedMatchingIntent)(string,error){
 if !liquidityHash.MatchString(i.EventID)||!liquidityHash.MatchString(i.PoolPolicyHash){return "",fmt.Errorf("matching identity")}
 for _,s:=range []string{i.Quote,i.MinimumShares}{n,e:=budgetInt(s);if e!=nil||n.Sign()==0{return "",fmt.Errorf("matching amount")}}
 if _,e:=LiquiditySnapshotPin(i.Pool);e!=nil{return "",e}
 return revenuePin(SharedMatchingSchema+"/intent",i)
}

// Independently pin every allowed pool. Current AMM policy uses six-decimal
// stable quote risk thresholds; no BTC/ETH pool activation through this path.
// Replay the COMPLETE pending staging history against the current held
// balances. Historical bank states are derived, not independently proved.
// Never run this on a partial batch or after spending staged funds.
func ReviewSharedGenesisMatching(release GenesisReleasePolicy,releasePin string,roster LiquidityObservationRoster,
 base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,routePins []string,
 revenue RevenuePolicy,revenuePin string,receipts RevenueState,quoteBank []RevenueBalance,
 staged GenesisReleaseState,bank GenesisReleaseBalances,ordinal uint64,mandates []SharedMatchingMandate)(SharedMatchingReview,error){
 var empty SharedMatchingReview
 rp,e:=GenesisReleasePolicyPin(release);if e!=nil||rp!=releasePin{return empty,fmt.Errorf("release pin")}
 rosterPin,e:=LiquidityRosterPin(roster);if e!=nil||rosterPin!=release.RosterHash{return empty,fmt.Errorf("release roster")}
 bp,e:=LiquidityPolicyManifestPin(base);if e!=nil||bp!=release.LiquidityPolicyHash||base.Version!=PlannedLiquidityPolicyVersion||base.Identity.ChainID!=release.ChainID||base.Identity.GenesisHash!=release.GenesisHash{return empty,fmt.Errorf("base policy")}
 if revenue.ChainID!=release.ChainID||revenue.GenesisHash!=release.GenesisHash{return empty,fmt.Errorf("revenue chain identity")}
 if e=ValidateRevenueCustody(revenue,revenuePin,receipts,quoteBank);e!=nil{return empty,e}
 if len(routes)==0||len(routes)>16||len(routes)!=len(routePins)||len(mandates)>len(routes)||staged.NextNonce!=uint64(len(mandates))+1||staged.LastOrdinal>ordinal{return empty,fmt.Errorf("matching batch bounds")}
 assets:=map[string]RevenueAsset{};accounts:=map[string]bool{release.MatchingAccount:true,release.StagingAccount:true,release.RestrictedAccount:true}
 for _,a:=range revenue.Assets{if accounts[a.Custody]{return empty,fmt.Errorf("quote custody alias")};accounts[a.Custody]=true;assets[a.Denom]=a}
 approved:=map[string]LiquidityPolicyManifest{};poolIDs:=map[string]bool{};lpDenoms:=map[string]bool{}
 for j,p:=range routes{
  h,e:=LiquidityPolicyManifestPin(p);id:=p.Identity
  asset,ok:=assets[id.QuoteDenom]
  if e!=nil||h!=routePins[j]||p.Version!=PlannedLiquidityPolicyVersion||p.Budget!=base.Budget||id.ChainID!=release.ChainID||id.GenesisHash!=release.GenesisHash||id.EngineHash!=base.Identity.EngineHash||!ok||asset.Decimals!=p.QuoteDecimals||p.QuoteDecimals!=6||poolIDs[id.PoolID]||lpDenoms[id.LPDenom]||accounts[id.LPCustody]{return empty,fmt.Errorf("unapproved matching route or alias")}
  if _,ok=assets[id.LPDenom];ok{return empty,fmt.Errorf("LP denomination aliases revenue")}
  poolIDs[id.PoolID]=true;lpDenoms[id.LPDenom]=true;accounts[id.LPCustody]=true;approved[h]=p
 }
 entries:=map[string]RevenueEntry{};for _,r:=range receipts.Entries{entries[r.EventID]=r}
 state,e:=NewGenesisReleaseState(release,releasePin);if e!=nil{return empty,e}
 initial,_:=budgetInt(release.Initial)
 before:=GenesisReleaseBalances{Matching:release.Initial,Restricted:release.Restricted,Staging:"0",Supply:bank.Supply}
 usedEvent,usedReceipt,usedPool:=map[string]bool{},map[string]bool{},map[string]bool{}
 deposits:=[]LiquidityLPReview{}
 for _,m:=range mandates{
  i,o:=m.Intent,m.Order
  route,ok:=approved[i.PoolPolicyHash];entry,found:=entries[i.EventID]
  ev,e:=SharedMatchingEvidencePin(i)
  if e!=nil||!ok||!found||usedEvent[i.EventID]||usedReceipt[entry.ReceiptHash]||usedPool[i.PoolPolicyHash]||entry.ReceiptHash!=o.QuoteReceiptHash||ev!=o.PoolEvidenceHash||entry.Denom!=route.Identity.QuoteDenom||m.Ordinal>ordinal{return empty,fmt.Errorf("matching mandate binding or replay")}
  q,_:=budgetInt(i.Quote);net,_:=budgetInt(entry.Net);if q.Cmp(net)>0{return empty,fmt.Errorf("quote exceeds admitted receipt")}
  if full,e:=ReviewLiquidityLPCoverage(i.Pool,i.Pool.Shares,i.Pool.LockedShares);e!=nil||!full{return empty,fmt.Errorf("matching requires full recorded LP custody")}
  lp,e:=ReviewLiquidityLPAdd(i.Pool,i.Pool.Shares,i.Pool.LockedShares,o.Units,i.Quote,i.MinimumShares,true);if e!=nil{return empty,e}
  n,_:=budgetInt(o.Units);previous,_:=budgetInt(state.Staged);next:=budgetAdd(previous,n)
  if next.Cmp(initial)>0{return empty,fmt.Errorf("shared Genesis matching cap")}
  after:=GenesisReleaseBalances{Matching:budgetSub(initial,next).String(),Restricted:release.Restricted,Staging:next.String(),Supply:bank.Supply}
  state,e=ReviewGenesisStaging(release,releasePin,roster,state,o,m.Signatures,m.Ordinal,before,after);if e!=nil{return empty,e}
  before=after;usedEvent[i.EventID]=true;usedReceipt[entry.ReceiptHash]=true;usedPool[i.PoolPolicyHash]=true;deposits=append(deposits,lp)
 }
 // Empty batch needs the same coverage check as a nonempty replay.
 supply,e:=budgetInt(bank.Supply);if e!=nil{return empty,e};restricted,_:=budgetInt(release.Restricted)
 if supply.Cmp(capUnits)>0||new(big.Int).Add(initial,restricted).Cmp(supply)>0||state!=staged||before!=bank{return empty,fmt.Errorf("shared staging recovery mismatch")}
 plan,e:=PlannedGenesisFunding();if e!=nil{return empty,e}
 return SharedMatchingReview{Staged:state.Staged,Unstaged:bank.Matching,GenesisCapReservation:plan.GenesisCapReservation,AdditionalCapacityCeiling:plan.RemainingLiquidityCapacity,Deposits:deposits},nil
}
