package keeper

import (
 "strings"
 "testing"

 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Diagnostic regression for the current fixed-authority candidate. A future
// historical authority registry must replace this expectation deliberately.
func TestPrivateGenomeProductionAuthorityBoundary(t *testing.T) {
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("production-review").WithBlockHeight(101)
 index,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 pub,err:=k.submitCheckpoint(ctx,actor,100,"",index,proof)
 require.NoError(t,err)
 pri,err:=k.submitPrivateGenome(ctx,actor,100,"",strings.Repeat("a",64))
 require.NoError(t,err)
 changed:=k
 changed.authority=authtypes.NewModuleAddress("new-ai-authority")
 next,err:=changed.addressCodec.BytesToString(changed.authority)
 require.NoError(t,err)
 require.NotEqual(t,actor,next)
 _,err=changed.Checkpoint(ctx,100)
 require.ErrorIs(t,err,types.ErrInvalidInput)
 _,err=changed.PrivateGenome(ctx,100)
 require.ErrorIs(t,err,types.ErrInvalidInput)
 _,err=changed.submitPrivateGenome(ctx.WithBlockHeight(201),next,200,pri.RecordSHA256,strings.Repeat("b",64))
 require.ErrorIs(t,err,types.ErrInvalidInput)
 gotPublic,err:=k.Checkpoint(ctx,100)
 require.NoError(t,err)
 require.Equal(t,pub,gotPublic)
 gotPrivate,err:=k.PrivateGenome(ctx,100)
 require.NoError(t,err)
 require.Equal(t,pri,gotPrivate)
}
