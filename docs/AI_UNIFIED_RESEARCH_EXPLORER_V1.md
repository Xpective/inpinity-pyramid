# Unified Research Explorer V1 — read-only transfer and simulation

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 1301c22: operator confirmed 951 AI tests, previously 61
Explorer tests, main synced, real local research workflow passed
through explicit POS lesson admission (35 lessons, 30 contexts) and
one non-redeemable simulation receipt, available 99 / credited 1.
Live chain height 6545, reference matched, memory unchanged during
reward confirmation and system check. No private hashes or answer
contents included in the repository.

Add three fixed read-only bridge operations under existing loopback
same-origin research opt-in: word-lesson-preview, word-reward-preview,
word-reward-status. No apply/record endpoints or general command
dispatch. Existing learning and simulation stores and policies
unchanged. No automatic writes, rewards, signing or consensus action.

Separate Knowledge Vault panel reads actual local simulation receipts,
not the existing synthetic fixture Test Vault. Existing human review
panel displays transfer previews only for accepted lexical context
questions, with a verbatim example sentence explicitly supplied by
the operator. Reward preview enabled only after the identical lesson
is found. Existing accepted review can be loaded after reload without
new review. Current report changes or missing active lesson may
block previews; historical simulation status remains independently
readable. Historical records are not proof of current source validity.
No new independent reviewer authentication or real payment.
One new Explorer route test; expected 62 Explorer, unchanged 951 AI.
Browser acceptance pending; restart only Explorer.
