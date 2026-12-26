package monetary

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeFlowHistoryIntegrity(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	id := NativeCheckpointIdentity{ChainID: "review", GenesisHash: strings.Repeat("a", 64),
		StateHeight: 10, AppHash: strings.Repeat("b", 64)}
	first := NativeFlowAnchor{State: id, Head: id.AppHash, Cursor: 256}
	head := first
	for _, digit := range []string{"c", "d", "e"} {
		id.StateHeight++
		id.AppHash = strings.Repeat(digit, 64)
		seq := head.Cursor+1
		row := NativeFlowRow{Sequence: seq, Height: id.StateHeight, From: strings.Repeat("1", 40),
			To: strings.Repeat("2", 40), Units: "7"}
		s := NativeFlowSegment{Start: head, End: id, Cursor: seq, Rows: []NativeFlowRow{row}}
		next, err := SaveNativeFlowSegment(dir, s)
		require.NoError(t, err)
		head = next
	}
	require.NoError(t, VerifyNativeFlowHistory(dir, first, head))
	wrong := first
	wrong.Cursor++
	require.Error(t, VerifyNativeFlowHistory(dir, wrong, head))
	wrong = head
	wrong.State.GenesisHash = strings.Repeat("f", 64)
	require.Error(t, VerifyNativeFlowHistory(dir, first, wrong))
	middle := flowSegmentPath(dir, 12)
	raw, err := os.ReadFile(middle)
	require.NoError(t, err)
	other, err := os.ReadFile(flowSegmentPath(dir, 11))
	require.NoError(t, err)
	for _, fault := range [][]byte{other, append(raw, ' ')} {
		require.NoError(t, os.WriteFile(middle, fault, 0600))
		require.Error(t, VerifyNativeFlowHistory(dir, first, head))
	}
	require.NoError(t, os.Remove(middle))
	require.Error(t, VerifyNativeFlowHistory(dir, first, head))
	require.NoError(t, os.WriteFile(middle, raw, 0600))
	require.NoError(t, VerifyNativeFlowHistory(dir, first, head))
}
