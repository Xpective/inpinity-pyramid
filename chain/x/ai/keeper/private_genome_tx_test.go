//go:build ai_knowledge_tx

package keeper

import (
 "encoding/json"
 "strings"
 "testing"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/status"
)

func TestPrivateGenomeSDKMessageAndQueries(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(101)
 server,query:=NewKnowledgeMsgServer(k),NewKnowledgeQueryServer(k)
 req:=&types.QueryPrivateGenomeRequest{WindowEnd:100}
 headReq:=&types.QueryPrivateGenomeHeadRequest{}
 head,err:=query.PrivateGenomeHead(ctx,headReq);require.NoError(t,err)
 require.False(t,head.Exists);require.Nil(t,head.Checkpoint)
 _,err=query.PrivateGenome(ctx,req);require.Equal(t,codes.NotFound,status.Code(err))
 _,err=query.PrivateGenome(ctx,nil);require.Equal(t,codes.InvalidArgument,status.Code(err))
 _,err=query.PrivateGenomeHead(ctx,nil);require.Equal(t,codes.InvalidArgument,status.Code(err))
 _,err=server.SubmitPrivateGenome(ctx,nil);require.ErrorIs(t,err,types.ErrInvalidInput)
 msg:=&types.MsgSubmitPrivateGenome{Authority:actor,WindowEnd:100,CommitmentSha256:strings.Repeat("a",64)}
 bad:=*msg;bad.CommitmentSha256="private text"
 _,err=server.SubmitPrivateGenome(ctx,&bad);require.ErrorIs(t,err,types.ErrInvalidInput)
 bad=*msg;bad.Authority="other"
 _,err=server.SubmitPrivateGenome(ctx,&bad);require.ErrorIs(t,err,types.ErrUnauthorized)
 low:=ctx.WithGasMeter(storetypes.NewGasMeter(PrivateGenomeAdmissionGas-1))
 require.Panics(t,func(){_,_=server.SubmitPrivateGenome(low,msg)})
 _,err=query.PrivateGenome(ctx,req);require.Equal(t,codes.NotFound,status.Code(err))
 meter:=storetypes.NewGasMeter(2000000)
 reply,err:=server.SubmitPrivateGenome(ctx.WithGasMeter(meter),msg);require.NoError(t,err)
 require.GreaterOrEqual(t,meter.GasConsumed(),PrivateGenomeAdmissionGas)
 require.Equal(t,uint64(101),reply.IncludedHeight)
 r,err:=query.PrivateGenome(ctx,req);require.NoError(t,err)
 require.Equal(t,reply.RecordSha256,r.RecordSha256)
 var record PrivateGenomeRecord
 require.NoError(t,json.Unmarshal(r.Record,&record))
 require.Equal(t,msg.CommitmentSha256,record.CommitmentSHA256)
 require.Equal(t,uint64(100),record.WindowEnd)
 head,err=query.PrivateGenomeHead(ctx,headReq);require.NoError(t,err)
 require.True(t,head.Exists);require.Equal(t,r,head.Checkpoint)
 _,err=query.PrivateGenome(ctx.WithBlockHeight(100),req);require.Equal(t,codes.DataLoss,status.Code(err))
 _,err=query.PrivateGenomeHead(ctx.WithChainID("wrong"),headReq);require.Equal(t,codes.DataLoss,status.Code(err))
 _,err=server.SubmitPrivateGenome(ctx,msg);require.ErrorIs(t,err,types.ErrVersionConflict)
 require.NoError(t,k.privateGenomes.Set(ctx,0,[]byte{1}))
 _,err=query.PrivateGenomeHead(ctx,headReq);require.Equal(t,codes.DataLoss,status.Code(err))
}
