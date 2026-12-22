//go:build ai_knowledge_tx

package keeper

import (
 "context"
 "encoding/json"
 "strings"
 "testing"

 "github.com/cosmos/cosmos-sdk/codec"
 addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 moduletest "github.com/cosmos/cosmos-sdk/types/module/testutil"
 "github.com/cosmos/cosmos-sdk/types/msgservice"
 "github.com/cosmos/cosmos-sdk/types/tx/signing"
 authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/status"
)

func TestCheckpointMessageAndQuery(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(101)
 server,query:=NewKnowledgeMsgServer(k),NewKnowledgeQueryServer(k)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 req:=&types.QueryKnowledgeCheckpointRequest{WindowEnd:100}
 _,err:=query.Checkpoint(ctx,req);require.Equal(t,codes.NotFound,status.Code(err))
 _,err=query.Checkpoint(ctx,nil);require.Equal(t,codes.InvalidArgument,status.Code(err))
 _,err=server.SubmitKnowledgeCheckpoint(ctx,nil);require.ErrorIs(t,err,types.ErrInvalidInput)
 msg:=&types.MsgSubmitKnowledgeCheckpoint{Authority:actor,WindowEnd:100,IndexSha256:pin,Proof:proof}
 bad:=*msg;bad.Proof=make([]byte,65537)
 _,err=server.SubmitKnowledgeCheckpoint(ctx,&bad);require.ErrorIs(t,err,types.ErrInvalidInput)
 bad=*msg;bad.Authority="other"
 _,err=server.SubmitKnowledgeCheckpoint(ctx,&bad);require.ErrorIs(t,err,types.ErrUnauthorized)
 // Explicit candidate charge is incurred before verification.
 low:=ctx.WithGasMeter(storetypes.NewGasMeter(49999))
 require.Panics(t,func(){_,_=server.SubmitKnowledgeCheckpoint(low,msg)})
 _,err=query.Checkpoint(ctx,req);require.Equal(t,codes.NotFound,status.Code(err))
 meter:=storetypes.NewGasMeter(2000000)
 reply,err:=server.SubmitKnowledgeCheckpoint(ctx.WithGasMeter(meter),msg);require.NoError(t,err)
 require.GreaterOrEqual(t,meter.GasConsumed(),uint64(50000+10*len(proof)))
 require.Equal(t,uint64(101),reply.IncludedHeight)
 r,err:=query.Checkpoint(ctx,req);require.NoError(t,err)
 require.Equal(t,reply.RecordSha256,r.RecordSha256)
 var record KnowledgeCheckpoint
 require.NoError(t,json.Unmarshal(r.Record,&record))
 require.Equal(t,record.RecordSHA256,r.RecordSha256)
 require.Equal(t,uint64(100),record.WindowEnd)
 _,err=query.Checkpoint(ctx.WithBlockHeight(100),req);require.Equal(t,codes.DataLoss,status.Code(err))
 _,err=query.Checkpoint(ctx.WithChainID("wrong"),req);require.Equal(t,codes.DataLoss,status.Code(err))
 _,err=server.SubmitKnowledgeCheckpoint(ctx,msg);require.ErrorIs(t,err,types.ErrVersionConflict)
}

func TestCheckpointDirectSignature(t *testing.T){
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(101)
 cfg:=moduletest.MakeTestEncodingConfig()
 msgservice.RegisterMsgServiceDesc(cfg.InterfaceRegistry,&types.KnowledgeMsg_serviceDesc)
 cdc:=codec.NewProtoCodec(cfg.InterfaceRegistry)
 key:=secp256k1.GenPrivKey()
 pub:=key.PubKey()
 ac:=addresscodec.NewBech32Codec("cosmos")
 actor,err:=ac.BytesToString(pub.Address());require.NoError(t,err)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 msg:=&types.MsgSubmitKnowledgeCheckpoint{Authority:actor,WindowEnd:100,IndexSha256:pin,Proof:proof}
 signers,_,err:=cdc.GetMsgV1Signers(msg);require.NoError(t,err)
 require.Equal(t,[][]byte{[]byte(pub.Address())},signers)
 builder:=cfg.TxConfig.NewTxBuilder()
 require.NoError(t,builder.SetMsgs(msg))
 mode:=signing.SignMode_SIGN_MODE_DIRECT
 data:=authsigning.SignerData{Address:actor,ChainID:ctx.ChainID(),AccountNumber:7,Sequence:3,PubKey:pub}
 single:=&signing.SingleSignatureData{SignMode:mode}
 sig:=signing.SignatureV2{PubKey:pub,Data:single,Sequence:data.Sequence}
 require.NoError(t,builder.SetSignatures(sig))
 signBytes:=func(tx sdk.Tx,signer authsigning.SignerData)[]byte{
  b,e:=authsigning.GetSignBytesAdapter(context.Background(),cfg.TxConfig.SignModeHandler(),mode,signer,tx)
  require.NoError(t,e);return b
 }
 single.Signature,err=key.Sign(signBytes(builder.GetTx(),data));require.NoError(t,err)
 require.NoError(t,builder.SetSignatures(sig))
 wire,err:=cfg.TxConfig.TxEncoder()(builder.GetTx());require.NoError(t,err)
 decoded,err:=cfg.TxConfig.TxDecoder()(wire);require.NoError(t,err)
 signed:=decoded.(authsigning.Tx)
 recovered,err:=signed.GetSigners();require.NoError(t,err);require.Equal(t,signers,recovered)
 signatures,err:=signed.GetSignaturesV2();require.NoError(t,err);require.Len(t,signatures,1)
 signature:=signatures[0].Data.(*signing.SingleSignatureData).Signature
 require.True(t,pub.VerifySignature(signBytes(decoded,data),signature))
 wrong:=data;wrong.ChainID="other"
 require.False(t,pub.VerifySignature(signBytes(decoded,wrong),signature))
 changed:=*msg;changed.ExpectedPreviousRecordSha256=strings.Repeat("a",64)
 require.NoError(t,builder.SetMsgs(&changed))
 require.False(t,pub.VerifySignature(signBytes(builder.GetTx(),data),signature))
 request:=decoded.GetMsgs()[0].(*types.MsgSubmitKnowledgeCheckpoint)
 require.Equal(t,msg.Proof,request.Proof)
 _,err=NewKnowledgeMsgServer(k).SubmitKnowledgeCheckpoint(ctx,request)
 require.ErrorIs(t,err,types.ErrUnauthorized)
 // A valid signature alone does not confer governance authority.
 k.addressCodec=ac;k.authority=signers[0]
 reply,err:=NewKnowledgeMsgServer(k).SubmitKnowledgeCheckpoint(ctx,request)
 require.NoError(t,err);require.Equal(t,uint64(101),reply.IncludedHeight)
}
