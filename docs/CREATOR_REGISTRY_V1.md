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
