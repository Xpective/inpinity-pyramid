# Local role question answers V15

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine. Inspect the question before recording an observation.

```sh
python -B ai_core.py role-review --word Maus --sentence "Der Grafiker benutzt eine Maus."
python -B ai_core.py role-review --word Maus --sentence "Der Grafiker benutzt eine Maus." --source reviewer
python -B ai_core.py role-review --word Maus --sentence "Der Grafiker benutzt eine Maus." --history
```

Choose the number displayed for a real contextual observation, both,
neither or unclear. Enter at the answer prompt cancels. Provide a short
rationale and type ja to save. The answer and rationale are plaintext in
learning-core/role-reviews.sqlite under the AI home directory. Back up
this file separately. Query hashes are not anonymous. History is scoped
to the exact word and sentence. Version and head cover the whole store.

V15 reconstructs the [V14 question](AI_ROLE_QUESTIONS_V14.md). An agreed
single cue is rechecked through V13. Opposing evidence cannot reverse
a prediction. Multiple, absent or uncertain cues yield no suggestion.
A subject selection records only the declared reading. Negation answers,
additional examples and free context are notes. A missing partner or
unambiguous role triggers a request for a further example.

Each named reviewer has one latest record per query. Identical active
records are skipped. Changed evidence requires rechecking. Disagreement
blocks reuse. The local ledger checks replay consistency. It cannot
authenticate reviewers, verify observations or detect truncation without
an externally retained head. The command does not create lessons, alter
default predictions or close questions outside role-review.
