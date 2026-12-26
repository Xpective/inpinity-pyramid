//go:build rarity_service

package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/store/v2"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func readJointArchivePage(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 8193))
	if err != nil || len(raw) > 8192 {
		return nil, fmt.Errorf("unreadable or oversized archived movement page")
	}
	return raw, nil
}

// Restore only the movement namespace to a dedicated empty store. The
// independently proven head and expected transfers come from the host.
// Stage the exact bytes being checked so no second file read is needed.
func restoreJointArchive(ctx sdk.Context, key *storetypes.KVStoreKey, head []byte, expected []jointMovement, read func(uint64) ([]byte, error)) error {
	it := ctx.KVStore(key).Iterator(nil, nil)
	occupied := it.Valid()
	if err := it.Close(); err != nil {
		return err
	}
	if occupied {
		return fmt.Errorf("movement restore target is not empty")
	}
	cache, publish := ctx.CacheContext()
	target := cache.KVStore(key)
	err := replayJointPages(head, expected, func(n uint64) ([]byte, error) {
		raw, err := read(n)
		if err != nil {
			return nil, err
		}
		if len(raw) == 0 || len(raw) > 8192 {
			return nil, fmt.Errorf("invalid movement restore page size")
		}
		raw = bytes.Clone(raw)
		target.Set(jointPageKey(n), raw)
		return raw, nil
	})
	if err != nil {
		return err
	}
	target.Set([]byte("movements"), bytes.Clone(head))
	publish()
	return nil
}

func checkJointRestore(t *testing.T, h int64, head []byte, expected []jointMovement, read func(uint64) ([]byte, error)) {
	t.Helper()
	dir := t.TempDir()
	open := func() (dbm.DB, storetypes.CommitMultiStore, sdk.Context, *storetypes.KVStoreKey) {
		db, err := dbm.NewGoLevelDB("journal-restore", dir, nil)
		require.NoError(t, err)
		key := storetypes.NewKVStoreKey(jointMovementStore)
		ms := store.NewCommitMultiStore(db, log.NewNopLogger())
		ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, nil)
		require.NoError(t, ms.LoadLatestVersion())
		ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: nativeReleaseNetwork, Height: h}, false, log.NewNopLogger())
		return db, ms, ctx, key
	}
	db, ms, ctx, key := open()
	last := uint64((len(expected)+jointPageSize-1)/jointPageSize)
	for _, fault := range []string{"missing", "substituted", "truncated", "oversized", "wrong head"} {
		anchor := head
		if fault == "wrong head" {
			anchor = bytes.Clone(head)
			anchor[len(anchor)-3] ^= 1
		}
		err := restoreJointArchive(ctx, key, anchor, expected, func(n uint64) ([]byte, error) {
			if n != last {
				return read(n)
			}
			switch fault {
			case "missing":
				return nil, os.ErrNotExist
			case "substituted":
				return read(1)
			case "truncated":
				return []byte("{"), nil
			case "oversized":
				return make([]byte, 8193), nil
			}
			return read(n)
		})
		require.Error(t, err, fault)
		require.False(t, ctx.KVStore(key).Has(jointPageKey(1)), fault)
		require.False(t, ctx.KVStore(key).Has([]byte("movements")), fault)
	}
	require.NoError(t, restoreJointArchive(ctx, key, head, expected, read))
	id := ms.Commit()
	require.NoError(t, db.Close())
	db, ms, ctx, key = open()
	defer db.Close()
	require.Equal(t, id, ms.LastCommitID())
	require.ErrorContains(t, restoreJointArchive(ctx, key, head, expected, read), "not empty")
	require.Equal(t, head, ctx.KVStore(key).Get([]byte("movements")))
	require.NoError(t, replayJointPages(head, expected, func(n uint64) ([]byte, error) {
		return ctx.KVStore(key).Get(jointPageKey(n)), nil
	}))
	// Test continuation across another page boundary without publishing it.
	cache, _ := ctx.CacheContext()
	j := jointMovements{key: key}
	rows := append([]jointMovement(nil), expected...)
	for i := 0; i < jointPageSize; i++ {
		row := jointMovement{Height: h+1, Source: "synthetic-restore", Units: fmt.Sprint(i+1)}
		require.NoError(t, j.appendMovement(cache, row))
		rows = append(rows, row)
	}
	require.NoError(t, replayJointPages(cache.KVStore(key).Get([]byte("movements")), rows, func(n uint64) ([]byte, error) {
		return cache.KVStore(key).Get(jointPageKey(n)), nil
	}))
	require.False(t, ctx.KVStore(key).Has(jointPageKey(last+1)))
	t.Logf("H%d restored %d movements into fresh IAVL, reopened and verified continuation", h, len(expected))
}
