//go:build ai_knowledge_tx

package keeper

import (
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestPolicyGenesisCompleteRoundTrip(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
 gov:=k.GetAuthority();op:=make([]byte,20);op[0]=1
 _,err:=k.initAdmissionPolicy(ctx,gov);require.NoError(t,err)
 _,err=k.updateAdmissionPolicy(ctx.WithBlockHeight(401),gov,authority.Update{
  ExpectedRevision:1,Grant:authority.Grant{Operator:hex.EncodeToString(op),Scope:authority.Private,
   Window:400,FromHeight:401,ThroughHeight:488}})
 require.NoError(t,err)
 final,err:=k.updateAdmissionPolicy(ctx.WithBlockHeight(402),gov,authority.Update{ExpectedRevision:2,Paused:true})
 require.NoError(t,err)
 ctx=ctx.WithBlockHeight(402)
 archive,ap,err:=k.ExportPolicyGenesis(ctx);require.NoError(t,err)
 require.NoError(t,k.ValidatePolicyGenesisEnvelope(archive,ap))
 _,_,err=k.ExportPrivateGenomeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 var a policyGenesis;require.NoError(t,json.Unmarshal(archive,&a))
 require.Len(t,a.Policy,3)
 require.Equal(t,final.SHA256,a.PolicyHeadSHA256)
 target,dst,_,_:=knowledgeFixture(t)
 dst=dst.WithChainID(ctx.ChainID()).WithBlockHeight(402)
 require.Error(t,target.InitPolicyGenesis(dst,archive,strings.Repeat("0",64)))
 require.Error(t,target.InitPolicyGenesis(dst.WithBlockHeight(401),archive,ap))
 require.Error(t,target.InitPolicyGenesis(dst.WithChainID("wrong"),archive,ap))
 // Rehash the whole forged lineage: a non-paused initial policy must
 // still fail historical transition replay, not just digest verification.
 bad:=a;bad.Policy=append([]AdmissionPolicyReceipt(nil),a.Policy...)
 bad.Policy[0].State.Paused=false
 for i:=range bad.Policy{
  if i>0{bad.Policy[i].PreviousSHA256=bad.Policy[i-1].SHA256}
  bad.Policy[i].SHA256=policyDigest(bad.Policy[i])
 }
 bad.PolicyHeadSHA256=bad.Policy[2].SHA256
 altered,err:=json.Marshal(bad);require.NoError(t,err)
 require.Error(t,target.InitPolicyGenesis(dst,altered,policyGenesisPin(altered)))
 _,err=target.AdmissionPolicyHead(dst);require.ErrorIs(t,err,types.ErrNotFound)
 _,err=target.PrivateGenome(dst,100);require.Error(t,err)
 require.NoError(t,target.InitPolicyGenesis(dst,archive,ap))
 again,rp,err:=target.ExportPolicyGenesis(dst);require.NoError(t,err)
 require.Equal(t,archive,again);require.Equal(t,ap,rp)
 projected,pp,err:=target.projectPrivateGenomeGenesis(dst.WithBlockHeight(400))
 require.NoError(t,err);require.Equal(t,raw,projected);require.Equal(t,pin,pp)
 head,err:=target.AdmissionPolicyHead(dst);require.NoError(t,err);require.Equal(t,final,head)
 _,err=target.decidePolicy(dst,op,authority.Private,400,3);require.ErrorIs(t,err,authority.ErrPaused)
 require.ErrorIs(t,target.rejectLegacyAdmission(dst),types.ErrUnauthorized)
 require.Error(t,target.InitPolicyGenesis(dst,archive,ap))
 _,err=target.updateAdmissionPolicy(dst.WithBlockHeight(403),gov,authority.Update{ExpectedRevision:3})
 require.NoError(t,err)
 _,err=target.decidePolicy(dst.WithBlockHeight(403),op,authority.Private,400,4)
 require.ErrorIs(t,err,authority.ErrScope)
 // Earlier corruption, beyond the bounded head check, prevents export.
 require.NoError(t,target.admissionPolicy.Set(dst,1,[]byte("corrupt")))
 _,_,err=target.ExportPolicyGenesis(dst.WithBlockHeight(403));require.Error(t,err)
}
