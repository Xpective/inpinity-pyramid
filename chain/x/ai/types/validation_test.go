package types

import (
	"strings"
	"testing"
)

func TestValidateID(t *testing.T) {
	for _, s := range []string{"model-1", "pi.phi", "a_b"} {
		if err := ValidateID(s); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []string{"", ".a", "A", "a/b", "π", strings.Repeat("a", 65)} {
		if ValidateID(s) == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestValidateArtifact(t *testing.T) {
	h := make([]byte, 32)
	if err := ValidateArtifact(h, 1, "onnx", "", h); err != nil {
		t.Fatal(err)
	}
	if ValidateArtifact(h[:31], 1, "onnx", "", h) == nil {
		t.Fatal("short hash accepted")
	}
	if ValidateArtifact(h, 0, "onnx", "", h) == nil {
		t.Fatal("empty artifact accepted")
	}
	if ValidateArtifact(h, 1, "onnx", strings.Repeat("a", 513), h) == nil {
		t.Fatal("oversize URI accepted")
	}
}
