package rangestore

import(
 "encoding/json"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

type ReviewAdmission struct {
 Height int64
 Authority ReviewAuthority
 AuthorityPin string
 Certificate ReviewCertificate
}
func reviewKey(pin string)[]byte{return []byte("review-admission/v1/"+pin)}

// Atomically commit the existing complete-row store and its certificate.
// This is an additional review entry point, not a change to legacy Append.
// It does not activate a reward, new slot rule, or public authority.
func(k Keeper) AppendReviewed(ctx sdk.Context,authority ReviewAuthority,expectedPin string,cert ReviewCertificate,s Segment)error{
 if ctx.ChainID()!=k.chain||authority.Chain!=k.chain{return fmt.Errorf("range review chain")}
 if err:=VerifyReviewCertificate(authority,expectedPin,cert,ctx.BlockHeight());err!=nil{return err}
 a:=cert.Approval
 if a.ManifestPin!=s.Pin||a.PriorHead!=s.Manifest.Previous||a.First!=s.Manifest.First||a.Last!=s.Manifest.Last{
  return fmt.Errorf("range certificate content mismatch")
 }
 cache,write:=ctx.CacheContext()
 if cache.KVStore(k.key).Has(reviewKey(s.Pin)){return fmt.Errorf("range review replay")}
 if err:=k.Append(cache,a.PriorHead,a.ManifestPin,s);err!=nil{return err}
 raw,err:=json.Marshal(ReviewAdmission{ctx.BlockHeight(),authority,expectedPin,cert});if err!=nil{return err}
 if len(raw)>16384{return fmt.Errorf("range certificate budget")}
 cache.KVStore(k.key).Set(reviewKey(s.Pin),raw);write()
 return nil
}
func(k Keeper) ReadReviewAdmission(ctx sdk.Context,manifestPin,authorityPin string)(ReviewAdmission,error){
 var out ReviewAdmission
 if ctx.ChainID()!=k.chain||!hashOK(manifestPin)||!hashOK(authorityPin){return out,fmt.Errorf("range review identity")}
 raw:=ctx.KVStore(k.key).Get(reviewKey(manifestPin))
 if len(raw)==0||len(raw)>16384{return out,fmt.Errorf("range admission unavailable")}
 if err:=json.Unmarshal(raw,&out);err!=nil{return out,err}
 if out.Height>ctx.BlockHeight()||out.AuthorityPin!=authorityPin||
  out.Authority.Chain!=k.chain||out.Certificate.Approval.ManifestPin!=manifestPin{
  return ReviewAdmission{},fmt.Errorf("range admission binding")
 }
 if err:=VerifyReviewCertificate(out.Authority,authorityPin,out.Certificate,out.Height);err!=nil{return ReviewAdmission{},err}
 return out,nil
}

// Candidate Model A (start height 2) is not a consensus decision.
// This read-only result distinguishes digit scoring and timely admission
// from economic entitlement, which is deliberately always disabled.
type ReviewRarity struct{
 Slot, CandidateHeight uint64
 Score uint32
 ManifestPin string
 AdmissionHeight int64
 Status string
 QualifiesByScore, EconomicRights, ProductionAuthorized bool
}
func(k Keeper) ReviewRarityAt(ctx sdk.Context,slot uint64,authorityPin string)(ReviewRarity,error){
 var out ReviewRarity
 if slot<=1000000||slot>=uint64(1<<63-1){return out,fmt.Errorf("extension slot required")}
 score,err:=k.Score(ctx,slot);if err!=nil{return out,err}
 // Use the committed row's manifest, not an arbitrary supplied pin.
 row,_:=geometry.FromGlobalIndex(slot-1)
 segment,err:=k.Row(ctx,row);if err!=nil{return out,err}
 a,err:=k.ReadReviewAdmission(ctx,segment.Pin,authorityPin);if err!=nil{return out,err}
 cert:=a.Certificate.Approval
 if cert.First!=segment.Manifest.First||cert.Last!=segment.Manifest.Last||cert.PriorHead!=segment.Manifest.Previous{return out,fmt.Errorf("admission segment mismatch")}
 target:=slot+1
 status:="candidate_height_reached_no_entitlement"
 if uint64(a.Height)>target{status="late_admission_no_entitlement"}else if ctx.BlockHeight()<int64(target){status="future_candidate_no_entitlement"}
 return ReviewRarity{Slot:slot,CandidateHeight:target,Score:score,ManifestPin:segment.Pin,AdmissionHeight:a.Height,
  Status:status,QualifiesByScore:score>190},nil
}
