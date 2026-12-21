package app

import (
	"crypto/sha256"
	"encoding/json"
	"strings"
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/store/v2"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
	creatorstore "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
)

// Exercise both stores in one isolated multistore, without changing app wiring.
func TestCreatorPyramidIsolation(t *testing.T) {
	genesis, expected := loadProductionGenesis(t)
	db := dbm.NewMemDB()
	defer db.Close()
	ms := store.NewCommitMultiStore(db, log.NewNopLogger())
	// Let the multistore allocate a separate database prefix for each IAVL tree.
	pyramidKey := storetypes.NewKVStoreKey("pyramid")
	creator := creatorstore.Store{Key: storetypes.NewKVStoreKey("creator_fixture")}
	ms.MountStoreWithDB(pyramidKey, storetypes.StoreTypeIAVL, nil)
	ms.MountStoreWithDB(creator.Key, storetypes.StoreTypeIAVL, nil)
	require.NoError(t, ms.LoadLatestVersion())
	ctx := sdk.NewContext(ms, cmtproto.Header{}, false, log.NewNopLogger())
	pyramid := keeper.NewKeeper(runtime.NewKVStoreService(pyramidKey))
	require.NoError(t, pyramid.InitGenesis(ctx, genesis))

	account := strings.Repeat("a", 40)
	raw, err := json.Marshal(creatorstore.Genesis{
		Registry: registry.Snapshot{Version: 1},
		Evidence: registry.Evidence{
			Now: 1, LastArchived: map[string]int64{}, Unavailable: map[string]bool{},
			Locks: map[string]lock.History{account: {
				Owner: account, Budget: 1000,
				Events: []lock.Event{{At: 1, Purpose: lock.Citizen, Amount: 1000}},
			}},
		},
	})
	require.NoError(t, err)
	require.NoError(t, creator.InitGenesis(ctx, raw))
	first := ms.Commit()
	at := lock.Year + 1
	tx := registry.ClaimTx{Height: 2, Time: at, Owner: account, Messages: []claim.Message{
		{Slot: claim.Slot{Row: 1000, Position: 1999}},
	}}
	require.NoError(t, creator.Apply(ctx, at, []registry.ClaimTx{tx}, nil))
	second := ms.Commit()
	req := registry.Request{Caller: account, Slot: 1_000_000, Name: "alpha", Cap: "100"}
	require.NoError(t, creator.Apply(ctx, at+policy.Wait, nil, []registry.Request{req}))
	third := ms.Commit()
	require.NotEqual(t, first.Hash, second.Hash)
	require.NotEqual(t, second.Hash, third.Hash)
	// Compare with the validated Git inputs, independently of the store export.
	audit, err := pyramid.AuditGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, sha256.Sum256(expected.PiDigits), audit.PiDigitsSHA256)
	require.Equal(t, sha256.Sum256(expected.PhiDigits), audit.PhiDigitsSHA256)
	require.Equal(t, expected.GenesisSlotRoot[:], audit.GenesisSlotRoot[:])
	require.Equal(t, expected.SlotCount, audit.SlotCount)
	require.Equal(t, expected.CompleteRows, audit.CompleteRows)
	require.Equal(t, third, ms.LastCommitID())
	exported, err := pyramid.ExportGenesis(ctx)
	require.NoError(t, err)
	assertProductionGenesisEquivalent(t, expected, exported)
}
