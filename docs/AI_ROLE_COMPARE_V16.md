# Comparing local role answers V16

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine, supply two to twelve distinct original sentences.
The V15 ledger identifies queries by hash, so use the exact word and spelling.

```sh
python -B ai_core.py role-compare --word Maus \
  --sentence "Der Grafiker benutzt eine Maus." \
  --sentence "Der Lehrer benutzt eine Maus." \
  --sentence "Die Maus benutzt der Grafiker."
```

This command replays [V15](AI_ROLE_REVIEW_V15.md) previews with one lesson
state, one read per review ledger and one dictionary transaction. Each
numbered row includes the preview digest. The report omits free notes and
reviewer names but contains local terms and linkable hashes. Keep it private.

Groups use the verb form and the grammatical role of the focus word.
Only current agreed single cues count as support or opposition. Open rows,
uncertain choices, subject declarations and free notes contribute no votes.
A repeated partner counts once even across different word orders.
Two supporting partners with a common role label yield repeated_support.
Opposition or competing labels yield counterevidence. Stale or conflicting
reviews require review of their group. When no current role proposal allows
assignment, such reviews block all groups in this request.

Counts cover only the selected queries. Cue contexts use unique sets of
lesson IDs, with repeated uses counted separately. Role lesson IDs and
reviewer names are counted separately across support and opposition.
Repeated support can come from one person and the same underlying lessons.
It establishes neither independence nor accuracy. No answer is transferred,
no lesson is written and no prediction is activated.
