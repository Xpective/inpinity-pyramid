package registry

import (
	"fmt"
	"sort"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
)

// ClaimTx identifies a signer but cannot supply a separate balance history.
type ClaimTx struct {
	Height, Index uint64
	Time          int64
	Failed        bool
	Owner         string
	Messages      []claim.Message
}

// Evidence is a synthetic ordered observation, not SDK authentication.
// Lock events at a timestamp precede claims and openings at that timestamp.
type Evidence struct {
	Now          int64
	Locks        map[string]lock.History
	Reserved     []claim.Slot
	Transactions []ClaimTx
	LastArchived map[string]int64
 LastArchivedSlots map[uint64]int64 `json:",omitempty"`
	Unavailable  map[string]bool
}

// at returns a prefix only after checking the entire supplied history.
// A future or unsorted suffix must never hide an earlier withdrawal.
func (e Evidence) at(owner string, at int64) (lock.History, error) {
	h, ok := e.Locks[owner]
	if !ok || h.Owner != owner || at <= 0 || at > e.Now {
		return lock.History{}, fmt.Errorf("invalid lock source or time")
	}
	if _, err := lock.Replay(h, e.Now); err != nil {
		return lock.History{}, err
	}
	n := sort.Search(len(h.Events), func(i int) bool { return h.Events[i].At > at })
	h.Events = h.Events[:n:n]
	return h, nil
}

func (e Evidence) claims() (map[uint64]Claim, error) {
	txs := make([]claim.Transaction, len(e.Transactions))
	times := make(map[uint64]int64)
	for i, tx := range e.Transactions {
		if tx.Time > e.Now {
			return nil, fmt.Errorf("future transaction %d", i)
		}
		txs[i] = claim.Transaction{Height: tx.Height, Index: tx.Index, Time: tx.Time,
			Failed: tx.Failed, Messages: tx.Messages}
		if !tx.Failed && len(tx.Messages) > 0 {
			h, err := e.at(tx.Owner, tx.Time)
			if err != nil {
				return nil, fmt.Errorf("transaction %d: %w", i, err)
			}
			txs[i].Signer = h
		}
		// Replay rejects inconsistent timestamps at the same height.
		times[tx.Height] = tx.Time
	}
	records, err := claim.Replay(e.Reserved, txs)
	if err != nil {
		return nil, err
	}
	claims := make(map[uint64]Claim, len(records))
	for id, record := range records {
		claims[id] = Claim{Owner: record.Owner, At: times[record.Height]}
	}
	return claims, nil
}

// HistoricalContext reconstructs claims and checks eligibility at each
// recorded project opening. Call Check or Migrate to verify the registry.
func HistoricalContext(e Evidence, s Snapshot) (Context, error) {
	claims, err := e.claims()
	if err != nil {
		return Context{}, err
	}
	ctx := Context{Now: e.Now, Claims: claims, LastArchived: e.LastArchived, LastArchivedSlots:e.LastArchivedSlots, Unavailable: e.Unavailable}
	for i, p := range s.Projects {
		h, err := e.at(p.Charter.Creator, p.OpenedAt)
		if err != nil {
			return Context{}, fmt.Errorf("project %d: %w", i, err)
		}
		b, err := lock.Replay(h, p.OpenedAt)
		if err != nil || !b.Eligible {
			return Context{}, fmt.Errorf("project %d: ineligible at opening", i)
		}
	}
	return ctx, nil
}

// OpenFromHistory binds existing projects and all new factory charters to
// replayed ownership. No registry or charter changes survive a failed batch.
func OpenFromHistory(e Evidence, s Snapshot, requests []Request) (Snapshot, error) {
	ctx, err := HistoricalContext(e, s)
	if err != nil {
		return s, err
	}
	return OpenWithLocks(ctx, s, requests, e.Locks)
}
