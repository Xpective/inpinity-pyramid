package commitment

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T) ([]byte, bundle) {
	t.Helper()
	raw, err := os.ReadFile("testdata/genome_v3.json")
	if err != nil {
		t.Fatal(err)
	}
	var b bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatal(err)
	}
	return raw, b
}

func TestPythonBundle(t *testing.T) {
	raw, b := fixture(t)
	if err := VerifyBundle(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	for key, p := range b.Proofs {
		if !Verify(key, p.Record[2], p) {
			t.Fatal(key)
		}
	}
}

func TestInvalidBundles(t *testing.T) {
	raw, _ := fixture(t)
	for _, data := range []string{
		"", "{}", string(raw) + "{}", strings.Repeat(" ", maxBytes+1) + string(raw),
		strings.Replace(string(raw), Root, strings.Repeat("0", 64), 1),
		"{\"schema\":1," + string(raw[1:]),
	} {
		if VerifyBundle(strings.NewReader(data)) == nil {
			t.Fatal("accepted invalid bundle")
		}
	}
}

func TestProofBinding(t *testing.T) {
	for name, change := range map[string]func(*Proof){
		"index":     func(p *Proof) { p.Index++ },
		"count":     func(p *Proof) { p.Count-- },
		"root":      func(p *Proof) { p.Root = strings.Repeat("1", 64) },
		"domain":    func(p *Proof) { p.Record[0] = "other" },
		"key":       func(p *Proof) { p.Record[1] = "plan" },
		"record":    func(p *Proof) { p.Record = nil },
		"direction": func(p *Proof) { p.Siblings[0][0] = "right" },
		"pair":      func(p *Proof) { p.Siblings[0] = nil },
		"hash":      func(p *Proof) { p.Siblings[0][1] = strings.Repeat("0", 64) },
		"hex":       func(p *Proof) { p.Siblings[0][1] = strings.ToUpper(p.Siblings[0][1]) },
		"short":     func(p *Proof) { p.Siblings = p.Siblings[1:] },
		"extra":     func(p *Proof) { p.Siblings = append(p.Siblings, p.Siblings[0]) },
	} {
		t.Run(name, func(t *testing.T) {
			_, b := fixture(t)
			p := b.Proofs["graph"]
			want := p.Record[2]
			change(&p)
			if Verify("graph", want, p) {
				t.Fatal("accepted altered proof")
			}
		})
	}
}

func TestExpectedArtifact(t *testing.T) {
	_, b := fixture(t)
	p := b.Proofs["graph"]
	if Verify("graph", Root, p) || Verify("unknown", p.Record[2], p) {
		t.Fatal("accepted wrong expectation")
	}
	p.Record[2] = Root
	if Verify("graph", Root, p) {
		t.Fatal("accepted substituted leaf")
	}
}
