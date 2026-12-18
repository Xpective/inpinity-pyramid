package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "../../x/ai/commitment/testdata/genome_v3.json"
const receipt = "testdata/00000001.json"

func TestReceipt(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{fixture, receipt}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "03abff8ff54bda9d3e83c7499055d87f50577f9aa27830c719de77d43c00e6ad") {
		t.Fatal(out.String())
	}
}

func TestBundleOnly(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{fixture}, &out); err != nil || strings.Contains(out.String(), "receipt") {
		t.Fatal(err, out.String())
	}
}

func TestRejectBeforeOutput(t *testing.T) {
	raw, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	for _, data := range []string{
		string(raw) + " ", strings.Replace(string(raw), "null", "0", 1),
		strings.Replace(string(raw), `"version":1`, `"version":2`, 1),
	} {
		if err := os.WriteFile(bad, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{fixture, bad}, {bad, receipt}} {
			var out bytes.Buffer
			if run(args, &out) == nil || out.Len() != 0 {
				t.Fatal("invalid input produced success")
			}
		}
	}
}
