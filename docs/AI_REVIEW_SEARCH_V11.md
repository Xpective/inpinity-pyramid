# Local syntax review search V11

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

After a [V9](AI_SYNTAX_REVIEW_V9.md) review, run from chain/ai-engine.

```sh
python -B ai_core.py curiosity --syntax --auto-review --word Maus --sentence "Die Maus benutzt der Grafiker." --limit 3
```

Search compares the exact focus word and candidate sentence against the
stored query digest. Candidate texts come from the target itself, V7
development probes and active German sense lessons for the same focus.
Only matching question IDs trigger replay. A probe supplies text only.
It cannot provide an answer. Missing text is counted in review.search.unavailable.
Use [V10](AI_REVIEWED_SYNTAX_V10.md) with the exact original sentence
when necessary. The two lookup flags are mutually exclusive.

Up to 12 matching queries are inspected in deterministic order in one
dictionary transaction. See review.search.deferred for the remainder.
Each question uses the first applicable V10 replay. The full ledger
still participates in conflict checks. Stale evidence, uncertainty and
conflicts cannot justify transfer. Subject declarations stay local to
their exact query. The resulting questions share the usual task budget.

Inspect review.checks for origin and applied, and review.search.inspected
for individual evidence hashes. The command keeps no additional sentence
index on disk. Reports can include local text. Citations remain unverified.
This opt-in diagnostic leaves ordinary predictions and integration unchanged.
It is a development check, not an independent evaluation.
