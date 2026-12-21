package geometry

import (
	"errors"
	"math"
	"testing"
)

func TestRowContractProductionProfile(t *testing.T) {
	var next, previousWidth uint64
	for row := uint64(1); row <= 1000; row++ {
		b, err := DescribeRow(row)
		if err != nil {
			t.Fatal(err)
		}
		if b.Row != row || b.Width != 2*row-1 || b.FirstIndex != next ||
			b.LastIndex != row*row-1 || b.LastIndex-b.FirstIndex+1 != b.Width {
			t.Fatalf("row contract failed: %+v", b)
		}
		if row > 1 && b.Width-previousWidth != 2 {
			t.Fatalf("row growth failed: %+v", b)
		}
		for position := uint64(1); position <= b.Width; position++ {
			index, err := GlobalIndex(row, position)
			if err != nil || index != b.FirstIndex+position-1 {
				t.Fatalf("coordinate failed: %d,%d", row, position)
			}
		}
		for _, invalid := range []uint64{0, b.Width + 1} {
			if err := Validate(row, invalid); !errors.Is(err, ErrInvalidPosition) {
				t.Fatalf("accepted invalid position %d,%d: %v", row, invalid, err)
			}
		}
		next, previousWidth = b.LastIndex+1, b.Width
	}
	if next != 1000000 {
		t.Fatalf("unexpected production count %d", next)
	}
}

func TestRowContractOriginAndIndexLimit(t *testing.T) {
	origin, err := DescribeRow(1)
	if err != nil || origin != (RowBounds{Row: 1, Width: 1, FirstIndex: 0, LastIndex: 0}) {
		t.Fatalf("invalid origin: %+v %v", origin, err)
	}
	last, err := DescribeRow(1 << 32)
	if err != nil || last.LastIndex != math.MaxUint64 || last.Width != (1<<33)-1 ||
		last.LastIndex-last.FirstIndex+1 != last.Width {
		t.Fatalf("invalid final row: %+v %v", last, err)
	}
	if _, err := DescribeRow(0); !errors.Is(err, ErrInvalidRow) {
		t.Fatalf("zero row: %v", err)
	}
	if _, err := DescribeRow((1 << 32) + 1); !errors.Is(err, ErrIndexOverflow) {
		t.Fatalf("unindexable row: %v", err)
	}
}
