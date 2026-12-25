package monetary

import (
	"fmt"
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestEVMNativeBalancePlan(t *testing.T) {
	a, b, c, d := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40), strings.Repeat("d", 40)
	v := strings.Repeat("e", 64)
	rows := []EVMNativeBalanceChange{{a, "100", "70", "60", false}, {b, "20", "10", "10", false}, {c, "0", "25", "0", false}, {d, "1", "16", "0", false}, {v, "1000", "1000", "0", true}}
	want := []EVMNativeTransfer{{a, c, "25"}, {a, d, "5"}, {b, d, "10"}}
	before := append([]EVMNativeBalanceChange(nil), rows...)
	got, e := PlanEVMNativeBalanceChanges(rows)
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, e)
	}
	if !reflect.DeepEqual(rows, before) {
		t.Fatal("mutated inputs")
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	got, e = PlanEVMNativeBalanceChanges(rows)
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, e)
	}
	if e = ReviewEVMNativeConservation(EVMNativeSnapshot{"1121", map[string]string{a: "100", b: "20", d: "1", v: "1000"}}, EVMNativeSnapshot{"1121", map[string]string{a: "70", b: "10", c: "25", d: "16", v: "1000"}}, got); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name string
		rows []EVMNativeBalanceChange
	}{
		{"mint", []EVMNativeBalanceChange{{a, "0", "1", "0", false}}},
		{"burn", []EVMNativeBalanceChange{{a, "1", "0", "0", false}}},
		{"locked debit", []EVMNativeBalanceChange{{a, "10", "2", "3", false}, {b, "0", "8", "0", false}}},
		{"locked before", []EVMNativeBalanceChange{{a, "1", "1", "2", false}}},
		{"protected debit", []EVMNativeBalanceChange{{a, "1", "0", "0", true}, {b, "0", "1", "0", false}}},
		{"protected credit", []EVMNativeBalanceChange{{a, "0", "1", "0", true}, {b, "1", "0", "0", false}}},
		{"wide account", []EVMNativeBalanceChange{{v, "1", "0", "0", false}, {b, "0", "1", "0", false}}},
		{"duplicate", []EVMNativeBalanceChange{{a, "0", "0", "0", false}, {a, "0", "0", "0", false}}},
		{"noncanonical", []EVMNativeBalanceChange{{a, "01", "1", "0", false}}},
		{"zero address", []EVMNativeBalanceChange{{strings.Repeat("0", 40), "0", "0", "0", false}}},
		{"oversized", make([]EVMNativeBalanceChange, 257)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := PlanEVMNativeBalanceChanges(tc.rows); e == nil {
				t.Fatal("accepted invalid balance plan")
			}
		})
	}
	if got, e := PlanEVMNativeBalanceChanges(nil); e != nil || len(got) != 0 {
		t.Fatal(got, e)
	}
}

// Fixed-seed workload; this checks conservation and deterministic matching,
// not EVM execution, SDK gas, or transaction-level authorization.
func TestEVMNativeBalancePlanWorkload(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	const count = 16
	const initial = 1000
	for trial := 0; trial < 1000; trial++ {
		balances := make([]int, count)
		for i := range balances {
			balances[i] = initial
		}
		for j := 0; j < 64; j++ {
			from, to := r.Intn(count), r.Intn(count)
			if from == to {
				continue
			}
			amount := r.Intn(balances[from] + 1)
			balances[from] -= amount
			balances[to] += amount
		}
		before := EVMNativeSnapshot{Supply: strconv.Itoa(count * initial), Balances: map[string]string{}}
		after := EVMNativeSnapshot{Supply: before.Supply, Balances: map[string]string{}}
		changes := make([]EVMNativeBalanceChange, count)
		for i, n := range balances {
			address := fmt.Sprintf("%040x", i+1)
			before.Balances[address] = strconv.Itoa(initial)
			if n > 0 {
				after.Balances[address] = strconv.Itoa(n)
			}
			changes[i] = EVMNativeBalanceChange{address, strconv.Itoa(initial), strconv.Itoa(n), "0", false}
		}
		plan, e := PlanEVMNativeBalanceChanges(changes)
		if e != nil {
			t.Fatal(trial, e)
		}
		if e = ReviewEVMNativeConservation(before, after, plan); e != nil {
			t.Fatal(trial, e)
		}
		r.Shuffle(len(changes), func(i, j int) { changes[i], changes[j] = changes[j], changes[i] })
		next, e := PlanEVMNativeBalanceChanges(changes)
		if e != nil || !reflect.DeepEqual(plan, next) {
			t.Fatal(trial, "nondeterministic plan", e)
		}
	}
}
