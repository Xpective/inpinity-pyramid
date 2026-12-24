# Idee 398 — Creator Registry: State Contract & Decision Gate

Stand 20.12.2026 · DRAFT / keine Claim-Implementierungsfreigabe.
Quellen: [Claim Spec](SLOT_CLAIM_SPEC.md), [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md),
[385–391](IDEENKATALOG_ERWEITERUNG_385-391.md),
[Module Architecture](MODULE_ARCHITECTURE.md), [Decisions](OPEN_DECISIONS.md).
DEC-002 bleibt OPEN. Die Zustimmung zu GOV-069/070 ist keine
Auswahl des Block-/Slot-Modells oder Geldpolitik.

### 398. Creator Provenance Envelope

Vorschlag: ein versioniertes Herkunfts- und Zuständigkeitsmodell
für den späteren x/creator-Vertikalschnitt. Ein Creator-Nachweis
verknüpft unveränderliche Genesis-Identität mit separatem Claim- und
Projekt-State, niemals mit einem sozialen Score. Die folgenden
logischen Felder sind keine eingefrorenen Protobuf-Tags oder KV-Präfixe.

| State / Referenz | Zuständigkeit | Invariante |
|---|---|---|
| Chain-ID, Genesis-Root, Koordinate, Pi/Phi | x/pyramid / Chain-Kontext | unverändert, read-only |
| Claim-Record: Slot, Account, committed Height/Tx/Msg, Creator-Key | zukünftiges x/creator | eindeutig je Slot, nicht übertragbar in V1 |
| Creator-Index: Account -> eigene Claim-IDs | zukünftiges x/creator | vollständig, konsistent mit Claim-Records |
| Aktives Projekt: Account -> Denom/Claim-Referenz | zukünftiges x/creator | maximal ein aktives Projekt pro Creator |
| Denom-Admin / Supply | zukünftiges x/tokenfactory + SDK bank | keine doppelte Supply-Wahrheit |
| Citizen-Lock-Eligibility | noch zu entscheidender Lock-State-Owner | nicht aus Wallet-Saldo oder SC ableiten |
| Herkunftsbeleg / NFT | zukünftige separate Schnittstelle | Format/Transferregeln offen, kein automatisches Mint |
| Humanity Vault, SC, Aid Vote | getrennte Governance-/Fondsdomäne | keinerlei Creator-Eligibility, Claim-Vorteil oder Staking-Power |

Vorschlag Provenance Envelope: versionierte Chain-ID, Genesis-Root,
Slot-Koordinate, Claim-ID und bestätigter Ausführungsbezug, optional
verifizierter Merkle-Pfad sowie Projekt-Denom. Genesis-Mitgliedschaft
ist kein Nachweis für heutigen Besitz; ein authentifizierter
State-Proof für Claim/Projekt und ein vertrauenswürdiger Header sind
zusätzlich nötig. Keine endgültige Hashkodierung vor Review.

```mermaid
flowchart TD
    P["x/pyramid · immutable"] --> C["x/creator · Claim Registry (geplant)"]
    L["Citizen Lock · Owner offen"] --> C
    C --> T["Tokenfactory · ein aktives Projekt"]
    C --> E["Creator Provenance Envelope"]
    T --> E
    H["Humanity Fund · getrennte Domäne"] -. "keine Claim-Rechte" .-> E
```

## Entscheidungsvorlage und Freigabe

Empfehlung DEC-002: A als reine Blockreferenz, H0 = initial_height,
auch leere committed Blöcke referenzieren; keine Slot-Verbrauchslogik,
kein Cursor, nach 1 Mio. keine weitere Genesis-Referenz. Claims
separat, unabhängig von Blockreferenz, erst nach bestätigter
Eligibility und atomarer Ausführung. Nicht als Beschluss behandeln.

Vor Code: DEC-002 normativ entscheiden, Lock-Owner und genaue
Denomination/Claim-Fee (DEC-008/010), Achsenbehandlung (DEC-013/014),
Rarity/NFT optional separat, Projekt-Lifecycle und Admin-Transfer
spezifizieren. Die 1.000-INPI-Lock-/365-Tage- und 1.000-INPI-Fee-
Vorschläge aus SLOT_CLAIM_SPEC bleiben Entwurf. Keine Guardian-
Autorisierung, keine Wallet-Migration, kein Social-Credit-Claimbonus.

Vorgesehene Reihenfolge nach Freigabe: Proto/State/Genesis-Vertrag,
Keeper-Invarianten und App-isolierter Test, Msg/Query mit
atomarem Fee-/Claim-Übergang, anschließend Projekt-Lifecycle
und erst dann Tokenfactory-Integration. Kein leeres Modul-Scaffold.

## Abnahmevektoren zur späteren SDK-Suite

| Fall | Erwartete Invariante / offene Semantik |
|---|---|
| Erster/letzter gültiger Slot, außerhalb der Million | Geometrie exakt, kein Wrap-around |
| Zwei Claims für gleichen Slot im committed Block | höchstens einer erfolgreich, Reihenfolge und Fee atomar testen |
| Ante-Fehler, fehlgeschlagene Msg, mehrere Msgs | kein partieller Claim, SDK-Gas-/Rollback-Details festlegen |
| Qualifying Lock unterbrochen | kein Anspruch aus früherem Lock; exakten Owner-Vertrag entscheiden |
| Zweites aktives Projekt | ablehnen; Deprecation/Migration vorher normativ definieren |
| Restart/Restore/Replay | gleiche Indizes und AppHash bei identischen committed Daten |
| Donation/Tier/Guardian | keine Claim-, Admin-, Mint- oder Konsensbefugnis |
| Alle erlaubten State-Änderungen | Genesis-Root und gespeicherte Ziffern unverändert |

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 398 | Spezifikationskandidat | dieses Dokument; künftige SDK-Integrationstests | DEC-002, Lock/Fee/Projekt-Lifecycle, Proof-Format, Freigabe |

Kein Keeper, Proto, Claim- oder Ownership-Code in diesem Schritt.

Lokale Strukturabnahme bei `8cc5389`: 46/46 Skripttests, Audit 231/231,
398 Chain-IDs, Git 0/0, Node-Höhe 9959. Kein Creator-Keeper getestet;
DEC-002 und Claim-/Lock-Vertrag weiterhin offen.

[Idee 400](NATIVE_TOKENFACTORY_V1.md) ergänzt einen isolierten
Tokenfactory-Policy-Kandidaten mit synthetischen Creator-Snapshots.
Keine echte Claim-Berechtigung, kein Ersatz für x/creator.

## Teilbestätigung 20.12.2026

Projektinhaber bestätigt Claim-Richtung, ein aktives Projekt und
wünscht einen Monat Wartefrist. [Idee 401](CREATOR_ASSURANCE_V1.md)
interpretiert dies als zusätzliche 30 Tage nach Claim bzw. Archivierung,
mit einjährigem LP-Lock-/Projekt-Audit und dynamischem Projektscore.
Die genaue Zeitsemantik ist Kandidat; DEC-002 und technische Claim-/Fee-/
Lock-Freigaben bleiben offen. Kein Score erzeugt Validatorrechte.

[Integrationsgate 402](PYRAMID_TRANSPORT_INTEGRATION_V1.md): konkrete
DEC-002-Entscheidungsvorlage und direkter read-only gRPC-Test.
Die bestehende Implementierungssperre bleibt bestehen.

## Nachweis im isolierten SDK-Test

Die [Registry-Tests](CREATOR_REGISTRY_MODEL_V1.md) verwenden den
SDK-Multistore für synthetische Claim- und Projektdaten. Im
[Isolationstest](../chain/app/creator_isolation_test.go) liegt die
Millionen-Pyramide unter einem eigenen Schlüssel. Ein Claim und eine
Projekteröffnung am letzten Slot ändern die Commit-Hashes des gesamten
Teststores. Die kanonischen Ziffern und der Genesis-Root der Pyramide
bleiben gleich. Die offenen Entscheidungen gelten weiterhin für die
Aktivierung in der Anwendung.

## Herkunft von Werken im Testmodell

Die [Ideen 311–318](CREATOR_REGISTRY_MODEL_V1.md) verbinden ein aktives
Projekt mit signierten Dateirevisionen und externen Belegen. Der Test
verwendet die Slot-ID und die bestehende Projektbindung. Der vollständige
Herkunftsnachweis aus Idee 398 bleibt offen, insbesondere der unabhängige
Nachweis des aktuellen Chain-Zustands. Es wird kein NFT erzeugt.

### P7 — funded token charter review
Existing citizen escrow now requires reverse vault binding during Eligible in addition to recorded mature deposit and bank coverage. Missing/substituted binding tests are staged in the existing real SDK bank fixture. Store reviewTokenAuthority checks an active bound project, no pending rotation, original claim owner = controller = actor, matching charter denom and registry indexes and nonstale context. Keeper.ReviewTokenAuthority additionally rechecks current escrow eligibility. This is a read-only review of the existing charter, NOT permission to create/mint; future signed SDK message and actual factory/bank state must still be checked atomically. No new registry or store. Original token admin rights do not follow a project rotation automatically; review fails closed until an explicit token-admin migration protocol. No production activation; CI pending.

P7 follow-up: the existing actual SDK BankKeeper test now authors an isolated, unpublished cache scenario from a funded claim through 30-day charter opening, active PITRONE test charter and funded read-only authority review, including wrong owner, insufficient bank backing, no store mutation and loss of eligibility after refund. The underlying deposit is from signed SDK transactions; the charter opening is a fixture call, not a signed Msg. No token mint or live state. Execution pending in full SDK CI.

### K3 entry review (24.12.2026)

K3 follows the regular K2 candidate acceptance and remaining extended CI gate recorded in [Critical Production Masterplan](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). Reuse funded.go, projects.go, citizen_bank_test.go, citizen_messages_test.go and existing tokenfactory keeper; no parallel registry, no weakening of architecture deny guard. Require authenticated native Citizen lock, then signed project lifecycle and bank-backed token creation/mint/burn/recovery in isolated SDK profile. Preserve claim/slot provenance, one active project, 30-day review candidate, 365-day creator credit eligibility and bounded personal 13-point reward allocation (6 principal repayment, 1 liquidity, 6 retained while debt remains; final partial settlement follows existing exact policy). Actual fee/lock approval, real credit funding and production wiring remain separate.

### K3.1B — signed native Citizen and funded claim recovery fixture (24.12.2026)

Base `80a7bca1c641a0c1e76b5f52175ef5c2f9350151`. Both complete workflows passed: Go-CI 51534633044 (6/6) and repository-checks 51534633014 (4/4). This confirms K3.1A actual BankKeeper custody in the unpublished SDK fixture, not a running native release chain.

Extend the existing test-only citizen Protobuf descriptor and fixtureServer with MsgLockNativeCitizen (canonical 20-byte owner, SDK signer annotation). Existing ClaimSlot and ReleaseCitizen handlers and Creator funded release guard reused; the new lock handler calls only explicit native keeper operation, which rejects legacy/uninitialized/wrong-chain profiles. No production Msg or app registration. New signed ABCI lifecycle test on an isolated ordinary SDK app with synthetic pre-funded uinpi and separate stake denomination: two-message lock rollback, wrong chain and wrong signing key, underfunding despite foreign-denom funds, unsolicited donation without entitlement, direct native self-vault send rejected, signed lock, signed replay and premature refund rejection; persist at height 10 and restore via existing recovery image; claim one second before maturity fails, same-second claim/refund rolls back, mature claim succeeds with owner/height receipt; double refund rolls back, exact principal refund leaves donation, relock resets maturity; second restore, verify prior receipt and re-lock state, one-second-short second maturity rejected and next claim accepted. Check actual native bank supply and principal balances throughout plus preserved Pyramid Genesis. Fixture initialization occurs after initial committed block as existing creator tests do, then commits with subsequent blocks. No new mint, real assets, production permissions or live migration. This tests real SDK signatures/ante and ABCI commits but uses synthetic block times and ordinary app (not native-release/CometBFT consensus), not actual elapsed years or production-ready custody. Full new pinned SDK CI pending; authored tests not executed locally. Native transfer restriction and bounded history remain candidate-only; production bank coverage and chain binding remain open. Next verify CI and fix regressions before K3.2 signed Creator project registration/management. All K2 policies and agreed Creator Credit rules retained.

### K3.2A — funded signed project opening (24.12.2026)

Base `8726f5687c9d9fc9e672372f68f9048b497ed091`. Both complete workflows confirmed success: Go-CI 51561436401 (6/6, including job 159357391928) and repository-checks 51561436691 (4/4). K3.1 signed native Citizen and funded claim lifecycle is confirmed in its isolated SDK candidate scope. No production gate closed.

Add OpenProjectFromSDK to the existing creator Keeper. Caller is the externally SDK-authenticated owner, never caller-supplied lock history, claimed time or bank balance. Require exact fixed AssetRoot, canonical handles, current funded Citizen eligibility, append-only extension of previous claim lock history, and nonretroactive time. Reuse registry.OpenFromHistory and Store.Manage bind in one enclosing SDK cache; existing registry is sole state owner. Existing claim ownership, 30-day claim/archive cooldown, one reserved project per owner and retired-denomination rules remain unchanged. New project remains pending, not automatically activated, and no token supply or mint authority is created. For this fixture use one canonical handle as project identifier and factory subdenom; separate creator handle retained. Actual bank denomination collision remains checked at subsequent TokenFactory registration, not certified by opening. Existing charter and bound event retain provenance; independent operation receipt including transaction/message indices remains future K3.2 work.

Extend the existing test-only Msg service with MsgOpenCreatorProject, explicit owner signer annotation, root, slot, name, creator, cap and uint32 decimals checked before uint8 conversion. No production Msg registration. Found a cross-module ordering hazard: historical lock replay applies releases before project openings at equal timestamps. Extend ReleaseFromSDK to reject refund at or before a recorded opening second (including archived bindings); existing claim-second guard unchanged. Adjust legacy test to verify rejection then allow refund one second later. No new lock duration or production fee.

Extend the already tested signed native lifecycle from 19 to 29 disposable ABCI blocks, with a direct negative check of stale historical claim after actual refund, one-second-short project wait, foreign signing key, unowned slot, wrong asset root, decimals narrowing, rollback of refund/open and open/refund in either order, valid signed pending charter, transaction replay, second project rejection, third database image restore, original claim receipt and charter preservation, native supply unchanged and zero factory supply, pending token authority rejected. Synthetic chain times and ordinary SDK app only. Authored new tests; no local SDK execution or new green CI claim. Next K3.2B authenticated lifecycle actions, activation/pause/roles and provenance receipt, after checking the new CI. Preserve K2 policies and agreed Creator Credit rules. No live migration, actual funds, new mint or production permissions.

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

### Contract platform integration (24.12.2026)

See [Critical Production Masterplan SC](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). Each project may reference multiple verified contract addresses, separate from immutable project/charter identity and original Creator/controller history. Bind runtime, network identity, real deployment receipt, code hash and ABI/version. No fabricated contract address or association granting mint/credit rights. One project may contain many interacting contracts; do not confuse contract count with approved economic launches or multiply native rewards by number of contracts. Continue V3 persistent registry transition and native authority checks; no EVM/WASM/SVM runtime enabled in this commit.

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

### K3.2B.2c — signed multi-project lifecycle and legacy archive migration (24.12.2026)

Base `52d69b2c734149f1bf30f7e709f72b2f3ec678dc`. Actual Go-CI 51599152551 job 159483304988 regular Go tests, vet and build succeeded, including V3 registry/store tests. Regular and memo networks, P2P state sync and independent SDK snapshot recovery succeeded; extended four-validator outage/catch-up and AI multi-epoch jobs in progress at inspection. Repository-checks 51599152627 completed success (4/4). No production gate closed.

Add narrow ManageFundedProjectFromSDK to the existing creator Keeper and test-only MsgManageCreatorProject to the existing SDK signer-annotated fixture service. The host authenticates the canonical owner, and the bridge restricts signed actions to activate, resume, pause and archive. For activate/resume, require actual current native Citizen escrow coverage, original creator/controller match, no pending controller nomination, append-only lock history and nonretroactive time; update historical evidence and project action together in one cache. Pause/archive retain the existing project-role checks without requiring active Citizen coverage so protective actions remain available after refund. This original-controller restriction is a conservative isolated-fixture choice; future rotated controller and independent approval policies need explicit review. No new mint or bank permission, no public project launch authorization, no production route. Existing Store.Manage remains a fixture method, not a separately authenticated public entry point.

Extend the existing signed native SDK lifecycle from 33 to 42 ABCI blocks. Explicit host-only pinned V2-to-V3 migration after committed height 33, subsequently persisted by blocks; not a signed migration or registered upgrade. Reject reused live slot and preserve migrated export on failure, open a second claim-linked project with the same already-funded Citizen vault, reject foreign signer and a two-action activation with late failure, activate both distinct projects, verify current funded exact-project token authority and reject mismatched denom, archive first while second stays eligible, preserve historical portfolio, fourth database image restore at height 39 and exact export equality. Refund principal after maturity, verify remaining project loses funded token authority, allow protective pause but reject resume without current custody. Native supply and account conservation throughout, both factory supplies zero, Pyramid Genesis unchanged. This is a signed ordinary SDK fixture using synthetic balances and advanced block times, not an actual public launch, native release chain or real contract deployment. Authored tests, fresh pinned CI required; no local execution claimed.

Additional migration regression starts with existing archived V2 project and migrates exact archive history. Check retained per-slot cooldown, rejection one second before expiry, immediate separate mature-slot reservation, reuse of archived slot with fresh denomination at maturity, historical and live owner sets. No new product wait periods or numeric Citizen project quota. Preserve public project drafts without Citizen, proposed first independently approved self-funded launch, one Citizen lock for multiple projects, independently bounded personal credit and reward budgets. K3.2B.3 remains next: explicit non-claim public launch origin, independently authenticated funding/approval, actual atomic registration and lifetime count consumption; then K3.2B.4 qualified additional token registrations, signed TokenFactory lifecycle, project transaction provenance and credit integration. SC.1b isolated EVM dependency/build gate remains open; no go.mod change or runtime activation. All K2 policies remain unchanged. No live migration, actual funds, new mint or formal production acceptance.


### K3.2B.3a — typed origin reference (candidate)

Public origin derives from the existing authenticated wallet-scoped draft; Pyramid origin derives from existing verified claim history. The pure `policy.LaunchOrigin` envelope and domain-separated pin separate both types and bind canonical network identity, original owner, project and historical transaction position. A public origin has neither Pyramid root nor a claim slot; it does not mint or reserve anything. Independently reconstruct expected origin from existing stores before matching; separately validate approval, funding, current context and launch admission. Existing V2/V3 registry and factory records unchanged. No public registration is enabled by this candidate. Follow existing H9 versioned transition for future persisted origin fields, preserving historical identities and legacy encodings. Exact test evidence in Critical Production Masterplan.


### K3.2B.3b — Project Genesis Passport and Launch Intent (candidate)

Read-only `Store.ReviewProjectOrigin` derives original provenance from existing draft or bound Pyramid project plus claim history. Identity remains historical, independent of controller and archive status. The network genesis hash is host-pinned, not established by this fixture. `policy.LaunchTermsPin` binds origin, exact factory denomination, immutable gross cap, precision, operation and expiry; `LaunchIntentPin` adds independently authenticated funding/approval reference fields. Matching is not verification of those references or consumption of a launch. Future atomic registration must recheck current admission and enforce operation uniqueness. Preserve identity through H9 upgrades without changing current encoding. No new registry or economic authority; tests and integration status in masterplan.


### K3.2B.3c — evidence review and consumption boundary (candidate)

Signed funding and approval attestations bind exact launch terms, stable evidence references and observation heights to distinct host-configured independent reviewers. Signature verification is not a bank or finality proof. Review is read-only and repeatable. Actual single-use authorization must reuse existing factory receipt/history in an atomic Creator+factory transition with stable verified allocation identity and rollback. Legacy registrations cannot be assigned invented evidence. Preserve immutable origin pin as future native/EVM/NFT association, not a separate registry or permission. Detailed CI correction and open gates in masterplan.


### K3.2B.3l — native public draft funding (isolated candidate)

Dedicated authenticated SDK test handler `FundDraftFromSDK` transfers native uinpi via trusted BankKeeper and stores a versioned original observation in the existing Creator state in the same cache, checks exact bank deltas and unchanged supply. Derive stable allocation from signed SDK transaction bytes and position; unrelated transfers do not generate records. Later committed view `ReviewDraftFunding` matches original draft and trusted configuration. No independent proof of commitment, approval, launch, mint, production fee, recipient, refund or custody rights. Legacy absent-field encoding preserved; actual public-origin charter and atomic TokenFactory consumption still open. See masterplan for test evidence/limitations.


### K3.2B.3m — public charter review candidate

`ReviewPublicCharter` reconstructs public origin and recorded native funding from existing validated Creator store, verifies exact independently signed launch terms and zero-supply charter and existing global project/denom namespace, including archived/unbound reservations. No claim slot, no persisted new charter or permission. Future explicit unified origin schema must reconcile existing directory, history and portfolio, preserve legacy encodings and reserve public and Pyramid namespaces atomically with factory registration. See masterplan for CI/test status.


### K3.2B.3n — unified origin V4 portfolio preview

Candidate V4 explicit Pyramid/Public variants retain original legacy PortfolioRows exactly and derive public charter from pinned launch terms. Canonical combined name/denom/owner/controller/origin/slot indexes; public rows have no slot. Public operation and evidence mappings are derived only, not a replacement for factory history. Existing public admission review now returns a hypothetical post-registration portfolio; no persistent state or new authority. Authoritative public charter journal and V4 index install/reconciliation remain open. See masterplan for gates.


### K3.2B.3o — installed unified portfolio V4 fixture

Host-only pinned InstallUnifiedPortfolio stores a derived V4 legacy-only index and version marker alongside existing V3 journal and index. No public state rows or new rights yet. Every subsequent legacy save rebuilds the derived view, reads/imports reconcile it against journal, version downgrade/marker mismatch rejected. Old fields preserved exactly. InstalledUnifiedPortfolio is separate from hypothetical public launch preview. Actual public charter and atomic TokenFactory registration still open; see masterplan and new regression.


### K3.2B.3p — public charter journal fixture

Optional PublicCharters rows in existing Creator journal, linked to original dedicated funding, included in installed V4 rebuild and common namespace. StagePublicCharterFixture is host-only and must be used inside TokenFactory coordinator cache, never independently as launch admission. Public rows remain active-only; cross-store audit reconciles exact original receipt and registration height. Existing Pyramid journal and legacy encodings unchanged. No production route or mint authority; exact CI pending.
