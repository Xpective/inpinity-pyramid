# Indexed Pyramid V1

Baseline 5851228: local operator reported successful index lookup and
10,000 rows scanned each for Greek and Hebrew (9,867 and 9,647 indexed).
Full local suite output for this baseline was not supplied.

Read-only CLI join of numeric-index/index.sqlite, original dictionaries.sqlite
and the verified 30-row Genesis prefix. Reuses V1 cache, Lab bitset counts
and V2 physical geometry; no migration or changes to V36. Discovery
scans a lexicographic page of up to 1000 distinct cached full letter codes
(4–24 digits), not additive sums, with 30 path variants each. Counts refer
to cached rows, not unique words or independent observations. Display
up to 24 matched codes, longer first; per code up to 12 original source
lines revalidated against current word and encoder, grouped as in V2.
Truncation is explicit. Geometry computed only for displayed codes.
Target mode checks all 30 variants and uses existing numeric-index lookup
(first 100 matches, sums and digits labeled separately).

Continuation requires --after-code and --snapshot from previous report.
Snapshot binds source metadata, index progress and prefix; not a full
index-content integrity proof. Restart if index progress changes. Partial
index coverage is explicit. Cache assumes immutable registered sources.
No independent source verification, statistical inference, external access,
knowledge admission, reward or chain change.

From chain/ai-engine:
  python -B ai_core.py indexed-pyramid --language de
  python -B ai_core.py indexed-pyramid --language grc --digits 888
Continue with same language/source, --after-code NEXT --snapshot HASH.
No new web endpoint. Five tests added in test_indexed_pyramid.
Expected AI suite 860 if no other changes; local acceptance required.
Next: explicit mirror/arithmetic research families with fixed budgets and
separate statistical controls, then reviewed research questions.
