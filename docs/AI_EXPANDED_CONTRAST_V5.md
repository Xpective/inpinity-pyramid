# German noun comparison V5

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with both dictionaries present.

```sh
python -B ai_core.py contrast --expanded
python -B ai_core.py contrast --expanded --word Bank --sentence "Die Bank gewährt ein Darlehen."
```

The first command compares V4 and V5 on twelve known development queries
in one read transaction. Counts describe suggestions only. Added and lost
count transitions between a suggestion and no suggestion. Changed counts
different suggested label IDs where both versions suggested a meaning.
A recall or conflict is not scored as a suggestion. The report lists each
distinct route once per relation type. Use the second command for both
full traces, including repeated dictionary links. Keep these reports local.

V5 extends the English gloss filter for German nouns. It accepts short
lists of two or three lowercase single words and a leading noun followed
by "or anything ..." or "or something ..." with a description.
English noun entries must exist for both endpoints. Directed V4 relations
are still checked. A shared English word is eligible only when exactly one
side used an expanded rule. Its English entry proves lexical availability
only. The shared sense remains unverified. Ambiguous words and incidental
mentions can still mislead this heuristic. Direct and dictionary conflicts
block a suggestion. No syntax analysis or general association is inferred.

Use independent labeled cases before making any accuracy claim. These
commands do not teach lessons, activate policies or change ask.
