package subbatch

import (
	"math"
	"testing"
)

func testCapacity() CapacityPolicy {
	return CapacityPolicy{
		MaxPending: 100000000, MaxIngressPerInterval: 100000000,
		QueueByteBudget: 100000000000, MaxTxBytes: 1000,
		MaxProposalTx: 1000, ProposalByteBudget: 1000000,
		ProposalGasBudget: 100000000, MaxTxGas: 100000,
	}
}

func TestAdaptiveCapacityCellDivision(t *testing.T) {
	p := testCapacity()
	for _, tc := range []struct{ n, cells, occupied, logical uint64 }{
		{0, 0, 0, 1}, {1, 1, 1, 1}, {16, 1, 1, 1},
		{17, 2, 1, 1}, {131072, 8192, 1, 1},
		{131073, 8193, 2, 2}, {262145, 16385, 3, 4},
		{10000000, 625000, 77, 128},
		{10000001, 625001, 77, 128},
		{100000000, 6250000, 763, 1024},
	} {
		got, err := PlanCapacity(p, 0, tc.n)
		if err != nil || got.Admitted != tc.n || got.OccupiedCells != tc.cells ||
			got.OccupiedBranches != tc.occupied || got.LogicalBranches != tc.logical {
			t.Fatalf("capacity %d: %+v %v", tc.n, got, err)
		}
		if got.ProposalAllowance+got.Carry != got.Queued || got.ProposalAllowance > 1000 {
			t.Fatalf("proposal limit violated: %+v", got)
		}
	}
	// A smaller next queue needs fewer branches without renumbering history.
	got, err := PlanCapacity(p, 0, 7)
	if err != nil || got.LogicalBranches != 1 || got.OccupiedCells != 1 {
		t.Fatalf("shrink: %+v %v", got, err)
	}
}

func TestAdaptiveCapacityBackpressure(t *testing.T) {
	p := testCapacity()
	p.MaxPending, p.MaxIngressPerInterval = 100, 30
	p.QueueByteBudget = 50000
	p.ProposalByteBudget, p.ProposalGasBudget = 10000, 300000
	got, err := PlanCapacity(p, 40, 100)
	if err != nil || got.Admitted != 10 || got.NotAdmitted != 90 ||
		got.Queued != 50 || got.ProposalAllowance != 3 || got.Carry != 47 {
		t.Fatalf("backpressure: %+v %v", got, err)
	}
	got, err = PlanCapacity(p, 70, 100)
	if err != nil || got.Admitted != 0 || got.Queued != 70 || got.Carry != 67 {
		t.Fatalf("policy shrink dropped queued work: %+v %v", got, err)
	}
	p = testCapacity()
	p.MaxIngressPerInterval = 7
	got, err = PlanCapacity(p, 0, 20)
	if err != nil || got.Admitted != 7 || got.NotAdmitted != 13 {
		t.Fatalf("interval limit: %+v %v", got, err)
	}
	p.MaxTxBytes = 0
	if got, err := PlanCapacity(p, 0, 1); err == nil || got != (CapacityPlan{}) {
		t.Fatal("invalid policy accepted")
	}
}

func TestAdaptiveCapacityPositionsAndOverflow(t *testing.T) {
	for _, tc := range []struct{ index, branch, cell, offset uint64 }{
		{0, 0, 0, 0}, {15, 0, 0, 15}, {16, 0, 1, 0},
		{131071, 0, 8191, 15}, {131072, 1, 0, 0},
		{9999999, 76, 2407, 15},
	} {
		got, err := LocateCapture(10000000, tc.index)
		if err != nil || got != (CapturePosition{tc.branch, tc.cell, tc.offset}) {
			t.Fatalf("position %d: %+v %v", tc.index, got, err)
		}
	}
	if _, err := LocateCapture(10000000, 10000000); err == nil {
		t.Fatal("out-of-range position accepted")
	}
	p := CapacityPolicy{
		MaxPending: math.MaxUint64, MaxIngressPerInterval: math.MaxUint64,
		QueueByteBudget: math.MaxUint64, MaxTxBytes: 1,
		MaxProposalTx: 1, ProposalByteBudget: 1, ProposalGasBudget: 1, MaxTxGas: 1,
	}
	got, err := PlanCapacity(p, math.MaxUint64-1, math.MaxUint64)
	if err != nil || got.Admitted != 1 || got.Queued != math.MaxUint64 ||
		got.Carry != math.MaxUint64-1 || got.LogicalBranches != 1<<47 {
		t.Fatalf("overflow: %+v %v", got, err)
	}
}
