//go:build ai_knowledge_tx

package keeper

import (
 "testing"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestCheckpointCandidateBlocksLegacyExport(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(101)
 empty,err:=k.ExportKnowledgeGenesis(ctx);require.NoError(t,err)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 _,err=k.submitCheckpoint(ctx,actor,100,"",pin,proof);require.NoError(t,err)
 _,err=k.ExportKnowledgeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitKnowledgeGenesis(ctx,empty),types.ErrInvalidGenesis)
}
