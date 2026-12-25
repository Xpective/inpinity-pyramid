package monetary

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

// NativeClosedClaimReview preserves the original opening link and the
// exact full closure. It confers no redemption right. Partial settlements
// retain the active registry entry; they do not produce a closed record.
type NativeClosedClaimReview struct {
 Opening NativeClaimOccurrenceLink
 Closing NativeCheckpointIdentity
 ClosingPin, EntryPin, Kind, RemainingUnits string
}

func NativeClosedClaimPin(r NativeClosedClaimReview)(string,error){
 l:=r.Opening
 if l.Opening.ChainID==""||l.Opening.ChainID!=r.Closing.ChainID||l.Opening.GenesisHash!=r.Closing.GenesisHash||
  l.Opening.StateHeight<1||l.Opening.StateHeight>=r.Closing.StateHeight||!validCheckpointHash(l.Opening.GenesisHash)||
  !validCheckpointHash(l.Opening.AppHash)||!validCheckpointHash(r.Closing.AppHash)||
  !validCheckpointHash(l.OpeningPin)||!validCheckpointHash(l.EntryPin)||!validCheckpointHash(l.KeeperCycle)||!validCheckpointHash(l.JournalCycle)||
  !validCheckpointHash(r.ClosingPin)||!validCheckpointHash(r.EntryPin)||
  (r.Kind!="settle"&&r.Kind!="expire")||(r.Kind=="expire"&&l.Claim.Module!="rarity"){return "",fmt.Errorf("closed claim identity")}
 original,err:=nativeCustodyClaimAmount(l.Claim);if err!=nil{return "",err}
 n,err:=evmNativeInt(r.RemainingUnits);if err!=nil||n.Sign()==0||n.Cmp(original)>0{return "",fmt.Errorf("closed claim amount")}
 raw,err:=json.Marshal(r);if err!=nil{return "",err}
 sum:=sha256.Sum256(append([]byte("inpinity.native-closed-claim.review.v1\x00"),raw...))
 return hex.EncodeToString(sum[:]),nil
}

// ReviewNativeClaimClosure reconstructs a single full close from the
// independently pinned active registry and adjacent economic checkpoints.
// The caller authenticates keeper provenance, committed roots and the
// journal observations. This deliberately does not infer a close from a
// missing balance or from an absent entry in an incomplete roster.
func ReviewNativeClaimClosure(before,after NativeCheckpointReview,beforePin,afterPin string,registry NativeEconomicRegistryReview,registryPin string,keeper,journal map[string]string,entry NativeInvariantEntry)(NativeClosedClaimReview,string,error){
 var empty NativeClosedClaimReview
 a,b:=before.BankIdentity,after.BankIdentity
 if a.ChainID!=b.ChainID||a.GenesisHash!=b.GenesisHash||b.StateHeight<2||a.StateHeight!=b.StateHeight-1||a.AppHash==b.AppHash{return empty,"",fmt.Errorf("claim closure checkpoint continuity")}
 if err:=VerifyNativeEconomicRegistry(registry,before,beforePin,registryPin,keeper,journal);err!=nil{return empty,"",err}
 if err:=VerifyNativeCheckpoint(after,b,afterPin);err!=nil{return empty,"",err}
 c:=entry.Claim
 if c==nil||(c.Kind!="settle"&&c.Kind!="expire")||c.Units!=c.Claim.Units||entry.Sequence!=1||entry.Previous!=beforePin{return empty,"",fmt.Errorf("claim closure requires full disposition")}
 l,ok:=registry.Links[c.Claim.ID]
 if !ok||l.JournalCycle!=c.Cycle{return empty,"",fmt.Errorf("claim closure occurrence")}
 head,err:=NativeInvariantEntryPin(entry);if err!=nil{return empty,"",err}
 index,active,err:=ReplayNativeInvariantJournalWithCycles(NativeInvariantJournal{Initial:before,Entries:[]NativeInvariantEntry{entry}},a,beforePin,head,journal)
 if err!=nil{return empty,"",err}
 if err=index.Reconcile(after.State.Bank,after.State.Claims);err!=nil{return empty,"",err}
 if _,exists:=active[c.Claim.ID];exists{return empty,"",fmt.Errorf("claim still active")}
 result:=NativeClosedClaimReview{Opening:l,Closing:b,ClosingPin:afterPin,EntryPin:head,Kind:c.Kind,RemainingUnits:c.Units}
 pin,err:=NativeClosedClaimPin(result);if err!=nil{return empty,"",err}
 return result,pin,nil
}

// Save/Open persist a previously verified closure receipt, not its proof.
// The external pin must originate from ReviewNativeClaimClosure with
// authenticated inputs; accepting a digest from the archive is unsafe.
func SaveNativeClosedClaim(path string,r NativeClosedClaimReview,expectedPin string)error{
 pin,err:=NativeClosedClaimPin(r);if err!=nil{return err}
 if pin!=expectedPin{return fmt.Errorf("closed claim pin mismatch")}
 raw,err:=json.Marshal(r);if err!=nil{return err}
 return persistNativeReviewBytes(path,raw)
}

func OpenNativeClosedClaim(path,expectedPin string)(NativeClosedClaimReview,error){
 var empty NativeClosedClaimReview
 raw,err:=readNativeReviewBytes(path);if err!=nil{return empty,err}
 var r NativeClosedClaimReview
 if err=json.Unmarshal(raw,&r);err!=nil{return empty,err}
 canonical,err:=json.Marshal(r);if err!=nil||!bytes.Equal(raw,canonical){return empty,fmt.Errorf("noncanonical closed claim")}
 pin,err:=NativeClosedClaimPin(r);if err!=nil{return empty,err}
 if pin!=expectedPin{return empty,fmt.Errorf("closed claim pin mismatch")}
 return r,nil
}
