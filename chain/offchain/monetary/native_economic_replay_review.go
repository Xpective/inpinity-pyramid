package monetary

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
)

// Bounded cumulative review of already authenticated economic identities.
// The caller supplies authoritative source evidence and retains the head
// independently. This is not a consensus spent-ID store or an unbounded
// historical index. At capacity the review fails closed, never prunes IDs.
const NativeEconomicReplayLimit=4096
type NativeEconomicReplayRecord struct{ Kind, ID, EvidencePin string }
type NativeEconomicReplayReview struct{
 Identity NativeCheckpointIdentity
 CheckpointPin, PreviousPin string
 Records []NativeEconomicReplayRecord
}
func replayRecordKey(r NativeEconomicReplayRecord)string{return r.Kind+"/"+r.ID}
func NativeEconomicReplayPin(r NativeEconomicReplayReview)(string,error){
 id:=r.Identity
 if id.ChainID==""||len(id.ChainID)>128||id.StateHeight<1||!validCheckpointHash(id.GenesisHash)||!validCheckpointHash(id.AppHash)||
 !validCheckpointHash(r.CheckpointPin)||(r.PreviousPin!=""&&!validCheckpointHash(r.PreviousPin))||len(r.Records)>NativeEconomicReplayLimit{return "",fmt.Errorf("economic replay scope")}
 last:=""
 for _,v:=range r.Records{
  switch v.Kind{case "burn","creator-funding","claim-keeper-close","claim-journal-close":default:return "",fmt.Errorf("economic replay kind")}
  key:=replayRecordKey(v)
  if !validCheckpointHash(v.ID)||!validCheckpointHash(v.EvidencePin)||key<=last{return "",fmt.Errorf("economic replay duplicate or ordering")}
  last=key
 }
 raw,err:=json.Marshal(r);if err!=nil{return "",err}
 sum:=sha256.Sum256(append([]byte("inpinity.native-economic-replay.review.v1\x00"),raw...))
 return hex.EncodeToString(sum[:]),nil
}

// Advance preserves the entire retained identity set across adjacent
// committed checkpoints. EvidencePin changes cannot make an old ID new.
// Kinds are distinct source namespaces; two claim keys are required for
// a verified closure via NativeClosedClaimReplayRecords.
func AdvanceNativeEconomicReplay(previous NativeEconomicReplayReview,previousPin string,before,after NativeCheckpointReview,beforePin,afterPin string,added []NativeEconomicReplayRecord)(NativeEconomicReplayReview,string,error){
 var empty NativeEconomicReplayReview
 if err:=VerifyNativeCheckpoint(before,before.BankIdentity,beforePin);err!=nil{return empty,"",err}
 if err:=VerifyNativeCheckpoint(after,after.BankIdentity,afterPin);err!=nil{return empty,"",err}
 a,b:=before.BankIdentity,after.BankIdentity
 got,err:=NativeEconomicReplayPin(previous)
 if err!=nil||got!=previousPin||previous.Identity!=a||previous.CheckpointPin!=beforePin||
 a.ChainID!=b.ChainID||a.GenesisHash!=b.GenesisHash||b.StateHeight<2||a.StateHeight!=b.StateHeight-1||a.AppHash==b.AppHash||len(added)>NativeEconomicReplayLimit-len(previous.Records){return empty,"",fmt.Errorf("economic replay continuity")}
 next:=NativeEconomicReplayReview{Identity:b,CheckpointPin:afterPin,PreviousPin:previousPin,Records:append(append([]NativeEconomicReplayRecord{},previous.Records...),added...)}
 sort.Slice(next.Records,func(i,j int)bool{return replayRecordKey(next.Records[i])<replayRecordKey(next.Records[j])})
 pin,err:=NativeEconomicReplayPin(next);if err!=nil{return empty,"",err}
 return next,pin,nil
}
func NativeClosedClaimReplayRecords(r NativeClosedClaimReview,pin string)([]NativeEconomicReplayRecord,error){
 got,err:=NativeClosedClaimPin(r)
 if err!=nil||got!=pin{return nil,fmt.Errorf("closure evidence pin")}
 return []NativeEconomicReplayRecord{{"claim-keeper-close",r.Opening.KeeperCycle,pin},{"claim-journal-close",r.Opening.JournalCycle,pin}},nil
}
func SaveNativeEconomicReplay(path string,r NativeEconomicReplayReview,pin string)error{
 got,err:=NativeEconomicReplayPin(r);if err!=nil{return err};if got!=pin{return fmt.Errorf("economic replay pin")}
 raw,err:=json.Marshal(r);if err!=nil{return err};return persistNativeReviewBytes(path,raw)
}
func OpenNativeEconomicReplay(path,pin string)(NativeEconomicReplayReview,error){
 var empty NativeEconomicReplayReview
 raw,err:=readNativeReviewBytes(path);if err!=nil{return empty,err}
 var r NativeEconomicReplayReview
 if err=json.Unmarshal(raw,&r);err!=nil{return empty,err}
 canonical,err:=json.Marshal(r);if err!=nil||!bytes.Equal(raw,canonical){return empty,fmt.Errorf("noncanonical economic replay")}
 got,err:=NativeEconomicReplayPin(r);if err!=nil||got!=pin{return empty,fmt.Errorf("economic replay pin")}
 return r,nil
}

// Preserve the exact replay roster through the existing pinned,
// no-economic-change migration review. No historical reset is allowed.
func MigrateNativeEconomicReplay(previous NativeEconomicReplayReview,previousPin string,before,after NativeCheckpointReview,expected NativeUpgradeExpectation,sourceCapabilities,successorCapabilities string)(NativeEconomicReplayReview,string,error){
 var empty NativeEconomicReplayReview
 if err:=ReviewNativeUpgrade(before,after,expected,sourceCapabilities,successorCapabilities);err!=nil{return empty,"",err}
 got,err:=NativeEconomicReplayPin(previous)
 if err!=nil||got!=previousPin||previous.Identity!=expected.Source||previous.CheckpointPin!=expected.SourcePin{return empty,"",fmt.Errorf("economic replay migration source")}
 next:=NativeEconomicReplayReview{Identity:expected.Successor,CheckpointPin:expected.SuccessorPin,PreviousPin:previousPin,Records:append([]NativeEconomicReplayRecord{},previous.Records...)}
 pin,err:=NativeEconomicReplayPin(next);if err!=nil{return empty,"",err}
 return next,pin,nil
}
