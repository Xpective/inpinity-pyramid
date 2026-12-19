# English phrase review V34

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine replay the original settings.

```sh
python -B ai_core.py role-exam phrases --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35 \
  --deep-limit 5 --deep-minutes 25 --queue-limit 12 --queue-minutes 60
```

Compare priority_sha256 with V33. Only selected role tasks are inspected.
V31 supplies the same bounded origin context in memory. The lookup shares
its read-only dictionary transaction. No context file is accepted.

Windows contain two or three adjacent ASCII words separated by whitespace.
Offsets are zero-based with exclusive ends in the original gloss. Repeated
phrases use their first occurrence. Priority goes to windows containing
exclusive cues from different middle readings, then more distinct cues,
then shorter cue windows and earlier positions. Each task checks at most
12 distinct windows. skipped counts the remainder.

Each English lookup checks up to eight entries for the exact lowercase noun
headword. Findings include noun matches, cross-reading windows even on a
miss, and truncated searches. Counts are per task and phrase. Lookups are
cached across tasks. A noun entry does not resolve competing senses, prove
a translation or independently verify the source. Flags and limits survive.
Queue minutes still estimate human review. No task is executed or promoted.
