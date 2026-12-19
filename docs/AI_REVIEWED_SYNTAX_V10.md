# Conditional syntax questions V10

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine, after the [V9 review](AI_SYNTAX_REVIEW_V9.md) for
the first sentence, compare the ordinary queue with the conditional queue.

```sh
python -B ai_core.py curiosity --syntax --word Maus --sentence "Die Maus benutzt der Grafiker." --limit 3
python -B ai_core.py curiosity --syntax --reviewed-from "Der Grafiker benutzt eine Maus." --word Maus --sentence "Die Maus benutzt der Grafiker." --limit 3
```

Supply the exact reviewed text and the same focus word. Both queries run
in one read-only dictionary transaction. The tool replays the V9 ledger
and checks the original evidence against the current V7 report. A change
in lessons or relevant dictionary evidence can require a fresh review.

Only a matching missing-entry question can transfer a word class. The
latest answers per source must agree with the requested class. A contrary
or uncertain latest answer for that question elsewhere blocks reuse.
Subject choices apply only to the same query. Notes remain open for review.

Inspect review.checks, original and conditional_replay. With an applicable
noun review, Grafiker becomes the conditional subject and Maus the object.
This analysis leaves the meaning of Maus open. V8 regenerates questions
under the same budget, preserving lesson issues and ordinary candidates.
New conditional questions are prompts for human review. V9 still presents
only original questions. A low limit may select an unrelated higher priority task.

The report may contain local text. The command does not verify citations,
activate behavior, edit dictionaries or write review events. Default
Curiosity and integration remain unchanged. No independent exam is implied.
