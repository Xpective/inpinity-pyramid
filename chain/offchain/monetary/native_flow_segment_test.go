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

func TestNativeFlowInterruptedPublication(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	id := NativeCheckpointIdentity{ChainID: "review", GenesisHash: strings.Repeat("a", 64),
		StateHeight: 10, AppHash: strings.Repeat("b", 64)}
	s := NativeFlowSegment{Start: NativeFlowAnchor{State: id, Head: id.AppHash}, End: id, Cursor: 1,
		Rows: []NativeFlowRow{{Sequence: 1, Height: 11, From: "ab", To: "cd", Units: "7"}}}
	s.End.AppHash = strings.Repeat("c", 64)
	s.End.StateHeight++
	path := flowSegmentPath(dir, 11)
	first, err := ResumeNativeFlowSegment(dir, s)
	require.NoError(t, err)
	info, err := os.Stat(path)
	require.NoError(t, err)
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	again, err := ResumeNativeFlowSegment(dir, s)
	require.NoError(t, err)
	require.Equal(t, first, again)
	after, err := os.Stat(path)
	require.NoError(t, err)
	require.True(t, os.SameFile(info, after))
	require.Equal(t, info.ModTime(), after.ModTime())
	_, err = SaveNativeFlowSegment(dir, s)
	require.Error(t, err)
	reject := func(candidate NativeFlowSegment) {
		t.Helper()
		got, err := ResumeNativeFlowSegment(dir, candidate)
		require.Error(t, err)
		require.Empty(t, got)
	}
	fork := s
	fork.Start.Head = strings.Repeat("f", 64)
	reject(fork)
	fork = s
	fork.Rows = append([]NativeFlowRow(nil), s.Rows...)
	fork.Rows[0].Units = "8"
	reject(fork)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, raw, got)
	require.NoError(t, os.WriteFile(path, raw[:len(raw)-1], 0600))
	reject(s)
	require.NoError(t, os.Truncate(path, nativeFlowSegmentBytes+1))
	reject(s)
	_, err = OpenNativeFlowSegment(dir, first)
	require.ErrorContains(t, err, "invariant archive profile")
	require.NoError(t, os.Remove(path))
	require.NoError(t, os.Mkdir(path, 0700))
	reject(s)
	require.NoError(t, os.Remove(path))
	restored, err := ResumeNativeFlowSegment(dir, s)
	require.NoError(t, err)
	require.Equal(t, first, restored)
	require.NoError(t, VerifyNativeFlowHistory(dir, s.Start, restored))
}

func TestNativeFlowDecimalBounds(t *testing.T) {
	require.True(t, validFlowUnits("1"))
	require.True(t, validFlowUnits("115792089237316195423570985008687907853269984665640564039457584007913129639935"))
	for _, v := range []string{"", "0", "00", "01", "-1", "+1", "1_0", "1.1", "11 ", strings.Repeat("1", 79),
		"115792089237316195423570985008687907853269984665640564039457584007913129639936"} {
		require.False(t, validFlowUnits(v))
	}
}
