package geometry

// SkyExtent separates available geometry from the selected historical view.
// Counts refer to contiguous slots starting at index zero, NOT block heights.
// Callers must verify the prefix and its historical anchor independently.
type SkyExtent struct {
	VerifiedSlots uint64 `json:"verified_slots,string"`
	ViewSlots     uint64 `json:"view_slots,string"`
	CompleteRows  uint64 `json:"complete_rows,string"`
	CompleteSlots uint64 `json:"complete_slots,string"`
	PartialSlots  uint64 `json:"partial_slots,string"`
}

// GrowingSkyExtent selects only complete rings. A partly populated outer
// ring remains visible as chain progress but cannot change star placement.
// This function does not assert that any input count is authenticated.
func GrowingSkyExtent(verifiedSlots, viewSlots uint64) (SkyExtent, error) {
	if viewSlots == 0 || viewSlots > verifiedSlots {
		return SkyExtent{}, ErrFlowerProjection
	}
	row, position := FromGlobalIndex(viewSlots - 1)
	width, _ := PositionCount(row)
	if position != width {
		row--
	}
	// A count is uint64, so a complete row cannot reach 2^32.
	complete := row * row
	return SkyExtent{
		VerifiedSlots: verifiedSlots, ViewSlots: viewSlots,
		CompleteRows: row, CompleteSlots: complete,
		PartialSlots: viewSlots - complete,
	}, nil
}

// GrowingSkyProjection retains the input angles and exact extent alongside
// the derived coordinate. The ceilings below bound grid quantization only,
// not astrometric uncertainty or total spherical error.
type GrowingSkyProjection struct {
	Extent                 SkyExtent        `json:"extent"`
	RadiusMAS              uint64           `json:"radius_mas,string"`
	AzimuthMAS             uint64           `json:"azimuth_mas,string"`
	Coordinate             FlowerCoordinate `json:"coordinate"`
	RadialErrorCeilMAS     uint64           `json:"radial_error_ceil_mas,string"`
	AzimuthErrorCeilMAS    uint64           `json:"azimuth_error_ceil_mas,string"`
	AzimuthDefined         bool             `json:"azimuth_defined"`
}

// ProjectGrowingSky recomputes from original quantized angular observations,
// never from a previous projected slot. A source change or new observation
// is a different input, not a geometric refinement.
func ProjectGrowingSky(verifiedSlots, viewSlots, radiusMAS, azimuthMAS uint64) (GrowingSkyProjection, error) {
	extent, err := GrowingSkyExtent(verifiedSlots, viewSlots)
	if err != nil {
		return GrowingSkyProjection{}, err
	}
	c, err := SkySlot(extent.CompleteRows, radiusMAS, azimuthMAS)
	if err != nil {
		return GrowingSkyProjection{}, err
	}
	// Absolute radial error is an exact fraction in milliarcseconds.
	// All intermediates fit uint64 by the SkySlot bounds.
	radial := radiusMAS
	if extent.CompleteRows > 1 {
		den := extent.CompleteRows - 1
		radial = flowerCeilRatio(flowerAbsDelta(radiusMAS*den, c.Ring*SkyHalfTurnMAS), den)
	}
	out := GrowingSkyProjection{
		Extent: extent, RadiusMAS: radiusMAS, AzimuthMAS: azimuthMAS,
		Coordinate: c, RadialErrorCeilMAS: radial,
	}
	if c.Ring != 0 && radiusMAS != 0 && radiusMAS != SkyHalfTurnMAS {
		den := c.PhaseDenominator
		full := SkyTurnMAS * den
		delta := flowerAbsDelta(azimuthMAS*den, c.PhaseNumerator*SkyTurnMAS)
		if full-delta < delta {
			delta = full - delta
		}
		out.AzimuthDefined = true
		out.AzimuthErrorCeilMAS = flowerCeilRatio(delta, den)
	}
	return out, nil
}

func flowerAbsDelta(a, b uint64) uint64 {
	if a >= b {
		return a - b
	}
	return b - a
}

func flowerCeilRatio(n, d uint64) uint64 {
	q := n / d
	if n%d != 0 {
		q++
	}
	return q
}
