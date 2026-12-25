package replay

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func compactRecords(n int) []Record {
	out := make([]Record, n)
	for i := range out {
		var v [8]byte
		binary.BigEndian.PutUint64(v[:], uint64(i+1))
		out[i] = Record{Kind: "burn", ID: sha256.Sum256(v[:]), Evidence: sha256.Sum256(append([]byte("evidence"), v[:]...))}
	}
	return out
}
func TestCompactArchiveCompatibility(t *testing.T) {
	r := compactRecords(128)
	old := New()
	for _, v := range r {
		if e := old.Add(v); e != nil {
			t.Fatal(e)
		}
	}
	c, e := BuildCompactArchive(r)
	if e != nil || c.Root() != old.Root {
		t.Fatal("root compatibility", e)
	}
	if c.NodeCount() != 255 || c.ExpandedNodeCount() != len(old.nodes)-1 {
		t.Fatal("node accounting")
	}
	for _, v := range compactRecords(160) {
		p, e := c.Prove(v)
		if e != nil {
			t.Fatal(e)
		}
		want, e := old.Prove(v)
		if e != nil || p != want {
			t.Fatal("proof compatibility", e)
		}
	}
	p, _ := c.Prove(r[0])
	if _, e = Insert(c.Root(), r[0], p); e == nil {
		t.Fatal("duplicate accepted")
	}
	if _, e = BuildCompactArchive(append(r, r[0])); e == nil {
		t.Fatal("duplicate roster")
	}
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	rev, e := BuildCompactArchive(r)
	if e != nil || rev.Root() != c.Root() {
		t.Fatal("order-dependent root", e)
	}
	if compactBranch(r[0].ID, r[1].ID) != branch(r[0].ID, r[1].ID) {
		t.Fatal("branch preimage")
	}
}
func TestCompactArchivePages(t *testing.T) {
	r := compactRecords(1025)
	c, e := BuildCompactArchive(r)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	for i := 0; i < c.PageCount(); i++ {
		raw, e := c.Page(i)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dir, fmt.Sprint(i)), raw, 0600); e != nil {
			t.Fatal(e)
		}
	}
	read := func(i int) ([]byte, error) { return os.ReadFile(filepath.Join(dir, fmt.Sprint(i))) }
	out, e := RecoverCompactArchive(c.Root(), len(r), read)
	if e != nil || out.Root() != c.Root() {
		t.Fatal("recovery", e)
	}
	for _, name := range []string{"truncated", "altered", "wrong index", "missing", "duplicate", "unknown kind", "wrong root", "wrong count"} {
		t.Run(name, func(t *testing.T) {
			root, count := c.Root(), len(r)
			if name == "wrong root" {
				root[0] ^= 1
			}
			if name == "wrong count" {
				count--
			}
			_, e := RecoverCompactArchive(root, count, func(i int) ([]byte, error) {
				b, e := read(i)
				if e != nil {
					return nil, e
				}
				if i == 0 {
					switch name {
					case "truncated":
						b = b[:len(b)-1]
					case "altered":
						b[70] ^= 1
					case "wrong index":
						b[3] = 1
					case "missing":
						return nil, os.ErrNotExist
					case "duplicate":
						copy(b[71:136], b[6:71])
					case "unknown kind":
						b[6] = 255
					}
				}
				return b, nil
			})
			if e == nil {
				t.Fatal("accepted invalid archive")
			}
		})
	}
	p, _ := out.Prove(r[17])
	if !Verify(out.Root(), r[17], p) {
		t.Fatal("recovered proof")
	}
	p[0][0] ^= 1
	if Verify(out.Root(), r[17], p) {
		t.Fatal("altered proof")
	}
	emptyTree, e := RecoverCompactArchive(EmptyRoot(), 0, read)
	if e != nil || emptyTree.NodeCount() != 0 {
		t.Fatal("empty recovery", e)
	}
}

// Opt-in larger benchmark, not part of routine CI. Measures deterministic
// bulk build, page encoding and recovery; not SDK writes or transactions/s.
func TestCompactArchiveScale(t *testing.T) {
	if os.Getenv("INPINITY_COMPACT_SCALE") != "1" {
		t.Skip("opt-in scaling measurement")
	}
	for _, n := range []int{1000, 10000, 100000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			r := compactRecords(n)
			runtime.GC()
			var b, a runtime.MemStats
			runtime.ReadMemStats(&b)
			start := time.Now()
			c, e := BuildCompactArchive(r)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&a)
			if e != nil {
				t.Fatal(e)
			}
			pages := make([][]byte, c.PageCount())
			size := 0
			for i := range pages {
				pages[i], e = c.Page(i)
				if e != nil {
					t.Fatal(e)
				}
				size += len(pages[i])
			}
			start = time.Now()
			restored, e := RecoverCompactArchive(c.Root(), n, func(i int) ([]byte, error) { return pages[i], nil })
			recovery := time.Since(start)
			if e != nil || restored.Root() != c.Root() {
				t.Fatal(e)
			}
			for _, i := range []int{0, n / 2, n - 1} {
				p, e := restored.Prove(r[i])
				if e != nil || !Verify(c.Root(), r[i], p) {
					t.Fatal("scale proof", e)
				}
			}
			p, e := restored.Prove(compactRecords(n + 1)[n])
			if e != nil {
				t.Fatal(e)
			}
			if _, e = Insert(c.Root(), compactRecords(n + 1)[n], p); e != nil {
				t.Fatal("scale absence", e)
			}
			rawExpanded := c.ExpandedNodeCount()*(len(nodeStorageKey(1, Hash{}))+32) + len(rootKey) + 32
			t.Logf("records=%d expanded_nodes=%d compact_nodes=%d pages=%d page_bytes=%d expanded_raw_key_value_bytes=%d build=%s recovery=%s build_alloc_bytes=%d", n, c.ExpandedNodeCount(), c.NodeCount(), len(pages), size, rawExpanded, elapsed, recovery, a.TotalAlloc-b.TotalAlloc)
		})
	}
}
