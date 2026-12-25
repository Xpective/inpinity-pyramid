package monetary

import "fmt"

// NativeSegmentAnchor is retained outside the archive. Each segment
// covers one committed height transition. The upstream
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
	index, _, err := recoverNativeInvariantSegments(anchors, ends, expectedStartPin, expectedEndPin, nil, false)
	return index, err
}

// RecoverNativeInvariantSegmentsWithCycles is the strict dynamic rotation
// path. The independently authenticated opening seed is retained across
// every adjacent segment; a new local checkpoint must not replace an
// outstanding occurrence. Empty segments retain the same active cycles.
// No partial index or cycle roster escapes a failed recovery.
func RecoverNativeInvariantSegmentsWithCycles(anchors []NativeSegmentAnchor, ends []NativeCheckpointReview, expectedStartPin, expectedEndPin string, seed map[string]string) (*NativeCustodyReviewIndex, map[string]string, error) {
	return recoverNativeInvariantSegments(anchors, ends, expectedStartPin, expectedEndPin, seed, true)
}

func recoverNativeInvariantSegments(anchors []NativeSegmentAnchor, ends []NativeCheckpointReview, expectedStartPin, expectedEndPin string, seed map[string]string, carry bool) (*NativeCustodyReviewIndex, map[string]string, error) {
	if len(anchors) == 0 || len(anchors) > 16 || len(anchors) != len(ends) {
		return nil, nil, fmt.Errorf("invariant segment count")
	}
	if anchors[0].StartPin != expectedStartPin || anchors[len(anchors)-1].EndPin != expectedEndPin {
		return nil, nil, fmt.Errorf("invariant segment range")
	}
	var index *NativeCustodyReviewIndex
	cycles := seed
	supplySources := map[string]bool{}
	for i, a := range anchors {
		if a.Start.ChainID != a.End.ChainID || a.Start.GenesisHash != a.End.GenesisHash ||
			a.End.StateHeight < 2 || a.Start.StateHeight != a.End.StateHeight-1 ||
			a.Start.AppHash == a.End.AppHash {
			return nil, nil, fmt.Errorf("invariant segment %d: checkpoint continuity", i)
		}
		if i > 0 && (anchors[i-1].End != a.Start || anchors[i-1].EndPin != a.StartPin) {
			return nil, nil, fmt.Errorf("invariant segment %d: broken rotation", i)
		}
		end := ends[i]
		if err := VerifyNativeCheckpoint(end, a.End, a.EndPin); err != nil {
			return nil, nil, fmt.Errorf("invariant segment %d: ending checkpoint: %w", i, err)
		}
		journal, err := readNativeInvariantJournal(a.Path)
		if err != nil {
			return nil, nil, fmt.Errorf("invariant segment %d: archive: %w", i, err)
		}
		for _, entry := range journal.Entries {
			if entry.SupplyChange != nil {
				p := entry.SupplyChange.SourcePin
				if supplySources[p] {return nil,nil,fmt.Errorf("repeated supply evidence across segments")}
				supplySources[p]=true
			}
		}
		if !carry {
			for _, entry := range journal.Entries {
				if entry.Claim != nil {
					return nil, nil, fmt.Errorf("dynamic segment requires explicit claim cycles")
				}
			}
		}
		next, active, err := replayNativeInvariantJournal(*journal, a.Start, a.StartPin, a.Head, cycles, carry)
		if err != nil {
			return nil, nil, fmt.Errorf("invariant segment %d: replay: %w", i, err)
		}
		if err = next.Reconcile(end.State.Bank, end.State.Claims); err != nil {
			return nil, nil, fmt.Errorf("invariant segment %d: reconciliation: %w", i, err)
		}
		index = next
		if carry {
			cycles = active
		}
	}
	if !carry {
		cycles = nil
	}
	return index, cycles, nil
}
