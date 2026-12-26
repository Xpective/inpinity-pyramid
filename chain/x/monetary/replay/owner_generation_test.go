package replay

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestOwnerGenerationRecovery(t *testing.T) {
	h := func(s string) Hash { return sha256.Sum256([]byte(s)) }
	scope := OwnerHistoryScope{Chain: "owner-generation", Genesis: h("genesis"), Custody: bytes.Repeat([]byte{1}, 20)}
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, 32))
	signed := func(s string) OwnerSignedOperation {
		raw := []byte(s)
		return OwnerSignedOperation{raw, key.Public().(ed25519.PublicKey), ed25519.Sign(key, raw)}
	}
	rows := []OwnerPayload{{"liquidity/a", []byte(`{"Status":"paid"}`)}}
	ops := []OwnerSignedOperation{signed("first signed intent")}
	build := func(rows []OwnerPayload, ops []OwnerSignedOperation) *CompactArchive {
		t.Helper()
		records := []Record{}
		for _, row := range rows {
			r, e := OwnerClosedRecord(scope, row.ClaimID, sha256.Sum256(row.Row))
			if e != nil {
				t.Fatal(e)
			}
			records = append(records, r)
		}
		for _, op := range ops {
			r, e := OwnerOperationRecord(scope, sha256.Sum256(op.Raw))
			if e != nil {
				t.Fatal(e)
			}
			records = append(records, r)
		}
		a, e := BuildCompactArchive(records)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	a := build(rows, ops)
	first, e := PublishOwnerGeneration(dir, scope, OwnerGenerationAnchor{}, a, rows, ops)
	if e != nil {
		t.Fatal(e)
	}
	g, _, restored, e := OpenOwnerGeneration(dir, scope, first)
	if e != nil || !reflect.DeepEqual(restored, rows) || !reflect.DeepEqual(g.Operations, ops) {
		t.Fatal("first recovery", e)
	}
	rows = append(rows, OwnerPayload{"liquidity/b", []byte(`{"Status":"released"}`)})
	ops = append(ops, signed("second signed intent"))
	sort.Slice(ops, func(i, j int) bool {
		a, b := sha256.Sum256(ops[i].Raw), sha256.Sum256(ops[j].Raw)
		return bytes.Compare(a[:], b[:]) < 0
	})
	next := build(rows, ops)
	// Simulate interruption after pages/manifest but before payload/seal.
	pagePin, e := SavePagedArchive(dir, next, first.Manifest, nil)
	if e != nil {
		t.Fatal(e)
	}
	missingSeal := OwnerGenerationAnchor{h("missing seal"), pagePin, next.Root(), 4}
	if _, _, _, e = OpenOwnerGeneration(dir, scope, missingSeal); e == nil {
		t.Fatal("incomplete generation")
	}
	second, e := PublishOwnerGeneration(dir, scope, first, next, rows, ops)
	if e != nil {
		t.Fatal(e)
	}
	g, _, restored, e = OpenOwnerGeneration(dir, scope, second)
	if e != nil || g.Previous != first || !reflect.DeepEqual(restored, rows) || !reflect.DeepEqual(g.Operations, ops) {
		t.Fatal("successor recovery", e)
	}
	if _, e = PublishOwnerGeneration(dir, scope, first, next, rows, ops); e == nil {
		t.Fatal("overwrote generation")
	}
	bad := second
	bad.Root = first.Root
	if _, _, _, e = OpenOwnerGeneration(dir, scope, bad); e == nil {
		t.Fatal("wrong root")
	}
	wrong := scope
	wrong.Genesis = h("wrong genesis")
	if _, _, _, e = OpenOwnerGeneration(dir, wrong, second); e == nil {
		t.Fatal("foreign scope")
	}
	if _, e = PublishOwnerGeneration(dir, scope, second, next, rows, ops); e == nil {
		t.Fatal("no extension")
	}
	changed := append([]OwnerSignedOperation{}, ops...)
	changed[0].Signature = bytes.Clone(changed[0].Signature)
	changed[0].Signature[0] ^= 1
	if _, e = PublishOwnerGeneration(dir, scope, first, next, rows, changed); e == nil {
		t.Fatal("bad signature")
	}
	if _, e = PublishOwnerGeneration(dir, scope, first, next, rows, ops[:1]); e == nil {
		t.Fatal("omitted operation")
	}
	// Valid replacement signatures must not rewrite a retained envelope.
	other := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{3}, 32))
	changed = append([]OwnerSignedOperation{}, ops...)
	for i := range changed {
		if string(changed[i].Raw) == "first signed intent" {
			changed[i].PublicKey = other.Public().(ed25519.PublicKey)
			changed[i].Signature = ed25519.Sign(other, changed[i].Raw)
		}
	}
	if _, e = PublishOwnerGeneration(dir, scope, first, next, rows, changed); e == nil {
		t.Fatal("rewritten signer")
	}
	path := filepath.Join(dir, ownerGenerationName(second.Seal))
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, append(raw, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = OpenOwnerGeneration(dir, scope, second); e == nil {
		t.Fatal("changed seal bytes")
	}
	if _, _, _, e = OpenOwnerGeneration(dir, scope, first); e != nil {
		t.Fatal("prior recovery", e)
	}
}
