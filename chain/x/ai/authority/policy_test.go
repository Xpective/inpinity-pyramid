package authority

import (
 "strings"
 "testing"
)

func identity() Identity {return Identity{"inpinity-test",strings.Repeat("a",64),strings.Repeat("b",64)}}
func operator() string{return strings.Repeat("c",40)}
func requireError(t *testing.T,got,want error){t.Helper();if got!=want{t.Fatalf("error %v want %v",got,want)}}
func TestStablePrincipalRotationPauseAndRevision(t *testing.T){
 i:=identity()
 s,err:=Initial(i,1);requireError(t,err,nil)
 r:=Request{i,i.Principal,Private,100,101,1}
 _,err=Evaluate(s,r);requireError(t,err,ErrPaused)
 g:=Grant{operator(),Both,100,101,188}
 s,err=Apply(s,i,i.Principal,100,Update{1,false,g});requireError(t,err,nil)
 r.Signer=operator();r.ExpectedRevision=2
 d,err:=Evaluate(s,r);requireError(t,err,nil)
 if !d.Delegated || d.Principal!=i.Principal || d.Operator!=operator(){t.Fatal(d)}
 _,err=Apply(s,i,operator(),101,Update{2,true,Grant{}});requireError(t,err,ErrUnauthorized)
 unchanged,err:=Apply(s,i,i.Principal,99,Update{2,true,Grant{}});requireError(t,err,ErrInvalid)
 if unchanged!=s{t.Fatal("failed update changed state")}
 old:=s
 replacement:=strings.Repeat("d",40)
 s,err=Apply(s,i,i.Principal,110,Update{2,false,Grant{replacement,Private,100,110,188}})
 requireError(t,err,nil)
 r.Height=111
 _,err=Evaluate(s,r);requireError(t,err,ErrConflict)
 r.ExpectedRevision=3
 _,err=Evaluate(s,r);requireError(t,err,ErrScope)
 r.Signer=replacement
 d,err=Evaluate(s,r);requireError(t,err,nil)
 if d.Principal!=old.Identity.Principal{t.Fatal("principal changed")}
 r.Scope=Public;_,err=Evaluate(s,r);requireError(t,err,ErrScope)
 s,err=Apply(s,i,i.Principal,112,Update{3,true,Grant{}});requireError(t,err,nil)
 r.Scope=Private;r.Height=112;r.ExpectedRevision=4
 _,err=Evaluate(s,r);requireError(t,err,ErrPaused)
 r.Signer=i.Principal;_,err=Evaluate(s,r);requireError(t,err,ErrPaused)
 s,err=Apply(s,i,i.Principal,112,Update{4,false,Grant{}});requireError(t,err,nil)
 r.Signer=replacement;r.ExpectedRevision=5;_,err=Evaluate(s,r);requireError(t,err,ErrScope)
 r.Signer=i.Principal;d,err=Evaluate(s,r);requireError(t,err,nil)
 if d.Delegated || d.Principal!=i.Principal{t.Fatal(d)}
}
func TestWindowNetworkAndScopeBoundaries(t *testing.T){
 i:=identity();s,_:=Initial(i,1)
 for _,g:=range []Grant{
  {operator(),Both,100,100,188},{operator(),Both,100,101,201},
  {operator(),4,100,101,188},{i.Principal,Private,100,101,188},
  {operator(),Private,101,102,188},{operator(),Both,MaxHeight,MaxHeight,MaxHeight},
 }{
  got,err:=Apply(s,i,i.Principal,100,Update{1,false,g});requireError(t,err,ErrInvalid)
  if got!=s{t.Fatal("invalid grant mutated state")}
 }
 s,err:=Apply(s,i,i.Principal,100,Update{1,false,Grant{operator(),Both,100,101,200}})
 requireError(t,err,nil)
 for _,h:=range []uint64{101,200}{
  _,err=Evaluate(s,Request{i,operator(),Public,100,h,2});requireError(t,err,nil)
 }
 _,err=Evaluate(s,Request{i,operator(),Private,100,201,2});requireError(t,err,ErrScope)
 _,err=Evaluate(s,Request{i,operator(),Private,200,201,2});requireError(t,err,ErrScope)
 _,err=Evaluate(s,Request{i,operator(),Both,100,101,2});requireError(t,err,ErrInvalid)
 j:=i;j.ChainID="other"
 _,err=Evaluate(s,Request{j,operator(),Private,100,101,2});requireError(t,err,ErrUnauthorized)
 j=i;j.GenesisRoot=strings.Repeat("d",64)
 _,err=Apply(s,j,i.Principal,101,Update{2,true,Grant{}});requireError(t,err,ErrUnauthorized)
 _,err=Evaluate(s,Request{i,i.Principal,Public,100,500,2});requireError(t,err,nil)
 _,err=Evaluate(s,Request{i,i.Principal,Private,100,500,2});requireError(t,err,ErrScope)
 _,err=Apply(s,i,i.Principal,101,Update{2,true,s.Grant});requireError(t,err,ErrInvalid)
}
