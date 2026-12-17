package keeper_test

import (
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
)

func TestAuditGenesisReadOnlyAndReportsValidatedIdentity(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))

	before, err := k.ExportGenesis(ctx)
	require.NoError(t, err)

	report, err := k.AuditGenesis(ctx)
	require.NoError(t, err)
	require.NotNil(t, report)
	require.Equal(t, uint32(1), report.SchemaVersion)
	require.Equal(t, uint64(2), report.CompleteRows)
	require.Equal(t, uint64(4), report.SlotCount)
	require.Equal(t, uint64(3), report.PiDigitsLength)
	require.Equal(t, uint64(3), report.PhiDigitsLength)

	piHash := sha256.Sum256([]byte("141"))
	phiHash := sha256.Sum256([]byte("618"))
	require.Equal(t, piHash, report.PiDigitsSHA256)
	require.Equal(t, phiHash, report.PhiDigitsSHA256)
	require.Equal(t, before.GenesisSlotRoot, report.GenesisSlotRoot[:])

	require.Equal(t, []string{
		"canonical_state_complete",
		"genesis_schema_valid",
		"pi_digits_ascii_and_length_valid",
		"phi_digits_ascii_and_length_valid",
		"pi_sha256_computed",
		"phi_sha256_computed",
		"geometry_valid",
		"genesis_root_recomputed_and_matches",
	}, report.Checks)
	require.Equal(t, "DRAFT_NOT_FROZEN", report.MerkleStatus)

	repeatedReport, err := k.AuditGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, report, repeatedReport, "audit report must be deterministic")

	after, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after, "audit must not mutate canonical state")
}

func TestAuditGenesisRejectsUninitializedAndIncompleteState(t *testing.T) {
	ctx, k := newFixture(t)
	_, err := k.AuditGenesis(ctx)
	require.ErrorIs(t, err, keeper.ErrGenesisNotInitialized)

	require.NoError(t, k.PiDigits.Set(ctx, []byte("141")))
	_, err = k.AuditGenesis(ctx)
	require.ErrorIs(t, err, keeper.ErrIncompleteGenesisState)
}

func TestAuditGenesisRejectsCorruptedDigitsAndRoot(t *testing.T) {
	t.Run("changed decimal digit", func(t *testing.T) {
		ctx, k := newFixture(t)
		require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
		require.NoError(t, k.PiDigits.Set(ctx, []byte("142")))

		_, err := k.AuditGenesis(ctx)
		require.Error(t, err)
		require.ErrorContains(t, err, "genesis slot root mismatch")
	})

	t.Run("non-ASCII decimal digit", func(t *testing.T) {
		ctx, k := newFixture(t)
		require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
		require.NoError(t, k.PiDigits.Set(ctx, []byte("14x")))

		_, err := k.AuditGenesis(ctx)
		require.Error(t, err)
		require.ErrorContains(t, err, "non-ASCII decimal digit")
		require.NotContains(t, err.Error(), "14x", "audit errors must not expose stored digit contents")
	})

	t.Run("malformed root", func(t *testing.T) {
		ctx, k := newFixture(t)
		require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
		require.NoError(t, k.GenesisSlotRoot.Set(ctx, []byte{1, 2, 3}))

		_, err := k.AuditGenesis(ctx)
		require.Error(t, err)
		require.ErrorContains(t, err, "Merkle root must contain 32 bytes")
	})
}
