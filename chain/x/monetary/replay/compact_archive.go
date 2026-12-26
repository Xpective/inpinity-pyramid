package replay

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/bits"
	"sort"
)

// CompactArchive is a bounded, read-only diagnostic index. It retains the
// exact sparse-tree commitment, but stores only leaves and real forks.
// This is not a consensus KV writer or an authenticated incremental migration.
const CompactArchiveLimit = 1000000
const CompactPageLimit = 1024

type compactLeaf struct {
	key    Hash
	record Record
}
type compactNode struct {
	key, hash   Hash
	depth       uint16
	left, right int32
}
type CompactArchive struct {
	nodes  []compactNode
	leaves []compactLeaf
	top    int32
	root   Hash
}

func commonPrefix(a, b Hash) int {
	for i := range a {
		if v := a[i] ^ b[i]; v != 0 {
			return i*8 + bits.LeadingZeros8(v)
		}
	}
	return 256
}

// Exact preimage of branch(), avoiding per-hash interface/heap overhead.
func compactBranch(a, b Hash) Hash {
	const domain = "inpinity.replay.prototype.v1\x00"
	var raw [len(domain) + 1 + 4 + 32 + 4 + 32]byte
	i := copy(raw[:], domain)
	raw[i] = 3
	i++
	binary.BigEndian.PutUint32(raw[i:], 32)
	i += 4
	i += copy(raw[i:], a[:])
	binary.BigEndian.PutUint32(raw[i:], 32)
	i += 4
	copy(raw[i:], b[:])
	return sha256.Sum256(raw[:])
}
func lift(n compactNode, to int) Hash {
	h := n.hash
	for d := int(n.depth) - 1; d >= to; d-- {
		if bit(n.key, d) == 0 {
			h = compactBranch(h, empty[d+1])
		} else {
			h = compactBranch(empty[d+1], h)
		}
	}
	return h
}
func BuildCompactArchive(records []Record) (*CompactArchive, error) {
	if len(records) > CompactArchiveLimit {
		return nil, errors.New("compact roster bound")
	}
	ls := make([]compactLeaf, len(records))
	for i, r := range records {
		k, e := key(r)
		if e != nil {
			return nil, e
		}
		ls[i] = compactLeaf{k, r}
	}
	sort.Slice(ls, func(i, j int) bool { return bytes.Compare(ls[i].key[:], ls[j].key[:]) < 0 })
	return buildOrderedCompact(ls)
}
func buildOrderedCompact(ls []compactLeaf) (*CompactArchive, error) {
	if len(ls) > CompactArchiveLimit {
		return nil, errors.New("compact roster bound")
	}
	for i := 1; i < len(ls); i++ {
		if bytes.Compare(ls[i-1].key[:], ls[i].key[:]) >= 0 {
			return nil, errors.New("duplicate or unordered identity")
		}
	}
	t := &CompactArchive{leaves: ls, top: -1, root: EmptyRoot()}
	if len(ls) == 0 {
		return t, nil
	}
	t.nodes = make([]compactNode, 0, 2*len(ls)-1)
	var build func(int, int) int32
	build = func(lo, hi int) int32 {
		k := ls[lo].key
		if hi-lo == 1 {
			at := int32(len(t.nodes))
			t.nodes = append(t.nodes, compactNode{k, leaf(k, ls[lo].record.Evidence), 256, -1, -1})
			return at
		}
		d := commonPrefix(k, ls[hi-1].key)
		mid := lo + sort.Search(hi-lo, func(j int) bool { return bit(ls[lo+j].key, d) == 1 })
		left, right := build(lo, mid), build(mid, hi)
		h := compactBranch(lift(t.nodes[left], d+1), lift(t.nodes[right], d+1))
		at := int32(len(t.nodes))
		t.nodes = append(t.nodes, compactNode{k, h, uint16(d), left, right})
		return at
	}
	t.top = build(0, len(ls))
	t.root = lift(t.nodes[t.top], 0)
	return t, nil
}
func (t *CompactArchive) Root() Hash     { return t.root }
func (t *CompactArchive) NodeCount() int { return len(t.nodes) }

// ExpandedNodeCount counts the original persistent node layout exactly,
// excluding the separately stored root, without allocating that layout.
func (t *CompactArchive) ExpandedNodeCount() int {
	if len(t.leaves) == 0 {
		return 0
	}
	n := 256
	for i := 1; i < len(t.leaves); i++ {
		n += 256 - commonPrefix(t.leaves[i-1].key, t.leaves[i].key)
	}
	return n
}
func (t *CompactArchive) Prove(r Record) (Proof, error) {
	var p Proof
	k, e := key(r)
	if e != nil {
		return p, e
	}
	for d := range p {
		p[d] = empty[d+1]
	}
	for at, start := t.top, 0; at >= 0; {
		n := t.nodes[at]
		d := commonPrefix(k, n.key)
		if d < int(n.depth) {
			if d < start {
				return Proof{}, errors.New("compact path invariant")
			}
			p[d] = lift(n, d+1)
			break
		}
		if n.depth == 256 {
			break
		}
		split := int(n.depth)
		next, sib := n.left, n.right
		if bit(k, split) == 1 {
			next, sib = sib, next
		}
		p[split] = lift(t.nodes[sib], split+1)
		at, start = next, split+1
	}
	return p, nil
}

// Canonical ordered leaf pages preserve source IDs and evidence. No expanded
// internal nodes are persisted in this archive format. Recovery reconstructs
// the tree and compares it with an independently retained root/count.
// Append-only private review codec: existing kind indexes never change.
var compactKinds = []string{"burn", "creator-funding", "claim-keeper-close", "claim-journal-close", "evm-receipt", "hybrid-owner-close", "hybrid-owner-operation"}

func (t *CompactArchive) Page(index int) ([]byte, error) {
	if index < 0 || index >= t.PageCount() {
		return nil, errors.New("compact page index")
	}
	start := index * CompactPageLimit
	end := start + CompactPageLimit
	if end > len(t.leaves) {
		end = len(t.leaves)
	}
	raw := make([]byte, 6, 6+65*(end-start))
	binary.BigEndian.PutUint32(raw, uint32(index))
	binary.BigEndian.PutUint16(raw[4:], uint16(end-start))
	for _, l := range t.leaves[start:end] {
		for i, kind := range compactKinds {
			if l.record.Kind == kind {
				raw = append(raw, byte(i))
				break
			}
		}
		raw = append(raw, l.record.ID[:]...)
		raw = append(raw, l.record.Evidence[:]...)
	}
	return raw, nil
}
func (t *CompactArchive) PageCount() int {
	return (len(t.leaves) + CompactPageLimit - 1) / CompactPageLimit
}

// read must return exactly the requested page (and no extra pages from
// the archive inventory, enforced by the host). No writes or repair on error.
func RecoverCompactArchive(expected Hash, count int, read func(int) ([]byte, error)) (*CompactArchive, error) {
	if expected == (Hash{}) || count < 0 || count > CompactArchiveLimit || read == nil {
		return nil, errors.New("compact recovery scope")
	}
	ls := make([]compactLeaf, 0, count)
	for i := 0; len(ls) < count; i++ {
		raw, e := read(i)
		if e != nil {
			return nil, e
		}
		n := count - len(ls)
		if n > CompactPageLimit {
			n = CompactPageLimit
		}
		if len(raw) != 6+65*n || binary.BigEndian.Uint32(raw) != uint32(i) || int(binary.BigEndian.Uint16(raw[4:])) != n {
			return nil, errors.New("compact page framing")
		}
		for off := 6; off < len(raw); off += 65 {
			if int(raw[off]) >= len(compactKinds) {
				return nil, errors.New("compact page kind")
			}
			r := Record{Kind: compactKinds[raw[off]]}
			copy(r.ID[:], raw[off+1:off+33])
			copy(r.Evidence[:], raw[off+33:off+65])
			k, e := key(r)
			if e != nil {
				return nil, e
			}
			if len(ls) > 0 && bytes.Compare(ls[len(ls)-1].key[:], k[:]) >= 0 {
				return nil, errors.New("compact page ordering")
			}
			ls = append(ls, compactLeaf{k, r})
		}
	}
	t, e := buildOrderedCompact(ls)
	if e != nil {
		return nil, e
	}
	if t.root != expected {
		return nil, errors.New("compact recovery root mismatch")
	}
	return t, nil
}
