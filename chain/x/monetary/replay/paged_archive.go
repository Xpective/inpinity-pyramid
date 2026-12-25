package replay

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ArchiveManifest commits to ordered pages and preceding generation. Root
// and manifest pin must be independently retained. Off-chain storage only.
type ArchiveManifest struct {
	Root, Parent Hash
	Count        uint64
	Pages        []Hash
}

const manifestName = "manifest.bin"
const manifestDomain = "inpinity.replay.pages.v1\x00"

func manifestBytes(m ArchiveManifest) ([]byte, error) {
	if m.Root == (Hash{}) || m.Count > CompactArchiveLimit || uint64(len(m.Pages)) != (m.Count+CompactPageLimit-1)/CompactPageLimit || (m.Count == 0 && m.Root != EmptyRoot()) {
		return nil, errors.New("manifest scope")
	}
	b := append([]byte(manifestDomain), m.Root[:]...)
	b = append(b, m.Parent[:]...)
	b = binary.BigEndian.AppendUint64(b, m.Count)
	b = binary.BigEndian.AppendUint32(b, uint32(len(m.Pages)))
	for _, p := range m.Pages {
		if p == (Hash{}) {
			return nil, errors.New("zero page hash")
		}
		b = append(b, p[:]...)
	}
	return b, nil
}
func ManifestPin(m ArchiveManifest) (Hash, error) {
	b, e := manifestBytes(m)
	if e != nil {
		return Hash{}, e
	}
	return sha256.Sum256(b), nil
}
func decodeManifest(b []byte) (ArchiveManifest, error) {
	var m ArchiveManifest
	head := len(manifestDomain) + 76
	if len(b) < head || !bytes.Equal(b[:len(manifestDomain)], []byte(manifestDomain)) {
		return m, errors.New("manifest header")
	}
	off := len(manifestDomain)
	copy(m.Root[:], b[off:off+32])
	off += 32
	copy(m.Parent[:], b[off:off+32])
	off += 32
	m.Count = binary.BigEndian.Uint64(b[off:])
	off += 8
	n := binary.BigEndian.Uint32(b[off:])
	off += 4
	if n > (CompactArchiveLimit+CompactPageLimit-1)/CompactPageLimit || len(b) != off+32*int(n) {
		return ArchiveManifest{}, errors.New("manifest framing")
	}
	m.Pages = make([]Hash, n)
	for i := range m.Pages {
		copy(m.Pages[i][:], b[off:off+32])
		off += 32
	}
	_, e := manifestBytes(m)
	return m, e
}
func (t *CompactArchive) Manifest(parent Hash) (ArchiveManifest, error) {
	m := ArchiveManifest{Root: t.root, Parent: parent, Count: uint64(len(t.leaves)), Pages: make([]Hash, t.PageCount())}
	for i := range m.Pages {
		b, e := t.Page(i)
		if e != nil {
			return ArchiveManifest{}, e
		}
		m.Pages[i] = sha256.Sum256(b)
	}
	_, e := manifestBytes(m)
	return m, e
}
func privateArchiveDir(path string) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return errors.New("archive directory must be private and not a symlink")
	}
	return nil
}
func syncDir(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func readArchiveFile(path string, max int) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() < 0 || st.Size() > int64(max) {
		return nil, errors.New("archive file scope")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	actual, e := f.Stat()
	if e != nil || !os.SameFile(st, actual) {
		return nil, errors.New("archive file changed")
	}
	b, e := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if e != nil {
		return nil, e
	}
	if len(b) > max || int64(len(b)) != st.Size() {
		return nil, errors.New("archive file size changed")
	}
	return b, nil
}

// Atomic non-replacing publication, sync file then directory. One trusted
// writer and local filesystem hard-link/fsync support required.
func publishArchiveFile(dir, name string, b []byte) error {
	f, e := os.CreateTemp(dir, ".stage-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, e = f.Write(b); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Link(f.Name(), filepath.Join(dir, name)); e != nil {
		return e
	}
	if e = os.Remove(f.Name()); e != nil {
		return e
	}
	return syncDir(dir)
}
func pageName(i int) string { return fmt.Sprintf("page-%06d.bin", i) }
func archiveDir(parent string, pin Hash) string {
	return filepath.Join(parent, hex.EncodeToString(pin[:]))
}

// Extra entries, including crash-left staging files, fail closed. No auto repair.
func exactInventory(dir string, n int, committed bool) error {
	f, e := os.Open(dir)
	if e != nil {
		return e
	}
	defer f.Close()
	// Never allocate an unbounded directory listing for a damaged archive.
	entries, e := f.ReadDir(n + 2)
	if e != nil && e != io.EOF {
		return e
	}
	if len(entries) > n+1 {
		return errors.New("archive inventory bound")
	}
	allowed := make(map[string]bool, n+1)
	for i := 0; i < n; i++ {
		allowed[pageName(i)] = true
	}
	if committed {
		allowed[manifestName] = true
	}
	if committed && len(entries) != n+1 {
		return errors.New("archive inventory count")
	}
	for _, v := range entries {
		if !allowed[v.Name()] || !v.Type().IsRegular() {
			return errors.New("unexpected archive entry")
		}
	}
	return nil
}

// Manifest LAST. An interrupted page-boundary write can resume if saved
// pages match. hook injects failures at durable page boundaries only.
func SavePagedArchive(parent string, t *CompactArchive, previous Hash, hook func(int) error) (Hash, error) {
	if t == nil {
		return Hash{}, errors.New("nil archive")
	}
	if e := privateArchiveDir(parent); e != nil {
		return Hash{}, e
	}
	m, e := t.Manifest(previous)
	if e != nil {
		return Hash{}, e
	}
	pin, e := ManifestPin(m)
	if e != nil {
		return Hash{}, e
	}
	dir := archiveDir(parent, pin)
	if e = os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
		return Hash{}, e
	}
	if e = privateArchiveDir(dir); e != nil {
		return Hash{}, e
	}
	if e = syncDir(parent); e != nil {
		return Hash{}, e
	}
	if _, e = os.Lstat(filepath.Join(dir, manifestName)); e == nil {
		return Hash{}, errors.New("generation already committed")
	} else if !os.IsNotExist(e) {
		return Hash{}, e
	}
	if e = exactInventory(dir, len(m.Pages), false); e != nil {
		return Hash{}, e
	}
	for i, p := range m.Pages {
		b, e := t.Page(i)
		if e != nil {
			return Hash{}, e
		}
		name := pageName(i)
		old, e := readArchiveFile(filepath.Join(dir, name), 6+65*CompactPageLimit)
		if e == nil {
			if sha256.Sum256(old) != p || !bytes.Equal(old, b) {
				return Hash{}, errors.New("interrupted page mismatch")
			}
		} else if os.IsNotExist(e) {
			if e = publishArchiveFile(dir, name, b); e != nil {
				return Hash{}, e
			}
		} else {
			return Hash{}, e
		}
		if hook != nil {
			if e = hook(i); e != nil {
				return Hash{}, e
			}
		}
	}
	raw, e := manifestBytes(m)
	if e != nil {
		return Hash{}, e
	}
	if e = publishArchiveFile(dir, manifestName, raw); e != nil {
		return Hash{}, e
	}
	return pin, nil
}
func OpenPagedArchive(parent string, expectedPin, expectedRoot Hash, expectedCount uint64) (*CompactArchive, ArchiveManifest, error) {
	var none ArchiveManifest
	if expectedPin == (Hash{}) || expectedRoot == (Hash{}) || expectedCount > CompactArchiveLimit {
		return nil, none, errors.New("expected archive scope")
	}
	if e := privateArchiveDir(parent); e != nil {
		return nil, none, e
	}
	dir := archiveDir(parent, expectedPin)
	if e := privateArchiveDir(dir); e != nil {
		return nil, none, e
	}
	raw, e := readArchiveFile(filepath.Join(dir, manifestName), len(manifestDomain)+76+32*((CompactArchiveLimit+CompactPageLimit-1)/CompactPageLimit))
	if e != nil {
		return nil, none, e
	}
	if sha256.Sum256(raw) != expectedPin {
		return nil, none, errors.New("archive manifest pin")
	}
	m, e := decodeManifest(raw)
	if e != nil {
		return nil, none, e
	}
	if m.Root != expectedRoot || m.Count != expectedCount {
		return nil, none, errors.New("archive anchor mismatch")
	}
	if e = exactInventory(dir, len(m.Pages), true); e != nil {
		return nil, none, e
	}
	t, e := RecoverCompactArchive(m.Root, int(m.Count), func(i int) ([]byte, error) {
		b, e := readArchiveFile(filepath.Join(dir, pageName(i)), 6+65*CompactPageLimit)
		if e != nil {
			return nil, e
		}
		if sha256.Sum256(b) != m.Pages[i] {
			return nil, errors.New("archive page pin")
		}
		return b, nil
	})
	if e != nil {
		return nil, none, e
	}
	return t, m, nil
}

// Preserve all old identities and evidence; caller authenticates prior
// archive and pin first. Linear leaf comparison, not incremental rebuild.
func ReviewArchiveExtension(old, next *CompactArchive, priorPin Hash, m ArchiveManifest) error {
	if old == nil || next == nil || priorPin == (Hash{}) || m.Parent != priorPin || m.Root != next.Root() || m.Count != uint64(len(next.leaves)) || len(next.leaves) < len(old.leaves) {
		return errors.New("archive extension scope")
	}
	want, e := next.Manifest(priorPin)
	if e != nil {
		return e
	}
	a, e := ManifestPin(want)
	if e != nil {
		return e
	}
	b, e := ManifestPin(m)
	if e != nil || a != b {
		return errors.New("archive extension manifest")
	}
	i := 0
	for _, l := range next.leaves {
		if i < len(old.leaves) && l.key == old.leaves[i].key {
			if l.record != old.leaves[i].record {
				return errors.New("archive evidence rewritten")
			}
			i++
		}
	}
	if i != len(old.leaves) {
		return errors.New("archive identity removed")
	}
	return nil
}

// ArchiveAddition is one externally authenticated new identity and an
// absence proof at the root produced by the preceding addition.
type ArchiveAddition struct {
	Record Record
	Proof  Proof
}

const ArchiveAdditionLimit = 256

// ReviewArchiveAppend checks an incremental root transition without
// rehashing old leaves. OpenPagedArchive must separately verify page
// contents before a new manifest is trusted. No source authorization.
func ReviewArchiveAppend(old, next ArchiveManifest, oldPin, nextPin Hash, added []ArchiveAddition) error {
	if len(added) == 0 || len(added) > ArchiveAdditionLimit || next.Parent != oldPin || old.Count > CompactArchiveLimit || uint64(len(added)) > CompactArchiveLimit-old.Count || next.Count != old.Count+uint64(len(added)) {
		return errors.New("archive append scope")
	}
	a, e := ManifestPin(old)
	if e != nil || a != oldPin {
		return errors.New("archive append prior pin")
	}
	b, e := ManifestPin(next)
	if e != nil || b != nextPin {
		return errors.New("archive append successor pin")
	}
	root := old.Root
	for _, r := range added {
		root, e = Insert(root, r.Record, r.Proof)
		if e != nil {
			return e
		}
	}
	if root != next.Root {
		return errors.New("archive append root")
	}
	return nil
}
