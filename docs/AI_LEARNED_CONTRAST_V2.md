# Learned German contrast V2

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine:

    python -B ai_core.py contrast --learned
    python -B ai_core.py contrast --learned --word Bank
    python -B ai_core.py contrast --learned --word Bank --sentence "Am Rand des Parks steht eine Bank."
    python -B ai_core.py practice --file datasets/practice_de_v2.json

Inspect the packet locally. Review one eligible row using the displayed plan pin:

    python -B ai_core.py practice --file datasets/practice_de_v2.json --review 1 --plan-sha256 PLAN_PIN --source personal-review

Refresh the plan after each save. The second packet is authored training
material with intentional token repetitions. Review all dictionary choices.
Keep private reports outside Git. Only practice review with confirmation
writes a lesson. Use the existing dialog with the same source to correct one.

## Evidence and limits

The diagnostic rebuilds a German token index from active sense lessons.
A normalized sentence counts once per focus word regardless of repeated tokens
or agreeing sources. Changed labels replace prior evidence on replay.
Article and stop lists are curated. No V1 cue groups, dictionary lookups,
practice IDs, development labels or external data participate in prediction.
Exact recall and exact conflicts retain the baseline behavior.

For transfer, require two or more labels with at least two distinct contexts
each. A conflict anywhere for this focus blocks transfer. Shared tokens are
ignored. At least one exclusive token must recur in two contexts. Any exclusive
hit for a competing label, even from a single sentence, vetoes the answer.
The summary flag transfer_possible means at least one label has such a cue.
It says nothing about accuracy or coverage of every label. Missing counts only
cover observed labels. Inspect the per-word evidence to see supporting IDs.

This literal token method misses synonyms and inflections. Spurious correlations
and erroneous consistent labels remain possible. Repetition does not establish
independent sources. This is a local comparison without policy activation,
competence grades or automatic writes. Independent evaluation remains open.
