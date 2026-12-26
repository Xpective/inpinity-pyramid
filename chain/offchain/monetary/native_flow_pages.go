package monetary

import (
	"fmt"
)

// Local review budgets only. The app additionally enforces its cumulative
// membership-proof byte budget; this bound never changes consensus gas.
const NativeFlowPageReviewLimit = 4096

type NativeFlowPage struct {
	Identity NativeCheckpointIdentity
	Cursor uint64 // absolute cursor immediately before the first row
	Rows []NativeFlowRow
	Final bool
}

// Head commits to the complete ordered page stream and both checkpoints.
// It is NOT a NativeFlowAnchor and must not authorize archive advancement.
// Source membership and economic reconciliation are separate obligations.
type NativeFlowPageReview struct {
	Start NativeFlowAnchor
	End NativeCheckpointIdentity
	Cursor uint64
	Pages int
	Head string
}

// ReviewNativeFlowPages consumes one page at a time. The caller must obtain
// terminal and every row from the same authenticated committed state.
// Reuse the canonical segment encoder for row and scope validation, but
// never persist intermediate page anchors as completed block settlements.
func ReviewNativeFlowPages(start NativeFlowAnchor, end NativeCheckpointIdentity, terminal uint64,
	next func() (NativeFlowPage, error)) (NativeFlowPageReview, error) {
	var empty NativeFlowPageReview
	if next == nil || terminal < start.Cursor || terminal-start.Cursor > NativeFlowPageReviewLimit {
		return empty, fmt.Errorf("bank flow page review bound")
	}
	if _, _, err := (NativeFlowSegment{Start: start, End: end, Cursor: start.Cursor}).encode(); err != nil {
		return empty, err
	}
	cursor, head := start.Cursor, start.Head
	pages := 0
	for {
		page, err := next()
		if err != nil {
			return empty, err
		}
		want := terminal - cursor
		if want > NativeFlowWindow {
			want = NativeFlowWindow
		}
		if page.Identity != end || page.Cursor != cursor || uint64(len(page.Rows)) != want ||
			page.Final != (cursor+want == terminal) {
			return empty, fmt.Errorf("bank flow page continuity")
		}
		s := NativeFlowSegment{
			Start: NativeFlowAnchor{State: start.State, Cursor: cursor, Head: head},
			End: end, Cursor: cursor + want, Rows: page.Rows,
		}
		// Domain-separate page digests from finished archive segment pins.
		raw, _, err := s.encode()
		if err != nil {
			return empty, err
		}
		head = flowSegmentPin(append([]byte("inpinity.native.bank-flow.page\x00"), raw...))
		cursor += want
		pages++
		if page.Final {
			return NativeFlowPageReview{Start: start, End: end, Cursor: cursor, Pages: pages, Head: head}, nil
		}
	}
}
