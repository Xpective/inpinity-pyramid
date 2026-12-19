# AI Core V1 — implementation decisions (draft)

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Scope: A01, A02, A24, B01–B03, B06 from INPINITY_AI_MASTERPLAN.md.
Status: initial types implementation; not activated or production-frozen.

- IDs: lowercase ASCII alphanumeric first character, then lowercase ASCII alphanumeric, dot, underscore or hyphen; 1–64 bytes.
- Names: 128 bytes; format: 64 bytes; optional untrusted URI: 512 bytes. Valid UTF-8, no control characters.
- Commitments: exactly 32 bytes. This checks shape, not cryptographic validity. Root canonicalization remains open.
- Artifact size must be positive; upper bound remains open.
- Versions begin at 1; updates reject zero and uint64 overflow.
- Authority is configurable, default governance; actual signer verification belongs in the keeper.
- Genesis currently accepts empty bootstrap only. Nonempty import, lineage validation and export are mandatory before app integration.
- Storage prefixes 1–5 are reserved for the five record families.
- Pagination, bounded historical queries, genesis limits, address validation, canonical roots, and migration policy remain release blockers.
- No Pyramid state changes, no app wiring, no consensus activation.

Tests must be executed locally before this increment is accepted.
