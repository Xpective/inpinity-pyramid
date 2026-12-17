package keeper

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// GenesisAuditReport is a deterministic, read-only summary of canonical
// Pyramid Genesis validation. It intentionally contains no timestamps.
type GenesisAuditReport struct {
	SchemaVersion  uint32
	CompleteRows   uint64
	SlotCount      uint64
	PiDigitsLength uint64
	PhiDigitsLength uint64
	PiDigitsSHA256  [sha256.Size]byte
	PhiDigitsSHA256 [sha256.Size]byte
	GenesisSlotRoot [sha256.Size]byte
	Checks          []string
	MerkleStatus    string
}

// AuditGenesis re-reads canonical keeper state and validates its complete
// exported representation. It never writes, repairs, or normalizes state.
// The root calculation uses the existing draft Merkle implementation.
func (k Keeper) AuditGenesis(ctx context.Context) (*GenesisAuditReport, error) {
	exported, err := k.ExportGenesis(ctx)
	if err != nil {
		return nil, fmt.Errorf("audit Pyramid Genesis: %w", err)
	}

	validated, err := types.ValidateGenesisState(exported)
	if err != nil {
		return nil, fmt.Errorf("audit Pyramid Genesis validation: %w", err)
	}

	piHash := sha256.Sum256(validated.PiDigits)
	phiHash := sha256.Sum256(validated.PhiDigits)
	var root [sha256.Size]byte
	copy(root[:], validated.GenesisSlotRoot[:])

	return &GenesisAuditReport{
		SchemaVersion:   exported.SchemaVersion,
		CompleteRows:    validated.CompleteRows,
		SlotCount:       validated.SlotCount,
		PiDigitsLength:  uint64(len(validated.PiDigits)),
		PhiDigitsLength: uint64(len(validated.PhiDigits)),
		PiDigitsSHA256:  piHash,
		PhiDigitsSHA256: phiHash,
		GenesisSlotRoot: root,
		Checks: []string{
			"canonical_state_complete",
			"genesis_schema_valid",
			"pi_digits_ascii_and_length_valid",
			"phi_digits_ascii_and_length_valid",
			"pi_sha256_valid",
			"phi_sha256_valid",
			"geometry_valid",
			"genesis_root_recomputed_and_matches",
		},
		MerkleStatus: "DRAFT_NOT_FROZEN",
	}, nil
}
