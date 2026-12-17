# Pyramid row analysis — deterministic off-chain reference

## Purpose

This package implements the first read-only analysis rules from catalog ideas 17–19:

- **Idea 17:** detect equal Pi digits at mirrored positions within one row.
- **Idea 18:** detect positions where the Pi and Phi digits are equal at the same slot.
- **Idea 19:** derive observations from the supplied canonical digit streams rather than maintaining hand-written pattern lists.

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

The result contains:
- `PositionCount`: the row width;
- `PiMirrorEqualPairs`: left/right positions and the matching Pi digit;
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

## Explicit non-goals

This package is not a consensus module and writes no state. It does not:
- modify Genesis artifacts, leaf preimages, or the Genesis Merkle root;
- allocate or activate slots;
- assign rarity points or rarity tiers;
- persist pattern registries;
- decide whether a pattern is economically valuable.

Ideas 20–25 (rarity weights and thresholds) remain open. Their values must not be inferred from this package or introduced into consensus without a separate specification and approval.

## Verification

The unit tests cover mirrored equality, same-slot Pi/Phi equality, the row-one integer digits, insufficient input, invalid decimal bytes, invalid rows, and the analysis-work limit.
