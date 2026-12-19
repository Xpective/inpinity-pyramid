# Local answer review V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Acceptance at dd7f8bc: owner reported 32 Explorer tests and full system PASS,
then first real local answer submission PASS with pending_review and no
learning or reward mutation. No personal answer or reference copied here.

Read-only POST /api/v1/ai/answer-review with answer_id; requires enabled
inbox and existing same-origin/Host/custom-header checks. Loads stored
record, checks its digest, rebuilds current contextual queue, compares
snapshot and derives advisory follow-ups. Existing Curiosity task flags
(including Counter-Mind flags for reasoning cases) remain separate from
new lexical reference-matching flags. A textual match is not source
verification, proof of independence, truth assessment or a contradiction
detector. No external retrieval. Unstructured free text is not a valid
Knowledge Immune candidate; immune.assess remains a later structured
proposal step. No automated admission, approval, follow-up persistence,
reward or changes to the AI memory. Stale questions are explicitly marked.
Inbox digest is a consistency check, not an authenticated signature.
No public deployment.

Tests: python3 -B -m unittest discover -s chain/explorer -v (38 expected).
Restart Explorer with --enable-answer-inbox; load questions; click
Antwort analysieren · Rückfragen on the saved contribution. Audit should
be unchanged. Next: structured proposal selection, review with immune
preflight, explicit follow-up response storage and human confirmation.
