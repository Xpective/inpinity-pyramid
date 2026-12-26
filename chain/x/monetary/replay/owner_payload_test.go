package replay

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOwnerFullPayloadRecovery(t *testing.T) {
	h := func(s string) Hash { return sha256.Sum256([]byte(s)) }
	scope := OwnerHistoryScope{Chain: "owner-payload-review", Genesis: h("genesis"), Custody: make([]byte, 20)}
	scope.Custody[0] = 1
	rows := make([]OwnerPayload, OwnerPayloadLimit)
	records := make([]Record, 0, 2*len(rows))
	for i := range rows {
		id := fmt.Sprintf("liquidity/%04d", i)
		rows[i] = OwnerPayload{id, []byte(fmt.Sprintf(`{"ID":%q,"Remaining":"0","Paid":"7","Status":"paid"}`, id))}
		r, e := OwnerClosedRecord(scope, id, sha256.Sum256(rows[i].Row))
		if e != nil {
			t.Fatal(e)
		}
		records = append(records, r)
		op, e := OwnerOperationRecord(scope, h("op/"+id))
		if e != nil {
			t.Fatal(e)
		}
		records = append(records, op)
	}
	archive, e := BuildCompactArchive(records)
	if e != nil {
		t.Fatal(e)
	}
	root := archive.Root()
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e = SaveOwnerPayloads(dir, scope, archive, root, rows); e != nil {
		t.Fatal(e)
	}
	got, e := OpenOwnerPayloads(dir, scope, archive, root)
	if e != nil || !reflect.DeepEqual(got, rows) {
		t.Fatal("recover", e)
	}
	if e = SaveOwnerPayloads(dir, scope, archive, root, rows); e == nil {
		t.Fatal("overwrite")
	}
	if e = VerifyOwnerPayloads(scope, archive, root, rows[:len(rows)-1]); e == nil {
		t.Fatal("omission")
	}
	changed := append([]OwnerPayload(nil), rows...)
	changed[1] = changed[0]
	if e = VerifyOwnerPayloads(scope, archive, root, changed); e == nil {
		t.Fatal("duplicate")
	}
	changed[1] = rows[1]
	changed[1].Row = []byte("different")
	if e = VerifyOwnerPayloads(scope, archive, root, changed); e == nil {
		t.Fatal("changed payload")
	}
	if _, e = OpenOwnerPayloads(dir, scope, archive, h("wrong root")); e == nil {
		t.Fatal("wrong root")
	}
	path := filepath.Join(dir, ownerPayloadName(root))
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, append(raw, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
	if got, e = OpenOwnerPayloads(dir, scope, archive, root); e == nil || got != nil {
		t.Fatal("noncanonical payload")
	}
	t.Logf("Recovered %d complete synthetic closure payloads; %d file bytes", len(rows), len(raw))
}
