package merkle

import (
	"math"
	"testing"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

// Keep the independent geometry and Merkle implementations in agreement.
// The existing million-slot root test independently pins the encoded root.
func TestGeometryMatchesMerkleLeafOrder(t *testing.T) {
	for i := uint64(0); i < MaxProofSlots; i++ {
		row, position := geometry.FromGlobalIndex(i)
		wantRow := integerSqrt(i) + 1
		wantPosition := i - (wantRow-1)*(wantRow-1) + 1
		if row != wantRow || position != wantPosition {
			t.Fatalf("coordinate drift at %d", i)
		}
		index, err := proofIndex(MaxProofSlots, Coordinate{Row: row, Position: position})
		if err != nil || index != i {
			t.Fatalf("proof index drift at %d: %d %v", i, index, err)
		}
		if i != 0 {
			digit, err := geometry.DecimalIndex(row, position)
			if err != nil || digit != i-1 {
				t.Fatalf("digit index drift at %d", i)
			}
		}
	}
	row, _ := geometry.FromGlobalIndex(math.MaxUint64)
	if row != integerSqrt(math.MaxUint64)+1 {
		t.Fatal("maximum index drift")
	}
}
