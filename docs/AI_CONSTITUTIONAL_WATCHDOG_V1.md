# Constitutional Watchdog V1 — AIC-053

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. Partial P1 implementation candidate, offline deterministic advisory review. Reuses bounded JSON reader and commitment functions; references [Constitution](AI_CONSTITUTION.md), [63/37](HUMAN_SOVEREIGNTY_63_37.md), [Threat Model](AI_THREAT_MODEL.md). No live chain queries, code scanning, transaction execution, signing, sanction, veto, approval or new authority.

## Input and scope

One hypothetical-governance-scenario JSON object (schema 1), exact fields as emitted in the synthetic template by `ai_core.py watchdog`. Current repository constitution, sovereignty and genesis manifest bytes fingerprinted with SHA-256; these are local reference files, not independently pinned chain state. Comparison detects a proposal's differing reference, not all Genesis or source modifications. No live root or digit artifact verification. Use existing Genesis validation independently. Scenario declarations are not authenticated; no ability to infer identity or detect all indirect control. No raw citizen identities or keys requested.

Each of citizen/economic/council/consensus domains declares integer total, ai, human, unknown weights, with positive total <= 10^40 and exact sum. Caller is responsible for a valid denominator, avoiding overlap and accurate aggregation of all AI, delegation, proxy and related operators. Unknown is never counted human and is conservatively included in the potential AI bound. For citizen/economic/council: 100*(ai+unknown) <= 37*total AND 100*human >= 63*total. For consensus: 3*(ai+unknown) < total AND 3*human > 2*total. These are necessary arithmetic conditions, not sufficient BFT safety. Optional proposed consensus_cap_bps must be strictly below 1/3 and cover the worst-case AI weight. No active cap selected, no confirmation of reserve adequacy, DEC-025 remains open. AI vote weight on AI rights and caps must be zero. No 37% token supply entitlement.

The explicitly declared forbidden/required flags cover aspects of articles I–XII, including Genesis/slot/history changes, self-authorization, mint, signing, sanctions, favoritism, rights from learning, replication, human quorum/override, indirect control, privacy, appeals, audit, provenance and conflict disclosure. Missing/invalid fields rejected. False required flag or true forbidden flag reported as violation. Supply-policy change requires separate review (tokenomics draft, DEC-008/026). A flag cannot establish actual conduct, enforcement or evidence quality. Reports never approve: violations_detected or review_required, authorization=none, approved=false. Default invocation only displays reference and synthetic template, not live status. Review all twelve articles qualitatively before actual decisions. No production governance changes, no actual approval mechanisms.

## Local verification

From chain/ai-engine:
    python -B -m unittest test_watchdog -v
    python -B -m unittest
    python -B ai_core.py watchdog --demo
    python -B ai_core.py watchdog

Optional human-authored scenario: `python -B ai_core.py watchdog --file /path/to/scenario.json` (64 KiB decoder). Demo deliberately declares 38/62 citizen, 37/63 consensus, proposed 3700 bps and one AI rights vote; expect six violations, no approval. 16 new synthetic tests, 332 total expected (316 confirmed). Mac/CI acceptance pending. After acceptance, first seven P1 V1 packages locally accepted; this is not full P1 completion. Next review integration and remaining P0 gates, then Truth Triangulation/independent evidence and holdouts per roadmap. Governance remains paused.

## Local and CI acceptance — 2026-12-18

Mac evidence at 65827d3: Watchdog 16/16, total 332/332 (5.496 s), main clean 0/0. Synthetic scenario reported six violations, no approval, activation or execution. Reference-only command returned no_scenario_submitted, not a live audit. Both GitHub workflows success (repository-checks 50351123794, go-ci 50351123915). All first seven partial AIC V1 packages now Mac/CI accepted; P1 is not complete. No private hashes stored.
