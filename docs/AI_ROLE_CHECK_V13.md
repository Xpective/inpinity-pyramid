# German role sensitivity V13

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine after the [V12](AI_ROLE_MEANING_V12.md) checks.

```sh
python -B ai_core.py contrast --role-check --word Maus --sentence "Der Arzt benutzt eine Maus."
python -B ai_core.py contrast --role-check --word Maus --sentence "Der Arzt benutzt eine Maus." --cue Zeiger
python -B ai_core.py contrast --role-check --word Maus --sentence "Der Arzt benutzt eine Maus." --cue Schrank
```

The report preserves the original V12 proposal separately. V13 never
overrides an abstention. For each distinct supporting partner it omits
that partner's entire contribution to the V12 count thresholds. It does
not retrain, remove ledger entries or recompute all upstream components.
With exactly two partners both trials fail. This happens for both verb
groups in the Mac development set. The test measures dependence on counts,
not whether a given profession makes a particular meaning likely.

Without a cue V13 withholds sensitive proposals. An optional single
additional word simulates context supplied by a human. V2 must associate
it exclusively with one label. At least two normalized active contexts
must remain after excluding role evidence and sentences containing the
same verb token. Only agreement retains the hypothesis. Opposing cues
trigger abstention and never switch the answer. Shared, unknown and
insufficient cues also withhold a proposal. These thresholds are design
choices. Distinct contexts can share a source. Cue relevance and sources
remain unverified. A cupboard could contain an input device.

This local diagnostic can expose text and lesson IDs. It changes no
lessons, reviews, default predictions or integration decisions. Use separate
unseen cases with expected labels and abstention criteria for evaluation.
