# M02/P08 — multidirectional numeric controls

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run python -B alignment_paths_lab.py from chain/ai-engine. The CLI verifies
the seven local S09 report commitments, ordered batch, numeric V1 report
and genesis prefix before writing a separate report under ~/.inpinity-ai/alignment-paths.
The pinned V1 parent is 4e66899c1dc23f4d76137e76bc2efdacac1aa4e721b6fc8f8bb5f575482fcd3f.
Each v1_query indexes its zero-based results array. V1 documents the word
encodings, source options and reading directions.

The same 900 physical slots in 30 rows are partitioned into horizontal,
center-aligned vertical and two diagonal path families. Moving down one row
changes the centered column by 0, -1 or +1 for vertical, left or right.
Reversing the target gives the reverse count on each path. Packed bit masks
exclude starts crossing path boundaries. Every count is checked against the
original search iterator, with up to three examples stored per query.
The row counts must also reproduce V1. with_hits counts queries with at
least one match, not independent observations or distinct physical locations.

Each shuffle preserves the digit pair at each sampled index and applies the
same shuffled board to all four layouts. Seed 1, 29999 shuffles. The family
contains 4 x 336 = 1344 comparisons including duplicate targets. V1's
9999 controls would impose a minimum adjusted p of 0.1344 here. With 29999,
the minimum is 0.0448. Only zero exceedances can pass the 0.05 threshold,
so resolution near the cutoff remains limited. The adjusted upper-tail
estimate is min(1,1344*(1+controls_at_least_observed)/30000).
This exploratory test assumes exchangeability of paired slots and does
not adjust for other experiments or past selection. It supports no inference
about semantic equivalence, ancestry or non-randomness of mathematical constants.

Reference run from the reconstructed V1 artifact yielded 152 horizontal,
146 vertical, 153 left and 153 right queries with hits. None passed the
adjusted threshold. Expected commitment
dcdd0fbe26176dd745b295241c266d98a3a3f41c7e8840fe56da357c545cf893.
