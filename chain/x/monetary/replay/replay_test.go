package replay

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func record(n int) Record {
	return Record{"burn", sha256.Sum256([]byte(fmt.Sprint(n))), sha256.Sum256([]byte("evidence"))}
}
func TestReplayMerkle(t *testing.T) {
	tree := New()
	r := record(1)
	p, _ := tree.Prove(r)
	old := tree.Root
	want, e := Insert(old, r, p)
	if e != nil {
		t.Fatal(e)
	}
	if e = tree.Add(r); e != nil || tree.Root != want {
		t.Fatal(e)
	}
	p, _ = tree.Prove(r)
	if !Verify(tree.Root, r, p) {
		t.Fatal("membership")
	}
	changed := r
	changed.Evidence = sha256.Sum256([]byte("changed"))
	if e = tree.Add(changed); e == nil {
		t.Fatal("replay")
	}
	if Verify(tree.Root, changed, p) {
		t.Fatal("altered evidence")
	}
	other := record(2)
	proof, _ := tree.Prove(other)
	before := tree.Root
	bad := proof
	bad[0][0] ^= 1
	if _, e = Insert(before, other, bad); e == nil {
		t.Fatal("tampered path")
	}
	if e = tree.Add(other); e != nil {
		t.Fatal(e)
	}
	if _, e = Insert(tree.Root, other, proof); e == nil {
		t.Fatal("stale proof")
	}
	cross := r
	cross.Kind = "creator-funding"
	if e = tree.Add(cross); e != nil {
		t.Fatal("independent namespace", e)
	}
	for _, v := range []Record{r, other, cross} {
		proof, _ := tree.Prove(v)
		if !Verify(tree.Root, v, proof) {
			t.Fatal("membership after rotation")
		}
	}
}
func BenchmarkStatelessInsert(b *testing.B) {
	for _, n := range []int{256, 1024, 4096} {
		tree := New()
		for i := 0; i < n; i++ {
			if e := tree.Add(record(i)); e != nil {
				b.Fatal(e)
			}
		}
		r := record(n + 1)
		p, _ := tree.Prove(r)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, e := Insert(tree.Root, r, p); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
