//go:build ai_knowledge_tx

package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// This server assumes SDK authentication before dispatch. It must never
// be registered as a standalone public gRPC write endpoint.
type knowledgeServer struct{ keeper Keeper }

func NewKnowledgeMsgServer(k Keeper) types.KnowledgeMsgServer {
	return knowledgeServer{keeper: k}
}

func (s knowledgeServer) RegisterKnowledge(ctx context.Context, msg *types.MsgRegisterKnowledge) (*types.MsgRegisterKnowledgeResponse, error) {
	if msg == nil {
		return nil, types.ErrInvalidInput
	}
	err := s.keeper.registerKnowledge(sdk.UnwrapSDKContext(ctx), msg.Authority, msg.ExpectedCurrentVersion, msg.Receipt)
	if err != nil {
		return nil, err
	}
	return &types.MsgRegisterKnowledgeResponse{Version: 1}, nil
}

// SubmitKnowledgeCheckpoint is registered only in the isolated tagged
// app candidate. SDK ante or governance must authenticate the authority.
// No external queries or research replay in the deterministic handler.
func (s knowledgeServer) SubmitKnowledgeCheckpoint(ctx context.Context, msg *types.MsgSubmitKnowledgeCheckpoint) (*types.MsgSubmitKnowledgeCheckpointResponse, error) {
 if msg == nil || len(msg.Proof)==0 || len(msg.Proof)>65536 || len(msg.Authority)>255 ||
    len(msg.IndexSha256)!=64 || (len(msg.ExpectedPreviousRecordSha256)!=0 && len(msg.ExpectedPreviousRecordSha256)!=64) {
  return nil,types.ErrInvalidInput
 }
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 // Provisional deterministic candidate charge in addition to SDK/store gas.
 // Must be calibrated before production admission.
 sdkCtx.GasMeter().ConsumeGas(50000+10*uint64(len(msg.Proof)),"AI checkpoint witness verification")
 if err:=s.keeper.rejectLegacyAdmission(sdkCtx);err!=nil{return nil,err}
 record,err:=s.keeper.submitCheckpoint(sdkCtx,msg.Authority,msg.WindowEnd,msg.ExpectedPreviousRecordSha256,msg.IndexSha256,msg.Proof)
 if err!=nil{return nil,err}
 return &types.MsgSubmitKnowledgeCheckpointResponse{RecordSha256:record.RecordSHA256,IncludedHeight:record.IncludedHeight},nil
}
