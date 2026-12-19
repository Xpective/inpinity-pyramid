# Local role exam analysis V19

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine use an existing [V18 exam](AI_ROLE_EXAM_V18.md)
and the prediction digest retained before grading.

```sh
python -B ai_core.py role-exam analyze --exam-id trial01 --prediction-sha256 "$PPIN"
```

Analysis repeats the same pinned grading and examiner checks. It returns
the original grade digest and counts plus mutually exclusive groups sorted
by descending count. Cases are one-based positions in the question file.
The output omits sentences, labels, reviewer names and rationales.

When V12 abstains, its reason explains the missed answer or expected
abstention. When V13 removes a proposal, the group records the filter
reason and whether the rubric marks the removed answer right or wrong.
Retained answers are classified as correct or wrong. A matching abstention
does not establish that the model recognized ambiguity. Counts describe
this packet only. Questions are fixed prompts for manual follow-up with
fresh examples. Keep the exam separate from training. No threshold,
lesson, review, prediction file or activation state changes.
