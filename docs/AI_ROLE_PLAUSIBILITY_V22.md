# German exercise review V22

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Use the original prediction digest and the same budget as the exported
[V21 packet](AI_ROLE_EXERCISES_V21.md). From chain/ai-engine run

```sh
python -B ai_core.py role-exam plausibility --exam-id trial01 --prediction-sha256 "$PPIN" --limit 3 --minutes 35
```

This read-only stage replays grading and planning, regenerates candidates,
and compares all contexts in order with the existing local practice file.
Missing or mismatched files stop review. Preserve the original baseline.
The report includes local exercise text and omits exam answers and notes.

V12 and V13 reasons accompany the subject, object, negation and pair
references. Conflict and drift flags take precedence. Review prompts use
the generator's template slots. A contrast requires context. A negated
action needs separate examination of the intended sense. Both directions
of a role swap require evidence. A proposed sense does not validate the
event. No general knowledge check, factual verification, lesson write
or training authorization occurs. The regular practice command remains
separate. Skip unresolved cases during manual review.
