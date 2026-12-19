# Learning Center V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Initial executable scaffolding for L04–L12 and M02: alphabet profiles, transliteration lookup, annotated morphology, root families, glosses, token lookup, exercises, exact-answer evaluation, typed graph edges and provenance. Run from chain/ai-engine:

    PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v
    PYTHONDONTWRITEBYTECODE=1 python3 learning_center.py

Optional --answers accepts a JSON object mapping task IDs to string answers. Optional --memory stores the report as a hypothesis in the existing local SQLite ledger. Four editorial seed entries are explicitly unreviewed, not a sourced corpus. Transliteration is not IPA or speech. Grammar is lookup only; no automatic etymology or neural training. Evaluation is a deterministic exercise scorer, not held-out model evaluation. Graph edges are local records, not verified claims. Sentence exercise helper is not yet included in the default curriculum. Future work: licensed corpora, source citations, train/test separation, phonetic models, model training, UKEE integration and authorized chain commitments. No consensus or Genesis changes. New tests pending execution.
