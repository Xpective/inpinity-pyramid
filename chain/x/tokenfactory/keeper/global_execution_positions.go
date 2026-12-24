package keeper

import "fmt"

// All observed signed registration and lifecycle positions share one
// global execution namespace, not one map per project. Host-only legacy
// receipts remain explicitly unpositioned. This does not prove inclusion.
type globalExecutionPositions struct {
	entries map[string]string
}

func newGlobalExecutionPositions() *globalExecutionPositions {
	return &globalExecutionPositions{entries: map[string]string{}}
}

type executionPoint struct {
	key, value string
	shared     bool
}

// Derive a common set of relative keys for both the full reconciliation
// and a future versioned point index. Receipts must already be validated
// by the caller. The enclosing keeper scopes the keys to its own chain.
// This helper adds no persistent state or authority.
func executionPoints(r Receipt) ([]executionPoint, error) {
	var hash string
	var height, tx, msg uint64
	reg := r.Funding != nil && r.Funding.Registration != nil
	life := r.Lifecycle != nil && r.Lifecycle.Position != nil
	if reg && life {
		return nil, fmt.Errorf("ambiguous global execution position")
	}
	if reg {
		p := r.Funding.Registration
		hash, height, tx, msg = p.TxHash, p.Height, p.TxIndex, p.MsgIndex
	} else if life {
		p := r.Lifecycle.Position
		hash, height, tx, msg = p.TxHash, p.Height, p.TxIndex, p.MsgIndex
	} else {
		return nil, nil
	}
	blockTx := fmt.Sprintf("%d/%d", height, tx)
	return []executionPoint{
		{fmt.Sprintf("message/hash/%s/%d", hash, msg), r.Operation, false},
		{fmt.Sprintf("message/block/%s/%d", blockTx, msg), r.Operation, false},
		{"tx/block/" + blockTx, hash, true},
		{"tx/hash/" + hash, blockTx, true},
	}, nil
}

// Plan writes without modifying the underlying map or KV store. Shared
// transaction bindings may be reused only when the values agree exactly.
// A future persistent caller must perform reads and writes in the same
// SDK CacheContext and only after a fully reconciled index migration.
func planExecutionPointWrites(r Receipt, read func(string) (string, bool)) ([]executionPoint, error) {
	points, err := executionPoints(r)
	if err != nil {
		return nil, err
	}
	pending := make([]executionPoint, 0, len(points))
	for _, p := range points {
		old, exists := read(p.key)
		if !exists {
			pending = append(pending, p)
			continue
		}
		if !p.shared {
			return nil, fmt.Errorf("duplicate global signed message position")
		}
		if old != p.value {
			if p.key == points[2].key {
				return nil, fmt.Errorf("global block transaction hash mismatch")
			}
			return nil, fmt.Errorf("global transaction position mismatch")
		}
	}
	return pending, nil
}

func (g *globalExecutionPositions) observe(r Receipt) error {
	pending, err := planExecutionPointWrites(r, func(key string) (string, bool) {
		value, exists := g.entries[key]
		return value, exists
	})
	if err != nil {
		return err
	}
	for _, p := range pending {
		g.entries[p.key] = p.value
	}
	return nil
}
