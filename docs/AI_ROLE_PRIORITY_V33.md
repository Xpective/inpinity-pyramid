# Joint Curiosity review V33

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine, reuse the exam prediction and packet settings.

```sh
python -B ai_core.py role-exam prioritize --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35 \
  --deep-limit 5 --deep-minutes 25 --queue-limit 12 --queue-minutes 60
```

The packet and deep budgets reproduce the V32 input. Compare gain_sha256
with the corresponding gain report. Only selected V32 groups enter this
queue. deferred_before_gain counts the groups outside that selection.
deferred_count counts unscheduled candidates in the combined queue.

The queue defaults to 12 tasks and 60 estimated human minutes. It uses
the existing Curiosity priority order, stable ID tie-break and prefix
selection. If the next task exceeds the remaining time, selection stops.
Zero queue minutes returns counts only. Unused minutes are possible.

| First applicable role rule | Priority | Minutes |
| --- | ---: | ---: |
| Lost exclusive cue, including shifts | 74 | 10 |
| Newly competing or competing status | 73 | 10 |
| Negation marker or negation status | 72 | 5 |
| Reviewable overlap | 65 | 5 |
| Incomplete comparison | 61 | 5 |
| Request independent example | 55 | 10 |

Each group contributes once. Marker flags and questions survive higher
priority classification. Integrity and inference reviews retain precedence.
These weights are planning assumptions. They do not measure correctness.
An external example request makes no network call. Terms and cues are
local review data. No learning, approval, activation or scheduled action
occurs. Default Curiosity and integration reports remain unchanged.
