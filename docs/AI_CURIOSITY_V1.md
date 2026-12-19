# Curiosity Engine V1 — AIC-038

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. Partial P1 candidate: read-only local review queue, not autonomous research. Reuses Study V4 plan, Counter-Mind V1, Reasoning V6 and replay-validated local ledgers. AIC-038/039/041/042, C01/C04, A22. Research V5 can be used separately by a human; numeric coincidences do not generate truth claims. No external calls, scheduler, tools, grants, new storage or self-directed execution.

## Policy and bounds

Priority/estimated human review minutes: lesson/link conflict 100/10; blocked inference 95/10; invalid context 90/5; DNA drift 85/10; missing sense 80/5; inference review 75/10; source check 60/5; scheduled review 50/5. These are initial deterministic design choices, not validated measures of importance or actual runtime. Each suggestion has a stable commitment ID from kind and refs, generic question and human review requirement. Related tasks of different kinds can overlap. No direct private text/source names included; hashes are not anonymization. Use existing plan/reason to inspect local contexts. No claim of independent source verification.

Default 12 tasks and 60 estimated human review minutes. Range 1..50 tasks, 0..240 minutes. Deterministic order by descending priority then ID; choose prefix until budget exhausted, no lower-priority bypass. Report total/deferred counts, both heads, Study and Counter-Mind commitments; separate DB reads not atomic. Budget is a planning estimate only, not a CPU/runtime limit or authorization. Existing ledger and V6 case limits apply. No execution, promotion or activation. No actual persistence of review queue. All future actions require explicit human approval.

## Local verification

From chain/ai-engine:
    python -B -m unittest test_curiosity -v
    python -B -m unittest
    python -B ai_core.py curiosity --demo --limit 2 --minutes 20
    python -B ai_core.py curiosity --limit 12 --minutes 60

Demo expects link_conflict then inference_review, estimated 20 minutes; source checks deferred. 14 synthetic tests added, expected full suite 286; Mac and CI pending. Next AIC-037 Dream Engine only after successful acceptance, bounded local reflection without automatic changes.

## Local and CI acceptance — 2026-12-18

Mac evidence at 730c06b: Curiosity 14/14, total 286/286 (5.270 s), clean main 0/0. Synthetic budget 2 tasks/20 estimated minutes selected from 4; conflict first, inference second. Personal queue 6 tasks/40 estimated minutes: 2 inference reviews, 3 source checks, 1 repetition; no deferred tasks, execution, promotion or activation. Both CI workflows success (repository-checks 50348625401, go-ci 50348625504). Earlier fix fa7d0d2 also both workflows success (50348035118/50348035327). No private hashes stored.
