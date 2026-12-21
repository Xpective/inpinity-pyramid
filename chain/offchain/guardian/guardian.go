// Package guardian implements optional, offline checkpoint attestations.
// It has no SDK, keeper, RPC, transaction or state-transition dependency.
package guardian

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "regexp"
 "sort"
)

const Schema = "inpinity.guardian.study.v1"
const Root = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
const Year int64 = 365*86400
const Rotation int64 = 4*Year
const Qualification int64 = 5*Year
var identifier=regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,49}$")

type Member struct {
 ID string `json:"id"`
 Group uint8 `json:"group"`
 PublicKey string `json:"public_key"`
 CitizenSince int64 `json:"citizen_since"`
 NoSlashing bool `json:"no_slashing"`
 Evidence string `json:"qualification_evidence"`
}
type Registry struct {
 Schema string `json:"schema"`
 Network string `json:"network"`
 Root string `json:"genesis_root"`
 Fingerprint string `json:"fingerprint"`
 Epoch uint32 `json:"epoch"`
 From int64 `json:"from"`
 Until int64 `json:"until"`
 Previous string `json:"previous"`
 Members []Member `json:"members"`
}
type Target struct {
 Network string `json:"network"`
 Root string `json:"genesis_root"`
 Fingerprint string `json:"fingerprint"`
 Height uint64 `json:"height"`
 BlockTime int64 `json:"block_time"`
 Checkpoint string `json:"checkpoint_sha256"`
}
type Vote struct {
 ID string `json:"id"`
 Signature string `json:"signature"`
}
type Bundle struct {
 History []Registry `json:"history"`
 Target Target `json:"target"`
 Votes []Vote `json:"votes"`
}
type Report struct {
 Schema string `json:"schema"`
 Status string `json:"status"`
 RegistryHead string `json:"registry_head"`
 RegistryEpoch uint32 `json:"registry_epoch"`
 Checkpoint string `json:"checkpoint_sha256"`
 GroupVotes [3]int `json:"group_votes"`
 QualifiedGroups int `json:"qualified_groups"`
 ValidSignatures int `json:"valid_signatures"`
 Attested bool `json:"attested"`
 ChainFinalityProven bool `json:"chain_finality_proven"`
 QualificationAuthenticated bool `json:"qualification_authenticated"`
 ConsensusAuthority bool `json:"consensus_authority"`
}

func decode(s string,n int)([]byte,error){
 b,err:=hex.DecodeString(s)
 if err!=nil||len(b)!=n||hex.EncodeToString(b)!=s{return nil,fmt.Errorf("noncanonical hex")}
 return b,nil
}
func hashOK(s string)bool{_,err:=decode(s,32);return err==nil}
func encoded(domain string,v any)[]byte{
 raw,err:=json.Marshal(v)
 if err!=nil{panic(err)} // only fixed structs with primitive fields
 return append([]byte(domain+"\x00"),raw...)
}
func RegistryHash(r Registry)string{
 h:=sha256.Sum256(encoded(Schema+".registry",r))
 return hex.EncodeToString(h[:])
}

func ValidateHistory(history []Registry,expected string)error{
 if len(history)<1||len(history)>128||!hashOK(expected){return fmt.Errorf("invalid history or independent pin")}
 keys:=map[string]string{}
 previous:=""
 for i,r:=range history{
  if r.Schema!=Schema||!identifier.MatchString(r.Network)||r.Root!=Root||!hashOK(r.Fingerprint)||
    r.Epoch!=uint32(i+1)||r.Previous!=previous||r.From<Qualification||r.Until<r.From||
    r.Until-r.From!=Rotation||len(r.Members)!=12{return fmt.Errorf("invalid registry epoch")}
  if i>0{
   p:=history[i-1]
   if r.From!=p.Until||r.Network!=p.Network||r.Root!=p.Root||r.Fingerprint!=p.Fingerprint{return fmt.Errorf("rotation discontinuity")}
  }
  var counts [3]int
  last:=""
  used:=map[string]bool{}
  for _,m:=range r.Members{
   if !identifier.MatchString(m.ID)||m.ID<=last||m.Group>2||!hashOK(m.PublicKey)||m.PublicKey==fmt.Sprintf("%064x",0)||
    used[m.PublicKey]||m.CitizenSince<=0||m.CitizenSince>r.From-Qualification||!m.NoSlashing||!hashOK(m.Evidence){
    return fmt.Errorf("invalid or duplicate member/qualification")
   }
   if owner,ok:=keys[m.PublicKey];ok&&owner!=m.ID{return fmt.Errorf("historical key reassignment")}
   keys[m.PublicKey]=m.ID
   used[m.PublicKey]=true
   last=m.ID
   counts[m.Group]++
  }
  if counts!=[3]int{4,4,4}{return fmt.Errorf("invalid group sizes")}
  previous=RegistryHash(r)
 }
 if previous!=expected{return fmt.Errorf("registry history pin mismatch")}
 return nil
}

// The signed message binds the exact registry epoch and entire checkpoint target.
func Message(r Registry,t Target,id string)[]byte{
 return encoded(Schema+".attestation",struct{
  Registry string `json:"registry"`
  Target Target `json:"target"`
  ID string `json:"id"`
 }{RegistryHash(r),t,id})
}

func targetRegistry(history []Registry,t Target,expect string)(Registry,error){
 if !identifier.MatchString(t.Network)||t.Root!=Root||!hashOK(t.Fingerprint)||!hashOK(t.Checkpoint)||
  t.Checkpoint!=expect||t.Height==0||t.Height%1000!=0||t.Height>uint64(1<<63-1)||t.BlockTime<=0{
  return Registry{},fmt.Errorf("invalid checkpoint target")
 }
 for _,r:=range history{
  if t.BlockTime>=r.From&&t.BlockTime<r.Until{
   if t.Network!=r.Network||t.Root!=r.Root||t.Fingerprint!=r.Fingerprint{return Registry{},fmt.Errorf("target identity mismatch")}
   return r,nil
  }
 }
 return Registry{},fmt.Errorf("no registry valid at checkpoint time")
}

// Verify checks signatures, never chain finality or the truth of qualification
// assertions. Empty or insufficient votes are valid observations, not failures.
func Verify(b Bundle,head,checkpoint string)(Report,error){
 if err:=ValidateHistory(b.History,head);err!=nil{return Report{},err}
 r,err:=targetRegistry(b.History,b.Target,checkpoint)
 if err!=nil{return Report{},err}
 if len(b.Votes)>12{return Report{},fmt.Errorf("too many votes")}
 out:=Report{Schema:Schema,Status:"NO_QUORUM",RegistryHead:head,RegistryEpoch:r.Epoch,Checkpoint:checkpoint}
 members:=map[string]Member{}
 for _,m:=range r.Members{members[m.ID]=m}
 seen:=map[string]bool{}
 for _,v:=range b.Votes{
  m,ok:=members[v.ID]
  if !ok||seen[v.ID]{return Report{},fmt.Errorf("unknown or duplicate signer")}
  sig,err:=decode(v.Signature,ed25519.SignatureSize)
  if err!=nil{return Report{},err}
  pub,_:=decode(m.PublicKey,ed25519.PublicKeySize)
  if !ed25519.Verify(ed25519.PublicKey(pub),Message(r,b.Target,v.ID),sig){return Report{},fmt.Errorf("invalid guardian signature")}
  seen[v.ID]=true
  out.GroupVotes[m.Group]++
  out.ValidSignatures++
 }
 for _,n:=range out.GroupVotes{if n>=3{out.QualifiedGroups++}}
 out.Attested=out.QualifiedGroups>=2
 if out.Attested{out.Status="OPTIONAL_ATTESTATION"}
 return out,nil
}

// Conflicts identifies overlapping signers on distinct checkpoint candidates at
// one height. Different archive windows can produce different pins, so this
// is a review signal, not proof of consensus equivocation or misconduct.
func Conflicts(a,b Bundle,head string)([]string,error){
 ra,err:=Verify(a,head,a.Target.Checkpoint);if err!=nil{return nil,err}
 rb,err:=Verify(b,head,b.Target.Checkpoint);if err!=nil{return nil,err}
 if a.Target.Network!=b.Target.Network||a.Target.Fingerprint!=b.Target.Fingerprint||
  a.Target.Height!=b.Target.Height||a.Target.BlockTime!=b.Target.BlockTime||ra.RegistryEpoch!=rb.RegistryEpoch{
  return nil,fmt.Errorf("incomparable targets")
 }
 out:=[]string{}
 if a.Target.Checkpoint==b.Target.Checkpoint{return out,nil}
 seen:=map[string]bool{}
 for _,v:=range a.Votes{seen[v.ID]=true}
 for _,v:=range b.Votes{if seen[v.ID]{out=append(out,v.ID)}}
 sort.Strings(out)
 return out,nil
}
