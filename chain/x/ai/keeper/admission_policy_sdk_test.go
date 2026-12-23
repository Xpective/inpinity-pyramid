//go:build ai_knowledge_tx

package keeper

import (
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestPolicySDKScopedPublicAndPrivate(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("policy-sdk").WithBlockHeight(101)
 server:=NewKnowledgeMsgServer(k)
 op:=make([]byte,20);op[0]=1
 operator,err:=k.addressCodec.BytesToString(op);require.NoError(t,err)
 _,err=server.InitAdmissionPolicy(ctx,&types.MsgInitAdmissionPolicy{Authority:operator})
 require.ErrorIs(t,err,authority.ErrUnauthorized)
 initial,err:=server.InitAdmissionPolicy(ctx,&types.MsgInitAdmissionPolicy{Authority:actor})
 require.NoError(t,err);require.Equal(t,uint64(1),initial.Revision)
 update:=&types.MsgUpdateAdmissionPolicy{Authority:actor,ExpectedRevision:1,Operator:operator,
  Scope:259,WindowEnd:100,FromHeight:101,ThroughHeight:188}
 _,err=server.UpdateAdmissionPolicy(ctx,update);require.ErrorIs(t,err,types.ErrInvalidInput)
 update.Scope=3
 next,err:=server.UpdateAdmissionPolicy(ctx,update);require.NoError(t,err)
 require.Equal(t,uint64(2),next.Revision)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 pub:=&types.MsgSubmitScopedCheckpoint{Signer:operator,ExpectedRevision:2,WindowEnd:100,IndexSha256:pin,Proof:proof}
 pri:=&types.MsgSubmitScopedPrivateGenome{Signer:operator,ExpectedRevision:2,WindowEnd:100,CommitmentSha256:strings.Repeat("a",64)}
 _,err=server.SubmitScopedCheckpoint(ctx,pub);require.NoError(t,err)
 _,err=server.SubmitScopedPrivateGenome(ctx,pri);require.NoError(t,err)
 p,err:=k.Checkpoint(ctx,100);require.NoError(t,err);require.Equal(t,actor,p.Authority)
 q,err:=k.PrivateGenome(ctx,100);require.NoError(t,err);require.Equal(t,actor,q.Authority)
 _,err=server.UpdateAdmissionPolicy(ctx,&types.MsgUpdateAdmissionPolicy{Authority:actor,ExpectedRevision:2,Paused:true})
 require.NoError(t,err)
 pub.ExpectedRevision=3;pri.ExpectedRevision=3
 _,err=server.SubmitScopedCheckpoint(ctx,pub);require.ErrorIs(t,err,authority.ErrPaused)
 _,err=server.SubmitScopedPrivateGenome(ctx,pri);require.ErrorIs(t,err,authority.ErrPaused)
}
