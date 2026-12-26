package monetary

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Preserve the SDK send order and transaction links separately from claim
// cycles. The host checks monetary settlement and bank deltas before sealing.
// Keep the terminal anchor outside this private, append-only directory.
const NativeFlowWindow = 256
const nativeFlowSegmentBytes = 512 * 1024

// Canonical positive SDK integers fit in 256 bits. Compare equal-length
// decimal strings directly to avoid a big.Int and two conversions per row.
func validFlowUnits(v string) bool {
	const max = "115792089237316195423570985008687907853269984665640564039457584007913129639935"
	if len(v) == 0 || len(v) > len(max) || v[0] == '0' || (len(v) == len(max) && v > max) {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	return true
}

type NativeFlowRow struct {
	Sequence uint64
	Height int64
	From, To, Units, Tx string
}

type NativeFlowAnchor struct {
	State NativeCheckpointIdentity
	Cursor uint64
	Head string
}

// A receipt references an independently proven gateway passport at End.
type NativeFlowBurn struct {
	OperationID, Module, Units string
	Sequence uint64
}

type NativeFlowSegment struct {
	Start NativeFlowAnchor
	End NativeCheckpointIdentity
	Cursor uint64
	Rows []NativeFlowRow
	Burns []NativeFlowBurn `json:",omitempty"`
}

func flowSegmentPath(dir string, height int64) string {
	return filepath.Join(dir, fmt.Sprintf("bank-flow-%020d.json", height))
}

func (s NativeFlowSegment) encode() ([]byte, NativeFlowAnchor, error) {
	var zero NativeFlowAnchor
	a, b := s.Start.State, s.End
	if a.ChainID == "" || len(a.ChainID) > 50 || a.ChainID != b.ChainID ||
		!validCheckpointHash(a.GenesisHash) || a.GenesisHash != b.GenesisHash ||
		!validCheckpointHash(a.AppHash) || !validCheckpointHash(b.AppHash) || a.AppHash == b.AppHash ||
		b.StateHeight < 2 || a.StateHeight != b.StateHeight-1 || !validCheckpointHash(s.Start.Head) ||
		len(s.Rows) > NativeFlowWindow || s.Cursor < s.Start.Cursor || s.Cursor-s.Start.Cursor != uint64(len(s.Rows)) {
		return nil, zero, fmt.Errorf("bank flow segment continuity")
	}
	address := func(v string) bool {
		if len(v) == 0 || len(v) > 510 {
			return false
		}
		if len(v)%2 != 0 {
			return false
		}
		for i := 0; i < len(v); i++ {
			if !(v[i] >= '0' && v[i] <= '9' || v[i] >= 'a' && v[i] <= 'f') {
				return false
			}
		}
		return true
	}
	for i, r := range s.Rows {
		if r.Sequence != s.Start.Cursor+uint64(i)+1 || r.Height < a.StateHeight || r.Height > b.StateHeight ||
			(r.Tx != "" && (r.Height != b.StateHeight || !validCheckpointHash(r.Tx))) ||
			!address(r.From) || !address(r.To) || len(r.Units) > 78 {
			return nil, zero, fmt.Errorf("bank flow segment row %d", i)
		}
		if !validFlowUnits(r.Units) {
			return nil, zero, fmt.Errorf("bank flow segment units")
		}
	}
	if len(s.Burns) > 64 {
		return nil, zero, fmt.Errorf("bank flow burn limit")
	}
	seen := map[string]bool{}
	for i, burn := range s.Burns {
		if !validCheckpointHash(burn.OperationID) || seen[burn.OperationID] || burn.Sequence == 0 ||
			(i > 0 && burn.Sequence != s.Burns[i-1].Sequence+1) ||
			len(burn.Module) == 0 || len(burn.Module) > 128 || len(burn.Units) > 78 {
			return nil, zero, fmt.Errorf("bank flow burn identity")
		}
		if !validFlowUnits(burn.Units) {
			return nil, zero, fmt.Errorf("bank flow burn units")
		}
		seen[burn.OperationID] = true
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, zero, err
	}
	if len(raw) > nativeFlowSegmentBytes {
		return nil, zero, fmt.Errorf("bank flow segment size")
	}
	return raw, NativeFlowAnchor{State: b, Cursor: s.Cursor, Head: flowSegmentPin(raw)}, nil
}

func flowSegmentPin(raw []byte) string {
	h := sha256.New()
	h.Write([]byte("inpinity.native.bank-flow.segment\x00"))
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil))
}

// SaveNativeFlowSegment publishes the new anchor only after durable storage.
func SaveNativeFlowSegment(dir string, s NativeFlowSegment) (NativeFlowAnchor, error) {
	raw, next, err := s.encode()
	if err != nil {
		return NativeFlowAnchor{}, err
	}
	if err := persistNativeReviewBytes(flowSegmentPath(dir, s.End.StateHeight), raw); err != nil {
		return NativeFlowAnchor{}, err
	}
	return next, nil
}

// OpenNativeFlowSegment reads backwards from an independently retained
// anchor. Authenticate the bytes before decoding any peer-controlled rows.
func OpenNativeFlowSegment(dir string, end NativeFlowAnchor) (NativeFlowSegment, error) {
	raw, err := readNativeReviewBytesLimited(flowSegmentPath(dir, end.State.StateHeight), nativeFlowSegmentBytes)
	if err != nil {
		return NativeFlowSegment{}, err
	}
	return VerifyNativeFlowSegmentBytes(raw, end)
}

// VerifyNativeFlowSegmentBytes is a read-only portable archive decoder.
// The caller supplies an independently retained anchor. A matching digest
// alone is not consensus finality, bank membership or economic validity.
func VerifyNativeFlowSegmentBytes(raw []byte, end NativeFlowAnchor) (NativeFlowSegment, error) {
	var empty, s NativeFlowSegment
	if len(raw) == 0 || len(raw) > nativeFlowSegmentBytes {
		return empty, fmt.Errorf("bank flow segment size")
	}
	if flowSegmentPin(raw) != end.Head || json.Unmarshal(raw, &s) != nil {
		return empty, fmt.Errorf("bank flow segment integrity")
	}
	canonical, actual, err := s.encode()
	if err != nil || actual != end || !bytes.Equal(raw, canonical) {
		return empty, fmt.Errorf("bank flow segment anchor")
	}
	return s, nil
}

// VerifyNativeFlowHistory checks a bounded batch with one segment in
// memory. Longer histories require independently retained batch anchors.
func VerifyNativeFlowHistory(dir string, start, end NativeFlowAnchor) error {
	if start.State.StateHeight < 1 || end.State.StateHeight <= start.State.StateHeight ||
		end.State.StateHeight-start.State.StateHeight > 4096 {
		return fmt.Errorf("bank flow history range")
	}
	for end.State.StateHeight > start.State.StateHeight {
		s, err := OpenNativeFlowSegment(dir, end)
		if err != nil {
			return fmt.Errorf("bank flow H%d: %w", end.State.StateHeight, err)
		}
		end = s.Start
	}
	if start != end {
		return fmt.Errorf("bank flow history origin")
	}
	return nil
}

// ResumeNativeFlowSegment accepts only an exact replay of a locally
// verified segment. A prior publication may have stopped between linking
// the synced file and syncing the directory or retaining the new head.
// Use a private, single-writer directory. Never infer the head from disk.
func ResumeNativeFlowSegment(dir string, s NativeFlowSegment) (NativeFlowAnchor, error) {
	var zero NativeFlowAnchor
	raw, next, err := s.encode()
	if err != nil {
		return zero, err
	}
	path := flowSegmentPath(dir, s.End.StateHeight)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		err = persistNativeReviewBytes(path, raw)
		if err == nil {
			return next, nil
		}
		if !os.IsExist(err) {
			return zero, err
		}
	} else if err != nil {
		return zero, err
	}
	existing, err := readNativeReviewBytesLimited(path, int64(len(raw)))
	if err != nil {
		return zero, err
	}
	if !bytes.Equal(existing, raw) {
		return zero, fmt.Errorf("bank flow archive conflict at H%d", s.End.StateHeight)
	}
	d, err := os.Open(dir)
	if err != nil {
		return zero, err
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return zero, err
	}
	return next, nil
}
