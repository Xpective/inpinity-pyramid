package monetary

import "testing"

func TestEVMBlockGasBudget(t *testing.T) {
	b := EVMBlockGas{Height: 8, Limit: 200, Used: 0}
	first, err := b.Record(8, 150, 100)
	if err != nil || first.Used != 100 || b.Used != 0 {
		t.Fatal(first, err)
	}
	if first.Admit(8, 101) == nil {
		t.Fatal("oversubscribed declared limit")
	}
	second, err := first.Record(8, 100, 100)
	if err != nil || second.Used != 200 {
		t.Fatal(second, err)
	}
	if second.Admit(8, 1) == nil {
		t.Fatal("full block")
	}
	for _, row := range []struct {
		b           EVMBlockGas
		h           int64
		limit, used uint64
	}{
		{b, 9, 1, 1}, {b, 8, 1, 0}, {b, 8, 1, 2}, {b, 8, 0, 0},
		{EVMBlockGas{8, 3, 0}, 8, 1, 1}, {EVMBlockGas{8, 2, 3}, 8, 1, 1},
	} {
		if _, err := row.b.Record(row.h, row.limit, row.used); err == nil {
			t.Fatal("invalid gas observation", row)
		}
	}
	max := ^uint64(0) - 1
	near := EVMBlockGas{8, max, max - 1}
	got, err := near.Record(8, 1, 1)
	if err != nil || got.Used != max {
		t.Fatal(got, err)
	}
}
