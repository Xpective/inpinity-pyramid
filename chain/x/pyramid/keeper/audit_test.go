package keeper_test

import (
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
	require.Len(t, report.Checks, 8)
	require.Equal(t, "DRAFT_NOT_FROZEN", report.MerkleStatus)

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
	t.Run("corrupted digits", func(t *testing.T) {
		ctx, k := newFixture(t)
		require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
		require.NoError(t, k.PiDigits.Set(ctx, []byte("142")))
		_, err := k.AuditGenesis(ctx)
		require.Error(t, err)
	})

	t.Run("malformed root", func(t *testing.T) {
		ctx, k := newFixture(t)
		require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
		require.NoError(t, k.GenesisSlotRoot.Set(ctx, []byte{1, 2, 3}))
		_, err := k.AuditGenesis(ctx)
		require.Error(t, err)
	})
}
