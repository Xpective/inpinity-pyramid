# AIC-047 — Skill Tree V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. Partial P1 candidate following Examiner V1 acceptance. AIC-047 (competencies), prepares AIC-044 (specializations), AIC-027/071 (independent evaluation). The skill catalog is not a citizenship hierarchy. Neither skill evidence nor any hypothetical perfect score grants rights, rank, voting weight, spending or validator authority.

## Proposed catalog

| Track | Competency nodes |
|---|---|
| Architect | architecture_reading, interface_design, system_validation |
| Linguist | sense, pos, intent |
| Mathematician | arithmetic, formal_logic, proof_review |
| Scientist | evidence_appraisal, experiment_design, replication |
| Economist | accounting, economic_modeling, risk_analysis |
| Guardian | integrity_review, threat_analysis, constitutional_review |
| Historian | source_criticism, chronology, historical_synthesis |

21 stable proposed IDs (track.skill). For non-Linguist tracks each later node lists the previous node as a curriculum prerequisite. Linguist nodes are independent tasks, not proficiency levels, with 33 separate language/task scopes (arc,de,el,en,gmh,goh,got,grc,he,la,ru × sense,pos,intent). No assessment exists in this module for the other six tracks. Prerequisites are informational only, not automatic unlock rules. The names/order are proposed implementation choices, not approved qualifications.

## Evidence binding

Read-only current lesson snapshot. Without an exam pair, all language scopes await exams, and the other 18 nodes report assessment_not_implemented. Optional one externally pinned Examiner V1 preflight and one externally pinned Holdout V1 grade. Both report digests, policy references, schema, decision, no-authorization and no-attestation flags, exact question/key/head binding, supporting digests, and reconciled totals and per-scope counts are checked. Duplicate scopes, unsupported scopes, negative or boolean counts and mismatches are rejected. Only the exact examined language/task scopes receive descriptive counts and evidence_pending_review; a differing lesson head gives different_checkpoint_pending_review. A different head is NOT proof of ancestry or staleness in time. No automatic transfer to another language, task or specialty.

V1 does not rerun grading, authenticate the reports or verify examiner identity, signatures, timestamp, answer content, real execution or independence. Report commitments and internal consistency are not competence proofs. Independent custodians must retain the pins and review original artifacts. Synthetic reports remain synthetic, even if provided through the file interface; the module cannot determine actual independent origin from their hashes. No competence thresholds or levels yet; all verified/unlocked flags remain false. No persistent skill registry, accumulation, expiry, revocation or rights. No cross-ledger or code-version attestation. Keep private reports outside Git.

## Verification

    python -B -m unittest test_skill_tree -v
    python -B -m unittest
    python -B ai_core.py skills --demo
    python -B ai_core.py skills

Optional explicit local evidence:
    python -B ai_core.py --expected CURRENT_HEAD skills --preflight PREPARED.json --preflight-sha256 PREPARED_PIN --grade GRADE.json --grade-sha256 GRADE_PIN

All four evidence arguments required together; pins are report_sha256 from independent custody, not file SHA-256. The global expected head checks current local lesson state (optional). No writes or external calls. Synthetic demo attaches the two existing de/en sense scopes, no skill unlocked. Personal status without evidence: 7 tracks, 21 nodes, 33 language scopes, zero scopes with evidence, zero verified/unlocked skills. 16 new synthetic tests, 410 total expected (394 confirmed). Mac/CI acceptance pending.

Next AIC-044 specialization profiles should consume the catalog without awarding credentials. A real German pilot exam and independently reviewed competence criteria remain open. No on-chain changes or new permissions.

## CI and local report acceptance — 2026-12-18

Mac output at 9e87790 confirms synthetic skill report (7 tracks, 21 nodes, 33 language/task scopes, 2 scopes with synthetic evidence, 0 verified/unlocked), personal report (0 evidence, 0 verified/unlocked), clean main 0/0. Local unittest summaries were not included and are not claimed. Both CI workflows succeeded: repository-checks 50373972673, go-ci 50373972676. AI job 155407925697 logs independently confirm 16/16 Skill Tree tests, 410/410 total (3.797 s). AIC-047 V1 CI/report acceptance, full local test summary still to confirm. No real competence attestation; no private hashes stored.
