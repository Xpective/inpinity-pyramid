package replay

import (
	"encoding/gob"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"
)

type measuredKV struct {
	memory
	writes int
}

func (s *measuredKV) Set(k, v []byte) { s.writes++; s.memory.Set(k, v) }
func compactVisit(m memory) VisitKV {
	return func(f func([]byte, []byte) error) error {
		for k, v := range m {
			if e := f([]byte(k), v); e != nil {
				return e
			}
		}
		return nil
	}
}

func TestCompactStoreIncremental(t *testing.T) {
	records := compactRecords(1024)
	s := &measuredKV{memory: memory{}}
	if e := InitCompactStore(s); e != nil {
		t.Fatal(e)
	}
	root := EmptyRoot()
	n := uint64(0)
	max, total := 0, 0
	for _, r := range records {
		s.writes = 0
		var e error
		root, n, e = StageCompactInsert(s, root, n, r)
		if e != nil {
			t.Fatal(e)
		}
		total += s.writes
		if s.writes > max {
			max = s.writes
		}
	}
	ref, e := BuildCompactArchive(records)
	if e != nil || root != ref.Root() {
		t.Fatal("root compatibility", e)
	}
	if len(s.memory) != 2*len(records) {
		t.Fatal("compact key count", len(s.memory))
	}
	if e = ReviewCompactStore(s, root, records, compactVisit(s.memory)); e != nil {
		t.Fatal(e)
	}
	for _, r := range append(records[:32:32], compactRecords(1050)[1024:]...) {
		p, e := CompactStoreProof(s, root, r)
		want, _ := ref.Prove(r)
		if e != nil || p != want {
			t.Fatal("proof mismatch", e)
		}
	}
	snapshot := s.memory.cache()
	changed := records[0]
	changed.Evidence = rec(9999).Evidence
	for _, r := range []Record{records[0], changed} {
		if _, _, e = StageCompactInsert(s, root, n, r); e == nil {
			t.Fatal("replay")
		}
	}
	if _, _, e = StageCompactInsert(s, root, n-1, rec(10000)); e == nil {
		t.Fatal("wrong count")
	}
	if _, _, e = StageCompactInsert(s, EmptyRoot(), n, rec(10000)); e == nil {
		t.Fatal("stale root")
	}
	if !reflect.DeepEqual(snapshot, s.memory) {
		t.Fatal("rejection wrote state")
	}
	trial := s.memory.cache()
	_, _, e = StageCompactInsert(trial, root, n, rec(10000))
	if e != nil || !reflect.DeepEqual(snapshot, s.memory) {
		t.Fatal("cache rollback", e)
	}
	for _, mode := range []string{"missing", "altered", "orphan", "foreign key", "incomplete visitor", "omitted root"} {
		bad := s.memory.cache()
		for k, v := range bad {
			if k == string(compactRootKey) {
				continue
			}
			if mode == "missing" {
				delete(bad, k)
			} else if mode == "altered" {
				v[0] ^= 1
			}
			break
		}
		if mode == "orphan" {
			bad.Set(append(append([]byte{}, compactNodePrefix...), 0), []byte{1})
		}
		if mode == "foreign key" {
			bad.Set([]byte("foreign"), []byte{1})
		}
		visit := compactVisit(bad)
		if mode == "omitted root" {
			visit = func(f func([]byte, []byte) error) error {
				return compactVisit(bad)(func(k, v []byte) error {
					if string(k) == string(compactRootKey) {
						return nil
					}
					return f(k, v)
				})
			}
		}
		if mode == "incomplete visitor" {
			visit = func(func([]byte, []byte) error) error { return nil }
		}
		if e = ReviewCompactStore(bad, root, records, visit); e == nil {
			t.Fatal("accepted", mode)
		}
	}
	bytes := 0
	for k, v := range s.memory {
		bytes += len(k) + len(v)
	}
	t.Logf("records=%d compact_keys=%d expanded_nodes=%d raw_bytes=%d average_writes=%.2f max_writes=%d", n, len(s.memory), ref.ExpandedNodeCount(), bytes, float64(total)/float64(n), max)
}

// Four independent OS processes using deterministic local KV snapshots,
// NOT Comet validators. Restart reopens persisted state and checks the
// complete roster; reversed/permuted insertions must produce identical
// roots and exact canonical node contents.
func TestCompactStoreProcessWorker(t *testing.T) {
	path := os.Getenv("INPI_COMPACT_WORKER")
	if path == "" {
		t.Skip("worker only")
	}
	seed, _ := strconv.ParseInt(os.Getenv("INPI_COMPACT_SEED"), 10, 64)
	phase := os.Getenv("INPI_COMPACT_PHASE")
	s := memory{}
	root := EmptyRoot()
	n := uint64(0)
	records := compactRecords(256)
	if phase == "restore" {
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		e = gob.NewDecoder(f).Decode(&s)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		ref, e := BuildCompactArchive(records[:128])
		if e != nil {
			t.Fatal(e)
		}
		root = ref.Root()
		n = 128
		if e = ReviewCompactStore(s, root, records[:128], compactVisit(s)); e != nil {
			t.Fatal(e)
		}
		records = records[128:]
	} else {
		if e := InitCompactStore(s); e != nil {
			t.Fatal(e)
		}
		records = records[:128]
	}
	rng := rand.New(rand.NewSource(seed))
	rng.Shuffle(len(records), func(i, j int) { records[i], records[j] = records[j], records[i] })
	for _, r := range records {
		var e error
		root, n, e = StageCompactInsert(s, root, n, r)
		if e != nil {
			t.Fatal(e)
		}
	}
	all := compactRecords(int(n))
	if e := ReviewCompactStore(s, root, all, compactVisit(s)); e != nil {
		t.Fatal(e)
	}
	f, e := os.Create(path + ".tmp")
	if e != nil {
		t.Fatal(e)
	}
	if e = gob.NewEncoder(f).Encode(s); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(path+".tmp", path); e != nil {
		t.Fatal(e)
	}
	t.Logf("phase=%s seed=%d count=%d root=%x", phase, seed, n, root)
}
func TestCompactStoreFourProcessRecovery(t *testing.T) {
	dir := t.TempDir()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	var first memory
	for _, phase := range []string{"initial", "restore"} {
		first = nil
		for i := 1; i <= 4; i++ {
			p := filepath.Join(dir, fmt.Sprint(i))
			cmd := exec.Command(exe, "-test.run=^TestCompactStoreProcessWorker$", "-test.v")
			cmd.Env = append(os.Environ(), "INPI_COMPACT_WORKER="+p, "INPI_COMPACT_SEED="+fmt.Sprint(i), "INPI_COMPACT_PHASE="+phase)
			output, e := cmd.CombinedOutput()
			if e != nil {
				t.Fatal(string(output), e)
			}
			t.Log(string(output))
			f, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			m := memory{}
			e = gob.NewDecoder(f).Decode(&m)
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			if first == nil {
				first = m
			} else if !reflect.DeepEqual(first, m) {
				t.Fatal("process state diverged")
			}
		}
	}
}
func TestCompactStoreScale(t *testing.T) {
	if os.Getenv("INPI_COMPACT_STORE_SCALE") != "1" {
		t.Skip("opt-in scale")
	}
	records := compactRecords(10000)
	s := &measuredKV{memory: memory{}}
	if e := InitCompactStore(s); e != nil {
		t.Fatal(e)
	}
	root := EmptyRoot()
	n := uint64(0)
	max, total := 0, 0
	start := time.Now()
	for _, r := range records {
		s.writes = 0
		var e error
		root, n, e = StageCompactInsert(s, root, n, r)
		if e != nil {
			t.Fatal(e)
		}
		total += s.writes
		if s.writes > max {
			max = s.writes
		}
	}
	build := time.Since(start)
	start = time.Now()
	if e := ReviewCompactStore(s, root, records, compactVisit(s.memory)); e != nil {
		t.Fatal(e)
	}
	audit := time.Since(start)
	ref, e := BuildCompactArchive(records)
	if e != nil {
		t.Fatal(e)
	}
	raw := 0
	for k, v := range s.memory {
		raw += len(k) + len(v)
	}
	t.Logf("records=%d compact_keys=%d expanded_nodes=%d raw_bytes=%d average_writes=%.2f max_writes=%d build=%s full_audit=%s", n, len(s.memory), ref.ExpandedNodeCount(), raw, float64(total)/float64(n), max, build, audit)
}
