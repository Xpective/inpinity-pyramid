package replay

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAtomicPagedArchive(t *testing.T) {
	parent := t.TempDir()
	if e := os.Chmod(parent, 0700); e != nil {
		t.Fatal(e)
	}
	a, e := BuildCompactArchive(compactRecords(2049))
	if e != nil {
		t.Fatal(e)
	}
	m, e := a.Manifest(Hash{})
	if e != nil {
		t.Fatal(e)
	}
	pin, e := ManifestPin(m)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = SavePagedArchive(parent, a, Hash{}, func(i int) error {
		if i == 0 {
			return errors.New("injected interruption")
		}
		return nil
	}); e == nil {
		t.Fatal("interruption accepted")
	}
	if got, _, e := OpenPagedArchive(parent, pin, a.Root(), 2049); e == nil || got != nil {
		t.Fatal("partial publication")
	}
	got, e := SavePagedArchive(parent, a, Hash{}, nil)
	if e != nil || got != pin {
		t.Fatal("resume", e)
	}
	restored, manifest, e := OpenPagedArchive(parent, pin, a.Root(), 2049)
	if e != nil || restored.Root() != a.Root() || manifest.Parent != (Hash{}) {
		t.Fatal("reopen", e)
	}
	if _, e = SavePagedArchive(parent, a, Hash{}, nil); e == nil {
		t.Fatal("overwrite")
	}
	next, e := BuildCompactArchive(compactRecords(2050))
	if e != nil {
		t.Fatal(e)
	}
	nm, e := next.Manifest(pin)
	if e != nil {
		t.Fatal(e)
	}
	if e = ReviewArchiveExtension(restored, next, pin, nm); e != nil {
		t.Fatal(e)
	}
	np, e := SavePagedArchive(parent, next, pin, nil)
	if e != nil {
		t.Fatal(e)
	}
	_, _, e = OpenPagedArchive(parent, np, next.Root(), 2050)
	if e != nil {
		t.Fatal(e)
	}
	modified := compactRecords(2050)
	modified[0].Evidence[0] ^= 1
	bad, e := BuildCompactArchive(modified)
	if e != nil {
		t.Fatal(e)
	}
	bm, _ := bad.Manifest(pin)
	if e = ReviewArchiveExtension(restored, bad, pin, bm); e == nil {
		t.Fatal("rewritten evidence")
	}
	modified = compactRecords(2051)[1:]
	bad, e = BuildCompactArchive(modified)
	if e != nil {
		t.Fatal(e)
	}
	bm, _ = bad.Manifest(pin)
	if e = ReviewArchiveExtension(restored, bad, pin, bm); e == nil {
		t.Fatal("removed ID")
	}
	path := filepath.Join(archiveDir(parent, pin), pageName(1))
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	raw[20] ^= 1
	if e = os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if got, _, e := OpenPagedArchive(parent, pin, a.Root(), 2049); e == nil || got != nil {
		t.Fatal("altered page")
	}
}
func TestPagedArchiveRejectsExtraAndSymlink(t *testing.T) {
	parent := t.TempDir()
	if e := os.Chmod(parent, 0700); e != nil {
		t.Fatal(e)
	}
	a, e := BuildCompactArchive(compactRecords(2))
	if e != nil {
		t.Fatal(e)
	}
	pin, e := SavePagedArchive(parent, a, Hash{}, nil)
	if e != nil {
		t.Fatal(e)
	}
	dir := archiveDir(parent, pin)
	extra := filepath.Join(dir, "extra")
	if e = os.WriteFile(extra, []byte{1}, 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, e = OpenPagedArchive(parent, pin, a.Root(), 2); e == nil {
		t.Fatal("extra file")
	}
	if e = os.Remove(extra); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, pageName(0))
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	outside := filepath.Join(parent, "outside")
	if e = os.WriteFile(outside, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(outside, path); e != nil {
		t.Fatal(e)
	}
	if _, _, e = OpenPagedArchive(parent, pin, a.Root(), 2); e == nil {
		t.Fatal("symlink accepted")
	}
}
func TestMillionPagedArchive(t *testing.T) {
	if os.Getenv("INPINITY_MILLION_REVIEW") != "1" {
		t.Skip("opt-in disk archive benchmark")
	}
	parent := t.TempDir()
	if e := os.Chmod(parent, 0700); e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	a, e := BuildCompactArchive(compactRecords(1000000))
	if e != nil {
		t.Fatal(e)
	}
	build := time.Since(start)
	t.Logf("build=%s", build)
	start = time.Now()
	pin, e := SavePagedArchive(parent, a, Hash{}, nil)
	if e != nil {
		t.Fatal(e)
	}
	save := time.Since(start)
	t.Logf("save=%s", save)
	start = time.Now()
	b, m, e := OpenPagedArchive(parent, pin, a.Root(), 1000000)
	if e != nil || b.Root() != a.Root() {
		t.Fatal("disk recovery", e)
	}
	recovery := time.Since(start)
	raw, _ := manifestBytes(m)
	size := len(raw) + int(m.Count)*65 + 6*len(m.Pages)
	t.Logf("records=%d pages=%d archive_bytes=%d nodes=%d build=%s save=%s recovery=%s", m.Count, len(m.Pages), size, b.NodeCount(), build, save, recovery)
}

func TestArchiveAppendProof(t *testing.T) {
	records := compactRecords(2050)
	old, e := BuildCompactArchive(records[:2049])
	if e != nil {
		t.Fatal(e)
	}
	next, e := BuildCompactArchive(records)
	if e != nil {
		t.Fatal(e)
	}
	om, _ := old.Manifest(Hash{})
	op, _ := ManifestPin(om)
	nm, _ := next.Manifest(op)
	np, _ := ManifestPin(nm)
	p, e := old.Prove(records[2049])
	if e != nil {
		t.Fatal(e)
	}
	a := ArchiveAddition{records[2049], p}
	if e = ReviewArchiveAppend(om, nm, op, np, []ArchiveAddition{a}); e != nil {
		t.Fatal(e)
	}
	bad := a
	bad.Record.Evidence[0] ^= 1
	if e = ReviewArchiveAppend(om, nm, op, np, []ArchiveAddition{bad}); e == nil {
		t.Fatal("wrong evidence accepted")
	}
	bad = a
	bad.Proof[0][0] ^= 1
	if e = ReviewArchiveAppend(om, nm, op, np, []ArchiveAddition{bad}); e == nil {
		t.Fatal("wrong absence proof accepted")
	}
	replay := a
	replay.Record = records[0]
	replay.Proof, _ = old.Prove(records[0])
	if e = ReviewArchiveAppend(om, nm, op, np, []ArchiveAddition{replay}); e == nil {
		t.Fatal("old ID accepted")
	}
	wrong := nm
	wrong.Parent[0] ^= 1
	wp, _ := ManifestPin(wrong)
	if e = ReviewArchiveAppend(om, wrong, op, wp, []ArchiveAddition{a}); e == nil {
		t.Fatal("wrong parent accepted")
	}
}

func TestArchiveResumeRejectsCorruptPartial(t *testing.T) {
	parent := t.TempDir()
	if e := os.Chmod(parent, 0700); e != nil {
		t.Fatal(e)
	}
	a, e := BuildCompactArchive(compactRecords(1025))
	if e != nil {
		t.Fatal(e)
	}
	m, _ := a.Manifest(Hash{})
	pin, _ := ManifestPin(m)
	if _, e = SavePagedArchive(parent, a, Hash{}, func(i int) error { return errors.New("interrupted") }); e == nil {
		t.Fatal("interruption accepted")
	}
	path := filepath.Join(archiveDir(parent, pin), pageName(0))
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	raw[30] ^= 1
	if e = os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = SavePagedArchive(parent, a, Hash{}, nil); e == nil {
		t.Fatal("corrupt partial silently accepted")
	}
	if _, _, e = OpenPagedArchive(parent, pin, a.Root(), 1025); e == nil {
		t.Fatal("corrupt partial published")
	}
}

// A million-leaf bulk successor versus a single incremental absence proof.
// This measures proof verification separately from building either archive.
func TestMillionArchiveAppend(t *testing.T) {
	if os.Getenv("INPINITY_MILLION_REVIEW") != "1" {
		t.Skip("opt-in generation transition benchmark")
	}
	records := compactRecords(1000000)
	old, e := BuildCompactArchive(records[:999999])
	if e != nil {
		t.Fatal(e)
	}
	next, e := BuildCompactArchive(records)
	if e != nil {
		t.Fatal(e)
	}
	om, e := old.Manifest(Hash{})
	if e != nil {
		t.Fatal(e)
	}
	op, e := ManifestPin(om)
	if e != nil {
		t.Fatal(e)
	}
	nm, e := next.Manifest(op)
	if e != nil {
		t.Fatal(e)
	}
	np, e := ManifestPin(nm)
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	proof, e := old.Prove(records[999999])
	if e != nil {
		t.Fatal(e)
	}
	proving := time.Since(start)
	start = time.Now()
	e = ReviewArchiveAppend(om, nm, op, np, []ArchiveAddition{{Record: records[999999], Proof: proof}})
	if e != nil {
		t.Fatal(e)
	}
	verification := time.Since(start)
	start = time.Now()
	if e = ReviewArchiveExtension(old, next, op, nm); e != nil {
		t.Fatal(e)
	}
	extension := time.Since(start)
	t.Logf("old=%d new=%d proof=%s append_verification=%s full_extension_check=%s", om.Count, nm.Count, proving, verification, extension)
}
