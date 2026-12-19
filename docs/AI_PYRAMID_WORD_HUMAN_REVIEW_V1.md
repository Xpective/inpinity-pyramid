# Human review of local word research answers V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 6ff2fca: operator confirmed 935 AI (unchanged) and 60 Explorer
tests, main 0/0, live chain height 6042 and matching Genesis, AI memory
unchanged. No real answer or review has yet been confirmed.

One explicit operator attestation per immutable answer. Decisions:
accepted_proposal, needs_revision, rejected. Mandatory note (600 chars),
no default selection, explicit confirmation. Recompute the preflight
on decision and require the exact matching digest and passing technical
checks. A stale report blocks new decisions; existing decisions remain
readable as historical attestations. Private SQLite
~/.inpinity-ai/pyramid-word-reviews/reviews.sqlite, capacity 100.
Store the original preflight and its digest, bound to the existing
answer; do not modify answer storage. Identical decision replay is
idempotent while preflight is current, conflicting decision rejected.
This is not reviewer authentication or independent source verification.
No automatic semantic admission, learning, rewards, wallet, signing or
chain changes. Revisions and appeals are future work. Existing local
opt-in and origin controls preserved. UI: run preflight, read review
status, choose decision and write a reason; no preselected acceptance.
Five new AI tests, one Explorer test; expected 940 AI / 61 Explorer.
Local and browser acceptance pending.
