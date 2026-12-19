# German contrast via English noun glosses

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine run the following local development probes.

```sh
python -B ai_core.py contrast --pivot --word Flügel --sentence "Der Adler hebt den Flügel."
python -B ai_core.py contrast --pivot --word Flügel --sentence "Der Adler im Konzertsaal hebt den Flügel."
python -B ai_core.py contrast --pivot --word Flügel --sentence "Viele Vögel heben einen Flügel."
```

V4 reads V3 and the English dictionary within the same SQLite read transaction.
It preserves V3 recall, conflicts, drift and eligibility checks. Only German
noun senses with a lowercase one-word English gloss, optionally preceded by
an article, contribute English terms. Both terms must have English noun
entries. The query noun may list the cue as a hypernym, the cue may list the
query noun as a hyponym, or a narrow English definition pattern may put the
cue at the head of the definition. A regular plural s is allowed. Substrings,
shared topics and arbitrary mentions do not establish this relation.

Inspect checked, missing_english and english_samples when a path is absent.
Samples show at most two short gloss excerpts per term. Questions are local
review prompts only. A pivot_hypothesis carries both German origins, an
English relation and the supporting lessons. Competing labels across V2,
V3 and V4 veto a suggestion. Without a pivot path, any V3 suggestion stays
visible with its original reason. Paths are traces, never independent votes.
The V3 report hash binds the original comparison.

The limits are 32 English terms, 20 entries per term, 256 gloss pairs and
32 pivot paths. Overflow suppresses the suggestion. The report can contain
private terms and lesson identifiers. Keep it local.

This heuristic does not disambiguate names, metaphors, heraldry, negation
or syntactic attachment. Entry-level links may refer to a different sense.
No training, activation or independent competence evaluation takes place.
Run python -B -m unittest test_pivot_contrast for synthetic regression cases.
