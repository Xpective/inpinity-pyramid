package monetary

import (
	"strings"
	"testing"
)

func TestNativeClaimLifecycleReview(t *testing.T) {
	v, a, b := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 64)
	initial := EVMNativeSnapshot{"100", map[string]string{v: "60", a: "40"}}
	base := NativeCustodyClaim{"rarity/1", "rarity", v, b, "50"}
	claim := NativeCustodyClaim{"citizen/1", "citizen", v, a, "10"}
	x, err := NewNativeCustodyReviewIndex(initial, []NativeCustodyClaim{base})
	if err != nil {
		t.Fatal(err)
	}
	check := func(bank EVMNativeSnapshot, claims ...NativeCustodyClaim) {
		t.Helper()
		if err := x.Reconcile(bank, claims); err != nil {
			t.Fatal(err)
		}
	}
	// A funding source that is itself a protected account cannot spend
	// another module's reserved balance.
	blocked := NativeCustodyClaim{"creator/1", "creator", b, v, "11"}
	if x.ApplyClaimFunding("100", blocked, map[string]string{v: "49", b: "11"}) == nil {
		t.Fatal("spent shared reserved balance")
	}
	check(initial, base)
	for _, bad := range []NativeCustodyClaim{
		{"", "citizen", v, a, "10"},
		{"citizen/1", "citizen", v, a, "0"},
		{"citizen/1", "citizen", v, v, "10"},
	} {
		if x.ApplyClaimFunding("100", bad, map[string]string{v: "70", a: "30"}) == nil {
			t.Fatal("invalid claim accepted", bad)
		}
		check(initial, base)
	}
	if x.ApplyClaimFunding("100", claim, map[string]string{v: "69", a: "31"}) == nil {
		t.Fatal("inexact funding accepted")
	}
	check(initial, base)
	if err := x.ApplyClaimFunding("100", claim, map[string]string{v: "70", a: "30"}); err != nil {
		t.Fatal(err)
	}
	funded := EVMNativeSnapshot{"100", map[string]string{v: "70", a: "30"}}
	check(funded, base, claim)
	if x.ApplyClaimFunding("100", claim, map[string]string{v: "80", a: "20"}) == nil {
		t.Fatal("duplicate open claim")
	}
	wrong := claim
	wrong.Owner = b
	if x.ApplyClaimSettlement("100", wrong, "4", map[string]string{v: "66", b: "4"}) == nil {
		t.Fatal("wrong owner")
	}
	if x.ApplyClaimSettlement("100", claim, "11", map[string]string{v: "59", a: "41"}) == nil {
		t.Fatal("overpayment")
	}
	if x.ApplyClaimSettlement("101", claim, "4", map[string]string{v: "66", a: "34"}) == nil {
		t.Fatal("changed supply")
	}
	if x.ApplyClaimSettlement("100", claim, "4", map[string]string{v: "65", a: "35"}) == nil {
		t.Fatal("bad payment observation")
	}
	check(funded, base, claim)
	if err := x.ApplyClaimSettlement("100", claim, "4", map[string]string{v: "66", a: "34"}); err != nil {
		t.Fatal(err)
	}
	remaining := claim
	remaining.Units = "6"
	partial := EVMNativeSnapshot{"100", map[string]string{v: "66", a: "34"}}
	check(partial, base, remaining)
	if x.ApplyClaimSettlement("100", claim, "4", map[string]string{v: "62", a: "38"}) == nil {
		t.Fatal("stale partial settlement replay")
	}
	check(partial, base, remaining)
	if err := x.ApplyClaimSettlement("100", remaining, "6", map[string]string{v: "60", a: "40"}); err != nil {
		t.Fatal(err)
	}
	check(initial, base)
	if x.ApplyClaimSettlement("100", remaining, "6", map[string]string{v: "54", a: "46"}) == nil {
		t.Fatal("closed claim settlement replay")
	}
	check(initial, base)
}
