package policy

import (
	"math/big"
	"strings"
	"testing"
)

const alice = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const bob = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func fixture(t *testing.T, cap string) Record {
	t.Helper()
	r, err := Create(alice, "pitrone", cap, 18, CreatorView{ClaimOwner: alice})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCreateNamespace(t *testing.T) {
	r := fixture(t, "1000")
	if r.Denom != "factory/"+alice+"/pitrone" || r.GrossMinted != "0" || r.Burned != "0" {
		t.Fatalf("unexpected record: %+v", r)
	}
	d, err := Denom(bob, "pitrone")
	if err != nil || d == r.Denom {
		t.Fatal("creator namespace collision")
	}
	for _, name := range []string{"inpi", "uinpi", "ainpi", "usdc", "btc", "eth", "PIT", "a/b", "ab", strings.Repeat("a", 33)} {
		if _, err := Denom(alice, name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
}

func TestCreatorFixtureGate(t *testing.T) {
	for _, view := range []CreatorView{{ClaimOwner: bob}, {ClaimOwner: alice, ActiveDenom: "old"}, {ClaimOwner: alice, DenomExists: true}} {
		if _, err := Create(alice, "pitrone", "100", 18, view); err == nil {
			t.Fatalf("accepted %+v", view)
		}
	}
	if _, err := Create(alice, "pitrone", "100", 19, CreatorView{ClaimOwner: alice}); err == nil {
		t.Fatal("accepted precision")
	}
}

func TestMintAndImmutableInput(t *testing.T) {
	r := fixture(t, "1000")
	p, err := Mint(r, alice, "900", "0")
	if err != nil || p.Next.GrossMinted != "900" || p.ExpectedSupplyAfter != "900" || p.Account != alice || r.GrossMinted != "0" {
		t.Fatalf("plan %+v err %v", p, err)
	}
	if _, err := Mint(p.Next, alice, "101", "900"); err == nil {
		t.Fatal("cap bypass")
	}
	if _, err := Mint(r, bob, "1", "0"); err == nil {
		t.Fatal("unauthorized mint")
	}
}

func TestBurnCannotRestoreMintCapacity(t *testing.T) {
	r := fixture(t, "1000")
	p, err := Mint(r, alice, "1000", "0")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Burn(p.Next, bob, "100", "1000", "100")
	if err != nil || b.Next.Burned != "100" || b.Next.GrossMinted != "1000" || b.ExpectedSupplyAfter != "900" || b.Account != bob {
		t.Fatalf("burn %+v err %v", b, err)
	}
	if _, err := Mint(b.Next, alice, "1", "900"); err == nil {
		t.Fatal("remint after burn")
	}
	if _, err := Burn(p.Next, bob, "101", "1000", "100"); err == nil {
		t.Fatal("burn exceeds holder balance")
	}
}

func TestMintClosure(t *testing.T) {
	r := fixture(t, "1000")
	p, err := Mint(r, alice, "100", "0")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CloseMint(p.Next, bob, "100"); err == nil {
		t.Fatal("unauthorized closure")
	}
	c, err := CloseMint(p.Next, alice, "100")
	if err != nil || !c.MintClosed || p.Next.MintClosed {
		t.Fatalf("closure %+v err %v", c, err)
	}
	if _, err := Mint(c, alice, "1", "100"); err == nil {
		t.Fatal("closed mint")
	}
	if _, err := Burn(c, alice, "10", "100", "100"); err != nil {
		t.Fatal(err)
	}
}

func TestBankReconciliationAndMalformedRecord(t *testing.T) {
	r := fixture(t, "1000")
	if _, err := Mint(r, alice, "1", "1"); err == nil {
		t.Fatal("accepted mismatched bank supply")
	}
	for _, mutate := range []func(*Record){
		func(r *Record) { r.Denom = "uinpi" },
		func(r *Record) { r.Burned = "1" },
		func(r *Record) { r.GrossMinted = "1001" },
		func(r *Record) { r.Cap = "0" },
	} {
		bad := r
		mutate(&bad)
		if _, err := Mint(bad, alice, "1", "0"); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

func TestCanonicalAmountAndLargeCap(t *testing.T) {
	for _, bad := range []string{"", "0", "-1", "+1", "01", "1.0", "1e2", " 1", strings.Repeat("9", 79), new(big.Int).Lsh(big.NewInt(1), 256).String()} {
		if _, err := Create(alice, "pitrone", bad, 18, CreatorView{ClaimOwner: alice}); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	cap := "100000000000000000000000000000"
	r := fixture(t, cap)
	p, err := Mint(r, alice, cap, "0")
	if err != nil || p.ExpectedSupplyAfter != cap {
		t.Fatalf("large amount %+v err %v", p, err)
	}
}

func TestDeterministicPlans(t *testing.T) {
	r := fixture(t, "1000")
	a, err := Mint(r, alice, "11", "0")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Mint(r, alice, "11", "0")
	if err != nil || a != b {
		t.Fatal("nondeterministic plan")
	}
	// Replaying a plan is not supported. An old bank snapshot fails against
	// updated metadata; genuine replay protection belongs to SDK execution.
	if _, err := Mint(a.Next, alice, "11", "0"); err == nil {
		t.Fatal("accepted stale bank snapshot")
	}
}
