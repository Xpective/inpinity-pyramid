// Package keypolicy is an offline P-256 signature study, not SDK multisig.
package keypolicy

import (
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "regexp"
)

const Schema = "inpinity.key-policy.study.v1"
const Root = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
const Delay int64 = 48*3600
var idPattern=regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$")
var roles=map[string]bool{"treasury":true,"consensus":true,"p2p":true,"operator":true,"deployment":true,"witness":true}

type Key struct { ID,Role,PublicKey string }
type Epoch struct {
 Schema,Network,GenesisRoot,Fingerprint,Previous string
 Version uint64
 From,Until int64
 Keys []Key
}
type Intent struct {
 RegistryHead,Network,GenesisRoot,Fingerprint,Asset,Recipient,Purpose,PolicyHash string
 Nonce,Units uint64
 Proposed,NotBefore,Expires int64
}
type Approval struct { ID,Signature string }
type Entry struct { Intent Intent; Approvals []Approval; ObservedAt int64 }
type Report struct {
 RegistryHead,JournalHead string
 Remaining uint64
 Accepted int
 ExecutionEnabled,HardwareAuthenticated,IdentityAuthenticated,TrustedClock bool
}
func hexBytes(s string,n int)([]byte,error){
 b,e:=hex.DecodeString(s);if e!=nil||len(b)!=n||hex.EncodeToString(b)!=s{return nil,fmt.Errorf("noncanonical hex")};return b,nil
}
func hashOK(s string)bool{_,e:=hexBytes(s,32);return e==nil}
func hash(domain string,v any)[32]byte{
 b,e:=json.Marshal(v);if e!=nil{panic(e)}
 return sha256.Sum256(append([]byte(Schema+"."+domain+"\x00"),b...))
}
func digest(domain string,v any)string{h:=hash(domain,v);return hex.EncodeToString(h[:])}
func EpochHash(e Epoch)string{return digest("epoch",e)}
func SigningDigest(i Intent)[32]byte{return hash("intent",i)}
// One synthetic treasury budget per network/fingerprint/asset. Distinct live
// vaults and accounting periods would need their own authenticated identities.
func PolicyHash(e Epoch,asset string,budget,limit uint64)string{
 return digest("budget",struct{Network,Root,Fingerprint,Asset string;Budget,Limit uint64}{e.Network,e.GenesisRoot,e.Fingerprint,asset,budget,limit})
}
func public(s string)(*ecdsa.PublicKey,error){
 b,e:=hexBytes(s,33);if e!=nil{return nil,e}
 x,y:=elliptic.UnmarshalCompressed(elliptic.P256(),b)
 if x==nil||y==nil{return nil,fmt.Errorf("invalid public key")}
 return &ecdsa.PublicKey{Curve:elliptic.P256(),X:x,Y:y},nil
}

// Validate checks a public-only, externally pinned registry history.
// A removed key cannot reappear, and a public key cannot change ID or role.
func Validate(history []Epoch,pin string)error{
 if len(history)==0||len(history)>128||!hashOK(pin){return fmt.Errorf("registry bound or pin")}
 prior:="";known:=map[string]Key{};retired:=map[string]bool{};lastActive:=map[string]bool{}
 for n,e:=range history{
  if e.Schema!=Schema||e.GenesisRoot!=Root||!idPattern.MatchString(e.Network)||!hashOK(e.Fingerprint)||
   e.Version!=uint64(n+1)||e.Previous!=prior||e.From<=0||e.Until<=e.From||len(e.Keys)<3||len(e.Keys)>64{return fmt.Errorf("invalid epoch")}
  if n>0 {p:=history[n-1];if p.Until!=e.From||p.Network!=e.Network||p.Fingerprint!=e.Fingerprint{return fmt.Errorf("epoch discontinuity")}}
  ids:="";active:=map[string]bool{};treasury:=0
  for _,k:=range e.Keys{
   if !idPattern.MatchString(k.ID)||k.ID<=ids||!roles[k.Role]||active[k.PublicKey]||retired[k.PublicKey]{return fmt.Errorf("duplicate, invalid or retired key")}
   if _,err:=public(k.PublicKey);err!=nil{return err}
   if old,ok:=known[k.PublicKey];ok&&old!=k{return fmt.Errorf("key role reassignment")}
   known[k.PublicKey]=k;active[k.PublicKey]=true;ids=k.ID
   if k.Role=="treasury"{treasury++}
  }
  if treasury!=3{return fmt.Errorf("exactly three treasury keys required")}
  for k:=range lastActive{if !active[k]{retired[k]=true}}
  lastActive=active;prior=EpochHash(e)
 }
 if prior!=pin{return fmt.Errorf("registry pin mismatch")};return nil
}

// Replay evaluates synthetic funded intents. The supplied time and starting
// budget are assertions. No reservation or transaction is performed.
func Replay(history []Epoch,pin,asset string,budget,perIntent uint64,entries []Entry)(Report,error){
 if err:=Validate(history,pin);err!=nil{return Report{},err}
 if !idPattern.MatchString(asset)||budget==0||perIntent==0||len(entries)>10000{return Report{},fmt.Errorf("invalid budget or journal")}
 out:=Report{RegistryHead:pin,Remaining:budget,JournalHead:digest("start",struct{Pin,Asset string;Budget,Limit uint64}{pin,asset,budget,perIntent})}
 var last int64
 for n,e:=range entries{
  i:=e.Intent
  // Use one epoch for proposal and evaluation; rotation invalidates pending intents.
  var epoch *Epoch
  for j:=range history{h:=&history[j];if e.ObservedAt>=h.From&&e.ObservedAt<h.Until{epoch=h;break}}
  if epoch==nil||i.RegistryHead!=EpochHash(*epoch)||i.Network!=epoch.Network||i.GenesisRoot!=Root||i.Fingerprint!=epoch.Fingerprint||
   i.Asset!=asset||i.PolicyHash!=PolicyHash(*epoch,asset,budget,perIntent)||!idPattern.MatchString(i.Recipient)||i.Purpose!="approved_treasury_review"||
   i.Nonce!=uint64(n+1)||i.Units==0||i.Units>perIntent||i.Units>out.Remaining||
   i.Proposed<epoch.From||i.NotBefore<i.Proposed||i.NotBefore-i.Proposed<Delay||
   i.Expires<=i.NotBefore||i.Expires>epoch.Until||e.ObservedAt<i.NotBefore||e.ObservedAt>=i.Expires||e.ObservedAt<last||
   len(e.Approvals)<2||len(e.Approvals)>3{return Report{},fmt.Errorf("invalid intent, budget or time")}
  seen:="";h:=SigningDigest(i)
  for _,a:=range e.Approvals{
   if a.ID<=seen{return Report{},fmt.Errorf("duplicate or unordered approval")};seen=a.ID
   var key *ecdsa.PublicKey
   for _,k:=range epoch.Keys{if k.ID==a.ID&&k.Role=="treasury"{key,_=public(k.PublicKey);break}}
   sig,err:=hex.DecodeString(a.Signature)
   if key==nil||err!=nil||len(sig)>72||hex.EncodeToString(sig)!=a.Signature||!ecdsa.VerifyASN1(key,h[:],sig){return Report{},fmt.Errorf("invalid approval")}
  }
  out.Remaining-=i.Units;out.Accepted++;last=e.ObservedAt
  out.JournalHead=digest("entry",struct{Previous string;Entry Entry}{out.JournalHead,e})
 }
 return out,nil
}
