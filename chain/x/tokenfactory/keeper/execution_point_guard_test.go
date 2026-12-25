package keeper

import (
	"strings"
	"testing"
)

func TestPersistentExecutionPointGuard(t *testing.T) {
	hash := strings.Repeat("a", 64)
	r := executionFixture("register", hash, 7, 0, 0, false)
	next := executionFixture("mint", hash, 7, 0, 1, true)
	g := newGlobalExecutionPositions()
	if err := g.observe(r); err != nil {
		t.Fatal(err)
	}
	read := func(key string) (string, bool) { v, ok := g.entries[key]; return v, ok }
	pending, err := planPersistentExecutionPoints(next, read)
	if err != nil || len(pending) != 2 || len(g.entries) != 4 {
		t.Fatal(pending, err)
	}
	points, _ := executionPoints(r)
	for _, requested := range []string{points[0].key, points[1].key} {
		if err = verifyExecutionReceiptPoints(r, requested, read); err != nil {
			t.Fatal(err)
		}
	}
	if err = verifyExecutionReceiptPoints(next, points[0].key, read); err == nil {
		t.Fatal("foreign receipt accepted")
	}
	if err = verifyExecutionReceiptPoints(Receipt{}, points[0].key, read); err == nil {
		t.Fatal("unsigned receipt accepted")
	}
	for _, p := range points {
		delete(g.entries, p.key)
		if err = verifyExecutionReceiptPoints(r, points[0].key, read); err == nil {
			t.Fatal("missing point accepted", p.key)
		}
		if p.shared {
			if _, err = planPersistentExecutionPoints(next, read); err == nil {
				t.Fatal("partial shared binding repaired", p.key)
			}
		}
		g.entries[p.key] = "altered"
		if err = verifyExecutionReceiptPoints(r, points[0].key, read); err == nil {
			t.Fatal("altered point accepted", p.key)
		}
		g.entries[p.key] = p.value
	}
	if _, err = planPersistentExecutionPoints(r, read); err == nil {
		t.Fatal("replay accepted")
	}
}
