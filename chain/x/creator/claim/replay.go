// Package claim audits synthetic committed claim histories. It does not
// authorize transactions, charge fees, or modify Pyramid or SDK state.
package claim

import (
	"errors"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

var (
	ErrSlot     = errors.New("outside Genesis")
	ErrReserved = errors.New("reserved slot")
	ErrOwner    = errors.New("different owner")
	ErrRepeat   = errors.New("repeated claim")
	ErrOrder    = errors.New("invalid execution order")
	ErrCitizen  = errors.New("invalid or ineligible citizen")
)

type Slot struct {
	Row, Position uint64
}

func (s Slot) ID() (uint64, error) {
	if s.Row > 1000 {
		return 0, ErrSlot
	}
	index, err := geometry.GlobalIndex(s.Row, s.Position)
	if err != nil {
		return 0, ErrSlot
	}
	return index + 1, nil
}

type Message struct {
	Slot
	Index uint64
}

// Transaction represents one included transaction, with one fixture signer.
// Indices are absolute and zero-based, so unrelated messages may leave gaps.
type Transaction struct {
	Height, Index uint64
	Time          int64
	Failed        bool
	Signer        lock.History
	Messages      []Message
}

type Record struct {
	Slot
	Owner                  string
	Height, Tx, MessageIdx uint64
}

// Replay validates a whole ordered fixture. A failed transaction contributes
// no claims. An inconsistent success invalidates the entire returned view.
// Signer histories and execution results are trusted fixture inputs.
func Replay(reserved []Slot, history []Transaction) (map[uint64]Record, error) {
	blocked := make(map[uint64]bool)
	for _, slot := range reserved {
		id, err := slot.ID()
		if err != nil {
			return nil, err
		}
		if blocked[id] {
			return nil, ErrReserved
		}
		blocked[id] = true
	}

	records := make(map[uint64]Record)
	var prior Transaction
	for i, tx := range history {
		same := prior.Height == tx.Height
		if tx.Height == 0 || tx.Time <= 0 || tx.Height < prior.Height ||
			tx.Time < prior.Time || (same && (tx.Index <= prior.Index || tx.Time != prior.Time)) {
			return nil, fmt.Errorf("transaction %d: %w", i, ErrOrder)
		}
		prior = tx
		if tx.Failed || len(tx.Messages) == 0 {
			continue
		}
		balance, err := lock.Replay(tx.Signer, tx.Time)
		if err != nil || !balance.Eligible {
			return nil, fmt.Errorf("transaction %d: %w", i, ErrCitizen)
		}
		for j, msg := range tx.Messages {
			if j > 0 && msg.Index <= tx.Messages[j-1].Index {
				return nil, fmt.Errorf("transaction %d message %d: %w", i, j, ErrOrder)
			}
			id, err := msg.ID()
			if err != nil {
				return nil, fmt.Errorf("transaction %d message %d: %w", i, j, err)
			}
			if blocked[id] {
				return nil, fmt.Errorf("slot %d: %w", id, ErrReserved)
			}
			if old, exists := records[id]; exists {
				if old.Owner != tx.Signer.Owner {
					return nil, fmt.Errorf("slot %d: %w", id, ErrOwner)
				}
				return nil, fmt.Errorf("slot %d: %w", id, ErrRepeat)
			}
			records[id] = Record{msg.Slot, tx.Signer.Owner, tx.Height, tx.Index, msg.Index}
		}
	}
	return records, nil
}
