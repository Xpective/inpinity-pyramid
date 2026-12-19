# Source-linked sense graph V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

E07.1/E07.2/E08.1, L06/L07/L08 and C03: distinct source senses, morphological forms and pronunciation records with deterministic identifiers and provenance. Homographs remain separate by source and line. No inferred chronology, sense alignment, neural training or automatic truth claims. Graphs are persisted off-chain for later review and curriculum construction.

Confirmed user run at 3e4fbcb: 34 tests pass; genome 5c96f8a854c9c4c1d285f541b03d0704aa3e9ce97752dba989d30dd81748c8ed, 3411770 entries, 1582 pages, 33 model artifacts, one rejection. New tests pending.

Run from chain/ai-engine:
    python sense_lab.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --word λόγος --language grc --output "$HOME/.inpinity-ai/senses"

Next: reviewed sense curriculum, persistent correction events, independent evaluation and model selection. No consensus changes.
