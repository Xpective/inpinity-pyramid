package keeper

import (
 "encoding/hex"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Test-only composition of the candidate decision model and existing keeper.
// No authenticated delegate routing, persistent policy, or public SDK
// service is added by this test. The actual keeper still rejects delegates.
func TestStableGovernancePolicyPreservesCheckpointHistory(t *testing.T) {
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("stable-governance").WithBlockHeight(101)
 id:=authority.Identity{ChainID:ctx.ChainID(),GenesisRoot:checkpointGenesis,Principal:hex.EncodeToString(k.GetAuthority())}
 a,b:=strings.Repeat("a",40),strings.Repeat("b",40)
 policy,err:=authority.Initial(id,1)
 require.NoError(t,err)
 policy,err=authority.Apply(policy,id,id.Principal,100,authority.Update{
  ExpectedRevision:1,Grant:authority.Grant{Operator:a,Scope:authority.Both,Window:100,FromHeight:101,ThroughHeight:188},
 })
 require.NoError(t,err)
 selectActor:=func(s authority.State,operator string,scope uint8,window,height uint64)(string,error){
  d,e:=authority.Evaluate(s,authority.Request{Identity:id,Signer:operator,Scope:scope,Window:window,Height:height,ExpectedRevision:s.Revision})
  if e!=nil{return "",e}
  raw,e:=hex.DecodeString(d.Principal);if e!=nil{return "",e}
  return k.addressCodec.BytesToString(raw)
 }
 principal,err:=selectActor(policy,a,authority.Private,100,101)
 require.NoError(t,err);require.Equal(t,actor,principal)
 raw,err:=hex.DecodeString(a);require.NoError(t,err)
 delegateAddress,err:=k.addressCodec.BytesToString(raw);require.NoError(t,err)
 _,err=k.submitPrivateGenome(ctx,delegateAddress,100,"",strings.Repeat("a",64))
 require.ErrorIs(t,err,types.ErrUnauthorized)
 first,err:=k.submitPrivateGenome(ctx,principal,100,"",strings.Repeat("a",64))
 require.NoError(t,err)
 principal,err=selectActor(policy,a,authority.Public,100,101)
 require.NoError(t,err)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 pub,err:=k.submitCheckpoint(ctx,principal,100,"",pin,proof)
 require.NoError(t,err)
 originalPrivate,err:=k.privateGenomes.Get(ctx,100);require.NoError(t,err)
 originalPublic,err:=k.checkpoints.Get(ctx,100);require.NoError(t,err)
 policy,err=authority.Apply(policy,id,id.Principal,200,authority.Update{
  ExpectedRevision:2,Grant:authority.Grant{Operator:b,Scope:authority.Private,Window:200,FromHeight:201,ThroughHeight:288},
 })
 require.NoError(t,err)
 _,err=selectActor(policy,a,authority.Private,200,201);require.ErrorIs(t,err,authority.ErrScope)
 _,err=selectActor(policy,b,authority.Public,200,201);require.ErrorIs(t,err,authority.ErrScope)
 principal,err=selectActor(policy,b,authority.Private,200,201);require.NoError(t,err)
 second,err:=k.submitPrivateGenome(ctx.WithBlockHeight(201),principal,200,first.RecordSHA256,strings.Repeat("b",64))
 require.NoError(t,err)
 require.Equal(t,first.Authority,second.Authority)
 require.Equal(t,first.RecordSHA256,second.PreviousRecordSHA256)
 policy,err=authority.Apply(policy,id,id.Principal,202,authority.Update{ExpectedRevision:3,Paused:true})
 require.NoError(t,err)
 _,err=selectActor(policy,b,authority.Private,200,202);require.ErrorIs(t,err,authority.ErrPaused)
 got,err:=k.PrivateGenome(ctx,100);require.NoError(t,err);require.Equal(t,first,got)
 gotPub,err:=k.Checkpoint(ctx,100);require.NoError(t,err);require.Equal(t,pub,gotPub)
 storedPrivate,err:=k.privateGenomes.Get(ctx,100);require.NoError(t,err);require.Equal(t,originalPrivate,storedPrivate)
 storedPublic,err:=k.checkpoints.Get(ctx,100);require.NoError(t,err);require.Equal(t,originalPublic,storedPublic)
}
