# Initial AIC integration V1

2026-12-18. Consolidation candidate after first seven partial V1 packages, not new AIC ID. Read-only integration using existing modules. One replay of each local ledger for the entire report (separate DB reads, not cross-DB atomic). Memory, Counter-Mind, Curiosity, Dream and Evolution evaluated on that pair with default budget; Immune and Watchdog evaluated only when corresponding human-supplied candidate/scenario is present. No candidate or scenario is invented in normal mode. Missing inputs explicitly not evaluated.

Recompute component commitments, reject inconsistent heads, authority flags and cross-bindings among Counter-Mind, Curiosity, Dream, Memory and Evolution. Check shared checkpoint, memory counts, review tasks and budget. Watchdog when supplied binds its declared scenario and current repository references; no live audit. Repeated nested calculations are deliberate consistency checks, not independent review or a performance optimization. Report includes component commitments and summaries only, no raw lesson/source text. No write, no actual admission, no automatic inference promotion, no canonical checkpoint registration, no approval. Snapshot_consistent means only these internal checks agree, not factual correctness, secure deployment or governance approval. Optional inputs remain subject to each module's documented limitations; hashes are not anonymization. A duplicate immune decision also does not authorize anything.

## Verification

From chain/ai-engine:
    python -B -m unittest test_integration -v
    python -B -m unittest
    python -B ai_core.py integrate --demo
    python -B ai_core.py integrate

Optional: integrate --candidate FILE --expected-digest TRUSTED_DIGEST --scenario FILE. Global --expected and subcommand --expected-links pin both ledgers. Synthetic demo evaluates seven modules, quarantines a conflicting lesson and reports two declared citizen control violations. Default personal report evaluates five and explicitly skips two. 12 synthetic tests added, 344 expected total (332 confirmed). Mac/CI acceptance pending. Next close remaining P0 CI gates before Truth Triangulation; no governance activation.
