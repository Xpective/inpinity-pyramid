# Conditional German sense comparison V12

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine run the following after the V6 role lessons and the
V9 part-of-speech review for Grafiker.

```sh
python -B ai_core.py contrast --role-meaning --word Maus --sentence "Die Maus benutzt der Grafiker."
python -B ai_core.py contrast --role-meaning --word Maus --sentence "Der Grafiker benutzt keine Maus."
```

[V11](AI_REVIEW_SEARCH_V11.md) supplies a conditional reading for the
query. A negation marker or unresolved case blocks a suggestion. The
comparison uses positive five-token lessons for the same German focus
and exact verb form. Lesson roles come from V7 without review overlays.
Only active labels count. Each distinct partner counts once. At least
two partners must support one label, including at least one with a
unique matching role under V7 assumptions. Compatible examples have
ambiguous case. Opposite roles are shown separately and contribute no vote.

These thresholds are design choices. The Informatiker example can
anchor an object reading while Programmiererin is only compatible.
Neither a profession nor a verb guarantees a particular sense. Partners
need not be independent sources. The report exposes lesson IDs and
labels for inspection. Known contexts and partners, competing evidence,
missing lesson entries and unresolved sense IDs can prevent transfer.

This diagnostic leaves Curiosity questions open. It writes no lessons
or reviews and does not check external citations. Reports can include
local terms. The examples are development checks. Independent testing
should include misleading verbs and genuine counterexamples.
