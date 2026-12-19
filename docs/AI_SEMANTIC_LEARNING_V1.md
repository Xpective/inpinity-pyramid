# Semantic learning V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Confirmed at d9051c1: 36 tests passed; logos 35 nodes/34 edges/6 senses; shalom 75 nodes/71 edges/8 senses, repeated graph hash identical.

S01–S12 roadmap (extends existing E/L/C ideas, no replacement):
- S01 Sense DNA: source-addressed graph IDs implemented; revision lineage pending.
- S02 Context Learning: pending independent sentence corpus.
- S03 Semantic Evolution: pending dated evidence.
- S04 Knowledge Conflict: pending review workflow.
- S05 Confidence Engine: pending evidence rubric.
- S06 Question Generator: source gloss recall implemented.
- S07 Knowledge Examination: exact-answer recall implemented; independent benchmark pending.
- S08 Semantic Memory: existing evidence ledger reused for attempt commitments; correction scheduling pending.
- S09 Cross-Language Reasoning: pending validated sense alignment.
- S10 Semantic Merkle Root: pending genome V2.
- S11 Knowledge Revision: existing evidence review API available; semantic correction UI pending.
- S12 Curriculum Evolution: pending error-driven scheduling.

Curricula and evaluations are immutable local artifacts. Questions omit answers in terminal output, but persisted curricula contain answer keys. Exact English gloss recall is not context comprehension or model training. Repeated identical attempts deduplicate in the evidence ledger. No automatic truth promotion. No chain or genesis changes.

Run from chain/ai-engine:
    python semantic_learning.py --graph "$HOME/.inpinity-ai/senses/0e2c806944d8ee5042ace9d79663215ca9378a742987f271c518d70164dd02be.json" --output "$HOME/.inpinity-ai/curricula"

Optional --answers FILE (JSON object task ID to answer string), --memory PATH records evaluation commitment. Tests pending local execution.
