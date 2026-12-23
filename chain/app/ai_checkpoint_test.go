//go:build ai_knowledge_app && ai_knowledge_tx

package app

import(
 "bytes"
 "crypto/sha256"
 "os"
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

 // Test the actual tagged AppModule codec with both checkpoint maps
 // and the original registry receipt populated, not just keeper exports.
 private:=&types.MsgSubmitPrivateGenome{Authority:msg.Authority,WindowEnd:100,CommitmentSha256:strings.Repeat("d",64)}
 ph:=a.MsgServiceRouter().Handler(private);require.NotNil(t,ph)
 _,err=ph(cached,private);require.NoError(t,err)
 receipt,err:=os.ReadFile("../cmd/knowledgeverify/testdata/00000001.json");require.NoError(t,err)
 reg:=&types.MsgRegisterKnowledge{Authority:msg.Authority,Receipt:receipt}
 _,err=a.MsgServiceRouter().Handler(reg)(cached,reg);require.NoError(t,err)
 mod:=a.ModuleManager.Modules[types.ModuleName].(moduleGenesisCompatibilityContract)
 exported:=mod.ExportGenesis(cached,a.AppCodec())
 require.Contains(t,string(exported),"inpinity.ai.app-genesis.candidate.v1")
 require.NoError(t,mod.ValidateGenesis(a.AppCodec(),a.TxConfig(),exported))
 var pretty bytes.Buffer
 require.NoError(t,json.Indent(&pretty,exported,"","  "))
 require.NoError(t,mod.ValidateGenesis(a.AppCodec(),a.TxConfig(),pretty.Bytes()))
 var envelope map[string]json.RawMessage
 require.NoError(t,json.Unmarshal(exported,&envelope))
 bad:=bytes.Replace(exported,envelope["ArchiveSHA256"],[]byte(`"`+strings.Repeat("0",64)+`"`),1)
 require.Error(t,mod.ValidateGenesis(a.AppCodec(),a.TxConfig(),bad))
 unknown:=append(append([]byte(nil),exported[:len(exported)-1]...),[]byte(`,"Extra":true}`)...)
 require.Error(t,mod.ValidateGenesis(a.AppCodec(),a.TxConfig(),unknown))
 b,_:=newPyramidGenesisTestApp(t)
 restore:=b.ModuleManager.Modules[types.ModuleName].(moduleGenesisCompatibilityContract)
 dst:=b.NewContextLegacy(true,cmtproto.Header{Height:101,ChainID:ctx.ChainID()})
 require.Panics(t,func(){restore.InitGenesis(dst.WithBlockHeight(100),b.AppCodec(),exported)})
 require.Panics(t,func(){restore.InitGenesis(dst.WithChainID("wrong-network"),b.AppCodec(),exported)})
 require.Panics(t,func(){restore.InitGenesis(dst,b.AppCodec(),bad)})
 restore.InitGenesis(dst,b.AppCodec(),pretty.Bytes())
 require.Equal(t,[]byte(exported),[]byte(restore.ExportGenesis(dst,b.AppCodec())))
 require.Panics(t,func(){restore.InitGenesis(dst,b.AppCodec(),exported)})
 require.Equal(t,[]byte(exported),[]byte(restore.ExportGenesis(dst,b.AppCodec())))
 // Original query payloads and historical inclusion heights survive.
 restored,err:=b.GRPCQueryRouter().Route("/inpinity.ai.v1.KnowledgeQuery/Checkpoint")(dst,request)
 require.NoError(t,err);require.Equal(t,out.Value,restored.Value)
 privateReq:=&abci.RequestQuery{Data:a.AppCodec().MustMarshal(&types.QueryPrivateGenomeRequest{WindowEnd:100})}
 privateRoute:="/inpinity.ai.v1.KnowledgeQuery/PrivateGenome"
 originalPrivate,err:=a.GRPCQueryRouter().Route(privateRoute)(cached,privateReq);require.NoError(t,err)
 restoredPrivate,err:=b.GRPCQueryRouter().Route(privateRoute)(dst,privateReq);require.NoError(t,err)
 require.Equal(t,originalPrivate.Value,restoredPrivate.Value)
 var previous types.QueryPrivateGenomeResponse
 require.NoError(t,b.AppCodec().Unmarshal(restoredPrivate.Value,&previous))
 next:=&types.MsgSubmitPrivateGenome{Authority:msg.Authority,WindowEnd:200,ExpectedPreviousRecordSha256:previous.RecordSha256,CommitmentSha256:strings.Repeat("e",64)}
 _,err=b.MsgServiceRouter().Handler(next)(dst.WithBlockHeight(201),next);require.NoError(t,err)
}
