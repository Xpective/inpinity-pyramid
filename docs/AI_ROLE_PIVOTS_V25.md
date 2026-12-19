# German role gaps and English noun candidates V25

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine replay the existing practice packet with its original
budget and the prediction digest recorded before grading.

```sh
python -B ai_core.py role-exam pivots --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

The V23 lookup and English probes use one local read transaction. The
report references V24 by digest. Each source gap retains its one-based
V23 position and German sense ID. Short presumed English glosses produce
search terms using the gloss bridge. A displayed gloss of 140 characters
may be incomplete and is skipped. A shared term gets one lookup.

Inspect each English noun's origin and zero-based sense index. Only
sense-level English synonyms and hypernyms appear. German back-listings
belong to the entry and cannot align senses. Terms with links count
distinct probes with at least one relation, regardless of field. No
German gaps are closed by this report. Empty results may reflect missing
English data, filtering or lack of links. Inspect deferred terms and
truncation flags. Limits are 32 terms, ten entries per term, twelve
senses per entry and five links per field per sense.

This stage never exports training data, verifies events or updates memory.
