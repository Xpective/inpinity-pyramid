package monetary

import (
	"strings"
	"testing"
)

func TestEconomicCustodyRoster(t *testing.T) {
	v, owner := strings.Repeat("a", 40), strings.Repeat("b", 40)
	id := NativeCheckpointIdentity{"review", strings.Repeat("1", 64), strings.Repeat("2", 64), 8}
	principal := strings.Repeat("c", 64)
	bank := EVMNativeSnapshot{"11", map[string]string{v: "8", principal: "3"}}
	hash := strings.Repeat("3", 64)
	var reports []NativeCustodySource
	var rows []NativeCustodyClaim
	for _, name := range []string{"creator", "liquidity", "vault", "rarity", "citizen"} {
		c := NativeCustodyClaim{name + "/1", name, v, owner, "2"}
		if name == "citizen" {
			c.ID, c.Custody = "citizen/"+owner, principal
		}
		rows = append(rows, c)
		reports = append(reports, NativeCustodySource{id, name, []NativeCustodyClaim{c}})
	}
	anchor := NativeCheckpointReview{id, id, NativePrecompileSnapshot{bank, rows, hash}}
	pin, err := NativeCheckpointPin(anchor)
	if err != nil {
		t.Fatal(err)
	}
	check := func() error {
		_, err := VerifyEconomicCustodyRoster(bank, id, reports, hash, pin)
		return err
	}
	got, err := VerifyEconomicCustodyRoster(bank, id, reports, hash, pin)
	if err != nil {
		t.Fatal(err)
	}
	reports[0].Claims = nil
	if check() == nil {
		t.Fatal("omitted creator obligation")
	}
	reports[0].Claims = []NativeCustodyClaim{rows[0]}
	reports[0].Claims[0].ID = "vault/2"
	if check() == nil {
		t.Fatal("foreign namespace")
	}
	reports[0].Claims[0] = rows[0]
	reports[0].Identity.StateHeight++
	if check() == nil {
		t.Fatal("mixed heights")
	}
	reports[0].Identity = id
	// Both reserves have enough money. Even a matching external digest
	// cannot waive the dedicated principal custody rule.
	reports[0].Claims[0].Units = "1"
	reports[0].Claims[0].Custody = principal
	mixed := anchor
	mixed.State.Claims = append([]NativeCustodyClaim(nil), rows...)
	mixed.State.Claims[0] = reports[0].Claims[0]
	mixedPin, err := NativeCheckpointPin(mixed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = VerifyEconomicCustodyRoster(bank, id, reports, hash, mixedPin); err == nil || !strings.Contains(err.Error(), "vault shared") {
		t.Fatal("covered but unauthorized principal reuse", err)
	}
	reports[0].Claims[0] = rows[0]
	bank.Balances[v] = "7"
	bank.Balances[owner] = "1"
	if check() == nil {
		t.Fatal("underfunded shared reserve")
	}
	if err = VerifyNativeCheckpoint(got, id, pin); err != nil {
		t.Fatal("collector mutated verified checkpoint", err)
	}
}
