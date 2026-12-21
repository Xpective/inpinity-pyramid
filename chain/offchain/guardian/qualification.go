package guardian

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

// QualificationInput is complete *fixture* history, not authenticated chain state.
// Slash coverage is explicitly bounded; silence is not proof of no slashing.
type QualificationInput struct {
 MemberID, PublicKey, Network, Fingerprint string
 At, SlashCoverageFrom, SlashCoverageUntil int64
 Lock lock.History
 SlashTimes []int64
 Passport *policy.PassportContext
 PassportEvents []policy.PassportEvent
}
type QualificationReport struct {
 MemberID, Owner, Evidence, PassportStatus string
 CitizenSince int64
 Eligible, NoSlashing, QualificationAuthenticated, AppointmentAuthorized bool
 PassportScore *uint8
}

func AssessQualification(q QualificationInput)(QualificationReport,error){
 if !identifier.MatchString(q.MemberID)||!hashOK(q.PublicKey)||q.PublicKey==fmt.Sprintf("%064x",0)||
  !identifier.MatchString(q.Network)||!hashOK(q.Fingerprint)||q.At<=Qualification||
  q.SlashCoverageFrom<=0||q.SlashCoverageUntil<q.SlashCoverageFrom||q.SlashCoverageUntil>q.At||
  len(q.Lock.Events)>10000||len(q.SlashTimes)>10000{return QualificationReport{},fmt.Errorf("invalid qualification context")}
 b,err:=lock.Replay(q.Lock,q.At);if err!=nil{return QualificationReport{},err}
 r:=QualificationReport{MemberID:q.MemberID,Owner:q.Lock.Owner,CitizenSince:b.Since,PassportStatus:"NOT_SUPPLIED"}
 complete:=b.Since>0&&q.SlashCoverageFrom<=b.Since&&q.SlashCoverageUntil==q.At
 noSlash:=complete
 var previous int64
 for _,at:=range q.SlashTimes{
  if at<q.SlashCoverageFrom||at>q.SlashCoverageUntil||at<=previous{return QualificationReport{},fmt.Errorf("invalid slash history")}
  previous=at;noSlash=false
 }
 r.NoSlashing=noSlash
 r.Eligible=b.Eligible&&q.At-b.Since>=Qualification&&noSlash
 if q.Passport!=nil{
  if q.Passport.Owner!=q.Lock.Owner||q.Passport.Now!=q.At{return QualificationReport{},fmt.Errorf("passport identity/time mismatch")}
  p,e:=policy.ReplayPassport(*q.Passport,q.PassportEvents);if e!=nil{return QualificationReport{},e}
  r.PassportStatus=p.Status
  if p.HasScore{score:=p.Score;r.PassportScore=&score}
 }else if len(q.PassportEvents)>0{return QualificationReport{},fmt.Errorf("missing passport context")}
 h:=sha256.Sum256(encoded(Schema+".qualification",q));r.Evidence=hex.EncodeToString(h[:])
 return r,nil
}

// CheckQualification compares separately replayed fixture evidence against a
// pinned registry entry. Never appoints anyone or modifies the registry.
func CheckQualification(r Registry, q QualificationInput) (QualificationReport,error){
 if q.At!=r.From||q.Network!=r.Network||q.Fingerprint!=r.Fingerprint{return QualificationReport{},fmt.Errorf("registry context mismatch")}
 out,err:=AssessQualification(q);if err!=nil{return out,err}
 for _,m:=range r.Members{
  if m.ID==q.MemberID{
   if !out.Eligible||m.PublicKey!=q.PublicKey||m.CitizenSince!=out.CitizenSince||!m.NoSlashing||m.Evidence!=out.Evidence{return QualificationReport{},fmt.Errorf("qualification evidence mismatch")}
   return out,nil
  }
 }
 return QualificationReport{},fmt.Errorf("member absent")
}
