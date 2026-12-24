package keeper

import (
	"fmt"
	"testing"
)

func TestExecutionPointNamespaceExact(t *testing.T) {
	a := executionFixture("register", "hash1", 2, 0, 0, false)
	b := executionFixture("mint", "hash1", 2, 0, 1, true)
	legacy := Receipt{Operation: "legacy"}
	entries, e := rebuildExecutionPointRows([]Receipt{a, b, legacy})
	if e != nil {
		t.Fatal(e)
	}
	want := executionPointSnapshot(entries)
	if len(want) != 7 {
		t.Fatalf("want 7 keys, got %d", len(want))
	}
	for _, name := range []string{"missing", "extra", "wrong value", "wrong marker", "missing marker"} {
		t.Run(name, func(t *testing.T) {
			actual := executionPointSnapshot(entries)
			switch name {
			case "missing":
				delete(actual, "point/message/hash/hash1/0")
			case "extra":
				actual["extra"] = "1"
			case "wrong value":
				actual["point/message/hash/hash1/0"] = "wrong"
			case "wrong marker":
				actual[executionPointVersion] = "2"
			case "missing marker":
				delete(actual, executionPointVersion)
			}
			if verifyExecutionPointRows(want, actual) == nil {
				t.Fatal("corruption accepted")
			}
		})
	}
	reversed, e := rebuildExecutionPointRows([]Receipt{legacy, b, a})
	if e != nil {
		t.Fatal(e)
	}
	if e = verifyExecutionPointRows(want, executionPointSnapshot(reversed)); e != nil {
		t.Fatal(e)
	}
	if _, e = rebuildExecutionPointRows([]Receipt{a, a}); e == nil {
		t.Fatal("duplicate primary receipt accepted")
	}
	if _, e = rebuildExecutionPointRows([]Receipt{a, executionFixture("other", "hash1", 2, 0, 0, true)}); e == nil {
		t.Fatal("cross-kind replay accepted")
	}
}

func TestExecutionPointNamespaceScale(t *testing.T) {
	rows := make([]Receipt, 10000)
	for i := range rows {
		rows[i] = executionFixture(fmt.Sprintf("op%d", i), fmt.Sprintf("hash%d", i), uint64(i+1), 0, 0, i%2 == 0)
	}
	points, e := rebuildExecutionPointRows(rows)
	if e != nil {
		t.Fatal(e)
	}
	want := executionPointSnapshot(points)
	if len(want) != 40001 {
		t.Fatalf("unexpected namespace length: %d", len(want))
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	points, e = rebuildExecutionPointRows(rows)
	if e != nil {
		t.Fatal(e)
	}
	if e = verifyExecutionPointRows(want, executionPointSnapshot(points)); e != nil {
		t.Fatal(e)
	}
	t.Logf("receipts=%d point keys=%d version markers=1", len(rows), len(want)-1)
}
