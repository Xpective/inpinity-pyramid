# V14 – Community knowledge sync, reputation and static laboratory

Local extension of the existing V13 community SQLite database. No new
registry, monetary ledger, spending permission, or production migration.

- Explicit schema upgrade adds a model marker and revision-keyed vector index.
  Sync validates the current active catalogue in a single transaction, removing
  superseded/withdrawn entries and validating existing vectors against source.
  Retrieval refuses stale indices; the search and context share one SQLite
  read snapshot. Vectors are binary hashed term features expanded via V13's
  concept dictionary, not learned embeddings. A dedicated read-only entry point
  in `chain/ai-engine/community_bundle_context.py` exposes this source context.
  It is callable, but not installed in the existing model inference loop.
- Reputation derives independent-review-relative evidence from existing
  contributions, lessons, economic identity policies and reuse proposals.
  No score, token holding, payment or competence attestation is created.
  Host identity and review authenticity remain external. Counts can change
  when an active revision is withdrawn. Historical reuse proposals are labeled
  as such; they are not settled payments or independently verified usage.
- Static laboratory parses Python AST and JSON, flags selected risky calls and
  imports, unassessed file types and stale/incomplete dependencies. Uses the
  existing declarative product simulation, not a VM. Never evaluates public
  source. Bounded paginated batch review checks its catalogue pin across pages.
  No automatic reward approval. Static checks do not prove safety.

Limits: 10,000 active bundles; retrieval up to ten contexts, maximum 1 MiB
context body; 25 reviews per batch. These are fixture bounds. No vector ANN
service, multilingual trained model, independent catalogue checkpoint, service
scheduler, model integration, sandboxed execution or actual ABI/VM verification.
Database/hash consistency is not protection against a consistently replaced
store. Future integration: authenticated source sync, embeddings model pin and
reindex, real isolated VM workers with network/secret denial, resource limits,
provenance attestations, explicit operator review. All production gates open.
