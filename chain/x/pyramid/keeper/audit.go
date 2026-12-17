package keeper

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// GenesisAuditReport is a deterministic, read-only summary of canonical
// Pyramid Genesis validation. It intentionally contains no timestamps.
// The digest fields are computed from canonical stored bytes; they are not
// compared with a separately persisted reference digest.
type GenesisAuditReport struct {
	SchemaVersion   uint32
	CompleteRows    uint64
	SlotCount       uint64
	PiDigitsLength  uint64
	PhiDigitsLength uint64
	PiDigitsSHA256  [sha256.Size]byte
	PhiDigitsSHA256 [sha256.Size]byte
	GenesisSlotRoot [sha256.Size]byte
	Checks          []string
	MerkleStatus    string
}

// AuditGenesis re-reads canonical keeper state and validates its complete
// exported representation. ExportGenesis performs the full validation,
// including digit constraints, geometry, digest consistency, and root
// recomputation. This method reuses that validated result and does not repeat
// the expensive Genesis root calculation. It never writes, repairs, or
// normalizes state. The root algorithm remains a draft.
func (k Keeper) AuditGenesis(ctx context.Context) (*GenesisAuditReport, error) {
	exported, err := k.ExportGenesis(ctx)
	if err != nil {
		return nil, fmt.Errorf("audit Pyramid Genesis: %w", err)
	}

	var piHash, phiHash, root [sha256.Size]byte
	copy(piHash[:], exported.PiDigitsSha256)
	copy(phiHash[:], exported.PhiDigitsSha256)
	copy(root[:], exported.GenesisSlotRoot)

	return &GenesisAuditReport{
		SchemaVersion:   exported.SchemaVersion,
		CompleteRows:    exported.GenesisCompleteRows,
		SlotCount:       exported.GenesisSlotCount,
		PiDigitsLength:  exported.PiDigitsUncompressedLength,
		PhiDigitsLength: exported.PhiDigitsUncompressedLength,
		PiDigitsSHA256:  piHash,
		PhiDigitsSHA256: phiHash,
		GenesisSlotRoot: root,
		Checks: []string{
			"canonical_state_complete",
			"genesis_schema_valid",
			"pi_digits_ascii_and_length_valid",
			"phi_digits_ascii_and_length_valid",
			"pi_sha256_computed",
			"phi_sha256_computed",
			"geometry_valid",
			"genesis_root_recomputed_and_matches",
		},
		MerkleStatus: "DRAFT_NOT_FROZEN",
	}, nil
}
