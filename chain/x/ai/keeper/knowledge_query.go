//go:build ai_knowledge_tx

package keeper

import (
	"context"
	"encoding/json"
	"errors"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

type knowledgeQueryServer struct{ keeper Keeper }

func NewKnowledgeQueryServer(k Keeper) types.KnowledgeQueryServer {
	return knowledgeQueryServer{keeper: k}
}

func (s knowledgeQueryServer) Receipt(ctx context.Context, req *types.QueryKnowledgeReceiptRequest) (*types.QueryKnowledgeReceiptResponse, error) {
	if req == nil || req.Version == 0 {
		return nil, status.Error(codes.InvalidArgument, "positive registry version required")
	}
	record, err := s.keeper.KnowledgeReceipt(sdk.UnwrapSDKContext(ctx), req.Version)
	switch {
	case errors.Is(err, collections.ErrNotFound), errors.Is(err, types.ErrNotFound):
		return nil, status.Error(codes.NotFound, "knowledge receipt not found")
	case errors.Is(err, types.ErrInvalidInput):
		return nil, status.Error(codes.DataLoss, "invalid stored knowledge receipt")
	case err != nil:
		return nil, status.Error(codes.Internal, "knowledge store read failed")
	}
	// The keeper compares the complete receipt to the pinned first V3 vector.
	// Never attach these pins to a future record with a different schema.
	if record.Version != 1 {
		return nil, status.Error(codes.Unimplemented, "unsupported receipt format")
	}
	return &types.QueryKnowledgeReceiptResponse{
		Version:          record.Version,
		RegisteredHeight: record.Height,
		Authority:        record.Authority,
		Receipt:          []byte(record.Receipt),
		ReceiptSha256:    record.ReceiptSHA256,
		GenomeSha256:     commitment.Genome,
		ProofsSha256:     commitment.BundleID,
		MerkleRoot:       commitment.Root,
		LeafCount:        uint64(commitment.Count),
	}, nil
}

func (s knowledgeQueryServer) Checkpoint(ctx context.Context, req *types.QueryKnowledgeCheckpointRequest) (*types.QueryKnowledgeCheckpointResponse,error){
 if req==nil||req.WindowEnd==0||req.WindowEnd%100!=0{return nil,status.Error(codes.InvalidArgument,"positive multiple of 100 required")}
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 record,err:=s.keeper.Checkpoint(sdkCtx,req.WindowEnd)
 switch{
 case errors.Is(err,collections.ErrNotFound),errors.Is(err,types.ErrNotFound):
  return nil,status.Error(codes.NotFound,"checkpoint not found")
 case errors.Is(err,types.ErrInvalidInput):
  return nil,status.Error(codes.DataLoss,"invalid stored checkpoint")
 case err!=nil:
  return nil,status.Error(codes.Internal,"checkpoint read failed")
 }
 if sdkCtx.BlockHeight()<0||record.IncludedHeight>uint64(sdkCtx.BlockHeight())||record.ChainID!=sdkCtx.ChainID(){
  return nil,status.Error(codes.DataLoss,"checkpoint context mismatch")
 }
 raw,err:=json.Marshal(record)
 if err!=nil{return nil,status.Error(codes.Internal,"checkpoint encoding")}
 return &types.QueryKnowledgeCheckpointResponse{Record:raw,RecordSha256:record.RecordSHA256,IncludedHeight:record.IncludedHeight},nil
}
