package merkle

import (
	"fmt"
	"math/bits"
)

// Draft proofs are an offline candidate, not an activated query or consensus rule.
const (
	DraftProofVersion    = 1
	DraftEncodingVersion = 1
	MaxProofSlots        = 1_000_000
	MaxProofBatch        = 64
)

type Coordinate struct {
	Row      uint64
	Position uint64
}

// GenesisProof carries a bottom-up sibling path. Its root, count and versions
// must be checked against trusted external expectations, not accepted on faith.
type GenesisProof struct {
	ProofVersion    uint32
	EncodingVersion uint32
	SlotCount       uint64
	Root            Hash
	Coordinate      Coordinate
	Pi              byte
	Phi             byte
	Siblings        []Hash
}

// GenesisProofTree is immutable after construction. A single bounded offline
// build can serve many independent proofs without hashing the tree again.
// The heap uses about 64 MiB for the million-slot profile, plus digit copies.
type GenesisProofTree struct {
	count    uint64
	capacity uint64
	nodes    []Hash
	pi       []byte
	phi      []byte
}

func proofIndex(count uint64, c Coordinate) (uint64, error) {
	if count == 0 || count > MaxProofSlots {
		return 0, ErrInvalidCount
	}
	if c.Row == 0 || c.Row > integerSqrt(count-1)+1 ||
		c.Position == 0 || c.Position > 2*c.Row-1 {
		return 0, ErrInvalidSlot
	}
	index := (c.Row-1)*(c.Row-1) + c.Position - 1
	if index >= count {
		return 0, ErrInvalidSlot
	}
	return index, nil
}

func proofDigits(pi, phi []byte, index uint64) (byte, byte, error) {
	if index == 0 {
		return 3, 1, nil
	}
	p, f := pi[index-1], phi[index-1]
	if p < '0' || p > '9' || f < '0' || f > '9' {
		return 0, 0, ErrInvalidDigit
	}
	return p - '0', f - '0', nil
}

// BuildGenesisProofTree recomputes the existing draft commitment and refuses
// to return a tree unless it equals the independently supplied expected root.
// Only the digit prefix committed by slotCount participates in this tree.
func BuildGenesisProofTree(pi, phi []byte, slotCount uint64, expectedRoot Hash) (*GenesisProofTree, error) {
	if slotCount == 0 || slotCount > MaxProofSlots {
		return nil, ErrInvalidCount
	}
	if uint64(len(pi)) < slotCount-1 || uint64(len(phi)) < slotCount-1 {
		return nil, ErrInsufficient
	}
	capacity, err := treeCapacity(slotCount)
	if err != nil {
		return nil, err
	}
	t := &GenesisProofTree{
		count: slotCount, capacity: capacity,
		nodes: make([]Hash, 2*capacity),
		pi:    append([]byte(nil), pi[:slotCount-1]...),
		phi:   append([]byte(nil), phi[:slotCount-1]...),
	}
	for i := uint64(0); i < capacity; i++ {
		if i >= slotCount {
			t.nodes[capacity+i] = paddingHash
			continue
		}
		row := integerSqrt(i) + 1
		position := i - (row-1)*(row-1) + 1
		p, f, err := proofDigits(t.pi, t.phi, i)
		if err != nil {
			return nil, fmt.Errorf("slot %d: %w", i, err)
		}
		leaf, err := SlotLeafHash(row, position, p, f)
		if err != nil {
			return nil, err
		}
		t.nodes[capacity+i] = leaf
	}
	for i := capacity - 1; i > 0; i-- {
		t.nodes[i] = internalHash(t.nodes[2*i], t.nodes[2*i+1])
	}
	if t.nodes[1] != expectedRoot {
		return nil, fmt.Errorf("draft Genesis root mismatch")
	}
	return t, nil
}

// Proof returns an independent copy of the requested real slot's path.
func (t *GenesisProofTree) Proof(c Coordinate) (GenesisProof, error) {
	if t == nil || t.capacity == 0 {
		return GenesisProof{}, ErrEmptyTree
	}
	index, err := proofIndex(t.count, c)
	if err != nil {
		return GenesisProof{}, err
	}
	p, f, err := proofDigits(t.pi, t.phi, index)
	if err != nil {
		return GenesisProof{}, err
	}
	proof := GenesisProof{
		ProofVersion: DraftProofVersion, EncodingVersion: DraftEncodingVersion,
		SlotCount: t.count, Root: t.nodes[1], Coordinate: c, Pi: p, Phi: f,
		Siblings: make([]Hash, 0, bits.Len64(t.capacity)-1),
	}
	for node := t.capacity + index; node > 1; node >>= 1 {
		proof.Siblings = append(proof.Siblings, t.nodes[node^1])
	}
	return proof, nil
}

// ProofBatch returns up to 64 independent paths in request order. The batch
// is all-or-nothing and rejects duplicate coordinates. This is not a compressed
// multiproof format and does not expose a network endpoint.
func (t *GenesisProofTree) ProofBatch(coordinates []Coordinate) ([]GenesisProof, error) {
	if len(coordinates) == 0 || len(coordinates) > MaxProofBatch {
		return nil, fmt.Errorf("invalid proof batch size")
	}
	seen := make(map[Coordinate]bool, len(coordinates))
	result := make([]GenesisProof, 0, len(coordinates))
	for _, c := range coordinates {
		if seen[c] {
			return nil, fmt.Errorf("duplicate proof coordinate")
		}
		seen[c] = true
		p, err := t.Proof(c)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

// VerifyGenesisProof verifies membership against a trusted root and count.
// It does not authenticate a chain, prove current ownership or validate AppHash.
func VerifyGenesisProof(p GenesisProof, expectedRoot Hash, expectedCount uint64) error {
	if p.ProofVersion != DraftProofVersion || p.EncodingVersion != DraftEncodingVersion {
		return fmt.Errorf("unsupported draft proof version")
	}
	if p.Root != expectedRoot || p.SlotCount != expectedCount {
		return fmt.Errorf("unexpected draft commitment descriptor")
	}
	index, err := proofIndex(expectedCount, p.Coordinate)
	if err != nil {
		return err
	}
	capacity, err := treeCapacity(expectedCount)
	if err != nil {
		return err
	}
	if len(p.Siblings) != bits.Len64(capacity)-1 {
		return fmt.Errorf("invalid proof depth")
	}
	if index == 0 && (p.Pi != 3 || p.Phi != 1) {
		return ErrInvalidDigit
	}
	leaf, err := SlotLeafHash(p.Coordinate.Row, p.Coordinate.Position, p.Pi, p.Phi)
	if err != nil {
		return err
	}
	for _, sibling := range p.Siblings {
		if index&1 == 0 {
			leaf = internalHash(leaf, sibling)
		} else {
			leaf = internalHash(sibling, leaf)
		}
		index >>= 1
	}
	if leaf != expectedRoot {
		return fmt.Errorf("draft proof root mismatch")
	}
	return nil
}
