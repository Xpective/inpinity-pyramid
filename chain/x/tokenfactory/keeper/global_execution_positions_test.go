package keeper

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func executionFixture(id, hash string, height, tx, msg uint64, lifecycle bool) Receipt {
	r := Receipt{Operation: id}
	if lifecycle {
		r.Lifecycle = &PublicLifecycleReceipt{Position: &SignedLifecyclePosition{TxHash: hash, Height: height, TxIndex: tx, MsgIndex: msg}}
	} else {
		r.Funding = &LaunchFundingReceipt{Registration: &SignedRegistrationPosition{TxHash: hash, Height: height, TxIndex: tx, MsgIndex: msg}}
	}
	return r
}

func TestExecutionPointPlanAtomicAndShared(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	g := newGlobalExecutionPositions()
	first := executionFixture("first", a, 3, 0, 0, false)
	if err := g.observe(first); err != nil {
		t.Fatal(err)
	}
	if err := g.observe(executionFixture("second", a, 3, 0, 1, true)); err != nil {
		t.Fatal(err)
	}
	if len(g.entries) != 6 {
		t.Fatalf("got %d keys, want 6", len(g.entries))
	}
	want := map[string]string{}
	for k, v := range g.entries {
		want[k] = v
	}
	for _, bad := range []Receipt{
		first,
		executionFixture("cross-kind", a, 3, 0, 0, true),
		executionFixture("hash-conflict", b, 3, 0, 2, true),
		executionFixture("position-conflict", a, 4, 0, 2, false),
		executionFixture("block-message-conflict", b, 3, 0, 1, false),
		{Funding: first.Funding, Lifecycle: &PublicLifecycleReceipt{Position: &SignedLifecyclePosition{TxHash: b}}},
	} {
		if err := g.observe(bad); err == nil {
			t.Fatal("conflicting receipt accepted")
		}
		if !reflect.DeepEqual(g.entries, want) {
			t.Fatal("failed receipt modified state")
		}
	}
	if err := g.observe(Receipt{}); err != nil || !reflect.DeepEqual(g.entries, want) {
		t.Fatal("legacy receipt changed signed index")
	}
}

func TestExecutionPointPlanReadScaling(t *testing.T) {
	g := newGlobalExecutionPositions()
	for i := 1; i <= 10000; i++ {
		r := executionFixture(fmt.Sprintf("%064x", i), fmt.Sprintf("%064x", i), uint64(i), 0, 0, i%2 == 0)
		reads := 0
		pending, err := planExecutionPointWrites(r, func(k string) (string, bool) { reads++; v, ok := g.entries[k]; return v, ok })
		if err != nil || reads != 4 || len(pending) != 4 {
			t.Fatalf("i=%d reads=%d writes=%d error=%v", i, reads, len(pending), err)
		}
		if len(g.entries) != 4*(i-1) {
			t.Fatal("planning mutated state")
		}
		for _, p := range pending {
			g.entries[p.key] = p.value
		}
		if i == 1 || i == 10 || i == 100 || i == 1000 || i == 10000 {
			t.Logf("positions=%d keys=%d reads=%d", i, len(g.entries), reads)
		}
	}
}

func TestExecutionPointReplayOrder(t *testing.T) {
	a := strings.Repeat("a", 64)
	rows := []Receipt{executionFixture("first", a, 3, 0, 0, false), executionFixture("second", a, 3, 0, 1, true), executionFixture("third", strings.Repeat("b", 64), 4, 0, 0, true)}
	x, y := newGlobalExecutionPositions(), newGlobalExecutionPositions()
	for i := range rows {
		if err := x.observe(rows[i]); err != nil {
			t.Fatal(err)
		}
		if err := y.observe(rows[len(rows)-1-i]); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(x.entries, y.entries) {
		t.Fatal("replay order changed index")
	}
}
