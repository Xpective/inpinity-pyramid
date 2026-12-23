//go:build ai_knowledge_tx

package keeper

import (
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestPolicyPreventsLegacySDKBypass(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("policy-test").WithBlockHeight(101)
 _,err:=k.initAdmissionPolicy(ctx,k.GetAuthority());require.NoError(t,err)
 server:=NewKnowledgeMsgServer(k)
 _,err=server.SubmitPrivateGenome(ctx,&types.MsgSubmitPrivateGenome{
  Authority:actor,WindowEnd:100,CommitmentSha256:strings.Repeat("a",64)})
 require.ErrorIs(t,err,types.ErrUnauthorized)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 _,err=server.SubmitKnowledgeCheckpoint(ctx,&types.MsgSubmitKnowledgeCheckpoint{
  Authority:actor,WindowEnd:100,IndexSha256:pin,Proof:proof})
 require.ErrorIs(t,err,types.ErrUnauthorized)
 _,err=k.PrivateGenome(ctx,100);require.Error(t,err)
 _,err=k.Checkpoint(ctx,100);require.Error(t,err)
 _,_,err=k.ExportPrivateGenomeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 _,_,err=k.ExportSegmentedKnowledgeGenesis(ctx,1,func(string,[]byte)error{return nil})
 require.ErrorIs(t,err,types.ErrInvalidGenesis)
}
