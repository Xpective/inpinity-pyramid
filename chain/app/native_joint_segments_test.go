//go:build rarity_service

package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

// Small pages force rotation and rollback at real fixture boundaries.
// Only the tail is mutable. All pages remain in the private SDK store.
const jointPageSize = 4

type jointPage struct {
	Number uint64
	Previous string
	Rows []jointMovement
}

type jointHead struct {
	Count uint64
	Digest string
}

func jointPageKey(n uint64) []byte {
	return []byte(fmt.Sprintf("movements/%020d", n))
}

func jointDigest(raw []byte) string {
	sum := sha256.Sum256(append([]byte("inpinity.joint-movement.page\x00"), raw...))
	return hex.EncodeToString(sum[:])
}

func jointDecode(raw []byte, target any) error {
	if len(raw) == 0 || len(raw) > 8192 || json.Unmarshal(raw, target) != nil {
		return fmt.Errorf("invalid movement journal record")
	}
	canonical, err := json.Marshal(target)
	if err != nil || !bytes.Equal(raw, canonical) {
		return fmt.Errorf("noncanonical movement journal record")
	}
	return nil
}

// The caller's SDK transaction cache owns both writes. A later message
// error must discard a rotation just as it discards a normal append.
func (j *jointMovements) appendMovement(ctx sdk.Context, row jointMovement) error {
	store := ctx.KVStore(j.key)
	headKey := []byte("movements")
	var head jointHead
	page := jointPage{Number: 1}
	if raw := store.Get(headKey); raw != nil {
		if jointDecode(raw, &head) != nil || head.Count == 0 || head.Count == ^uint64(0) {
			return fmt.Errorf("invalid movement head")
		}
		n := (head.Count-1)/jointPageSize + 1
		tail := store.Get(jointPageKey(n))
		if jointDecode(tail, &page) != nil || page.Number != n || jointDigest(tail) != head.Digest ||
			len(page.Rows) != int((head.Count-1)%jointPageSize)+1 || page.Rows[len(page.Rows)-1].Height > row.Height {
			return fmt.Errorf("invalid movement tail")
		}
		if len(page.Rows) == jointPageSize {
			page = jointPage{Number: n+1, Previous: head.Digest}
		}
	}
	key := jointPageKey(page.Number)
	if len(page.Rows) == 0 && store.Has(key) {
		return fmt.Errorf("movement page already exists")
	}
	page.Rows = append(page.Rows, row)
	raw, err := json.Marshal(page)
	if err != nil || len(raw) > 8192 {
		return fmt.Errorf("movement page size")
	}
	next, err := json.Marshal(jointHead{Count: head.Count+1, Digest: jointDigest(raw)})
	if err != nil {
		return err
	}
	store.Set(key, raw)
	store.Set(headKey, next)
	return nil
}

// The independently proven head fixes the count and final digest. Stream
// one page at a time, checking continuity before accepting the archive.
func replayJointPages(headRaw []byte, expected []jointMovement, read func(uint64) ([]byte, error)) error {
	var head jointHead
	if jointDecode(headRaw, &head) != nil || head.Count == 0 || head.Count != uint64(len(expected)) {
		return fmt.Errorf("movement archive count")
	}
	prev := ""
	for offset := 0; offset < len(expected); offset += jointPageSize {
		n := uint64(offset/jointPageSize)+1
		raw, err := read(n)
		if err != nil {
			return err
		}
		var page jointPage
		end := min(offset+jointPageSize, len(expected))
		if jointDecode(raw, &page) != nil || page.Number != n || page.Previous != prev || len(page.Rows) != end-offset {
			return fmt.Errorf("movement archive page %d", n)
		}
		for i, row := range page.Rows {
			if row != expected[offset+i] {
				return fmt.Errorf("movement mismatch at %d", offset+i)
			}
		}
		prev = jointDigest(raw)
	}
	if prev != head.Digest {
		return fmt.Errorf("movement archive digest")
	}
	return nil
}

func (j *jointMovements) checkArchive(t *testing.T, h int64, head []byte, expected []jointMovement, proven func([]byte) []byte) {
	t.Helper()
	if j.archive == "" {
		j.archive = t.TempDir()
	}
	dir := filepath.Join(j.archive, fmt.Sprintf("height-%d", h))
	reopen := j.lastHeight == h
	if !reopen {
		require.NoError(t, os.Mkdir(dir, 0700))
	}
	path := func(n uint64) string { return filepath.Join(dir, fmt.Sprintf("%020d.json", n)) }
	require.NoError(t, replayJointPages(head, expected, func(n uint64) ([]byte, error) {
		raw := proven(jointPageKey(n))
		if !reopen {
			require.NoError(t, os.WriteFile(path(n), raw, 0600))
		}
		return raw, nil
	}))
	// Reopening must read the previously exported files without rewriting.
	read := func(n uint64) ([]byte, error) { return readJointArchivePage(path(n)) }
	require.NoError(t, replayJointPages(head, expected, read))
	if reopen {
		checkJointRestore(t, h, head, expected, read)
	}
	for _, fault := range []string{"missing", "reordered", "altered"} {
		err := replayJointPages(head, expected, func(n uint64) ([]byte, error) {
			if n != 1 {
				return read(n)
			}
			switch fault {
			case "missing":
				return read(0)
			case "reordered":
				return read(2)
			default:
				raw, err := read(n)
				return append(raw, ' '), err
			}
		})
		require.Error(t, err, fault)
	}
}

func (j *jointMovements) stressRotation(t *testing.T, ctx sdk.Context) {
	t.Helper()
	cache, _ := ctx.CacheContext()
	store := cache.KVStore(j.key)
	headKey := []byte("movements")
	original := bytes.Clone(store.Get(headKey))
	rows := append([]jointMovement(nil), j.lastRows...)
	require.Len(t, rows, 17)
	first := bytes.Clone(store.Get(jointPageKey(1)))
	for len(rows) < 129 {
		row := jointMovement{Height: ctx.BlockHeight(), Source: "synthetic-rotation", Units: fmt.Sprint(len(rows)+1)}
		require.NoError(t, j.appendMovement(cache, row))
		rows = append(rows, row)
	}
	require.Equal(t, first, store.Get(jointPageKey(1)))
	require.NoError(t, replayJointPages(store.Get(headKey), rows, func(n uint64) ([]byte, error) {
		return store.Get(jointPageKey(n)), nil
	}))
	store.Delete(jointPageKey(33))
	require.Error(t, j.appendMovement(cache, rows[len(rows)-1]))
	require.Equal(t, original, ctx.KVStore(j.key).Get(headKey))
	require.False(t, ctx.KVStore(j.key).Has(jointPageKey(6)))
	t.Log("129 rows across 33 pages in discarded SDK cache, committed journal unchanged")
}
