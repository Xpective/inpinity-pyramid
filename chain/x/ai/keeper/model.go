package keeper

import (
	"context"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func (k Keeper) Model(ctx context.Context, id string) (types.Model, error) {
	return k.models.Get(ctx, id)
}

func (k Keeper) ModelVersion(ctx context.Context, id string, version uint64) (types.ModelVersion, error) {
	return k.versions.Get(ctx, collections.Join(id, version))
}

func (k Keeper) registerModel(ctx sdk.Context, m *types.MsgRegisterModel) error {
	if err := types.ValidateRegisterModel(m); err != nil {
		return err
	}
	actor, err := k.checkAuthority(m.Authority)
	if err != nil {
		return err
	}
	if ctx.BlockHeight() < 0 {
		return types.ErrInvalidInput
	}
	cache, write := ctx.CacheContext()
	exists, err := k.models.Has(cache, m.ModelId)
	if err != nil {
		return err
	}
	if exists {
		return types.ErrDuplicate
	}
	key := collections.Join(m.ModelId, uint64(1))
	exists, err = k.versions.Has(cache, key)
	if err != nil {
		return err
	}
	if exists {
		return types.ErrDuplicate
	}
	height := uint64(ctx.BlockHeight())
	model := types.Model{ModelId: m.ModelId, Name: m.Name, ActiveVersion: 1, Status: types.ModelStatus_MODEL_STATUS_ACTIVE, RegisteredHeight: height, RegisteredBy: actor}
	version := types.ModelVersion{ModelId: m.ModelId, Version: 1, ArtifactSha256: m.ArtifactSha256, ArtifactSizeBytes: m.ArtifactSizeBytes, ArtifactFormat: m.ArtifactFormat, ArtifactUri: m.ArtifactUri, StateRoot: m.StateRoot, CreatedHeight: height, CreatedBy: actor}
	if err := k.versions.Set(cache, key, version); err != nil {
		return err
	}
	if err := k.models.Set(cache, m.ModelId, model); err != nil {
		return err
	}
	cache.EventManager().EmitEvent(sdk.NewEvent("ai_model_registered", sdk.NewAttribute("model_id", m.ModelId), sdk.NewAttribute("version", "1")))
	write()
	return nil
}
