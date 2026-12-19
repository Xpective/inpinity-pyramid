# German case diagnostics V7

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the local dictionary.

```sh
python -B ai_core.py contrast --syntax
python -B ai_core.py contrast --syntax --word Maus --sentence "Die Maus jagt der Hund."
```

The default comparison runs eight development probes and checks active
five-word lessons for the same focus and verb surfaces. The single-query
mode accepts another focus and sentence. Each row keeps the V6 positional
result separate from possible grammatical readings. The diagnostic adds
no new sense prediction and changes no lessons or policies.

Assume a singular active clause containing a nominative and an accusative
noun phrase. For each ordering, check whether the articles permit those
cases. Under this assumption both "Der Hund jagt die Maus" and "Die Maus
jagt der Hund" put Hund in the subject role. With two feminine articles,
both orders may survive. A unique reading is conditional on the assumption.
Gender agreement, verb valency, dative, passive voice and plausibility are
outside this test. Negative determiners and optional nicht after the verb
are marked without inferring negation scope or an event.

Inspect issues for missing_entry, missing_pos or entry_limit. Each carries
the term and expected and observed parts of speech. Lesson checks describe
lexical and structural coverage only. They are capped at 128 contexts.
Results contain local sentences and training vocabulary. Keep them private.
