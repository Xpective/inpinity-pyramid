package reference

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

//go:embed testdata/model_a.sha256
var expectedDigest string

func TestModelABoundaries(t *testing.T) {
	max := ^uint64(0)
	for _, tc := range []struct {
		height, initial uint64
		status          Status
		slot            Slot
	}{
		{99, 100, BeforeChain, Slot{}},
		{100, 100, Reference, Slot{1, 1, 1, 1, true}},
		{12201, 1, Reference, Slot{12201, 111, 101, 121, false}},
		{12300, 1, Reference, Slot{12300, 111, 200, 22, false}},
		{max, max, Reference, Slot{1, 1, 1, 1, true}},
		{max, max - 999999, Reference, Slot{1000000, 1000, 1999, 1, false}},
		{max, max - 1000000, Exhausted, Slot{}},
		{max, 1, Exhausted, Slot{}},
	} {
		got, status, err := ModelA(tc.height, tc.initial)
		if err != nil || status != tc.status || got != tc.slot {
			t.Fatalf("%+v: got %+v %s %v", tc, got, status, err)
		}
	}
	for _, pair := range [][2]uint64{{0, 1}, {1, 0}, {0, 0}} {
		if _, _, err := ModelA(pair[0], pair[1]); err == nil {
			t.Fatalf("accepted invalid heights %v", pair)
		}
	}
}

func TestModelAMillion(t *testing.T) {
	h := sha256.New()
	var buf [33]byte
	for index := uint64(1); index <= Capacity; index++ {
		slot, status, err := ModelA(index+99, 100)
		if err != nil || status != Reference || slot.Index != index {
			t.Fatalf("index %d: %+v %s %v", index, slot, status, err)
		}
		global, err := geometry.GlobalIndex(slot.Row, slot.Position)
		if err != nil || global != index-1 {
			t.Fatalf("global index mismatch at %d", index)
		}
		mirror, err := geometry.MirrorPosition(slot.Row, slot.Position)
		if err != nil || mirror != slot.Mirror || slot.Axis != (mirror == slot.Position) {
			t.Fatalf("mirror mismatch at %d", index)
		}
		binary.BigEndian.PutUint64(buf[:8], slot.Index)
		binary.BigEndian.PutUint64(buf[8:16], slot.Row)
		binary.BigEndian.PutUint64(buf[16:24], slot.Position)
		binary.BigEndian.PutUint64(buf[24:32], slot.Mirror)
		buf[32] = 0
		if slot.Axis {
			buf[32] = 1
		}
		h.Write(buf[:])
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != strings.TrimSpace(expectedDigest) {
		t.Fatalf("model A digest mismatch: %s", got)
	}
}

// Re-evaluate the offline proposal in reverse row order after a shifted start.
func TestModelAShiftedRowEdges(t *testing.T) {
	initial := ^uint64(0) - Capacity
	for row := uint64(1000); row > 0; row-- {
		for _, index := range []uint64{(row-1)*(row-1) + 1, row * row} {
			want, status, err := ModelA(index, 1)
			if err != nil || status != Reference || want.Row != row {
				t.Fatalf("unexpected baseline for slot %d", index)
			}
			got, status, err := ModelA(initial+(index-1), initial)
			if err != nil || status != Reference || got != want {
				t.Fatalf("shifted slot %d: %+v %s %v", index, got, status, err)
			}
		}
	}
	if slot, status, err := ModelA(^uint64(0), initial); err != nil || status != Exhausted || slot != (Slot{}) {
		t.Fatalf("expected exhaustion at maximum height, got %+v %s %v", slot, status, err)
	}
}

func TestModelAAxesAndExhaustion(t *testing.T) {
	for _, initial := range []uint64{1, 136, ^uint64(0) - 2*Capacity} {
		for row := uint64(1); row <= 1000; row++ {
			center := initial + (row-1)*row
			s, status, err := ModelA(center, initial)
			if err != nil || status != Reference || s.Row != row || s.Position != row || !s.Axis {
				t.Fatalf("axis at %d: %+v %s %v", center, s, status, err)
			}
		}
		for _, offset := range []uint64{Capacity, Capacity + 1, 2 * Capacity} {
			s, status, err := ModelA(initial+offset, initial)
			if err != nil || status != Exhausted || s != (Slot{}) {
				t.Fatalf("unexpected reuse at %d: %+v %s %v", initial+offset, s, status, err)
			}
		}
	}
}
