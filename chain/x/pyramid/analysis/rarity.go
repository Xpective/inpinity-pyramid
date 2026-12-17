package analysis

import "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"

// This file contains a versioned off-chain rarity reference policy.
// The policy is deliberately not wired into consensus state or Genesis.

const (
	RarityPolicyVersion uint32 = 1

	PiMirrorWeight     uint32 = 30
	PhiMirrorWeight    uint32 = 30
	PiPhiMatchWeight   uint32 = 100
	KnownPatternWeight uint32 = 25
	AxisAnchorWeight   uint32 = 10

	UltraRareThreshold uint32 = 100
	RareThreshold      uint32 = 50
	NotableThreshold   uint32 = 25
)

type RarityTier string

const (
	RarityNormal    RarityTier = "normal"
	RarityNotable   RarityTier = "notable"
	RarityRare      RarityTier = "rare"
	RarityUltraRare RarityTier = "ultra-rare"
)

// RarityFeatures describes whether one slot has each rarity feature.
// Each feature contributes at most once to that slot's score.
type RarityFeatures struct {
	PiMirror     bool
	PhiMirror    bool
	PiPhiMatch   bool
	KnownPattern bool
	AxisAnchor   bool
}

// RarityResult is a deterministic score under the explicitly versioned
// off-chain reference policy. It is not consensus state.
type RarityResult struct {
	PolicyVersion uint32
	Score         uint32
	Tier          RarityTier
}

// ScoreRarity applies the v1 draft weights once per true feature.
func ScoreRarity(features RarityFeatures) RarityResult {
	var score uint32
	if features.PiMirror {
		score += PiMirrorWeight
	}
	if features.PhiMirror {
		score += PhiMirrorWeight
	}
	if features.PiPhiMatch {
		score += PiPhiMatchWeight
	}
	if features.KnownPattern {
		score += KnownPatternWeight
	}
	if features.AxisAnchor {
		score += AxisAnchorWeight
	}

	return RarityResult{
		PolicyVersion: RarityPolicyVersion,
		Score:         score,
		Tier:          RarityTierForScore(score),
	}
}

// RarityTierForScore classifies a score using the v1 draft thresholds.
func RarityTierForScore(score uint32) RarityTier {
	switch {
	case score >= UltraRareThreshold:
		return RarityUltraRare
	case score >= RareThreshold:
		return RarityRare
	case score >= NotableThreshold:
		return RarityNotable
	default:
		return RarityNormal
	}
}

// SlotAnalysis contains deterministic, read-only observations for one slot.
type SlotAnalysis struct {
	Row            uint64
	Position       uint64
	MirrorPosition uint64
	PiDigit        byte
	PhiDigit       byte
	Features       RarityFeatures
	Rarity         RarityResult
}

// AnalyzeSlot derives the feature signals and v1 rarity reference score for
// one slot. It reads only the supplied Pi/Phi streams and writes no state.
func AnalyzeSlot(row, position uint64, piDigits, phiDigits []byte) (SlotAnalysis, error) {
	count, err := geometry.PositionCount(row)
	if err != nil {
		return SlotAnalysis{}, err
	}
	if count > MaxAnalyzedPositions {
		return SlotAnalysis{}, ErrAnalysisLimit
	}
	if err := geometry.Validate(row, position); err != nil {
		return SlotAnalysis{}, err
	}

	pi, err := digitAt(row, position, piDigits, '3')
	if err != nil {
		return SlotAnalysis{}, err
	}
	phi, err := digitAt(row, position, phiDigits, '1')
	if err != nil {
		return SlotAnalysis{}, err
	}

	mirror, err := geometry.MirrorPosition(row, position)
	if err != nil {
		return SlotAnalysis{}, err
	}

	features := RarityFeatures{
		PiPhiMatch: pi == phi,
		AxisAnchor: position == row,
	}

	if mirror != position {
		mirrorPi, err := digitAt(row, mirror, piDigits, '3')
		if err != nil {
			return SlotAnalysis{}, err
		}
		mirrorPhi, err := digitAt(row, mirror, phiDigits, '1')
		if err != nil {
			return SlotAnalysis{}, err
		}
		features.PiMirror = pi == mirrorPi
		features.PhiMirror = phi == mirrorPhi
	}

	globalIndex, err := geometry.GlobalIndex(row, position)
	if err != nil {
		return SlotAnalysis{}, err
	}
	features.KnownPattern, err = slotBelongsToKnownPattern(globalIndex, piDigits, phiDigits)
	if err != nil {
		return SlotAnalysis{}, err
	}

	return SlotAnalysis{
		Row:            row,
		Position:       position,
		MirrorPosition: mirror,
		PiDigit:        pi,
		PhiDigit:       phi,
		Features:       features,
		Rarity:         ScoreRarity(features),
	}, nil
}

// These three sequences are the examples recorded in the original rarity
// discussion. They are versioned off-chain reference data, not consensus truth.
var knownPatternsV1 = [][]byte{
	{3, 1, 4},
	{1, 4, 1},
	{6, 1, 8},
}

func slotBelongsToKnownPattern(globalIndex uint64, piDigits, phiDigits []byte) (bool, error) {
	firstStart := uint64(0)
	if globalIndex > 1 {
		firstStart = globalIndex - 2
	}

	for start := firstStart; start <= globalIndex; start++ {
		for _, pattern := range knownPatternsV1 {
			piMatch, err := streamWindowMatches(start, pattern, piDigits, '3')
			if err != nil {
				return false, err
			}
			if piMatch {
				return true, nil
			}
			phiMatch, err := streamWindowMatches(start, pattern, phiDigits, '1')
			if err != nil {
				return false, err
			}
			if phiMatch {
				return true, nil
			}
		}
	}
	return false, nil
}

func streamWindowMatches(start uint64, pattern, digits []byte, integerDigit byte) (bool, error) {
	for offset, expected := range pattern {
		index := start + uint64(offset)
		var actual byte
		if index == 0 {
			actual = integerDigit - '0'
		} else {
			digitIndex := index - 1
			if digitIndex >= uint64(len(digits)) {
				return false, nil
			}
			raw := digits[int(digitIndex)]
			if raw < '0' || raw > '9' {
				return false, ErrInvalidDigit
			}
			actual = raw - '0'
		}
		if actual != expected {
			return false, nil
		}
	}
	return true, nil
}
