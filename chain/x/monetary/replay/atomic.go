package replay

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// KV is the narrow interface shared by an SDK cached KVStore and the test store.
// The caller MUST supply a cache and publish only after all economic writes pass.
// No process-global mutex or consensus file IO is used.
type KV interface {
	Get([]byte) []byte
	Set([]byte, []byte)
	Delete([]byte)
}

var rootKey = []byte("economic-replay/prototype/v1/root")

func nodeStorageKey(d int, k Hash) []byte {
	b := append([]byte("economic-replay/prototype/v1/node/"), 0, 0)
	binary.BigEndian.PutUint16(b[len(b)-2:], uint16(d))
	p := prefix(k, d)
	return append(b, p[:]...)
}
func readNode(s KV, d int, k Hash) (Hash, error) {
	raw := s.Get(nodeStorageKey(d, k))
	if raw == nil {
		return empty[d], nil
	}
	var h Hash
	if len(raw) != 32 {
		return h, errors.New("malformed node")
	}
	copy(h[:], raw)
	if h == empty[d] || h == (Hash{}) {
		return Hash{}, errors.New("noncanonical node")
	}
	return h, nil
}

// Explicit bootstrap is separate from loading an existing root. Missing roots
// are never silently interpreted as an empty already-initialized store.
func InitStore(s KV) error {
	if s.Get(rootKey) != nil {
		return errors.New("already initialized")
	}
	r := EmptyRoot()
	s.Set(rootKey, r[:])
	return nil
}
func StoreRoot(s KV) (Hash, error) {
	raw := s.Get(rootKey)
	var h Hash
	if len(raw) != 32 {
		return h, errors.New("missing or malformed root")
	}
	copy(h[:], raw)
	if h == (Hash{}) {
		return Hash{}, errors.New("zero root")
	}
	return h, nil
}
func StoreProof(s KV, r Record) (Proof, error) {
	var p Proof
	k, e := key(r)
	if e != nil {
		return p, e
	}
	for d := 0; d < 256; d++ {
		sib := k
		sib[d/8] ^= 1 << uint(7-d%8)
		p[d], e = readNode(s, d+1, sib)
		if e != nil {
			return Proof{}, e
		}
	}
	return p, nil
}

// All validation happens before the first write. The independently expected
// root rejects stale snapshots, and the proof authenticates the absence path.
// Must run inside a single-threaded transaction cache; not a concurrent CAS.
func StageInsert(s KV, expected Hash, r Record) (Hash, error) {
	root, e := StoreRoot(s)
	if e != nil || root != expected {
		return Hash{}, errors.New("stale or invalid root")
	}
	k, e := key(r)
	if e != nil {
		return Hash{}, e
	}
	old, e := readNode(s, 256, k)
	if e != nil || old != empty[256] {
		return Hash{}, errors.New("occupied or corrupt leaf")
	}
	p, e := StoreProof(s, r)
	if e != nil {
		return Hash{}, e
	}
	next, e := Insert(root, r, p)
	if e != nil {
		return Hash{}, e
	}
	// Verify every cached ancestor on the path, not just the sibling proof.
	v := empty[256]
	for d := 255; d >= 0; d-- {
		if bit(k, d) == 0 {
			v = branch(v, p[d])
		} else {
			v = branch(p[d], v)
		}
		if d > 0 {
			stored, e := readNode(s, d, k)
			if e != nil || stored != v {
				return Hash{}, errors.New("inconsistent ancestor")
			}
		}
	}
	v = leaf(k, r.Evidence)
	s.Set(nodeStorageKey(256, k), bytes.Clone(v[:]))
	for d := 255; d >= 1; d-- {
		if bit(k, d) == 0 {
			v = branch(v, p[d])
		} else {
			v = branch(p[d], v)
		}
		s.Set(nodeStorageKey(d, k), bytes.Clone(v[:]))
	}
	s.Set(rootKey, next[:])
	return next, nil
}

// Transaction-wide marker. It must be stored in the SAME cached context
// and shared by every participating economic writer. A nested call cannot
// acquire it even for a different operation. A failed operation must discard
// the outer cache. No callback receives the publish function.
var activeKey = []byte("economic-replay/prototype/v1/active")

func EnterEconomic(s KV) error {
	if s.Get(activeKey) != nil {
		return errors.New("nested economic write")
	}
	s.Set(activeKey, []byte{1})
	return nil
}
func LeaveEconomic(s KV) error {
	if !bytes.Equal(s.Get(activeKey), []byte{1}) {
		return errors.New("invalid economic marker")
	}
	s.Delete(activeKey)
	return nil
}

// WithEconomicCache owns the sole publish callback. An adapter must create
// the child cache from the supplied parent context, not a new root context.
// A real SDK adapter also supplies the matching cached bank context; this
// generic prototype deliberately has no authority over actual SDK writes.
func WithEconomicCache(begin func() (KV, func()), action func(KV) error) error {
	if begin == nil || action == nil {
		return errors.New("missing cache or action")
	}
	child, publish := begin()
	if child == nil || publish == nil {
		return errors.New("invalid cache")
	}
	if e := EnterEconomic(child); e != nil {
		return e
	}
	if e := action(child); e != nil {
		return e
	}
	if e := LeaveEconomic(child); e != nil {
		return e
	}
	publish()
	return nil
}

// stageRecords is used only inside a disposable child cache. In case of
// a later duplicate the caller MUST discard that entire cache.
func stageRecords(s KV, root Hash, records []Record) (Hash, error) {
	if len(records) < 1 || len(records) > 2 {
		return Hash{}, errors.New("economic record batch size")
	}
	for _, r := range records {
		next, err := StageInsert(s, root, r)
		if err != nil {
			return Hash{}, err
		}
		root = next
	}
	return root, nil
}
