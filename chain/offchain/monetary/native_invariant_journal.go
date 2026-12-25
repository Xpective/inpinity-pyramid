package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

const NativeInvariantJournalLimit=256
const NativeInvariantJournalBytes=64*1024*1024

type NativeInvariantEntry struct {
 Sequence uint64
 Previous string
 Supply string
 Transfers []EVMNativeTransfer
 Observed map[string]string
 Claim *NativeInvariantClaimChange `json:",omitempty"`
}
type NativeInvariantJournal struct {
 Initial NativeCheckpointReview
 Entries []NativeInvariantEntry
}

// Entries bind the ordered expected moves and exact touched observations.
// The caller retains the initial checkpoint pin and final head separately.
func NativeInvariantEntryPin(e NativeInvariantEntry)(string,error){
 if e.Sequence==0||!validCheckpointHash(e.Previous)||len(e.Transfers)==0||len(e.Transfers)>4096||len(e.Observed)>8192{return "",fmt.Errorf("invariant entry scope")}
 if _,err:=evmNativeInt(e.Supply);err!=nil{return "",err}
 if err:=validateNativeInvariantClaim(e);err!=nil{return "",err}
 for _,t:=range e.Transfers{if !evmNativeAddress.MatchString(t.From)||!evmNativeAddress.MatchString(t.To){return "",fmt.Errorf("invariant transfer address")};if _,err:=evmNativeInt(t.Amount);err!=nil{return "",err}}
 for a,v:=range e.Observed{if !evmNativeAddress.MatchString(a){return "",fmt.Errorf("invariant observation address")};if _,err:=evmNativeInt(v);err!=nil{return "",err}}
 raw,err:=json.Marshal(e);if err!=nil{return "",err}
 sum:=sha256.Sum256(append([]byte("inpinity.native-invariant.entry.v1\x00"),raw...))
 return hex.EncodeToString(sum[:]),nil
}

// Replay reconstructs an index from a bounded segment. A hash chain is
// not an authenticated chain checkpoint or proof of complete writes.
// The caller must independently retain both pins and reconcile final state.
func ReplayNativeInvariantJournal(j NativeInvariantJournal,identity NativeCheckpointIdentity,initialPin,head string)(*NativeCustodyReviewIndex,error){
 if len(j.Entries)>NativeInvariantJournalLimit||!validCheckpointHash(head){return nil,fmt.Errorf("invariant journal scope")}
 if err:=VerifyNativeCheckpoint(j.Initial,identity,initialPin);err!=nil{return nil,err}
 x,err:=NewNativeCustodyReviewIndex(j.Initial.State.Bank,j.Initial.State.Claims);if err!=nil{return nil,err}
 cycles:=make(map[string]string,len(j.Initial.State.Claims))
 for _,claim:=range j.Initial.State.Claims{
  cycle,err:=NativeClaimCycleID(initialPin,0,claim);if err!=nil{return nil,err}
  cycles[claim.ID]=cycle
 }
 prev:=initialPin
 for i,e:=range j.Entries{
  if e.Sequence!=uint64(i+1)||e.Previous!=prev{return nil,fmt.Errorf("invariant journal order")}
  pin,err:=NativeInvariantEntryPin(e);if err!=nil{return nil,err}
  if err=applyNativeInvariantEntry(x,cycles,e);err!=nil{return nil,err}
  prev=pin
 }
 if prev!=head{return nil,fmt.Errorf("invariant journal head mismatch")}
 return x,nil
}
