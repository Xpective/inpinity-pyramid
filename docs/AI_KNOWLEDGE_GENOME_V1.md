# Knowledge genome V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

E10: streaming inclusion proof API compatible with ordered-v1, with index/count path validation. E11: separate off-chain genome commitment combining unchanged dictionary root, rejection root, historical root and verified model inventory. E12: partial snapshot orchestration only; no automatic training or promotion. Existing dictionary root remains unchanged. Historical and dictionary databases must be quiescent for a coherent cross-database snapshot. Model reports are checked for content hashes and parent references, not independently retrained. Curriculum, research and learning memory commitments remain pending. No consensus changes.

Knowledge lab retains full output by default; --summary reduces terminal output and --save DIRECTORY persists the full report. Tests pending local execution.

From chain/ai-engine:
    python knowledge_genome.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --historical-db "$HOME/.inpinity-ai/historical.sqlite" --models "$HOME/.inpinity-ai/models" --models "$HOME/.inpinity-ai/evolution" --output "$HOME/.inpinity-ai/genomes"
