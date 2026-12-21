package rarity

import (
	"errors"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

// SpecVersion identifies this mutable off-chain draft. It is not a consensus
// or chain protocol version.
const SpecVersion = "v0.1"

const (
	PiMirrorWeight         uint32 = 30
	PhiMirrorWeight        uint32 = 30
	PiPhiMatchWeight       uint32 = 100
	KnownPatternWeight     uint32 = 25
	AxisAnchorWeight       uint32 = 10
	EdgeSlotWeight         uint32 = 5
	ConsecutiveMatchWeight uint32 = 15
	CrossConstantRunWeight uint32 = 20

	PiPalindromeRowWeight  uint32 = 40
	PhiPalindromeRowWeight uint32 = 40
	QuadrantSymmetryWeight uint32 = 75

	NotableThreshold   uint32 = 25
	RareThreshold      uint32 = 50
	UltraRareThreshold uint32 = 100

	MaxAnalyzedPositions uint64 = 10_000_000
)

var (
	ErrInvalidDigit       = errors.New("Pi/Phi input contains a non-decimal digit")
	ErrInsufficientDigits = errors.New("not enough canonical digits for requested row")
	ErrAnalysisLimit      = errors.New("requested row exceeds the rarity analysis position limit")
)

// Tier is the slot-level rarity classification. Row scores are intentionally
// separate and are not assigned a slot tier.
type Tier string

const (
	TierNormal    Tier = "normal"
	TierNotable   Tier = "notable"
	TierRare      Tier = "rare"
	TierUltraRare Tier = "ultra-rare"
)

// SlotFeatures contains only properties attributed to one slot. Each feature
// contributes at most once to that slot's score.
type SlotFeatures struct {
	AxisAnchor       bool
	PiMirror         bool
	PhiMirror        bool
	PiPhiMatch       bool
	KnownPattern     bool
	EdgeSlot         bool
	ConsecutiveMatch bool
	CrossConstantRun bool
}

// SlotRarity is the versioned score for one slot.
type SlotRarity struct {
	Score       uint32
	Tier        Tier
	SpecVersion string
}

// SlotAnalysis contains the coordinates, source digits, feature flags, and
// slot-level score for one position.
type SlotAnalysis struct {
	Row            uint64
	Position       uint64
	MirrorPosition uint64
	PiDigit        byte
	PhiDigit       byte
	Features       SlotFeatures
	Rarity         SlotRarity
}

// Neighbors contains the center digit and any existing same-row neighbors.
// Presence booleans are explicit so callers never need sentinel digit values.
type Neighbors struct {
	LeftPresent   bool
	CenterPresent bool
	RightPresent  bool
	LeftPi        byte
	LeftPhi       byte
	CenterPi      byte
	CenterPhi     byte
	RightPi       byte
	RightPhi      byte
}

// RowRarity is a separate assessment of an entire row. Its score is never
// included in any SlotRarity score.
type RowRarity struct {
	Row              uint64
	PiPalindromeRow  bool
	PhiPalindromeRow bool
	QuadrantSymmetry bool
	Score            uint32
	SpecVersion      string
}

// RowAnalysis exposes slot results and row-level rarity side by side without
// mixing their scores.
type RowAnalysis struct {
	Row       uint64
	Slots     []SlotAnalysis
	RowRarity RowRarity
}

// AnalyzeSlot calculates all slot-level features for one position. Known
// patterns require a complete left/center/right triplet contained in this row.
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

	neighbors, err := GetNeighbors(row, position, piDigits, phiDigits)
	if err != nil {
		return SlotAnalysis{}, err
	}
	mirror, err := geometry.MirrorPosition(row, position)
	if err != nil {
		return SlotAnalysis{}, err
	}

	features := SlotFeatures{
		AxisAnchor: geometry.IsAxis(row, position),
		EdgeSlot:   row > 1 && (position == 1 || position == count),
		PiPhiMatch: neighbors.CenterPi == neighbors.CenterPhi,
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
		features.PiMirror = neighbors.CenterPi == mirrorPi
		features.PhiMirror = neighbors.CenterPhi == mirrorPhi
	}

	features.KnownPattern = matchesKnownPattern(neighbors)
	features.ConsecutiveMatch = hasConsecutiveMatch(neighbors)
	features.CrossConstantRun = hasCrossConstantRun(neighbors)

	return SlotAnalysis{
		Row:            row,
		Position:       position,
		MirrorPosition: mirror,
		PiDigit:        neighbors.CenterPi,
		PhiDigit:       neighbors.CenterPhi,
		Features:       features,
		Rarity:         ScoreSlot(features),
	}, nil
}

// GetNeighbors returns only neighbors inside the requested row. At either
// edge, the corresponding presence flag is false.
func GetNeighbors(row, position uint64, piDigits, phiDigits []byte) (Neighbors, error) {
	count, err := geometry.PositionCount(row)
	if err != nil {
		return Neighbors{}, err
	}
	if err := geometry.Validate(row, position); err != nil {
		return Neighbors{}, err
	}

	result := Neighbors{CenterPresent: true}
	result.CenterPi, err = digitAt(row, position, piDigits, '3')
	if err != nil {
		return Neighbors{}, err
	}
	result.CenterPhi, err = digitAt(row, position, phiDigits, '1')
	if err != nil {
		return Neighbors{}, err
	}

	if position > 1 {
		result.LeftPresent = true
		result.LeftPi, err = digitAt(row, position-1, piDigits, '3')
		if err != nil {
			return Neighbors{}, err
		}
		result.LeftPhi, err = digitAt(row, position-1, phiDigits, '1')
		if err != nil {
			return Neighbors{}, err
		}
	}
	if position < count {
		result.RightPresent = true
		result.RightPi, err = digitAt(row, position+1, piDigits, '3')
		if err != nil {
			return Neighbors{}, err
		}
		result.RightPhi, err = digitAt(row, position+1, phiDigits, '1')
		if err != nil {
			return Neighbors{}, err
		}
	}
	return result, nil
}

// ScoreSlot applies each true slot feature exactly once.
func ScoreSlot(features SlotFeatures) SlotRarity {
	var score uint32
	if features.AxisAnchor {
		score += AxisAnchorWeight
	}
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
	if features.EdgeSlot {
		score += EdgeSlotWeight
	}
	if features.ConsecutiveMatch {
		score += ConsecutiveMatchWeight
	}
	if features.CrossConstantRun {
		score += CrossConstantRunWeight
	}
	return SlotRarity{Score: score, Tier: TierForScore(score), SpecVersion: SpecVersion}
}

// TierForScore applies the v0.1 draft slot thresholds.
func TierForScore(score uint32) Tier {
	switch {
	case score >= UltraRareThreshold:
		return TierUltraRare
	case score >= RareThreshold:
		return TierRare
	case score >= NotableThreshold:
		return TierNotable
	default:
		return TierNormal
	}
}

// ComputeRowRarity evaluates whole-row symmetry. Row one has no mirror pairs
// and therefore deliberately receives no palindrome flags.
func ComputeRowRarity(row uint64, piDigits, phiDigits []byte) (RowRarity, error) {
	count, err := geometry.PositionCount(row)
	if err != nil {
		return RowRarity{}, err
	}
	if count > MaxAnalyzedPositions {
		return RowRarity{}, ErrAnalysisLimit
	}

	result := RowRarity{Row: row, SpecVersion: SpecVersion}
	if row == 1 {
		return result, nil
	}

	result.PiPalindromeRow = true
	result.PhiPalindromeRow = true
	for position := uint64(1); position < row; position++ {
		mirror, err := geometry.MirrorPosition(row, position)
		if err != nil {
			return RowRarity{}, err
		}
		piLeft, err := digitAt(row, position, piDigits, '3')
		if err != nil {
			return RowRarity{}, err
		}
		piRight, err := digitAt(row, mirror, piDigits, '3')
		if err != nil {
			return RowRarity{}, err
		}
		phiLeft, err := digitAt(row, position, phiDigits, '1')
		if err != nil {
			return RowRarity{}, err
		}
		phiRight, err := digitAt(row, mirror, phiDigits, '1')
		if err != nil {
			return RowRarity{}, err
		}
		if piLeft != piRight {
			result.PiPalindromeRow = false
		}
		if phiLeft != phiRight {
			result.PhiPalindromeRow = false
		}
	}

	result.QuadrantSymmetry = result.PiPalindromeRow && result.PhiPalindromeRow
	if result.PiPalindromeRow {
		result.Score += PiPalindromeRowWeight
	}
	if result.PhiPalindromeRow {
		result.Score += PhiPalindromeRowWeight
	}
	if result.QuadrantSymmetry {
		result.Score += QuadrantSymmetryWeight
	}
	return result, nil
}

// AnalyzeRow returns every slot's independent score and the separate row score.
func AnalyzeRow(row uint64, piDigits, phiDigits []byte) (RowAnalysis, error) {
	count, err := geometry.PositionCount(row)
	if err != nil {
		return RowAnalysis{}, err
	}
	if count > MaxAnalyzedPositions {
		return RowAnalysis{}, ErrAnalysisLimit
	}

	result := RowAnalysis{
		Row:   row,
		Slots: make([]SlotAnalysis, 0, int(count)),
	}
	for position := uint64(1); position <= count; position++ {
		slot, err := AnalyzeSlot(row, position, piDigits, phiDigits)
		if err != nil {
			return RowAnalysis{}, fmt.Errorf("analyze row %d position %d: %w", row, position, err)
		}
		result.Slots = append(result.Slots, slot)
	}
	result.RowRarity, err = ComputeRowRarity(row, piDigits, phiDigits)
	if err != nil {
		return RowAnalysis{}, err
	}
	return result, nil
}

var knownPatternsV01 = [][]byte{
	{3, 1, 4},
	{1, 4, 1},
	{6, 1, 8},
	{1, 6, 1},
}

func matchesKnownPattern(n Neighbors) bool {
	if !n.LeftPresent || !n.CenterPresent || !n.RightPresent {
		return false
	}
	triplet := []byte{n.LeftPi, n.CenterPi, n.RightPi}
	if containsPattern(triplet) {
		return true
	}
	triplet = []byte{n.LeftPhi, n.CenterPhi, n.RightPhi}
	return containsPattern(triplet)
}

func containsPattern(candidate []byte) bool {
	for _, pattern := range knownPatternsV01 {
		if len(candidate) != len(pattern) {
			continue
		}
		match := true
		for i := range pattern {
			if candidate[i] != pattern[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func hasConsecutiveMatch(n Neighbors) bool {
	if !n.CenterPresent {
		return false
	}
	leftMatch := n.LeftPresent && (n.LeftPi == n.CenterPi || n.LeftPhi == n.CenterPhi)
	rightMatch := n.RightPresent && (n.CenterPi == n.RightPi || n.CenterPhi == n.RightPhi)
	return leftMatch || rightMatch
}

func hasCrossConstantRun(n Neighbors) bool {
	if !n.CenterPresent {
		return false
	}
	leftMatch := n.LeftPresent && (n.LeftPi == n.CenterPhi || n.LeftPhi == n.CenterPi)
	rightMatch := n.RightPresent && (n.CenterPi == n.RightPhi || n.CenterPhi == n.RightPi)
	return leftMatch || rightMatch
}

func digitAt(row, position uint64, digits []byte, integerDigit byte) (byte, error) {
	if row == 1 {
		if err := geometry.Validate(row, position); err != nil {
			return 0, err
		}
		return integerDigit - '0', nil
	}

	index, err := geometry.DecimalIndex(row, position)
	if err != nil {
		return 0, err
	}
	if index >= uint64(len(digits)) {
		return 0, ErrInsufficientDigits
	}
	raw := digits[int(index)]
	if raw < '0' || raw > '9' {
		return 0, ErrInvalidDigit
	}
	return raw - '0', nil
}
