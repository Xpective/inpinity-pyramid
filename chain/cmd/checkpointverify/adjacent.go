package main

// Adjacent header verification relative to an EXPLICIT trusted block hash.
// No skipping/bisection, no independent anchor acquisition, no state sync.
import(
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "time"

 "github.com/cometbft/cometbft/types"
)
type adjacentEntry struct{
 Commit json.RawMessage `json:"commit"`
 Validators []json.RawMessage `json:"validators"`
}
type adjacentEvidence struct{
 Network string `json:"network"`
 AsOf string `json:"as_of"`
 TrustingSeconds int64 `json:"trusting_seconds"`
 Entries []adjacentEntry `json:"entries"`
}
type adjacentResult struct{
 Network string `json:"network"`
 Anchor string `json:"anchor"`
 FirstHeight int64 `json:"first_height"`
 LastHeight int64 `json:"last_height"`
 LastBlock string `json:"last_block"`
 AppHashBeforeLast string `json:"app_hash_before_last"`
 LastValidatorHash string `json:"last_validator_hash"`
 Transitions int `json:"transitions"`
 ValidatorSetChanges int `json:"validator_set_changes"`
 VerifiedRelativeToAnchor bool `json:"verified_relative_to_anchor"`
 IndependentAnchorAuthenticated bool `json:"independent_anchor_authenticated"`
 StateSyncVerified bool `json:"state_sync_verified"`
}
func verifyAdjacent(e adjacentEvidence,anchor string)(adjacentResult,error){
 fail:=func(msg string)(adjacentResult,error){return adjacentResult{},fmt.Errorf("%s",msg)}
 raw,err:=hex.DecodeString(anchor)
 if err!=nil||len(raw)!=32||hx(raw)!=anchor||e.Network==""||len(e.Network)>128||
 len(e.Entries)<2||len(e.Entries)>129||e.TrustingSeconds<=0||e.TrustingSeconds>14*86400{return fail("invalid anchor, window or trusting period")}
 now,err:=time.Parse(time.RFC3339Nano,e.AsOf);if err!=nil{return fail("explicit verification time required")}
 var previous types.SignedHeader
 out:=adjacentResult{Network:e.Network,Anchor:anchor}
 for i,entry:=range e.Entries{
  h,_,_,err:=verifySigned(e.Network,entry.Commit,entry.Validators)
  if err!=nil{return fail(err.Error())}
  if h.Height<=0||len(h.Hash())!=32||len(h.AppHash)!=32||h.Time.After(now.Add(5*time.Second)){return fail("invalid height, hash or future header")}
  if i==0{
   if !bytes.Equal(h.Hash(),raw)||!now.Before(h.Time.Add(time.Duration(e.TrustingSeconds)*time.Second)){return fail("anchor mismatch or expired trust")}
   out.FirstHeight=h.Height
  }else{
   if previous.Height==int64(1<<63-1)||h.Height!=previous.Height+1||
   !h.LastBlockID.Equals(previous.Commit.BlockID)||!bytes.Equal(h.LastCommitHash,previous.Commit.Hash())||
   !bytes.Equal(previous.NextValidatorsHash,h.ValidatorsHash)||!h.Time.After(previous.Time){return fail("adjacent linkage mismatch")}
   if !bytes.Equal(previous.ValidatorsHash,h.ValidatorsHash){out.ValidatorSetChanges++}
  }
  previous=h
 }
 out.LastHeight=previous.Height;out.LastBlock=hx(previous.Hash())
 out.AppHashBeforeLast=hx(previous.AppHash);out.LastValidatorHash=hx(previous.ValidatorsHash)
 out.Transitions=len(e.Entries)-1;out.VerifiedRelativeToAnchor=true
 return out,nil
}
func runAdjacent(in io.Reader,out io.Writer,anchor string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("evidence too large")}
 var e adjacentEvidence
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields()
 if err=decoder.Decode(&e);err!=nil{return err}
 var extra any
 if err=decoder.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 result,err:=verifyAdjacent(e,anchor);if err!=nil{return err}
 return json.NewEncoder(out).Encode(result)
}
