package monetary

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math/big"
)

const RevenueReviewSchema = "inpinity.revenue-custody.review.v1"

// Detached, intake-only review. Asset identifiers and event indexing must
// be independently normalized by chain-specific verifiers. No bridge mint,
// price conversion, exchange withdrawal or payout is authorized here.
type RevenueAsset struct { Denom, SourceNetwork, SourceAsset, Custody string; Decimals uint32 }
type RevenuePolicy struct { Schema, ChainID, GenesisHash, RosterHash string; Assets []RevenueAsset }
type RevenueReceipt struct {
 PolicyHash, Denom, SourceNetwork, SourceAsset, TxHash, EvidenceHash string
 EventIndex uint32
 Gross, Costs, Net string
 ValidFrom, Deadline uint64
}
type RevenueEntry struct { EventID, ReceiptHash, Denom, Net string }
type RevenueState struct { PolicyHash string; Entries []RevenueEntry }
type RevenueBalance struct { Denom, Custody, Held string }

func revenuePin(domain string,v any)(string,error){
 raw,e:=liquidityBytes(domain+"\x00",v);if e!=nil{return "",e};h:=sha256.Sum256(raw);return hex.EncodeToString(h[:]),nil
}
func RevenuePolicyPin(p RevenuePolicy)(string,error){
 if p.Schema!=RevenueReviewSchema||!liquidityID.MatchString(p.ChainID)||!liquidityHash.MatchString(p.GenesisHash)||!liquidityHash.MatchString(p.RosterHash)||len(p.Assets)==0||len(p.Assets)>16{return "",fmt.Errorf("invalid revenue policy")}
 sources,custodies:=map[[2]string]bool{},map[string]bool{}
 for i,a:=range p.Assets{
  key:=[2]string{a.SourceNetwork,a.SourceAsset}
  if !liquidityID.MatchString(a.Denom)||a.Denom=="uinpi"||!liquidityID.MatchString(a.SourceNetwork)||!liquidityID.MatchString(a.SourceAsset)||!liquidityCustodyPattern.MatchString(a.Custody)||a.Decimals>18||sources[key]||custodies[a.Custody]||(i>0&&p.Assets[i-1].Denom>=a.Denom){return "",fmt.Errorf("invalid or duplicate revenue asset")}
  sources[key]=true;custodies[a.Custody]=true
 }
 return revenuePin(RevenueReviewSchema+"/policy",p)
}
// Deliberately excludes asset, pool, amount, evidence and policy: one
// canonical source event cannot be booked twice by changing those fields.
func RevenueEventID(r RevenueReceipt)(string,error){
 if !liquidityID.MatchString(r.SourceNetwork)||!liquidityHash.MatchString(r.TxHash){return "",fmt.Errorf("invalid source event")}
 return revenuePin(RevenueReviewSchema+"/event",struct{Network,Tx string;Index uint32}{r.SourceNetwork,r.TxHash,r.EventIndex})
}
func RevenueReceiptBytes(r RevenueReceipt)([]byte,error){
 if _,e:=RevenueEventID(r);e!=nil{return nil,e}
 if !liquidityHash.MatchString(r.PolicyHash)||!liquidityHash.MatchString(r.EvidenceHash)||!liquidityID.MatchString(r.Denom)||!liquidityID.MatchString(r.SourceAsset)||r.ValidFrom==0||r.Deadline<r.ValidFrom||r.Deadline-r.ValidFrom>100{return nil,fmt.Errorf("invalid receipt")}
 g,e:=budgetInt(r.Gross);if e!=nil{return nil,e};c,e:=budgetInt(r.Costs);if e!=nil{return nil,e};n,e:=budgetInt(r.Net)
 if e!=nil||n.Sign()==0||budgetAdd(c,n).Cmp(g)!=0{return nil,fmt.Errorf("invalid net revenue")}
 return liquidityBytes(RevenueReviewSchema+"/receipt\x00",r)
}
func NewRevenueState(p RevenuePolicy,pin string)(RevenueState,error){
 h,e:=RevenuePolicyPin(p);if e!=nil||h!=pin{return RevenueState{},fmt.Errorf("revenue policy pin")};return RevenueState{h,[]RevenueEntry{}},nil
}
// Bounded diagnostic only: a future indexed SDK registry must preserve
// event IDs across policy upgrades and reconstruct history independently.
func ValidateRevenueCustody(p RevenuePolicy,pin string,s RevenueState,balances []RevenueBalance)error{
 h,e:=RevenuePolicyPin(p);if e!=nil||h!=pin||s.PolicyHash!=pin||len(s.Entries)>4096||len(balances)!=len(p.Assets){return fmt.Errorf("revenue state identity or bounds")}
 totals:=map[string]*big.Int{};seen:=map[string]bool{}
 for _,a:=range p.Assets{totals[a.Denom]=new(big.Int)}
 for _,r:=range s.Entries{
  v,e:=budgetInt(r.Net);t,ok:=totals[r.Denom]
  if e!=nil||v.Sign()==0||!ok||!liquidityHash.MatchString(r.EventID)||!liquidityHash.MatchString(r.ReceiptHash)||seen[r.EventID]{return fmt.Errorf("invalid revenue journal")}
  seen[r.EventID]=true;t.Add(t,v);if t.BitLen()>256{return fmt.Errorf("revenue total overflow")}
 }
 for i,a:=range p.Assets{b:=balances[i];if b.Denom!=a.Denom||b.Custody!=a.Custody||b.Held!=totals[a.Denom].String(){return fmt.Errorf("revenue custody mismatch")}}
 return nil
}
// VerifyRevenueReceiptAuthorization verifies only the canonical signed
// receipt. Caller must independently authenticate evidence, reconcile custody
// and consume the global event ID in the same transaction. No bank authority.
func VerifyRevenueReceiptAuthorization(p RevenuePolicy,pin string,roster LiquidityObservationRoster,r RevenueReceipt,sigs []LiquidityObservationSignature,ordinal uint64)(RevenueEntry,error){
 var empty RevenueEntry
 h,e:=RevenuePolicyPin(p);if e!=nil||h!=pin||r.PolicyHash!=pin||ordinal<r.ValidFrom||ordinal>r.Deadline{return empty,fmt.Errorf("receipt policy or validity")}
 rp,e:=LiquidityRosterPin(roster);if e!=nil||rp!=p.RosterHash||len(sigs)<roster.Threshold||len(sigs)>len(roster.Keys){return empty,fmt.Errorf("receipt roster")}
 raw,e:=RevenueReceiptBytes(r);if e!=nil{return empty,e}
 approved:=false;for _,a:=range p.Assets{if a.Denom==r.Denom&&a.SourceNetwork==r.SourceNetwork&&a.SourceAsset==r.SourceAsset{approved=true}}
 if !approved{return empty,fmt.Errorf("unapproved revenue asset")}
 id,e:=RevenueEventID(r);if e!=nil{return empty,e}
 allowed:=map[string]bool{};for _,key:=range roster.Keys{allowed[key]=true}
 for _,sig:=range sigs{
  if !allowed[sig.PublicKey]{return empty,fmt.Errorf("unknown or duplicate signer")};delete(allowed,sig.PublicKey)
  key,_:=hex.DecodeString(sig.PublicKey);v,e:=hex.DecodeString(sig.Signature)
  if e!=nil||len(v)!=ed25519.SignatureSize||hex.EncodeToString(v)!=sig.Signature||!ed25519.Verify(ed25519.PublicKey(key),raw,v){return empty,fmt.Errorf("invalid receipt signature")}
 }
 digest:=sha256.Sum256(raw)
 return RevenueEntry{id,hex.EncodeToString(digest[:]),r.Denom,r.Net},nil
}

// Requires actual independently obtained snapshots and an approved roster.
// Signatures attest to evidence, not proof of external finality or asset
// authenticity. No spending; admitted net amount must remain in custody.
func ReviewRevenueReceipt(p RevenuePolicy,pin string,roster LiquidityObservationRoster,s RevenueState,r RevenueReceipt,sigs []LiquidityObservationSignature,ordinal uint64,before,after []RevenueBalance)(RevenueState,error){
 if e:=ValidateRevenueCustody(p,pin,s,before);e!=nil{return s,e}
 if len(s.Entries)>=4096{return s,fmt.Errorf("receipt capacity")}
 entry,e:=VerifyRevenueReceiptAuthorization(p,pin,roster,r,sigs,ordinal);if e!=nil{return s,e}
 for _,x:=range s.Entries{if x.EventID==entry.EventID{return s,fmt.Errorf("source event already booked")}}
 next:=RevenueState{pin,append(append([]RevenueEntry{},s.Entries...),entry)}
 if e:=ValidateRevenueCustody(p,pin,next,after);e!=nil{return s,e};return next,nil
}
