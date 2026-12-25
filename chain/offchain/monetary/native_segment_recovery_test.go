package monetary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustodySegmentRotation(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	point := func(h int64, root, av, bv string) NativeCheckpointReview {
		id := NativeCheckpointIdentity{"fixture", strings.Repeat("1", 64), strings.Repeat(root, 64), h}
		bank := EVMNativeSnapshot{"100", map[string]string{a: av, b: bv}}
		return NativeCheckpointReview{id, id, NativePrecompileSnapshot{bank, nil, strings.Repeat("c", 64)}}
	}
	pin := func(p NativeCheckpointReview) string {
		v, err := NativeCheckpointPin(p)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	write := func(name string, start, end NativeCheckpointReview) NativeSegmentAnchor {
		path := filepath.Join(dir, name)
		prev := pin(start)
		e := NativeInvariantEntry{1, prev, "100", []EVMNativeTransfer{{a, b, "1"}}, end.State.Bank.Balances, nil, nil}
		head, err := NativeInvariantEntryPin(e)
		if err != nil {
			t.Fatal(err)
		}
		j := NativeInvariantJournal{start, []NativeInvariantEntry{e}}
		if err = SaveNativeInvariantJournal(path, j, start.BankIdentity, prev, head, end.State.Bank, nil); err != nil {
			t.Fatal(err)
		}
		return NativeSegmentAnchor{path, start.BankIdentity, end.BankIdentity, prev, head, pin(end)}
	}
	first := point(89, "2", "80", "20")
	middle := point(90, "3", "79", "21")
	last := point(91, "4", "78", "22")
	x, y := write("first", first, middle), write("second", middle, last)
	anchors := []NativeSegmentAnchor{x, y}
	ends := []NativeCheckpointReview{middle, last}
	index, err := RecoverNativeInvariantSegments(anchors, ends, pin(first), pin(last))
	if err != nil || index.Reconcile(last.State.Bank, nil) != nil {
		t.Fatal("restart failed", err)
	}
	reject := func(pair []NativeSegmentAnchor, checkpoints []NativeCheckpointReview) {
		t.Helper()
		if partial, err := RecoverNativeInvariantSegments(pair, checkpoints, pin(first), pin(checkpoints[len(checkpoints)-1])); err == nil || partial != nil {
			t.Fatal("invalid recovery exposed an index")
		}
	}
	if partial, err := RecoverNativeInvariantSegments(anchors[:1], ends[:1], pin(first), pin(last)); err == nil || partial != nil {
		t.Fatal("truncated range")
	}
	reject(anchors, ends[:1])
	reject([]NativeSegmentAnchor{x, x}, []NativeCheckpointReview{middle, middle})
	reject([]NativeSegmentAnchor{y, x}, []NativeCheckpointReview{last, middle})
	bad := y
	bad.Head = x.Head
	reject([]NativeSegmentAnchor{x, bad}, ends)
	// Even an independently pinned, fully balanced endpoint must match replay.
	drift := point(91, "5", "77", "23")
	bad = y
	bad.End, bad.EndPin = drift.BankIdentity, pin(drift)
	reject([]NativeSegmentAnchor{x, bad}, []NativeCheckpointReview{middle, drift})
}
