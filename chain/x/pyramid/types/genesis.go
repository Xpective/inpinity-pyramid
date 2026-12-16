package types

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)

// DefaultGenesis returns a small, deterministic and valid genesis state.
// It is intended for SDK defaults, simulations and tests.
// Production genesis data must be supplied separately.
func DefaultGenesis() *GenesisState {
	piDigits := []byte("141")
	phiDigits := []byte("618")

	root, err := merkle.GenesisRoot(piDigits, phiDigits, 4)
	if err != nil {
		panic(fmt.Errorf("calculate default pyramid genesis root: %w", err))
	}

	piHash := sha256.Sum256(piDigits)
	phiHash := sha256.Sum256(phiDigits)

	return &GenesisState{
		SchemaVersion:               1,
		PiIntegerPart:               "3",
		PhiIntegerPart:              "1",
		GenesisCompleteRows:         2,
		GenesisSlotCount:            4,
		PiDigitsGzip:                gzipDigits(piDigits),
		PhiDigitsGzip:               gzipDigits(phiDigits),
		PiDigitsUncompressedLength:  uint64(len(piDigits)),
		PhiDigitsUncompressedLength: uint64(len(phiDigits)),
		PiDigitsSha256:              piHash[:],
		PhiDigitsSha256:             phiHash[:],
		GenesisSlotRoot:             root[:],
	}
}

func gzipDigits(digits []byte) []byte {
	var buffer bytes.Buffer

	writer := gzip.NewWriter(&buffer)
	if _, err := writer.Write(digits); err != nil {
		panic(fmt.Errorf("compress default genesis digits: %w", err))
	}
	if err := writer.Close(); err != nil {
		panic(fmt.Errorf("finish default genesis compression: %w", err))
	}

	return buffer.Bytes()
}
