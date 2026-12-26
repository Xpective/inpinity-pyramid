// Package subbatch plans adaptive ISBP capture capacity without changing
// the existing Merkle profile, SDK state, block gas, rewards or consensus.
package subbatch

import (
	"fmt"
	"math/bits"
)

const PositionsPerBranch uint64 = 8192
const DefaultGroupSize uint64 = 16

// CapacityPolicy is supplied by the host after measuring its resources.
// Byte and gas values are conservative reservation estimates, not actual
// admission/execution meters. The host must enforce real limits and reject
// oversize inputs. No field is a network-wide consensus parameter.
type CapacityPolicy struct {
	MaxPending, MaxIngressPerInterval uint64
	QueueByteBudget, MaxTxBytes       uint64
	MaxProposalTx, ProposalByteBudget uint64
	ProposalGasBudget, MaxTxGas       uint64
}

type CapacityPlan struct {
	Offered, Pending, Admitted, NotAdmitted uint64
	Queued, ProposalAllowance, Carry       uint64
	OccupiedCells, OccupiedBranches         uint64
	LogicalBranches, BranchDepth            uint64
}

func ceilDiv(n, d uint64) uint64 {
	q := n / d
	if n%d != 0 {
		q++
	}
	return q
}

// PlanCapacity uses arithmetic only: no empty cells, transaction objects
// or branches are allocated. Offered means eligible demand after host-side
// checks; Admitted is a planning allowance, not a receipt or queue write.
// Carry is conditional on the proposal allowance actually being committed.
// Existing pending work is never dropped to satisfy a smaller new policy.
func PlanCapacity(p CapacityPolicy, pending, offered uint64) (CapacityPlan, error) {
	var zero CapacityPlan
	if p.MaxPending == 0 || p.MaxIngressPerInterval == 0 || p.MaxTxBytes == 0 ||
		p.QueueByteBudget == 0 || p.MaxProposalTx == 0 || p.ProposalByteBudget == 0 ||
		p.ProposalGasBudget == 0 || p.MaxTxGas == 0 {
		return zero, fmt.Errorf("invalid subbatch capacity policy")
	}
	capacity := min(p.MaxPending, p.QueueByteBudget/p.MaxTxBytes)
	var admitted uint64
	if pending < capacity {
		admitted = min(offered, p.MaxIngressPerInterval, capacity-pending)
	}
	// Addition is bounded by capacity, or admitted is zero.
	queued := pending + admitted
	proposal := min(queued, p.MaxProposalTx, p.ProposalByteBudget/p.MaxTxBytes, p.ProposalGasBudget/p.MaxTxGas)
	cells := ceilDiv(queued, DefaultGroupSize)
	used := ceilDiv(cells, PositionsPerBranch)
	// At least one virtual branch defines the address space, but even
	// that branch has no occupied cells when the queue is empty.
	logical, depth := uint64(1), uint64(0)
	if used > 1 {
		depth = uint64(bits.Len64(used - 1))
		logical = uint64(1) << depth
	}
	return CapacityPlan{
		Offered: offered, Pending: pending, Admitted: admitted, NotAdmitted: offered - admitted,
		Queued: queued, ProposalAllowance: proposal, Carry: queued - proposal,
		OccupiedCells: cells, OccupiedBranches: used, LogicalBranches: logical, BranchDepth: depth,
	}, nil
}

// CapturePosition addresses the ordered eligible queue, not committed
// transaction order or real arrival time. A host must retain the window ID
// and actual receipts separately. It cannot infer a consensus timestamp.
type CapturePosition struct {
	Branch, Cell, InCell uint64
}

func LocateCapture(count, index uint64) (CapturePosition, error) {
	if index >= count {
		return CapturePosition{}, fmt.Errorf("capture index outside queue")
	}
	group := index / DefaultGroupSize
	return CapturePosition{
		Branch: group / PositionsPerBranch,
		Cell: group % PositionsPerBranch,
		InCell: index % DefaultGroupSize,
	}, nil
}
