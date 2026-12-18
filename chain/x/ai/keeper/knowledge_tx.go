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
