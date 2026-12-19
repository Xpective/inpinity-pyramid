# Knowledge integrity and learning cycles

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

D08/D09/D10/D12 incremental implementation. Historical page index uses a separate SQLite database; page text remains unreviewed and search is literal, not a headword parser. Merkle checkpoint commits ordered source rows followed by ordered entry rows, using SHA-256 domain bytes 00/01 and recursive largest-power-of-two splitting; empty root SHA-256(empty). O(log n) accumulator memory. No inclusion proof API or consensus compatibility claim. Learning cycle persists full model artifacts and evaluation reports by report commitment; bounded alphabetical sample, deterministic split, no semantic training or automatic scheduler. Report includes floating-point evaluation, not a consensus encoding. Do not run checkpoint or training until corpus import completes. No changes to running importer, Genesis or chain state. Tests pending local execution.

From chain/ai-engine:
    python -m knowledge.historical_index --db "$HOME/.inpinity-ai/historical.sqlite" --import-pages "$HOME/.inpinity-ai/library/extracted/schade-band-1.jsonl" --import-pages "$HOME/.inpinity-ai/library/extracted/schade-band-2.jsonl"
    python knowledge_checkpoint.py --db "$HOME/.inpinity-ai/dictionaries.sqlite"
    python learning_cycle.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --output "$HOME/.inpinity-ai/models"
