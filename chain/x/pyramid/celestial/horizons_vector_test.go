package celestial

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The Python adapter emits this synthetic cross-language vector in Go CI.
func TestHorizonsPythonVector(t *testing.T) {
	dir := os.Getenv("INPINITY_HORIZONS_VECTOR_DIR")
	if dir == "" {
		t.Skip("Python Horizons vector not supplied")
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil { t.Fatal(err) }
		return b
	}
	var m EphemerisManifest
	if err := json.Unmarshal(read("ephemeris.json"), &m); err != nil { t.Fatal(err) }
	pin := string(read("pin.txt"))
	for _, sec := range []int64{0, 86400, 172800} {
		s, err := EphemerisAt(m, pin, read("ephemeris.csv"), sec)
		if err != nil || len(s) != 7 { t.Fatalf("frame: %v", err) }
		for i, x := range s {
			if x.BodyID != wanderingIDs[i] || x.RAMAS != 0 || x.DecMAS != -2 {
				t.Fatalf("cross-language coordinate: %+v", x)
			}
		}
	}
	if m.Evidence != "synthetic-test" { t.Fatal("incorrect evidence") }
	if _, err := EphemerisAt(m, pin, read("ephemeris.csv"), 1); err == nil {
		t.Fatal("unrecorded time accepted")
	}
}
