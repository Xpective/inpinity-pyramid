# Pyramid Relations V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 1e93496: owner reported 861 AI tests, 45 Explorer tests, both
index suites passing and full live check at height 4205. No user dictionary
contents stored in this document.

Indexed Pyramid discovery additionally reports longest contiguous shared
segments (minimum 3 slots, either direction) among representative samples
for displayed codes only. Identical, contained and partial chains are
distinguished. This does not enumerate overlaps among undisplayed paths.
Existing exact-geometry counts and pagination policy unchanged.

New explicit CLI: python -B ai_core.py pyramid-arithmetic --language de --digits 45
Uses verified first 30 Genesis rows and read-only numeric cache. Fixed
families: mirror pairs left to right excluding center, horizontal neighbors
left to right, vertical neighbors top to bottom at constant centered column.
Four ordered channel choices (Pi/Pi, Phi/Phi, Pi/Phi, Phi/Pi), five operations
(sum, absolute difference, product, concatenation in both orders), plus
whole-row Pi and Phi sums. 62 queries; count opportunities and hits, show
up to three examples per query. Values are decimal strings, so concatenation
preserves leading zero. Targets 1–4 ASCII digits. Dictionary lookup reuses
numeric-index, preserves sum/full-code distinction and reports partial
coverage. Queries overlap, including commutative operations, so hit counts
cannot be summed as independent events. No significance inference.
No self-generated searches, scheduling, learning writes, reward or chain
changes. No browser endpoint yet. V36 remains unchanged.

Six standalone tests and one integration test added; expected 868 AI tests
assuming no other changes. Local acceptance required. Future: zigzag paths,
column/diagonal aggregates, full path overlap search and preregistered
paired-shuffle controls before research hypotheses are admitted.
