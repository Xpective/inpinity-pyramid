package registry

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func historyFixture(t *testing.T) (Evidence, Snapshot, Request, Request) {
	t.Helper()
	ctx, s, a, b := setup(t)
	a.Slot = 2
	at := lock.Year + 1
	e := Evidence{Now: at + creator.Wait, LastArchived: ctx.LastArchived,
		Unavailable: ctx.Unavailable, Locks: map[string]lock.History{}}
	for _, owner := range []string{alice, bob} {
		e.Locks[owner] = lock.History{Owner: owner, Budget: 6000, Events: []lock.Event{
			{At: 1, Purpose: lock.Citizen, Amount: 1000},
			{At: 1, Purpose: lock.Validator, Amount: 5000},
		}}
	}
	e.Transactions = []ClaimTx{
		{Height: 10, Time: at, Owner: alice, Messages: []claim.Message{
			{Slot: claim.Slot{Row: 2, Position: 1}},
			{Slot: claim.Slot{Row: 2, Position: 3}, Index: 2},
		}},
		{Height: 10, Index: 1, Time: at, Owner: bob, Messages: []claim.Message{
			{Slot: claim.Slot{Row: 1000, Position: 1999}},
		}},
	}
	return e, s, a, b
}

func TestHistoryMultipleSlotsOneProject(t *testing.T) {
	e, s, a, b := historyFixture(t)
	second := Request{alice, 4, "second", "100", 6}
	for _, chosen := range []Request{a, second} {
		next, err := OpenFromHistory(e, s, []Request{chosen, b})
		require.NoError(t, err)
		require.Len(t, next.Projects, 2)
		require.Equal(t, chosen.Slot, next.ByDenom[next.ByOwner[alice]])
		require.Equal(t, b.Slot, next.ByDenom[next.ByOwner[bob]])
		require.Equal(t, "0", next.Projects[0].Charter.GrossMinted)
		again, err := OpenFromHistory(e, s, []Request{chosen, b})
		require.NoError(t, err)
		require.Equal(t, next, again)
	}
	for _, status := range []string{"pending", "active", "paused", "disputed"} {
		next, err := OpenFromHistory(e, s, []Request{a})
		require.NoError(t, err)
		next.Projects[0].Status = status
		got, err := OpenFromHistory(e, next, []Request{second})
		require.Error(t, err)
		require.Equal(t, next, got)
		require.Len(t, got.Projects, 1)
	}
}

func TestHistoryBatchRollback(t *testing.T) {
	e, s, a, b := historyFixture(t)
	for _, bad := range []Request{
		{alice, 4, "second", "100", 6}, {bob, 4, "wrong", "100", 6},
		{bob, b.Slot, "beta", "0", 18}, {bob, b.Slot, "inpi", "1", 0},
	} {
		got, err := OpenFromHistory(e, s, []Request{a, bad})
		require.Error(t, err)
		require.Equal(t, s, got)
		require.Empty(t, s.Projects)
		require.Empty(t, s.ByDenom)
		require.Empty(t, s.ByOwner)
	}
}

func TestHistoryClaimProvenance(t *testing.T) {
	for name, change := range map[string]func(*Evidence){
		"failed":   func(e *Evidence) { e.Transactions[0].Failed = true },
		"missing":  func(e *Evidence) { e.Transactions = e.Transactions[1:] },
		"foreign":  func(e *Evidence) { e.Transactions[0].Owner = bob },
		"reserved": func(e *Evidence) { e.Reserved = []claim.Slot{{Row: 2, Position: 1}} },
		"future":   func(e *Evidence) { e.Transactions[1].Time = e.Now + 1 },
		"identity": func(e *Evidence) { e.Locks[alice] = e.Locks[bob] },
		"repeat":   func(e *Evidence) { e.Transactions[0].Messages[1].Slot.Position = 1 },
		"early":    func(e *Evidence) { e.Now-- },
		"late lock": func(e *Evidence) {
			e.Locks[alice].Events[0].At = 2
			e.Locks[alice].Events[1].At = 2
		},
	} {
		t.Run(name, func(t *testing.T) {
			e, s, a, _ := historyFixture(t)
			change(&e)
			got, err := OpenFromHistory(e, s, []Request{a})
			require.Error(t, err)
			require.Equal(t, s, got)
		})
	}
}

func TestHistoryLockAtEachBoundary(t *testing.T) {
	e, s, a, b := historyFixture(t)
	next, err := OpenFromHistory(e, s, []Request{a})
	require.NoError(t, err)
	h := e.Locks[alice]
	withdraw := lock.Event{At: e.Now, Purpose: lock.Citizen, Amount: 1, Release: true}
	h.Events = append(h.Events, withdraw)
	e.Locks[alice] = h
	_, err = OpenFromHistory(e, s, []Request{a})
	require.Error(t, err)
	e.Now++
	_, err = OpenFromHistory(e, next, []Request{b})
	require.ErrorContains(t, err, "ineligible at opening")
	h.Events[2].At = e.Now
	updated, err := OpenFromHistory(e, next, []Request{b})
	require.NoError(t, err)
	require.Len(t, updated.Projects, 2)
	h.Events = append(h.Events, lock.Event{At: e.Now + 1, Purpose: lock.Citizen, Amount: 1})
	e.Locks[alice] = h
	_, err = OpenFromHistory(e, next, []Request{b})
	require.Error(t, err)
}
