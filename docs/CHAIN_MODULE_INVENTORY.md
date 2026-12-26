# Chain module inventory

## Aktueller Modulabgleich — 25.12.2026

> **Deep Mainnet Audit 25.12.2026:** [Modul-Scores, fehlende Fähigkeiten, Mermaid, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--deep-mainnet-audit-und-superierung). Basis `580413c`: alle drei Workflows erfolgreich, 13 Jobs PASS/1 übersprungen, 12/12 EVM-Kandidatentests und separater H=90-Boundary-Replay PASS. Keine Produktionsfreigabe. DEC-022 Scope explizit entscheiden.

Quellverzeichnisse: x/pyramid und x/chain sind regulär registriert. Acht Fachmodule einschließlich x/pyramid, x/monetary, x/subbatch, x/citizen, x/creator, x/tokenfactory, x/validator und x/ai; mit Scaffold x/chain insgesamt neun. x/monetary privates natives Review-Profil, die übrigen projektspezifischen Kandidaten sind nicht als reguläre Produktivmodule abgenommen. SDK auth/bank/staking/distribution/slashing/gov/upgrade/authz/feegrant/vesting/epochs/evidence/consensus und IBC/Transfer/ICA/Tendermint/SoloMachine bereits wired; keine parallelen Implementierungen erfinden. Native EVM/FeeMarket/RPC, vollständige Custody-/Write-Journal-Kontrolle, dynamischer Proof-Trust und unabhängige Betreiber fehlen als Produktionsfähigkeit. Die detaillierte Modul- und Missing-Capability-Matrix steht im Audit. Frühere Abschnitte behalten ihre historische Prüfbasis.


> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** read-only architecture inventory
- **Reviewed:** 2026-12-18 (targeted update at d040853; historical test evidence retained)
- **Branch:** `main`
- **Scope:** `chain/app`, `chain/x/chain`, `chain/x/pyramid`
- **Rule:** this document records the current wiring. It does not authorize deleting or migrating a module.

## 1. Canonical application location

The Cosmos SDK application lives under `chain/`. Its Go module is `github.com/xpective/inpinity-pyramid/chain`, with Cosmos SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0 and Go directive 1.26.11.

The application entry points and module wiring are in:

- `chain/app/app.go`
- `chain/app/app_config.go`
- `chain/cmd/chaind/`

Both custom modules currently live under `chain/x/`.

## 2. `x/pyramid` — domain module

Current source layout:

- `chain/x/pyramid/keeper/`
- `chain/x/pyramid/merkle/`
- `chain/x/pyramid/geometry/`
- `chain/x/pyramid/module/`
- `chain/x/pyramid/types/`

The keeper currently stores five canonical state items through Collections:

| Item | Stored type | Purpose |
|---|---|---|
| `PiDigits` | `[]byte` | Canonical Pi fractional digits |
| `PhiDigits` | `[]byte` | Canonical Phi fractional digits |
| `GenesisSlotRoot` | `[]byte` | Genesis Merkle root |
| `CompleteRows` | `uint64` | Number of complete rows |
| `SlotCount` | `uint64` | Number of slots |

The Genesis keeper validates the complete input before its first write, rejects re-initialization, stores uncompressed canonical digit bytes, and reconstructs and revalidates the transport Genesis during export.

The module is registered through Depinject and app configuration. It is included in InitGenesis before `x/chain`. As reviewed at d040853 (2026-12-18), it is no longer included in BeginBlockers or EndBlockers and does not implement those hooks.

### GenesisInfo query

The `GenesisInfo` query is implemented and registered:

- Proto definition: `chain/proto/inpinity/pyramid/v1/query.proto`.
- Generated query Go types and REST gateway code are versioned.
- The keeper serves read-only metadata from canonical stored state.
- Pi/Phi SHA-256 values are computed from the stored uncompressed digit bytes.
- The module registers the gRPC query service and generated REST gateway route.
- REST endpoint: `/inpinity/pyramid/v1/genesis_info`.
- Unit tests cover canonical metadata, the uninitialized-state error and response-byte isolation.

### Digits, audit and rarity (2026-12-18)

- `Digits`: read-only gRPC/REST query, `/inpinity/pyramid/v1/digits/{sequence}/{start_index}/{limit}`; exactly pi/phi, zero-based fractional range, limit 1–1024; no proof. Keeper gRPC/gateway tests exist; independent live-node invocation remains open.
- `AuditGenesis` uses validated ExportGenesis; no independent persisted digest comparison or repair.
- `rarity` v0.1 is an off-chain reference only; no consensus, keeper, reward or Genesis wiring.
- `x/ai` candidate exists but is not registered in the normal app. Tagged temporary overlay tests passed locally at d040853, not a production activation.

See [current project status](PROJECT_STATUS_2026-12-18.md).

### Local end-to-end verification

A local single-validator test node was started with the small DefaultGenesis (2 complete rows, 4 slots), using the isolated home `/tmp/inpinity-genesisinfo-localnet` and chain ID `inpi-genesisinfo-local-1`.

Observed checks:
- REST GET to `/inpinity/pyramid/v1/genesis_info` returned HTTP 200.
- The API's Pi/Phi hashes and digit lengths matched values independently recomputed from the compressed genesis transport data: 6 checks passed.
- The API Merkle root matched the root stored in the genesis: 1 check passed.
- The project's Go `merkle.GenesisRoot` function then recomputed the Merkle root from the decompressed Pi/Phi digits and 4-slot count. The resulting 32-byte root matched the genesis root byte-for-byte.
- CometBFT status later reported block height 88 and `catching_up=false`.

This verifies the REST gateway path and data consistency for the small test genesis. It is not a production-genesis test, not a second independent Merkle implementation, and not a formal Merkle protocol freeze. The REST gateway invokes the registered gRPC service, but a separate direct gRPC client invocation (for example via grpcurl) was not performed.

## 3. `x/chain` — generic scaffold still wired into the app

Current source layout:

- `chain/x/chain/keeper/`
- `chain/x/chain/module/`
- `chain/x/chain/types/`

The keeper is a generic parameter keeper. Its state currently consists of a single Collections item:

- `Params collections.Item[types.Params]`

The module includes generic Params and Msg/Query plumbing, including query handler registration and service registration. Its keeper constructor accepts store service, codec, address codec and authority.

This module is not merely an abandoned directory: it is still actively wired into the application.

### Confirmed application references

In `chain/app/app_config.go`:

- the `x/chain/module` package is imported for module registration;
- `chainmoduletypes.ModuleName` is included in BeginBlockers;
- it is included in EndBlockers;
- it is included in InitGenesis;
- its module configuration is composed in `appConfig`.

In `chain/app/app.go`:

- `chain/x/chain/keeper` is imported;
- `App` exposes a `ChainKeeper` field;
- Depinject populates `app.ChainKeeper`.

Therefore deleting `chain/x/chain` now would break the current app wiring or require a coordinated migration. No files have been deleted or moved as part of this inventory.

## 4. Decision and migration gate

The target domain architecture remains Pyramid-first: `x/pyramid` is the project-specific protocol module. The generic `x/chain` scaffold is not the target domain model, but its current app integration must be removed deliberately.

Before removing `x/chain`, all of the following must be completed and reviewed:

1. Decide whether its generic Params functionality is intentionally discarded or whether any required parameter belongs in a specified module.
2. Remove its app-config registration and module ordering references in a coordinated change.
3. Remove its keeper injection and `App.ChainKeeper` exposure in a coordinated change.
4. Search the complete repository for remaining imports, type references, tests, CLI dependencies, genesis entries and generated protobuf references.
5. Verify the app's module version map and genesis behavior after the migration.
6. Run Go tests, vet and build from a clean checkout; verify Genesis export/import and local chain startup.
7. Review the resulting diff before deleting the old module files.

Until these gates pass, retain `chain/x/chain` unchanged.

## 5. CI placement and current result

GitHub Actions discovers workflows under the repository-root `.github/workflows/` directory. Workflow YAML files stored under `chain/.github/workflows/` are nested inside the application directory and are not discovered as repository workflows from that location.

The active root workflows are:

- `.github/workflows/ci.yml` — repository/Python checks;
- `.github/workflows/go-ci.yml` — Go checks.

For the documented repository revision, both workflows completed successfully:
- `repository-checks`: run ID `50089860679`;
- `go-ci`: run ID `50089860550`.

These results establish success for those recorded runs, not a guarantee about future commits.

## 6. Next implementation order

1. Complete the production-genesis export/import round-trip with all 1,000,000 slots.
2. Complete the 100-block, controlled restart/restore and independent AppHash verification gate.
3. Prove reproducible protobuf generation and a clean-checkout build.
4. Keep direct gRPC-client verification separate from the already successful REST-gateway integration check.
5. Only then prepare a separately reviewed `x/chain` migration proposal.

The small DefaultGenesis REST test does not replace production-genesis validation. This inventory is descriptive, not a consensus or state-layout change.

## Update 157–175: compiled architecture inspection

`chaind architecture-profile` constructs a fresh in-memory app with an
isolated temporary home. Enumerates actual registered modules, compiled
version map, default Genesis modules, explicit KV store probes, configured
module-account permissions and compiled dependency versions. The probes
are not a complete store enumeration; compiled versions are not the live
upgrade store. No module registration, keeper or store layout changed.
IBC v1/v2 transfer, ICA host/controller and Tendermint/SoloMachine light
client routes are already wired in app/ibc.go. No external connection
or EVM execution enabled. x/chain remains registered and must not be deleted.
`production_readiness.py` compares the profile to the reviewed pins, rejects
unexpected candidate activation and compares a supplied Genesis/export
module set to the compiled default. It reuses both native projections and
builds a dependency review graph, never an executable upgrade schedule.
Disposable cold restore now checks the actual exported SDK state against
that compiled profile. New CI/local acceptance pending.

Zusatz: optionaler `--source-inventory` erfasst getrackte Go-/Proto-Dateien
in app, x, proto und chaind, gruppiert Pakete/Tests, bindet Dateihashes
und listet textuelle x/chain-Referenzkandidaten. Kompilierter VCS-Stand
wird getrennt gegen den sauberen Checkout geprüft. Kein vollständiger
semantischer Referenznachweis und keine Löschfreigabe.

Korrektur nach Go-CI 50897116650: tatsächlicher SDK-Export enthält 19
Module, Default-Genesis 23; runtime, 06-solomachine und 07-tendermint
(je Version 0) sowie consensus (Version 1) fehlen. Letzteres wird laut
app/export.go separat als ConsensusParams exportiert. Bei fehlendem
consensus in app_state verlangt der Review top-level Blockparameter;
das ist keine vollständige semantische Prüfung der Parameter. Diese
bekannten Auslassungen werden explizit berichtet, andere fehlende oder zusätzliche Module
weiter abgelehnt. Beide signierten Quorum-Drills bestanden; Cold-Restore
brach zuvor an der zu strengen Modulgleichheit ab. Neue CI ausstehend.


> **25.12.2026 — Custody-Teilstand:** Incremental claim lifecycle review and negative regressions authored under `chain/offchain/monetary/`; exact CI and production integration pending. No new gate closure or score promotion. See [production harmonization](PRODUCTION_HARMONIZATION.md#2026-12-25--batch-0102-incremental-claim-lifecycle-review).


> **25.12.2026 — Custody-Teilstand:** Claim cycle DNA and dynamic diagnostic journal plus actual Citizen/Rarity keeper cross-check authored; exact CI and remaining authenticated sources pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-25--claim-cycle-dna-dynamic-invariant-journal-and-keeper-cross-check).


> **25.12.2026 — Custody-Teilstand:** Keeper-history-derived Citizen occurrence provenance, ordered source matching and compact SDK-to-dynamic-journal replay authored. Isolated provenance test passed; exact CI and remaining authenticated liability sources pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-25--verified-citizen-cycle-provenance-and-compact-sdk-journal-bridge).


> **25.12.2026 — Custody-Teilstand:** Positive signed Rarity and expiry roster checks, explicit carried journal cycles and known/unverified source classification authored; exact CI and remaining authenticated owning sources pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-25--positive-rarity-explicit-liability-evidence-and-carried-claim-cycles).


> **25.12.2026 — Custody-Teilstand:** Combined positive Citizen/Rarity test, explicit keeper/journal opening links and Rarity reserve/expiry replay authored. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-25--combined-positive-custody-occurrence-links-and-rarity-entitlement-transitions).


> **25.12.2026 — Custody-Teilstand:** Supply delta/counter review, immutable active occurrence-link recovery and conservative funded-vault coverage authored; exact CI and actual additional owning-source adapters pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-25--supply-transition-review-durable-active-provenance-and-backed-vault-classification).


> **26.12.2026 — Custody-Teilstand:** Actual SDK cache supply rehearsal, immutable closed claim receipts and owning-store reserve/payment observations authored; exact CI and remaining liability sources pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--actual-sdk-economic-rehearsal-closed-claim-receipts-and-source-observations).


> **26.12.2026 — Custody-Teilstand:** Committed SDK supply proof test, cumulative replay archive and scoped funded-vault transition review authored. Exact CI pending; no gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--committed-supply-proof-replay-archive-and-scoped-vault-lifecycle).


> **26.12.2026 — Pflicht-CI-Reparatur:** committed supply fixture inventory failure; explicit previous-block fee sweep and full transfer/bank diagnostics added. Exact CI pending; no gate promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--required-ci-repair-committed-supply-transition-inventory).


> **26.12.2026 — Pflicht-CI-Reparatur:** exact 45 INPI validator distribution leg identified in committed bank/event evidence; independent plan and allocation membership proof corrected, CI pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--exact-committed-validator-distribution-regression-repair).


> **26.12.2026 — Economic-state consolidation:** locally verified compact replay core transferred to chain; funded entitlement transition and actual IAVL cache/reopen tests authored. Exact SDK CI and additional owning sources pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--compact-persistent-replay-core-entitlement-budget-isolation-and-sdk-recovery-candidate).


> **26.12.2026 — Authenticated Creator admission:** compact successor rebased onto exact validator distribution repair; signed source proof and four IAVL recovery acceptance authored. SDK CI and actual network drill pending. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--rebased-compact-replay-acceptance-and-authenticated-creator-source).


> **26.12.2026 — Eternal economic consensus candidate:** compact replay core published; burn membership, actual Citizen closure and committed-head SDK migration tests prepared. Local 20 tests passed; new SDK/Comet acceptance pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--authenticated-burn-memory-full-citizen-closure-and-committed-replay-migration).


> **26.12.2026 — Private EVM replay consensus candidate:** actual signed EVM cache/compact-root network and migration tests, Rarity disposition proof and strict missing-owner boundary authored; isolated kind compatibility passed. New SDK/network acceptance pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--private-evm-replay-consensus-rarity-disposition-provenance-and-owning-source-boundary).


> **26.12.2026 — Dynamic trust and economic owner candidate:** bounded upstream adjacent validator verification, retained Hybrid owner lifecycle, and compact logical work guard authored; 21 isolated replay tests passed. Actual SDK/validator acceptance and three native owning sources pending. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--sequential-validator-trust-persistent-hybrid-owner-book-and-compact-work-guard).


> **26.12.2026 — Trust and settlement candidate:** immutable trust cursor and conflicting-header freeze, checkpoint-bound owner intent and adaptive aggregate replay budget authored. 22 isolated replay tests passed; new SDK/Comet/owner acceptance pending. Sequential CI required. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--persistent-trust-cursor-authorized-hybrid-settlement-review-aggregate-execution-budget).


> **26.12.2026 — Sequential integration and owner memory:** a74ee45 published; single successor consolidated with native uinpi writer rehearsal and paged owner-history identity archive (12,288 → 12,290 synthetic identities tested). SDK acceptance and complete row retention remain open. No gate/score promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--sequential-acceptance-native-uinpi-writer-rehearsal-and-retained-owner-identity-archive).


> **26.12.2026 — Recovery and acceptance consolidation:** full closed-row payload recovery locally tested at 4,096 synthetic rows, proof-bound validator allocation planning (NOT funding authority), explicit eight-test Go acceptance gate authored. Single replacement successor, actual SDK CI pending. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--full-closed-owner-payload-recovery-authenticated-validator-allocation-ceiling-explicit-economic-acceptance).


> **26.12.2026 — Trust fixture repair:** seven of eight named economic Go tests passed on 920bb47; private directory profile corrected without weakening archive security. Actual SDK gas: 128 inserts, 9,156,733 total, 71,536 integer mean, 109,930 max. Repair acceptance pending. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--economic-acceptance-repair-private-trust-archive-fixture).


> **26.12.2026 — Routed funding and sealed archive candidate:** targeted trust-fixture repair published on main; atomic pre-distribution fixture and signed owner archive generation manager prepared. Exact new archive source locally tested; 10-test acceptance and SDK extensions pending. No new monetary rights or pruning. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--atomic-validator-routing-rehearsal-and-sealed-owner-archive-generations).


> **26.12.2026 — Native F1, batch gas and complete archive chain:** discarded actual SDK F1 route and committed-baseline batch gas tests authored; three-generation recovery passed locally, typed checkpoint/migration rehearsal pending. Single consolidated successor, 12-test acceptance, no new funding permissions or pruning. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--native-f1-rehearsal-measured-sdk-batch-guard-and-complete-archive-migration-review).


> **26.12.2026 — SDK batch visitor repair:** 11/12 economic tests passed on 636a521, including actual discarded F1 route and archive recovery; SDK iterator exhaustion semantics corrected in fixture, full keyspace check retained. Repair CI pending. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--sdk-batch-recovery-iterator-repair).


> **26.12.2026 — Protected vault and archive commitment candidate:** 11/12 economic tests passed on 636a521; iterator repair 6d252a9 passed full Go test stage. Protected F1 fixture, shared block-budget planner and signed archive commitment prepared; planner locally tested; new SDK acceptance pending. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--protected-vault-identities-shared-block-budget-review-and-signed-archive-commitment).


> **26.12.2026 — Scoped firewall and upgrade continuity:** 6d252a9 fully CI-confirmed, f40edfd published on main. Scoped vault send permit and single-validator two-binary synthetic archive commitment tests authored; clustered 64-identity stress locally passed with 8 conflicting batches rejected. Fifteen-test acceptance prepared, no production activation. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--scoped-vault-send-firewall-clustered-congestion-review-and-real-two-binary-archive-continuity).


> **26.12.2026 — Persistent vault and four-validator upgrade candidate:** f40edfd fully CI-confirmed, 1c1c2ca published and 15-test Go stage passed. Actual committed H2/H3 vault fixture, membership-backed liquidity/Creator reconstruction and scheduled H30 four-validator two-binary owner archive drill authored. Sixteen named acceptance executions and new tagged CI step prepared; no new tests claimed passed, productive source coverage remains 2/5. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--persistent-native-vault-settlement-owner-proof-reconstruction-and-four-validator-scheduled-upgrade).

### 2026-12-26 — Production Testnet Master Audit

> **Production Testnet Master Audit 26.12.2026:** [Bewertung, Prioritäten, 66 Verbesserungen, Vergleiche und automatisierter Release-Pfad](PRODUCTION_HARMONIZATION.md#26122026--production-testnet-master-audit-und-automatisierter-release-pfad). Basis `5aeaafb`, 12/12 EVM-Kandidatentests, 16 Economic-Ausführungen und neuer H30-Upgrade-Schritt PASS; Custody 2/5, Testnet-Index 47.84 (heuristisch), keine formale Freigabe. Vollständigen Head-CI-Status gesondert prüfen.
P0 zuerst: exact CI, Scope/DEC, 5/5 owning sources, native Monetary, complete writes, reguläre VM. Kein Gate oder Runtime durch diesen Audit aktiviert.

[Gemeinsame Prüfung mit dem privaten Liquiditätsbuch](PRODUCTION_HARMONIZATION.md#gemeinsame-prüfung-mit-dem-privaten-liquiditätsbuch) · Der neue Keeper-Prüfpfad verbindet Citizen, Rarity und die belegte Hybrid-Reservierung. Creator und Vault bleiben ungeprüft. Keine zusätzliche Bankberechtigung oder Modulregistrierung.

[Custody-Nachweis f9f8b89](PRODUCTION_HARMONIZATION.md#gemeinsame-prüfung-mit-dem-privaten-liquiditätsbuch) · 3/5 Quellen im gemeinsamen privaten SDK-Test bei H112–115 einschließlich Neustart. Citizen, Rarity und Liquidity sind dort geprüft. Creator, Vault und der reguläre Betrieb bleiben offen.

### 2026-12-26 — Abend-Audit

> **Abend-Audit 26.12.2026:** [Fünf Custody-Quelltypen, Scores, 45 Korrekturen und native/EVM-Release-Lanes](PRODUCTION_HARMONIZATION.md#26122026--abend-audit-fünf-custody-quelltypen-und-regulärer-release-pfad). Basis 7b3053f; letzter bei Erstprüfung vollständig grüner Stand 1c29e8a, 5/5 private Quelltypen und 17 Bewegungen, keine produktive Freigabe. Testnet-Planungsindex 51.64 (heuristisch); DEC-022 EVM für 1.0 deaktiviert, SC-CI bleibt Pflicht. Head-CI gesondert prüfen.
5/5 private Quelltypen sind kein vollständiger produktiver Custody-Kern. P0: reguläres natives Wiring, authentifizierte vollständige Multi-Owner-Quellen, bounded Proof-Collector, Write- und Fee-Coverage. Keine Runtime-/Gate-/DEC-Aktivierung.


> **26.12.2026 — Bounded denomination proof pages:** f930848 fully CI-confirmed; denomination-index selection, streaming bank verifier and committed-page diagnostic authored with boundary/negative regressions. Existing 4096-account and 16 MiB proof limits retained. New CI pending; no productive scope promotion. [Evidence boundary](PRODUCTION_HARMONIZATION.md#2026-12-26--bounded-native-denomination-inventory-and-streaming-bank-proof-pages).

### 2026-12-26 — Nacht-Audit

> **Nacht-Audit 26.12.2026:** [Native Flow, Proof-Skalierung und 45 Korrekturen](PRODUCTION_HARMONIZATION.md#26122026--nacht-audit-native-flow-integrität-proof-skalierung-und-produktionskomposition). Basis 9eb84d3, f930848 alle drei Workflows grün, 22 gemeinsame private Bewegungen, 147 sends in elf Performance-Übergängen, median −46.04% ns/op; Testnet-Planungsindex 54.36 (heuristisch). Private Runtime, 256-Flow-Window und 4096-Konten-Cap bleiben Blocker. Head-CI gesondert prüfen.
Keine Runtime-, Parameter-, Scope- oder Gate-Aktivierung.
