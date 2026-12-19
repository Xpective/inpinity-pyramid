# German role relation review V23

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine use the original prediction digest and export budget.

```sh
python -B ai_core.py role-exam relations --exam-id trial01 --prediction-sha256 "$PPIN" --limit 3 --minutes 35
```

This command replays [V22](AI_ROLE_PLAUSIBILITY_V22.md) against the saved
practice packet. Compare plausibility_sha256 with the V22 report digest.
The link head binds the separate local graph snapshot.

Vocabulary lists German noun senses with source, line and existing sense
IDs. Only sense-level single-word hypernyms and synonyms are shown.
No entry-wide relation is assigned to a sense. Glosses are short excerpts.
Limits are 20 entries, 12 senses per entry and six unique targets per
field. Missing relations are inconclusive. No sense is selected.

For the V21 templates, local graph lookup uses active German-to-German
edges, normalized ordered endpoints and the exact predicate jagt or
benutzt. Only equal sentence text contributes to local_support,
local_denial or contested. Up to eight version numbers are shown.
General and reverse counts are informational and may include denials.
Negated cases require separate review. Local assertions have no verified
truth status. No dictionary relation establishes a real-world event.
The command neither writes claims nor trains on the packet.
