package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

// NativeClaimOccurrenceLink is a diagnostic association, not a second
// claims ledger. The caller must independently verify keeper provenance
// and retain this link pin with the corresponding authenticated root.
type NativeClaimOccurrenceLink struct {
 Opening NativeCheckpointIdentity
 OpeningPin, EntryPin, KeeperCycle, JournalCycle string
 Claim NativeCustodyClaim
}

// ReviewNativeClaimOpeningLink checks one actual journal opening against
// independently pinned adjacent checkpoints and the supplied keeper-derived
// occurrence. It does not derive or authenticate the keeper history itself.
// The resulting link is only valid for the exact opening and claim.
func ReviewNativeClaimOpeningLink(before,after NativeCheckpointReview,beforePin,afterPin string,entry NativeInvariantEntry,seed map[string]string,keeperCycle string)(NativeClaimOccurrenceLink,string,error){
 var empty NativeClaimOccurrenceLink
 a,b:=before.BankIdentity,after.BankIdentity
 if a.ChainID!=b.ChainID||a.GenesisHash!=b.GenesisHash||b.StateHeight<2||a.StateHeight!=b.StateHeight-1||a.AppHash==b.AppHash||!validCheckpointHash(keeperCycle){
  return empty,"",fmt.Errorf("claim link identity")
 }
 if entry.Claim==nil||(entry.Claim.Kind!="fund"&&entry.Claim.Kind!="reserve")||entry.Sequence!=1||entry.Previous!=beforePin{
  return empty,"",fmt.Errorf("claim link opening")
 }
 if err:=VerifyNativeCheckpoint(after,b,afterPin);err!=nil{return empty,"",err}
 head,err:=NativeInvariantEntryPin(entry);if err!=nil{return empty,"",err}
 j:=NativeInvariantJournal{Initial:before,Entries:[]NativeInvariantEntry{entry}}
 index,active,err:=ReplayNativeInvariantJournalWithCycles(j,a,beforePin,head,seed);if err!=nil{return empty,"",err}
 if err=index.Reconcile(after.State.Bank,after.State.Claims);err!=nil{return empty,"",err}
 c:=entry.Claim
 if active[c.Claim.ID]!=c.Cycle{return empty,"",fmt.Errorf("claim link cycle")}
 link:=NativeClaimOccurrenceLink{Opening:b,OpeningPin:afterPin,EntryPin:head,KeeperCycle:keeperCycle,JournalCycle:c.Cycle,Claim:c.Claim}
 raw,err:=json.Marshal(link);if err!=nil{return empty,"",err}
 sum:=sha256.Sum256(append([]byte("inpinity.native-claim.occurrence-link.v1\x00"),raw...))
 return link,hex.EncodeToString(sum[:]),nil
}

// VerifyNativeClaimOpeningLink requires the independently retained link pin
// AND the caller's authenticated keeper occurrence, and reconstructs the
// economic transition. Never accept a digest supplied by the archive alone.
func VerifyNativeClaimOpeningLink(before,after NativeCheckpointReview,beforePin,afterPin string,entry NativeInvariantEntry,seed map[string]string,keeperCycle,expectedPin string,link NativeClaimOccurrenceLink)error{
 actual,pin,err:=ReviewNativeClaimOpeningLink(before,after,beforePin,afterPin,entry,seed,keeperCycle)
 if err!=nil{return err}
 if actual!=link||!validCheckpointHash(expectedPin)||pin!=expectedPin{return fmt.Errorf("claim occurrence link mismatch")}
 return nil
}
