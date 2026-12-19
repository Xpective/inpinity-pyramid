# German syntax questions in Curiosity V8

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the V7 dictionaries and local lesson ledger.

```sh
python -B ai_core.py curiosity --syntax
python -B ai_core.py curiosity --syntax --word Maus --sentence "Der Grafiker benutzt eine Maus."
```

The first command uses the eight known V7 development probes. The second
uses one sentence. Both check relevant active lessons for dictionary gaps.
The opt-in report contains local text, including sentences in questions.
Keep the full output local. Default curiosity and integration stay unchanged.

V8 generates template questions for missing entries, word classes and
lookup limits, negation scope, ambiguous articles, unsupported structures
and missing role evidence. A conditional case reading is not a confirmed
role. Equal dictionary issues share a task. A negation marker never proves
that the described event occurred.

All tasks share the existing priority and ID order with lesson and link
reviews. Each syntax question costs five estimated review minutes. Conflicts
retain priority. The prefix stops at the first task outside the budget.
Use --minutes and --limit to control selection. syntax_candidates counts
all unique proposed syntax tasks before selection. A single query may
still return ordinary reviews.

No answer is collected. No dictionary entry, lesson, link, policy or
permission is added by these questions. The syntax report hash binds
the underlying V7 evidence. These probes are not an independent exam.
