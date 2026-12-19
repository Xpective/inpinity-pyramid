# Evolution DNA V1 — AIC-043

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. Partial P1 candidate: local append-only knowledge checkpoint lineage. Not a new Knowledge Genome, model release manager, citizen identity or consensus registry. Reuse Genome V3 manifest (26 artifact pins), existing Core/Links replay, Dream, Memory and Curiosity; existing evolution_engine and evolution_controller remain responsible for their separate model benchmark and curriculum workflows. No model or curriculum controller is invoked here. AIC-032/039/043, E10/E11/S10, C01.

## Record and lineage

A deterministic initial checkpoint (generation 1, even if the existing ledgers are nonempty) contains both ledger counts/heads/roots, reference to Genome V1/V2/V3 and V3 Merkle root, Dream/Memory/Curiosity report commitments and aggregate knowledge/review counts. It is not a birth certificate or a new genome root. Repository pins are used with genome_v3.manifest; local genome artifacts are not reverified by this command. Existing knowledge_genome_v3.py remains the artifact verification path.

A human may supply an earlier report as --parent FILE and its independently retained --parent-sha256 digest. Verify report hash, compatible version, same genome reference and policy, generation constraints and no previous activation; validate both checkpoint schemas. Replay the current ledgers up to the exact earlier version in each and require matching heads/roots. Reject truncation, changed prefixes, incompatible parent, wrong pin or zero new events. Child references its one parent and reports added events. Separate ledgers have no common chronology. This checks one edge, not the entire ancestry, actual independent provenance, prior evaluation claims or human signature. Multiple children of one checkpoint may be prepared offline, no canonical fork selection, merge or deployment. Changed genome/policy versions need a later explicit migration specification. No automatic self-upgrade, training, authorization or rights.

No new persistent state, report files or database changes by default; stdout only. Parent JSON uses existing bounded decoder (64 KiB, duplicate key/nonfinite rejection). Reports are local; hashes are not anonymization. Human can explicitly save a report securely outside Git, retaining its digest separately. Without a trusted external pin no replacement detection guarantee. Separate DB read snapshots are not atomic. No proof of competence or test success is synthesized; competence_attestation=not_performed. Tests and independent evaluations remain separate evidence. 

## Local verification

From chain/ai-engine:
    python -B -m unittest test_evolution_dna -v
    python -B -m unittest
    python -B ai_core.py evolution --demo
    python -B ai_core.py evolution

Demo: generation 2, one added lesson and link; real default view: generation 1 checkpoint without persistence. Optional human-provided parent:
    python -B ai_core.py evolution --parent /path/to/previous-report.json --parent-sha256 TRUSTED_DIGEST

Only after a legitimate new ledger event; same state intentionally rejected. Optional global --expected lesson head and --expected-links link head. Sixteen synthetic tests added, expected full suite 316 (300 confirmed). Mac/CI pending. Next AIC-053 read-only Constitutional Watchdog after acceptance; no governance activation.

## Local and CI acceptance — 2026-12-18

Mac evidence at be408cc: Evolution DNA 16/16, total 316/316 (5.375 s), main clean 0/0. Synthetic generation 2 with one added lesson and link; personal initial checkpoint generation 1, 1 lesson/3 links, 6 review tasks, Genome V3 manifest 26 commitments unchanged. No promotion, execution or authorization; no private hashes stored. Both GitHub workflows success (go-ci 50350176149, repository-checks 50350176171). Dream 3faeee8 also both workflows success (50349348309/50349349114).
