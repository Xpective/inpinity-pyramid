// Package reference evaluates the proposed DEC-002 model A offline.
// It has no keeper, allocation, or consensus side effects.
package reference

import "errors"

const Capacity uint64 = 1_000_000

type Status string

const (
	BeforeChain Status = "before_chain"
	Reference   Status = "reference"
	Exhausted   Status = "capacity_exhausted"
)

type Slot struct {
	Index    uint64
	Row      uint64
	Position uint64
	Mirror   uint64
	Axis     bool
}

// ModelA returns a one-based slot only for Reference. Both heights must
// be positive. The caller is responsible for establishing commitment.
func ModelA(height, initial uint64) (Slot, Status, error) {
	if initial == 0 || height == 0 {
		return Slot{}, "", errors.New("heights must be positive")
	}
	if height < initial {
		return Slot{}, BeforeChain, nil
	}
	offset := height - initial
	if offset >= Capacity {
		return Slot{}, Exhausted, nil
	}

	// Build floor(sqrt(offset)) one bit at a time. The largest possible
	// completed row is 999, so each trial is bounded by 1023.
	var completed uint64
	for bit := uint64(512); bit != 0; bit >>= 1 {
		trial := completed | bit
		if trial*trial <= offset {
			completed = trial
		}
	}
	row := completed + 1
	position := offset - completed*completed + 1
	return Slot{
		Index:    offset + 1,
		Row:      row,
		Position: position,
		Mirror:   2*row - position,
		Axis:     position == row,
	}, Reference, nil
}
