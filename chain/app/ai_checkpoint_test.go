//go:build ai_knowledge_app && ai_knowledge_tx

package app

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Router integration only; not a FinalizeBlock transaction or ante test.
func TestKnowledgeCheckpointRouter(t *testing.T){
 a,_:=newPyramidGenesisTestApp(t)
 initGenesisAllowEmptyValidatorSet(t,a,a.DefaultGenesis())
 ctx:=a.NewContextLegacy(true,cmtproto.Header{Height:101,ChainID:"checkpoint-study"})
 row:=[]string{commitment.StudyIndexRow,"100",strings.Repeat("a",64),strings.Repeat("b",64),strings.Repeat("c",64)}
 raw,err:=json.Marshal(row);require.NoError(t,err)
 sum:=sha256.Sum256(append([]byte{0},raw...));root:=hex.EncodeToString(sum[:])
 manifest:=map[string]any{"schema":commitment.StudyIndex,"algorithm":"sha256-ordered-v1","chain_id":ctx.ChainID(),
 "genesis_root":"ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",
 "tail_page_sha256":row[4],"tip_passport_sha256":row[2],"last_window":"100","count":1,"root":root,"stored_on_chain":false,"active_knowledge":false}
 raw,err=json.Marshal(manifest);require.NoError(t,err)
 sum=sha256.Sum256(append([]byte(commitment.StudyIndex+"\x00"),raw...))
 pin:=hex.EncodeToString(sum[:])
 proof,err:=json.Marshal(map[string]any{"manifest":manifest,"proof":map[string]any{
  "record":row,"index":0,"count":1,"siblings":[][]string{},"root":root}})
 require.NoError(t,err)
 msg:=&types.MsgSubmitKnowledgeCheckpoint{Authority:a.GovKeeper.ModuleAccountAddress().String(),WindowEnd:100,IndexSha256:pin,Proof:proof}
 handler:=a.MsgServiceRouter().Handler(msg);require.NotNil(t,handler)
 route:=a.GRPCQueryRouter().Route("/inpinity.ai.v1.KnowledgeQuery/Checkpoint");require.NotNil(t,route)
 cached,_:=ctx.CacheContext()
 result,err:=handler(cached,msg);require.NoError(t,err)
 require.Len(t,result.MsgResponses,1)
 var reply types.MsgSubmitKnowledgeCheckpointResponse
 require.NoError(t,a.AppCodec().Unmarshal(result.MsgResponses[0].Value,&reply))
 request:=&abci.RequestQuery{Data:a.AppCodec().MustMarshal(&types.QueryKnowledgeCheckpointRequest{WindowEnd:100})}
 out,err:=route(cached,request);require.NoError(t,err)
 var got types.QueryKnowledgeCheckpointResponse
 require.NoError(t,a.AppCodec().Unmarshal(out.Value,&got))
 require.Equal(t,reply.RecordSha256,got.RecordSha256)
 require.Equal(t,uint64(101),got.IncludedHeight)
 require.NotEmpty(t,got.Record)
 _,err=route(ctx,request);require.Error(t,err)
 _,err=handler(cached,msg);require.Error(t,err)
}
