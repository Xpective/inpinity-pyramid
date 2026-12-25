package replay

import (
	"bytes"
	"errors"
	"fmt"
)

// ReviewStoredRoster rebuilds the expected sparse tree from the separately
// authenticated complete roster, compares every node, and checks
// the exact keyspace using a visitor. This is a bounded recovery diagnostic,
// never a consensus hook. No repair or write occurs on a mismatch.
const RecoveryRecordLimit = 4096

type RecoveryReport struct {
	Records, Nodes int
	Root           Hash
}

type VisitKV func(func([]byte, []byte) error) error

func ReviewStoredRoster(s KV, expected Hash, roster []Record, visit VisitKV) (RecoveryReport, error) {
	var zero RecoveryReport
	if s == nil || expected == (Hash{}) || len(roster) > RecoveryRecordLimit || visit == nil {
		return zero, errors.New("recovery scope")
	}
	if s.Get(activeKey) != nil {
		return zero, errors.New("unfinished economic transaction")
	}
	root, err := StoreRoot(s)
	if err != nil || root != expected {
		return zero, errors.New("recovery root mismatch")
	}
	tree := New()
	for _, r := range roster {
		if err = tree.Add(r); err != nil {
			return zero, err
		}
	}
	if tree.Root != expected {
		return zero, errors.New("recovery roster mismatch")
	}
	delete(tree.nodes, nodeKey{Depth: 0}) // root lives at rootKey, not in the node namespace.
	// The prefix is dedicated to this review tree; reject missing, orphaned,
	// malformed and noncanonical node keys, including hidden extra leaves.
	seen := 0
	nodePrefix := []byte("economic-replay/prototype/v1/node/")
	err = visit(func(k, v []byte) error {
		if !bytes.HasPrefix(k, nodePrefix) {
			return nil
		}
		if len(k) != len(nodePrefix)+34 || len(v) != 32 {
			return errors.New("recovery node format")
		}
		d := int(k[len(nodePrefix)])*256 + int(k[len(nodePrefix)+1])
		if d < 1 || d > 256 {
			return errors.New("recovery node depth")
		}
		var p Hash
		copy(p[:], k[len(nodePrefix)+2:])
		if prefix(p, d) != p {
			return errors.New("recovery node prefix")
		}
		want, ok := tree.nodes[nodeKey{uint16(d), p}]
		if !ok || !bytes.Equal(want[:], v) {
			return errors.New("recovery unexpected or altered node")
		}
		// Removing checked keys also rejects a duplicate visitor result.
		delete(tree.nodes, nodeKey{uint16(d), p})
		seen++
		if seen > RecoveryRecordLimit*256 {
			return errors.New("recovery node limit")
		}
		return nil
	})
	if err != nil {
		return zero, err
	}
	if len(tree.nodes) != 0 {
		return zero, fmt.Errorf("recovery missing %d nodes", len(tree.nodes))
	}
	return RecoveryReport{Records: len(roster), Nodes: seen, Root: expected}, nil
}
