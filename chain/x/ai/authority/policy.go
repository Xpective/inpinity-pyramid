// Package authority models a proposed deterministic AI admission policy.
// It is not a message handler, signer authenticator, keeper or SDK authz grant.
// The regular application and existing historical record formats are unchanged.
package authority

import (
 "errors"
 "regexp"
)

const (
 Public uint8 = 1 << iota
 Private
 Both = Public | Private
 MaxLeaseBlocks uint64 = 100
 MaxHeight uint64 = 1<<63 - 1
)

var (
 ErrInvalid = errors.New("invalid AI authority policy")
 ErrUnauthorized = errors.New("unauthorized AI policy operation")
 ErrConflict = errors.New("AI policy revision conflict")
 ErrPaused = errors.New("AI admission paused")
 ErrScope = errors.New("AI delegation outside scope")
 chainPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`)
 hashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
 // Canonical raw SDK address bytes encoded as lowercase hex. The future
 // adapter must obtain these from authenticated SDK principals, not a string
 // supplied by the worker. 20-byte account and 32-byte module addresses.
 addressPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
)

type Identity struct {
 ChainID string
 GenesisRoot string
 Principal string
}

type Grant struct {
 Operator string
 Scope uint8
 Window uint64
 FromHeight uint64
 ThroughHeight uint64 // inclusive
}

type State struct {
 Identity Identity
 Revision uint64
 ChangedAt uint64
 Paused bool
 Grant Grant // zero means no delegation
}

type Update struct {
 ExpectedRevision uint64
 // Complete replacement, not an additive capability. Paused states must
 // clear the grant; unpausing cannot revive an earlier delegation.
 Paused bool
 Grant Grant
}

type Request struct {
 Identity Identity
 // Authenticated signer supplied by a future SDK adapter.
 Signer string
 Scope uint8
 Window uint64
 Height uint64
 ExpectedRevision uint64
}

type Decision struct {
 Principal string
 Operator string
 Revision uint64
 Delegated bool
 // No authentication or execution permission is conveyed by this model.
}

func validIdentity(i Identity) bool {
 return chainPattern.MatchString(i.ChainID) && hashPattern.MatchString(i.GenesisRoot) &&
  addressPattern.MatchString(i.Principal)
}

func validWindow(w uint64) bool { return w>0 && w%100==0 && w<=MaxHeight-100 }

func validGrant(i Identity,g Grant,changed uint64) bool {
 if g==(Grant{}) {return true}
 return addressPattern.MatchString(g.Operator) && g.Operator!=i.Principal &&
  g.Scope!=0 && g.Scope & ^Both==0 && validWindow(g.Window) &&
  g.FromHeight>=changed && g.FromHeight>g.Window &&
  g.ThroughHeight>=g.FromHeight && g.ThroughHeight<=g.Window+100 &&
  g.ThroughHeight-g.FromHeight<MaxLeaseBlocks
}

func (s State) Validate() error {
 if !validIdentity(s.Identity) || s.Revision==0 || s.ChangedAt==0 || s.ChangedAt>MaxHeight ||
  (s.Paused && s.Grant!=(Grant{})) || !validGrant(s.Identity,s.Grant,s.ChangedAt) {
  return ErrInvalid
 }
 return nil
}

// Initial policy is deliberately paused. An explicit governance transition
// is required even to enable direct checkpoint admission.
func Initial(i Identity,height uint64)(State,error){
 s:=State{Identity:i,Revision:1,ChangedAt:height,Paused:true}
 if err:=s.Validate();err!=nil{return State{},err}
 return s,nil
}

// Apply accepts the stable authenticated governance principal only. It never
// changes identity or historical checkpoint records. Updates at the same
// height are ordered by revision, not by wall-clock time.
func Apply(s State, identity Identity, signer string,height uint64,u Update)(State,error){
 if err:=s.Validate();err!=nil{return s,err}
 if identity!=s.Identity || signer!=s.Identity.Principal{return s,ErrUnauthorized}
 if u.ExpectedRevision!=s.Revision || s.Revision==^uint64(0){return s,ErrConflict}
 if height<s.ChangedAt || height>MaxHeight{return s,ErrInvalid}
 next:=State{Identity:s.Identity,Revision:s.Revision+1,ChangedAt:height,Paused:u.Paused,Grant:u.Grant}
 if err:=next.Validate();err!=nil{return s,err}
 return next,nil
}

// Evaluate is a proposed authorization decision only. A future adapter must
// atomically evaluate persisted policy and dispatch a narrowly typed message,
// with actual authentication, gas metering and keeper predecessor checks.
// The stable principal, not the delegate, remains the historical Authority.
func Evaluate(s State,r Request)(Decision,error){
 if err:=s.Validate();err!=nil{return Decision{},err}
 if r.Identity!=s.Identity || !addressPattern.MatchString(r.Signer){return Decision{},ErrUnauthorized}
 if r.ExpectedRevision!=s.Revision{return Decision{},ErrConflict}
 if r.Height<s.ChangedAt || r.Height>MaxHeight || !validWindow(r.Window) ||
  r.Height<=r.Window || (r.Scope!=Public && r.Scope!=Private){return Decision{},ErrInvalid}
 if s.Paused{return Decision{},ErrPaused}
 // Delegation deliberately shares the strict private cadence for both
 // namespaces. Existing direct public historical backfill semantics remain.
 if r.Signer==s.Identity.Principal{
  if r.Scope==Private && r.Height-r.Window>100{return Decision{},ErrScope}
  return Decision{Principal:s.Identity.Principal,Operator:r.Signer,Revision:s.Revision},nil
 }
 g:=s.Grant
 if g.Operator!=r.Signer || g.Scope&r.Scope==0 || r.Window!=g.Window ||
  r.Height<g.FromHeight || r.Height>g.ThroughHeight{return Decision{},ErrScope}
 return Decision{Principal:s.Identity.Principal,Operator:r.Signer,Revision:s.Revision,Delegated:true},nil
}
