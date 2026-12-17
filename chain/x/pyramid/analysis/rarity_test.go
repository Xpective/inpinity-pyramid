package analysis

import "testing"

func TestAnalyzeSlotRarityFeatures(t *testing.T) {
	result, err := AnalyzeSlot(2, 1, []byte("141"), []byte("618"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Features.PiMirror {
		t.Fatal("expected Pi mirror feature")
	}
	if result.Features.PhiMirror {
		t.Fatal("did not expect Phi mirror feature")
	}
	if result.Features.PiPhiMatch {
		t.Fatal("did not expect same-slot Pi/Phi match")
	}
	if !result.Features.KnownPattern {
		t.Fatal("expected known pattern feature")
	}
	if result.Features.AxisAnchor {
		t.Fatal("position 1 in row 2 is not the axis anchor")
	}
	if result.Rarity.PolicyVersion != 1 || result.Rarity.Score != 55 || result.Rarity.Tier != RarityRare {
		t.Fatalf("unexpected rarity result: %+v", result.Rarity)
	}
}

func TestAnalyzeSlotDetectsPhiMirror(t *testing.T) {
	result, err := AnalyzeSlot(2, 1, []byte("141"), []byte("616"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Features.PhiMirror {
		t.Fatal("expected Phi mirror feature for 6,1,6")
	}
}

func TestAnalyzeSlotDetectsPiPhiMatchAndAxisAnchor(t *testing.T) {
	result, err := AnalyzeSlot(2, 2, []byte("121"), []byte("321"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Features.PiPhiMatch || !result.Features.AxisAnchor {
		t.Fatalf("expected same-slot match and axis anchor: %+v", result.Features)
	}
	if result.Rarity.Score != 110 || result.Rarity.Tier != RarityUltraRare {
		t.Fatalf("unexpected rarity result: %+v", result.Rarity)
	}
}

func TestRarityTierBoundaries(t *testing.T) {
	tests := []struct {
		score uint32
		want  RarityTier
	}{
		{24, RarityNormal},
		{25, RarityNotable},
		{49, RarityNotable},
		{50, RarityRare},
		{99, RarityRare},
		{100, RarityUltraRare},
	}
	for _, test := range tests {
		if got := RarityTierForScore(test.score); got != test.want {
			t.Errorf("RarityTierForScore(%d) = %s, want %s", test.score, got, test.want)
		}
	}
}

func TestAnalyzeRowIncludesPhiMirrorPairs(t *testing.T) {
	result, err := AnalyzeRow(2, []byte("141"), []byte("616"))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.PhiMirrorEqualPairs) != 1 {
		t.Fatalf("got %d Phi mirror pairs, want 1", len(result.PhiMirrorEqualPairs))
	}
	pair := result.PhiMirrorEqualPairs[0]
	if pair.LeftPosition != 1 || pair.RightPosition != 3 || pair.Digit != 6 {
		t.Fatalf("unexpected Phi mirror pair: %+v", pair)
	}
}

func TestKnownPatternCanCrossGenesisRowBoundary(t *testing.T) {
	// Pi starts with integer digit 3, then fractional digits 1 and 4.
	// The pattern 3,1,4 therefore includes row 1 and the first two row-2 slots.
	result, err := AnalyzeSlot(1, 1, []byte("14"), []byte("00"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Features.KnownPattern {
		t.Fatal("expected row-one slot to belong to Pi pattern 3,1,4")
	}
	if result.Rarity.Score != 35 || result.Rarity.Tier != RarityNotable {
		t.Fatalf("unexpected rarity result: %+v", result.Rarity)
	}
}
