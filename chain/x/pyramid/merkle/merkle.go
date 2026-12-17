package merkle

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
)

const (
	slotDomain     = "inpinity.slot.v1"
	paddingDomain  = "inpinity.padding.v1"
	internalDomain = "inpinity.internal.v1"
)

var (
	ErrEmptyTree       = errors.New("Merkle tree must contain at least one real leaf")
	ErrInvalidCount    = errors.New("real leaf count does not match expected count")
	ErrInvalidSlot     = errors.New("invalid pyramid slot")
	ErrInvalidDigit    = errors.New("digit must be between 0 and 9")
	ErrInsufficient    = errors.New("not enough Pi/Phi decimal digits")
	ErrInvalidCapacity = errors.New("Merkle tree capacity overflows uint64")
)

type Hash [32]byte

var paddingHash = sha256.Sum256([]byte(paddingDomain))

// PaddingHash returns the canonical draft padding leaf hash.
func PaddingHash() Hash {
	return paddingHash
}

// SlotLeafHash hashes one pyramid slot using the draft Python encoding:
// domain || uint64(row, big-endian) || uint64(position, big-endian) || Pi || Phi.
func SlotLeafHash(row, position uint64, piDigit, phiDigit byte) (Hash, error) {
	if row == 0 || position == 0 {
		return Hash{}, ErrInvalidSlot
	}

	maxUint64 := ^uint64(0)
	// Reject rows whose width cannot be represented before calculating it.
	// At row == 2^63, row+(row-1) is exactly MaxUint64 and remains valid.
	if row > maxUint64/2+1 {
		return Hash{}, ErrInvalidSlot
	}
	maxPosition := row + (row - 1)
	if position > maxPosition {
		return Hash{}, ErrInvalidSlot
	}

	if piDigit > 9 || phiDigit > 9 {
		return Hash{}, ErrInvalidDigit
	}

	preimage := make([]byte, len(slotDomain)+18)
	copy(preimage, slotDomain)

	offset := len(slotDomain)
	binary.BigEndian.PutUint64(preimage[offset:offset+8], row)
	binary.BigEndian.PutUint64(preimage[offset+8:offset+16], position)
	preimage[offset+16] = piDigit
	preimage[offset+17] = phiDigit

	return sha256.Sum256(preimage), nil
}

func internalHash(left, right Hash) Hash {
	preimage := make([]byte, len(internalDomain)+64)
	copy(preimage, internalDomain)
	copy(preimage[len(internalDomain):], left[:])
	copy(preimage[len(internalDomain)+32:], right[:])
	return sha256.Sum256(preimage)
}

type accumulator struct {
	frontier []Hash
	occupied []bool
	count    uint64
}

func (a *accumulator) append(node Hash) {
	for level := 0; ; level++ {
		if level == len(a.frontier) {
			a.frontier = append(a.frontier, node)
			a.occupied = append(a.occupied, true)
			break
		}

		if !a.occupied[level] {
			a.frontier[level] = node
			a.occupied[level] = true
			break
		}

		node = internalHash(a.frontier[level], node)
		a.occupied[level] = false
	}

	a.count++
}

func treeCapacity(count uint64) (uint64, error) {
	if count == 0 {
		return 0, ErrEmptyTree
	}

	capacity := uint64(1)
	for capacity < count {
		if capacity > ^uint64(0)/2 {
			return 0, ErrInvalidCapacity
		}
		capacity <<= 1
	}

	return capacity, nil
}

func (a *accumulator) root() (Hash, error) {
	if a.count == 0 {
		return Hash{}, ErrEmptyTree
	}

	capacity, err := treeCapacity(a.count)
	if err != nil {
		return Hash{}, err
	}

	for a.count < capacity {
		a.append(paddingHash)
	}

	rootLevel := bits.Len64(capacity) - 1
	if rootLevel >= len(a.frontier) || !a.occupied[rootLevel] {
		return Hash{}, errors.New("internal Merkle accumulator error")
	}

	return a.frontier[rootLevel], nil
}

// MerkleRoot builds a padded binary Merkle tree.
// expectedLeafCount == 0 disables the count check.
func MerkleRoot(leaves []Hash, expectedLeafCount uint64) (Hash, error) {
	if len(leaves) == 0 {
		return Hash{}, ErrEmptyTree
	}

	if expectedLeafCount != 0 && uint64(len(leaves)) != expectedLeafCount {
		return Hash{}, fmt.Errorf(
			"%w: expected %d, received %d",
			ErrInvalidCount, expectedLeafCount, len(leaves),
		)
	}

	var acc accumulator
	for _, leaf := range leaves {
		acc.append(leaf)
	}

	return acc.root()
}

// integerSqrt returns floor(sqrt(n)) without floating-point rounding.
func integerSqrt(n uint64) uint64 {
	if n == 0 {
		return 0
	}

	low, high := uint64(0), uint64(1)<<32
	for low+1 < high {
		mid := low + (high-low)/2
		if mid <= n/mid {
			low = mid
		} else {
			high = mid
		}
	}

	return low
}

// GenesisRoot computes the draft Genesis root in canonical row-major order.
// The first slot is Pi=3/Phi=1. Every later slot consumes the next ASCII
// decimal digit from each artifact, exactly as scripts/genesis_merkle.py does.
func GenesisRoot(piDigits, phiDigits []byte, slotCount uint64) (Hash, error) {
	if slotCount == 0 {
		return Hash{}, ErrEmptyTree
	}

	required := slotCount - 1
	if uint64(len(piDigits)) < required || uint64(len(phiDigits)) < required {
		return Hash{}, ErrInsufficient
	}

	var acc accumulator

	for leafIndex := uint64(0); leafIndex < slotCount; leafIndex++ {
		row := integerSqrt(leafIndex) + 1
		base := (row - 1) * (row - 1)
		position := leafIndex - base + 1

		var piDigit, phiDigit byte

		if leafIndex == 0 {
			piDigit, phiDigit = 3, 1
		} else {
			digitIndex := int(leafIndex - 1)
			piByte := piDigits[digitIndex]
			phiByte := phiDigits[digitIndex]

			if piByte < '0' || piByte > '9' ||
				phiByte < '0' || phiByte > '9' {
				return Hash{}, fmt.Errorf(
					"invalid ASCII decimal digit at index %d",
					digitIndex,
				)
			}

			piDigit = piByte - '0'
			phiDigit = phiByte - '0'
		}

		leaf, err := SlotLeafHash(row, position, piDigit, phiDigit)
		if err != nil {
			return Hash{}, fmt.Errorf(
				"cannot hash Genesis slot (%d,%d): %w",
				row, position, err,
			)
		}

		acc.append(leaf)
	}

	if acc.count != slotCount {
		return Hash{}, ErrInvalidCount
	}

	return acc.root()
}
