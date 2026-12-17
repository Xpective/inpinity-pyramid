package analysis

import (
	"errors"
	"testing"
)

func TestAnalyzeRowFindsPiMirrorEquality(t *testing.T) {
	result, err := AnalyzeRow(2, []byte("141"), []byte("618"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Row != 2 || result.PositionCount != 3 {
		t.Fatalf("unexpected row metadata: %+v", result)
	}
	if len(result.PiMirrorEqualPairs) != 1 {
		t.Fatalf("got %d Pi mirror pairs, want 1", len(result.PiMirrorEqualPairs))
	}
	pair := result.PiMirrorEqualPairs[0]
	if pair.LeftPosition != 1 || pair.RightPosition != 3 || pair.Digit != 1 {
		t.Fatalf("unexpected Pi mirror pair: %+v", pair)
	}
}

func TestAnalyzeRowFindsSameSlotPiPhiEquality(t *testing.T) {
	result, err := AnalyzeRow(2, []byte("121"), []byte("321"))
	if err != nil {
		t.Fatal(err)
	}
	want := []uint64{2, 3}
	if len(result.PiPhiEqualPositions) != len(want) {
		t.Fatalf("got equal positions %v, want %v", result.PiPhiEqualPositions, want)
	}
	for i := range want {
		if result.PiPhiEqualPositions[i] != want[i] {
			t.Fatalf("got equal positions %v, want %v", result.PiPhiEqualPositions, want)
		}
	}
}

func TestAnalyzeGenesisRowUsesIntegerDigits(t *testing.T) {
	result, err := AnalyzeRow(1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.PositionCount != 1 {
		t.Fatalf("row one position count = %d, want 1", result.PositionCount)
	}
	if len(result.PiPhiEqualPositions) != 0 {
		t.Fatalf("Pi=3 and Phi=1 must not match: %v", result.PiPhiEqualPositions)
	}
	if len(result.PiMirrorEqualPairs) != 0 {
		t.Fatalf("single axis position is not a mirror pair: %v", result.PiMirrorEqualPairs)
	}
}

func TestAnalyzeRowRejectsInsufficientDigits(t *testing.T) {
	_, err := AnalyzeRow(2, []byte("14"), []byte("618"))
	if !errors.Is(err, ErrInsufficientDigits) {
		t.Fatalf("got error %v, want ErrInsufficientDigits", err)
	}
}

func TestAnalyzeRowRejectsNonDecimalDigit(t *testing.T) {
	_, err := AnalyzeRow(2, []byte("1x1"), []byte("618"))
	if !errors.Is(err, ErrInvalidDigit) {
		t.Fatalf("got error %v, want ErrInvalidDigit", err)
	}
}

func TestAnalyzeRowRejectsInvalidRow(t *testing.T) {
	if _, err := AnalyzeRow(0, nil, nil); err == nil {
		t.Fatal("expected row zero to be rejected")
	}
}

func TestAnalyzeRowRejectsWorkAboveLimit(t *testing.T) {
	_, err := AnalyzeRow(5_000_001, nil, nil)
	if !errors.Is(err, ErrAnalysisLimit) {
		t.Fatalf("got error %v, want ErrAnalysisLimit", err)
	}
}


func TestAnalyzeRowFindsPhiMirrorEquality(t *testing.T) {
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
