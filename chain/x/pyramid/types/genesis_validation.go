package types

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)

const (
	MaxGenesisDigits          uint64 = 10_000_000
	MaxGenesisCompressedBytes uint64 = MaxGenesisDigits + 1<<20
)

var ErrInvalidGenesis = errors.New("invalid pyramid genesis")

// ValidatedGenesis contains verified, canonical, uncompressed genesis data.
// It is not persisted by this function.
type ValidatedGenesis struct {
	PiDigits        []byte
	PhiDigits       []byte
	GenesisSlotRoot merkle.Hash
	CompleteRows    uint64
	SlotCount       uint64
}

// ValidateGenesisState checks the complete genesis input before it can
// be passed to module initialization.
//
// Input may contain either the canonical slot digits (slots-1) or one
// additional trailing, unused digit (slots). Checksums cover the complete
// supplied input; returned data is trimmed to the canonical slot digits.
//
// The Merkle encoding is currently the existing draft implementation.
// This function does not freeze that encoding as a final protocol rule.
func ValidateGenesisState(state *GenesisState) (*ValidatedGenesis, error) {
	if state == nil {
		return nil, fmt.Errorf("%w: state is nil", ErrInvalidGenesis)
	}

	if state.SchemaVersion != 1 {
		return nil, fmt.Errorf(
			"%w: unsupported schema version %d",
			ErrInvalidGenesis, state.SchemaVersion,
		)
	}

	if state.PiIntegerPart != "3" || state.PhiIntegerPart != "1" {
		return nil, fmt.Errorf(
			"%w: expected integer parts Pi=3 and Phi=1",
			ErrInvalidGenesis,
		)
	}

	rows := state.GenesisCompleteRows
	slots := state.GenesisSlotCount

	if rows == 0 || slots == 0 {
		return nil, fmt.Errorf("%w: rows and slots must be positive", ErrInvalidGenesis)
	}

	if rows > MaxGenesisDigits || rows > ^uint64(0)/rows {
		return nil, fmt.Errorf("%w: row count exceeds limits", ErrInvalidGenesis)
	}

	if rows*rows != slots {
		return nil, fmt.Errorf(
			"%w: slot count %d does not equal rows squared (%d)",
			ErrInvalidGenesis, slots, rows*rows,
		)
	}

	if slots > MaxGenesisDigits {
		return nil, fmt.Errorf(
			"%w: slot count exceeds maximum of %d",
			ErrInvalidGenesis, MaxGenesisDigits,
		)
	}

	requiredDigits := slots - 1
	if !isAllowedGenesisDigitLength(state.PiDigitsUncompressedLength, requiredDigits, slots) {
		return nil, fmt.Errorf(
			"%w: Pi uncompressed digit length must be %d (canonical) or %d (one unused trailing digit), got %d",
			ErrInvalidGenesis, requiredDigits, slots, state.PiDigitsUncompressedLength,
		)
	}
	if !isAllowedGenesisDigitLength(state.PhiDigitsUncompressedLength, requiredDigits, slots) {
		return nil, fmt.Errorf(
			"%w: Phi uncompressed digit length must be %d (canonical) or %d (one unused trailing digit), got %d",
			ErrInvalidGenesis, requiredDigits, slots, state.PhiDigitsUncompressedLength,
		)
	}

	if uint64(len(state.PiDigitsGzip)) > MaxGenesisCompressedBytes ||
		uint64(len(state.PhiDigitsGzip)) > MaxGenesisCompressedBytes {
		return nil, fmt.Errorf("%w: compressed input exceeds size limit", ErrInvalidGenesis)
	}

	if len(state.PiDigitsSha256) != sha256.Size ||
		len(state.PhiDigitsSha256) != sha256.Size {
		return nil, fmt.Errorf("%w: SHA-256 values must contain 32 bytes", ErrInvalidGenesis)
	}

	if len(state.GenesisSlotRoot) != len(merkle.Hash{}) {
		return nil, fmt.Errorf("%w: Merkle root must contain 32 bytes", ErrInvalidGenesis)
	}

	piDigits, err := decompressDigits(
		"Pi", state.PiDigitsGzip, state.PiDigitsUncompressedLength,
	)
	if err != nil {
		return nil, err
	}

	phiDigits, err := decompressDigits(
		"Phi", state.PhiDigitsGzip, state.PhiDigitsUncompressedLength,
	)
	if err != nil {
		return nil, err
	}

	// Verify hashes against the complete transport payload before trimming.
	if !bytes.Equal(sha256Sum(piDigits), state.PiDigitsSha256) {
		return nil, fmt.Errorf("%w: Pi SHA-256 mismatch", ErrInvalidGenesis)
	}

	if !bytes.Equal(sha256Sum(phiDigits), state.PhiDigitsSha256) {
		return nil, fmt.Errorf("%w: Phi SHA-256 mismatch", ErrInvalidGenesis)
	}

	if err := validateASCIIDigits("Pi", piDigits); err != nil {
		return nil, err
	}

	if err := validateASCIIDigits("Phi", phiDigits); err != nil {
		return nil, err
	}

	root, err := merkle.GenesisRoot(piDigits, phiDigits, slots)
	if err != nil {
		return nil, fmt.Errorf("%w: Merkle calculation: %v", ErrInvalidGenesis, err)
	}

	if !bytes.Equal(root[:], state.GenesisSlotRoot) {
		return nil, fmt.Errorf("%w: genesis slot root mismatch", ErrInvalidGenesis)
	}

	// Persist and export only digits that correspond to actual non-genesis slots.
	return &ValidatedGenesis{
		PiDigits:        piDigits[:requiredDigits],
		PhiDigits:       phiDigits[:requiredDigits],
		GenesisSlotRoot: root,
		CompleteRows:    rows,
		SlotCount:       slots,
	}, nil
}

func isAllowedGenesisDigitLength(length, canonicalLength, legacyLength uint64) bool {
	return length == canonicalLength || length == legacyLength
}

func decompressDigits(name string, compressed []byte, expected uint64) ([]byte, error) {
	if len(compressed) == 0 {
		return nil, fmt.Errorf("%w: %s gzip data is empty", ErrInvalidGenesis, name)
	}

	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("%w: %s gzip header: %v", ErrInvalidGenesis, name, err)
	}

	// Read at most expected+1 bytes to detect oversized decompression.
	data, readErr := io.ReadAll(io.LimitReader(reader, int64(expected)+1))
	closeErr := reader.Close()

	if readErr != nil {
		return nil, fmt.Errorf("%w: %s gzip decompression: %v", ErrInvalidGenesis, name, readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("%w: %s gzip close: %v", ErrInvalidGenesis, name, closeErr)
	}
	if uint64(len(data)) != expected {
		return nil, fmt.Errorf(
			"%w: %s decompressed length is %d, expected %d",
			ErrInvalidGenesis, name, len(data), expected,
		)
	}

	return data, nil
}

func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func validateASCIIDigits(name string, digits []byte) error {
	for i, digit := range digits {
		if digit < '0' || digit > '9' {
			return fmt.Errorf(
				"%w: %s contains a non-ASCII decimal digit at index %d",
				ErrInvalidGenesis, name, i,
			)
		}
	}
	return nil
}
