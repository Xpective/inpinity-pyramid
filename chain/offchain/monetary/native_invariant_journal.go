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
 SupplyChange *NativeSupplyChange `json:",omitempty"`
}
type NativeInvariantJournal struct {
 Initial NativeCheckpointReview
 Entries []NativeInvariantEntry
}

// Entries bind the ordered expected moves and exact touched observations.
// The caller retains the initial checkpoint pin and final head separately.
func NativeInvariantEntryPin(e NativeInvariantEntry)(string,error){
 if e.Sequence==0||!validCheckpointHash(e.Previous)||len(e.Transfers)>4096||len(e.Observed)>8192{return "",fmt.Errorf("invariant entry scope")}
 if _,err:=evmNativeInt(e.Supply);err!=nil{return "",err}
 if e.Claim==nil&&e.SupplyChange==nil&&len(e.Transfers)==0{return "",fmt.Errorf("empty invariant entry")}
 if e.SupplyChange!=nil{
  if e.Claim!=nil||len(e.Transfers)!=0||len(e.Observed)!=1{return "",fmt.Errorf("supply entry scope")}
  if err:=validateNativeSupplyChange(*e.SupplyChange);err!=nil{return "",err}
  if _,ok:=e.Observed[e.SupplyChange.Account];!ok{return "",fmt.Errorf("missing supply observation")}
 }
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
func ReplayNativeInvariantJournal(j NativeInvariantJournal, identity NativeCheckpointIdentity, initialPin, head string) (*NativeCustodyReviewIndex, error) {
 x,_,err:=replayNativeInvariantJournal(j,identity,initialPin,head,nil,false)
 return x,err
}

// ReplayNativeInvariantJournalWithCycles carries externally authenticated
// active occurrence IDs through a segment. The input must match the initial
// claim roster exactly. The caller retains the seed independently of the
// archive; this function does not authenticate historical keeper provenance.
// Newly funded cycles still use the existing journal-derived occurrence ID.
// The returned map contains only active cycles, with no alias to the seed.
func ReplayNativeInvariantJournalWithCycles(j NativeInvariantJournal, identity NativeCheckpointIdentity, initialPin, head string, seed map[string]string) (*NativeCustodyReviewIndex, map[string]string, error) {
 return replayNativeInvariantJournal(j,identity,initialPin,head,seed,true)
}

func replayNativeInvariantJournal(j NativeInvariantJournal,identity NativeCheckpointIdentity,initialPin,head string,seed map[string]string,carry bool)(*NativeCustodyReviewIndex,map[string]string,error){
 if len(j.Entries)>NativeInvariantJournalLimit||!validCheckpointHash(head){return nil,nil,fmt.Errorf("invariant journal scope")}
 if err:=VerifyNativeCheckpoint(j.Initial,identity,initialPin);err!=nil{return nil,nil,err}
 x,err:=NewNativeCustodyReviewIndex(j.Initial.State.Bank,j.Initial.State.Claims);if err!=nil{return nil,nil,err}
 if carry&&len(seed)!=len(j.Initial.State.Claims){return nil,nil,fmt.Errorf("initial claim cycle roster")}
 cycles:=make(map[string]string,len(j.Initial.State.Claims))
 used:=make(map[string]bool,len(j.Initial.State.Claims))
 for _,claim:=range j.Initial.State.Claims{
  cycle:=seed[claim.ID]
  if !carry{
   cycle,err=NativeClaimCycleID(initialPin,0,claim);if err!=nil{return nil,nil,err}
  }
  if !validCheckpointHash(cycle)||used[cycle]{return nil,nil,fmt.Errorf("initial claim cycle identity")}
  cycles[claim.ID]=cycle
  used[cycle]=true
 }
 prev:=initialPin
 supplySources:=map[string]bool{}
 for i,e:=range j.Entries{
  if e.Sequence!=uint64(i+1)||e.Previous!=prev{return nil,nil,fmt.Errorf("invariant journal order")}
  pin,err:=NativeInvariantEntryPin(e);if err!=nil{return nil,nil,err}
  if e.Claim!=nil&&(e.Claim.Kind=="fund"||e.Claim.Kind=="reserve"){
   if used[e.Claim.Cycle]{return nil,nil,fmt.Errorf("reused claim cycle")}
   used[e.Claim.Cycle]=true
  }
  if e.SupplyChange!=nil{
   if supplySources[e.SupplyChange.SourcePin]{return nil,nil,fmt.Errorf("duplicate supply evidence")}
   supplySources[e.SupplyChange.SourcePin]=true
   if err=x.ApplySupplyChange(e.Supply,*e.SupplyChange,e.Observed);err!=nil{return nil,nil,err}
  }else if err=applyNativeInvariantEntry(x,cycles,e);err!=nil{return nil,nil,err}
  prev=pin
 }
 if prev!=head{return nil,nil,fmt.Errorf("invariant journal head mismatch")}
 return x,cycles,nil
}
