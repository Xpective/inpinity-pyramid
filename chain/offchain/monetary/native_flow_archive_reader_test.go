package monetary

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"testing"
)

func archiveReaderFixture(t *testing.T, blocks int, cursor uint64) (NativeFlowAnchor, NativeFlowAnchor, map[string][]byte) {
	t.Helper()
	id := NativeCheckpointIdentity{ChainID: "review", GenesisHash: strings.Repeat("a", 64),
		AppHash: strings.Repeat("b", 64), StateHeight: 1}
	first := NativeFlowAnchor{State: id, Cursor: cursor, Head: id.AppHash}
	head := first
	pages := make(map[string][]byte)
	for i := 0; i < blocks; i++ {
		id.StateHeight++
		id.AppHash = fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(id.StateHeight))))
		s := NativeFlowSegment{Start: head, End: id, Cursor: head.Cursor + 1,
			Rows: []NativeFlowRow{{Sequence: head.Cursor + 1, Height: id.StateHeight, From: "ab", To: "cd", Units: "7"}}}
		raw, next, err := s.encode()
		if err != nil { t.Fatal(err) }
		pages[next.Head] = raw
		head = next
	}
	return first, head, pages
}

func TestNativeFlowArchiveReaderLongHistory(t *testing.T) {
	// High absolute cursor, not a claim that ten million rows were executed.
	first, head, pages := archiveReaderFixture(t, 4097, 10000000)
	source := func(_ context.Context, anchor NativeFlowAnchor) (io.ReadCloser, error) {
		raw, ok := pages[anchor.Head]
		if !ok { return nil, fmt.Errorf("missing segment") }
		return io.NopCloser(bytes.NewReader(raw)), nil
	}
	cursor := head
	total, batches := uint64(0), 0
	for {
		out, err := VerifyNativeFlowArchiveBatch(context.Background(), first, cursor, NativeFlowArchiveBatchLimit, source)
		if err != nil { t.Fatal(err) }
		if out.From != cursor || out.Target != first || out.Segments < 1 || out.Segments > NativeFlowArchiveBatchLimit {
			t.Fatalf("invalid progress: %+v", out)
		}
		total += out.Rows
		batches++
		cursor = out.Next
		if out.Complete { break }
	}
	if cursor != first || total != 4097 || batches != 33 || head.Cursor != 10004097 {
		t.Fatalf("invalid long history: rows=%d batches=%d cursor=%d", total, batches, head.Cursor)
	}
}

func TestNativeFlowArchiveReaderFailClosed(t *testing.T) {
	first, head, pages := archiveReaderFixture(t, 3, 10000000)
	for _, fault := range []string{"missing", "corrupt", "oversized", "substitution", "cancel"} {
		ctx, cancel := context.WithCancel(context.Background())
		calls := 0
		source := func(_ context.Context, anchor NativeFlowAnchor) (io.ReadCloser, error) {
			calls++
			raw := pages[anchor.Head]
			if calls == 2 {
				switch fault {
				case "missing": return nil, fmt.Errorf("missing")
				case "corrupt": raw = append(bytes.Clone(raw), ' ')
				case "oversized": raw = make([]byte, nativeFlowSegmentBytes+1)
				case "substitution": raw = pages[head.Head]
				case "cancel": cancel()
				}
			}
			return io.NopCloser(bytes.NewReader(raw)), nil
		}
		out, err := VerifyNativeFlowArchiveBatch(ctx, first, head, 3, source)
		cancel()
		if err == nil || out != (NativeFlowArchiveProgress{}) {
			t.Fatalf("accepted %s: %+v", fault, out)
		}
	}
	source := func(_ context.Context, anchor NativeFlowAnchor) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(pages[anchor.Head])), nil
	}
	wrong := first
	wrong.Head = strings.Repeat("c", 64)
	if out, err := VerifyNativeFlowArchiveBatch(context.Background(), wrong, head, 3, source); err == nil || out != (NativeFlowArchiveProgress{}) {
		t.Fatal("accepted wrong origin")
	}
	if out, err := VerifyNativeFlowArchiveBatch(context.Background(), first, head, NativeFlowArchiveBatchLimit+1, source); err == nil || out != (NativeFlowArchiveProgress{}) {
		t.Fatal("accepted invalid work limit")
	}
}
