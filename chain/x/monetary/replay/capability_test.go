package replay

import "testing"

func TestCapabilityIsolation(t *testing.T) {
	grant := Grant{"monetary", "burn"}
	a, caps, err := issueCapabilities("review", []Grant{grant})
	if err != nil {
		t.Fatal(err)
	}
	b, foreign, err := issueCapabilities("review", []Grant{grant})
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("composition roots aliased")
	}
	r := rec(1)
	if err = verifyCapability(a, caps[grant], "monetary", r); err != nil {
		t.Fatal(err)
	}
	for _, c := range []Capability{{}, foreign[grant]} {
		if verifyCapability(a, c, "monetary", r) == nil {
			t.Fatal("foreign or zero capability")
		}
	}
	if verifyCapability(a, caps[grant], "creator", r) == nil {
		t.Fatal("wrong module")
	}
	r.Kind = "creator-funding"
	if verifyCapability(a, caps[grant], "monetary", r) == nil {
		t.Fatal("wrong kind")
	}
	for _, gs := range [][]Grant{{grant, grant}, {{"vault", "burn"}}, {{"liquidity", "claim-keeper-close"}}, nil} {
		if a, c, e := issueCapabilities("review", gs); e == nil || a != nil || c != nil {
			t.Fatal("invalid roster published")
		}
	}
}
