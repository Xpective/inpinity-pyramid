# German semantic contrast V3

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from `chain/ai-engine` after both German practice rounds.

```sh
python -B ai_core.py contrast --semantic --word Flügel --sentence "Der Adler hebt den Flügel."
python -B ai_core.py contrast --semantic --word Flügel --sentence "Viele Vögel heben einen Flügel."
python -B ai_core.py contrast --semantic --word Flügel --sentence "Der Adler im Konzertsaal hebt den Flügel."
```

The report compares the current baseline and learned V2 answer with an
optional dictionary suggestion. It adds no lessons and leaves ask unchanged.
Keep reports local. They can contain source details, terms and lesson IDs.

V3 requires two observed meanings or more, at least two active contexts per
meaning, a repeated exclusive cue and matching dictionary sense IDs for all
observed meanings. Recall, conflicts and competing direct labels take precedence.
The query and cue may be connected by one German dictionary relation.

* From query neighbor to cue, accept form_of, synonyms or hypernyms.
* From cue to neighbor, accept listed forms, synonyms or hyponyms.

For example, if Adler lists Vogel as a hypernym and Vogel repeatedly supports
one meaning of Flügel, inspect the path, its source line and the lesson evidence.
The relation may apply to another sense of the neighbor. The report does not
resolve syntax, validate real-world truth or prove generalization.

A dictionary_hypothesis requires agreement among all matching paths and
direct learned hits. Check reason and missing_entries when suggestion is null.
A missing standalone neighbor entry can coexist with a listed form on the cue.
A changed or missing focus sense triggers review_dictionary_drift. Limits of
32 terms, 20 entries per term, 4096 emitted links and 64 paths return no
suggestion on overflow. The dictionary digest covers fetched evidence only.

The examples are development probes. Run `python -B -m unittest test_semantic_contrast`
for isolated SQLite fixtures. Evaluate separately on unseen labeled cases,
including distracting context, before considering any policy change.
