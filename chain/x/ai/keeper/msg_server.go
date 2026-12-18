package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

type msgServer struct{ Keeper }

var _ types.MsgServer = msgServer{}

func NewMsgServerImpl(k Keeper) types.MsgServer { return msgServer{k} }

func (s msgServer) RegisterModel(ctx context.Context, m *types.MsgRegisterModel) (*types.MsgRegisterModelResponse, error) {
	if err := s.registerModel(sdk.UnwrapSDKContext(ctx), m); err != nil {
		return nil, err
	}
	return &types.MsgRegisterModelResponse{Version: 1}, nil
}

func (s msgServer) UpdateModelState(ctx context.Context, m *types.MsgUpdateModelState) (*types.MsgUpdateModelStateResponse, error) {
	v, err := s.updateModelState(sdk.UnwrapSDKContext(ctx), m)
	if err != nil {
		return nil, err
	}
	return &types.MsgUpdateModelStateResponse{NewVersion: v}, nil
}
