// Package commitment verifies the frozen off-chain Knowledge Genome V3 snapshot.
package commitment

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"sort"
)

const (
	Root     = "71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8"
	Genome   = "fbcf6827bb06628e6b18cc460e659720df5d3f516c809a11ca780af988457707"
	BundleID = "cd659ee1ca3bf574264f5cea32498131d0d35fcb371c2f717baffa9f452388fd"
	maxBytes = 64 << 10
)

var keys = [...]string{
	"alignment.batch", "alignment.life", "alignment.light", "alignment.love",
	"alignment.peace", "alignment.truth", "alignment.wisdom", "alignment.word",
	"audit", "bridge1.de", "bridge1.grc", "bridge1.he", "bridge2.de",
	"bridge2.grc", "bridge2.he", "context", "dna.de", "dna.grc", "dna.he",
	"genome.v1", "genome.v2", "graph", "numeric.paths", "numeric.rows", "plan", "variants",
}

const Count = len(keys)

type Proof struct {
	Record   []string   `json:"record"`
	Index    int        `json:"index"`
	Count    int        `json:"count"`
	Root     string     `json:"root"`
	Siblings [][]string `json:"siblings"`
}

type bundle struct {
	Schema int              `json:"schema"`
	Kind   string           `json:"kind"`
	Genome string           `json:"genome"`
	Proofs map[string]Proof `json:"proofs"`
}

func digest(s string) ([]byte, bool) {
	if len(s) != 64 {
		return nil, false
	}
	b, err := hex.DecodeString(s)
	return b, err == nil && hex.EncodeToString(b) == s
}

// Verify checks an expected artifact against the compiled root, even without the bundle.
func Verify(key, expected string, p Proof) bool {
	i := sort.SearchStrings(keys[:], key)
	if i == Count || keys[i] != key || p.Index != i || p.Count != Count || p.Root != Root {
		return false
	}
	if _, ok := digest(expected); !ok || len(p.Record) != 3 ||
		p.Record[0] != "inpinity-genome-v3" || p.Record[1] != key || p.Record[2] != expected {
		return false
	}
	// Split at the largest power of two strictly below n. Directions are
	// derived root-first, but the proof supplies siblings leaf-first.
	var sides []string
	for n := Count; n > 1; {
		split := 1 << (bits.Len(uint(n-1)) - 1)
		if i < split {
			sides = append(sides, "right")
			n = split
		} else {
			sides = append(sides, "left")
			i -= split
			n -= split
		}
	}
	if len(p.Siblings) != len(sides) {
		return false
	}
	raw, err := json.Marshal(p.Record)
	if err != nil {
		return false
	}
	node := sha256.Sum256(append([]byte{0}, raw...))
	for j, pair := range p.Siblings {
		if len(pair) != 2 || pair[0] != sides[len(sides)-1-j] {
			return false
		}
		other, ok := digest(pair[1])
		if !ok {
			return false
		}
		left, right := node[:], other
		if pair[0] == "left" {
			left, right = right, left
		}
		var parent [65]byte
		parent[0] = 1
		copy(parent[1:33], left)
		copy(parent[33:], right)
		node = sha256.Sum256(parent[:])
	}
	return hex.EncodeToString(node[:]) == Root
}

// VerifyBundle accepts Python's sorted JSON, allowing whitespace differences.
func VerifyBundle(r io.Reader) error {
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxBytes {
		return errors.New("bundle exceeds 64 KiB")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return err
	}
	// Python's report prefix ends in literal backslash and digit zero.
	sum := sha256.Sum256(append([]byte(`inpinity-language-report-v1\0`), compact.Bytes()...))
	if hex.EncodeToString(sum[:]) != BundleID {
		return errors.New("unexpected V3 bundle commitment")
	}
	var b bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return err
	}
	if b.Schema != 1 || b.Kind != "genome-v3-proofs" || b.Genome != Genome || len(b.Proofs) != Count {
		return errors.New("invalid V3 envelope")
	}
	for _, k := range keys {
		p := b.Proofs[k]
		if len(p.Record) != 3 || !Verify(k, p.Record[2], p) {
			return fmt.Errorf("invalid V3 proof for %s", k)
		}
	}
	return nil
}
