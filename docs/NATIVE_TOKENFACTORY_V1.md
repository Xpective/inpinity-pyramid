# Idee 400 — Native Tokenfactory: isolated policy candidate

20.12.2026 · DRAFT / keine App-Registrierung. Der Projektinhaber
beauftragt die Weiterentwicklung auf main. Claim-/Fee-/SDK-Freigaben
bleiben offen. Bezug: Ideen 54–55, 131, 170, 191–193,
[SLOT_CLAIM_SPEC](SLOT_CLAIM_SPEC.md), [Creator Registry 398](CREATOR_REGISTRY_V1.md),
[Economy 399](INPI_ECONOMY_ENGINE_V1.md), [Modulplan](MODULE_ARCHITECTURE.md).

### 400. Immutable Creator Supply Charter

Ein Creator-Token erhält einen eigenen unveränderlichen Brutto-Cap
und einen getrennten Zähler für tatsächlich gemintete und verbrannte
Einheiten. In diesem Kandidaten kann der Creator zusätzlich seine
Mint-Befugnis endgültig schließen. Diese Regeln sind ein Vorschlag
für Creator-Tokens, nicht eine bereits beschlossene globale
Tokenfactory-Policy. Die native INPI-Cap-Regel bleibt separat.

| Domäne | Zuständigkeit |
|---|---|
| Genesis/Slot | x/pyramid, read-only |
| Claim und ein aktives Projekt | zukünftiges x/creator |
| Denom-Policy, Creator-Admin, Cap und Mint-/Burn-Historie | zukünftiges x/tokenfactory |
| Kontobestände und aktueller Supply | vorhandenes SDK x/bank |
| Handel, LP-Anteile, Lock und Incentives | spätere AMM-/Escrow-Domänen |

## Ausführbarer Kandidat

chain/x/tokenfactory/policy ist eine isolierte, rein funktionale
Go-Bibliothek ohne Keeper, Speicher, Protobuf, Bank-Zugriff, Msg-Server
oder App-Integration. Create nutzt hypothetische CreatorView-Daten;
es prüft weder Claims noch Signaturen. Ein-Projekt-Regel und
Denom-Kollision werden anhand des gelieferten Snapshots geprüft, nicht
gegen persistenten State. Die tatsächliche Autorisierung muss x/creator
im selben atomaren SDK-Übergang liefern; kein Guardian-Gate.

Vorgeschlagener Namespace: factory/<synthetische 20-Byte-Hex-ID>/<subdenom>,
lowercase ASCII, Subdenom 3–32 Zeichen, beginnt mit Buchstaben.
Dies ist bewusst KEIN finaler Bech32-Vertrag. Bekannte reservierte
Subdenoms (inpi, uinpi, ainpi, usdc, btc, eth) werden abgelehnt;
das allein verhindert keine Markenimitation oder gefälschte Assets.
Metadaten, echte Adressvalidierung, IBC-Denom-Traces, Registrierung
und Anzeige unabhängig prüfen. Name ist nicht Asset-Herkunft.

Beträge sind kanonische Dezimalstrings mit 256-Bit-Grenze;
arithmetisch math/big, keine Float/uint64-Geldbeträge.
Dezimalstellen 0–18 als Kandidat je Creator-Token. Cap wird bereits
in kleinsten Einheiten übergeben. Admin ist in diesem Kandidaten
unveränderlich der Creator; Mint zunächst nur an ihn, Transfers
später über SDK bank. Holder-Burn ausschließlich eigener verfügbarer
Bestand; keine fremden Bestände, keine Konfiskation. Brutto-Cap
öffnet nach Burn keine neue Kapazität. MintClose permanent im
Transitionsmodell, keine Wiederöffnung, kein Admin-Transfer.
Projektdeprecation, Wiederaktivierung, Migration und Fee bleiben offen.

```mermaid
flowchart TD
    C["x/creator · authentifizierte Claim- und Projektprüfung (zukünftig)"] --> T["Tokenfactory Policy / Cap"]
    T --> P["Atomarer SDK-Übergang (zukünftig)"]
    P --> B["x/bank · Supply / Mint / Burn"]
    P --> R["Tokenfactory · Bruttozähler / Burn / MintClose"]
    B --> D["AMM / Creator-LP (zukünftig)"]
```

Der Kandidat überprüft supply = grossMinted - burned und grossMinted
<= cap anhand eines gelieferten Bank-Snapshots. Mint/Burn liefert
nur einen neuen Record und erwartete Bank-Werte, keine Ausführung.
Records sind Werte mit unveränderlichen Stringfeldern (keine
big.Int-Aliasbildung); sie sind keine fälschungssicheren Belege.
Determinismus ist kein Replay-Schutz. Realer SDK-Übergang benötigt
Signatur, Nonce, atomare State-/Bank-Prüfung, Fee-Abwicklung,
vollständigen Mint-/Burn-/IBC-Pfad-Audit, Genesis-/Export/Restore und
unabhängige AppHash-Reproduktion. Insbesondere externe Burns müssen
mit demselben Zähler reconciled werden, IBC-Escrow und Voucher
dürfen nicht als neue originäre Creator-Emission zählen.
Native INPI darf nie als Tokenfactory-Denom gemintet werden.

## Abnahme

```bash
cd chain
GOMAXPROCS=2 go test ./x/tokenfactory/policy -count=1 -v
GOMAXPROCS=2 go test ./... -count=1
GOMAXPROCS=2 go vet ./...
GOMAXPROCS=2 go build ./...
go mod verify
```

Go-CI nimmt das Paket über die vorhandene ./...-Suite auf.
Kein eigener zweiter Bank-State, keine neue Dependency.
Nächste Voraussetzung: DEC-002 und Claim-/Lock-/Fee-Vertrag,
danach tatsächliche Creator-Registry und Tokenfactory-Keeper
mit SDK-Integrationstests. Keine Token-Erstellungsgebühr von 1.000 INPI
aktiviert (54–55/131 Entwurf); Cap-, Admin-, Lifecycle-, Fee- und
Denom-Entscheidungen vor Freeze ausdrücklich bestätigen.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 400 | Isolierter Policy-Kandidat | chain/x/tokenfactory/policy; 8 Go-Tests | echte Claim-/Bank-/Fee-Autorisierung, State, SDK-Wiring, Freigabe |

Vorheriger Stand 382c3b4 lokal: 77/77 Skripttests, Audit 235/235,
399 Chain-IDs, 70 GOV-IDs, Node 10360 synchronisiert, Git 0/0.

Lokale Abnahme 92e159c: 8/8 Tokenfactory-Go-Tests, gesamte Go-Suite,
Vet, Build und mod verify bestanden, 77/77 Skripttests, Node 10445.
[Creator Assurance 401](CREATOR_ASSURANCE_V1.md) ergänzt getrennte
Lifecycle- und Review-Snapshots; kein SDK-Wiring oder echter Claim.

## 191–193: Lifecycle-Studie

ReplayLifecycle bindet den ursprünglichen Charter, Brutto-Cap und getrennte
Admin-Rolle an eine deterministische Hash-Historie. Adminwechsel zweistufig
(Nominierung/Annahme, Storno möglich); Denom, Creator und Cap bleiben fest.
MintClose bleibt permanent, Burn nur aus geliefertem Eigenbestand.
Metadatenrevision ist ein Hash, kein authentisierter Inhalt. Jede Aktion
prüft synthetischen Bank-Supply und eindeutige Event-ID. Head muss extern
gepinnt werden; keine SDK-Bank-Autorisierung, kein Live-Mint. Admintransfer
ist neuer Studienkandidat und keine produktive Policy-Freigabe.

## Creator Funding Pathways (CA01–CA22, 23.12.2026)

[Creator Attractiveness V1](INPI_CREATOR_ATTRACTIVENESS_V1.md): Token-Erstellung und finanzielle Förderung bleiben getrennt. Pre-Launch Registry, PoC, Milestone Escrow, freiwilliger Token-Lock, Bounty-/Sponsor-Budget und gedecktes Micro-Matching ermöglichen Teilnahme ohne eigenes USDC, aber keine ungedeckten Ansprüche. Allgemeine Claim-/Fee-/SDK-Gates bleiben erhalten.

Kredit frühestens nach 365 Tagen aktiver authentifizierter Projektregistrierung, separat finanziertes und genehmigtes Kreditbudget, Default OFF. Der Projektinhaber präzisiert: 7 der 13 Prozentpunkte des Blockrewards, nicht 7% von 13. Bei vollständiger Creator-Allokation und 100 INPI Reward: 6 INPI Creator, 6 INPI Tilgung, 1 INPI Liquiditätsbeitrag; bei mehreren Creatorn nur anteilig aus dem individuell gebuchten Reward C des Kreditnehmers: R=min(Restschuld,floor(6*C/13)), L=min(floor(C/13),floor(R/6)), CreatorNet=C-R-L. Andere Creator unverändert. Abzug endet bei Volltilgung, keine neue Emission, keine ungefinanzierte Vorauszahlung, keine fremden LP-/Contributor-/Validator-Bestände. L zunächst separat gedeckt verbuchen, nur mit passender Gegenreserve genehmigt in LP einsetzen; R zurück an Kredit-Principal-Bucket. 1:6 Kostenanteil entspricht bei voller Rate rund 16,67% des Principal über die Gesamtlaufzeit, kein APR; separate Rechts-/Budget-/Governance-/Sicherheitsfreigabe.

Keine Tokenfactory-Mint-Authority für INPI. Eigener Creator-Token allein hat keinen anerkannten Sicherheitenwert in V1. Zuständige bestehende Bank-/Reward-/LP-Module atomar abrechnen; Tokenfactory liefert authentifizierte Projekt-/Denom-/Admin-/Supply-Nachweise. Pitrone-Testprodukt zuerst, Kredit optional nach eigenständiger Abnahme. Keine App-Registrierung durch diesen Nachtrag.

### P7 — registry bridge boundary
The new creator.Store read-only charter review and funded Keeper.ReviewTokenAuthority are inputs for a future atomic TokenFactory adapter. They do not call policy.Create (a reserved charter already exists), do not assert bank denom availability, do not install mint permissions, and do not transfer token-admin rights on project rotation. Real authenticated SDK signer, current claim/escrow, denom uniqueness, cap, fees and lifecycle must be reconciled in one atomic future keeper operation. Existing draft hex namespace unchanged. No token minted.

### P8 — isolated SDK keeper candidate (24.12.2026)

The new chain/x/tokenfactory/keeper uses the existing policy.Record and ValidateRecord/Mint/Burn/CloseMint, one separate SDK KVStoreKey named tokenfactory_fixture, canonical records and global operation-ID receipts. Register reads an existing funded creator charter via the injected authority, rechecks chain/root/project/owner/denom/cap/decimals/slot/height, checks zero bank supply/module balance and metadata collision, and registers zero supply. Mint rechecks the funded charter; burn is restricted to the holder's spendable balance; mint closure is irreversible and does not require active project. All mutations and receipts are staged in one SDK CacheContext and bank deltas checked before publish. No production module account or permission is installed. No metadata write, admin transfer, fee, Msg, IBC, Genesis export/import or app registration. Host must authenticate actor and derive operation ID from actual transaction position, audit all bank paths and guarantee atomic context; caller-supplied ID alone is not consensus replay protection.

TestPitrone uses a cap of 1,000,000 whole tokens (1,000,000,000,000 units at 6 decimals), full mint, transfer 250,000, holder burn 100,000, supply 900,000, cap not reopened, close, restart, duplicate receipt, wrong chain, corrupted supply, rollback after debit, and unchanged mock native supply. Tests use actual SDK stores and simulated bank/authority, not actual BankKeeper or signed messages. The earlier P7 charter of 1,000,000 base units remains a separate smaller test fixture. No live token or assets; SDK CI pending.

P8 follow-up: existing CitizenBankClaim SDK fixture mounts the unregistered factory key and exercises zero-supply registration with the actual SDK BankKeeper and funded creator authority, within an unpublished cache. Authenticated deposit precedes fixture charter creation; no signed factory Msg. Duplicate registration/operation, unchanged creator store, parent-cache isolation and rejected mint after escrow refund are authored. SDK v0.55.2 bank port method signatures checked against upstream source. No mint module permission installed; successful mint/burn remain simulated-bank fixture only. CI execution pending.

### K1 — consolidation and regression review (24.12.2026)
Base f60abf0ffe1f4d2d8b9bf86535b1d4e1ba291ba8. Verified GitHub repository-checks 51465459649 completed success (all four jobs); previous 51464967232 also completed success including strict preflight regression. Go 51465459754 all six jobs queued; no Go SDK success claimed. Static review found missing fmt import in chain/app/citizen_bank_test.go from P8; restored import, no behavior change. TokenFactory historical receipt read now reuses current record validation, rejects malformed actor/amount/action and invalid supply deltas/cap; newly written receipt checked before cache publication. Historical receipt need not equal current supply; semantic validation is not cryptographic inclusion or complete historical journal proof. Added isolated SDK regression for closing mint before gross cap, burn after close, historical receipt and corrupt receipt rejection; not executed here. No new module, permissions or production routes.
Actual local standalone reruns with Go 1.23.2 / Python / Node: architecture boundary test including 17 negative subtests PASS (blobs b4e2ea9ddd44487ec07943def659baf4bd942be9, 282876ee50429583399bf4f7257aca8843e042e2); creator policy 10/10 PASS (66be76ff1b25760c71ae73c456bfdc4882517004, 11d3dcdbd228b0cac74d676ee62ef751efff6aba); wallet/tx 5/5 PASS and JS observation 15/15 PASS (same exact P12 blobs). These are actual byte-checked standalone source tests, not full SDK compilation or production certification. All 94 formal gates still open for independent acceptance. Prioritize compilation and verified CI before K2; no migration or activation.

### K3.2B.1 — open project entry and Citizen multi-launch redesign (24.12.2026)

User decision supersedes the earlier requirement that every project must start with a mature Citizen deposit and the earlier global one-project-per-owner model. Project start must be available to authenticated wallets without Citizen; qualified Citizens may launch multiple projects. Distinguish project preparation, independent launch approval, charter reservation, token creation, minting, and funded incentives. Interpretation for the first-launch candidate: one independently approved self-funded launch without Citizen; additional launches require current Citizen qualification. This first-launch funding condition and counting archived launches conservatively toward lifetime history are proposed safeguards, not independently approved economic terms. No numeric Citizen project ceiling chosen. Project registration does not itself grant funding, credit, native rewards, mint rights, or a Pyramid claim. Existing 365-day Citizen eligibility, 30-day claim-linked cooldown, separate credit eligibility after 365 days and personal 13-point allocation repayment rule remain unchanged for their applicable paths; do not impose claim cooldown on public draft creation.

Evidence: preceding e0ddb95 complete Go-CI 51566954021 six jobs and repository-checks 51566954154 four jobs all passed. New ProjectDraft records in existing creator Store Genesis/projectData optional Drafts field (legacy empty encoding unchanged), wallet-scoped names, chain identity, time, height, tx and msg indices, canonical ordered uniqueness. Test-only MsgStartCreatorProject uses SDK owner signer. No Citizen, deposit, token charter, global namespace reservation or claim needed; no bank calls. Bounded 4096-record diagnostic fixture, not user quota. Authored signed SDK regression extends previous lifecycle: non-Citizen peer project start at height 2, no bank movement or token authority, persisted draft through existing recovery images, same draft name in different wallets, duplicate, foreign signer and two-message rollback. Existing funded project path unchanged; drafts do not automatically promote into charter. Future explicit promotion must bind same wallet/name and immutable draft receipt, not introduce duplicate project authority.

Add isolated ReviewLaunchAccess candidate policy: independently authenticated prior launch count and current qualification, own funding and approval required for launch, count overflow rejected. First launch without Citizen passes; additional launches require Citizen, not repeated 1000-INPI deposits. No automatic economic permission, lifetime history is not yet a persisted authenticated launch count. Actual local Go 1.23.2 test TestLaunchAccessFirstAndAdditional passed all 9 cases; go vet passed. Tested blobs 1ab0f9fd8eb1cc044467ec37af2a7a6943c7c2bc and 60386b93fd1b11357250066d6a841c4d84e6404f. SDK tests authored, new CI pending.

Mandatory next K3.2B.2: versioned multi-project registry/index migration replacing ByOwner single-denom with deterministic owner-to-project/denom set, explicit project/slot binding, unique global project and denom indices, per-project archive/cooldown and immutable retired-denom history; maintain backwards compatibility and atomicity. Update directory replay, Store.Manage bind and archive, tokenfactory policy Create and ReviewTokenAuthority together. Preserve per-project claim/provenance where applicable; first non-Citizen launch needs explicit non-claim origin rather than a fabricated claim/Genesis slot. Bind immutable public launch history and exact admission evidence to the SDK transaction, guard first-launch replay/archiving/owner rotation, prove qualification for additional launches, and retain separate shared budget/credit checks. No extra entitlement from multiple projects or repeated use of one claim/reward receipt. Existing v2 one-charter guard remains intentionally enforced until migration and integration tests pass. Do not mark multi-launch runtime or first public token launch implemented merely because the detached access policy passes. Next signed lifecycle management, project provenance, TokenFactory integration. No live migration, actual funds, new mint or production permissions. All K2 policies remain unchanged.

### K3.2B.2a — deterministic V3 portfolio index candidate (24.12.2026)

Base `a82beab3adfb273a9d2913e66c5d1f431e825817`. Actual Go-CI 51574028745 job 159399469099 ordinary Go tests, vet and build completed success (including the signed public draft fixture), independent snapshot and P2P jobs passed. Repository-checks 51574028690 all four jobs passed. Extended Go integration jobs not all complete at inspection. No production acceptance.

Add registry.PortfolioIndex version 3 candidate and read-only Store.PortfolioIndex projection. Existing validated v2 registry and bound action journal remain the only state owner. Preserve unbound pending reservations, bound current and archived projects, original charter and slot, creator handle, controller and archive timestamp. Deterministic sorted denomination rows; owner-to-all and owner-to-live denomination sets, live controller index, globally unique bound name including retired names, denomination-to-row index, historical slot-to-denomination sets. Validate original zero-supply charter using existing factory.Create; reject duplicate denominations, bound names, live slots, invalid status/time and invalid identities. Historical slot reuse in legacy archives is represented, not erased; current live slot collision is rejected conservatively. Current controller rotation does not change original creator's historical index. Verification requires independently reconstructed source rows, not self-authenticating index data. No stored V3 authority, no migration of v2 or actual TokenFactory access, no newly admitted project. Drafts remain outside charter indices. Counts represent all charter reservations including pending/archived, NOT authenticated completed public launches. Limit 4096 rows for diagnostic projection only.

Authored regressions: multiple distinct current charters and archived charter of same creator, controller separation, canonical ordering, no input mutation, index corruption and invalid row rejection; SDK projection of original unbound reservation, archive and re-open with a different name, preserved retired records, unchanged exported state and reconstruction after export/import. No local execution claimed for these new tests; full SDK CI pending. This is the index foundation, not completed multi-project migration.

Next K3.2B.2b: versioned persistent authoritative registry transition with compatible migration/export/import, exact per-project bind/management/archiving and TokenFactory authority changes together. Preserve old v2 state until tests prove migration. K3.2B.3: explicit first public self-funded launch origin without invented Pyramid slot, authenticated funding/approval and lifetime launch consumption. K3.2B.4: multiple qualified Citizen launches with current custody, distinct claim provenance where applicable, actual launch history and per-wallet aggregate economic controls. Current candidate V3 indexes represent claim-linked legacy charters only; public no-claim launch rows require explicit new origin semantics. No numerical Citizen launch ceiling chosen. Project start without Citizen remains available; one self-funded public launch is the prior documented candidate interpretation. Preserve 365-day eligibility, 30-day claim-linked cooldown, separate credit approval and all K2 economic policies. No live migration, actual funds, new mint or production permission.

### K3.2B.2b.1 — persistent checked portfolio index, isolated fixture (24.12.2026)

Base `e4828f855b8f0d35e7cddc46b54b89980f5af7d1`. Both preceding workflows complete success: Go-CI 51577102800 six of six jobs, repository-checks 51577102687 four of four. Includes actual ordinary Go tests/vet/build, independent SDK snapshot and P2P sync, regular/memo networks, four-validator AI multi-epoch job and new offline contract event reader Python checks. No production gate closed.

Integrate the V3 derived portfolio index in the existing creator Store, not a new independent registry. Optional Portfolio field in Genesis and projectData keeps legacy empty encoding unchanged. InstallPortfolioIndex is an explicit test-only cache transition at the exact specified height with nonempty chain identity and SHA-256 pin of the complete prior canonical export. Reject wrong height/pin and repeat installation. Preserve existing source journal and charter rules. Write the derived canonical index and version marker together with the original state in one cache; recompute after existing successful mutations, reject absent or inconsistent marker and reject a stored projection which differs from the validated source rows. Genesis import validates supplied projection before rebuilding; export includes the projection if installed; module validation checks it too. Existing legacy fixture can still import legacy exports. This is persistence of a derived V3 index, NOT the authoritative multi-launch migration or a production upgrade. A coherent replacement of the journal, index and version marker is not independently authenticated; external state trust remains required. No runtime path is installed by chaind. Keep the 4096-row diagnostic limit separate from product policy.

New SDK regression authored: wrong height/hash, no state changes on rejection, successful one-time transition, bind/activate/pause/archive, new legacy-compatible charter, historical original-owner indexing, exact export/import, reject inconsistent imported and stored index, reject missing marker, no parent-state change on corrupt child-cache attempts. No local execution claimed for this SDK test; full new CI pending. Existing single-current-charter rules in registry.Check/OpenBatch and actual TokenFactory authority remain unchanged. Next K3.2B.2b.2: versioned authoritative launch records with independently validated history, explicit project and denom binding, multiple concurrent distinct charters with qualified Citizen, atomic archive/role operations and token authority based on the exact project, rather than global owner lookup. Then K3.2B.3 public first self-funded launch and K3.2B.4 qualified additional launches; do not fabricate claim slots for public projects. Preserve user-approved open project start, multiple launches after Citizen qualification, one Citizen lock rather than one per project, separate credit and shared budget controls. Generic smart-contract deployment remains distinct from Creator economic launch.

#### SC.1 — pinned Cosmos EVM candidate manifest comparison

Inspected actual main chain/go.mod blob 27b289cfe69006a0425556c795aa2ea8ccfd76bc and upstream cosmos/evm v0.8.0 commit 1c66b7619e68d300c69127c7db9697f4ace9eee9, go.mod blob 97ae0ec1561867c32f6ca1fc5eea1a456a7c5272. Source: https://github.com/cosmos/evm/blob/1c66b7619e68d300c69127c7db9697f4ace9eee9/go.mod. Exact manifest comparison, not a compiled compatibility result:

| Dependency | Existing chain | EVM candidate |
|---|---|---|
| Go | 1.26.11 | 1.26.12 |
| Cosmos SDK | v0.55.2 | v0.55.2 |
| CometBFT | v0.40.1 | v0.40.1 |
| store/v2 | v2.0.0 | v2.0.0 |
| cosmossdk.io/log/v2 | v2.1.0 | v2.1.0 |
| ibc-go/v11 | v11.2.0 | v11.3.0 |
| go-ethereum | v1.16.8 indirect | v1.17.8 requirement, replaced by github.com/cosmos/go-ethereum v1.17.2-cosmos-0 |

Candidate also replaces keyring, gin and btree; goleveldb replacement matches existing chain, while existing chain has sonic/libp2p/webtransport replacements that require compatibility review. Dependency-module replace directives are not automatically inherited by the main Go module. Upstream evmd/go.mod uses a local replacement for github.com/cosmos/evm, so its example manifest is not itself an independent integration pin. No change to chain/go.mod or production runtime in this batch. Exact pinned candidate revision is not necessarily the newest or a security-approved release. Next SC.1b: separate disposable dependency/build profile on pinned source, examine full resolved module graph and replacement conflicts, run upstream and native regression suites, verify native denomination/precision/fee and state commitments; only then SC.2 real deployment of factory and interacting contracts, receipts/events, rollback and restart. Keep production architecture guard closed. No live migration, actual funds, new mint or production permissions.

### K3.2B.2b.2a — factory registration history and exact charter selection (24.12.2026)

Base `b294ed0168fe095f1370859c64db880a18cc3253`. Actual Go-CI 51582036066 job 159426224036 regular Go tests, vet and build passed; independent snapshot, P2P, regular and memo network jobs passed. Repository-checks 51582036062 completed success (4/4). Extended native/AI jobs still running at initial inspection. This confirms persistent V3 derived index candidate, not authoritative multi-launch migration or production acceptance.

Add ReviewLaunchHistory to existing isolated TokenFactory keeper. Bounded complete diagnostic scan of its current record/receipt namespace (65536 keys, not a product quota). Reuse State and Operation validation, require exactly one valid register receipt per factory record, reject orphan/missing/duplicate registrations, duplicate project identity and unexpected keys; preserve original creator, immutable denom and registration receipt regardless of mint closure or current controller. A successful zero-supply factory registration counts as a consumed launch opportunity; drafts, unregistered charters and contract addresses do not. This is a conservative candidate interpretation of first-launch admission, not proof of actual token sale or completed deployment. Coherent replacement/deletion of records and receipts is not detected without independent state trust. No historical per-operation replay proof. ReviewNextLaunch derives count from this diagnostic instead of caller-supplied count, uses existing ReviewLaunchAccess, checks actual native fixture escrow for additional registrations; funding/approval flags are trusted host inputs, not transaction parameters or proof. No persisted reservation or new authority, not called from Register. Actual Register still requires existing claim-linked creator authority. Before public activation implement authenticated approval and own-funding evidence, atomic count/consumption and scalable indexed reads, plus explicit public origin without fabricated Pyramid slot. New fixture tests use existing SDK multistore, synthetic bank and synthetic authority to register two distinct zero-supply charters, close mint, check lifetime count, owner separation, first-launch conditions, additional launch denied without native custody, missing/duplicate/orphan receipt, bad actor, unknown key, cache isolation, LevelDB commit/reopen and wrong chain. This does not certify real native bank, positive additional-Citizen launch or first public launch.

Extend existing ProjectAction with optional Denom on bind only; omit empty field for legacy encoding. Explicit denom must match original bound charter during replay; funded SDK opening now derives the exact denom from factory.Denom and passes it to bind. Ambiguous implicit selection fails instead of choosing first matching owner. Other action types cannot carry denom. Existing v2 one-charter and cooldown checks remain intact. Authored SDK regression covers wrong denom, foreign owner, no state changes, exact binding, forbidden non-bind field, altered historical event and export/import. No local execution claimed for the new SDK regressions; fresh CI required. Next authoritative v3 transition: per-project live indexes and immutable origin, replay-safe legacy archive handling, actual public and Citizen launch admissions integrated with Register and signed lifecycle; no parallel registry. Preserve one Citizen lock, additional launches for qualified Citizens, open project creation, shared economic limits and all K2 rules. SC.1b isolated EVM dependency build remains open; no change to go.mod. No real funds, live migration, mint permission or production activation.

### K3.2B.2b.2b — explicit multi-charter registry V3 fixture transition (24.12.2026)

Base `be39ad4938f04229fafb9f650c79b1e9dae8ab29`. Actual Go-CI 51585336461 completed success (6/6, job 159437227754 regular Go tests/vet/build passed), repository-checks 51585336407 completed success (4/4). Previous launch history and exact charter binding tests passed. No production acceptance.

Extend the existing authoritative reservation Snapshot with explicit MultiVersion=3 and canonical owner-to-denomination sets (ByOwnerSet); retain empty legacy ByOwner in V3, old V1/V2 encodings when optional fields absent. RebuildMulti verifies distinct live claim slots, original zero-supply factory charters, current unavailable denominators, historical claim and per-slot archive cooldown, sorted owner sets and exact denomination indexes. OpenBatch routes to the V3 branch only for a V3 snapshot, still requires eligible Citizen history, existing claims and 30-day claim-linked wait. One Citizen lock can support multiple distinct claim-linked charter reservations. No generic public launch, no fabricated claim, no new token issuance. V2 remains default.

Store.InstallMultiRegistry is a separate explicit isolated cache transition after InstallPortfolioIndex, exact context height and prior canonical export SHA-256 pin, nonempty chain, nonretroactive time, validates prior V2 and reconstructs slot archive timestamps from existing journal. No registered SDK upgrade. Persist distinct V3 authority marker alongside existing checked portfolio marker; reject marker mismatch/downgrade. Existing directory and journal remain sole ownership source; multi-mode requires explicit denomination for new bindings, retains legacy implicit historical bindings, separates live charter management per project, unique live slot, preserves original creator/handle/controller semantics and historical retired denom. Archive updates per-slot cooldown and rebuilds live indexes; unrelated active charter must remain valid. Legacy owner archive map retained; V3 historical opening validation uses replayed per-slot archive times, validated against persisted archive-slot index. This deliberately scopes the prior 30-day archive cooldown to the reused slot in V3, not every project of that wallet. Migration of V2 first verifies the previous rules; independent state trust still required. Token authority review now resolves exact project/owner/denom membership in V2 or V3, and the funded bridge still checks actual current escrow. Rotation still does not transfer token rights.

Authored regression tests: pure registry multi-charter distinct claim test, duplicate slot/denom, foreign claim, ineligible admission, cooldown and index mismatch; SDK fixture pinned migration prerequisites, wrong height/hash/no mutation, repeated transition, simultaneous active charters, explicit bind, wrong actor and mismatched denom, archive isolation, retired denom rejection, one-second-short slot reuse, legitimate reuse after cooldown, exact export/import, corrupt archive index and missing version marker. No local execution claimed; full pinned SDK CI pending. SDK store test uses synthetic lock/claim observations and directly invoked fixture methods; not authenticated multiple real launches, not proof of actual funded native deposit in the new V3 transition. No production wiring.

Next K3.2B.2b.2c: verify CI, exercise migration of nonempty archive histories, signed native V3 multiple charter lifecycle and exact funded factory authority. K3.2B.3: explicit public origin independent of Pyramid slot, authenticated first self-funded launch admission and atomic factory registration/launch count; K3.2B.4: current native Citizen qualification for additional registered launches. ReviewNextLaunch is still not wired to Register; no claim that public launch or multi-launch execution is complete. Preserve user-approved open project entry, one Citizen lock for multiple projects, separate shared credit/reward budgets, no new numerical user quota. SC.1b isolated EVM dependency/build proof still open, no change to chain/go.mod. Existing K2 policies and F1–F6/H1–H10 remain unchanged. No live migration, actual funds, new mint or production permissions.


### K3.2B.3d — outer transaction cache and recovery boundary (candidate)

New regression `TestFactoryOuterLaunchCacheAndRecovery` covers nested existing Register, outer discard without receipt/count, retry, publish once, disk reopen and replay rejection at zero supply. No keeper/schema changes or actual public funding consumed. Future public launch must use the same outer cache for authenticated evidence allocation, Creator promotion and TokenFactory registration, preserving existing lifetime counts. Project Compatibility Manifest is a future derived read model over existing native registration and versioned SC contract/artifact references keyed to immutable origin; it grants no mint/upgrade authority. See masterplan for CI failure correction and explicit acceptance sequence.


### K3.2B.3g — indexed registration history candidate

Optional versioned derived index in existing factory KV store, source pin and exact height transition, canonical sorted original receipt/charter pins, marker and independent full reconciliation. Register atomically updates index alongside record/receipt; mint/burn/close leave immutable pins unchanged. Indexed reads validate existing authoritative records, avoid normal cache scans; full audit detects omitted index rows. No new authority or production activation; 4096 fixture bound, not product quota. Public launch funding consumption and scalable bounded production index remain open. See masterplan for acceptance and limitations.


### K3.2B.3h — funded receipt guard (isolated candidate)

Existing Receipt gains optional Funding evidence for new isolated claim-linked funded fixture; no legacy encoding change. Unexported read-only source port supplies independently reconstructed terms/allocation and reviewer policy, checks exact intent, original authority, signed evidence and current Citizen for additional launch; no production implementation. Funding/approval refs unique across indexed funded receipts, stage with record/receipt/index and outer cache, revalidate at historical registration height on recovery. Legacy Register remains separate fixture and is not public admission. Actual funding settlement evidence, public origin authority, signed routing and scalable production index remain open. See masterplan for limits and tests.


### K3.2B.3m — public launch admission review candidate

`ReviewPublicLaunch` composes actual dedicated draft-funding observation with signed charter review, existing factory operation/denom/metadata checks, reconciled index, unused evidence and lifetime Citizen rule. Returns detached zero-supply charter and candidate evidence, not a stored receipt. Existing claim-only Register/State validation unchanged. Versioned public charter + factory state and atomic signed registration still required; no native mint or new authority.


### K3.2B.3p — public registration fixture

RegisterPublicFixture re-runs existing public admission and stages Creator journal and factory record/receipt/index in one outer SDK cache, with cross-store audit. Explicit PublicSchema with empty legacy claim fields; receipt carries actual public origin and funding proof. No public lifecycle actions or mint; no registered signed route. Cross-store audit detects orphan rows and mismatched receipts, not proof of arbitrary database authenticity. Exact CI required, see masterplan.


### K3.2B.3q — signed public registration fixture route

Test-only MsgRegisterPublicProject owner signer annotation and bounded canonical payload (existing intent plus attestations) route to RegisterPublicFixture with host-controlled policy. Signed integration test replaces host-only successful commit with actual signed ABCI transaction, verifies later-message failure rollback, retry, receipt/index/portfolio and recovery. No new state writes outside coordinator, no production Protobuf/API, mint or lifecycle activation. Full CI required.


### K3.2B.3r — signed registration provenance

RegisterSignedPublicFixture derives versioned transaction hash/height/position/actor/intent/network observation from trusted Finalize context. Original funded receipt and index pin persist it atomically; duplicate positions rejected. Host-only legacy receipts preserve absent field. No standalone inclusion proof, production route, mint or lifecycle activation. Full CI required.


### K3.2B.3s — native Citizen multi-launch integration regression

Existing ReviewNextLaunch is exercised through actual signed public registration and initialized native Citizen escrow, synthetic principal, exact consensus-time maturity boundary and refund/relock/recovery tests. First launch without Citizen; second requires current custody; third denied after withdrawal and immature relock. No production wiring, new economics or public mint. Exact CI required; same-transaction launch-before-refund policy and historical admission evidence remain open.


### K3.2B.3t — multi-launch gas test correction

First signed launch and provenance accepted in isolated CI. Second registration exceeded 1M gas in expanded fixture; full completion not yet established. Keep first-phase budget, bounded 5M second-phase test ceiling and actual per-transaction gas instrumentation in named verbose CI. Existing security assertions retained. Full scans remain P0 scaling blocker, no production fee/gas limit change. Historical Citizen receipt evidence and launch/refund ordering pending.


### K3.2B.3u — point lookups and historical Citizen admission

Existing full reconciliation now returns validated rows for same-call reuse. Explicit optional InstallLaunchPoints derives fixed count and per-registration keys (project, denom, operation, evidence, position) from original receipts; same-cache append and independent completeness audit. Direct reads do not establish completeness on their own. Synthetic SDK gas scaling regression at 1/10/100/1000; real signed registration remains full-journal fixture. Additional public launches capture existing current native Eligible history and vault coverage in optional receipt CitizenAdmission, replay at original opening second; not current authorization or independent inclusion proof. Legacy bytes retained; mint/lifecycle disabled. See masterplan for gates.


### K3.2B.3v — historical admission reconciliation

Full cross-store audit now checks original mature Citizen observation against existing validated escrow journal prefix, and prior registration count against complete receipt ordering (exact for different heights/known signed positions; mixed legacy positions constrain possible ranks). Later refund/relock does not rewrite history. Timestamp-only escrow cannot prove same-second ordering or historical bank coverage; optional legacy receipt fields stay unchanged. One validated Creator load replaces duplicate V4 prerequisite/journal reads. No new authority or public lifecycle activation. See masterplan for gates.


### K3.2B.3w — public lifecycle authority candidate

PreviewPublicLifecycle reuses existing gross-cap, own-spendable burn and irreversible close policy; proposed active owner mint, owner pause/resume, paused and permanently closed archive, holder rights retained. ReviewPublicLifecycle binds actual reconciled signed public charter and original registration plus bank snapshot and unused operation. No plan grants authority; public State/Execute remain zero-supply and fail-closed. Archive and ongoing eligibility choices are candidates; future versioned actual BankKeeper fixture and signed lifecycle receipt replay required. See masterplan for gates.


### K3.2B.3x — atomic public lifecycle fixture

ExecutePublicFixture joins existing signed charter review, scoped project-only bank deltas, Creator status change and original factory receipt namespace inside one SDK cache. Optional lifecycle head and sequenced receipts replay from original zero supply and reconcile final gross/burn/closure/status; original registration pin unchanged. Native denom rejected and native supply/actor/module balances checked. Existing generic Execute remains disabled for public records. No ordinary app mint permissions; actual App regression exercises zero-supply status actions, synthetic bank regression exercises mint/burn. Signed lifecycle operations and real BankKeeper scoped module permissions remain next. Exact CI required.


### K3.2B.3y — scoped settlement and signed status

Fix prior unused import CI failure. Per-operation bank mutation port checks module, exact project coin, authenticated actor and mint/burn direction; no account permissions installed. Test-only signed status adapter derives operation from actual SDK bytes and msg index, denies mint/burn. Recovery receipt deletion/mutation and signed status rollback/replay tests authored; CI pending. Actual real BankKeeper signed supply changes and full signed position receipts remain open.


### K3.2B.3z — measured gas and signed status recovery

Fix duplicate local in App regression. Check signed NOVA receipt IDs, heights and predecessor sequence, recover both archived project states and all five signed receipts from actual database image. Exact CI required. Confirmed prior synthetic gas measurements: owner count 3273 and fixed project lookup 15958 at 1/10/100/1000 records; full history reaches 12806631 at 1000. These measurements do not cover full lifecycle or production fees. Real BankKeeper mint/burn permissions remain disabled pending successful lifecycle CI.

### K3.2B.4a — isolated actual BankKeeper signed supply fixture

Test-only copied permission configuration, extra factory module account and blocked normal transfers, exact PITRONE bank mutation wrapper and additional mint restriction on its copy. Ordinary app remains unchanged. Signed lifecycle optional execution position binds actual tx hash/height/index/actor/original intent and replay; test fork checks cap, rollback, transfer, holder burn including archive, recovery and native conservation. Synthetic test units; fresh CI required. No live permissions or inclusion proof.

### K3.2B.4b — cross-project supply and reserve observation

Existing full scan checks signed positions across projects; ReviewProjectSupply emits per-denom bank-backed report, VerifyProjectSupplyInventory compares independently enumerated supply and rejects orphan factory denominations. ReviewProjectLiquidityBacking observes exact candidate native/project balances for active signed project; pool identity and LP custody/authorization remain false. Report is not authenticated Explorer query or economic authority. Overlay repair and tests in masterplan. No new permission or pool activation.
