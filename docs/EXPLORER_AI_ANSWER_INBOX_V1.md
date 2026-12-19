# Local AI answer inbox V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Acceptance at 844c5eb: five contextual-question tests, 26 Explorer tests, live
system check and ten resolved local questions reported PASS. No private text or
commitments copied here.

Opt-in only: python -B chain/explorer/server.py --enable-answer-inbox.
The existing loopback/custom-header/same-origin POST controls remain. The
server recomputes the selected question against both ledger heads and complete
context before accepting an answer. Snapshot mismatch, unexpected fields and
duplicate changed contributions are rejected. An identical submission is
idempotent while its question remains current. This is not authenticated
multi-user review, and current-head checks are not atomic with the separate
knowledge databases. No learning, reward reservation, review approval,
or actual payout. No change to reward_sim or consensus.

Private plaintext SQLite inbox: ~/.inpinity-ai/explorer-answers/inbox.sqlite.
New directory mode 0700, file 0600; no public hosting or tunnels. Maximum 100
records, one submission per task ID, answer up to 1000 characters, optional
source up to 300. No Git data. Local operator controls file retention; no
edit/delete UI yet. Browser fetches the local inbox and displays pending
answers for matching questions. Review and admission will be separate steps.

Local acceptance: python3 -B -m unittest discover -s chain/explorer -v
(32 expected), node --check explorer/modules/ai.js, restart Explorer with
the flag, load questions, submit a non-sensitive test answer, reload and
verify pending status, run local_check.py. The knowledge heads and simulated
vault must remain unchanged. No real money or new AI privileges.
