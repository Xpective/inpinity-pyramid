# AI Keeper extensions — K01–K03

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Adds three ideas to the 44-entry masterplan (47 total). No existing catalogue IDs change.

- K01 Evolution Fingerprint: proposed versioned domain-separated commitment linking artifact, parent and learning evidence. Canonical encoding and test vectors remain open; no new hash rule implemented.
- K02 Temporal Learning Guard: implemented draft in keeper/model.go and keeper/learning.go. Private maps, authority comparison, expected version, unique global event ID, nondecreasing block height, append-only version records and cached atomic writes.
- K03 Knowledge Checkpoint Protocol: proposed independent worker comparison of versioned knowledge snapshots; proof format and registry deferred.

Current increment: keeper and message handlers only, not wired into the application. SDK signer authentication is required in addition to the keeper's authority comparison. Dataset and curriculum hashes are opaque commitments, not verified registry references. No query service, nonempty genesis import/export, pagination or production activation yet. Global event IDs are a design choice. Local tests and formatting pending.
