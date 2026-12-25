package commitment

import (
	"bytes"
	"fmt"
)

// VerifyBundleTimeRecords checks the canonical root and selected publication
// at a caller-authenticated state height and time. Membership is separate.
func VerifyBundleTimeRecords(root, selected []byte, chain, family, publication string, height, at int64) (BundleRegistration, error) {
	fail := func() (BundleRegistration, error) {
		return BundleRegistration{}, fmt.Errorf("bundle time record mismatch")
	}
	if !anchorID.MatchString(chain) || !bundleHashOK(family) || !bundleHashOK(publication) || height < 1 || at < 1 {
		return fail()
	}
	var a, b BundleRegistration
	for i, raw := range [][]byte{root, selected} {
		r := &a
		want := family
		if i == 1 {
			r = &b
			want = publication
		}
		if decodeBundleJSON(bytes.NewReader(raw), r, 4096) != nil {
			return fail()
		}
		c := r.Anchor
		p, e := bundlePin(c)
		if e != nil || p != r.CandidatePin || c.Schema != BundleAnchorSchema || !anchorID.MatchString(c.Listing) || !anchorID.MatchString(c.Publisher) || !bundleHashOK(c.ManifestPin) || !bundleHashOK(c.Root) || c.Count < 1 || c.Count > 32 || c.Revision < 1 || c.Revision > 1<<53-1 || c.Publication != want || r.ChainID != chain || r.FamilyRoot != family || r.Height < 1 || r.Height > height || r.FirstPublished < 1 || r.PublishedAt < r.FirstPublished || r.PublishedAt > at {
			return fail()
		}
	}
	if a.Anchor.Revision != 1 || a.Anchor.Previous != "" || a.Anchor.Fork != "" || a.PublishedAt != a.FirstPublished || b.FirstPublished != a.FirstPublished || b.Height < a.Height || b.PublishedAt < a.PublishedAt || (family == publication && !bytes.Equal(root, selected)) {
		return fail()
	}
	return b, nil
}
