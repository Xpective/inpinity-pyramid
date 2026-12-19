# Knowledge Immune System V1 — AIC-042

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18, P1 candidate. Reuses Core.validate, Links.edge/identity, provenance.evidence and existing replay/commitment code. Existing dictionary quarantine (Registry), evidence.compare, historical audit and counterproof remain unchanged. C01/C04/S04/S05, AIC-039/042/066. No new DB, no production authority.

One bounded local JSON envelope (kind=lesson/link, payload=existing canonical lesson/link object, sha256=commitment(["immune-candidate-v1",kind,payload])). Python helper immune.envelope constructs it. A separate optional --expected-digest pin may be obtained through a trusted channel, not from the untrusted envelope. Pins establish content equality only. Source text and provenance hash are declarations, not authenticated authorship. Read up to 65536 bytes, reject duplicate JSON fields and nonfinite constants. Reuse schema/numeric validation before computing digest. Exact same ID with different content rejected; repeats distinguished, same-source revision flagged, contradictions scoped to existing exact context/claim, withdrawal without active record rejected. No inference about unexpressed conflicts, malicious intent or truth.

Decisions: reject, duplicate, quarantine_for_review. Quarantine is a report recommendation only; no persistent quarantine registry and no actual admission route. Always admitted=false, activated=false. Existing learn/train/link/dialog commands are NOT gated by this module yet. No writes or source downloads. Both existing ledger heads separately verified if pinned, not atomic across DBs. Report includes reasons and counts without raw private text; commitments not anonymization. Exact context/scope matching only, not broad semantic or prompt-injection detection. Independently authenticated provenance, review workflows, actual ingestion gate and federation authorization are later work.

## Acceptance

From chain/ai-engine:
    python -B -m unittest test_immune -v
    python -B -m unittest
    python -B ai_core.py immune --demo
    python -B ai_core.py immune --file /path/to/candidate.json

Demo uses only in-memory synthetic lesson/contradiction. Expected decision quarantine_for_review, prospective_conflict, source_unverified, admitted=false. 14 synthetic tests added; expected total 260 after 246 locally confirmed at a0cce41. Candidate tests still pending. No user-private ledger hashes copied into Git.

## Local and CI acceptance — 2026-12-18

Mac terminal at 2b76da4: immune 14/14, full suite 260/260 (5.349s), clean main 0/0. Synthetic immune demo quarantined prospective_conflict/source_unverified with admitted=false, activated=false. Personal memory unchanged (4 records). V7 synthetic demo confirmed: development gain, no held-out test gain, reject_candidate, activated=false; V7 local tests and both diagnostics now confirmed. GitHub repository-checks 50347020223 and go-ci 50347020455 success. No private hashes stored.
