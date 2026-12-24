# Unique Citizen access — V19 local candidate

User-approved rule: Unique scripts, bundles and shared prompts are visible and usable only by qualified Citizens with 1,000 INPI deposited and 365 days of qualification. Citizen-to-Citizen sharing is explicit; it is not public publication. First ordinary project launch and public bundles remain unchanged.

## Authority and boundary

Use existing `chain/x/citizen/lock` and `escrow` as the sole eligibility/custody authority. The native fixed deposit is `1000000000000000000000 uinpi` (18 decimals); maturity is `365*86400` seconds of uninterrupted coverage. Historical admission and present rights are different. Conservative assumption until clarified: refund or underfunding revokes new Unique access and a new lock restarts maturity. No separate staking or Citizen ledger. No change to native issuance, custody or ordinary launch access.

`escrow.ReviewUniqueAccess` is a detached, read-only SDK candidate calling existing `nativeEligible`, `lock.Replay` and `nativeSnapshot`. The host must independently authenticate the wallet/session and current committed network, genesis, height and app hash. The existing native fixture is not production activation. No proof verification or RPC server is added. The Go adapter requires SDK CI; local Python tests use synthetic host views.

`contract_unique_citizen.UniqueService` is a local service boundary, not a deployed authorization service. Each list, context and publication request resolves the current verified host observation, then rechecks before release/commit. Caller-supplied eligibility or a cached historical flag is not an allowed substitute. No caller receives the server key. The server must have a trusted private directory, protect the key and database, prohibit access through public workers, and implement wallet authentication, current finalized-state verification and revocation before live use.

## Storage and sharing

Store Unique prompt/script/bundle documents as authenticated encrypted V18 AES-256-GCM envelopes in an isolated private database. The item, owner, revision and preceding envelope are bound to the ciphertext; only explicitly shared active current revisions may be read. Metadata returned by list is also gated. An authenticated owner can withdraw their own entry even after losing eligibility; this operation discloses no content. Public catalog discovery, public archive, reward, execution, and model-training permissions are not granted. Shared content remains untrusted source data, not AI instructions. Bundle payloads are text candidates and are not compiled or certified by UniqueService.

Production still requires service deployment, wallet login, verified native state, external monotonic checkpoint and rollback protection, rotation/backup of keys, per-session context/cache isolation, authorization review, rate limits and integration tests. A user who already saw a prompt cannot be made to forget it; redistribution by a human is not cryptographically preventable. Trusted database operators can see restricted row metadata; the encryption key is held by the service. No live migration, financial activation, or new economic authority. All 94 production gates remain open.
