# AI state export and restore candidate

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

The tagged KnowledgeGenesis Protobuf envelope embeds the existing
GenesisState and an optional first V3 receipt. The original empty bootstrap
validator remains unchanged. Use ValidateKnowledgeGenesis for this envelope.
No live app registration, genesis file change or zero-height migration occurs.

Export walks the four implemented keeper maps in encoded key order. It
rejects mismatched keys and values, invalid receipt bytes, unknown receipt
versions and incomplete histories. Import validates before writing to an
empty AI keeper through a cached SDK context. Historical model events are
restored as data without emitting synthetic learning events. Registration
height and authority travel separately from the canonical receipt bytes.
A valid history can still be fabricated. Operators must authenticate the
source export and its height independently.

## Supported state

- Active models under the configured, unchanged authority.
- Every version from 1 through the active version, with parent, artifact
  shape, creation height and registration identity checks.
- One learning event per transition with a unique event ID, matching actor,
  nondecreasing heights, matching roots and three 32-byte commitments.
- Optional reviewed knowledge receipt 1. No model weights or OCR files.

A provisional combined bound of 100,000 model, version and learning rows
limits traversal and validation. The receipt is bounded separately. Review
capacity, byte limits before decoding and growth limits before app integration.
The destination SDK height must cover all recorded heights. Authority
rotation, suspended models and height resets need explicit migration rules.
Dataset and curriculum records have no keeper maps yet. Nonempty lists are
rejected. Event commitments to those artifacts remain opaque.

## Test

From the repository root run `GOMAXPROCS=2 bash scripts/test_ai_knowledge_tx.sh`.
The script stages three bindings. Five new top-level tests cover SDK JSON
and Protobuf round trips, reordered input, a subsequent version update,
empty and receipt-only states, malformed histories, cache rollback,
overwrite prevention and unexpected receipt keys. Ordinary untagged builds
exclude this candidate. No production database or node is needed.
