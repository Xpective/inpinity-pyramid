package rarity

import (
	"errors"
	"testing"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

func TestRowTwoPalindromeIsPiOnly(t *testing.T) {
	got, err := ComputeRowRarity(2, []byte("141"), []byte("618"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.PiPalindromeRow || got.PhiPalindromeRow || got.QuadrantSymmetry {
		t.Fatalf("unexpected row-2 flags: %+v", got)
	}
	if got.Score != 40 || got.SpecVersion != SpecVersion {
		t.Fatalf("unexpected row-2 score/version: %+v", got)
	}
}

func TestQuadrantSymmetryStacksOnlyAsExplicitBonus(t *testing.T) {
	got, err := ComputeRowRarity(2, []byte("141"), []byte("616"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.PiPalindromeRow || !got.PhiPalindromeRow || !got.QuadrantSymmetry {
		t.Fatalf("expected all three row flags: %+v", got)
	}
	if got.Score != 155 {
		t.Fatalf("score = %d, want 155", got.Score)
	}
}

func TestCanonicalRowThreeHasNoPalindrome(t *testing.T) {
	// Canonical row 3 is Pi 59265 and Phi 03398; neither is a palindrome.
	got, err := ComputeRowRarity(3, []byte("14159265"), []byte("61803398"))
	if err != nil {
		t.Fatal(err)
	}
	if got.PiPalindromeRow || got.PhiPalindromeRow || got.QuadrantSymmetry {
		t.Fatalf("canonical row 3 must not be classified as palindromic: %+v", got)
	}
	if got.Score != 0 {
		t.Fatalf("score = %d, want 0", got.Score)
	}
}

func TestSyntheticRowThreePalindromes(t *testing.T) {
	// DecimalIndex maps row 3 to indices 3..7. These fixtures therefore
	// encode Pi=12321 and Phi=45654 in that row.
	got, err := ComputeRowRarity(3, []byte("00012321"), []byte("00045654"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.PiPalindromeRow || !got.PhiPalindromeRow || !got.QuadrantSymmetry {
		t.Fatalf("expected both palindrome flags and quadrant symmetry: %+v", got)
	}
	if got.Score != 155 {
		t.Fatalf("score = %d, want 155", got.Score)
	}
}

func TestRowFourHasNoPalindromeFlag(t *testing.T) {
	// Row 4 is Pi 3589793 and Phi 8749894.
	got, err := ComputeRowRarity(4, []byte("141592653589793"), []byte("618033988749894"))
	if err != nil {
		t.Fatal(err)
	}
	if got.PiPalindromeRow || got.PhiPalindromeRow || got.QuadrantSymmetry || got.Score != 0 {
		t.Fatalf("unexpected row-4 rarity: %+v", got)
	}
}

func TestRowOneHasNoVacuousPalindrome(t *testing.T) {
	got, err := ComputeRowRarity(1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.PiPalindromeRow || got.PhiPalindromeRow || got.QuadrantSymmetry || got.Score != 0 {
		t.Fatalf("row one must not receive vacuous palindrome flags: %+v", got)
	}
}

func TestAnalyzeSlotKnownPatternRequiresCompleteSameRowTriplet(t *testing.T) {
	pi := []byte("141")
	phi := []byte("618")

	left, err := AnalyzeSlot(2, 1, pi, phi)
	if err != nil {
		t.Fatal(err)
	}
	if left.Features.KnownPattern {
		t.Fatal("row-2 position 1 has no left neighbor; pattern must not match")
	}
	if !left.Features.PiMirror || !left.Features.EdgeSlot {
		t.Fatalf("expected Pi mirror and edge flags: %+v", left.Features)
	}

	center, err := AnalyzeSlot(2, 2, pi, phi)
	if err != nil {
		t.Fatal(err)
	}
	if !center.Features.KnownPattern || !center.Features.AxisAnchor {
		t.Fatalf("expected 141/618 pattern and axis anchor: %+v", center.Features)
	}

	right, err := AnalyzeSlot(2, 3, pi, phi)
	if err != nil {
		t.Fatal(err)
	}
	if right.Features.KnownPattern {
		t.Fatal("row-2 position 3 has no right neighbor; pattern must not match")
	}
}

func TestPatternDoesNotCrossRowBoundary(t *testing.T) {
	// Pi's integer digit 3 followed by fractional digits 1,4 is not a
	// same-row triplet. Row-one has only one position and no neighbors.
	got, err := AnalyzeSlot(1, 1, []byte("14"), []byte("00"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Features.KnownPattern {
		t.Fatal("known pattern must not cross the row-one/row-two boundary")
	}
}

func TestGetNeighborsMarksEdgesWithoutCrossingRows(t *testing.T) {
	got, err := GetNeighbors(2, 1, []byte("141"), []byte("618"))
	if err != nil {
		t.Fatal(err)
	}
	if got.LeftPresent || !got.CenterPresent || !got.RightPresent {
		t.Fatalf("unexpected edge neighbor presence: %+v", got)
	}
	if got.CenterPi != 1 || got.RightPi != 4 {
		t.Fatalf("unexpected neighbor digits: %+v", got)
	}
}

func TestConsecutiveAndCrossConstantRun(t *testing.T) {
	// Pi row 2 = 112 gives a same-stream adjacent match. Phi row 2 = 415
	// also makes Pi[position 1] equal Phi[position 2].
	got, err := AnalyzeSlot(2, 1, []byte("112"), []byte("415"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Features.ConsecutiveMatch {
		t.Fatal("expected adjacent same-stream equality")
	}
	if !got.Features.CrossConstantRun {
		t.Fatal("expected cross-constant adjacent equality")
	}
}

func TestSlotScoreAndTierBoundaries(t *testing.T) {
	got := ScoreSlot(SlotFeatures{
		PiMirror: true, KnownPattern: true,
	})
	if got.Score != 55 || got.Tier != TierRare || got.SpecVersion != "v0.1" {
		t.Fatalf("unexpected score: %+v", got)
	}

	tests := []struct {
		score uint32
		want  Tier
	}{
		{24, TierNormal},
		{25, TierNotable},
		{49, TierNotable},
		{50, TierRare},
		{99, TierRare},
		{100, TierUltraRare},
	}
	for _, test := range tests {
		if tier := TierForScore(test.score); tier != test.want {
			t.Errorf("TierForScore(%d) = %s, want %s", test.score, tier, test.want)
		}
	}
}

func TestAnalyzeRowKeepsSlotAndRowScoresSeparate(t *testing.T) {
	got, err := AnalyzeRow(2, []byte("141"), []byte("618"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Slots) != 3 {
		t.Fatalf("got %d slots, want 3", len(got.Slots))
	}
	if got.RowRarity.Score != 40 {
		t.Fatalf("row score = %d, want 40", got.RowRarity.Score)
	}
	if got.Slots[1].Rarity.Score == got.RowRarity.Score {
		t.Fatal("test fixture should demonstrate distinct slot and row scores")
	}
	for _, slot := range got.Slots {
		if slot.Rarity.SpecVersion != SpecVersion {
			t.Fatalf("missing slot spec version: %+v", slot.Rarity)
		}
	}
}

func TestInvalidInputs(t *testing.T) {
	if _, err := AnalyzeSlot(0, 1, nil, nil); !errors.Is(err, geometry.ErrInvalidRow) {
		t.Fatalf("invalid row error = %v", err)
	}
	if _, err := AnalyzeSlot(2, 4, []byte("141"), []byte("618")); !errors.Is(err, geometry.ErrInvalidPosition) {
		t.Fatalf("invalid position error = %v", err)
	}
	if _, err := AnalyzeSlot(2, 1, []byte("1x1"), []byte("618")); !errors.Is(err, ErrInvalidDigit) {
		t.Fatalf("invalid digit error = %v", err)
	}
	if _, err := AnalyzeSlot(3, 1, []byte("141"), []byte("618")); !errors.Is(err, ErrInsufficientDigits) {
		t.Fatalf("insufficient digits error = %v", err)
	}
}

func TestRowRarityRejectsInsufficientDigits(t *testing.T) {
	if _, err := ComputeRowRarity(3, []byte("141"), []byte("618")); !errors.Is(err, ErrInsufficientDigits) {
		t.Fatalf("error = %v, want insufficient digits", err)
	}
}


func TestAnalyzeSlotKnownPatternListV01(t *testing.T) {
	tests := []struct {
		name string
		pi   string
		phi  string
	}{
		{name: "314 in Pi", pi: "314", phi: "000"},
		{name: "141 in Pi", pi: "141", phi: "000"},
		{name: "618 in Phi", pi: "000", phi: "618"},
		{name: "161 in Pi", pi: "161", phi: "000"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := AnalyzeSlot(2, 2, []byte(test.pi), []byte(test.phi))
			if err != nil {
				t.Fatal(err)
			}
			if !got.Features.KnownPattern {
				t.Fatalf("expected complete same-row pattern for Pi=%q Phi=%q", test.pi, test.phi)
			}
		})
	}
}

func TestAnalyzeSlotCanonicalRowThreeMirrorFeatures(t *testing.T) {
	got, err := AnalyzeSlot(3, 1, []byte("14159265"), []byte("61803398"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Features.PiMirror {
		t.Fatal("expected row-three Pi mirror at positions 1 and 5")
	}
	if got.Features.PhiMirror {
		t.Fatal("did not expect row-three Phi mirror at positions 1 and 5")
	}
	if got.Features.KnownPattern {
		t.Fatal("row-three edge slot cannot have a complete centered triplet")
	}
}

func TestAnalyzeSlotGenesisSingletonIsAxisNotEdge(t *testing.T) {
	got, err := AnalyzeSlot(1, 1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Features.AxisAnchor {
		t.Fatal("genesis singleton must be the axis anchor")
	}
	if got.Features.EdgeSlot {
		t.Fatal("genesis singleton is not classified as an edge slot in v0.1")
	}
	if got.Features.PiMirror || got.Features.PhiMirror || got.Features.KnownPattern {
		t.Fatalf("genesis singleton cannot have mirror or pattern features: %+v", got.Features)
	}
	if got.Rarity.Score != AxisAnchorWeight {
		t.Fatalf("genesis singleton score = %d, want %d", got.Rarity.Score, AxisAnchorWeight)
	}
}

func TestAnalyzeSlotCanonicalRowFourCenterPiPhiMatch(t *testing.T) {
	got, err := AnalyzeSlot(
		4, 4,
		[]byte("141592653589793"),
		[]byte("618033988749894"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Features.AxisAnchor || !got.Features.PiPhiMatch {
		t.Fatalf("expected row-four axis and Pi/Phi match: %+v", got.Features)
	}
	if got.Features.EdgeSlot || got.Features.PiMirror || got.Features.PhiMirror || got.Features.KnownPattern {
		t.Fatalf("unexpected additional row-four center features: %+v", got.Features)
	}
	if got.Rarity.Score != 110 || got.Rarity.Tier != TierUltraRare {
		t.Fatalf("unexpected row-four center score: %+v", got.Rarity)
	}
}


func TestAnalyzeSlotDetectsPhiMirror(t *testing.T) {
	got, err := AnalyzeSlot(2, 1, []byte("141"), []byte("616"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Features.PhiMirror {
		t.Fatal("expected Phi mirror for row-two digits 6,1,6")
	}
}
