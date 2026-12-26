package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// CollectCommittedNativeFlow reads a bounded committed send interval outside
// consensus. The caller authenticates the two anchors and serializes app
// access. Burn receipts and the final balance review remain separate.
func (a *App) CollectCommittedNativeFlow(ctx context.Context, start monetary.NativeFlowAnchor,
	id monetary.NativeCheckpointIdentity) (monetary.NativeFlowSegment, error) {
	return a.collectCommittedNativeFlow(ctx, start, id, nil)
}

// ReviewCommittedNativeFlowPages checks the entire pinned interval in bounded
// pages. It returns a digest only after every row has a verified membership.
// It is not a settlement, custody, burn, or complete bank-write proof.
func (a *App) ReviewCommittedNativeFlowPages(ctx context.Context, start monetary.NativeFlowAnchor,
	id monetary.NativeCheckpointIdentity) (monetary.NativeFlowPageReview, error) {
	var empty monetary.NativeFlowPageReview
	var review monetary.NativeFlowPageReview
	_, err := a.collectCommittedNativeFlow(ctx, start, id, &review)
	if err != nil {
		return empty, err
	}
	return review, nil
}

func (a *App) collectCommittedNativeFlow(ctx context.Context, start monetary.NativeFlowAnchor,
	id monetary.NativeCheckpointIdentity, paged *monetary.NativeFlowPageReview) (monetary.NativeFlowSegment, error) {
	var empty monetary.NativeFlowSegment
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	n := a.nativeRelease
	if n == nil || a.nativeCustody == nil || n.network != id.ChainID || n.genesisPin != id.GenesisHash ||
		start.State.ChainID != id.ChainID || start.State.GenesisHash != id.GenesisHash ||
		id.StateHeight < 2 || start.State.StateHeight != id.StateHeight-1 {
		return empty, fmt.Errorf("bank flow checkpoint scope")
	}
	for _, pin := range []string{start.Head, start.State.AppHash} {
		raw, err := hex.DecodeString(pin)
		if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != pin || bytes.Equal(raw, make([]byte, 32)) {
			return empty, fmt.Errorf("bank flow invalid start anchor")
		}
	}
	current := func() bool {
		commit := a.LastCommitID()
		return commit.Version == id.StateHeight && hex.EncodeToString(commit.Hash) == id.AppHash
	}
	root, err := hex.DecodeString(id.AppHash)
	if err != nil || len(root) != 32 || !current() {
		return empty, fmt.Errorf("bank flow commit mismatch")
	}
	budget := custodyCollectionBudget{remaining: nativeReviewPayloadLimit}
	query := a.nativeProofReader(ctx, id, &budget, current)
	read := func(key []byte) ([]byte, error) {
		proof, err := query(jointMovementStore, key)
		if err != nil {
			return nil, err
		}
		if len(proof.Value) > 2048 {
			return nil, fmt.Errorf("bank flow record size")
		}
		if err := money.VerifyReviewMembership(root, jointMovementStore, key, proof); err != nil {
			return nil, err
		}
		return proof.Value, nil
	}
	raw, err := read([]byte(nativeFlowHead))
	if err != nil {
		return empty, err
	}
	head, err := parseNativeFlowHead(raw)
	end := head.cursor
	if err != nil || end < start.Cursor {
		return empty, fmt.Errorf("bank flow cursor outside retained window")
	}
	readRow := func(seq uint64) (nativeFlowRow, error) {
		var row nativeFlowRow
		raw, err := read(head.key(seq))
		if err != nil {
			return row, err
		}
		if json.Unmarshal(raw, &row) != nil || row.Sequence != seq {
			return nativeFlowRow{}, fmt.Errorf("bank flow row sequence")
		}
		canonical, err := json.Marshal(row)
		if err != nil || !bytes.Equal(canonical, raw) {
			return nativeFlowRow{}, fmt.Errorf("noncanonical bank flow row")
		}
		return row, nil
	}
	out := monetary.NativeFlowSegment{Start: start, End: id, Cursor: end}
	var review monetary.NativeFlowPageReview
	if paged == nil {
		if end-start.Cursor > nativeFlowWindow {
			return empty, fmt.Errorf("bank flow cursor outside retained window")
		}
		for i := start.Cursor; i < end; i++ {
			row, err := readRow(i + 1)
			if err != nil {
				return empty, err
			}
			out.Rows = append(out.Rows, row)
		}
	} else {
		offset := start.Cursor
		review, err = monetary.ReviewNativeFlowPages(start, id, end, func() (monetary.NativeFlowPage, error) {
			page := monetary.NativeFlowPage{Identity: id, Cursor: offset}
			for offset < end && len(page.Rows) < nativeFlowWindow {
				row, err := readRow(offset + 1)
				if err != nil {
					return monetary.NativeFlowPage{}, err
				}
				page.Rows = append(page.Rows, row)
				offset++
			}
			page.Final = offset == end
			return page, nil
		})
		if err != nil {
			return empty, err
		}
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	if !current() {
		return empty, fmt.Errorf("bank flow commit changed")
	}
	if paged != nil {
		*paged = review
		return empty, nil
	}
	return out, nil
}

// ResumeCommittedNativeFlow is a post-commit retry for a pinned, idle App.
// Supply the independently retained previous anchor, verified inventories
// and settlement results. Recollect the latest SDK rows even if the file
// already exists. The caller advances its durable anchor only on success.
func (a *App) ResumeCommittedNativeFlow(ctx context.Context, dir string, start monetary.NativeFlowAnchor,
	id monetary.NativeCheckpointIdentity, before, after money.BlockSettlement,
	old, current map[string]string, burns []monetary.NativeFlowBurn, proofs NativeFlowBurnProofs) (monetary.NativeFlowAnchor, error) {
	var zero monetary.NativeFlowAnchor
	if before.Height != start.State.StateHeight || after.Height != id.StateHeight {
		return zero, fmt.Errorf("bank flow settlement height")
	}
	segment, err := a.CollectCommittedNativeFlow(ctx, start, id)
	if err != nil {
		return zero, err
	}
	if len(burns) != 0 || len(proofs.Passports) != 0 {
		segment.Burns = burns
		if err := verifyFlowBurns(segment, before, after, proofs); err != nil {
			return zero, err
		}
	}
	if err := reconcileNativeFlow(before, after, old, current, start.Cursor, segment.Cursor, segment.Rows, burns...); err != nil {
		return zero, err
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	commit := a.LastCommitID()
	if commit.Version != id.StateHeight || hex.EncodeToString(commit.Hash) != id.AppHash {
		return zero, fmt.Errorf("bank flow commit changed during recovery")
	}
	return monetary.ResumeNativeFlowSegment(dir, segment)
}
