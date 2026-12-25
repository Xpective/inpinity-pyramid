package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Bridge the existing compact SDK rows, already checked against committed
// membership and owning-module histories, into the existing diagnostic
// journal. This restricted fixture starts before its first Citizen lock,
// has no unrelated bank movement within the window, and is fee-free.
// It is not a consensus write gateway or proof of arbitrary write coverage.
func verifyClaimSendReplay(t *testing.T, before monetary.NativeCheckpointReview, beforePin string,
	final monetary.NativeCheckpointReview, finalPin string, rows []sendReviewRow, raw []byte, now int64, claim monetary.NativeCustodyClaim) {
	t.Helper()
	require.NoError(t, monetary.VerifyNativeCheckpoint(before, before.BankIdentity, beforePin))
	require.NoError(t, monetary.VerifyNativeCheckpoint(final, final.BankIdentity, finalPin))
	require.Empty(t, before.State.Claims)
	require.Equal(t, before.BankIdentity.ChainID, final.BankIdentity.ChainID)
	require.Equal(t, before.BankIdentity.GenesisHash, final.BankIdentity.GenesisHash)
	h, _, err := lock.NativeHistory(claim.Owner, raw, now)
	require.NoError(t, err)
	require.Len(t, h.Events, 3)
	j := monetary.NativeInvariantJournal{Initial:before}
	head, cycle := beforePin, ""
	for _, row := range rows {
		if row.Height <= before.BankIdentity.StateHeight {
			require.Equal(t, "creator", row.Purpose)
			continue
		}
		require.LessOrEqual(t, row.Height, final.BankIdentity.StateHeight)
		require.Equal(t, "citizen", row.Purpose)
		i := len(j.Entries)
		require.Less(t, i, len(h.Events))
		require.Equal(t, h.Events[i].At, row.Unix)
		sequence := uint64(i+1)
		kind := "settle"
		if !h.Events[i].Release {
			kind = "fund"
			cycle, err = monetary.NativeClaimCycleID(head, sequence, claim)
			require.NoError(t, err)
		}
		entry := monetary.NativeInvariantEntry{Sequence:sequence, Previous:head, Supply:row.Supply,
			Transfers:[]monetary.EVMNativeTransfer{row.Move},
			Observed:map[string]string{row.Move.From:row.AfterFrom, row.Move.To:row.AfterTo},
			Claim:&monetary.NativeInvariantClaimChange{Kind:kind, Claim:claim, Units:row.Move.Amount, Cycle:cycle}}
		head, err = monetary.NativeInvariantEntryPin(entry)
		require.NoError(t, err)
		j.Entries = append(j.Entries, entry)
	}
	require.Len(t, j.Entries, len(h.Events))
	require.NotEqual(t, j.Entries[0].Claim.Cycle, j.Entries[2].Claim.Cycle)
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir,0700))
	path := filepath.Join(dir,"principal-sends.json")
	require.NoError(t, monetary.SaveNativeInvariantJournal(path,j,before.BankIdentity,beforePin,head,final.State.Bank,final.State.Claims))
	x, err := monetary.OpenNativeInvariantJournal(path,before.BankIdentity,beforePin,head)
	require.NoError(t, err)
	require.NoError(t, x.Reconcile(final.State.Bank,final.State.Claims))
	require.Error(t, x.Reconcile(final.State.Bank,nil))
	// Replaying only the lock and refund cannot reproduce the actual
	// relocked endpoint even if the shorter head is independently supplied.
	short := j
	short.Entries = j.Entries[:2]
	shortHead, err := monetary.NativeInvariantEntryPin(short.Entries[1])
	require.NoError(t, err)
	y, err := monetary.ReplayNativeInvariantJournal(short,before.BankIdentity,beforePin,shortHead)
	require.NoError(t, err)
	require.Error(t, y.Reconcile(final.State.Bank,final.State.Claims))
	t.Log("Compact SDK principal movements replayed into the dynamic claim journal with independently pinned endpoint")
}
