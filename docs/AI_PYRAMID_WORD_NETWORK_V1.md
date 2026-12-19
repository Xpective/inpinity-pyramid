# Archived word network V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 2e088c6: owner confirmed 908 AI / 51 Explorer tests and letter
overlay Node test PASS, main synced 0/0. Three persisted pages from the
earlier 8baa042 run: 84 language/code hits among 192 examined.

Read-only CLI: python -B ai_core.py pyramid-word-network
Optional --languages de grc he (1–3 selected languages); --word Japan
filters compared pairs by NFC/casefold exact spelling. Select default
registered dictionary per language and its current index snapshot;
first two saved pages each, at most 384 language/source/code nodes.
Requires existing numeric indexes and register. No rescans or writes.
Old snapshots remain in the register but are not included here.

Recheck stored page hash and sample digits against loaded Genesis.
Separate numeric code equality, reversal, containment, reversed
containment; equal additive sums; contiguous shared physical segments
(minimum 3 slots) with same/opposite reading direction and digit
agreement. Each edge explicitly lacks semantic evidence. Same code
within one source groups alternative dictionary spellings into one node.
Cross-language is metadata, not a translation or etymology claim.
Counts can overlap; sort by shared segment length then code relationship
and cross-language status. Return up to 48 relations with their nodes
and provenance, exact word focus count, scope and report commitment.
No exhaustive all-path network, statistics, or linguistic inference.
No automatic learning, reward, or consensus changes.

Five new AI tests; expected 913 AI / 51 Explorer. Browser integration and
actual stored-page results remain to be verified locally.
