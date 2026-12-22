package geometry

import "testing"

func TestGrowingSkyExtent(t *testing.T) {
	for _, v := range [][4]uint64{
		{1, 1, 1, 0}, {1000000, 1000000, 1000, 0},
		{1002001, 1000001, 1000, 1}, {1002001, 1002000, 1000, 2000},
		{1002001, 1002001, 1001, 0},
		{52560000, 52560000, 7249, 11999},
		{5256000000, 5256000000, 72498, 39996},
		{^uint64(0), ^uint64(0), (uint64(1)<<32)-1, (uint64(1)<<33)-2},
	} {
		e, err := GrowingSkyExtent(v[0], v[1])
		if err != nil || e.CompleteRows != v[2] || e.PartialSlots != v[3] ||
			e.CompleteSlots+e.PartialSlots != v[1] {
			t.Fatalf("extent %v: %+v %v", v, e, err)
		}
	}
	for _, v := range [][2]uint64{{0, 0}, {1, 0}, {1, 2}} {
		if _, err := GrowingSkyExtent(v[0], v[1]); err == nil {
			t.Fatalf("accepted invalid extent %v", v)
		}
	}
}

func TestGrowingSkyStableHistoryAndError(t *testing.T) {
	const radius, azimuth = uint64(234567891), uint64(123456789)
	a, err := ProjectGrowingSky(1000000, 1000000, radius, azimuth)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ProjectGrowingSky(1002001, 1002000, radius, azimuth)
	if err != nil || a.Coordinate != b.Coordinate {
		t.Fatalf("partial ring shifted map: %+v %v", b, err)
	}
	c, err := ProjectGrowingSky(5256000000, 5256000000, radius, azimuth)
	if err != nil || c.Coordinate == a.Coordinate || c.Coordinate.Index >= c.Extent.CompleteSlots {
		t.Fatalf("refinement: %+v %v", c, err)
	}
	history, err := ProjectGrowingSky(5256000000, 1000000, radius, azimuth)
	if err != nil || history.Coordinate != a.Coordinate ||
		history.RadialErrorCeilMAS != a.RadialErrorCeilMAS ||
		history.AzimuthErrorCeilMAS != a.AzimuthErrorCeilMAS {
		t.Fatalf("historical projection changed: %+v %v", history, err)
	}
	for _, slots := range []uint64{1, 4, 9, 1000000, 5256000000, ^uint64(0)} {
		p, err := ProjectGrowingSky(slots, slots, 0, SkyTurnMAS-1)
		if err != nil || p.Coordinate.Index != 0 || p.RadialErrorCeilMAS != 0 || p.AzimuthDefined {
			t.Fatalf("origin: %+v %v", p, err)
		}
		for _, d := range []uint64{0, 1, radius, SkyHalfTurnMAS-1, SkyHalfTurnMAS} {
			for _, angle := range []uint64{0, 1, azimuth, SkyTurnMAS/2, SkyTurnMAS-1} {
				p, err := ProjectGrowingSky(slots, slots, d, angle)
				if err != nil || p.Coordinate.Index >= p.Extent.CompleteSlots {
					t.Fatalf("projection bounds: %+v %v", p, err)
				}
				if p.Extent.CompleteRows > 1 &&
					p.RadialErrorCeilMAS > flowerCeilRatio(SkyHalfTurnMAS, 2*(p.Extent.CompleteRows-1)) {
					t.Fatalf("radial error: %+v", p)
				}
				if p.AzimuthDefined && p.AzimuthErrorCeilMAS > flowerCeilRatio(SkyTurnMAS, 2*p.Coordinate.PhaseDenominator) {
					t.Fatalf("azimuth error: %+v", p)
				}
			}
		}
	}
}
