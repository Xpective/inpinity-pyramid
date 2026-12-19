# Local syntax reviews V9

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine. Preview first. The second command prompts for
one answer, a locator or rationale and explicit confirmation.

```sh
python -B ai_core.py syntax-review --word Maus --sentence "Der Grafiker benutzt eine Maus."
python -B ai_core.py syntax-review --word Maus --sentence "Der Grafiker benutzt eine Maus." --source reviewer
python -B ai_core.py syntax-review --word Maus --sentence "Der Grafiker benutzt eine Maus." --history
```

This command regenerates V8 questions for the exact query, independently
of queue selection. It omits dictionary problems from unrelated lessons.
Each confirmed answer appends a local plaintext event to
learning-core/syntax-reviews.sqlite under the AI home directory. Back up
that file separately. History shows versions scoped to this query. The head
and version cover all queries. Replay checks the hash chain, but detecting
truncation requires comparing against a separately retained head.

Each named reviewer has one latest answer per question scope. Repeating
the same active record is a no-op. Different answers block conditional
use. Changed V7 report hashes, including changes to the lesson head,
require rechecking. A reviewer name and a locator are declarations.
The program does not authenticate people or verify external sources.

Only a missing entry with an agreed part of speech can supplement the
in-memory V7 check for this sentence. A chosen subject filters the possible
readings for this report. Uncertainty, other dictionary issues, role examples,
negation and structural notes do not change the analysis. Different note
texts are flagged for review even if semantically equivalent.

The original result remains visible. This does not update dictionary data,
lessons, links, default predictions, Curiosity tasks or integration snapshots.
The review report is local and can contain private text and citations.
