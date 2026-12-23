//go:build ai_knowledge_tx

package keeper

import (
	"bytes"
	"fmt"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// The staged codec supports the four maps currently owned by the keeper.
const maxGenesisRows = 100000

type versionKey struct {
	id string
	n  uint64
}

func badGenesis(reason string) error {
	return fmt.Errorf("%w: %s", types.ErrInvalidGenesis, reason)
}

// ValidateKnowledgeGenesis accepts histories reachable under one fixed authority.
// Original heights are preserved. Height resets require a separate migration.
func (k Keeper) ValidateKnowledgeGenesis(ctx sdk.Context, state *types.KnowledgeGenesis) error {
	if state == nil || state.Registry == nil || ctx.BlockHeight() < 0 {
		return badGenesis("missing registry or invalid height")
	}
	g := state.Registry
	if g.SchemaVersion != types.GenesisSchemaVersion || len(g.DatasetCommitments) != 0 || len(g.Curriculums) != 0 {
		return badGenesis("unsupported schema or unimplemented registry")
	}
	if len(g.Models)+len(g.ModelVersions)+len(g.LearningEvents) > maxGenesisRows {
		return badGenesis("row limit exceeded")
	}
	actor, err := k.addressCodec.BytesToString(k.authority)
	if err != nil {
		return badGenesis("invalid authority")
	}
	height := uint64(ctx.BlockHeight())
	models := make(map[string]*types.Model)
	versions := make(map[versionKey]*types.ModelVersion)
	remaining := len(g.ModelVersions)
	for _, m := range g.Models {
		if m == nil || m.Status != types.ModelStatus_MODEL_STATUS_ACTIVE || m.RegisteredBy != actor ||
			m.RegisteredHeight > height || m.ActiveVersion == 0 || m.ActiveVersion > uint64(remaining) ||
			models[m.ModelId] != nil || types.ValidateID(m.ModelId) != nil {
			return badGenesis("invalid model or version count")
		}
		remaining -= int(m.ActiveVersion)
		models[m.ModelId] = m
	}
	if remaining != 0 || len(g.LearningEvents) != len(g.ModelVersions)-len(g.Models) {
		return badGenesis("incomplete history")
	}
	// Unique versions in 1..active and exact total cardinality imply no gaps.
	for _, v := range g.ModelVersions {
		if v == nil {
			return badGenesis("nil version")
		}
		m := models[v.ModelId]
		key := versionKey{v.ModelId, v.Version}
		if m == nil || v.Version == 0 || v.Version > m.ActiveVersion || v.ParentVersion != v.Version-1 ||
			versions[key] != nil || v.CreatedBy != actor || v.CreatedHeight > height ||
			types.ValidateArtifact(v.ArtifactSha256, v.ArtifactSizeBytes, v.ArtifactFormat, v.ArtifactUri, v.StateRoot) != nil {
			return badGenesis("invalid version")
		}
		if v.Version == 1 {
			msg := &types.MsgRegisterModel{
				ModelId: m.ModelId, Name: m.Name, ArtifactSha256: v.ArtifactSha256,
				ArtifactSizeBytes: v.ArtifactSizeBytes, ArtifactFormat: v.ArtifactFormat,
				ArtifactUri: v.ArtifactUri, StateRoot: v.StateRoot,
			}
			if m.RegisteredHeight != v.CreatedHeight || types.ValidateRegisterModel(msg) != nil {
				return badGenesis("invalid registration")
			}
		}
		versions[key] = v
	}
	ids := make(map[string]bool)
	transitions := make(map[versionKey]bool)
	for _, e := range g.LearningEvents {
		if e == nil || e.NewVersion < 2 || e.PreviousVersion != e.NewVersion-1 {
			return badGenesis("invalid event versions")
		}
		key := versionKey{e.ModelId, e.NewVersion}
		prev, next := versions[versionKey{e.ModelId, e.PreviousVersion}], versions[key]
		if prev == nil || next == nil || ids[e.EventId] || transitions[key] || e.Actor != actor ||
			types.ValidateID(e.EventId) != nil || e.RecordedHeight != next.CreatedHeight ||
			prev.CreatedHeight > next.CreatedHeight || !bytes.Equal(e.PreviousStateRoot, prev.StateRoot) ||
			!bytes.Equal(e.NewStateRoot, next.StateRoot) || types.ValidateHash(e.DatasetCommitmentSha256) != nil ||
			types.ValidateHash(e.CurriculumSha256) != nil || types.ValidateHash(e.ProvenanceSha256) != nil {
			return badGenesis("invalid learning transition")
		}
		ids[e.EventId], transitions[key] = true, true
	}
	if r := state.Knowledge; r != nil {
		if r.Version != 1 || r.RegisteredHeight < 0 || r.RegisteredHeight > ctx.BlockHeight() ||
			r.Authority != actor || len(r.Receipt) > maxReceipt {
			return badGenesis("invalid receipt metadata")
		}
		if _, err := commitment.VerifyReceipt(bytes.NewReader(r.Receipt)); err != nil {
			return badGenesis("invalid receipt bytes")
		}
	}
	return nil
}

// ExportKnowledgeGenesis walks the encoded keys in deterministic store order.
func (k Keeper) ExportKnowledgeGenesis(ctx sdk.Context) (*types.KnowledgeGenesis, error) {
	if err := k.rejectPrivateGenomeExport(ctx); err != nil { return nil, err }
	// Never silently omit the isolated checkpoint candidate from the old codec.
	if err := k.checkpoints.Walk(ctx, nil, func(_ uint64, _ []byte) (bool, error) {
		return true, badGenesis("checkpoint export requires a versioned codec")
	}); err != nil {
		return nil, err
	}
	return k.exportLegacyKnowledgeGenesis(ctx)
}

// Only the versioned combined codec may call this helper with checkpoints present.
func (k Keeper) exportLegacyKnowledgeGenesis(ctx sdk.Context) (*types.KnowledgeGenesis, error) {
	// Never silently omit the new policy namespace from any existing codec.
	if err := k.rejectPolicyExport(ctx); err != nil { return nil, err }
	return k.projectLegacyKnowledgeGenesis(ctx)
}

// Only the complete policy-aware archive may project this namespace
// without the policy exclusion guard.
func (k Keeper) projectLegacyKnowledgeGenesis(ctx sdk.Context) (*types.KnowledgeGenesis,error) {
	g := types.DefaultGenesis()
	state := &types.KnowledgeGenesis{Registry: g}
	rows := 0
	if err := k.models.Walk(ctx, nil, func(id string, m types.Model) (bool, error) {
		rows++
		if rows > maxGenesisRows || id != m.ModelId {
			return true, badGenesis("invalid model store")
		}
		g.Models = append(g.Models, &m)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.versions.Walk(ctx, nil, func(key collections.Pair[string, uint64], v types.ModelVersion) (bool, error) {
		rows++
		if rows > maxGenesisRows || key.K1() != v.ModelId || key.K2() != v.Version {
			return true, badGenesis("invalid version store")
		}
		g.ModelVersions = append(g.ModelVersions, &v)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.events.Walk(ctx, nil, func(id string, e types.LearningEvent) (bool, error) {
		rows++
		if rows > maxGenesisRows || id != e.EventId {
			return true, badGenesis("invalid event store")
		}
		g.LearningEvents = append(g.LearningEvents, &e)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.knowledge.Walk(ctx, nil, func(version uint64, _ []byte) (bool, error) {
		if version != 1 {
			return true, badGenesis("unknown receipt version")
		}
		r, err := k.KnowledgeReceipt(ctx, version)
		if err != nil {
			return true, err
		}
		state.Knowledge = &types.GenesisReceipt{
			Version: version, RegisteredHeight: r.Height, Authority: r.Authority, Receipt: []byte(r.Receipt),
		}
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.ValidateKnowledgeGenesis(ctx, state); err != nil {
		return nil, err
	}
	return state, nil
}

// InitKnowledgeGenesis restores without emitting synthetic training events.
func (k Keeper) InitKnowledgeGenesis(ctx sdk.Context, state *types.KnowledgeGenesis) error {
	if err := k.ValidateKnowledgeGenesis(ctx, state); err != nil {
		return err
	}
	cache, write := ctx.CacheContext()
	current, err := k.ExportKnowledgeGenesis(cache)
	if err != nil {
		return err
	}
	if len(current.Registry.Models) != 0 || current.Knowledge != nil {
		return badGenesis("destination already populated")
	}
	for _, m := range state.Registry.Models {
		if err := k.models.Set(cache, m.ModelId, *m); err != nil {
			return err
		}
	}
	for _, v := range state.Registry.ModelVersions {
		if err := k.versions.Set(cache, collections.Join(v.ModelId, v.Version), *v); err != nil {
			return err
		}
	}
	for _, e := range state.Registry.LearningEvents {
		if err := k.events.Set(cache, e.EventId, *e); err != nil {
			return err
		}
	}
	if r := state.Knowledge; r != nil {
		if err := k.registerKnowledge(cache.WithBlockHeight(r.RegisteredHeight), r.Authority, 0, r.Receipt); err != nil {
			return err
		}
	}
	write()
	return nil
}
