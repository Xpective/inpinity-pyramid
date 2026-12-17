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


func TestPaddingHashDraftVector(t *testing.T) {
	got := PaddingHash()
	want := mustHash(t, "fcb22d99aa5649921473be2b1046ecac6540a47e9e9f80113ba9aff6499c2864")
	if got != want {
		t.Fatalf("padding hash mismatch:\n got %x\nwant %x", got, want)
	}
}

func TestInternalHashDraftVectorIsOrderSensitive(t *testing.T) {
	var left, right Hash
	for i := 0; i < 32; i++ {
		left[i] = byte(i)
		right[i] = byte(i + 32)
	}

	got := internalHash(left, right)
	want := mustHash(t, "b9831511ce2fc577a5492edd77de55fc78762f84fd7d457cfa237960bfecbf2e")
	if got != want {
		t.Fatalf("internal hash mismatch:\n got %x\nwant %x", got, want)
	}
	if internalHash(right, left) == want {
		t.Fatal("internal hash must preserve left/right ordering")
	}
}

func TestSlotLeafHashSharedPythonDraftVector(t *testing.T) {
	got, err := SlotLeafHash(2, 2, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := mustHash(t, "3cf10e7704647f50ff13ebf496f7cf19445b9eae0e63005149bbb128e460d393")
	if got != want {
		t.Fatalf("shared Go/Python leaf vector mismatch:\n got %x\nwant %x", got, want)
	}
}

func TestSlotLeafHashUint64RowWidthBoundary(t *testing.T) {
	const maxRow = uint64(1) << 63
	const maxPosition = ^uint64(0)

	if _, err := SlotLeafHash(maxRow, maxPosition, 3, 1); err != nil {
		t.Fatalf("maximum representable row position must be valid: %v", err)
	}

	if _, err := SlotLeafHash(maxRow+1, 1, 3, 1); err == nil {
		t.Fatal("row wider than uint64 position space must be rejected")
	}
}
