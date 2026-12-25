package commitment

import (
	"encoding/hex"
	"fmt"
	"io"
	"time"
)

// BundleRegistration is a candidate receipt for the isolated signed SDK
// fixture. The production AI registry and its genesis schema are unchanged.
// An authenticated SDK signer and authoritative point reads are mandatory.
type BundleRegistration struct {
	Anchor         BundleAnchorCandidate `json:"anchor"`
	CandidatePin   string                `json:"candidate_pin"`
	ChainID        string                `json:"chain_id"`
	Height         int64                 `json:"height"`
	FamilyRoot     string                `json:"family_root"`
	FirstPublished int64                 `json:"first_published"`
	PublishedAt    int64                 `json:"published_at"`
}

// PlanBundleRegistration never writes. The caller must atomically install
// both the immutable publication record and the listing head in one cache.
// A signed public declaration is not proof of licence, availability or safety.
func PlanBundleRegistration(candidate, manifest io.Reader, expected, chain string, height int64, at time.Time, owner []byte, head *BundleRegistration, fork *BundleRegistration, exists bool) (BundleRegistration, error) {
	fail := func() (BundleRegistration, error) {
		return BundleRegistration{}, fmt.Errorf("invalid bundle registration transition")
	}
	c, e := VerifyBundleAnchorCandidate(candidate, manifest, expected)
	if e != nil || !anchorID.MatchString(chain) || height < 1 || at.Unix() <= 0 || len(owner) != 20 || c.Publisher != hex.EncodeToString(owner) || exists {
		return fail()
	}
	valid := func(r *BundleRegistration) bool {
		if r == nil || r.ChainID != chain || r.Height < 1 || r.Height > height || r.FirstPublished <= 0 || r.PublishedAt < r.FirstPublished || r.PublishedAt > at.Unix() || !bundleHashOK(r.FamilyRoot) || r.Anchor.Schema != BundleAnchorSchema || !bundleHashOK(r.Anchor.Publication) || !bundleHashOK(r.Anchor.ManifestPin) || !bundleHashOK(r.Anchor.Root) || r.Anchor.Revision < 1 {
			return false
		}
		p, e := bundlePin(r.Anchor)
		return e == nil && p == r.CandidatePin
	}
	if head == nil {
		if c.Revision != 1 || c.Previous != "" {
			return fail()
		}
	} else if !valid(head) || head.Anchor.Listing != c.Listing || head.Anchor.Publisher != c.Publisher || head.Anchor.Fork != c.Fork || c.Revision != head.Anchor.Revision+1 || c.Previous != head.Anchor.Publication {
		return fail()
	}
	if c.Fork == "" {
		if fork != nil {
			return fail()
		}
	} else if !valid(fork) || fork.Anchor.Publication != c.Fork || fork.Anchor.Listing == c.Listing {
		return fail()
	}
	root, first := c.Publication, at.Unix()
	if head != nil {
		root, first = head.FamilyRoot, head.FirstPublished
	} else if fork != nil {
		root, first = fork.FamilyRoot, fork.FirstPublished
	}
	return BundleRegistration{Anchor: c, CandidatePin: expected, ChainID: chain, Height: height, FamilyRoot: root, FirstPublished: first, PublishedAt: at.Unix()}, nil
}
