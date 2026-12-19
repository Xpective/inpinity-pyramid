# AI evolution increment E01–E12

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

E01 model DNA, E02 lineage, E03 fixed benchmark, E04 higher-order character models: initial implementation. E05 consolidation and E06 spaced repetition: deterministic review helper only. E07 semantic bridge, E08 historical bridge, E09 statistical counterproof, E10 knowledge proofs, E11 knowledge genome, E12 evolution controller remain planned. Cross-references K01, A04, B03, A22, M02.

Generation 1 reference observed on local Mac: 11 models, 3,411,770 accepted entries, one rejected entry, 1,582 historical pages, 27 passing tests. Dictionary root 2a91d65bfbabd26ebf39a04c7759156a9f593be5ed15fcbd7153e195ed2d24b1. This is user-reported, not independently recomputed here.

Run from chain/ai-engine:
    python -m unittest -v
    python -u evolution_engine.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --models "$HOME/.inpinity-ai/models" --output "$HOME/.inpinity-ai/evolution" --order 3

Baseline files are verified by report commitment and reconstructed training artifact. Candidate uses identical words and deterministic split; longest observed context with add-one smoothing. Comparison is a benchmark, not independent final validation; repeated selection can overfit it. No automatic promotion, no semantic learning, no chain activation. Review helper has no persistence or scheduler. Tests pending local execution.
