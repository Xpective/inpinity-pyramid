package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadSlotSnapshotIsolation(t *testing.T) {
	ctx, k := newFixture(t)
	_, err := k.ReadSlotSnapshot(ctx)
	require.Error(t, err)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
	first, err := k.ReadSlotSnapshot(ctx)
	require.NoError(t, err)
	d, err := first.Descriptor()
	require.NoError(t, err)
	require.Equal(t, uint64(4), d.Count)
	first.Pi[0] = '9'
	first.Phi[0] = '9'
	first.Root[0] ^= 1
	second, err := k.ReadSlotSnapshot(ctx)
	require.NoError(t, err)
	again, err := second.Descriptor()
	require.NoError(t, err)
	require.Equal(t, d, again)
}
