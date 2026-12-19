# Two-step English dictionary review V28

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine replay the original prediction and practice budget.

```sh
python -B ai_core.py role-exam paths --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

The report binds the V27 definition snapshot. Group numbers refer to
one-based candidate positions under each English term in V27. The first
step checks the phrase as an English noun, then optionally its last word.
It skips leading preposition fragments and checks simple comma-separated
adjectives against local entries. V27 stays reproducible.

The second step scans possible senses of that noun for explicit hypernyms
or leading definition phrases. Each endpoint needs an exact-case English
noun entry. Sense and gloss indices start at zero. Labels such as
definition-0 identify the gloss used. Repeated terms in a path are excluded.
Intermediate sense alignment is unknown. A path is a research question
and cannot establish a German translation or a transitive fact.

The read-only search allows 256 distinct lookups, ten entries per term,
24 intermediate senses per entry, five hypernyms and three glosses per
sense. Each group shows up to three paths. Check more, truncated_terms
and deferred_count before interpreting coverage. Counts refer to V27
candidate groups. Budget exhaustion can leave either step unresolved.
