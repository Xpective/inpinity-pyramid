//go:build ai_knowledge_tx

package keeper

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Diagnostic metered SDK message-handler calls, not full signed transaction
// estimates, worst-case resource measurements or approved fee parameters.
func TestKnowledgeAdmissionGasStudy(t *testing.T) {
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("gas-study").WithBlockHeight(101)
 server:=NewKnowledgeMsgServer(k)
 var publicPrev,privatePrev string
 type sample struct {
  Case string
  Window uint64
  ProofBytes int
  GasConsumed uint64
  ExplicitCharge uint64
 }
 rows:=[]sample{}
 for _,window:=range []uint64{100,200}{
  c:=ctx.WithBlockHeight(int64(window+1))
  index,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,window)
  meter:=storetypes.NewGasMeter(2000000)
  p,err:=server.SubmitKnowledgeCheckpoint(c.WithGasMeter(meter),&types.MsgSubmitKnowledgeCheckpoint{
   Authority:actor,WindowEnd:window,ExpectedPreviousRecordSha256:publicPrev,IndexSha256:index,Proof:proof,
  })
  require.NoError(t,err)
  charge:=uint64(50000+10*len(proof))
  require.GreaterOrEqual(t,meter.GasConsumed(),charge)
  rows=append(rows,sample{"public-success",window,len(proof),meter.GasConsumed(),charge})
  publicPrev=p.RecordSha256
  meter=storetypes.NewGasMeter(2000000)
  q,err:=server.SubmitPrivateGenome(c.WithGasMeter(meter),&types.MsgSubmitPrivateGenome{
   Authority:actor,WindowEnd:window,ExpectedPreviousRecordSha256:privatePrev,CommitmentSha256:strings.Repeat("a",64),
  })
  require.NoError(t,err)
  require.GreaterOrEqual(t,meter.GasConsumed(),PrivateGenomeAdmissionGas)
  rows=append(rows,sample{"private-success",window,0,meter.GasConsumed(),PrivateGenomeAdmissionGas})
  privatePrev=q.RecordSha256
 }
 // A maximum-sized malformed witness must be charged and rejected, with
 // no state change. It is not a worst-case valid witness benchmark.
 proof:=bytes.Repeat([]byte("x"),65536)
 meter:=storetypes.NewGasMeter(2000000)
 _,err:=server.SubmitKnowledgeCheckpoint(ctx.WithBlockHeight(301).WithGasMeter(meter),&types.MsgSubmitKnowledgeCheckpoint{
  Authority:actor,WindowEnd:300,ExpectedPreviousRecordSha256:publicPrev,IndexSha256:strings.Repeat("a",64),Proof:proof,
 })
 require.ErrorIs(t,err,types.ErrInvalidInput)
 charge:=uint64(50000+10*len(proof))
 require.GreaterOrEqual(t,meter.GasConsumed(),charge)
 rows=append(rows,sample{"public-malformed-maximum-bytes",300,len(proof),meter.GasConsumed(),charge})
 head,err:=k.checkpointHead(ctx);require.NoError(t,err);require.Equal(t,publicPrev,head.RecordSHA256)
 raw,err:=json.Marshal(rows);require.NoError(t,err)
 t.Logf("AI_HANDLER_GAS_STUDY %s",raw)
}
