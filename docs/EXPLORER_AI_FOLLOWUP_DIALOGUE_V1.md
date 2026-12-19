# Local follow-up dialogue V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Acceptance at a0d68a3: owner reported 38 Explorer tests, live review,
reference recognition and contextual follow-up prompts, unchanged audit and
full system PASS. No private answers or commitments copied here.

Extend the opt-in answer inbox using a separate followup_replies SQLite table.
Existing records and their digests remain unchanged. POST /api/v1/ai/answer-review
now includes review_sha256, replies, historical_replies, can_reply and
dialogue_complete. POST /api/v1/ai/followup-reply accepts only answer_id,
review_sha256, zero-based index, answer and source. Existing same-origin,
loopback, custom-header and opt-in checks apply. Server rebuilds review against
current queue and validates the exact review digest. One immutable reply per
index; identical retries idempotent while current. Maximum three replies per
answer, 300 total; answer 800 characters, source 200; existing HTTP byte bound
also applies. Stale reviews cannot receive new replies; old replies remain
available when reviewing the stored answer ID. No rebase or edit/delete UI.

This is a fixed first round of rule-based follow-ups, not unrestricted
multi-turn inference. Completion means all initial prompts answered, NOT
approved, verified, admitted or payable. No independent source verification,
learning ledger mutation, reward reservation or payment. Plaintext local
storage only, no public hosting. Knowledge heads and inbox transactions are
not a cross-database atomic snapshot.

Run python3 -B -m unittest discover -s chain/explorer -v (44 expected).
Restart Explorer with --enable-answer-inbox; load questions; analyze the
existing answer and submit a follow-up; reload and analyze again. Verify
pending replies and unchanged audit via local_check.py. Next: structured
proposal and explicit review with Knowledge Immune preflight.
