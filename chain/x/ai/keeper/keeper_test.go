package keeper_test

import (
	"testing"

	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestModelEvolution(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("ai_test")).Ctx.WithBlockHeight(10)
	ac := addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix())
	auth := authtypes.NewModuleAddress(types.GovModuleName)
	actor, err := ac.BytesToString(auth)
	require.NoError(t, err)
	k := keeper.NewKeeper(runtime.NewKVStoreService(key), codec.NewProtoCodec(codectypes.NewInterfaceRegistry()), ac, auth)
	s := keeper.NewMsgServerImpl(k)
	h := make([]byte, 32)
	root := make([]byte, 32)
	root[0] = 1
	m := &types.MsgRegisterModel{Authority: actor, ModelId: "pi", Name: "Pi", ArtifactSha256: h, ArtifactSizeBytes: 1, ArtifactFormat: "onnx", StateRoot: h}
	_, err = s.RegisterModel(ctx, m)
	require.NoError(t, err)
	_, err = s.RegisterModel(ctx, m)
	require.ErrorIs(t, err, types.ErrDuplicate)
	u := &types.MsgUpdateModelState{Authority: actor, ModelId: "pi", ExpectedCurrentVersion: 1, ArtifactSha256: h, ArtifactSizeBytes: 1, ArtifactFormat: "onnx", NewStateRoot: root, EventId: "learn-1", DatasetCommitmentSha256: h, CurriculumSha256: h, ProvenanceSha256: h}
	u.Authority = "invalid"
	_, err = s.UpdateModelState(ctx, u)
	require.ErrorIs(t, err, types.ErrUnauthorized)
	u.Authority = actor
	res, err := s.UpdateModelState(ctx, u)
	require.NoError(t, err)
	require.Equal(t, uint64(2), res.NewVersion)
	_, err = s.UpdateModelState(ctx, u)
	require.ErrorIs(t, err, types.ErrVersionConflict)
	u.ExpectedCurrentVersion = 2
	_, err = s.UpdateModelState(ctx, u)
	require.ErrorIs(t, err, types.ErrDuplicate)
	model, err := k.Model(ctx, "pi")
	require.NoError(t, err)
	require.Equal(t, uint64(2), model.ActiveVersion)
	v, err := k.ModelVersion(ctx, "pi", 1)
	require.NoError(t, err)
	require.Equal(t, h, v.StateRoot)
	event, err := k.LearningEvent(ctx, "learn-1")
	require.NoError(t, err)
	require.Equal(t, h, event.PreviousStateRoot)
	require.Equal(t, root, event.NewStateRoot)
	_, err = k.ModelVersion(ctx, "pi", 3)
	require.Error(t, err)
}
