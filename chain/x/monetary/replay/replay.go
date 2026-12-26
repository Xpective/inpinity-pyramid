// Local feasibility prototype, not production integration.
package replay

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

type Hash [32]byte
type Proof [256]Hash

type Record struct {
	Kind         string
	ID, Evidence Hash
}

func digest(domain byte, parts ...[]byte) Hash {
	h := sha256.New()
	h.Write([]byte("inpinity.replay.prototype.v1\x00"))
	h.Write([]byte{domain})
	for _, p := range parts {
		var l [4]byte
		binary.BigEndian.PutUint32(l[:], uint32(len(p)))
		h.Write(l[:])
		h.Write(p)
	}
	var out Hash
	copy(out[:], h.Sum(nil))
	return out
}
func key(r Record) (Hash, error) {
	switch r.Kind {
	case "burn", "creator-funding", "claim-keeper-close", "claim-journal-close", "evm-receipt", "hybrid-owner-close", "hybrid-owner-operation":
	default:
		return Hash{}, errors.New("namespace")
	}
	if r.ID == (Hash{}) || r.Evidence == (Hash{}) {
		return Hash{}, errors.New("zero identity")
	}
	return digest(1, []byte(r.Kind), r.ID[:]), nil
}
func leaf(k, e Hash) Hash   { return digest(2, k[:], e[:]) }
func branch(l, r Hash) Hash { return digest(3, l[:], r[:]) }

var empty = func() [257]Hash {
	var e [257]Hash
	e[256] = digest(4)
	for d := 255; d >= 0; d-- {
		e[d] = branch(e[d+1], e[d+1])
	}
	return e
}()

func EmptyRoot() Hash        { return empty[0] }
func bit(k Hash, d int) byte { return (k[d/8] >> uint(7-d%8)) & 1 }
func ascend(k, value Hash, p Proof) Hash {
	for d := 255; d >= 0; d-- {
		if bit(k, d) == 0 {
			value = branch(value, p[d])
		} else {
			value = branch(p[d], value)
		}
	}
	return value
}

// Stateless insertion requires a valid absence proof for the trusted old root.
// A different evidence digest cannot change the path determined by the ID.
func Insert(root Hash, r Record, p Proof) (Hash, error) {
	k, e := key(r)
	if e != nil {
		return Hash{}, e
	}
	if ascend(k, empty[256], p) != root {
		return Hash{}, errors.New("not absent at trusted root")
	}
	return ascend(k, leaf(k, r.Evidence), p), nil
}
func Verify(root Hash, r Record, p Proof) bool {
	k, e := key(r)
	return e == nil && ascend(k, leaf(k, r.Evidence), p) == root
}

// Test-only in-memory prover. A real implementation needs persistent node
// storage, authenticated root publication and transactional crash recovery.
type nodeKey struct {
	Depth  uint16
	Prefix Hash
}
type Tree struct {
	nodes map[nodeKey]Hash
	Root  Hash
}

func New() *Tree { return &Tree{map[nodeKey]Hash{}, EmptyRoot()} }
func prefix(k Hash, d int) Hash {
	for i := (d + 7) / 8; i < 32; i++ {
		k[i] = 0
	}
	if d%8 != 0 {
		k[d/8] &= byte(0xff << uint(8-d%8))
	}
	return k
}
func (t *Tree) get(d int, k Hash) Hash {
	if h, ok := t.nodes[nodeKey{uint16(d), prefix(k, d)}]; ok {
		return h
	}
	return empty[d]
}
func (t *Tree) Prove(r Record) (Proof, error) {
	var p Proof
	k, e := key(r)
	if e != nil {
		return p, e
	}
	for d := 0; d < 256; d++ {
		s := k
		s[d/8] ^= 1 << uint(7-d%8)
		p[d] = t.get(d+1, s)
	}
	return p, nil
}
func (t *Tree) Add(r Record) error {
	p, e := t.Prove(r)
	if e != nil {
		return e
	}
	next, e := Insert(t.Root, r, p)
	if e != nil {
		return e
	}
	k, _ := key(r)
	v := leaf(k, r.Evidence)
	t.nodes[nodeKey{256, k}] = v
	for d := 255; d >= 0; d-- {
		if bit(k, d) == 0 {
			v = branch(v, p[d])
		} else {
			v = branch(p[d], v)
		}
		t.nodes[nodeKey{uint16(d), prefix(k, d)}] = v
	}
	t.Root = next
	return nil
}
