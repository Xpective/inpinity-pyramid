package app

import "testing"

func TestCustodyCollectionBudget(t *testing.T) {
	b := custodyCollectionBudget{remaining: nativeReviewPayloadLimit}
	for i := 0; i < nativeReviewScanLimit; i++ {
		if !b.visit() {
			t.Fatalf("scan stopped at %d", i)
		}
	}
	if b.visit() || b.scanned != nativeReviewScanLimit {
		t.Fatal("accepted scan overflow")
	}
	for _, size := range []int{0, -1, nativeReviewPayloadLimit+1, int(^uint(0)>>1)} {
		if b.charge(size) == nil || b.remaining != nativeReviewPayloadLimit {
			t.Fatalf("invalid charge %d changed budget", size)
		}
	}
	if b.charge(nativeReviewPayloadLimit-1) != nil || b.charge(2) == nil || b.remaining != 1 {
		t.Fatal("aggregate payload limit")
	}
	if b.charge(1) != nil || b.remaining != 0 || b.charge(1) == nil {
		t.Fatal("exact payload boundary")
	}
}
