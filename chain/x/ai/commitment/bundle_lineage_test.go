package commitment

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestBundleRegistrationLineage(t *testing.T) {
	owner := bytes.Repeat([]byte{1}, 20)
	other := bytes.Repeat([]byte{2}, 20)
	build := func(publisher []byte, listing, pub, previous, fork string, rev uint64, head, parent *BundleRegistration, exists bool) (BundleRegistration, error) {
		m := BundleManifest{Algorithm: "sha256-ordered-v1", Count: 1, Publication: pub, Root: strings.Repeat("a", 64), Schema: BundleManifestSchema}
		mp, _ := bundlePin(m)
		c := BundleAnchorCandidate{Count: 1, Fork: fork, Listing: listing, ManifestPin: mp, Previous: previous, Publication: pub, Publisher: hex.EncodeToString(publisher), Revision: rev, Root: m.Root, Schema: BundleAnchorSchema}
		p, _ := bundlePin(c)
		cb, _ := json.Marshal(c)
		mb, _ := json.Marshal(m)
		return PlanBundleRegistration(bytes.NewReader(cb), bytes.NewReader(mb), p, "fixture-1", 8, time.Unix(1700000000+int64(rev), 0), owner, head, parent, exists)
	}
	a := strings.Repeat("1", 64)
	b := strings.Repeat("2", 64)
	c := strings.Repeat("3", 64)
	root, e := build(owner, "bundle", a, "", "", 1, nil, nil, false)
	if e != nil {
		t.Fatal(e)
	}
	next, e := build(owner, "bundle", b, a, "", 2, &root, nil, false)
	if e != nil || next.Anchor.Previous != a || next.FamilyRoot != a || next.FirstPublished != root.FirstPublished || next.PublishedAt <= root.PublishedAt {
		t.Fatal(next, e)
	}
	if fr, e := build(owner, "fork", c, "", a, 1, nil, &root, false); e != nil || fr.FamilyRoot != a || fr.FirstPublished != root.FirstPublished {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		n                  string
		p                  []byte
		l, pub, prev, fork string
		r                  uint64
		h, f               *BundleRegistration
		exists             bool
	}{
		{"foreign signer", other, "bundle", b, a, "", 2, &root, nil, false},
		{"stale predecessor", owner, "bundle", c, a, "", 3, &next, nil, false},
		{"missing history", owner, "bundle", b, a, "", 2, nil, nil, false},
		{"missing fork", owner, "fork", c, "", a, 1, nil, nil, false},
		{"same-listing fork", owner, "bundle", c, "", a, 1, nil, &root, false},
		{"duplicate", owner, "bundle", a, "", "", 1, nil, nil, true},
	} {
		t.Run(tc.n, func(t *testing.T) {
			if _, e := build(tc.p, tc.l, tc.pub, tc.prev, tc.fork, tc.r, tc.h, tc.f, tc.exists); e == nil {
				t.Fatal("accepted invalid transition")
			}
		})
	}
}
