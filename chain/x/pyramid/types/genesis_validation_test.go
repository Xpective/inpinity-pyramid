package types

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"testing"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)

func testCompress(t *testing.T, data []byte) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)

	if _, err := writer.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	return buffer.Bytes()
}

func testGenesis(t *testing.T) *GenesisState {
	t.Helper()

	// Four slots: the first uses Pi=3/Phi=1.
	// The next three use the first three decimal digits.
	pi := []byte("1415")
	phi := []byte("6180")

	root, err := merkle.GenesisRoot(pi, phi, 4)
	if err != nil {
		t.Fatal(err)
	}

	piHash := sha256.Sum256(pi)
	phiHash := sha256.Sum256(phi)

	return &GenesisState{
		SchemaVersion:               1,
		PiIntegerPart:               "3",
		PhiIntegerPart:              "1",
		GenesisCompleteRows:         2,
		GenesisSlotCount:            4,
		PiDigitsGzip:                testCompress(t, pi),
		PhiDigitsGzip:               testCompress(t, phi),
		PiDigitsUncompressedLength:  4,
		PhiDigitsUncompressedLength: 4,
		PiDigitsSha256:              piHash[:],
		PhiDigitsSha256:             phiHash[:],
		GenesisSlotRoot:             root[:],
	}
}

func TestValidateGenesisState(t *testing.T) {
	state := testGenesis(t)

	result, err := ValidateGenesisState(state)
	if err != nil {
		t.Fatalf("valid genesis rejected: %v", err)
	}

	if !bytes.Equal(result.PiDigits, []byte("1415")) {
		t.Fatal("Pi digits differ from expected data")
	}
	if !bytes.Equal(result.PhiDigits, []byte("6180")) {
		t.Fatal("Phi digits differ from expected data")
	}
	if result.CompleteRows != 2 || result.SlotCount != 4 {
		t.Fatal("unexpected pyramid dimensions")
	}
}

func TestValidateGenesisRejectsNil(t *testing.T) {
	if _, err := ValidateGenesisState(nil); err == nil {
		t.Fatal("expected nil genesis to be rejected")
	}
}

func TestValidateGenesisRejectsInvalidLength(t *testing.T) {
	state := testGenesis(t)
	state.PiDigitsUncompressedLength = 5

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected invalid length to be rejected")
	}
}

func TestValidateGenesisRejectsNonASCIIDigit(t *testing.T) {
	state := testGenesis(t)

	pi := []byte("141x")
	hash := sha256.Sum256(pi)
	state.PiDigitsGzip = testCompress(t, pi)
	state.PiDigitsSha256 = hash[:]

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected non-ASCII digit to be rejected")
	}
}

func TestValidateGenesisRejectsWrongRoot(t *testing.T) {
	state := testGenesis(t)
	state.GenesisSlotRoot[0] ^= 0xff

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected incorrect Merkle root to be rejected")
	}
}

func TestValidateGenesisRejectsWrongChecksum(t *testing.T) {
	state := testGenesis(t)
	state.PiDigitsSha256[0] ^= 0xff

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected incorrect Pi checksum to be rejected")
	}
}

func TestValidateGenesisRejectsInvalidDimensions(t *testing.T) {
	state := testGenesis(t)
	state.GenesisCompleteRows = 3

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected invalid dimensions to be rejected")
	}
}

func TestValidateGenesisRejectsCorruptGzipChecksum(t *testing.T) {
	state := testGenesis(t)
	state.PiDigitsGzip[len(state.PiDigitsGzip)-1] ^= 0xff

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected corrupted gzip checksum to be rejected")
	}
}

func TestValidateGenesisRejectsTruncatedGzip(t *testing.T) {
	state := testGenesis(t)
	state.PiDigitsGzip = state.PiDigitsGzip[:len(state.PiDigitsGzip)-4]

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected truncated gzip stream to be rejected")
	}
}

func TestValidateGenesisRejectsOversizedDecompression(t *testing.T) {
	state := testGenesis(t)
	state.PiDigitsGzip = testCompress(t, []byte("14150"))

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected oversized decompressed data to be rejected")
	}
}

func TestValidateGenesisRejectsEmptyGzip(t *testing.T) {
	state := testGenesis(t)
	state.PiDigitsGzip = nil

	if _, err := ValidateGenesisState(state); err == nil {
		t.Fatal("expected empty gzip input to be rejected")
	}
}
