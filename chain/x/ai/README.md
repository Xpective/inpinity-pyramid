# x/ai — INPinity AI Registry

> [Stand 20.12.2026 · Lernkern](../../../docs/PROJECT_STATUS_2026-12-20.md#lernkern)

The on-chain module stores deterministic registry metadata and commitments only.
Training, fine-tuning, inference, datasets and model artifacts remain off-chain.

## Initial vertical slice
1. Register a model and its first immutable version.
2. Commit artifact SHA-256 and model state root.
3. Append versions only when expected_current_version matches.
4. Record the learning event atomically with the version update.
5. Expose read-only model/version/event queries.
6. Support genesis import/export and lifecycle tests.

Bootstrap authority: one configured module authority, defaulting to governance.
This is not the final multi-role governance design.

## Packages
- types: protobuf types, keys, validation and genesis contracts.
- keeper: collections-backed state and authorized transitions.
- module: Cosmos SDK AppModule and depinject provider.
- proto/inpinity/ai: module configuration and public contracts.

## Hard boundaries
- Never modify Pyramid genesis digits, slot identity or genesis Merkle root.
- Never decide Block-to-Slot mapping, claims, ownership or rarity.
- Never train or infer in a keeper or consensus hook.
- Never store model weights, datasets or images in Cosmos state.
- Treat external URIs as untrusted retrieval hints.
- No floating-point values in consensus state.
- Versions and learning events are append-only.
- No BeginBlocker or EndBlocker is needed for the initial scope.

The protobuf contract is an implementation draft. Validation limits, authority
rotation and upgrade behavior require tests and review before production.
