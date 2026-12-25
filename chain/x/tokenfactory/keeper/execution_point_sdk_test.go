package keeper

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"
)

func TestExecutionPointSDKLegacyInstallAndRollback(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()
	k, _, _, ctx, _ := open(t, db)
	k.authority = multiLaunchAuthority{}
	_, err := k.Register(ctx, alice, operation(71), "pitrone", "pitrone")
	require.NoError(t, err)
	ctx = ctx.WithBlockHeight(2)
	pin, err := k.ReviewLaunchIndexSource(ctx)
	require.NoError(t, err)
	require.NoError(t, k.InstallLaunchIndex(ctx, 2, pin))
	pin, err = k.ReviewExecutionPointSource(ctx)
	require.NoError(t, err)
	require.Error(t, k.InstallExecutionPoints(ctx, 2, "wrong"))
	require.Error(t, k.InstallExecutionPoints(ctx, 3, pin))
	require.Error(t, k.AuditExecutionPoints(ctx))
	child, _ := ctx.CacheContext()
	require.NoError(t, k.InstallExecutionPoints(child, 2, pin))
	require.NoError(t, k.AuditExecutionPoints(child))
	require.Error(t, k.AuditExecutionPoints(ctx))
	require.NoError(t, k.InstallExecutionPoints(ctx, 2, pin))
	require.Error(t, k.InstallExecutionPoints(ctx, 2, pin))
	require.NoError(t, k.AuditExecutionPoints(ctx))
	_, err = k.Register(ctx, alice, operation(72), "nova", "nova")
	require.NoError(t, err)
	require.NoError(t, k.AuditExecutionPoints(ctx))
	_, err = k.ReviewExecutionByHash(ctx, operation(71), 0)
	require.Error(t, err)
	// A legacy registration adds no signed points.
	for _, key := range []string{"point/extra", executionPointVersion} {
		damaged, _ := ctx.CacheContext()
		damaged.KVStore(k.key).Set([]byte(executionPointPrefix+key), []byte("fake"))
		require.Error(t, k.AuditExecutionPoints(damaged))
	}
	damaged, _ := ctx.CacheContext()
	damaged.KVStore(k.key).Delete([]byte(executionPointPrefix + executionPointVersion))
	require.Error(t, k.AuditExecutionPoints(damaged))
	require.NoError(t, k.AuditExecutionPoints(ctx))
}
