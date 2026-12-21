# Pyramid Module Optimization: Ideas 372–384

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen) — Abgehakte Teilziele in der Matrix sind 372, 373, 375, 377, 379 und 381–384. 374 verwendet den validierten Export ohne unabhängigen gespeicherten Vergleichswert, 378 ist teilweise umgesetzt. 376 und 380 bleiben blockiert.

- Repository: `Xpective/inpinity-pyramid`
- Target branch: `main`
- Chain source tree: `chain/`
- Status: proposals and implementation roadmap, updated 17.12.2026. The local Python suite (29/29), full Go test suite, `go vet ./...`, and `go build ./...` passed after synchronization on `main`.
- Scope: adds ideas 372–384 to the catalog; it does not replace earlier ideas or imply that all ideas 1–391 are implemented or fully audited.

## Context and invariants

These proposals optimize the existing `x/pyramid` module and its offline tooling. They do not authorize tokenomics, creator claims, mutable slot ownership, recovery authority, or new consensus transitions.

Every implementation and test must preserve these invariants:

1. Pi/Phi source artifacts and canonical uncompressed bytes remain unchanged.
2. The current Genesis Merkle root remains byte-for-byte unchanged.
3. No change silently alters Genesis schema semantics, leaf preimages, tree shape, padding, hash domains, or coordinate mapping.
4. DEC-002 remains OPEN under ADR-0003. Architecture principles 385–391 are accepted, but no model A–D is selected. Idea 26 remains an alternative claim allocator; hash-based placement (27), linear probing (28), and probabilistic axis anchors (29) are not accepted for v1.0. See docs/IDEENKATALOG_ERWEITERUNG_385-391.md.
5. Rarity remains a versioned off-chain reference; it is not written to consensus state and does not influence Genesis identity.
6. No HTTP, wall-clock, random, floating-point, local-filesystem, or environment-dependent input enters a consensus state transition.
7. Large data/proof responses are bounded. Read-only queries do not mutate state.
8. Manifest, identity certificate, and provenance report are evidence/transport artifacts, not competing sources of Genesis truth.

## Phase A – Module quality

### 372 – Minimal module lifecycle

**Goal:** Keep `x/pyramid` out of BeginBlock/EndBlock scheduling while it has no block-hook work.

**Implementation:** Remove no-op BeginBlock/EndBlock methods and their interface assertions from `chain/x/pyramid/module/module.go`. Remove Pyramid from BeginBlockers and EndBlockers in `chain/app/app_config.go`. Keep Genesis initialization ordering and service registration unchanged.

**Acceptance:** A module test proves AppModule does not implement `appmodule.HasBeginBlocker` or `appmodule.HasEndBlocker`. App wiring and the complete app test suite pass. Add a future hook only with an explicit lifecycle contract and tests.

### 379 – Query compatibility contract

**Goal:** Document public query paths, field meanings, protobuf types, JSON representation, error semantics, and compatibility rules.

**Implementation:** `docs/API_CONTRACT.md` documents the currently implemented read-only `GenesisInfo` query.

**Acceptance:** Tests assert all response fields and actual gRPC status behavior. Existing protobuf field numbers and meanings remain stable. Additive fields use new field numbers; breaking changes require a new API version/endpoint.

## Phase B – Genesis integrity

### 373 – Versioned Genesis fingerprint

Define a portable fingerprint for a Pyramid identity record: schema, deployment Chain-ID, Genesis root, complete rows, slot count, exact canonical Pi/Phi byte lengths and SHA-256 hashes, manifest hash, and explicit protocol/spec metadata.

Requirements:
- Derive lengths and hashes from exact canonical bytes; do not hard-code the illustrative `999999`. The current manifest declares `N = 1000000`; distinguish stored artifact length from the 999999 fractional digits consumed by non-genesis slots.
- Chain-ID is deployment metadata, not inferred from the Merkle root.
- Merkle encoding is DRAFT / NOT FROZEN. Do not publish a final leaf-encoding version before independent review and freeze.
- Specify cross-language canonical serialization before hashing. Go `json.Marshal` alone is not a sufficient cross-language canonicalization contract.
- Exclude the fingerprint field from its own input. Document lowercase-hex representation.
- A fingerprint proves consistency, not authenticity by itself; auditors need an independently trusted reference or signature.

**Implementation:** `chain/x/pyramid/types/identity.go` and `scripts/genesis_identity.py` independently encode the same v1 byte format. `docs/GENESIS_IDENTITY_FINGERPRINT_V1.md` defines the encoding and synthetic cross-language vector. `scripts/export_identity.py` builds an unsigned PIC from validated production artifacts; `scripts/preflight.py` runs the offline checks. The Chain-ID and Merkle spec ID are explicit operator inputs.

**Acceptance:** Fixed vectors verify in both implementations. Identical canonical inputs reproduce the fingerprint; changing any input changes it. Production output remains unsigned and Merkle-DRAFT-labelled.

### 374 – Independent Genesis integrity audit

- [x] `TestCreatorPyramidIsolation` compares the keeper audit after three commits with the validated Git Genesis inputs. It checks hashes of the 999,999 canonical decimal digits per constant, geometry, root and unchanged commit ID. Separate persisted reference hashes remain outside the keeper.
- [x] The isolated [ISBP replay](SUBBATCH_ARCHITECTURE_V1.md) uses the existing Pyramid identity fingerprint (373, 382) from the offline preflight (378, 381). It binds the block context without consuming Pyramid slots. The public proof service (376) and store migration (380) remain blocked.

A read-only audit re-reads canonical keeper state through the existing export/validation path and reports exact stored lengths, SHA-256 digests derived from the canonical bytes, geometry metadata, and the recomputed Genesis root.

The audit must not repair or rewrite state. Errors identify the failed validation without exposing stored digit contents. Root recomputation must report that the current algorithm remains draft.

**Digest semantics:** the keeper stores canonical Pi/Phi bytes but no separate expected Pi/Phi digest fields. The audit computes and reports SHA-256 digests for independent comparison; it must not claim those derived digests were verified against an independently persisted reference. Authenticity or comparison against committed source artifacts belongs to the separate off-chain provenance workflow.

**Implementation:** `chain/x/pyramid/keeper/audit.go` exposes a deterministic read-only audit report. It reuses `ExportGenesis`, which performs the full Genesis validation, and avoids a second full Merkle-root computation. The report labels the Merkle algorithm `DRAFT_NOT_FROZEN`.

**Acceptance:** Positive initialized-state test, changed decimal digit, non-ASCII digit, missing/incomplete state, malformed root, deterministic repeated report, and before/after export equality. Stored root and source artifacts remain unchanged.
### 377 – Canonical export comparison

Prove that ExportGenesis → fresh InitGenesis → ExportGenesis preserves the complete Genesis semantics.

Compare canonical decoded Genesis fields and uncompressed Pi/Phi bytes, lengths, hashes, row/slot metadata, and root. Raw JSON byte comparison is appropriate only if serialization is explicitly frozen; whitespace must not create false failures.

**Implementation:** `chain/x/pyramid/keeper/roundtrip_test.go` performs Export → fresh Init → Export and compares canonical bytes, lengths, hashes, geometry, and root on the small deterministic fixture. The existing production app fixture remains the production-scale gate.

**Acceptance:** Both exports validate and Genesis semantics/root are identical.

### 378 – Manifest provenance verification

- [x] [Release check](IDEENKATALOG_ERWEITERUNG_351-353.md) binds Git archive bytes, compiled module versions and SDK Genesis validation. Live state remains separate.

Verify that the committed manifest accurately describes source artifacts: compressed-file hashes and sizes, decompressed lengths, uncompressed SHA-256, schema version, integer parts, digit samples, and any declared provenance fields.

The current manifest records schema version, N, row/slot counts, integer parts, first ten digits, uncompressed hashes, and compressed sizes. It does not currently declare generator version or compressed-file SHA-256. New fields require an explicit manifest schema/version decision. Do not alter production artifacts or manifest in this proposal.

**Implementation:** `scripts/genesis_merkle.py` is the strict shared artifact loader and verifies schema, compressed sizes, decompressed lengths, digit constraints, uncompressed SHA-256, integer parts, samples, and row-2 values. `scripts/build_provenance.py` additionally records exact compressed-artifact hashes and raw manifest hash. The current manifest has no declared compressed SHA-256 fields; those are reported, not compared against invented manifest values.

**Acceptance:** Valid artifacts pass; altered bytes, wrong size/digest, malformed schema, or mismatched samples fail deterministically. Manifest schema is not changed.

## Phase C – Bounded data access

### 375 – Bounded digit range queries

**Implemented read-only API:** `Query.Digits` with gRPC method `inpinity.pyramid.v1.Query.Digits` and REST endpoint `GET /inpinity/pyramid/v1/digits/{sequence}/{start_index}/{limit}`.

The sequence is exactly `pi` or `phi`; `start_index` is zero-based within canonical stored fractional-digit bytes; `limit` must be between 1 and 1,024 inclusive. The response echoes the sequence and start index and returns the requested digit string. The API does not claim or return a Merkle proof.

Bounds checks avoid unsigned overflow: start is checked against the stored length, then limit against the remaining length. Invalid sequence/limit returns `InvalidArgument`; an out-of-range slice returns `OutOfRange`; uninitialized state returns `FailedPrecondition`. Keeper read failures return `Internal`.

**Implementation:** `chain/proto/inpinity/pyramid/v1/query.proto`, generated Go/gateway sources, and `chain/x/pyramid/keeper/query.go`. Unit, gRPC, and REST gateway tests cover Pi/Phi ranges, boundaries, invalid inputs, uint64 overflow, uninitialized/incomplete state, and read-only behavior.

**Acceptance:** Bounded Pi/Phi responses; invalid and out-of-range requests rejected; gRPC and REST transport verified; canonical state unchanged.

## Phase D – Upgrade and operations

### 380 – Pyramid state migration test harness

**Status: BLOCKED — no historical Pyramid store-state version or migration contract is currently defined.** The current module exposes `ConsensusVersion() == 1`, while `GenesisState.SchemaVersion == 1`; these are distinct version domains and do not, by themselves, define a prior on-chain store layout. Do not invent a predecessor fixture or production migration. Revisit only when an actual prior state schema, released binary, or migration requirement is identified.

**Acceptance (future):** A test-only harness loads a fixture from a documented prior store-state version, runs an explicit migration, and verifies identity invariants plus export/import. Unsupported version jumps are rejected. No production migration or ConsensusVersion bump is authorized by this idea.

### 381 – Offline Genesis preflight

- [x] [Release check](IDEENKATALOG_ERWEITERUNG_351-353.md) binds Git archive bytes, compiled module versions and SDK Genesis validation. Live state remains separate.

**Implementation:** `scripts/preflight.py` validates the manifest and source artifacts through the shared strict loader, derives the Genesis root and identity fingerprint, and explicitly reports `DRAFT_NOT_FROZEN`. Chain-ID and Merkle spec ID are operator inputs. The command is offline and does not inspect or mutate consensus state.

**Failure coverage:** `scripts/test_preflight.py` verifies that a missing Genesis directory and malformed manifest return structured JSON with `status=FAIL` and a nonzero exit code.

**Scope note:** The current preflight does not validate a live node's module-version map; do not claim that check is implemented until a deterministic module-version input/contract is defined.

**Acceptance:** Identical inputs reproduce the same identity; failed artifact checks return nonzero exit status and actionable errors; no network access is required.

## Phase E – Cryptographic proof interface

### 376 – Separate proof-query interface

**BLOCKED.** Do not implement until the Merkle encoding has passed independent review and is formally frozen, proof/version semantics and test vectors are approved, and ADR-0003 / DEC-002 is decided for any proof feature depending on block-to-slot state.

The eventual contract must specify commitment version, key/value encoding, query height, proof type, client verification, and response bounds.

## Super-Ideas

### 382 – Pyramid Identity Certificate (PIC)

Export a compact machine-readable `pyramid-identity.json` binding deployment Chain-ID to canonical Genesis identity. Proposed fields: versioned schema, Chain-ID, Genesis root, complete rows, slot count, exact Pi/Phi byte lengths and hashes, manifest hash, generator/spec/protocol metadata, and fingerprint.

The PIC is an offline export, not a new on-chain field or second Genesis authority. Values derive from validated Genesis data or explicitly labelled deployment metadata. Do not hard-code illustrative lengths/version strings. Define cross-language canonical JSON before fingerprinting. A third party compares the fingerprint with a trusted published value or signature; a self-contained file cannot authenticate itself. External contracts storing the fingerprint require a separate trust/update design.

**Implementation:** `scripts/export_identity.py` exports the unsigned `inpinity.pyramid.identity.v1` PIC from validated committed artifacts and explicit Chain-ID/spec inputs. It uses the Go/Python fingerprint contract and includes the raw manifest digest.

**Acceptance:** Reproducible PIC, schema validation, cross-language fingerprint verification, and comparison against Genesis manifest/root. No signature or authenticity claim is made.

### 383 – Deterministic Genesis regeneration

**Existing cross-language regression coverage:** Go and Python implementations are independent. Go test `TestGenesisRootMatchesPythonDraftReference` checks the known production root, and the Go Merkle package contains shared draft leaf, padding, and internal-node vectors. Manifest mutation tests are in `scripts/test_genesis_manifest.py`.

Recompute the complete Genesis root offline from committed Pi/Phi artifacts, manifest, and explicitly versioned Merkle specification.

**Existing foundation:** `scripts/genesis_merkle.py` validates artifacts and computes the draft root. Go independently implements the same draft algorithm in `chain/x/pyramid/merkle`; `TestGenesisRootMatchesPythonDraftReference` pins the production root, while shared leaf/padding/internal-node vectors cover encoding. `scripts/test_genesis_manifest.py` adds mutation tests for manifest size, digest, schema, and compressed artifact bytes. Extend these tools instead of creating duplicate implementations.

A second implementation must not merely call or wrap the first. Python/Go vectors independently encode leaves, padding, and internal nodes. The current format remains DRAFT / NOT FROZEN; output stays labelled draft-reference until freeze.

**Acceptance:** Existing Go/Python production-root and shared encoding vectors remain green; altered digit bytes or manifest values fail. The known current root is a regression assertion, not permission to change the algorithm. Merkle remains DRAFT / NOT FROZEN.

### 384 – Genesis provenance trail

Produce an append-only, hash-linked record of declared inputs and transformations: constant-source declaration, source artifact generation, manifest assembly, leaf generation, Merkle tree construction, and identity export. Each step records a canonical payload hash and references prior step hashes.

Avoid circular dependency between provenance and PIC: finalize provenance from source/build/commitment steps without the PIC fingerprint; the PIC may then reference the completed provenance hash.

A hash-linked trail detects later changes to the record but does not prove declared sources/tool versions were truthful. Signed attestations and independent reproduction are separate evidence.

**Implementation:** `scripts/build_provenance.py` creates a deterministic canonical-JSON hash chain for the manifest, compressed artifacts, uncompressed digit files, and draft Merkle root. Its v1 verifier enforces the exact ordered six-step schema, strict field types and digest encodings, unsigned/PIC-exclusion metadata, predecessor links, terminal hash, and equality between the outer Genesis root and the final root payload. The PIC fingerprint is intentionally excluded to avoid circularity. The trail is explicitly unsigned.

**Tests:** `scripts/test_provenance.py` covers deterministic output, payload tampering, reordering, outer-root mismatch, envelope/step tampering, and malformed structures.

**Acceptance:** Canonical serialization, valid predecessor links, unique ordered step indices, tamper detection, and agreement between terminal root and Genesis artifacts. The trail never changes consensus Genesis root.

## Traceability

| Idea | Status | Primary location | Required test / acceptance | Invariant |
|---:|---|---|---|---|
| 372 | IMPLEMENTED; local tests passed | `chain/x/pyramid/module`, `chain/app/app_config.go` | No blocker interfaces; app wiring tests | Genesis unchanged |
| 373 | IMPLEMENTED; Python and Go identity tests passed locally on 17.12.2026 | `chain/x/pyramid/types/identity.go`; `scripts/genesis_identity.py`; `docs/GENESIS_IDENTITY_FINGERPRINT_V1.md` | Cross-language canonical fingerprint vectors | Root unchanged |
| 374 | IMPLEMENTED; included in locally passing full Go suite on 17.12.2026 | `chain/x/pyramid/keeper/audit.go`, `audit_test.go` | Audit tests, full chain tests, `go vet ./...`, and `go build ./...` passed locally | Read-only; Merkle remains DRAFT_NOT_FROZEN |
| 375 | IMPLEMENTED; gRPC/REST gateway and full Go suite passed locally on 17.12.2026 | `chain/proto/inpinity/pyramid/v1/query.proto`, generated sources, `chain/x/pyramid/keeper/query.go` | Unit, gRPC, REST gateway, full chain tests, vet, and build passed locally | Read-only, bounded to 1,024 digits |
| 376 | BLOCKED | Future proof-query contract | Merkle freeze, independent review, ADR gate | No unapproved consensus semantics |
| 377 | IMPLEMENTED; full Go suite, including app production-Genesis fixture, passed locally on 17.12.2026 | `chain/x/pyramid/keeper/roundtrip_test.go`, `chain/app/pyramid_production_genesis_test.go` | Keeper semantic round-trip and production App import/export/import/export tests passed locally | Canonical Pi/Phi bytes, lengths, hashes, geometry, and root preserved; raw JSON/gzip bytes are not the semantic contract |
| 378 | PARTIALLY IMPLEMENTED; Python artifact and mutation tests passed locally on 17.12.2026; manifest schema expansion remains unapproved | `scripts/genesis_merkle.py`; `scripts/build_provenance.py` | Manifest/artifact mutation tests | No competing Genesis truth |
| 379 | IMPLEMENTED; query compatibility and full Go suite passed locally on 17.12.2026 | `docs/API_CONTRACT.md`; `chain/x/pyramid/keeper/query_gateway_test.go` | Response fields, Base64 bytes, REST mapping, and protobuf compatibility | Protobuf fields stable |
| 380 | BLOCKED; no documented prior store-state version exists | Future test-only migration fixture | Requires a real predecessor schema and migration contract | No invented migration or ConsensusVersion bump |
| 381 | IMPLEMENTED; positive preflight and Python negative-path tests passed locally on 17.12.2026 | `scripts/preflight.py`; `scripts/test_preflight.py` | Offline PASS plus missing-directory and malformed-manifest FAIL paths | No secrets or consensus mutation |
| 382 | IMPLEMENTED; Go/Python synthetic vector and production identity checks passed locally on 17.12.2026 | `scripts/export_identity.py`; `scripts/genesis_identity.py`; `chain/x/pyramid/types/identity_test.go` | PIC schema, shared 228-byte vector, deterministic production fingerprint | Export only |
| 383 | IMPLEMENTED as DRAFT reference regression; Go and Python production-root tests passed locally on 17.12.2026 | `scripts/genesis_merkle.py`; `scripts/test_genesis_merkle.py`; Go Merkle tests | Production root equality plus existing independent leaf/padding/internal-node vectors | Existing root unchanged; Merkle remains DRAFT_NOT_FROZEN |
| 384 | IMPLEMENTED; strict envelope, six-step order, links, terminal hash, and root binding tests passed locally on 17.12.2026 | `scripts/build_provenance.py`; `scripts/test_provenance.py` | Determinism, tampering, reordering, metadata/root mismatch, malformed input | No circular hash or root mutation |

## Delivery order

1. Phase A: 372 and 379.
2. Phase B: 373, 374, 377, 378.
3. Phase C: 375.
4. Phase D: 380, 381.
5. Super-Ideas: 382, 383, 384; 383 builds on existing Python tools.
6. Phase E: 376 only after all gates are satisfied.

Each phase requires focused tests, the complete Go test suite, `go vet`, `go build`, reproducible artifact checks, and explicit confirmation that Genesis root and source artifacts are unchanged.
