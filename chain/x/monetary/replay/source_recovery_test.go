package replay

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestSourceBindingAndReplay(t *testing.T) {
	h := func(s string) Hash { return sha256.Sum256([]byte(s)) }
	c := SourceCheckpoint{"chain", h("genesis"), h("root"), 7}
	a, err := sourceRecord(c, "burn", h("operation"), h("passport"))
	if err != nil {
		t.Fatal(err)
	}
	tree := New()
	if err = tree.Add(a); err != nil {
		t.Fatal(err)
	}
	c.Height++
	c.AppHash = h("successor root")
	b, err := sourceRecord(c, "burn", a.ID, h("new passport"))
	if err != nil || a.Evidence == b.Evidence {
		t.Fatal("source binding", err)
	}
	if err = tree.Add(b); err == nil {
		t.Fatal("same operation replayed at successor root")
	}
	pair, err := sourceClosure(c, h("keeper"), h("journal"), h("receipt"))
	if err != nil || pair[0].Evidence != pair[1].Evidence {
		t.Fatal("closure pair", err)
	}
	altered, err := sourceClosure(c, h("keeper"), h("other journal"), h("receipt"))
	if err != nil || altered[0].Evidence == pair[0].Evidence {
		t.Fatal("mixed closure pair", err)
	}
	if _, err = sourceClosure(c, h("keeper"), h("keeper"), h("receipt")); err == nil {
		t.Fatal("same IDs")
	}
	c.Genesis = Hash{}
	if _, err = sourceRecord(c, "burn", a.ID, h("passport")); err == nil {
		t.Fatal("missing genesis")
	}
}

type recoveryKV map[string][]byte

func (s recoveryKV) Get(k []byte) []byte { return s[string(k)] }
func (s recoveryKV) Set(k, v []byte)     { s[string(k)] = append([]byte(nil), v...) }
func (s recoveryKV) Delete(k []byte)     { delete(s, string(k)) }
func (s recoveryKV) Visit(fn func([]byte, []byte) error) error {
	for k, v := range s {
		if err := fn([]byte(k), v); err != nil {
			return err
		}
	}
	return nil
}
func TestRecoveryExactNodeRoster(t *testing.T) {
	s := recoveryKV{}
	if err := InitStore(s); err != nil {
		t.Fatal(err)
	}
	root := EmptyRoot()
	roster := []Record{}
	for i := 0; i < 64; i++ {
		r := Record{"burn", sha256.Sum256([]byte(fmt.Sprint(i))), sha256.Sum256([]byte(fmt.Sprintf("value-%d", i)))}
		var err error
		root, err = StageInsert(s, root, r)
		if err != nil {
			t.Fatal(err)
		}
		roster = append(roster, r)
	}
	got, err := ReviewStoredRoster(s, root, roster, s.Visit)
	if err != nil || got.Records != 64 {
		t.Fatal(got, err)
	}
	t.Logf("64 identities, %d stored nodes", got.Nodes)
	if _, err = ReviewStoredRoster(s, root, roster[:63], s.Visit); err == nil {
		t.Fatal("truncated roster")
	}
	k, _ := key(roster[0])
	nk := nodeStorageKey(256, k)
	original := s.Get(nk)
	s.Delete(nk)
	if _, err = ReviewStoredRoster(s, root, roster, s.Visit); err == nil {
		t.Fatal("missing node")
	}
	s.Set(nk, original)
	s.Set(nk, make([]byte, 32))
	if _, err = ReviewStoredRoster(s, root, roster, s.Visit); err == nil {
		t.Fatal("altered node")
	}
	s.Set(nk, original)
	orphan := nodeStorageKey(256, sha256.Sum256([]byte("orphan")))
	s.Set(orphan, original)
	if _, err = ReviewStoredRoster(s, root, roster, s.Visit); err == nil {
		t.Fatal("orphan node")
	}
	s.Delete(orphan)
	s.Set(activeKey, []byte{1})
	if _, err = ReviewStoredRoster(s, root, roster, s.Visit); err == nil {
		t.Fatal("unfinished cache")
	}
	s.Delete(activeKey)
	if _, err = ReviewStoredRoster(s, root, roster, s.Visit); err != nil {
		t.Fatal(err)
	}
}
