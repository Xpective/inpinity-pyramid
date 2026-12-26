package app

import (
	"encoding/binary"
	"encoding/json"
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/store/v2"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func TestNativeFlowDurableHeadCutover(t *testing.T) {
	legacy, err := parseNativeFlowHead(binary.BigEndian.AppendUint64(nil, 256))
	require.NoError(t, err)
	require.Equal(t, uint64(256), legacy.cursor)
	require.Equal(t, nativeLegacyFlowKey(256), legacy.key(256))
	head := nativeFlowHeadState{cursor: 257, durableFrom: 257}
	decoded, err := parseNativeFlowHead(head.bytes())
	require.NoError(t, err)
	require.Equal(t, head, decoded)
	require.Equal(t, nativeLegacyFlowKey(256), decoded.key(256))
	require.Equal(t, nativeFlowKey(257), decoded.key(257))
	require.NotEqual(t, nativeFlowKey(1), nativeFlowKey(257))
	for _, bad := range [][]byte{nil, make([]byte, 9), make([]byte, 16),
		(nativeFlowHeadState{cursor: 256, durableFrom: 257}).bytes()} {
		_, err := parseNativeFlowHead(bad)
		require.Error(t, err)
	}
}

// Exercise the observer's actual SDK store and cache, not a bank transfer.
// This demonstrates retention and restart only, not complete write coverage.
func TestNativeFlowDurableStoreRestart(t *testing.T) {
	dir := t.TempDir()
	open := func() (dbm.DB, storetypes.CommitMultiStore, sdk.Context, *storetypes.KVStoreKey) {
		t.Helper()
		db, err := dbm.NewGoLevelDB("flow-durable", dir, nil)
		require.NoError(t, err)
		key := storetypes.NewKVStoreKey(jointMovementStore)
		ms := store.NewCommitMultiStore(db, log.NewNopLogger())
		ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, nil)
		require.NoError(t, ms.LoadLatestVersion())
		ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: nativeReleaseNetwork, Height: 10}, false, log.NewNopLogger())
		return db, ms, ctx, key
	}
	db, ms, ctx, key := open()
	// Simulate an existing legacy head and its last ring row.
	legacy := []byte("legacy-retained")
	ctx.KVStore(key).Set(nativeLegacyFlowKey(256), legacy)
	ctx.KVStore(key).Set([]byte(nativeFlowHead), binary.BigEndian.AppendUint64(nil, 256))
	appendRow := func(c sdk.Context, k *storetypes.KVStoreKey) {
		t.Helper()
		s := nativeCustodyStores{movements: k}
		from, to := sdk.AccAddress(make([]byte, 20)), sdk.AccAddress(append([]byte{1}, make([]byte, 19)...))
		_, err := s.observeFlow(sdk.WrapSDKContext(c), from, to, sdk.NewCoins(sdk.NewInt64Coin("uinpi", 1)))
		require.NoError(t, err)
	}
	// Cross the old capacity without an external archive or cursor advance.
	for i := 1; i <= 257; i++ {
		appendRow(ctx, key)
		if i >= 255 {
			head, err := parseNativeFlowHead(ctx.KVStore(key).Get([]byte(nativeFlowHead)))
			require.NoError(t, err)
			require.Equal(t, uint64(256+i), head.cursor)
			require.Equal(t, uint64(257), head.durableFrom)
		}
	}
	cache, _ := ctx.CacheContext()
	appendRow(cache, key)
	require.True(t, cache.KVStore(key).Has(nativeFlowKey(514)))
	require.False(t, ctx.KVStore(key).Has(nativeFlowKey(514)))
	id := ms.Commit()
	require.NoError(t, db.Close())

	db, ms, ctx, key = open()
	defer db.Close()
	require.Equal(t, id, ms.LastCommitID())
	head, err := parseNativeFlowHead(ctx.KVStore(key).Get([]byte(nativeFlowHead)))
	require.NoError(t, err)
	require.Equal(t, nativeFlowHeadState{cursor: 513, durableFrom: 257}, head)
	require.Equal(t, legacy, ctx.KVStore(key).Get(head.key(256)))
	for seq := uint64(257); seq <= head.cursor; seq++ {
		var row nativeFlowRow
		require.NoError(t, json.Unmarshal(ctx.KVStore(key).Get(head.key(seq)), &row))
		require.Equal(t, seq, row.Sequence)
		require.Equal(t, "1", row.Units)
	}
	appendRow(ctx.WithBlockHeight(11), key)
	require.True(t, ctx.KVStore(key).Has(nativeFlowKey(514)))
	require.True(t, ctx.KVStore(key).Has(nativeFlowKey(257)))
}
