package commitment

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBundleTimeRecords(t *testing.T) {
	family := strings.Repeat("1", 64)
	pub := strings.Repeat("2", 64)
	c := BundleAnchorCandidate{Count: 1, Listing: "demo", ManifestPin: strings.Repeat("a", 64), Publication: family, Publisher: strings.Repeat("b", 40), Revision: 1, Root: strings.Repeat("c", 64), Schema: BundleAnchorSchema}
	p, _ := bundlePin(c)
	a := BundleRegistration{Anchor: c, CandidatePin: p, ChainID: "fixture-1", Height: 3, FamilyRoot: family, FirstPublished: 100, PublishedAt: 100}
	c.Publication = pub
	c.Revision = 2
	c.Previous = family
	p, _ = bundlePin(c)
	b := BundleRegistration{Anchor: c, CandidatePin: p, ChainID: a.ChainID, Height: 5, FamilyRoot: family, FirstPublished: 100, PublishedAt: 120}
	raw := func(r BundleRegistration) []byte {
		x, e := json.Marshal(r)
		if e != nil {
			t.Fatal(e)
		}
		return x
	}
	if v, e := VerifyBundleTimeRecords(raw(a), raw(b), a.ChainID, family, pub, 6, 130); e != nil || v.FirstPublished != 100 {
		t.Fatal(v, e)
	}
	for _, change := range []func(*BundleRegistration){func(r *BundleRegistration) { r.FirstPublished = 101 }, func(r *BundleRegistration) { r.Height = 7 }, func(r *BundleRegistration) { r.PublishedAt = 131 }, func(r *BundleRegistration) { r.FamilyRoot = pub }, func(r *BundleRegistration) { r.CandidatePin = family }} {
		bad := b
		change(&bad)
		if _, e := VerifyBundleTimeRecords(raw(a), raw(bad), a.ChainID, family, pub, 6, 130); e == nil {
			t.Fatal("accepted altered record")
		}
	}
	if _, e := VerifyBundleTimeRecords(raw(a), raw(b), "other", family, pub, 6, 130); e == nil {
		t.Fatal("accepted other chain")
	}
}
