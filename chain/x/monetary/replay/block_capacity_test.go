package replay

import (
	"math"
	"testing"
)

func TestCompactBlockCapacity(t *testing.T) {
	p := CompactBlockPolicy{SafetyReserve: 3000000, BatchOverhead: 20000, PerRecord: 120000}
	for _, c := range []struct {
		used             uint64
		requested, count int
		budget           uint64
	}{
		{0, 64, 58, 6980000}, {4000000, 64, 24, 2900000}, {6860000, 64, 1, 140000},
		{6860001, 64, 0, 0}, {7000000, 64, 0, 0}, {10000000, 1, 0, 0}, {0, 1, 1, 140000},
	} {
		n, budget, err := PlanCompactBlockBatch(10000000, c.used, p, c.requested)
		if err != nil || n != c.count || budget != c.budget {
			t.Fatal(c, n, budget, err)
		}
	}
	for _, c := range []struct {
		limit, used uint64
		p           CompactBlockPolicy
		requested   int
	}{
		{0, 0, p, 1}, {1, 2, p, 1}, {10000000, 0, p, 0}, {10000000, 0, p, 65}, {10000000, 0, CompactBlockPolicy{}, 1},
		{10000000, 0, CompactBlockPolicy{SafetyReserve: 10000000, PerRecord: 1}, 1},
	} {
		if n, b, e := PlanCompactBlockBatch(c.limit, c.used, c.p, c.requested); e == nil || n != 0 || b != 0 {
			t.Fatal("bad input", c)
		}
	}
	n, b, e := PlanCompactBlockBatch(math.MaxUint64, 0, CompactBlockPolicy{SafetyReserve: 1, BatchOverhead: 1, PerRecord: math.MaxUint64 / 2}, 64)
	if e != nil || n != 1 || b != math.MaxUint64/2+1 {
		t.Fatal("overflow boundary", n, b, e)
	}
}
