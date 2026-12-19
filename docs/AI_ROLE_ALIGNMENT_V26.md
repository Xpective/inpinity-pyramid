# German and English sense comparison V26

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run in chain/ai-engine using the original packet budget and prediction digest.

```sh
python -B ai_core.py role-exam alignment --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

The report binds the replayed V25 report and checks its V24 parent.
German positions start at one. English indices start at zero and refer
to a specific source and line. Counts cover each German sense and term
pair, with one no_term count for each sense lacking a probe.

A short qualifier in a gloss such as mouse (animal) must match an English
sense hypernym exactly after normalization. Only groups with a requested
field are considered. Entry back-listings provide context only. Shared
qualifiers and multiple matches require disambiguation. A single visible
overlap prompts review. No relation is transferred to German.

Within each English entry the same displayed glosses and links form one
review group. All indices remain available via V25. Grouping cannot
establish identical meanings or independent support. Truncation may
hide alternatives. Missing matches leave the question open.
