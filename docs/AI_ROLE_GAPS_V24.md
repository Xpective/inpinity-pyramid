# German role evidence gaps V24

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the prediction digest saved before grading.
Use the same budget as the exported V21 packet.

```sh
python -B ai_core.py role-exam gaps --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

This read-only stage replays the verified workflow through V23 and binds
the output to the relations digest and current lesson and graph heads.
Each word lists its exercise numbers. Positions in missing.hypernyms and
missing.synonyms start at 1 within that word's V23 senses array. Use the
matching relations report to resolve them to sense IDs. Identical glosses
can have different IDs. Counts cover only visible senses and filtered
German targets. Check truncated results and empty lookups separately.

Events are ordered by review priority and then case number. Direction
shows the grammatical triple. Always read negated alongside it.
A negated case can also lack an exact claim. General and reverse claims
never fill an exact gap. Even an exact local assertion needs source
review. Absence of a claim leaves the event undecided.

The report includes local words and case numbers. It creates no claims,
labels or training data and provides no independent assessment.
