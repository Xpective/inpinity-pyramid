package merkle

import (
	"compress/gzip"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func mustHash(t *testing.T, value string) Hash {
	t.Helper()

	raw, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 32 {
		t.Fatalf("expected 32 bytes, got %d", len(raw))
	}

	var result Hash
	copy(result[:], raw)
	return result
}

func TestSlotLeafHashGenesisVector(t *testing.T) {
	got, err := SlotLeafHash(1, 1, 3, 1)
	if err != nil {
		t.Fatal(err)
	}

	want := mustHash(t, "b704534c2b9b6d838e9c039dd2abaff791355987b51d797dab9889f72ca08f90")
	if got != want {
		t.Fatalf("Genesis slot hash mismatch:\n got %x\nwant %x", got, want)
	}
}

func TestMerkleRootThreeLeafVector(t *testing.T) {
	first, err := SlotLeafHash(1, 1, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := SlotLeafHash(2, 1, 1, 6)
	if err != nil {
		t.Fatal(err)
	}
	third, err := SlotLeafHash(2, 2, 4, 1)
	if err != nil {
		t.Fatal(err)
	}

	got, err := MerkleRoot([]Hash{first, second, third}, 3)
	if err != nil {
		t.Fatal(err)
	}

	want := mustHash(t, "3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1")
	if got != want {
		t.Fatalf("Merkle root mismatch:\n got %x\nwant %x", got, want)
	}
}

func TestMerkleRootRejectsWrongCount(t *testing.T) {
	leaf, err := SlotLeafHash(1, 1, 3, 1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := MerkleRoot([]Hash{leaf}, 2); err == nil {
		t.Fatal("expected leaf count error")
	}
}

func TestSlotLeafHashRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		row      uint64
		position uint64
		pi       byte
		phi      byte
	}{
		{"zero row", 0, 1, 3, 1},
		{"zero position", 1, 0, 3, 1},
		{"position outside row", 2, 4, 3, 1},
		{"invalid Pi digit", 1, 1, 10, 1},
		{"invalid Phi digit", 1, 1, 3, 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := SlotLeafHash(test.row, test.position, test.pi, test.phi); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestGenesisRootSmallMapping(t *testing.T) {
	// Slots:
	// (1,1) = 3/1
	// (2,1) = 1/6
	// (2,2) = 4/1
	pi := []byte("141")
	phi := []byte("618")

	got, err := GenesisRoot(pi, phi, 3)
	if err != nil {
		t.Fatal(err)
	}

	want := mustHash(t, "3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1")
	if got != want {
		t.Fatalf("Genesis root mismatch:\n got %x\nwant %x", got, want)
	}
}

func readGzipDigits(t *testing.T, filename string) []byte {
	t.Helper()

	file, err := os.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestGenesisRootMatchesPythonDraftReference(t *testing.T) {
	genesisDir := filepath.Join("..", "..", "..", "..", "artifacts", "genesis")

	pi := readGzipDigits(t, filepath.Join(genesisDir, "pi_dec.bin.gz"))
	phi := readGzipDigits(t, filepath.Join(genesisDir, "phi_dec.bin.gz"))

	if len(pi) != 1_000_000 || len(phi) != 1_000_000 {
		t.Fatalf("unexpected digit lengths: Pi=%d Phi=%d", len(pi), len(phi))
	}

	got, err := GenesisRoot(pi, phi, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}

	const pythonDraftRoot = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
	want := mustHash(t, pythonDraftRoot)

	if got != want {
		t.Fatalf("Go/Python Genesis root mismatch:\n Go:    %x\n Python: %s", got, pythonDraftRoot)
	}
}
