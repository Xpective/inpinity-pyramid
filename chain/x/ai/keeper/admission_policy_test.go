package keeper

import (
 "encoding/hex"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestPersistedAdmissionPolicyRotation(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("policy-test").WithBlockHeight(101)
 gov:=k.GetAuthority()
 a,b:=make([]byte,20),make([]byte,20);a[0]=1;b[0]=2
 _,err:=k.AdmissionPolicyHead(ctx);require.ErrorIs(t,err,types.ErrNotFound)
 require.NoError(t,k.rejectLegacyAdmission(ctx))
 _,err=k.initAdmissionPolicy(ctx,a);require.ErrorIs(t,err,authority.ErrUnauthorized)
 first,err:=k.initAdmissionPolicy(ctx,gov);require.NoError(t,err)
 require.True(t,first.State.Paused)
 require.ErrorIs(t,k.rejectLegacyAdmission(ctx),types.ErrUnauthorized)
 _,err=k.initAdmissionPolicy(ctx,gov);require.ErrorIs(t,err,types.ErrDuplicate)
 _,err=k.submitScopedPrivate(ctx,gov,100,1,"",strings.Repeat("a",64));require.ErrorIs(t,err,authority.ErrPaused)
 update:=authority.Update{ExpectedRevision:1,Grant:authority.Grant{
  Operator:hex.EncodeToString(a),Scope:authority.Both,Window:100,FromHeight:101,ThroughHeight:188}}
 _,err=k.updateAdmissionPolicy(ctx,a,update);require.ErrorIs(t,err,authority.ErrUnauthorized)
 second,err:=k.updateAdmissionPolicy(ctx,gov,update);require.NoError(t,err)
 require.Equal(t,first.SHA256,second.PreviousSHA256)
 _,err=k.updateAdmissionPolicy(ctx,gov,update);require.ErrorIs(t,err,authority.ErrConflict)
 _,err=k.submitScopedPrivate(ctx,a,100,1,"",strings.Repeat("a",64));require.ErrorIs(t,err,authority.ErrConflict)
 pri,err:=k.submitScopedPrivate(ctx,a,100,2,"",strings.Repeat("a",64));require.NoError(t,err)
 require.Equal(t,actor,pri.Authority)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 pub,err:=k.submitScopedPublic(ctx,a,100,2,"",pin,proof);require.NoError(t,err)
 require.Equal(t,actor,pub.Authority)
 original,err:=k.privateGenomes.Get(ctx,100);require.NoError(t,err)
 originalPub,err:=k.checkpoints.Get(ctx,100);require.NoError(t,err)
 ctx=ctx.WithBlockHeight(201)
 third,err:=k.updateAdmissionPolicy(ctx,gov,authority.Update{ExpectedRevision:2,Grant:authority.Grant{
  Operator:hex.EncodeToString(b),Scope:authority.Private,Window:200,FromHeight:201,ThroughHeight:288}})
 require.NoError(t,err);require.Equal(t,second.SHA256,third.PreviousSHA256)
 _,err=k.submitScopedPrivate(ctx,a,200,3,pri.RecordSHA256,strings.Repeat("b",64));require.ErrorIs(t,err,authority.ErrScope)
 _,err=k.submitScopedPublic(ctx,b,200,3,pub.RecordSHA256,pin,proof);require.ErrorIs(t,err,authority.ErrScope)
 _,err=k.submitScopedPrivate(ctx,b,200,3,"",strings.Repeat("b",64));require.ErrorIs(t,err,types.ErrVersionConflict)
 next,err:=k.submitScopedPrivate(ctx,b,200,3,pri.RecordSHA256,strings.Repeat("b",64));require.NoError(t,err)
 require.Equal(t,pri.Authority,next.Authority)
 fourth,err:=k.updateAdmissionPolicy(ctx.WithBlockHeight(202),gov,authority.Update{ExpectedRevision:3,Paused:true})
 require.NoError(t,err);require.Equal(t,third.SHA256,fourth.PreviousSHA256)
 _,err=k.decidePolicy(ctx.WithBlockHeight(202),gov,authority.Private,200,4);require.ErrorIs(t,err,authority.ErrPaused)
 got,err:=k.AdmissionPolicyHead(ctx.WithBlockHeight(202));require.NoError(t,err);require.Equal(t,fourth,got)
 old,err:=k.policyRevision(ctx,1);require.NoError(t,err);require.Equal(t,first,old)
 raw,err:=k.privateGenomes.Get(ctx,100);require.NoError(t,err);require.Equal(t,original,raw)
 raw,err=k.checkpoints.Get(ctx,100);require.NoError(t,err);require.Equal(t,originalPub,raw)
 // Every complete existing export uses exportLegacyKnowledgeGenesis.
 _,err=k.exportLegacyKnowledgeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 _,err=k.AdmissionPolicyHead(ctx.WithChainID("other"));require.Error(t,err)
}

func TestPolicyCorruptionAndCacheIsolation(t *testing.T){
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("policy-test").WithBlockHeight(101)
 cache,_:=ctx.CacheContext()
 _,err:=k.initAdmissionPolicy(cache,k.GetAuthority());require.NoError(t,err)
 require.NoError(t,k.rejectLegacyAdmission(ctx))
 _,err=k.AdmissionPolicyHead(ctx);require.ErrorIs(t,err,types.ErrNotFound)
 _,err=k.initAdmissionPolicy(ctx,k.GetAuthority());require.NoError(t,err)
 _,err=k.updateAdmissionPolicy(ctx,k.GetAuthority(),authority.Update{ExpectedRevision:1});require.NoError(t,err)
 require.NoError(t,k.admissionPolicy.Set(ctx,1,[]byte("corrupt")))
 _,err=k.AdmissionPolicyHead(ctx);require.Error(t,err)
 require.ErrorIs(t,k.rejectLegacyAdmission(ctx),types.ErrUnauthorized)
 require.NoError(t,k.admissionPolicy.Remove(ctx,0))
 _,err=k.AdmissionPolicyHead(ctx);require.ErrorIs(t,err,types.ErrInvalidInput)
 require.ErrorIs(t,k.rejectLegacyAdmission(ctx),types.ErrUnauthorized)
}
