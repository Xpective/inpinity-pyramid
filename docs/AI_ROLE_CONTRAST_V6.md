# German word position probes V6

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine run the comparison before and after optional practice.

```sh
python -B ai_core.py contrast --roles
python -B ai_core.py practice --file datasets/practice_roles_de_v6.json
python -B ai_core.py contrast --roles --word Maus --sentence "Die Katze jagt eine Maus."
```

The practice command above previews four unlabeled training cases. Reviewing
each eligible case with its current plan hash and confirming a dictionary
sense adds a real local lesson. This can change baseline and V2 predictions.
Refresh the plan after each save. The comparison itself teaches nothing.

V6 considers five words in the order article, noun, verb, article, noun.
It checks German dictionary parts of speech and compares the focus position
before or after the exact verb surface. The other noun must be new for that
position and verb. Two distinct other noun surfaces must already agree on
the sense in active lessons. Multiple sources on one sentence cannot satisfy
this requirement. The V5 eligibility and conflict checks remain in force.
Known words in the query supporting another learned meaning veto a suggestion.
The limits are 128 focus contexts and 20 entries per lookup.

The four development cases compare two verbs, reversed order and a negative
determiner. The V2 answer flag helps identify where a verb alone transfers.
An unsupported frame can also indicate missing dictionary parts of speech.
A reversed example may have the same valid sense. Abstention means insufficient
positional support. German word order alone does not establish grammatical
roles, and different noun forms may represent one lemma. This is a separate
diagnostic with no activation, no general syntax claim and no independent exam.
Keep detailed evidence and lesson identifiers local.
