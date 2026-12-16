// Package geometry contains the pure, deterministic coordinate rules for
// the Inpinity Pi/Phi pyramid. It has no Cosmos SDK or I/O dependencies.
package geometry

import "errors"

var (
	ErrInvalidRow      = errors.New("row must be greater than zero")
	ErrInvalidPosition = errors.New("position is outside the row")
	ErrIndexOverflow   = errors.New("pyramid index overflows uint64")
	ErrNoDecimalDigit  = errors.New("row one uses integer digits, not decimal digits")
)

const maxUint64 = ^uint64(0)

// PositionCount returns the number of positions in a one-based row.
// Row n contains exactly 2*n-1 positions.
func PositionCount(row uint64) (uint64, error) {
	if row == 0 {
		return 0, ErrInvalidRow
	}
	if row > maxUint64/2+1 {
		return 0, ErrIndexOverflow
	}
	return row + (row - 1), nil
}

// Validate checks whether position is a valid one-based position in row.
func Validate(row, position uint64) error {
	count, err := PositionCount(row)
	if err != nil {
		return err
	}
	if position == 0 || position > count {
		return ErrInvalidPosition
	}
	return nil
}

// MirrorPosition returns the one-based mirror position 2*row-position.
// The middle position is its own mirror.
func MirrorPosition(row, position uint64) (uint64, error) {
	if err := Validate(row, position); err != nil {
		return 0, err
	}
	// This form avoids overflowing an intermediate 2*row.
	return row + (row - position), nil
}

// GlobalIndex returns the zero-based index of a slot in row-major order.
// Rows have widths 1, 3, 5, ...; therefore all rows through n contain n*n slots.
func GlobalIndex(row, position uint64) (uint64, error) {
	if err := Validate(row, position); err != nil {
		return 0, err
	}

	previousRows := row - 1
	if previousRows != 0 && previousRows > maxUint64/previousRows {
		return 0, ErrIndexOverflow
	}
	base := previousRows * previousRows
	offset := position - 1
	if base > maxUint64-offset {
		return 0, ErrIndexOverflow
	}
	return base + offset, nil
}

// DecimalIndex returns the zero-based index into the decimal digits of Pi or
// Phi. Row one uses the integer digits Pi=3 and Phi=1 and has no decimal index.
// For row >= 2, row 2 positions 1..3 map to decimal indices 0..2.
func DecimalIndex(row, position uint64) (uint64, error) {
	if row == 1 {
		if err := Validate(row, position); err != nil {
			return 0, err
		}
		return 0, ErrNoDecimalDigit
	}
	index, err := GlobalIndex(row, position)
	if err != nil {
		return 0, err
	}
	return index - 1, nil
}
