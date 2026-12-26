package replay

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// CompactStore uses the same sparse commitment as Tree and CompactArchive.
// A fork stores two authenticated child references; unary paths are implicit.
// This separate private format is NOT a silent upgrade of the expanded store.
// All writes must be published through the host's single transaction cache.
var compactRootKey = []byte("economic-replay/compact/v1/root")
var compactNodePrefix = []byte("economic-replay/compact/v1/node/")

const compactRefSize = 66

type compactRef struct {
	depth     uint16
	key, hash Hash
}

func (r compactRef) node() compactNode { return compactNode{key: r.key, hash: r.hash, depth: r.depth} }
func (r compactRef) valid() bool {
	return r.depth <= 256 && r.hash != (Hash{}) && r.hash != empty[r.depth]
}
func refBytes(r compactRef) []byte {
	b := binary.BigEndian.AppendUint16(nil, r.depth)
	b = append(b, r.key[:]...)
	return append(b, r.hash[:]...)
}
func decodeRef(b []byte) (compactRef, error) {
	var r compactRef
	if len(b) != compactRefSize {
		return r, errors.New("compact ref length")
	}
	r.depth = binary.BigEndian.Uint16(b)
	copy(r.key[:], b[2:34])
	copy(r.hash[:], b[34:])
	if !r.valid() {
		return compactRef{}, errors.New("compact ref invalid")
	}
	return r, nil
}
func compactStoreKey(r compactRef) []byte {
	b := append([]byte{}, compactNodePrefix...)
	b = binary.BigEndian.AppendUint16(b, r.depth)
	p := prefix(r.key, int(r.depth))
	return append(b, p[:]...)
}
func recordBytes(r Record) ([]byte, error) {
	if _, err := key(r); err != nil {
		return nil, err
	}
	for i, k := range compactKinds {
		if r.Kind == k {
			b := []byte{byte(i)}
			b = append(b, r.ID[:]...)
			return append(b, r.Evidence[:]...), nil
		}
	}
	return nil, errors.New("compact record kind")
}
func decodeRecord(b []byte) (Record, error) {
	var r Record
	if len(b) != 65 || int(b[0]) >= len(compactKinds) {
		return r, errors.New("compact record framing")
	}
	r.Kind = compactKinds[b[0]]
	copy(r.ID[:], b[1:33])
	copy(r.Evidence[:], b[33:])
	_, err := key(r)
	return r, err
}
func compactFork(left, right compactRef) (compactRef, error) {
	d := commonPrefix(left.key, right.key)
	if d >= int(left.depth) || d >= int(right.depth) || bit(left.key, d) != 0 || bit(right.key, d) != 1 {
		return compactRef{}, errors.New("compact fork shape")
	}
	h := compactBranch(lift(left.node(), d+1), lift(right.node(), d+1))
	return compactRef{uint16(d), left.key, h}, nil
}
func readCompactNode(s KV, r compactRef) (left, right compactRef, err error) {
	raw := s.Get(compactStoreKey(r))
	if r.depth == 256 {
		v, e := decodeRecord(raw)
		if e != nil {
			return left, right, e
		}
		k, e := key(v)
		if e != nil || k != r.key || leaf(k, v.Evidence) != r.hash {
			return left, right, errors.New("compact leaf mismatch")
		}
		return left, right, nil
	}
	if len(raw) != 2*compactRefSize {
		return left, right, errors.New("compact fork framing")
	}
	left, err = decodeRef(raw[:compactRefSize])
	if err != nil {
		return
	}
	right, err = decodeRef(raw[compactRefSize:])
	if err != nil {
		return
	}
	got, e := compactFork(left, right)
	if e != nil || got != r {
		err = errors.New("compact fork commitment")
	}
	return
}
func InitCompactStore(s KV) error {
	if s == nil || s.Get(compactRootKey) != nil || s.Get(rootKey) != nil {
		return errors.New("compact init scope")
	}
	// The host must enforce a completely empty dedicated store on bootstrap.
	s.Set(compactRootKey, make([]byte, 8))
	return nil
}
func compactHead(s KV) (compactRef, uint64, Hash, error) {
	var r compactRef
	if s == nil {
		return r, 0, Hash{}, errors.New("nil compact store")
	}
	return decodeCompactHead(s.Get(compactRootKey))
}

func decodeCompactHead(b []byte) (compactRef, uint64, Hash, error) {
 var r compactRef
 if len(b) != 8 && len(b) != 8+compactRefSize {
		return r, 0, Hash{}, errors.New("compact head framing")
	}
	n := binary.BigEndian.Uint64(b)
	if n > CompactArchiveLimit {
		return r, 0, Hash{}, errors.New("compact count bound")
	}
	if n == 0 {
		if len(b) != 8 {
			return r, 0, Hash{}, errors.New("nonempty zero count")
		}
		return r, 0, EmptyRoot(), nil
	}
	if len(b) != 8+compactRefSize {
		return r, 0, Hash{}, errors.New("missing compact root")
	}
	r, e := decodeRef(b[8:])
	if e != nil {
		return r, 0, Hash{}, e
	}
	return r, n, lift(r.node(), 0), nil
}
func CompactStoreRoot(s KV) (Hash, uint64, error) { _, n, h, e := compactHead(s); return h, n, e }

type compactPathStep struct {
	left, right compactRef
	rightward   bool
}

// Read and validate each visited fork/leaf against the authenticated path.
// A proof authenticates the skipped sibling commitments, not their storage
// availability. Full recovery independently checks the exact stored roster.
func compactPath(s KV, k Hash, top compactRef, n uint64) (Proof, []compactPathStep, compactRef, bool, error) {
	var p Proof
	for d := range p {
		p[d] = empty[d+1]
	}
	var path []compactPathStep
	if n == 0 {
		return p, path, compactRef{}, false, nil
	}
	cur := top
	for {
		l, r, e := readCompactNode(s, cur)
		if e != nil {
			return Proof{}, nil, compactRef{}, false, e
		}
		d := commonPrefix(k, cur.key)
		if d < int(cur.depth) {
			p[d] = lift(cur.node(), d+1)
			return p, path, cur, false, nil
		}
		if cur.depth == 256 {
			return p, path, cur, true, nil
		}
		split := int(cur.depth)
		rightward := bit(k, split) == 1
		path = append(path, compactPathStep{l, r, rightward})
		if rightward {
			p[split] = lift(l.node(), split+1)
			cur = r
		} else {
			p[split] = lift(r.node(), split+1)
			cur = l
		}
	}
}
func CompactStoreProof(s KV, expected Hash, r Record) (Proof, error) {
	top, n, h, e := compactHead(s)
	if e != nil || h != expected {
		return Proof{}, errors.New("compact root mismatch")
	}
	k, e := key(r)
	if e != nil {
		return Proof{}, e
	}
	p, _, _, _, e := compactPath(s, k, top, n)
	return p, e
}

type compactWrite struct {
	ref compactRef
	raw []byte
}

// StageCompactInsert validates the trusted root, absence proof and all
// affected forks before writing. It writes one leaf, at most one new fork,
// the changed ancestors, and the head. No expanded unary nodes are written.
// expectedCount is an independent host anchor, not part of the sparse hash.
func StageCompactInsert(s KV, expected Hash, expectedCount uint64, r Record) (Hash, uint64, error) {
	fail := func(e error) (Hash, uint64, error) { return Hash{}, 0, e }
	top, n, h, e := compactHead(s)
	if e != nil || h != expected || n != expectedCount || n >= CompactArchiveLimit {
		return fail(errors.New("compact insertion anchor or bound"))
	}
	k, e := key(r)
	if e != nil {
		return fail(e)
	}
	p, path, old, occupied, e := compactPath(s, k, top, n)
	if e != nil {
		return fail(e)
	}
	if occupied {
		return fail(errors.New("compact identity occupied"))
	}
	want, e := Insert(h, r, p)
	if e != nil {
		return fail(e)
	}
	raw, e := recordBytes(r)
	if e != nil {
		return fail(e)
	}
	cur := compactRef{256, k, leaf(k, r.Evidence)}
	if s.Get(compactStoreKey(cur)) != nil {
		return fail(errors.New("orphan compact leaf"))
	}
	writes := []compactWrite{{cur, raw}}
	fork := func(l, r compactRef, newFork bool) error {
		next, e := compactFork(l, r)
		if e != nil {
			return e
		}
		if newFork && s.Get(compactStoreKey(next)) != nil {
			return errors.New("orphan compact fork")
		}
		writes = append(writes, compactWrite{next, append(refBytes(l), refBytes(r)...)})
		cur = next
		return nil
	}
	if n > 0 {
		d := commonPrefix(k, old.key)
		if bit(k, d) == 0 {
			e = fork(cur, old, true)
		} else {
			e = fork(old, cur, true)
		}
		if e != nil {
			return fail(e)
		}
	}
	for i := len(path) - 1; i >= 0; i-- {
		v := path[i]
		if v.rightward {
			e = fork(v.left, cur, false)
		} else {
			e = fork(cur, v.right, false)
		}
		if e != nil {
			return fail(e)
		}
	}
	if lift(cur.node(), 0) != want {
		return fail(errors.New("compact new root mismatch"))
	}
	for _, w := range writes {
		s.Set(compactStoreKey(w.ref), bytes.Clone(w.raw))
	}
	s.Set(compactRootKey, append(binary.BigEndian.AppendUint64(nil, n+1), refBytes(cur)...))
	return want, n + 1, nil
}

// ReviewCompactStore compares the exact compact keyspace with a separately
// authenticated complete roster, rejecting orphan nodes and missing children.
// This is an off-chain/maintenance operation, not a per-transaction scan.
func ReviewCompactStore(s KV, expected Hash, roster []Record, visit VisitKV) error {
	if visit == nil {
		return errors.New("missing compact visitor")
	}
	t, e := BuildCompactArchive(roster)
	if e != nil {
		return e
	}
	if t.Root() != expected {
		return errors.New("compact recovery roster root")
	}
	root, n, e := CompactStoreRoot(s)
	if e != nil || root != expected || n != uint64(len(roster)) || s.Get(activeKey) != nil {
		return errors.New("compact recovery head")
	}
	keys := make(map[string][]byte, t.NodeCount())
	for _, v := range t.nodes {
		ref := compactRef{v.depth, v.key, v.hash}
		var raw []byte
		if v.depth == 256 {
			// Read and authenticate the stored leaf. The independently rebuilt root
			// binds every leaf ID and evidence; no separate money ledger is created.
			raw = s.Get(compactStoreKey(ref))
			if _, _, e = readCompactNode(s, ref); e != nil {
				return e
			}
		} else {
			l, r := t.nodes[v.left], t.nodes[v.right]
			raw = append(refBytes(compactRef{l.depth, l.key, l.hash}), refBytes(compactRef{r.depth, r.key, r.hash})...)
		}
		keys[string(compactStoreKey(ref))] = bytes.Clone(raw)
	}
	// Dedicated store: bind the canonical head to the rebuilt tree as well
	// as the nodes, and require the visitor to enumerate the entire keyspace.
	head := binary.BigEndian.AppendUint64(nil, n)
	if n != 0 {
		v := t.nodes[t.top]
		head = append(head, refBytes(compactRef{v.depth, v.key, v.hash})...)
	}
	keys[string(compactRootKey)] = head
	e = visit(func(k, v []byte) error {
		want, ok := keys[string(k)]
		if !ok || !bytes.Equal(want, v) {
			return errors.New("compact recovery key mismatch")
		}
		delete(keys, string(k))
		return nil
	})
	if e != nil {
		return e
	}
	if len(keys) != 0 {
		return errors.New("compact recovery missing nodes")
	}
	return nil
}
