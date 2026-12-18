package types

import "fmt"

// DefaultGenesis returns the empty initial AI state.
func DefaultGenesis() *GenesisState {
	return &GenesisState{SchemaVersion: GenesisSchemaVersion}
}

// ValidateGenesis currently permits only empty bootstrap state.
// Nonempty import/export must be implemented with full lineage validation before app wiring.
func ValidateGenesis(g *GenesisState) error {
	if g == nil || g.SchemaVersion != GenesisSchemaVersion {
		return fmt.Errorf("%w: unsupported schema", ErrInvalidGenesis)
	}
	if len(g.Models) != 0 || len(g.ModelVersions) != 0 || len(g.DatasetCommitments) != 0 || len(g.Curriculums) != 0 || len(g.LearningEvents) != 0 {
		return fmt.Errorf("%w: nonempty import not implemented", ErrInvalidGenesis)
	}
	return nil
}
