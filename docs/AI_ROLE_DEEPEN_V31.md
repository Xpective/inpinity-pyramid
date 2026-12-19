# Budgeted English definition review V31

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the original packet budget and prediction digest.

```sh
python -B ai_core.py role-exam deepen --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35 \
  --deep-limit 5 --deep-minutes 25
```

The V30 replay remains bound to the packet. Additional read-only checks
have a separate budget validated with Curiosity's bounds. Each selected
group costs five estimated review minutes. Zero minutes runs the baseline
only. Negation flags precede incomplete groups, competing cues and groups
without distinct cues. Existing exclusive cues break priority ties first.

One pass retrieves longer source glosses and revisits middle noun senses
including those without visible V28 endpoints. Empty ends on added senses
mean no inherited endpoints. Markers in the context and individual
readings are reported separately. Any marker still requires review.
An unchanged status does not establish that no new evidence was found.

Limits are 24 entries, 64 senses per entry, six glosses per sense and
4096 characters per gloss. Earlier candidate omissions remain outside
the replay. Counts of changed statuses measure diagnostic changes only.
No lessons, language links or review decisions are written.
