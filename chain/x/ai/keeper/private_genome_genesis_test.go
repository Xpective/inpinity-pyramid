//go:build ai_knowledge_tx

package keeper

import (
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestPrivateGenomeBlocksOldGenesisCodecs(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(101)
 empty,err:=k.ExportKnowledgeGenesis(ctx);require.NoError(t,err)
 raw,pin,err:=k.ExportCheckpointGenesis(ctx);require.NoError(t,err)
 _,err=k.submitPrivateGenome(ctx,actor,100,"",strings.Repeat("a",64));require.NoError(t,err)
 _,err=k.ExportKnowledgeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 _,_,err=k.ExportCheckpointGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitKnowledgeGenesis(ctx,empty),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitCheckpointGenesis(ctx,raw,pin),types.ErrInvalidGenesis)
}
