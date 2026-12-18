package keeper

import (
	"context"
	"strconv"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func (k Keeper) LearningEvent(ctx context.Context, id string) (types.LearningEvent, error) {
	return k.events.Get(ctx, id)
}

// updateModelState implements the temporal guard and commits all records atomically.
func (k Keeper) updateModelState(ctx sdk.Context, m *types.MsgUpdateModelState) (uint64, error) {
	if err := types.ValidateUpdateModelState(m); err != nil {
		return 0, err
	}
	actor, err := k.checkAuthority(m.Authority)
	if err != nil {
		return 0, err
	}
	if ctx.BlockHeight() < 0 {
		return 0, types.ErrInvalidInput
	}
	cache, write := ctx.CacheContext()
	model, err := k.models.Get(cache, m.ModelId)
	if err != nil {
		return 0, err
	}
	if model.Status != types.ModelStatus_MODEL_STATUS_ACTIVE || model.ActiveVersion != m.ExpectedCurrentVersion {
		return 0, types.ErrVersionConflict
	}
	prev, err := k.ModelVersion(cache, m.ModelId, model.ActiveVersion)
	if err != nil {
		return 0, err
	}
	height := uint64(ctx.BlockHeight())
	if height < prev.CreatedHeight || prev.Version != model.ActiveVersion || prev.ModelId != m.ModelId {
		return 0, types.ErrVersionConflict
	}
	if err := types.ValidateHash(prev.StateRoot); err != nil {
		return 0, err
	}
	exists, err := k.events.Has(cache, m.EventId)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, types.ErrDuplicate
	}
	next := model.ActiveVersion + 1
	key := collections.Join(m.ModelId, next)
	exists, err = k.versions.Has(cache, key)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, types.ErrDuplicate
	}
	v := types.ModelVersion{ModelId: m.ModelId, Version: next, ParentVersion: prev.Version, ArtifactSha256: m.ArtifactSha256, ArtifactSizeBytes: m.ArtifactSizeBytes, ArtifactFormat: m.ArtifactFormat, ArtifactUri: m.ArtifactUri, StateRoot: m.NewStateRoot, CreatedHeight: height, CreatedBy: actor}
	event := types.LearningEvent{EventId: m.EventId, ModelId: m.ModelId, PreviousVersion: prev.Version, NewVersion: next, PreviousStateRoot: prev.StateRoot, NewStateRoot: m.NewStateRoot, DatasetCommitmentSha256: m.DatasetCommitmentSha256, CurriculumSha256: m.CurriculumSha256, ProvenanceSha256: m.ProvenanceSha256, RecordedHeight: height, Actor: actor}
	model.ActiveVersion = next
	if err := k.versions.Set(cache, key, v); err != nil {
		return 0, err
	}
	if err := k.events.Set(cache, m.EventId, event); err != nil {
		return 0, err
	}
	if err := k.models.Set(cache, m.ModelId, model); err != nil {
		return 0, err
	}
	cache.EventManager().EmitEvent(sdk.NewEvent("ai_model_updated", sdk.NewAttribute("model_id", m.ModelId), sdk.NewAttribute("event_id", m.EventId), sdk.NewAttribute("version", strconv.FormatUint(next, 10))))
	write()
	return next, nil
}
