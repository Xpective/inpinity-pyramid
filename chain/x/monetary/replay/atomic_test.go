package replay

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/rand"
	"reflect"
	"strconv"
	"testing"
)

type memory map[string][]byte

func (m memory) Get(k []byte) []byte { return bytes.Clone(m[string(k)]) }
func (m memory) Set(k, v []byte)     { m[string(k)] = bytes.Clone(v) }
func (m memory) Delete(k []byte)     { delete(m, string(k)) }
func (m memory) cache() memory {
	n := memory{}
	for k, v := range m {
		n[k] = bytes.Clone(v)
	}
	return n
}
func rec(i uint64) Record {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], i)
	return Record{"burn", sha256.Sum256(b[:]), sha256.Sum256(append([]byte("evidence"), b[:]...))}
}
func TestAtomicStore(t *testing.T) {
	m := memory{}
	if _, e := StoreRoot(m); e == nil {
		t.Fatal("missing root")
	}
	if e := InitStore(m); e != nil {
		t.Fatal(e)
	}
	if e := InitStore(m); e == nil {
		t.Fatal("reinit")
	}
	root := EmptyRoot()
	ref := New()
	for i := uint64(1); i <= 32; i++ {
		r := rec(i)
		c := m.cache()
		next, e := StageInsert(c, root, r)
		if e != nil {
			t.Fatal(e)
		}
		if e = ref.Add(r); e != nil || next != ref.Root {
			t.Fatal("reference mismatch", e)
		}
		m = c
		root = next
		p, e := StoreProof(m, r)
		if e != nil || !Verify(root, r, p) {
			t.Fatal("proof", e)
		}
	}
	snapshot := m.cache()
	r := rec(3)
	r.Evidence = rec(999).Evidence
	if _, e := StageInsert(m, root, r); e == nil || !reflect.DeepEqual(m, snapshot) {
		t.Fatal("replay mutated store")
	}
	if _, e := StageInsert(m, EmptyRoot(), rec(33)); e == nil {
		t.Fatal("stale root")
	}
	c := m.cache()
	next, e := StageInsert(c, root, rec(33))
	if e != nil || next == root {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(m, snapshot) {
		t.Fatal("uncommitted write escaped")
	}
	m = c
	got, e := StoreRoot(m)
	if e != nil || got != next {
		t.Fatal("reopen", e)
	}
	k, _ := key(rec(34))
	bad := m.cache()
	bad.Set(nodeStorageKey(1, k), []byte{7})
	before := bad.cache()
	if _, e = StageInsert(bad, next, rec(34)); e == nil || !reflect.DeepEqual(bad, before) {
		t.Fatal("corruption accepted")
	}
}
func TestEconomicGuardAndRollback(t *testing.T) {
	m := memory{}
	_ = InitStore(m)
	before := m.cache()
	c := m.cache()
	if e := EnterEconomic(c); e != nil {
		t.Fatal(e)
	}
	if e := EnterEconomic(c.cache()); e == nil {
		t.Fatal("nested call accepted")
	}
	if _, e := StageInsert(c, EmptyRoot(), rec(1)); e != nil {
		t.Fatal(e)
	}
	c.Set([]byte("balance"), []byte("changed"))
	if !reflect.DeepEqual(m, before) {
		t.Fatal("failed parent escaped")
	}
	if e := LeaveEconomic(c); e != nil {
		t.Fatal(e)
	}
	m = c
	if m.Get(activeKey) != nil {
		t.Fatal("marker persisted")
	}
	if e := EnterEconomic(m); e != nil {
		t.Fatal("next independent operation blocked")
	}
	if e := LeaveEconomic(m); e != nil {
		t.Fatal(e)
	}
}

// A write overlay models SDK CacheContext: read through to parent, publish
// only the modified keys. It is not the Cosmos SDK implementation.
type overlay struct {
	parent  KV
	writes  memory
	deleted map[string]bool
}

func newOverlay(parent KV) *overlay { return &overlay{parent, memory{}, map[string]bool{}} }
func (c *overlay) Get(k []byte) []byte {
	if c.deleted[string(k)] {
		return nil
	}
	if v, ok := c.writes[string(k)]; ok {
		return bytes.Clone(v)
	}
	return c.parent.Get(k)
}
func (c *overlay) Set(k, v []byte) { delete(c.deleted, string(k)); c.writes.Set(k, v) }
func (c *overlay) Delete(k []byte) { c.writes.Delete(k); c.deleted[string(k)] = true }
func (c *overlay) publish() {
	for k := range c.deleted {
		c.parent.Delete([]byte(k))
	}
	for k, v := range c.writes {
		c.parent.Set([]byte(k), v)
	}
}
func TestRandomEconomicSequences(t *testing.T) { runEconomicSequence(t, 20261226) }

func TestEconomicPropertySeeds(t *testing.T) {
	for seed := int64(1); seed <= 8; seed++ {
		t.Run(strconv.FormatInt(seed, 10), func(t *testing.T) { runEconomicSequence(t, seed) })
	}
}

func runEconomicSequence(t *testing.T, seed int64) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	m := memory{}
	_ = InitStore(m)
	ref := New()
	seen := map[uint64]bool{}
	root := EmptyRoot()
	accepted, rejected, rolled, unfunded := 0, 0, 0, 0
	// Model transfer-only settlement and reserve protection, not actual SDK money.
	keys := [][]byte{[]byte("owner"), []byte("reserve"), []byte("recipient")}
	model := []int{1000, 500, 0}
	held := 300
	read := func(s KV, i int) int {
		n, e := strconv.Atoi(string(s.Get(keys[i])))
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	for i, n := range model {
		m.Set(keys[i], []byte(strconv.Itoa(n)))
	}
	for i := 0; i < 2000; i++ {
		id := uint64(rng.Intn(250) + 1)
		r := rec(id)
		c := newOverlay(m)
		from, to := rng.Intn(3), rng.Intn(3)
		if to == from {
			to = (to + 1) % 3
		}
		amount := rng.Intn(60) + 1
		if e := EnterEconomic(c); e != nil {
			t.Fatal(e)
		}
		if seen[id] {
			if _, e := StageInsert(c, root, r); e == nil {
				t.Fatal("duplicate", i)
			}
			rejected++
			continue
		}
		next, e := StageInsert(c, root, r)
		if e != nil {
			t.Fatal(i, e)
		}
		if read(c, from) < amount || (from == 1 && read(c, from)-amount < held) {
			unfunded++
			continue
		}
		c.Set(keys[from], []byte(strconv.Itoa(read(c, from)-amount)))
		c.Set(keys[to], []byte(strconv.Itoa(read(c, to)+amount)))
		if rng.Intn(4) == 0 {
			rolled++
			continue
		}
		if e = LeaveEconomic(c); e != nil {
			t.Fatal(e)
		}
		c.publish()
		if e = ref.Add(r); e != nil || ref.Root != next {
			t.Fatal("root disagreement", i, e)
		}
		root = next
		seen[id] = true
		accepted++
		model[from] -= amount
		model[to] += amount
		for j, want := range model {
			if read(m, j) != want {
				t.Fatal("balance disagreement", i)
			}
		}
		if model[0]+model[1]+model[2] != 1500 || model[1] < held || m.Get(activeKey) != nil {
			t.Fatal("economic invariant", i)
		}
	}
	got, e := StoreRoot(m)
	if e != nil || got != root {
		t.Fatal("final root", e)
	}
	t.Logf("2000 operations: %d committed, %d rejected duplicates, %d discarded, %d underfunded", accepted, rejected, rolled, unfunded)
}

func TestAtomicGateway(t *testing.T) {
	m := memory{}
	if e := InitStore(m); e != nil {
		t.Fatal(e)
	}
	start := m.cache()
	begin := func(parent KV) func() (KV, func()) {
		return func() (KV, func()) { c := newOverlay(parent); return c, c.publish }
	}
	aborted := func(c KV) error {
		if _, e := StageInsert(c, EmptyRoot(), rec(1)); e != nil {
			return e
		}
		c.Set([]byte("bank"), []byte("staged"))
		return errors.New("late keeper failure")
	}
	if e := WithEconomicCache(begin(m), aborted); e == nil || !reflect.DeepEqual(m, start) {
		t.Fatal("late failure published")
	}
	if e := WithEconomicCache(begin(m), func(c KV) error {
		return WithEconomicCache(begin(c), func(KV) error { t.Fatal("nested action ran"); return nil })
	}); e == nil || !reflect.DeepEqual(m, start) {
		t.Fatal("reentrant parent changed")
	}
	if e := WithEconomicCache(begin(m), func(c KV) error {
		if _, e := StageInsert(c, EmptyRoot(), rec(1)); e != nil {
			return e
		}
		c.Set([]byte("bank"), []byte("committed"))
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	root, e := StoreRoot(m)
	if e != nil || root == EmptyRoot() || string(m.Get([]byte("bank"))) != "committed" || m.Get(activeKey) != nil {
		t.Fatal("commit mismatch", e)
	}
}

// A backend may retain the supplied value slices. StageInsert must not
// expose reused hash-buffer storage to any of its stored ancestors.
type noCopyMemory map[string][]byte

func (m noCopyMemory) Get(k []byte) []byte { return m[string(k)] }
func (m noCopyMemory) Set(k, v []byte)     { m[string(k)] = v }
func (m noCopyMemory) Delete(k []byte)     { delete(m, string(k)) }
func TestStoreValueOwnership(t *testing.T) {
	m := noCopyMemory{}
	if e := InitStore(m); e != nil {
		t.Fatal(e)
	}
	root := EmptyRoot()
	ref := New()
	for i := uint64(1); i <= 16; i++ {
		r := rec(i)
		next, e := StageInsert(m, root, r)
		if e != nil {
			t.Fatal(e)
		}
		if e = ref.Add(r); e != nil || ref.Root != next {
			t.Fatal("wrong root", e)
		}
		root = next
		for j := uint64(1); j <= i; j++ {
			p, e := StoreProof(m, rec(j))
			if e != nil || !Verify(root, rec(j), p) {
				t.Fatal("aliased store value", i, j, e)
			}
		}
	}
}

func TestDualClosureRollback(t *testing.T) {
	m := memory{}
	if e := InitStore(m); e != nil {
		t.Fatal(e)
	}
	first, second := rec(1), rec(2)
	first.Kind = "claim-keeper-close"
	second.Kind = "claim-journal-close"
	second.Evidence = first.Evidence
	begin := func() (KV, func()) { c := newOverlay(m); return c, c.publish }
	root := EmptyRoot()
	if e := WithEconomicCache(begin, func(c KV) error { var e error; root, e = stageRecords(c, root, []Record{first, second}); return e }); e != nil {
		t.Fatal(e)
	}
	nextFirst := rec(3)
	nextFirst.Kind = first.Kind
	reused := second
	reused.Evidence = nextFirst.Evidence
	before := m.cache()
	if e := WithEconomicCache(begin, func(c KV) error { _, e := stageRecords(c, root, []Record{nextFirst, reused}); return e }); e == nil || !reflect.DeepEqual(before, m) {
		t.Fatal("partial dual closure published")
	}
	nextSecond := rec(4)
	nextSecond.Kind = second.Kind
	nextSecond.Evidence = nextFirst.Evidence
	if e := WithEconomicCache(begin, func(c KV) error {
		var e error
		root, e = stageRecords(c, root, []Record{nextFirst, nextSecond})
		return e
	}); e != nil {
		t.Fatal(e)
	}
	for _, r := range []Record{first, second, nextFirst, nextSecond} {
		p, e := StoreProof(m, r)
		if e != nil || !Verify(root, r, p) {
			t.Fatal("closure proof", e)
		}
	}
}
