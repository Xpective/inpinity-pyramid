# English noun phrase and component review V35

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run in chain/ai-engine with the V34 prediction pin and budgets.

```sh
python -B ai_core.py role-exam composition --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35 \
  --deep-limit 5 --deep-minutes 25 --queue-limit 12 --queue-minutes 60
```

Check phrases_sha256 against the equivalent V34 report. Only V34 noun
matches enter the comparison. skipped_windows carries forward the count
outside the V34 window budget. V35 reuses the same dictionary transaction
and checks the lookup cache, context digest and original character span.

The context is the English origin gloss. Exclude all phrase tokens and
report origin and middle terms separately as anchors. For remaining
content tokens compare the whole noun with the union of visible noun
readings of its distinct components. visible_phrase_only, shared and
visible_parts_only describe token overlap. Different component senses
can contribute to that union. Up to three matching senses per word
show source, line and zero-based index. There is no vote or sense choice.

Each lookup considers eight entries, 64 senses per entry, six glosses
per sense and 4096 characters per gloss. Missing noun evidence, scan
limits and inherited deep limits take precedence over negation review.
Any observed negative marker warrants review even in another reading.
Visible differences cannot prove idiomatic meaning, German translation,
source independence or improved performance. The command only reads
local data and leaves the queue, lessons and links unchanged.
