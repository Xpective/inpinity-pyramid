//go:build ai_knowledge_tx

package keeper

import (
	"bytes"
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func populatedGenesis(t *testing.T) *types.KnowledgeGenesis {
	t.Helper()
	k, ctx, actor, raw := knowledgeFixture(t)
	h := make([]byte, 32)
	for _, id := range []string{"z", "aa"} {
		require.NoError(t, k.registerModel(ctx.WithBlockHeight(7), &types.MsgRegisterModel{
			Authority: actor, ModelId: id, Name: "Model " + id, ArtifactSha256: h,
			ArtifactSizeBytes: 1, ArtifactFormat: "onnx", StateRoot: h,
		}))
		_, err := k.updateModelState(ctx, &types.MsgUpdateModelState{
			Authority: actor, ModelId: id, ExpectedCurrentVersion: 1, EventId: "learn-" + id,
			ArtifactSha256: h, ArtifactSizeBytes: 2, ArtifactFormat: "onnx",
			NewStateRoot: bytes.Repeat([]byte{1}, 32), DatasetCommitmentSha256: h,
			CurriculumSha256: h, ProvenanceSha256: h,
		})
		require.NoError(t, err)
	}
	require.NoError(t, k.registerKnowledge(ctx.WithBlockHeight(8), actor, 0, raw))
	state, err := k.ExportKnowledgeGenesis(ctx)
	require.NoError(t, err)
	return state
}

func TestKnowledgeGenesisRoundTrip(t *testing.T) {
	state := populatedGenesis(t)
	require.Len(t, state.Registry.Models, 2)
	require.Len(t, state.Registry.ModelVersions, 4)
	require.Len(t, state.Registry.LearningEvents, 2)
	wire, err := proto.Marshal(state)
	require.NoError(t, err)
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	data, err := cdc.MarshalJSON(state)
	require.NoError(t, err)
	var decoded types.KnowledgeGenesis
	require.NoError(t, cdc.UnmarshalJSON(data, &decoded))
	// Input ordering has no influence on the canonical export.
	v := decoded.Registry.ModelVersions
	v[0], v[3] = v[3], v[0]
	k, ctx, actor, raw := knowledgeFixture(t)
	require.NoError(t, k.InitKnowledgeGenesis(ctx, &decoded))
	out, err := k.ExportKnowledgeGenesis(ctx)
	require.NoError(t, err)
	again, err := proto.Marshal(out)
	require.NoError(t, err)
	require.Equal(t, wire, again)
	got, err := NewKnowledgeQueryServer(k).Receipt(ctx, &types.QueryKnowledgeReceiptRequest{Version: 1})
	require.NoError(t, err)
	require.Equal(t, raw, got.Receipt)
	require.Equal(t, int64(8), got.RegisteredHeight)
	h := make([]byte, 32)
	next, err := k.updateModelState(ctx.WithBlockHeight(11), &types.MsgUpdateModelState{
		Authority: actor, ModelId: "aa", ExpectedCurrentVersion: 2, EventId: "next",
		ArtifactSha256: h, ArtifactSizeBytes: 3, ArtifactFormat: "onnx", NewStateRoot: h,
		DatasetCommitmentSha256: h, CurriculumSha256: h, ProvenanceSha256: h,
	})
	require.NoError(t, err)
	require.Equal(t, uint64(3), next)
	_, err = k.ExportKnowledgeGenesis(ctx.WithBlockHeight(11))
	require.NoError(t, err)
}

func TestKnowledgeGenesisEmptyAndReceiptOnly(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	empty, err := k.ExportKnowledgeGenesis(ctx)
	require.NoError(t, err)
	require.Nil(t, empty.Knowledge)
	require.NoError(t, types.ValidateGenesis(empty.Registry))
	require.NoError(t, k.InitKnowledgeGenesis(ctx, empty))
	require.NoError(t, k.registerKnowledge(ctx, actor, 0, raw))
	state, err := k.ExportKnowledgeGenesis(ctx)
	require.NoError(t, err)
	target, dst, _, _ := knowledgeFixture(t)
	require.NoError(t, target.InitKnowledgeGenesis(dst, state))
	require.ErrorIs(t, target.InitKnowledgeGenesis(dst, empty), types.ErrInvalidGenesis)
	receipt, err := target.KnowledgeReceipt(dst, 1)
	require.NoError(t, err)
	require.Equal(t, raw, []byte(receipt.Receipt))
}

func TestKnowledgeGenesisRejectsDrift(t *testing.T) {
	k, ctx, _, _ := knowledgeFixture(t)
	require.ErrorIs(t, k.InitKnowledgeGenesis(ctx, nil), types.ErrInvalidGenesis)
	state := populatedGenesis(t)
	wire, err := proto.Marshal(state)
	require.NoError(t, err)
	for name, change := range map[string]func(*types.KnowledgeGenesis){
		"missing": func(s *types.KnowledgeGenesis) { s.Registry = nil },
		"schema": func(s *types.KnowledgeGenesis) { s.Registry.SchemaVersion++ },
		"dataset": func(s *types.KnowledgeGenesis) { s.Registry.DatasetCommitments = []*types.DatasetCommitment{{}} },
		"nil model": func(s *types.KnowledgeGenesis) { s.Registry.Models[0] = nil },
		"overflow": func(s *types.KnowledgeGenesis) { s.Registry.Models[0].ActiveVersion = ^uint64(0) },
		"version": func(s *types.KnowledgeGenesis) { s.Registry.ModelVersions[0] = s.Registry.ModelVersions[1] },
		"parent": func(s *types.KnowledgeGenesis) { s.Registry.ModelVersions[1].ParentVersion++ },
		"actor": func(s *types.KnowledgeGenesis) { s.Registry.LearningEvents[0].Actor = "other" },
		"event": func(s *types.KnowledgeGenesis) { s.Registry.LearningEvents[0].EventId = s.Registry.LearningEvents[1].EventId },
		"root": func(s *types.KnowledgeGenesis) { s.Registry.LearningEvents[0].PreviousStateRoot[0]++ },
		"height": func(s *types.KnowledgeGenesis) { s.Registry.LearningEvents[0].RecordedHeight-- },
		"receipt": func(s *types.KnowledgeGenesis) { s.Knowledge.Receipt[0]++ },
		"authority": func(s *types.KnowledgeGenesis) { s.Knowledge.Authority = "other" },
	} {
		t.Run(name, func(t *testing.T) {
			var bad types.KnowledgeGenesis
			require.NoError(t, proto.Unmarshal(wire, &bad))
			change(&bad)
			require.ErrorIs(t, k.InitKnowledgeGenesis(ctx, &bad), types.ErrInvalidGenesis)
		})
	}
	require.ErrorIs(t, k.InitKnowledgeGenesis(ctx.WithBlockHeight(9), state), types.ErrInvalidGenesis)
	require.NoError(t, k.InitKnowledgeGenesis(ctx, state))
}

func TestKnowledgeGenesisRollback(t *testing.T) {
	k, ctx, _, _ := knowledgeFixture(t)
	state := populatedGenesis(t)
	cache, _ := ctx.CacheContext()
	require.NoError(t, k.InitKnowledgeGenesis(cache, state))
	require.ErrorIs(t, k.InitKnowledgeGenesis(cache, state), types.ErrInvalidGenesis)
	require.NoError(t, k.InitKnowledgeGenesis(ctx, state))
}

func TestKnowledgeGenesisCorruptStore(t *testing.T) {
	k, ctx, _, _ := knowledgeFixture(t)
	require.NoError(t, k.knowledge.Set(ctx, 2, []byte("unknown")))
	_, err := k.ExportKnowledgeGenesis(ctx)
	require.ErrorIs(t, err, types.ErrInvalidGenesis)
}
