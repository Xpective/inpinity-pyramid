package policy

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

const LifecycleVersion = "inpinity.tokenfactory-lifecycle.study.v1"

// LifecycleEvent is a synthetic authenticated-caller/bank observation candidate.
// Creator remains the immutable namespace owner, Admin is a separate role.
// No SDK writes, signature checks, or bank execution are performed.
type LifecycleEvent struct {
 ID, Kind, Actor, Units, BankBefore, Spendable, Target, Evidence string
}
type Lifecycle struct {
 Record Record
 Admin, PendingAdmin, Metadata, Head string
 Events int
 Supply string
}

func lifecycleHash(previous string, v any) string {
 raw,err:=json.Marshal(v);if err!=nil{panic(err)}
 h:=sha256.Sum256(append([]byte(LifecycleVersion+"\x00"+previous),raw...))
 return hex.EncodeToString(h[:])
}
func validDigest(s string)bool{
 b,e:=hex.DecodeString(s);return e==nil&&len(b)==32&&hex.EncodeToString(b)==s
}

// ReplayLifecycle starts at the original zero-supply charter. A caller must
// independently pin Head to detect removal or replacement of journal history.
func ReplayLifecycle(initial Record, events []LifecycleEvent)(Lifecycle,error){
 if _,_,_,_,err:=checked(initial,"0");err!=nil{return Lifecycle{},err}
 if initial.GrossMinted!="0"||initial.Burned!="0"||initial.MintClosed||len(events)>10000{return Lifecycle{},fmt.Errorf("invalid starting charter or event bound")}
 s:=Lifecycle{Record:initial,Admin:initial.Creator,Supply:"0",Head:lifecycleHash("",initial)}
 seen:=map[string]bool{}
 for _,e:=range events{
  if !validDigest(e.ID)||!validDigest(e.Evidence)||seen[e.ID]||!accountPattern.MatchString(e.Actor)||e.BankBefore!=s.Supply{return Lifecycle{},fmt.Errorf("invalid event, replay or bank snapshot")}
  if e.Kind!="mint"&&e.Kind!="burn"&&e.Units!=""||e.Kind!="burn"&&e.Spendable!=""{return Lifecycle{},fmt.Errorf("unexpected amount fields")}
  if e.Kind!="nominate"&&e.Kind!="metadata"&&e.Target!=""{return Lifecycle{},fmt.Errorf("unexpected target")}
  if e.Kind!="burn"&&e.Kind!="accept"&&e.Actor!=s.Admin{return Lifecycle{},fmt.Errorf("admin required")}
  switch e.Kind {
  case "mint":
   // Reuse immutable charter limits after separate current-admin check.
   p,err:=Mint(s.Record,s.Record.Creator,e.Units,s.Supply);if err!=nil{return Lifecycle{},err}
   s.Record,s.Supply=p.Next,p.ExpectedSupplyAfter
  case "burn":
   p,err:=Burn(s.Record,e.Actor,e.Units,s.Supply,e.Spendable);if err!=nil{return Lifecycle{},err}
   s.Record,s.Supply=p.Next,p.ExpectedSupplyAfter
  case "close":
   r,err:=CloseMint(s.Record,s.Record.Creator,s.Supply);if err!=nil{return Lifecycle{},err};s.Record=r
  case "nominate":
   if !accountPattern.MatchString(e.Target)||e.Target==s.Admin||s.PendingAdmin!=""{return Lifecycle{},fmt.Errorf("invalid nomination")};s.PendingAdmin=e.Target
  case "cancel":
   if s.PendingAdmin==""{return Lifecycle{},fmt.Errorf("no nomination")};s.PendingAdmin=""
  case "accept":
   if e.Actor!=s.PendingAdmin{return Lifecycle{},fmt.Errorf("nominee required")};s.Admin=e.Actor;s.PendingAdmin=""
  case "metadata":
   if !validDigest(e.Target)||e.Target==s.Metadata{return Lifecycle{},fmt.Errorf("invalid metadata revision")};s.Metadata=e.Target
  default:return Lifecycle{},fmt.Errorf("unknown event")
  }
  seen[e.ID]=true;s.Head=lifecycleHash(s.Head,e);s.Events++
 }
 return s,nil
}
