# Review changes after deeper lookup V32

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Use the original packet budget and the same additional review budget as V31.

```sh
python -B ai_core.py role-exam gain --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35 \
  --deep-limit 5 --deep-minutes 25
```

The command replays V30 and V31 in the same read-only dictionary transaction.
The comparison adds no lookups. Report commitments, memory heads, ordered
groups and their starting statuses bind each comparison to its parents.

Each row describes one term, group and middle word. rows_with_more_data
counts rows with additional senses or longer origin text. It cannot count
extra gloss text on existing middle readings. Status changes count separately.
For example, completing a preview can expose a review candidate while
retaining exactly the same cues.

An exclusive cue is a token tied to a source, line and sense index.
Stable means identical nonempty sets. None means both sets were empty.
Added and lost describe strict set expansion and contraction. Shifted
means disjoint nonempty sets of supported readings. Mixed covers remaining
changes. A token can appear on both sides when it changes readings.
Newly competing means a transition from at most one supported reading to
several, even if a negation flag takes precedence. It signals ambiguity.

Marker locations refer to the origin context, a reading with exclusive cues,
or another reading. They do not determine negation scope. Limits and pending
human review still apply. The report measures visible differences only.
It cannot establish source independence, factual correctness, learning
or performance on new German sentences. No memory updates are made.
