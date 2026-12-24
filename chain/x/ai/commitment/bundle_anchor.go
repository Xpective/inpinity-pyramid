package commitment

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"regexp"
)

// Bundle anchors use the existing V17 ordered Merkle format. This is a
// verifier for a public catalogue manifest, not a new consensus registry.
// A future authenticated knowledge message can commit only its manifest pin.
// Restricted or private content is deliberately not accepted here.
const BundleManifestSchema = "inpinity.code-merkle.study.v1"
const BundleAnchorSchema = "inpinity.public-bundle-anchor.candidate.v1"
const maxBundleBytes = 262144

var bundleFileName = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,79}\.(py|js|mjs|ts|sol|json|md)$`)

type BundleManifest struct {
	Algorithm   string `json:"algorithm"`
	Count       uint64 `json:"count"`
	Publication string `json:"publication"`
	Root        string `json:"root"`
	Schema      string `json:"schema"`
}
type BundleFile struct {
	Bytes  uint64 `json:"bytes"`
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
}
type BundleWitness struct {
	File        BundleFile `json:"file"`
	Index       uint64     `json:"index"`
	ManifestPin string     `json:"manifest_pin"`
	Siblings    []string   `json:"siblings"`
}

// All strings accepted in these structures are restricted to ASCII. JSON
// struct fields are already lexicographically ordered as in Python digest.
func bundleHashOK(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s && !bytes.Equal(b, make([]byte, 32))
}
func bundlePin(v any) (string, error) {
	raw, e := json.Marshal(v)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}
func decodeBundleJSON(r io.Reader, dst any, max int64) error {
	raw, e := io.ReadAll(io.LimitReader(r, max+1))
	if e != nil {
		return e
	}
	if len(raw) == 0 || int64(len(raw)) > max {
		return fmt.Errorf("bundle JSON budget")
	}
	if e = json.Unmarshal(raw, dst); e != nil {
		return e
	}
	canonical, e := json.Marshal(dst)
	if e != nil || !bytes.Equal(canonical, raw) {
		return fmt.Errorf("noncanonical bundle JSON")
	}
	return nil
}

// VerifyBundleAnchor binds the manifest to an independently retained pin and
// publication. Neither content availability nor actual on-chain anchoring is
// implied. Requires canonical JSON (no whitespace or duplicate fields).
func VerifyBundleAnchor(r io.Reader, expected, publication string) (BundleManifest, error) {
	var m BundleManifest
	if e := decodeBundleJSON(r, &m, 2048); e != nil {
		return BundleManifest{}, e
	}
	p, e := bundlePin(m)
	if e != nil || !bundleHashOK(expected) || !bundleHashOK(publication) || p != expected || m.Publication != publication || m.Schema != BundleManifestSchema || m.Algorithm != "sha256-ordered-v1" || m.Count < 1 || m.Count > 32 || !bundleHashOK(m.Root) {
		return BundleManifest{}, fmt.Errorf("bundle manifest identity")
	}
	return m, nil
}

// VerifyBundleFile checks exact source bytes against a compact V17 witness.
// The result is file membership relative to expected, not safe executable code.
func VerifyBundleFile(manifest io.Reader, expected, publication string, witness io.Reader, source []byte) error {
	m, e := VerifyBundleAnchor(manifest, expected, publication)
	if e != nil {
		return e
	}
	var w BundleWitness
	if e = decodeBundleJSON(witness, &w, 4096); e != nil {
		return e
	}
	if w.ManifestPin != expected || w.Index >= m.Count || w.File.Bytes == 0 || w.File.Bytes > maxBundleBytes || uint64(len(source)) != w.File.Bytes || !bundleFileName.MatchString(w.File.Name) || bytes.Contains([]byte(w.File.Name), []byte("..")) || !bundleHashOK(w.File.SHA256) || fmt.Sprintf("%x", sha256.Sum256(source)) != w.File.SHA256 {
		return fmt.Errorf("bundle file identity")
	}
	var sides []bool // true means sibling on left
	for i, n := w.Index, m.Count; n > 1; {
		split := uint64(1) << (bits.Len64(n-1) - 1)
		if i < split {
			sides = append(sides, false)
			n = split
		} else {
			sides = append(sides, true)
			i -= split
			n -= split
		}
	}
	if w.Siblings == nil || len(w.Siblings) != len(sides) {
		return fmt.Errorf("bundle proof length")
	}
	raw, e := json.Marshal(w.File)
	if e != nil {
		return e
	}
	node := sha256.Sum256(append([]byte{0}, raw...))
	for i, s := range w.Siblings {
		if !bundleHashOK(s) {
			return fmt.Errorf("bundle sibling hash")
		}
		other, _ := hex.DecodeString(s)
		left, right := node[:], other
		if sides[len(sides)-1-i] {
			left, right = right, left
		}
		var b [65]byte
		b[0] = 1
		copy(b[1:33], left)
		copy(b[33:], right)
		node = sha256.Sum256(b[:])
	}
	if fmt.Sprintf("%x", node) != m.Root {
		return fmt.Errorf("bundle proof mismatch")
	}
	return nil
}

// BundleAnchorCandidate matches contract_knowledge_anchor.prepare. It is an
// admission review input for the existing AI registry, not a stored record.
type BundleAnchorCandidate struct {
	Count       uint64 `json:"count"`
	Fork        string `json:"fork"`
	Listing     string `json:"listing"`
	ManifestPin string `json:"manifest_pin"`
	Previous    string `json:"previous"`
	Publication string `json:"publication"`
	Publisher   string `json:"publisher"`
	Revision    uint64 `json:"revision"`
	Root        string `json:"root"`
	Schema      string `json:"schema"`
}

var anchorID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`)

// VerifyBundleAnchorCandidate binds the catalogue declaration and source
// manifest. It does not authenticate the publisher or prove the predecessor
// is present in consensus state; a future signed keeper transition must do so.
func VerifyBundleAnchorCandidate(candidate, manifest io.Reader, expected string) (BundleAnchorCandidate, error) {
	var c BundleAnchorCandidate
	if e := decodeBundleJSON(candidate, &c, 4096); e != nil {
		return BundleAnchorCandidate{}, e
	}
	p, e := bundlePin(c)
	if e != nil || !bundleHashOK(expected) || p != expected || c.Schema != BundleAnchorSchema || !anchorID.MatchString(c.Listing) || !anchorID.MatchString(c.Publisher) || c.Revision == 0 || c.Revision > 1<<53-1 ||
		(c.Revision == 1 && c.Previous != "") || (c.Revision > 1 && !bundleHashOK(c.Previous)) || (c.Fork != "" && !bundleHashOK(c.Fork)) || c.Previous == c.Publication || c.Fork == c.Publication {
		return BundleAnchorCandidate{}, fmt.Errorf("bundle anchor candidate fields")
	}
	m, e := VerifyBundleAnchor(manifest, c.ManifestPin, c.Publication)
	if e != nil || m.Root != c.Root || m.Count != c.Count {
		return BundleAnchorCandidate{}, fmt.Errorf("bundle anchor manifest mismatch")
	}
	return c, nil
}
