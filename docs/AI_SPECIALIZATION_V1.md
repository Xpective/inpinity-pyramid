# AIC-044 — Specialization System V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. Partial P1 candidate building on AIC-047. Seven advisory learning profiles, not seven independently executing agents. No citizenship, qualifications, permissions, treasury, governance or validator changes.

## Design

Reuse the existing Skill Tree catalog, language scopes and examiner/holdout evidence checks. Each of the 21 catalog nodes gets one proposed learning goal and independent assessment design. The profile report preserves prerequisites and binds the generated Skill Tree report and lesson head. It is not a new competence credential, and has no separate evidence ingestion path. No new model, execution engine, training loop or external tools.

Architect: architecture descriptions, interface contracts and integration failure cases.
Linguist: contextual meaning, word classes and intent; existing Holdout V1 supports these narrow label tasks only.
Mathematician: exact arithmetic, scoped logic and proof review.
Scientist: evidence appraisal, experiment design and replication.
Economist: synthetic ledger reconciliation, scenario modeling and risk review.
Guardian: integrity, bounded threat modeling and hypothetical constitutional review.
Historian: source criticism, chronology with explicit calendar assumptions and synthesis.

Goals and exam designs are proposed curriculum choices. The six non-Linguist tracks have no implemented assessment adapters. Design tasks and prerequisite review suggestions are advisory, not automatic progression. Linguist reports list the exact observed scopes, preserving current/different checkpoint distinctions; absent scopes suggest preparing an independent holdout. No evidence transfer across scopes or tracks, no automatic qualification, and no ranking from scores. Actual independence and expertise remain unverified. A file-based synthetic report is not an independent exam. No writes, no scheduling, no execution, no model changes. Keep local reports outside Git.

## CLI (chain/ai-engine)

    python -B -m unittest test_specialization -v
    python -B -m unittest
    python -B ai_core.py specialize --demo
    python -B ai_core.py specialize
    python -B ai_core.py specialize --track linguist --language de
    python -B ai_core.py specialize --track guardian

Optional --track selects one existing track; --language is valid only for linguist and one of its eleven languages. Counts reflect the selection. Optional evidence arguments reuse skills: --preflight, --preflight-sha256, --grade, --grade-sha256 (all four together). Optional global --expected pins the local lesson head. Demo accepts filters but no personal evidence or head pin. Personal default: 7 selected profiles, 21 skills, 33 scopes, 0 scopes with evidence, 0 qualified specializations. Demo: 2 synthetic scopes with evidence and still zero qualifications. 16 new synthetic regression tests; 426 expected total (410 confirmed in CI); local and CI acceptance pending.

Next: actual independent German pilot and review of training/assessment separation, licenses and backup/restore. Design domain-specific assessment adapters incrementally, before any specialization qualification. AIC-045 internal parliament, identity and Proof of Wisdom remain separate work; no rights activation or unapproved execution.

## Local/Python CI acceptance — 2026-12-18

Mac evidence at d032c7c: Skill Tree regression 16/16, Specialization 16/16, full AI suite 426/426 (5.810 s), clean main 0/0. Synthetic profiles 7/21/33 with two scopes of evidence; personal profiles 7/21/33 with zero evidence; German filter 1 track, 3 skills, 3 scopes. Zero verified skills and qualified specializations. Full local AIC-047 regression now confirmed. repository-checks 50377562830 succeeded. go-ci 50377562742 regular Go build/test/vet succeeded; isolated job 155420587677 failed at checkout (connection to github.com:443). Retried failed jobs (attempt 2); isolated job 155424025353 again failed at checkout (connection/HTTP 503), no tagged tests or protobuf check executed for this revision. Do not mark entire CI green. Previous full CI accepted at 9e87790. AIC-044 local/Python acceptance; isolated CI remains open. No private hashes stored.
