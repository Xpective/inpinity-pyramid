//go:build ai_knowledge_tx

package keeper

import (
 "context"
 "encoding/json"
 "errors"

 "cosmossdk.io/collections"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/status"
)

// Candidate charge in addition to SDK ante and metered KV operations.
// No consensus verification of the private opening or its availability.
const PrivateGenomeAdmissionGas uint64 = 25000

func (s knowledgeServer) SubmitPrivateGenome(ctx context.Context,msg *types.MsgSubmitPrivateGenome)(*types.MsgSubmitPrivateGenomeResponse,error){
 if msg==nil||len(msg.Authority)==0||len(msg.Authority)>255||
  !checkpointHash(msg.CommitmentSha256)||(msg.ExpectedPreviousRecordSha256!=""&&!checkpointHash(msg.ExpectedPreviousRecordSha256)){
  return nil,types.ErrInvalidInput
 }
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 sdkCtx.GasMeter().ConsumeGas(PrivateGenomeAdmissionGas,"AI opaque private genome admission")
 if err:=s.keeper.rejectLegacyAdmission(sdkCtx);err!=nil{return nil,err}
 r,err:=s.keeper.submitPrivateGenome(sdkCtx,msg.Authority,msg.WindowEnd,msg.ExpectedPreviousRecordSha256,msg.CommitmentSha256)
 if err!=nil{return nil,err}
 return &types.MsgSubmitPrivateGenomeResponse{RecordSha256:r.RecordSHA256,IncludedHeight:r.IncludedHeight},nil
}

func privateGenomeQueryRecord(ctx sdk.Context,r PrivateGenomeRecord)(*types.QueryPrivateGenomeResponse,error){
 if ctx.BlockHeight()<0||r.IncludedHeight>uint64(ctx.BlockHeight())||r.ChainID!=ctx.ChainID(){
  return nil,status.Error(codes.DataLoss,"private genome context mismatch")
 }
 raw,err:=json.Marshal(r)
 if err!=nil{return nil,status.Error(codes.Internal,"private genome encoding")}
 return &types.QueryPrivateGenomeResponse{Record:raw,RecordSha256:r.RecordSHA256,IncludedHeight:r.IncludedHeight},nil
}

func (s knowledgeQueryServer) PrivateGenome(ctx context.Context,req *types.QueryPrivateGenomeRequest)(*types.QueryPrivateGenomeResponse,error){
 if req==nil||req.WindowEnd==0||req.WindowEnd%100!=0{
  return nil,status.Error(codes.InvalidArgument,"positive multiple of 100 required")
 }
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 r,err:=s.keeper.PrivateGenome(sdkCtx,req.WindowEnd)
 switch{
 case errors.Is(err,collections.ErrNotFound),errors.Is(err,types.ErrNotFound):
  return nil,status.Error(codes.NotFound,"private genome not found")
 case errors.Is(err,types.ErrInvalidInput):
  return nil,status.Error(codes.DataLoss,"invalid stored private genome")
 case err!=nil:
  return nil,status.Error(codes.Internal,"private genome read failed")
 }
 return privateGenomeQueryRecord(sdkCtx,r)
}

func (s knowledgeQueryServer) PrivateGenomeHead(ctx context.Context,req *types.QueryPrivateGenomeHeadRequest)(*types.QueryPrivateGenomeHeadResponse,error){
 if req==nil{return nil,status.Error(codes.InvalidArgument,"head request required")}
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 r,err:=s.keeper.privateGenomeHead(sdkCtx)
 switch{
 case errors.Is(err,collections.ErrNotFound),errors.Is(err,types.ErrNotFound),errors.Is(err,types.ErrInvalidInput):
  return nil,status.Error(codes.DataLoss,"invalid private genome head")
 case err!=nil:
  return nil,status.Error(codes.Internal,"private genome head read failed")
 }
 if r.WindowEnd==0{return &types.QueryPrivateGenomeHeadResponse{},nil}
 record,err:=privateGenomeQueryRecord(sdkCtx,r)
 if err!=nil{return nil,err}
 return &types.QueryPrivateGenomeHeadResponse{Exists:true,Checkpoint:record},nil
}
