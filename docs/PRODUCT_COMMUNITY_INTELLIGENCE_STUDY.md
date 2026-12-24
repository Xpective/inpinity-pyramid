# Community Collective Script Intelligence — V13 local study

Baseline: V12 Community Library and its existing `revisions`, `heads`, `epochs`, `rewards` tables. This is a detached local development candidate, not an installed native chain module. No on-chain migration, issuance, permissions, production gate closure or payment activation.

| Approved feature | Local implementation |
|---|---|
| Semantic Bundle Search | Deterministic DE/EN concept expansion, exact/related term ranking across current public catalog; explicit 10,000-row fixture bound; no embeddings. |
| AI Learning Journal | Immutable review-pinned lessons with publication and test evidence references, bounded to 256 per revision; current public revision context only. |
| Bundle DNA | SHA-256 provenance path, exact publication/content revalidation, fork and version integrity; depth 64. |
| Dependency Genome | Explicit review-pinned dependencies to exact publication versions, missing/stale status, graph bound 1,024; dependencies must be declared in predecessor order. |
| Creator Royalty Tree | Root author and reviewed contributor groups share one fixed per-use proposal; deterministic integer remainder handling, conserved amounts, no second reward ledger. |
| Proof of Contribution | Host-pinned substantive review and Python AST comparison (comments/formatting/docstrings ignored), exact normalized logic deduplication across reviewed publications. |
| Anti-Sybil Guardian | Externally supplied fixed economic-identity grouping per epoch; alias grouping, same-party/controller/reviewer checks, per-group budget and reuse caps, replay by root+product and evidence. |

## Data migration and authority

`upgrade(path)` is a one-time transaction on a **disposable local V12 DB**. Existing publication, epoch and reward rows are unchanged. Existing epochs with V12 reward history cannot enroll in the new reward policy. The legacy reward API and old-format reward inserts are blocked after upgrade; the new path shares the same `rewards` table and records royalty splits in the same transaction. SQLite trigger only blocks known old format, not a malicious database administrator. Back up before upgrade. No automatic migration of production or monetary state.

`configure_epoch` references an existing synthetic budget, with separate immutable identity/reward split policy. An example in tests uses 10 base units per verified integration, 40% for the original group and the balance split equally across other distinct reviewed groups. This is **not an approved economic rate**. Small amounts unable to give all groups at least one base unit are rejected. Multiple independent bundle roots may be used in a single product; the same lineage cannot claim twice for a product across revisions or forks. No downloads or self-reuse qualify. Groups are supplied by a trusted host; the fixture does not establish real identity or detect all Sybil actors. Proofs/lesson evidence must be verified outside the adapter. Python AST equality is not semantic equivalence, originality, a license audit, or code quality; non-Python-only contribution proofs are not supported. No rewards for journal entries are automatically created.

`retrieve` provides bounded read-only source material for a future AI tool. No source is an instruction; no model training, autonomous code changes, API service, live LLM integration or automatic execution. If publication changes between search and retrieval, fail closed. For large catalogs use paginated discovery until indexed semantic retrieval is implemented. No claim of semantic relevance completeness. Local integrity checks do not protect against coordinated database replacement; external checkpoints and host attestation remain required.

## Tests

`cd chain/scripts && python3 -m unittest -v test_contract_community_intelligence`.
The fixture covers 120 public bundles, DE/EN concept search, source budget, fork and revision provenance, stale dependencies, reviewed lesson visibility, cosmetic/duplicate Python logic, group alias/caps, independent roots sharing one product, royalty conservation, concurrent single-budget reservation, legacy insert rejection and preservation of old rows. All economic values are synthetic.
