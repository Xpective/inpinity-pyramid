package geometry

import "errors"

var ErrGenesisGeometry = errors.New("invalid Genesis geometry")

// Coordinate describes a representable mathematical slot, not a claim or a block.
type Coordinate struct {
	Row      uint64 `json:"row,string"`
	Position uint64 `json:"position,string"`
	Index    uint64 `json:"global_index,string"`
	Width    uint64 `json:"row_width,string"`
	Mirror   uint64 `json:"mirror_position,string"`
	Axis     bool   `json:"axis"`
}

// FromGlobalIndex inverts GlobalIndex for the entire uint64 index space.
// The exclusive upper bound 2^32 is never squared; division avoids overflow.
func FromGlobalIndex(index uint64) (row, position uint64) {
	low, high := uint64(0), uint64(1)<<32
	for low+1 < high {
		mid := low + (high-low)/2
		if mid <= index/mid {
			low = mid
		} else {
			high = mid
		}
	}
	return low + 1, index - low*low + 1
}

// Describe performs only bounded integer arithmetic and allocates no slot state.
func Describe(row, position uint64) (Coordinate, error) {
	index, err := GlobalIndex(row, position)
	if err != nil {
		return Coordinate{}, err
	}
	width, _ := PositionCount(row)
	mirror, _ := MirrorPosition(row, position)
	return Coordinate{Row: row, Position: position, Index: index, Width: width,
		Mirror: mirror, Axis: IsAxis(row, position)}, nil
}

// WithinGenesis reports coordinate range membership, not cryptographic proof,
// ownership, allocation, or activation. Both counts must describe complete rows.
func WithinGenesis(index, rows, slots uint64) (bool, error) {
	if rows == 0 || rows > maxUint64/rows || rows*rows != slots {
		return false, ErrGenesisGeometry
	}
	return index < slots, nil
}
