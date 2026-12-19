# Pyramid Patterns V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 729132c: operator reported 868 AI tests PASS, six Relations and
seven Indexed Pyramid tests PASS, arithmetic CLI and displayed overlap
research PASS. New standalone module, no change to existing search layouts,
research hashes, 62 arithmetic queries or V36.

Fixed alternating diagonals: in centered column coordinates move one row
down and alternate +1/-1 or -1/+1 according to absolute source-row parity.
Start where predecessor is absent. Each of the two layouts partitions the
first 30 rows, including singleton paths. Exact contiguous windows in each
maximal path, no jumps or row wrapping; Pi/Phi/hybrid and both directions.
12 descriptive exact queries, existing bitset masks with representative
samples checked against observed counts. Three additional straight families
(vertical, left, right) aggregate the sum of each full maximal path of length
at least two, separately for Pi and Phi, no hybrid sums. Six aggregate
queries. 18 total. Show counts and up to three examples per query; all
coordinates canonical, 1-based. No implication of independent tests.
Preserve decimal strings including leading zeros in exact patterns;
aggregate sums use canonical decimal representation.

Explicit operator CLI, reuses local numeric index and verified Genesis
prefix: python -B ai_core.py pyramid-patterns --language grc --digits 888
Read-only dictionary lookup labels sum vs full-code matches; index may
be partial. No learning, source verification, wallet, network, consensus
changes or rewards. No claims of significance. Six unit tests plus one
integration test, expected 875 total AI tests, pending local acceptance.

Next: fixed target families and paired slot-permutation controls with
multiple-test correction, distinguish exploratory targets from independent
confirmation; human-reviewed research questions with explicit evidence.
No automatic promotion of research to semantic knowledge.
