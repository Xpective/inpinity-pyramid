package geometry

import "testing"

func TestFlowerGolden(t *testing.T) {
	vectors := []struct{ index, row, pos, phase, width, sector uint64 }{
		{0, 1, 1, 0, 1, 0},
		{1, 2, 1, 2, 3, 240},
		{2, 2, 2, 0, 3, 0},
		{3, 2, 3, 1, 3, 120},
		{4, 3, 1, 3, 5, 216},
		{6, 3, 3, 0, 5, 0},
		{8, 3, 5, 2, 5, 144},
	}
	for _, v := range vectors {
		c := FlowerFromIndex(v.index)
		if c.Index != v.index || c.Row != v.row || c.Position != v.pos ||
			c.Ring != v.row-1 || c.PhaseNumerator != v.phase ||
			c.PhaseDenominator != v.width || c.Sector != v.sector {
			t.Fatalf("index %d: %+v", v.index, c)
		}
	}
}

func TestFlowerGenesisAndBoundaries(t *testing.T) {
	check := func(index uint64) {
		c := FlowerFromIndex(index)
		back, err := FlowerIndex(c.Row, c.PhaseNumerator)
		if err != nil || back != index || c.Sector >= FlowerSectors {
			t.Fatalf("roundtrip %d: %+v %d %v", index, c, back, err)
		}
		m, err := MirrorPosition(c.Row, c.Position)
		if err != nil {
			t.Fatal(err)
		}
		mi, err := GlobalIndex(c.Row, m)
		if err != nil {
			t.Fatal(err)
		}
		other := FlowerFromIndex(mi)
		if (c.PhaseNumerator+other.PhaseNumerator)%c.PhaseDenominator != 0 {
			t.Fatalf("mirror %d", index)
		}
	}
	for i := uint64(0); i < 1000000; i++ {
		check(i)
	}
	for _, i := range []uint64{1000000, 1002000, (uint64(1)<<63)-1, uint64(1)<<63, ^uint64(0)} {
		check(i)
	}
	for _, v := range [][2]uint64{{0, 0}, {1, 1}, {2, 3}, {(uint64(1)<<32)+1, 0}} {
		if _, err := FlowerIndex(v[0], v[1]); err == nil {
			t.Fatalf("accepted invalid phase %v", v)
		}
	}
}

func TestFlowerClockAndSkyQuantization(t *testing.T) {
	for _, v := range [][3]uint64{{0, 0, 0}, {359, 0, 359}, {360, 1, 0}, {721, 2, 1}} {
		cycle, sector := FlowerRotation(v[0])
		if cycle != v[1] || sector != v[2] {
			t.Fatalf("rotation %v", v)
		}
	}
	for _, v := range [][4]uint64{
		{1000, 0, 0, 0},
		{1000, 0, SkyTurnMAS-1, 0},
		{3, SkyHalfTurnMAS, 0, 6},
		{3, SkyHalfTurnMAS, SkyTurnMAS/4, 7},
		{3, SkyHalfTurnMAS, SkyTurnMAS-1, 6},
		{2, SkyHalfTurnMAS/2, 0, 2},
		{uint64(1)<<32, SkyHalfTurnMAS, SkyTurnMAS/2, ((uint64(1)<<32)-1)*((uint64(1)<<32)-1)},
	} {
		c, err := SkySlot(v[0], v[1], v[2])
		if err != nil || c.Index != v[3] {
			t.Fatalf("sky %v: %+v %v", v, c, err)
		}
	}
	for _, v := range [][3]uint64{{0, 0, 0}, {(uint64(1)<<32)+1, 0, 0},
		{1, SkyHalfTurnMAS+1, 0}, {1, 0, SkyTurnMAS}} {
		if _, err := SkySlot(v[0], v[1], v[2]); err == nil {
			t.Fatalf("accepted invalid sky %v", v)
		}
	}
}
