package monetary

import (
	"strings"
	"testing"
)

func TestEVMNativeConservation(t *testing.T) {
	a, b, c, m := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40), strings.Repeat("d", 64)
	before := EVMNativeSnapshot{"1000000000000000000000", map[string]string{a: "1000000000000000000000"}}
	after := EVMNativeSnapshot{before.Supply, map[string]string{a: "989999999999999999999", b: "10000000000000000000", m: "1"}}
	expected := []EVMNativeTransfer{{a, b, "10000000000000000000"}, {a, m, "1"}}
	if e := ReviewEVMNativeConservation(before, after, expected); e != nil {
		t.Fatal(e)
	}
	reverted := EVMNativeSnapshot{before.Supply, map[string]string{a: "999999999999999999999", m: "1"}}
	if e := ReviewEVMNativeConservation(before, reverted, expected[1:]); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []EVMNativeSnapshot{
		{"1000000000000000000001", map[string]string{a: before.Supply, m: "1"}},
		{before.Supply, map[string]string{a: "989999999999999999999", c: "10000000000000000000", m: "1"}},
		{before.Supply, map[string]string{a: before.Supply, m: "1"}},
		{before.Supply, map[string]string{a: "999999999999999999999"}},
		{before.Supply, map[string]string{a: before.Supply, b: "0"}},
		{before.Supply, map[string]string{a: "01000000000000000000000"}},
	} {
		if ReviewEVMNativeConservation(before, bad, expected) == nil {
			t.Fatal("accepted invalid snapshot", bad)
		}
	}
	if ReviewEVMNativeConservation(before, after, []EVMNativeTransfer{{b, a, "1"}}) == nil {
		t.Fatal("accepted unfunded debit")
	}
	if ReviewEVMNativeConservation(before, after, []EVMNativeTransfer{{a, b, "-1"}}) == nil {
		t.Fatal("accepted negative transfer")
	}
	if ReviewEVMNativeConservation(before, after, expected[1:]) == nil {
		t.Fatal("accepted committed value movement on revert")
	}
	if before.Balances[a] != before.Supply {
		t.Fatal("review mutated input")
	}
}
