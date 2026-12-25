package monetary

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeClaimJournalCycles(t *testing.T) {
	a, v := strings.Repeat("a", 40), strings.Repeat("b", 64)
	id := NativeCheckpointIdentity{"fixture", strings.Repeat("1", 64), strings.Repeat("2", 64), 7}
	initialBank := EVMNativeSnapshot{"100", map[string]string{a: "100"}}
	initial := NativeCheckpointReview{id, id, NativePrecompileSnapshot{initialBank, nil, strings.Repeat("3", 64)}}
	pin, err := NativeCheckpointPin(initial)
	if err != nil {
		t.Fatal(err)
	}
	claim := NativeCustodyClaim{"citizen/" + a, "citizen", v, a, "10"}
	head := pin
	j := NativeInvariantJournal{Initial: initial}
	appendEntry := func(kind string, c NativeCustodyClaim, units, cycle, av, vv string) string {
		t.Helper()
		seq := uint64(len(j.Entries) + 1)
		move := EVMNativeTransfer{From: a, To: v, Amount: units}
		if kind == "fund" {
			var e error
			cycle, e = NativeClaimCycleID(head, seq, c)
			if e != nil {
				t.Fatal(e)
			}
		} else {
			move.From, move.To = move.To, move.From
		}
		entry := NativeInvariantEntry{Sequence: seq, Previous: head, Supply: "100", Transfers: []EVMNativeTransfer{move}, Observed: map[string]string{a: av, v: vv}, Claim: &NativeInvariantClaimChange{kind, c, units, cycle}}
		var e error
		head, e = NativeInvariantEntryPin(entry)
		if e != nil {
			t.Fatal(e)
		}
		j.Entries = append(j.Entries, entry)
		return cycle
	}
	first := appendEntry("fund", claim, "10", "", "90", "10")
	appendEntry("settle", claim, "4", first, "94", "6")
	remaining := claim
	remaining.Units = "6"
	appendEntry("settle", remaining, "6", first, "100", "0")
	second := appendEntry("fund", claim, "10", "", "90", "10")
	if second == first {
		t.Fatal("reopened claim reused occurrence")
	}
	appendEntry("settle", claim, "10", second, "100", "0")
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "claims.json")
	if err := SaveNativeInvariantJournal(path, j, id, pin, head, initialBank, nil); err != nil {
		t.Fatal(err)
	}
	x, err := OpenNativeInvariantJournal(path, id, pin, head)
	if err != nil || x.Reconcile(initialBank, nil) != nil {
		t.Fatal("dynamic archive recovery", err)
	}
	// A stale settlement has the exact same claim and amount but the
	// previous cycle. Even a recomputed journal head cannot admit it.
	bad := j
	bad.Entries = append([]NativeInvariantEntry(nil), j.Entries...)
	last := &bad.Entries[len(bad.Entries)-1]
	change := *last.Claim
	change.Cycle = first
	last.Claim = &change
	badHead, err := NativeInvariantEntryPin(*last)
	if err != nil {
		t.Fatal(err)
	}
	if x, err := ReplayNativeInvariantJournal(bad, id, pin, badHead); err == nil || x != nil {
		t.Fatal("stale occurrence accepted")
	}
	broken := j.Entries[0]
	broken.Transfers = []EVMNativeTransfer{{From: v, To: a, Amount: "10"}}
	if _, err := NativeInvariantEntryPin(broken); err == nil {
		t.Fatal("claim/transfer mismatch")
	}
	if _, err := ReplayNativeInvariantJournal(j, id, pin, badHead); err == nil {
		t.Fatal("wrong independently retained head")
	}
}

func TestNativeInvariantLegacyEntryPin(t *testing.T) {
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	old := struct {
		Sequence uint64
		Previous string
		Supply string
		Transfers []EVMNativeTransfer
		Observed map[string]string
	}{1, strings.Repeat("1", 64), "100", []EVMNativeTransfer{{a, b, "1"}}, map[string]string{a: "99", b: "1"}}
	raw, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(append([]byte("inpinity.native-invariant.entry.v1\x00"), raw...))
	e := NativeInvariantEntry{Sequence: old.Sequence, Previous: old.Previous, Supply: old.Supply, Transfers: old.Transfers, Observed: old.Observed}
	got, err := NativeInvariantEntryPin(e)
	if err != nil || got != hex.EncodeToString(sum[:]) {
		t.Fatal("legacy pin changed", got, err)
	}
}
