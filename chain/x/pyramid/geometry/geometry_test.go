package geometry

import (
	"errors"
	"math"
	"testing"
)

func TestPositionCount(t *testing.T) {
	want := []uint64{1, 3, 5, 7, 9}
	for i, expected := range want {
		got, err := PositionCount(uint64(i + 1))
		if err != nil {
			t.Fatalf("PositionCount(%d): %v", i+1, err)
		}
		if got != expected {
			t.Fatalf("PositionCount(%d) = %d, want %d", i+1, got, expected)
		}
	}
}

func TestGlobalIndexAndSquareInvariant(t *testing.T) {
	for row := uint64(1); row <= 100; row++ {
		count, err := PositionCount(row)
		if err != nil {
			t.Fatal(err)
		}
		last, err := GlobalIndex(row, count)
		if err != nil {
			t.Fatal(err)
		}
		if last != row*row-1 {
			t.Fatalf("last index in row %d = %d, want %d", row, last, row*row-1)
		}
	}
}

func TestDecimalIndex(t *testing.T) {
	for position, expected := range []uint64{0, 1, 2} {
		got, err := DecimalIndex(2, uint64(position+1))
		if err != nil {
			t.Fatal(err)
		}
		if got != expected {
			t.Fatalf("DecimalIndex(2,%d) = %d, want %d", position+1, got, expected)
		}
	}
	got, err := DecimalIndex(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Fatalf("DecimalIndex(3,1) = %d, want 3", got)
	}
	if _, err := DecimalIndex(1, 1); !errors.Is(err, ErrNoDecimalDigit) {
		t.Fatalf("DecimalIndex(1,1) error = %v, want ErrNoDecimalDigit", err)
	}
}

func TestMirrorInvolution(t *testing.T) {
	for row := uint64(1); row <= 100; row++ {
		count, err := PositionCount(row)
		if err != nil {
			t.Fatal(err)
		}
		for position := uint64(1); position <= count; position++ {
			mirror, err := MirrorPosition(row, position)
			if err != nil {
				t.Fatal(err)
			}
			back, err := MirrorPosition(row, mirror)
			if err != nil {
				t.Fatal(err)
			}
			if back != position {
				t.Fatalf("mirror involution failed at (%d,%d): got %d", row, position, back)
			}
		}
	}
}

func TestInvalidCoordinatesAndOverflow(t *testing.T) {
	if _, err := PositionCount(0); !errors.Is(err, ErrInvalidRow) {
		t.Fatalf("PositionCount(0) error = %v", err)
	}
	if err := Validate(2, 0); !errors.Is(err, ErrInvalidPosition) {
		t.Fatalf("Validate(2,0) error = %v", err)
	}
	if err := Validate(2, 4); !errors.Is(err, ErrInvalidPosition) {
		t.Fatalf("Validate(2,4) error = %v", err)
	}
	if _, err := PositionCount(math.MaxUint64); !errors.Is(err, ErrIndexOverflow) {
		t.Fatalf("PositionCount(MaxUint64) error = %v", err)
	}
	if _, err := GlobalIndex(math.MaxUint64/2+1, 1); !errors.Is(err, ErrIndexOverflow) {
		t.Fatalf("GlobalIndex(large row) error = %v", err)
	}
}
