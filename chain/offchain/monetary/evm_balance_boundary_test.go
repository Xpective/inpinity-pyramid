package monetary

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Exercise the exact 18-decimal cap at the planner's maximum account count.
// This is an offline arithmetic boundary, not a chain-wide supply cap check.
func TestEVMNativeBalancePlanCapAndLocks(t *testing.T) {
	const supply = "100000000000000000000000000000"
	const initial = "781250000000000000000000000"
	const moved = "781249999999999999999999999"
	before := EVMNativeSnapshot{Supply: supply, Balances: map[string]string{}}
	after := EVMNativeSnapshot{Supply: supply, Balances: map[string]string{}}
	rows := make([]EVMNativeBalanceChange, 256)
	for i := 0; i < 128; i++ {
		from, to := fmt.Sprintf("%040x", i+1), fmt.Sprintf("%040x", i+129)
		before.Balances[from] = initial
		after.Balances[from], after.Balances[to] = "1", moved
		rows[i] = EVMNativeBalanceChange{from, initial, "1", "1", false}
		rows[i+128] = EVMNativeBalanceChange{to, "0", moved, "0", false}
	}
	plan, err := PlanEVMNativeBalanceChanges(rows)
	if err != nil || len(plan) != 128 {
		t.Fatal(len(plan), err)
	}
	if err = ReviewEVMNativeConservation(before, after, plan); err != nil {
		t.Fatal(err)
	}
	bad := append([]EVMNativeBalanceChange(nil), rows...)
	bad[0].After, bad[128].After = "0", initial
	if _, err = PlanEVMNativeBalanceChanges(bad); err == nil {
		t.Fatal("accepted one-unit lock violation despite balanced deltas")
	}
	bad = append([]EVMNativeBalanceChange(nil), rows...)
	bad[128].Protected = true
	if _, err = PlanEVMNativeBalanceChanges(bad); err == nil {
		t.Fatal("accepted credit to protected 20-byte account")
	}
	bad = append(append([]EVMNativeBalanceChange(nil), rows...), EVMNativeBalanceChange{fmt.Sprintf("%040x", 257), "0", "0", "0", false})
	if _, err = PlanEVMNativeBalanceChanges(bad); err == nil {
		t.Fatal("accepted 257 accounts")
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	reversed, err := PlanEVMNativeBalanceChanges(rows)
	if err != nil || !reflect.DeepEqual(plan, reversed) {
		t.Fatal("nondeterministic boundary plan", err)
	}
}

// The fee route is independently supplied, not inferred from VM net deltas.
// A reverted value call must not retain value movements or alter custody.
func TestEVMNativeConservationOrderedRevertFees(t *testing.T) {
	a, b, fee := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	collector, vault := strings.Repeat("d", 64), strings.Repeat("e", 64)
	before := EVMNativeSnapshot{"110", map[string]string{a: "100", vault: "10"}}
	after := EVMNativeSnapshot{"110", map[string]string{a: "97", collector: "3", vault: "10"}}
	route := []EVMNativeTransfer{{a, fee, "3"}, {fee, collector, "3"}}
	if err := ReviewEVMNativeConservation(before, after, route); err != nil {
		t.Fatal(err)
	}
	if ReviewEVMNativeConservation(before, after, []EVMNativeTransfer{route[1], route[0]}) == nil {
		t.Fatal("accepted unfunded reverse-order fee transfer")
	}
	for _, bad := range []EVMNativeSnapshot{
		{"110", map[string]string{a: "96", b: "1", collector: "3", vault: "10"}},
		{"110", map[string]string{a: "97", collector: "4", vault: "9"}},
		{"110", map[string]string{a: "97", fee: "3", vault: "10"}},
	} {
		if ReviewEVMNativeConservation(before, bad, route) == nil {
			t.Fatal("accepted unauthorized post-revert balance change", bad)
		}
	}
}
