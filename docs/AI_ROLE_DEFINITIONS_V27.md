# English definition review V27

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine replay the original prediction and practice budget.

```sh
python -B ai_core.py role-exam definitions --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

The read-only stage binds V26 and checks the V25 English lookup digests
in the same dictionary transaction. It examines up to ten entries per
term, 64 senses per entry and three glosses per sense, including senses
without explicit links. Only exact-case English noun headwords qualify.
The truncation flag covers those scan limits. Previews show 140 characters.

The heuristic captures short article-led phrases at definition openings.
It may miss paraphrases or capture modifiers. An exact V26 qualifier
overlap flags a possible reading for human review. Incidental mentions,
entry translations and duplicate definitions add no votes. Identical full
glosses within one entry share zero-based [sense, gloss] references.
German positions remain one-based. Candidates leave all stored claims,
word senses and training data unchanged.
