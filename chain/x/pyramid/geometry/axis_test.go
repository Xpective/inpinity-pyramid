package geometry

import (
	"math"
	"testing"
)

func TestAxisRelationsAllGenesisSlots(t *testing.T) {
	var axes, left, right uint64
	for row := uint64(1); row <= 1000; row++ {
		for pos := uint64(1); pos <= 2*row-1; pos++ {
			rel, err := DescribeAxis(row, pos)
			if err != nil {
				t.Fatal(err)
			}
			if rel.AxisIndex != row*(row-1) || rel.Distance != int64(pos)-int64(row) {
				t.Fatalf("axis drift at %d,%d: %+v", row, pos, rel)
			}
			twinRow, twinPos := FromGlobalIndex(rel.MirrorIndex)
			twin, err := DescribeAxis(twinRow, twinPos)
			index, indexErr := GlobalIndex(row, pos)
			if err != nil || indexErr != nil || twinRow != row || twin.MirrorIndex != index ||
				twin.Distance != -rel.Distance {
				t.Fatalf("mirror drift at %d,%d", row, pos)
			}
			switch rel.Side {
			case "axis":
				axes++
				if !IsAxis(row, pos) || rel.Distance != 0 || rel.MirrorIndex != index {
					t.Fatalf("invalid axis %d,%d", row, pos)
				}
			case "left":
				left++
				if IsAxis(row, pos) || rel.Distance >= 0 || twin.Side != "right" {
					t.Fatal("invalid left")
				}
			case "right":
				right++
				if IsAxis(row, pos) || rel.Distance <= 0 || twin.Side != "left" {
					t.Fatal("invalid right")
				}
			default:
				t.Fatal("unknown side")
			}
			if rel.NextAxisIndex == nil || *rel.NextAxisIndex != row*(row+1) {
				t.Fatal("next axis")
			}
			if row == 1 {
				if rel.PreviousAxisIndex != nil {
					t.Fatal("origin has previous axis")
				}
			} else if rel.PreviousAxisIndex == nil || *rel.PreviousAxisIndex != (row-1)*(row-2) {
				t.Fatal("previous axis")
			}
		}
	}
	if axes != 1000 || left != 499500 || right != 499500 {
		t.Fatalf("unexpected partition %d/%d/%d", left, axes, right)
	}
}

func TestAxisRelationsBoundaries(t *testing.T) {
	rel, err := DescribeAxis(1<<32, (1<<33)-1)
	if err != nil || rel.NextAxisIndex != nil || rel.Distance != (1<<32)-1 ||
		rel.MirrorIndex != (uint64(1)<<32-1)*(uint64(1)<<32-1) {
		t.Fatalf("last row: %+v %v", rel, err)
	}
	twin, err := DescribeAxis(1<<32, 1)
	if err != nil || twin.MirrorIndex != math.MaxUint64 || twin.Distance != -rel.Distance {
		t.Fatalf("last mirror: %+v %v", twin, err)
	}
	for _, c := range [][2]uint64{{0,0},{1,2},{2,0},{1<<32+1,1}} {
		if _, err := DescribeAxis(c[0], c[1]); err == nil {
			t.Fatalf("invalid coordinate accepted: %v", c)
		}
	}
	if IsAxis(0,0) || IsAxis(math.MaxUint64,math.MaxUint64) {
		t.Fatal("invalid axis accepted")
	}
}
