package monetary

import (
	"fmt"
	"strings"
	"testing"
)

func TestNativeFlowPageReviewBoundaries(t *testing.T) {
	id := NativeCheckpointIdentity{ChainID: "review", GenesisHash: strings.Repeat("a", 64),
		AppHash: strings.Repeat("b", 64), StateHeight: 10}
	start := NativeFlowAnchor{State: id, Cursor: 256, Head: id.AppHash}
	end := id
	end.StateHeight++
	end.AppHash = strings.Repeat("c", 64)
	run := func(n uint64, fault string) (NativeFlowPageReview, error) {
		offset, calls := start.Cursor, 0
		return ReviewNativeFlowPages(start, end, start.Cursor+n, func() (NativeFlowPage, error) {
			calls++
			p := NativeFlowPage{Identity: end, Cursor: offset}
			for offset < start.Cursor+n && len(p.Rows) < NativeFlowWindow {
				offset++
				p.Rows = append(p.Rows, NativeFlowRow{Sequence: offset, Height: end.StateHeight,
					From: "ab", To: "cd", Units: "7"})
			}
			p.Final = offset == start.Cursor+n
			if calls == 2 {
				switch fault {
				case "missing": return NativeFlowPage{}, fmt.Errorf("missing page")
				case "duplicate": p.Cursor -= NativeFlowWindow
				case "root": p.Identity.AppHash = start.State.AppHash
				case "sequence": p.Rows[0].Sequence--
				case "final": p.Final = false
				case "amount": p.Rows[0].Units = "07"
				}
			}
			return p, nil
		})
	}
	for _, n := range []uint64{0, 1, 255, 256, 257, 1024, NativeFlowPageReviewLimit} {
		got, err := run(n, "")
		if err != nil { t.Fatalf("rows %d: %v", n, err) }
		want := int((n+NativeFlowWindow-1)/NativeFlowWindow)
		if want == 0 { want = 1 }
		if got.Cursor != start.Cursor+n || got.Pages != want || got.Head == start.Head {
			t.Fatalf("incorrect review: %+v", got)
		}
		again, err := run(n, "")
		if err != nil || again != got { t.Fatalf("nondeterministic review: %v", err) }
	}
	for _, fault := range []string{"missing", "duplicate", "root", "sequence", "final", "amount"} {
		got, err := run(257, fault)
		if err == nil || got != (NativeFlowPageReview{}) { t.Fatalf("accepted %s: %+v", fault, got) }
	}
	if got, err := run(NativeFlowPageReviewLimit+1, ""); err == nil || got != (NativeFlowPageReview{}) {
		t.Fatal("accepted oversized review")
	}
}
