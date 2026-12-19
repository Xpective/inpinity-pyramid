# English sense continuity review V30

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the saved prediction digest and V21 budget.

```sh
python -B ai_core.py role-exam continuity --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

The read-only stage compares V27 previews for V29 flagged middle terms
against the referenced V28 English senses in one dictionary snapshot.
It uses the referenced definition or up to three glosses for hypernyms.
Group positions are one-based. Sense indices are zero-based. The report
binds V29 and the dictionary lookups. Counts cover source groups.

Only exact lowercase ASCII word overlaps outside the starting and middle
terms and stop list contribute. Shared tokens do not distinguish senses.
A single reading with exclusive tokens gets review_overlap. Multiple
readings with exclusive tokens get competing_cues. Missing or limited
evidence takes precedence, followed by selected negation markers.

This heuristic cannot establish equivalence or contradiction. Unseen
senses, paraphrases, morphology and incidental words can affect results.
No claim, translation or lesson is written.
