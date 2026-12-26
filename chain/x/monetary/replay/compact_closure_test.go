package replay

import (
	"crypto/sha256"
	"reflect"
	"testing"
)

func TestCompactClosureAtomicPair(t *testing.T) {
	h := func(s string) Hash { return sha256.Sum256([]byte(s)) }
	c := SourceCheckpoint{"chain", h("genesis"), h("root"), 9}
	pair, err := sourceClosure(c, h("keeper"), h("journal"), h("receipt"))
	if err != nil {
		t.Fatal(err)
	}
	s := memory{}
	if err = InitCompactStore(s); err != nil {
		t.Fatal(err)
	}
	begin := func() (KV, func()) { child := newOverlay(s); return child, child.publish }
	root, n, err := RegisterCompactClosure(begin, EmptyRoot(), 0, pair)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if err = ReviewCompactStore(s, root, pair[:], compactVisit(s)); err != nil {
		t.Fatal(err)
	}
	snapshot := s.cache()
	// Same journal identity, newly supplied keeper identity. The first
	// insertion succeeds in the child, then the second must roll it back.
	next, err := sourceClosure(c, h("other keeper"), pair[1].ID, h("other receipt"))
	if err != nil {
		t.Fatal(err)
	}
	if r, k, e := RegisterCompactClosure(begin, root, n, next); e == nil || r != (Hash{}) || k != 0 || !reflect.DeepEqual(s, snapshot) {
		t.Fatal("partial closure published")
	}
	mixed := pair
	mixed[1].Evidence = h("foreign evidence")
	if _, _, e := RegisterCompactClosure(begin, root, n, mixed); e == nil || !reflect.DeepEqual(s, snapshot) {
		t.Fatal("mixed pair")
	}
	if _, _, e := RegisterCompactClosure(begin, root, n, pair); e == nil || !reflect.DeepEqual(s, snapshot) {
		t.Fatal("replay")
	}
	c.AppHash = h("successor root")
	c.Height++
	migrated, err := sourceClosure(c, pair[0].ID, pair[1].ID, h("receipt"))
	if err != nil {
		t.Fatal(err)
	}
	if migrated[0].Evidence == pair[0].Evidence {
		t.Fatal("checkpoint not bound")
	}
	if _, _, e := RegisterCompactClosure(begin, root, n, migrated); e == nil || !reflect.DeepEqual(s, snapshot) {
		t.Fatal("successor replay")
	}
	if _, _, e := RegisterCompactClosure(begin, EmptyRoot(), 0, next); e == nil || !reflect.DeepEqual(s, snapshot) {
		t.Fatal("stale head")
	}
}
