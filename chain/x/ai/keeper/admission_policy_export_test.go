//go:build ai_knowledge_tx

package keeper

import (
 "testing"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestAdmissionPolicyRejectsLegacyGenesisExport(t *testing.T) {
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("policy-test").WithBlockHeight(101)
 _,err:=k.initAdmissionPolicy(ctx,k.GetAuthority());require.NoError(t,err)
 _,err=k.exportLegacyKnowledgeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
}
