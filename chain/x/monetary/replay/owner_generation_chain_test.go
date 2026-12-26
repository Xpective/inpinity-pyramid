package replay

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestOwnerGenerationChainRecovery(t *testing.T) {
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	scope := OwnerHistoryScope{Chain: "migration-review", Genesis: sha256.Sum256([]byte("genesis")), Custody: bytes.Repeat([]byte{1}, 20)}
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, 32))
	anchors := []OwnerGenerationAnchor{}
	rows := []OwnerPayload{}
	ops := []OwnerSignedOperation{}
	records := []Record{}
	var parent OwnerGenerationAnchor
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("liquidity/%d", i)
		row := OwnerPayload{id, []byte(fmt.Sprintf(`{"ID":%q,"Status":"paid"}`, id))}
		rows = append(rows, row)
		r, e := OwnerClosedRecord(scope, id, sha256.Sum256(row.Row))
		if e != nil {
			t.Fatal(e)
		}
		records = append(records, r)
		raw := []byte(fmt.Sprintf("signed intent %d", i))
		ops = append(ops, OwnerSignedOperation{raw, key.Public().(ed25519.PublicKey), ed25519.Sign(key, raw)})
		sort.Slice(ops, func(i, j int) bool {
			a, b := sha256.Sum256(ops[i].Raw), sha256.Sum256(ops[j].Raw)
			return bytes.Compare(a[:], b[:]) < 0
		})
		r, e = OwnerOperationRecord(scope, sha256.Sum256(raw))
		if e != nil {
			t.Fatal(e)
		}
		records = append(records, r)
		a, e := BuildCompactArchive(records)
		if e != nil {
			t.Fatal(e)
		}
		parent, e = PublishOwnerGeneration(dir, scope, parent, a, rows, ops)
		if e != nil {
			t.Fatal(e)
		}
		anchors = append(anchors, parent)
	}
	first, latest := anchors[0], anchors[2]
	g, a, restored, e := RecoverOwnerGenerationChain(dir, scope, anchors, first, latest)
	if e != nil || a.Root() != latest.Root || !reflect.DeepEqual(g.Operations, ops) || !reflect.DeepEqual(restored, rows) {
		t.Fatal("complete chain", e)
	}
	for _, bad := range [][]OwnerGenerationAnchor{anchors[:2], anchors[1:], {first, latest}, {first, first, latest}} {
		if _, a, r, e := RecoverOwnerGenerationChain(dir, scope, bad, first, latest); e == nil || a != nil || r != nil {
			t.Fatal("invalid history accepted", bad)
		}
	}
	// A final generation alone can be intact while the historical chain is missing.
	// Do not accept the latest seal as proof that all prior files survived.
	path := filepath.Join(dir, ownerGenerationName(anchors[1].Seal))
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = OpenOwnerGeneration(dir, scope, latest); e != nil {
		t.Fatal("latest itself", e)
	}
	if _, a, r, e := RecoverOwnerGenerationChain(dir, scope, anchors, first, latest); e == nil || a != nil || r != nil {
		t.Fatal("missing predecessor")
	}
	if e = os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = RecoverOwnerGenerationChain(dir, scope, anchors, first, latest); e != nil {
		t.Fatal(e)
	}
}
