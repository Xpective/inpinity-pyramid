package monetary

import (
	"context"
	"fmt"
	"io"
)

// A per-call work limit, never a lifetime history or transaction cap.
// At most one bounded segment is decoded at a time; a batch can read
// no more than 64 MiB of valid segment payloads (plus a reject byte).
const NativeFlowArchiveBatchLimit = 128

// NativeFlowArchiveSource opens one immutable segment by its expected
// anchor. Transport, public access, rate limiting, deadlines and replication
// are host responsibilities. Implementations must honor context cancellation.
type NativeFlowArchiveSource func(context.Context, NativeFlowAnchor) (io.ReadCloser, error)

// A successful batch proves hash-chain continuity from From back to Next.
// It does not authenticate its initial anchor or prove economic settlement.
// Retain the original trusted anchors and advance only from a prior
// successful Next; never accept an arbitrary peer-supplied resume cursor.
type NativeFlowArchiveProgress struct {
	Target, From, Next NativeFlowAnchor
	Segments int
	Rows uint64
	Complete bool
}

func validFlowArchiveAnchor(a NativeFlowAnchor) bool {
	return a.State.StateHeight >= 1 && len(a.State.ChainID) > 0 && len(a.State.ChainID) <= 50 &&
		validCheckpointHash(a.State.GenesisHash) && validCheckpointHash(a.State.AppHash) &&
		validCheckpointHash(a.Head)
}

func sameFlowArchiveScope(a, b NativeFlowAnchor) bool {
	return a.State.ChainID == b.State.ChainID && a.State.GenesisHash == b.State.GenesisHash
}

// VerifyNativeFlowArchiveBatch verifies backward from an independently
// retained end anchor toward target. Repeat with Next to cover arbitrarily
// long histories; each invocation has a fixed memory and work budget.
// No progress is returned on missing, corrupt, oversized or cancelled reads.
func VerifyNativeFlowArchiveBatch(ctx context.Context, target, from NativeFlowAnchor,
	limit int, open NativeFlowArchiveSource) (NativeFlowArchiveProgress, error) {
	var empty NativeFlowArchiveProgress
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	if open == nil || limit < 1 || limit > NativeFlowArchiveBatchLimit ||
		!validFlowArchiveAnchor(target) || !validFlowArchiveAnchor(from) ||
		!sameFlowArchiveScope(target, from) || from.State.StateHeight <= target.State.StateHeight ||
		from.Cursor < target.Cursor {
		return empty, fmt.Errorf("bank flow archive batch scope")
	}
	out := NativeFlowArchiveProgress{Target: target, From: from, Next: from}
	for out.Segments < limit && out.Next.State.StateHeight > target.State.StateHeight {
		if err := ctx.Err(); err != nil {
			return empty, err
		}
		reader, err := open(ctx, out.Next)
		if err != nil {
			if reader != nil {
				_ = reader.Close()
			}
			return empty, err
		}
		if reader == nil {
			return empty, fmt.Errorf("missing bank flow archive reader")
		}
		raw, readErr := io.ReadAll(io.LimitReader(reader, nativeFlowSegmentBytes+1))
		closeErr := reader.Close()
		if readErr != nil {
			return empty, readErr
		}
		if closeErr != nil {
			return empty, closeErr
		}
		if err := ctx.Err(); err != nil {
			return empty, err
		}
		s, err := VerifyNativeFlowSegmentBytes(raw, out.Next)
		if err != nil {
			return empty, fmt.Errorf("bank flow archive H%d: %w", out.Next.State.StateHeight, err)
		}
		if s.Start.Cursor < target.Cursor {
			return empty, fmt.Errorf("bank flow archive cursor before target")
		}
		out.Rows += uint64(len(s.Rows))
		out.Segments++
		out.Next = s.Start
	}
	if out.Next.State.StateHeight == target.State.StateHeight {
		if out.Next != target {
			return empty, fmt.Errorf("bank flow archive origin mismatch")
		}
		out.Complete = true
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	return out, nil
}
