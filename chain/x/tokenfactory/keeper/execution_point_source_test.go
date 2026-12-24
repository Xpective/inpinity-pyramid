package keeper

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"
)

func TestExecutionPointSourceReviewOnly(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()
	k, _, _, ctx, _ := open(t, db)
	k.authority = multiLaunchAuthority{}
	_, err := k.Register(ctx, alice, operation(71), "pitrone", "pitrone")
	require.NoError(t, err)
	_, err = k.ReviewExecutionPointSource(ctx)
	require.Error(t, err)
	ctx = ctx.WithBlockHeight(2)
	launchPin, err := k.ReviewLaunchIndexSource(ctx)
	require.NoError(t, err)
	require.NoError(t, k.InstallLaunchIndex(ctx, 2, launchPin))

	before, rows, err := k.executionPointSource(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, before)
	require.Equal(t, map[string]string{executionPointVersion: executionPointMarkerValue}, rows)
	again, err := k.ReviewExecutionPointSource(ctx)
	require.NoError(t, err)
	require.Equal(t, before, again)

	kv := ctx.KVStore(k.key)
	it := kv.Iterator([]byte(executionPointPrefix), []byte(executionPointEnd))
	require.False(t, it.Valid())
	require.NoError(t, it.Close())

	// An unrelated primary receipt must change the source pin even if
	// the legacy receipt has no signed position and adds no point key.
	_, err = k.Register(ctx, alice, operation(72), "nova", "nova")
	require.NoError(t, err)
	after, rows, err := k.executionPointSource(ctx)
	require.NoError(t, err)
	require.NotEqual(t, before, after)
	require.Len(t, rows, 1)
	require.NoError(t, k.AuditLaunchIndex(ctx))

	damaged, _ := ctx.CacheContext()
	damaged.KVStore(k.key).Delete(receiptKey(operation(71)))
	_, err = k.ReviewExecutionPointSource(damaged)
	require.Error(t, err)
	require.NoError(t, k.AuditLaunchIndex(ctx))
}
