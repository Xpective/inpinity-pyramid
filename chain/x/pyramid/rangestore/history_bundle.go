package rangestore

import(
 "encoding/hex"
 "fmt"
)

type HistorySlotProof struct{Slot uint64;Index,Segment,Admission StateValue}
type HistoryBundle struct{
 Schema,Chain,GenesisSHA256,AppHash,BootstrapPin string
 Height int64
 Lineage AuthorityLineageProof
 Slots []HistorySlotProof
}
type HistorySummary struct{
 Schema,Chain,GenesisSHA256,AppHash,BootstrapPin string
 Height int64
 Epochs []AuthorityState
 Slots []ReviewRarity
 MembershipsVerified bool
 AppHashAuthenticatedByVerifier,ProductionAuthorized,EconomicRights bool
}
func VerifyHistoryBundle(b HistoryBundle,chain,genesis,appHash,bootstrap string,height int64)(HistorySummary,error){
 var zero HistorySummary
 if b.Schema!="inpinity.native-range-history.bundle.v1"||b.Chain!=chain||b.GenesisSHA256!=genesis||b.AppHash!=appHash||b.BootstrapPin!=bootstrap||
 b.Height!=height||!hashOK(appHash)||len(b.Slots)==0||len(b.Slots)>16{return zero,fmt.Errorf("history bundle identity")}
 root,err:=hex.DecodeString(appHash);if err!=nil{return zero,err}
 epochs,err:=VerifyAuthorityLineage(root,"native_range_review",chain,genesis,bootstrap,height,b.Lineage);if err!=nil{return zero,err}
 out:=HistorySummary{Schema:"inpinity.native-range-history.review.v1",Chain:chain,GenesisSHA256:genesis,AppHash:appHash,BootstrapPin:bootstrap,Height:height,Epochs:epochs,MembershipsVerified:true}
 var prior uint64
 for _,p:=range b.Slots{
  if p.Slot<=prior{return zero,fmt.Errorf("history slot order")}
  v,err:=VerifyHistoricalReviewWithLineage(root,"native_range_review",chain,genesis,bootstrap,height,p.Slot,p.Index,p.Segment,p.Admission,b.Lineage)
  if err!=nil{return zero,err}
  prior=p.Slot;out.Slots=append(out.Slots,v)
 }
 return out,nil
}
