package monetary

import "fmt"

// NativeSegmentAnchor is retained outside the archive. Each segment
// covers one committed height transition with fixed claims. The upstream
// observer must authenticate both state pins and retain the expected head.
type NativeSegmentAnchor struct {
	Path string
	Start, End NativeCheckpointIdentity
	StartPin, Head, EndPin string
}

// RecoverNativeInvariantSegments checks each immutable segment against
// the previous endpoint and a separately observed full ending inventory.
// Never return a partially replayed index. Equal net balances cannot
// establish that no unreported intermediate movements occurred.
func RecoverNativeInvariantSegments(anchors []NativeSegmentAnchor, ends []NativeCheckpointReview, expectedStartPin, expectedEndPin string) (*NativeCustodyReviewIndex, error) {
	if len(anchors) == 0 || len(anchors) > 16 || len(anchors) != len(ends) {
		return nil, fmt.Errorf("invariant segment count")
	}
	if anchors[0].StartPin != expectedStartPin || anchors[len(anchors)-1].EndPin != expectedEndPin {
		return nil, fmt.Errorf("invariant segment range")
	}
	var index *NativeCustodyReviewIndex
	for i, a := range anchors {
		if a.Start.ChainID != a.End.ChainID || a.Start.GenesisHash != a.End.GenesisHash ||
			a.End.StateHeight < 2 || a.Start.StateHeight != a.End.StateHeight-1 ||
			a.Start.AppHash == a.End.AppHash {
			return nil, fmt.Errorf("invariant segment %d: checkpoint continuity", i)
		}
		if i > 0 && (anchors[i-1].End != a.Start || anchors[i-1].EndPin != a.StartPin) {
			return nil, fmt.Errorf("invariant segment %d: broken rotation", i)
		}
		end := ends[i]
		if err := VerifyNativeCheckpoint(end, a.End, a.EndPin); err != nil {
			return nil, fmt.Errorf("invariant segment %d: ending checkpoint: %w", i, err)
		}
		next, err := OpenNativeInvariantJournal(a.Path, a.Start, a.StartPin, a.Head)
		if err != nil {
			return nil, fmt.Errorf("invariant segment %d: replay: %w", i, err)
		}
		if err = next.Reconcile(end.State.Bank, end.State.Claims); err != nil {
			return nil, fmt.Errorf("invariant segment %d: reconciliation: %w", i, err)
		}
		index = next
	}
	return index, nil
}
