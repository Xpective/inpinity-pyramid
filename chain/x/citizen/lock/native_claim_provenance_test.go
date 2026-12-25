package lock

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestNativeClaimCycleProvenance(t *testing.T) {
	owner, genesis := strings.Repeat("a", 40), strings.Repeat("b", 64)
	first := binary.BigEndian.AppendUint64(nil, 100)
	closed := binary.BigEndian.AppendUint64(append([]byte(nil), first...), uint64(100+Year))
	reopened := binary.BigEndian.AppendUint64(append([]byte(nil), closed...), uint64(100+Year))
	now := 100+Year
	p, err := NativeClaimCycleProvenance("chain", genesis, owner, first, now, 1)
	if err != nil { t.Fatal(err) }
	for _, raw := range [][]byte{closed, reopened} {
		got, err := NativeClaimCycleProvenance("chain", genesis, owner, raw, now, 1)
		if err != nil || got != p { t.Fatal("opening identity changed", got, err) }
	}
	q, err := NativeClaimCycleProvenance("chain", genesis, owner, reopened, now, 3)
	if err != nil || p == q { t.Fatal("relock occurrence collision", err) }
	different, err := NativeClaimCycleProvenance("other", genesis, owner, first, now, 1)
	if err != nil || different == p { t.Fatal("chain identity collision", err) }
	different, err = NativeClaimCycleProvenance("chain", strings.Repeat("c",64), owner, first, now, 1)
	if err != nil || different == p { t.Fatal("genesis identity collision", err) }
	for _, opening := range []int{0,2,4,5} {
		if _, err := NativeClaimCycleProvenance("chain", genesis, owner, reopened, now, opening); err == nil { t.Fatal("invalid opening", opening) }
	}
	if _, err := NativeClaimCycleProvenance("chain", genesis, owner, append(append([]byte(nil), reopened...), 1), now, 1); err == nil { t.Fatal("invalid suffix accepted") }
}
