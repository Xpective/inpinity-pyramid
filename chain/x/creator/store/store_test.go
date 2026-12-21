package store

import (
	"encoding/json"
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/store/v2"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

const (
	owner = "1111111111111111111111111111111111111111"
	at    = lock.Year + 1
	now   = at + policy.Wait
)

func mount(t *testing.T, db dbm.DB) (Store, sdk.Context, storetypes.CommitMultiStore) {
	t.Helper()
	k := Store{Key: storetypes.NewKVStoreKey("creator_fixture")}
	ms := store.NewCommitMultiStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(k.Key, storetypes.StoreTypeIAVL, nil)
	require.NoError(t, ms.LoadLatestVersion())
	return k, sdk.NewContext(ms, cmtproto.Header{}, false, log.NewNopLogger()), ms
}

func encode(t *testing.T, g Genesis) []byte {
	t.Helper()
	raw, err := json.Marshal(g)
	require.NoError(t, err)
	return raw
}

func seed(t *testing.T) []byte {
	return encode(t, Genesis{
		Evidence: registry.Evidence{
			Now: 1, LastArchived: map[string]int64{}, Unavailable: map[string]bool{},
			Locks: map[string]lock.History{owner: {
				Owner: owner, Budget: 1000,
				Events: []lock.Event{{At: 1, Purpose: lock.Citizen, Amount: 1000}},
			}},
		},
		Registry: registry.Snapshot{Version: 1},
	})
}

func inputs() ([]registry.ClaimTx, []registry.Request) {
	txs := []registry.ClaimTx{{Height: 10, Time: at, Owner: owner, Messages: []claim.Message{
		{Slot: claim.Slot{Row: 2, Position: 1}},
		{Slot: claim.Slot{Row: 2, Position: 3}, Index: 1},
	}}}
	return txs, []registry.Request{{Caller: owner, Slot: 2, Name: "alpha", Cap: "100", Decimals: 6}}
}

func TestCreatorDiskReopen(t *testing.T) {
	dir := t.TempDir()
	db, err := dbm.NewGoLevelDB("fixture", dir, nil)
	require.NoError(t, err)
	k, ctx, ms := mount(t, db)
	require.NoError(t, k.InitGenesis(ctx, seed(t)))
	txs, req := inputs()
	require.NoError(t, k.Apply(ctx, at, txs, nil))
	ms.Commit()
	require.NoError(t, k.Apply(ctx, now, nil, req))
	id := ms.Commit()
	before, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	reopened, err := dbm.NewGoLevelDB("fixture", dir, nil)
	require.NoError(t, err)
	defer reopened.Close()
	k, ctx, ms = mount(t, reopened)
	require.Equal(t, id, ms.LastCommitID())
	after, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after)
	req[0].Slot, req[0].Name = 4, "second"
	require.Error(t, k.Apply(ctx, now, nil, req))
	require.Error(t, k.Apply(ctx, now, txs, nil))
}

func TestCreatorCacheRollback(t *testing.T) {
	k, ctx, ms := mount(t, dbm.NewMemDB())
	require.NoError(t, k.InitGenesis(ctx, seed(t)))
	ms.Commit()
	before, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	txs, req := inputs()
	bad := registry.Request{Caller: owner, Slot: 4, Name: "second", Cap: "50"}
	require.Error(t, k.Apply(ctx, now, txs, append(req, bad)))
	require.Error(t, k.Apply(ctx, now-1, txs, req))
	after, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.NoError(t, k.Apply(ctx, now, txs, req))
	g, err := k.load(ctx)
	require.NoError(t, err)
	require.Len(t, g.Registry.Projects, 1)
	require.Equal(t, uint64(2), g.Registry.ByDenom[g.Registry.ByOwner[owner]])
	require.Equal(t, "0", g.Registry.Projects[0].Charter.GrossMinted)
}

func TestCreatorMigrationAndIndexAudit(t *testing.T) {
	k, ctx, _ := mount(t, dbm.NewMemDB())
	require.NoError(t, k.InitGenesis(ctx, seed(t)))
	txs, req := inputs()
	require.NoError(t, k.Apply(ctx, now, txs, req))
	raw, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Error(t, k.InitGenesis(ctx, raw))
	g, err := k.load(ctx)
	require.NoError(t, err)
	g.Registry.Version = 1
	g.Registry.ByOwner, g.Registry.ByDenom = nil, nil
	var hash []byte
	for _, input := range [][]byte{raw, encode(t, g)} {
		dir := t.TempDir()
		db, err := dbm.NewGoLevelDB("migration", dir, nil)
		require.NoError(t, err)
		fresh, target, cms := mount(t, db)
		require.NoError(t, fresh.InitGenesis(target, input))
		got, err := fresh.ExportGenesis(target)
		require.NoError(t, err)
		require.Equal(t, raw, got)
		id := cms.Commit()
		require.NotEmpty(t, id.Hash)
		if hash != nil {
			require.Equal(t, hash, id.Hash)
		}
		hash = id.Hash
		require.NoError(t, db.Close())

		reopened, err := dbm.NewGoLevelDB("migration", dir, nil)
		require.NoError(t, err)
		fresh, target, cms = mount(t, reopened)
		require.Equal(t, id, cms.LastCommitID())
		require.Error(t, fresh.InitGenesis(target, input))
		got, err = fresh.ExportGenesis(target)
		require.NoError(t, err)
		require.Equal(t, raw, got)
		require.NoError(t, reopened.Close())
	}
	g.Registry.Version = 99
	other, target, _ := mount(t, dbm.NewMemDB())
	require.Error(t, other.InitGenesis(target, encode(t, g)))
	require.Error(t, other.InitGenesis(target, append(raw, ' ')))
	require.NoError(t, other.InitGenesis(target, raw))
	target.KVStore(other.Key).Set([]byte(claimsKey), []byte("{}"))
	_, err = other.ExportGenesis(target)
	require.ErrorContains(t, err, "claim index mismatch")
	require.Error(t, other.Apply(target, now, nil, req))
}
