// Package analysis provides deterministic, read-only analysis of canonical
// Pi/Phi digits. It is intentionally outside consensus state and does not
// affect Genesis roots or slot identity.
package analysis

import (
	"errors"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const MaxAnalyzedPositions uint64 = 10_000_000

var (
	ErrInvalidDigit       = errors.New("Pi/Phi input contains a non-decimal digit")
	ErrInsufficientDigits = errors.New("not enough canonical digits for requested row")
	ErrAnalysisLimit      = errors.New("requested row exceeds the analysis position limit")
)

// MirrorPair identifies two one-based positions in the same row whose
// corresponding Pi or Phi digits are equal. The middle axis is not a pair.
type MirrorPair struct {
	LeftPosition  uint64
	RightPosition uint64
	Digit         byte
}

// RowAnalysis contains reproducible observations for one pyramid row.
// All positions are one-based. The slices are ordered by ascending position.
type RowAnalysis struct {
	Row                    uint64
	PositionCount          uint64
	PiMirrorEqualPairs     []MirrorPair
	PhiMirrorEqualPairs    []MirrorPair
	PiPhiEqualPositions    []uint64
}

// AnalyzeRow computes symmetry and same-slot Pi/Phi equality from the supplied
// canonical decimal digit streams. Row one uses the fixed integer digits Pi=3
// and Phi=1. Rows two and later use the corresponding fractional digits.
//
// This function is a read-only reference calculation: it does not persist
// state, assign slots, or participate in consensus. Slot-level rarity is
// available separately through AnalyzeSlot.
func AnalyzeRow(row uint64, piDigits, phiDigits []byte) (RowAnalysis, error) {
	count, err := geometry.PositionCount(row)
	if err != nil {
		return RowAnalysis{}, fmt.Errorf("validate row: %w", err)
	}
	if count > MaxAnalyzedPositions {
		return RowAnalysis{}, ErrAnalysisLimit
	}

	result := RowAnalysis{
		Row:           row,
		PositionCount: count,
		PiMirrorEqualPairs:  make([]MirrorPair, 0),
		PhiMirrorEqualPairs: make([]MirrorPair, 0),
		PiPhiEqualPositions: make([]uint64, 0),
	}

	for position := uint64(1); position <= count; position++ {
		slot, err := AnalyzeSlot(row, position, piDigits, phiDigits)
		if err != nil {
			return RowAnalysis{}, err
		}

		if slot.Features.PiPhiMatch {
			result.PiPhiEqualPositions = append(result.PiPhiEqualPositions, position)
		}
		if position < slot.MirrorPosition && slot.Features.PiMirror {
			result.PiMirrorEqualPairs = append(result.PiMirrorEqualPairs, MirrorPair{
				LeftPosition: position, RightPosition: slot.MirrorPosition, Digit: slot.PiDigit,
			})
		}
		if position < slot.MirrorPosition && slot.Features.PhiMirror {
			result.PhiMirrorEqualPairs = append(result.PhiMirrorEqualPairs, MirrorPair{
				LeftPosition: position, RightPosition: slot.MirrorPosition, Digit: slot.PhiDigit,
			})
		}
	}

	return result, nil
}

func digitAt(row, position uint64, digits []byte, integerDigit byte) (byte, error) {
	if row == 1 {
		if err := geometry.Validate(row, position); err != nil {
			return 0, err
		}
		return integerDigit, nil
	}

	index, err := geometry.DecimalIndex(row, position)
	if err != nil {
		return 0, err
	}
	if index >= uint64(len(digits)) {
		return 0, ErrInsufficientDigits
	}

	digit := digits[int(index)]
	if digit < '0' || digit > '9' {
		return 0, ErrInvalidDigit
	}
	return digit - '0', nil
}
