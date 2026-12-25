package monetary

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

// NativeEconomicRegistryReview stores verified opening associations for
// the exact active claim roster at an externally pinned checkpoint.
// It does not own balances, claim rights or closed historical claims.
// Unsupported old openings without a verified link must not be invented.
type NativeEconomicRegistryReview struct {
 CheckpointPin string
 Links map[string]NativeClaimOccurrenceLink
}

// NativeEconomicRegistryPin binds links to the current complete checkpoint
// and separately authenticated active keeper/journal occurrence maps.
// Initial link creation must use VerifyNativeClaimOpeningLink and its
// independent historical evidence. This review cannot authenticate history.
func NativeEconomicRegistryPin(r NativeEconomicRegistryReview,p NativeCheckpointReview,checkpointPin string,keeper,journal map[string]string)(string,error){
 if r.CheckpointPin!=checkpointPin||len(r.Links)!=len(p.State.Claims)||len(keeper)!=len(r.Links)||len(journal)!=len(r.Links){return "",fmt.Errorf("registry roster")}
 if err:=VerifyNativeCheckpoint(p,p.BankIdentity,checkpointPin);err!=nil{return "",err}
 id:=p.BankIdentity
 seenKeeper,seenJournal:=map[string]bool{},map[string]bool{}
 for _,c:=range p.State.Claims{
  l,ok:=r.Links[c.ID]
  if !ok||l.Claim.ID!=c.ID||l.Claim.Module!=c.Module||l.Claim.Owner!=c.Owner||l.Claim.Custody!=c.Custody||
   l.Opening.ChainID!=id.ChainID||l.Opening.GenesisHash!=id.GenesisHash||l.Opening.StateHeight<1||l.Opening.StateHeight>id.StateHeight||
   !validCheckpointHash(l.Opening.AppHash)||!validCheckpointHash(l.OpeningPin)||!validCheckpointHash(l.EntryPin)||
   !validCheckpointHash(l.KeeperCycle)||!validCheckpointHash(l.JournalCycle)||keeper[c.ID]!=l.KeeperCycle||journal[c.ID]!=l.JournalCycle||
   seenKeeper[l.KeeperCycle]||seenJournal[l.JournalCycle]{return "",fmt.Errorf("registry occurrence identity")}
  // A partial settlement may reduce but never increase the opening amount.
  original,err:=nativeCustodyClaimAmount(l.Claim);if err!=nil{return "",err}
  current,err:=nativeCustodyClaimAmount(c);if err!=nil||current.Cmp(original)>0{return "",fmt.Errorf("registry claim amount")}
  seenKeeper[l.KeeperCycle]=true;seenJournal[l.JournalCycle]=true
 }
 raw,err:=json.Marshal(r);if err!=nil{return "",err}
 sum:=sha256.Sum256(append([]byte("inpinity.native-economic-registry.review.v1\x00"),raw...))
 return hex.EncodeToString(sum[:]),nil
}

func VerifyNativeEconomicRegistry(r NativeEconomicRegistryReview,p NativeCheckpointReview,checkpointPin,registryPin string,keeper,journal map[string]string)error{
 got,err:=NativeEconomicRegistryPin(r,p,checkpointPin,keeper,journal)
 if err!=nil{return err}
 if !validCheckpointHash(registryPin)||got!=registryPin{return fmt.Errorf("registry pin mismatch")}
 return nil
}

// Reuse the protected immutable file primitives of the invariant journal.
// The independently retained registry pin is never read from this file.
func SaveNativeEconomicRegistry(path string,r NativeEconomicRegistryReview,p NativeCheckpointReview,checkpointPin,registryPin string,keeper,journal map[string]string)error{
 if err:=VerifyNativeEconomicRegistry(r,p,checkpointPin,registryPin,keeper,journal);err!=nil{return err}
 raw,err:=json.Marshal(r);if err!=nil{return err}
 return persistNativeReviewBytes(path,raw)
}

func OpenNativeEconomicRegistry(path string,p NativeCheckpointReview,checkpointPin,registryPin string,keeper,journal map[string]string)(NativeEconomicRegistryReview,error){
 var empty NativeEconomicRegistryReview
 raw,err:=readNativeReviewBytes(path);if err!=nil{return empty,err}
 var r NativeEconomicRegistryReview
 if err=json.Unmarshal(raw,&r);err!=nil{return empty,err}
 canonical,err:=json.Marshal(r);if err!=nil||!bytes.Equal(raw,canonical){return empty,fmt.Errorf("noncanonical registry")}
 if err=VerifyNativeEconomicRegistry(r,p,checkpointPin,registryPin,keeper,journal);err!=nil{return empty,err}
 return r,nil
}

// A no-economic-change same-height migration must retain every link,
// even when independently approved app/capability commitments change.
func ReviewNativeEconomicRegistryUpgrade(before,after NativeEconomicRegistryReview,source,successor NativeCheckpointReview,expected NativeUpgradeExpectation,sourceCapabilities,successorCapabilities,sourceRegistryPin,successorRegistryPin string,keeper,journal map[string]string)error{
 if err:=ReviewNativeUpgrade(source,successor,expected,sourceCapabilities,successorCapabilities);err!=nil{return err}
 if err:=VerifyNativeEconomicRegistry(before,source,expected.SourcePin,sourceRegistryPin,keeper,journal);err!=nil{return err}
 if err:=VerifyNativeEconomicRegistry(after,successor,expected.SuccessorPin,successorRegistryPin,keeper,journal);err!=nil{return err}
 for id,l:=range before.Links{if after.Links[id]!=l{return fmt.Errorf("registry migration changed opening link")}}
 return nil
}
