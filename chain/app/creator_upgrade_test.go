package app

import (
	"context"
	"crypto/sha256"
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/stretchr/testify/require"

	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// Fork only the quiescent synthetic ABCI image. The operator's daemon has
// neither this store loader nor this handler.
func rehearseCreatorUpgrade(t *testing.T, image []byte, pin [32]byte, expected *pyramidtypes.ValidatedGenesis, step func(*App, int64) []byte) {
	t.Helper()
	const target int64 = 102
	plan := upgradetypes.Plan{Name: "creator-fixture-v1", Height: target}
	open := func(db dbm.DB, options ...func(*baseapp.BaseApp)) *App {
		return New(log.NewNopLogger(), db, true, simtestutil.AppOptionsMap{flags.FlagHome: t.TempDir()},
			append(options, baseapp.SetChainID(restoreChain))...)
	}
	view := func(a *App) sdk.Context {
		return a.NewUncachedContext(true, cmtproto.Header{Height: a.LastBlockHeight()})
	}
	clone := func(raw []byte, digest [32]byte) dbm.DB {
		db, err := restoreImage(raw, digest)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		return db
	}
	db := clone(image, pin)
	old := open(db)
	require.Equal(t, target-2, old.LastBlockHeight())
	require.NotContains(t, old.DefaultGenesis(), creator.ModuleName)
	require.NoError(t, old.UpgradeKeeper.ScheduleUpgrade(view(old), plan))
	pre := step(old, target-1)
	scheduled := recoveryImage(t, db)
	digest := sha256.Sum256(scheduled)

	run := func(restart bool) [][]byte {
		key := storetypes.NewKVStoreKey(creator.ModuleName)
		m := creator.AppModule{Store: creator.Store{Key: key}}
		mount := func(b *baseapp.BaseApp) { b.MountStores(key) }
		loader := baseapp.SetStoreLoader(func(ms storetypes.CommitMultiStore) error {
			return ms.LoadLatestVersionAndUpgrade(&storetypes.StoreUpgrades{Added: []string{key.Name()}})
		})
		calls := 0
		handler := func(ctx context.Context, p upgradetypes.Plan, vm module.VersionMap) (module.VersionMap, error) {
			calls++
			require.Equal(t, plan.Name, p.Name)
			require.Equal(t, target, p.Height)
			return m.Install(sdk.UnwrapSDKContext(ctx), target, vm)
		}
		copyDB := clone(scheduled, digest)
		a := open(copyDB, mount, loader)
		a.UpgradeKeeper.SetUpgradeHandler(plan.Name, handler)
		require.Equal(t, pre, a.LastCommitID().Hash)
		before, err := a.UpgradeKeeper.GetModuleVersionMap(view(a))
		require.NoError(t, err)
		require.NotContains(t, before, m.Name())
		hashes := [][]byte{step(a, target)}
		require.Equal(t, 1, calls)
		exported := m.ExportGenesis(view(a), a.AppCodec())
		require.Equal(t, m.DefaultGenesis(a.AppCodec()), exported)
		if restart {
			post := recoveryImage(t, copyDB)
			a = open(clone(post, sha256.Sum256(post)), mount)
			a.UpgradeKeeper.SetUpgradeHandler(plan.Name, handler)
			require.Equal(t, hashes[0], a.LastCommitID().Hash)
		}
		hashes = append(hashes, step(a, target+1), step(a, target+2))
		require.Equal(t, 1, calls)
		done, err := a.UpgradeKeeper.GetDoneHeight(view(a), plan.Name)
		require.NoError(t, err)
		require.Equal(t, target, done)
		versions, err := a.UpgradeKeeper.GetModuleVersionMap(view(a))
		require.NoError(t, err)
		before[m.Name()] = m.ConsensusVersion()
		require.Equal(t, before, versions)
		require.Equal(t, exported, m.ExportGenesis(view(a), a.AppCodec()))
		pyramid, _ := exportPyramidGenesis(t, a)
		assertProductionGenesisEquivalent(t, expected, pyramid)
		return hashes
	}
	require.Equal(t, run(false), run(true))
	t.Log("PASS creator upgrade at 102, version map, restart and equal AppHashes through 104")
}
