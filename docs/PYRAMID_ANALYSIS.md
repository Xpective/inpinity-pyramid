# Pyramid row analysis — deterministic off-chain reference

## Purpose

This package implements read-only analysis rules from catalog ideas 17–25:

- **Idea 17:** detect equal Pi digits at mirrored positions within one row.
- **Idea 18:** detect positions where the Pi and Phi digits are equal at the same slot.
- **Idea 19:** derive observations from the supplied canonical digit streams rather than maintaining hand-written pattern lists.
- **Ideas 20–25:** apply a versioned draft rarity policy to slot-level feature signals.

Implementation: `chain/x/pyramid/analysis`.

## Data mapping

- Coordinates are one-based.
- Row 1 contains one slot and uses the fixed integer digits Pi=3 and Phi=1.
- For rows 2 and later, `geometry.DecimalIndex(row, position)` selects the corresponding fractional digit.
- A mirror is calculated through `geometry.MirrorPosition`.
- Only the left member of each mirror pair is visited, so the center axis is not counted as a pair with itself.
- Returned positions and pairs are ordered by ascending position.

## API

```go
result, err := analysis.AnalyzeRow(row, piDigits, phiDigits)
```

The row result contains:
- `PositionCount`: the row width;
- `PiMirrorEqualPairs` and `PhiMirrorEqualPairs`: left/right positions and the matching digit;
- `PiPhiEqualPositions`: positions where Pi and Phi match.

`AnalyzeSlot` returns the slot's Pi/Phi digits, mirror position, feature signals, and a versioned rarity result.

The function validates each digit it reads and returns an error when the supplied digit streams do not cover the requested row. It rejects rows exceeding `MaxAnalyzedPositions` to bound CPU and memory work.

## Example

With Pi digits `141` and Phi digits `618`, row 2 maps to:

| Position | Pi | Phi | Pi mirror |
|---:|---:|---:|---|
| 1 | 1 | 6 | position 3 |
| 2 | 4 | 1 | axis |
| 3 | 1 | 8 | position 1 |

The analysis returns the Pi mirror pair (1,3) with digit 1 and no same-slot Pi/Phi matches.

## Rarity reference policy v1 (draft)

The current off-chain draft uses the previously discussed weights: PI_MIRROR +30, PHI_MIRROR +30, PI_PHI_MATCH +100, KNOWN_PATTERN +25, and AXIS_ANCHOR +10. A feature contributes at most once to an individual slot's score.

Tier thresholds are: ultra-rare ≥100, rare ≥50, notable ≥25, normal <25. The policy reports its version (`1`) with every result.

The known-pattern examples are the three-digit sequences 314, 141, and 618. The current draft treats a slot as matching when it belongs to a contiguous three-digit window in either canonical row-major Pi or Phi stream. The window may cross row boundaries. This is an explicit, reviewable interpretation of the examples, not a frozen consensus rule.

AXIS_ANCHOR means the geometric center (`position == row`). A transaction-hash lottery such as `hash(tx) mod 100 == 0` is a separate slot-assignment idea and remains blocked by ADR-0003.

The draft is off-chain only. It must not be used to mint rewards, determine ownership, alter consensus, or change the Genesis root. A future on-chain implementation requires a dedicated ADR, protocol versioning, deterministic cross-language vectors, and explicit approval.

## Explicit non-goals

This package is not a consensus module and writes no state. It does not:
- modify Genesis artifacts, leaf preimages, or the Genesis Merkle root;
- allocate or activate slots;
- treat the off-chain rarity score as consensus truth or use it for rewards/ownership;
- persist pattern registries;
- decide whether a pattern is economically valuable.

The off-chain draft covers ideas 20–25. Any on-chain activation, economic use, or consensus role remains open and requires a separate specification and explicit approval.

## Verification

The unit tests cover Pi/Phi mirrored equality, same-slot Pi/Phi equality, known-pattern windows, geometric axis anchors, score weights, tier boundaries, row-one integer digits, insufficient input, invalid decimal bytes, invalid rows, and the analysis-work limit.
