package types

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)

const ProductionSlotRoot = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"

// SlotSnapshot is a read-only copy of one committed state, not new consensus
// state. Exact canonical digit lengths exclude the unused trailing artifact byte.
type SlotSnapshot struct {
	Rows, Count uint64
	Root        merkle.Hash
	Pi, Phi     []byte
}

// SlotDescriptor is comparable and binds the entire canonical digit prefix.
// The hashes are derived locally, not independent trust anchors.
type SlotDescriptor struct {
	Rows, Count uint64
	Root, PiSHA256, PhiSHA256 [32]byte
}

func (s SlotSnapshot) Descriptor() (SlotDescriptor, error) {
	if _, err := geometry.WithinGenesis(0, s.Rows, s.Count); err != nil ||
		s.Count > merkle.MaxProofSlots || uint64(len(s.Pi)) != s.Count-1 ||
		uint64(len(s.Phi)) != s.Count-1 {
		return SlotDescriptor{}, errors.New("invalid or unsupported canonical slot profile")
	}
	if s.Count == merkle.MaxProofSlots && hex.EncodeToString(s.Root[:]) != ProductionSlotRoot {
		return SlotDescriptor{}, errors.New("production Genesis root differs from pinned profile")
	}
	return SlotDescriptor{Rows: s.Rows, Count: s.Count, Root: s.Root,
		PiSHA256: sha256.Sum256(s.Pi), PhiSHA256: sha256.Sum256(s.Phi)}, nil
}
