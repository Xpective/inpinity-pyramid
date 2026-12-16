package types

import (
	"bytes"
	"testing"
)

func TestDefaultGenesisIsValid(t *testing.T) {
	state := DefaultGenesis()

	validated, err := ValidateGenesisState(state)
	if err != nil {
		t.Fatalf("DefaultGenesis must be valid: %v", err)
	}

	if validated.CompleteRows != 2 {
		t.Fatalf("expected 2 complete rows, got %d", validated.CompleteRows)
	}
	if validated.SlotCount != 4 {
		t.Fatalf("expected 4 slots, got %d", validated.SlotCount)
	}
	if !bytes.Equal(validated.PiDigits, []byte("141")) {
		t.Fatalf("unexpected Pi digits: %q", validated.PiDigits)
	}
	if !bytes.Equal(validated.PhiDigits, []byte("618")) {
		t.Fatalf("unexpected Phi digits: %q", validated.PhiDigits)
	}
}

func TestEmptyGenesisIsInvalid(t *testing.T) {
	_, err := ValidateGenesisState(&GenesisState{})
	if err == nil {
		t.Fatal("expected empty genesis to be rejected")
	}
}

func TestDefaultGenesisRejectsWrongDigitLength(t *testing.T) {
	state := DefaultGenesis()
	state.PiDigitsUncompressedLength = 2

	_, err := ValidateGenesisState(state)
	if err == nil {
		t.Fatal("expected wrong Pi digit length to be rejected")
	}
}
