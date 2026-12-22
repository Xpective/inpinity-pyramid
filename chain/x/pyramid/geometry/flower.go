package geometry

import "errors"

const (
	// Integer milliarcseconds; no trigonometry in canonical addressing.
	SkyHalfTurnMAS uint64 = 648000000
	SkyTurnMAS     uint64 = 1296000000
	FlowerSectors  uint64 = 360
)

var ErrFlowerProjection = errors.New("invalid flower projection")

// FlowerCoordinate is a read-only candidate projection, not a block or claim.
// Exact phase is PhaseNumerator/PhaseDenominator turns.
type FlowerCoordinate struct {
	Index            uint64 `json:"global_index,string"`
	Row              uint64 `json:"row,string"`
	Position         uint64 `json:"position,string"`
	Ring             uint64 `json:"ring,string"`
	PhaseNumerator   uint64 `json:"phase_numerator,string"`
	PhaseDenominator uint64 `json:"phase_denominator,string"`
	Sector           uint64 `json:"sector"`
}

// FlowerFromIndex preserves every representable slot, including both seam
// neighbors. The origin uses the canonical phase 0/1.
func FlowerFromIndex(index uint64) FlowerCoordinate {
	row, position := FromGlobalIndex(index)
	width, _ := PositionCount(row)
	var phase uint64
	if position >= row {
		phase = position - row
	} else {
		phase = width - (row - position)
	}
	// row <= 2^32; width <= 2^33-1. Multiplication cannot overflow.
	return FlowerCoordinate{
		Index: index, Row: row, Position: position, Ring: row - 1,
		PhaseNumerator: phase, PhaseDenominator: width,
		Sector: FlowerSectors * phase / width,
	}
}

// FlowerIndex inverts an exact lattice phase; it rejects rather than wraps
// invalid input. It never infers an address from a lossy sector number.
func FlowerIndex(row, phase uint64) (uint64, error) {
	if row == 0 || row > uint64(1)<<32 {
		return 0, ErrFlowerProjection
	}
	width, _ := PositionCount(row)
	if phase >= width {
		return 0, ErrFlowerProjection
	}
	position := row
	if phase <= row-1 {
		position += phase
	} else {
		position -= width - phase
	}
	return GlobalIndex(row, position)
}

// FlowerRotation is a virtual block clock only. The caller supplies an
// explicitly defined zero-based block ordinal, not a slot or UTC time.
func FlowerRotation(ordinal uint64) (cycle, sector uint64) {
	return ordinal / FlowerSectors, ordinal % FlowerSectors
}

// SkySlot quantizes precomputed angular coordinates into a chosen finite
// projection. It is not an ephemeris or a physical distance calculator.
// Exact halfway cases round upward; multiple sources may share one slot.
func SkySlot(rows, radiusMAS, azimuthMAS uint64) (FlowerCoordinate, error) {
	if rows == 0 || rows > uint64(1)<<32 || radiusMAS > SkyHalfTurnMAS ||
		azimuthMAS >= SkyTurnMAS {
		return FlowerCoordinate{}, ErrFlowerProjection
	}
	// Both products and rounding offsets fit uint64 under the bounds.
	ring := (radiusMAS*(rows-1) + SkyHalfTurnMAS/2) / SkyHalfTurnMAS
	row := ring + 1
	width, _ := PositionCount(row)
	phase := ((azimuthMAS*width + SkyTurnMAS/2) / SkyTurnMAS) % width
	index, err := FlowerIndex(row, phase)
	if err != nil {
		return FlowerCoordinate{}, err
	}
	return FlowerFromIndex(index), nil
}
