package monetary

import (
	"crypto/ed25519"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

func releaseFixture(t *testing.T) (GenesisReleasePolicy, string, LiquidityObservationRoster, map[string]ed25519.PrivateKey, GenesisReleaseState, GenesisReleaseOrder, GenesisReleaseBalances, GenesisReleaseBalances) {
	t.Helper()
	m, base, _, ap := genesisAllocationFixture(t)
	roster := LiquidityObservationRoster{Threshold: 2}
	keys := map[string]ed25519.PrivateKey{}
	for i := byte(1); i <= 3; i++ {
		seed := make([]byte, 32)
		seed[0] = i
		key := ed25519.NewKeyFromSeed(seed)
		pub := hex.EncodeToString(key.Public().(ed25519.PublicKey))
		keys[pub] = key
		roster.Keys = append(roster.Keys, pub)
	}
	sort.Strings(roster.Keys)
	p, e := BuildGenesisReleasePolicy(m, ap, base, roster, strings.Repeat("9", 40), "100", 5)
	if e != nil {
		t.Fatal(e)
	}
	pin, e := GenesisReleasePolicyPin(p)
	if e != nil {
		t.Fatal(e)
	}
	prior, e := NewGenesisReleaseState(p, pin)
	if e != nil {
		t.Fatal(e)
	}
	o := GenesisReleaseOrder{pin, strings.Repeat("e", 64), strings.Repeat("f", 64), "100", 1, 5, 10}
	before := GenesisReleaseBalances{p.Initial, p.Restricted, "0", PlannedGenesisUnits}
	i, _ := budgetInt(p.Initial)
	n, _ := budgetInt(o.Units)
	after := GenesisReleaseBalances{budgetSub(i, n).String(), p.Restricted, o.Units, before.Supply}
	return p, pin, roster, keys, prior, o, before, after
}
func signRelease(t *testing.T, o GenesisReleaseOrder, r LiquidityObservationRoster, keys map[string]ed25519.PrivateKey) []LiquidityObservationSignature {
	t.Helper()
	raw, e := GenesisReleaseOrderBytes(o)
	if e != nil {
		t.Fatal(e)
	}
	var sigs []LiquidityObservationSignature
	for _, k := range r.Keys[:2] {
		sigs = append(sigs, LiquidityObservationSignature{k, hex.EncodeToString(ed25519.Sign(keys[k], raw))})
	}
	return sigs
}
func TestGenesisStagingQuorumAndNonce(t *testing.T) {
	p, pin, r, keys, prior, o, b, a := releaseFixture(t)
	sigs := signRelease(t, o, r, keys)
	next, e := ReviewGenesisStaging(p, pin, r, prior, o, sigs, 5, b, a)
	if e != nil || next.Staged != "100" || next.NextNonce != 2 || next.LastOrdinal != 5 {
		t.Fatal(next, e)
	}
	if got, e := ReviewGenesisStaging(p, pin, r, next, o, sigs, 5, b, a); e == nil || got != next {
		t.Fatal("replay")
	}
	o.Nonce = 2
	o.QuoteReceiptHash = strings.Repeat("a", 64)
	n, _ := budgetInt(a.Matching)
	v, _ := budgetInt(o.Units)
	after := a
	after.Matching = budgetSub(n, v).String()
	after.Staging = "200"
	final, e := ReviewGenesisStaging(p, pin, r, next, o, signRelease(t, o, r, keys), 6, a, after)
	if e != nil || final.Staged != "200" || final.NextNonce != 3 {
		t.Fatal(final, e)
	}
}
func TestGenesisStagingRejectsUnauthorizedAndUnbacked(t *testing.T) {
	p, pin, r, keys, prior, o, b, a := releaseFixture(t)
	sigs := signRelease(t, o, r, keys)
	check := func(got GenesisReleaseState, e error) {
		t.Helper()
		if e == nil || got != prior {
			t.Fatal("invalid release accepted", got, e)
		}
	}
	check(ReviewGenesisStaging(p, pin, r, prior, o, sigs[:1], 5, b, a))
	check(ReviewGenesisStaging(p, pin, r, prior, o, []LiquidityObservationSignature{sigs[0], sigs[0]}, 5, b, a))
	for _, at := range []uint64{4, 11} {
		check(ReviewGenesisStaging(p, pin, r, prior, o, sigs, at, b, a))
	}
	for _, field := range []string{"receipt", "evidence", "amount", "nonce"} {
		bad := o
		switch field {
		case "receipt":
			bad.QuoteReceiptHash = strings.Repeat("1", 64)
		case "evidence":
			bad.PoolEvidenceHash = strings.Repeat("1", 64)
		case "amount":
			bad.Units = "99"
		case "nonce":
			bad.Nonce = 2
		}
		check(ReviewGenesisStaging(p, pin, r, prior, bad, sigs, 5, b, a))
	}
	for _, bad := range []GenesisReleaseBalances{func() GenesisReleaseBalances { x := a; x.Staging = "99"; return x }(), func() GenesisReleaseBalances { x := a; x.Restricted = "0"; return x }(), func() GenesisReleaseBalances { x := a; x.Supply = "1"; return x }(), func() GenesisReleaseBalances { x := a; x.Matching = b.Matching; return x }()} {
		check(ReviewGenesisStaging(p, pin, r, prior, o, sigs, 5, b, bad))
	}
	bad := o
	bad.Units = "101"
	check(ReviewGenesisStaging(p, pin, r, prior, bad, signRelease(t, bad, r, keys), 5, b, a))
	changed := p
	changed.StagingAccount = p.MatchingAccount
	check(ReviewGenesisStaging(changed, pin, r, prior, o, sigs, 5, b, a))
	changed = p
	changed.PerTx = "99"
	check(ReviewGenesisStaging(changed, pin, r, prior, o, sigs, 5, b, a))
}
func TestGenesisStagingCapacityAndRecovery(t *testing.T) {
	p, pin, r, keys, _, o, _, _ := releaseFixture(t)
	p.PerTx = p.Initial
	var e error
	pin, e = GenesisReleasePolicyPin(p)
	if e != nil {
		t.Fatal(e)
	}
	o.PolicyHash = pin
	i, _ := budgetInt(p.Initial)
	n, _ := budgetInt("1")
	staged := budgetSub(i, n).String()
	prior := GenesisReleaseState{pin, staged, 2, 5}
	o.Nonce = 2
	o.Units = "1"
	b := GenesisReleaseBalances{"1", p.Restricted, staged, PlannedGenesisUnits}
	a := GenesisReleaseBalances{"0", p.Restricted, p.Initial, PlannedGenesisUnits}
	next, e := ReviewGenesisStaging(p, pin, r, prior, o, signRelease(t, o, r, keys), 6, b, a)
	if e != nil || next.Staged != p.Initial {
		t.Fatal(next, e)
	}
	o.Nonce = 3
	if got, e := ReviewGenesisStaging(p, pin, r, next, o, signRelease(t, o, r, keys), 7, a, a); e == nil || got != next {
		t.Fatal("cap reopened")
	}
}
