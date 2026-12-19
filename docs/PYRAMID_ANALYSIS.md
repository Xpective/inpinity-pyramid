# Pyramid row analysis — deterministic off-chain reference

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

## Purpose

The `analysis` package provides general mathematical observations over the canonical Pi/Phi digit streams. It implements the read-only analysis ideas:

- **Idea 17:** detect equal Pi digits at mirrored positions within one row.
- **Idea 18:** detect positions where Pi and Phi digits are equal at the same slot.
- **Idea 19:** derive observations from canonical digit data rather than treating hand-maintained pattern lists as mathematical truth.

Implementation: `chain/x/pyramid/analysis`.

Rarity scoring is deliberately not part of this package. The separate, versioned off-chain implementation is documented in [Rarity Specification v0.1](rarity/v0.1.md) and implemented in `chain/x/pyramid/rarity`.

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

The function validates each digit it reads and returns an error when the supplied digit streams do not cover the requested row. It rejects rows exceeding `MaxAnalyzedPositions` to bound CPU and memory work.

## Example

With Pi digits `141` and Phi digits `618`, row 2 maps to:

| Position | Pi | Phi | Pi mirror |
|---:|---:|---:|---|
| 1 | 1 | 6 | position 3 |
| 2 | 4 | 1 | axis |
| 3 | 1 | 8 | position 1 |

The analysis returns the Pi mirror pair (1,3) with digit 1 and no same-slot Pi/Phi matches.

## Non-goals

This package:

- does not calculate rarity scores, tiers, or known-pattern flags;
- does not persist keeper state or assign/activate slots;
- does not participate in consensus;
- does not modify Genesis artifacts, leaf preimages, or the Genesis Merkle root.

## Verification

The unit tests cover Pi and Phi mirrored equality, same-slot Pi/Phi equality, row-one integer digits, insufficient input, invalid decimal bytes, invalid rows, and the analysis-work limit.
