package claim

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

func fixture(owner string, index uint64, slots ...Slot) Transaction {
	tx := Transaction{
		Height: 10, Index: index, Time: lock.Year + 1,
		Signer: lock.History{
			Owner: strings.Repeat(owner, 40), Budget: lock.Minimum,
			Events: []lock.Event{{At: 1, Purpose: lock.Citizen, Amount: lock.Minimum}},
		},
	}
	for i, s := range slots {
		tx.Messages = append(tx.Messages, Message{s, uint64(i * 2)})
	}
	return tx
}

func reject(t *testing.T, want error, reserved []Slot, txs ...Transaction) {
	t.Helper()
	got, err := Replay(reserved, txs)
	require.ErrorIs(t, err, want)
	require.Nil(t, got)
}

func TestExclusiveOwnerAndReplay(t *testing.T) {
	s := Slot{2, 1}
	a := fixture("a", 0, s)
	reject(t, ErrOwner, nil, a, fixture("b", 1, s))
	reject(t, ErrRepeat, nil, a, fixture("a", 1, s))
	reject(t, ErrRepeat, nil, fixture("a", 0, s, s))
	reject(t, ErrReserved, []Slot{s}, a)
	reject(t, ErrReserved, []Slot{s, s})
	later := fixture("a", 0, s)
	later.Height++
	later.Time++
	reject(t, ErrRepeat, nil, a, later)
}

func TestGenesisBoundsAndLateFailure(t *testing.T) {
	for _, bad := range []Slot{{0, 1}, {2, 0}, {2, 4}, {1000, 2000}, {1001, 1}, {^uint64(0), 1}} {
		reject(t, ErrSlot, nil, fixture("a", 0, Slot{2, 1}, bad))
		reject(t, ErrSlot, []Slot{bad})
	}
	var expected uint64
	for row := uint64(1); row <= 1000; row++ {
		for pos := uint64(1); pos < 2*row; pos++ {
			expected++
			id, err := (Slot{row, pos}).ID()
			if err != nil || id != expected {
				t.Fatalf("slot (%d,%d) got %d, %v", row, pos, id, err)
			}
		}
	}
	require.Equal(t, uint64(1_000_000), expected)
}

func TestFailedTxAndStableOrder(t *testing.T) {
	first, last := Slot{2, 1}, Slot{1000, 1999}
	failed := fixture("a", 0, first, last)
	failed.Failed = true
	ok := fixture("b", 2, first, last)
	history := []Transaction{failed, ok}
	got, err := Replay(nil, history)
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, Record{first, ok.Signer.Owner, 10, 2, 0}, got[2])
	require.Equal(t, Record{last, ok.Signer.Owner, 10, 2, 2}, got[1_000_000])
	again, err := Replay(nil, history)
	require.NoError(t, err)
	require.Equal(t, got, again)
	reject(t, ErrOrder, nil, ok, failed)
	reject(t, ErrOrder, nil, failed, failed)
	changed := ok
	changed.Time++
	reject(t, ErrOrder, nil, failed, changed)
	ok.Messages[1].Index = 0
	reject(t, ErrOrder, nil, ok)
}

func TestCitizenBoundary(t *testing.T) {
	tx := fixture("a", 0, Slot{2, 1})
	tx.Time--
	reject(t, ErrCitizen, nil, tx)
	tx.Time++
	tx.Signer.Events[0].Purpose = lock.Validator
	reject(t, ErrCitizen, nil, tx)
	tx.Signer.Events[0].Purpose = lock.Citizen
	tx.Signer.Events = append(tx.Signer.Events,
		lock.Event{At: tx.Time, Purpose: lock.Citizen, Amount: 1, Release: true},
		lock.Event{At: tx.Time, Purpose: lock.Citizen, Amount: 1})
	reject(t, ErrCitizen, nil, tx)
}

func TestAxisHasNoClaimPrivilege(t *testing.T) {
	for _, row := range []uint64{2, 500, 1000} {
		for _, pos := range []uint64{row - 1, row, row + 1} {
			slot := Slot{row, pos}
			tx := fixture("a", 0, slot)
			early := tx
			early.Time--
			reject(t, ErrCitizen, nil, early)
			reject(t, ErrReserved, []Slot{slot}, tx)
			reject(t, ErrOwner, nil, tx, fixture("b", 1, slot))
			records, err := Replay(nil, []Transaction{tx})
			require.NoError(t, err)
			require.Len(t, records, 1)
			id := (row-1)*(row-1) + pos
			require.Equal(t, Record{slot, tx.Signer.Owner, 10, 0, 0}, records[id])
		}
	}
}
