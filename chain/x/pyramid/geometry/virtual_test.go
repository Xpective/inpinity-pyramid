package geometry

import (
	"math"
	"testing"
)

func TestVirtualGeometryBoundaries(t *testing.T) {
	cases := []struct{ index, row, position uint64 }{
		{0, 1, 1}, {1, 2, 1}, {3, 2, 3}, {4, 3, 1},
		{999999, 1000, 1999}, {1000000, 1001, 1},
		{999999999999, 1000000, 1999999},
		{math.MaxUint64, 1 << 32, (1 << 33) - 1},
	}
	for _, v := range cases {
		row, pos := FromGlobalIndex(v.index)
		if row != v.row || pos != v.position {
			t.Fatalf("index %d: got (%d,%d), want (%d,%d)", v.index, row, pos, v.row, v.position)
		}
		c, err := Describe(row, pos)
		if err != nil || c.Index != v.index {
			t.Fatalf("roundtrip %d: %+v %v", v.index, c, err)
		}
		member, err := WithinGenesis(c.Index, 1000, 1000000)
		if err != nil || member != (v.index < 1000000) {
			t.Fatalf("Genesis boundary at %d: %v %v", v.index, member, err)
		}
	}
	for _, v := range [][2]uint64{{0, 1}, {2, 0}, {2, 4}, {1<<32 + 1, 1}} {
		if _, err := Describe(v[0], v[1]); err == nil {
			t.Fatalf("accepted invalid coordinate %v", v)
		}
	}
	for _, v := range [][2]uint64{{0, 0}, {1000, 999999}, {1 << 32, 0}} {
		if _, err := WithinGenesis(0, v[0], v[1]); err == nil {
			t.Fatalf("accepted invalid Genesis %v", v)
		}
	}
}

func FuzzVirtualGeometry(f *testing.F) {
	for _, index := range []uint64{0, 1, 3, 4, 999999, 1000000, math.MaxUint64} {
		f.Add(index)
	}
	f.Fuzz(func(t *testing.T, index uint64) {
		row, position := FromGlobalIndex(index)
		c, err := Describe(row, position)
		if err != nil || c.Index != index || c.Axis != (row == position) {
			t.Fatalf("invalid roundtrip: %d %+v %v", index, c, err)
		}
		back, err := MirrorPosition(row, c.Mirror)
		if err != nil || back != position {
			t.Fatalf("invalid mirror: %d %+v %v", index, c, err)
		}
	})
}
