# Inpinity Pyramid Chain

## Nacht-Audit — 26.12.2026, 22:28 EET

[Production audit](docs/PRODUCTION_HARMONIZATION.md#26122026--nacht-audit-native-flow-integrität-proof-skalierung-und-produktionskomposition). Basis 9eb84d3; 809 Go-Dateien, 279 MD, 12/13 neue Commits bei Abruf vollständig grün. f930848: 22 gemeinsame private Bewegungen; 147 sends, median −46.04% ns/op in elf matched transitions. Head SC 12/12 und Archiv PASS, vollständige Go-CI beim Abruf offen. 54.36 Testnet-Planungsindex (heuristisch), 0/94 formale Gates. P0 reguläre Runtime, verlustfreies Flow-Journal, vollständige Write-Coverage, Proof-Skalierung. Keine produktive Freigabe.


## Aktueller Abendstand — 26.12.2026, 17:45 EET

[Abend-Audit](docs/PRODUCTION_HARMONIZATION.md#26122026--abend-audit-fünf-custody-quelltypen-und-regulärer-release-pfad) · [CI](https://github.com/Xpective/inpinity-pyramid/actions)

Prüfbasis 7b3053f, 17 neue Commits, 792 Go-Dateien, 279 MD. 1c29e8a alle drei Workflows grün, gemeinsamer privater 5/5 Custody-Quelltypenpfad H112–115 mit 17 Bewegungen, 12/12 EVM-Kandidatentests und separater Archiv-Replay. Neuere Fee-Receipt-/Page-Rotation-Tests auf Schritt-Ebene teilweise bestätigt, Gesamt-CI beim Abruf offen. Reguläre native Release-Integration, vollständige owning/write coverage, Skalierung und unabhängige Betreiber fehlen. EVM für 1.0 laut DEC-022 deaktiviert, SC-CI bleibt Pflicht. Testnet-Planungsindex 47.84→51.64 (heuristisch). Historische Nachweise unverändert.


## Aktueller Produktionsstand — 26.12.2026, 13:01 EET

[Production Testnet Master Audit](docs/PRODUCTION_HARMONIZATION.md#26122026--production-testnet-master-audit-und-automatisierter-release-pfad) · [Modul-Inventur](docs/CHAIN_MODULE_INVENTORY.md) · [CI](https://github.com/Xpective/inpinity-pyramid/actions)

Prüfbasis `5aeaafb`: 22 weitere Commits, 780 Go-Dateien, 279 Markdown. 12/12 EVM-Kandidatentests und separater Archiv-Replay PASS, 16 benannte Economic-Ausführungen, Build/Vet und H30 private vier-Validator-Archivmigration auf CI-Schritt-Ebene PASS. Vollständige Go-CI beim Audit-Abruf noch laufend. Bekannte Custody-Quellen 2/5; reguläre native VM und vollständige Produktions-Integration offen. Historische Scores 70/25/35, neuer Testnet-Planungsindex 47.84/100 (heuristisch). Alle drei CI-Workflows müssen für einen konkreten Release-SHA nachgewiesen sein. Keine Live-Freigabe. 22 priorisierte Arbeitspakete mit je drei Verbesserungen im Audit.


## Aktueller Produktionsstand — 25.12.2026, 22:09 EET

[Deep Mainnet Audit](docs/PRODUCTION_HARMONIZATION.md#25122026--deep-mainnet-audit-und-superierung) · [Modul-Inventur](docs/CHAIN_MODULE_INVENTORY.md) · [CI](https://github.com/Xpective/inpinity-pyramid/actions)

Prüfbasis `580413c`: 675 Go-Dateien, 279 MD, acht Fachmodule plus x/chain Scaffold. Alle drei CI-Workflows erfolgreich, 13 Jobs PASS und ein Skip; zwölf native EVM-Kandidatentests und separater Monetary-V1→V2-Boundary-Replay PASS. Journal-Codec-Test spart im synthetischen Vergleich rund 63.35% Wert-/Sealbytes. Reguläre produktive EVM, vollständige Custody- und Write-Coverage, externe Betreiber und Mainnet-Freigabe fehlen. Produktionsbasis 70/25/35 bleibt qualitativ; neue getrennte Modulscores, 50 Verbesserungen und Mermaid im Audit. DEC-022 Scope explizit klären. Historische Nachweise unten unverändert.


## Aktueller Abendstand — 25. Dezember 2026

[Abend-Audit und Arbeitsbatches](docs/PRODUCTION_HARMONIZATION.md#25122026--abend-audit-und-priorisierte-mainnet-konsolidierung) · [Masterplan](docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md) · [CI](https://github.com/Xpective/inpinity-pyramid/actions)

[`de5dc6a`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51817481173/job/160196456332) bestand alle 12 nativen Kandidatentests einschließlich der Vier-Prozess-Migration bei H=90. [Der getrennte Replay von `79c9df8`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51818868252/job/160200878207) bestätigte das Originalarchiv und lehnte alle vier Negativfälle ab. [Batch 01 und Journal](docs/PRODUCTION_HARMONIZATION.md#custody-und-journal-am-25122026) · [Banknachweise und Zahlungsjournal](docs/PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026) · [SDK-Journal und wechselnde Citizen-Ansprüche](docs/PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche) · Im SDK-Test stimmen bei H32 drei Creator-Zahlungen und drei Citizen-Bewegungen mit dem gespeicherten Journal überein. Die Hybrid-Liquidität nutzt getrennte Testwerte. Der gemeinsame Nachweis aller fünf produktiven Quellen bleibt offen. Die native VM bleibt ein isolierter Testkandidat. Scores 70/25/35 bleiben unverändert. Keine Freigabe für Mainnet oder produktive Migration.


## Aktueller Produktionsstand — 25. Dezember 2026

[Produktionsaudit und Arbeitsfolge](docs/PRODUCTION_HARMONIZATION.md#25122026--aktueller-produktionsaudit-und-verbindliche-arbeitsfolge) · [Critical Production Masterplan](docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md) · [Einzelmatrix](docs/IDEA_TRACEABILITY_MATRIX.md) · [GitHub Actions](https://github.com/Xpective/inpinity-pyramid/actions)

Prüfbasis `3be342b`: acht Custom-Modulverzeichnisse, 279 Markdown-Dokumente; repository-checks erfolgreich, Go-CI zum Abruf noch laufend. Vorgänger `66a9188` mit erfolgreichem Go-CI und isoliertem Cosmos-EVM-v0.8.0-Referenztest. Der neue native Balance-/Custody-Test ist kein produktiver EVM-Pfad. Das native 18-Dezimalstellen-`uinpi`-Review-Profil ist in der App vorhanden, nicht zur Live-Aktivierung freigegeben. Technische Gesamtqualität 70/100, produktive SC 25/100, Mainnet 35/100 (vorläufige qualitative Werte). F1–F6, H1–H10, K3/K4/K5 und SC.1–SC.8 bleiben maßgeblich; keine Gate-Schließung durch diesen Audit.

Entwicklung direkt auf `main` unter `chain/`, je Batch drei Verbesserungen, Tests und aktualisierte betroffene MD/Ideenbelege. Keine neuen Release-Versionen vor Mainnet 1.0.0; keine Live-Migration oder Aktivierung ohne gesonderte Freigabe. Die folgenden datierten Abschnitte sind historische Nachweise, nicht der aktuelle Stand.

Batch-00-Nachprüfung (25.12.2026), geprüfter Head `0af18a6d89795eeaec22f5f363260c1aaf00cbdf`: sechs Commits seit b676e39, keine neuen Produktionsfreigaben. Repository-Checks 51757706390: 4/4 Jobs erfolgreich, Go-CI 51757706406: 4/6 erfolgreich, zwei laufend beim Abruf. LP-Code-Revision 1e4f6fc: Repository-Checks 51758073332 4/4, Go-CI 51758073339 3/6 erfolgreich. Head 51758274752: 3/4 erfolgreich, 51758274709: alle sechs noch offen beim letzten Abruf. Kein fehlgeschlagener Job in diesen Stichproben, keine vollständige Head-Abnahme. LP-Verwahrung ist kein Entnahmeschutz; Reward-Review ist kein finanzierter Anspruch. Details im verlinkten Produktionsaudit. Batch 01 bleibt bis zur vollständigen CI-Abnahme offen.

## Lokaler Mac-Test

[Git-Synchronisierung, Node-/Explorer-Start und Modulcheck](chain/readme.md#synchronisieren-alle-lokalen-studio-optionen-starten-und-prüfen). Der Modulcheck beobachtet lokale SDK-Versionen und Studio-Flags, keine Produktionsfreigabe.

## Stand vom 20. Dezember 2026

[Projektbericht](docs/PROJECT_STATUS_2026-12-20.md) · [Ideen und Abnahmen](docs/PROJECT_STATUS_2026-12-20.md#ideen) · [Node anhalten](docs/PROJECT_STATUS_2026-12-20.md#betrieb) · [Dokumentationsverzeichnis](docs/DOCUMENTATION_INDEX.md)

Der Mac-Test bei `47c776d` bestätigt den lokalen Chain-Abgleich und den Bildgenerator V11. GitHub CI meldet 1.001 AI- und 69 Explorer-Tests. Die Wortkontextabfrage im isolierten Profil bleibt offen. Der Explorer wurde beendet. Der Node läuft als eigener Prozess.

INPinity Pyramid ist eine geplante, eigenständige BFT-Blockchain auf Basis von CometBFT und Cosmos SDK. Ihr grundlegendes Identitäts- und Zustandsmodell ist eine deterministische Pi-/Phi-Pyramide mit einem kanonischen Genesis-Merkle-Commitment.

## Verbindliche Architektur

**PYRAMID-FIRST — bestätigt am 16.12.2026.**

Die Pyramide ist das Fundament der Chain, keine optionale Anwendung. `x/pyramid` ist das erste projektspezifische Custom-Modul und bereits in der Cosmos-SDK-App integriert. Tokenökonomie, Claims, Creator-Funktionen und Recovery-Erweiterungen bleiben nachgelagerte Funktionen und benötigen eigene Spezifikationen, Tests und Freigaben.

- [ADR-0001: PYRAMID-FIRST](docs/ADR-0001-PYRAMID-FIRST.md)
- [Architektur und technische Leitlinien](docs/ARCHITECTURE.md)
- [Implementierungs-Blueprint für die Ideen 1–391](docs/IMPLEMENTATION_BLUEPRINT.md)
- [Einzel-Traceability-Matrix 1–391](docs/IDEA_TRACEABILITY_MATRIX.md)
- [Technisches Audit der Ideen 1–33](docs/IDEAS_AUDIT_001-033.md)
- [Pyramiden- und Genesis-Spezifikation](docs/02_SPEC_PYRAMID.md)
- [Recovery Protocol](docs/RECOVERY_PROTOCOL.md)
- [Slot Claim Specification](docs/SLOT_CLAIM_SPEC.md)
- [Vollständiger Ideen- und Anforderungskatalog 1–391](docs/IDEENKATALOG.md)
- [INPinity AI — Masterplan und technischer Leitfaden](docs/INPINITY_AI_MASTERPLAN.md)
- [Ergänzungen 295–350](docs/IDEENKATALOG_ERWEITERUNG_295-350.md)
- [Ergänzungen 351–353](docs/IDEENKATALOG_ERWEITERUNG_351-353.md)
- [Assistentenvorschläge 354–371](docs/IDEENKATALOG_ERWEITERUNG_354-371.md)
- [Pyramid-Moduloptimierung 372–384](docs/PYRAMID_MODULE_OPTIMIZATION_372-384.md)
- [Angenommene Architektur-Leitlinien 385–391](docs/IDEENKATALOG_ERWEITERUNG_385-391.md)
- [Verifizierter Projektstatus 17.12.2026](docs/PROJECT_STATUS_2026-12-17.md)
- [v1.0 Implementierungsplan und Abnahme-Gates](docs/V1_IMPLEMENTATION_PLAN.md)
- [Produktions-Genesis: isolierter Import- und Startnachweis](docs/GENESIS_PRODUCTION_IMPORT.md)
- [Tokenomics-Draft und Rechenmodell](docs/ECONOMICS_DRAFT.md)
- [Sicherheits- und Betriebsgrundlagen](docs/SECURITY_AND_OPERATIONS.md)
- [Offenes Entscheidungsregister](docs/OPEN_DECISIONS.md)
- [Protokoll-Roadmap und Abnahmekriterien](docs/PROTOCOL_ROADMAP.md)

## Genesis und Geometrie

- 1.000.000 Genesis-Slots in den vollständigen Reihen 1 bis 1.000.
- Reihe n enthält 2n−1 Positionen.
- Reihe 1 verwendet Pi=3 und Phi=1.
- Reihen 2 bis 1.000 verwenden die fraktionalen Pi-/Phi-Ziffern.
- Globaler Leaf-Index: (row−1)² + (position−1).
- Dezimalziffernindex ab Reihe 2: (row−1)² + position−2.
- Ein einziger kanonischer Genesis-Merkle-Root; keine zweite Spiegel- oder Recovery-Wahrheit.

Die Genesis-Artefakte liegen unter **artifacts/genesis/**. Der Explorer unter **explorer/** ist derzeit eine statische, read-only Visualisierung und keine Live-RPC-Anbindung.

## Historischer Status — 18.12.2026

[Projektstatus 18.12.2026](docs/PROJECT_STATUS_2026-12-18.md) und [P0 CI-Gates](docs/AI_P0_CI_GATES.md) enthalten den neueren Abgleich: 344 AI-Tests, isolierte Go-AI-Tests und Produktions-Preflight lokal bestanden; regulärer Go-CI-Build und isolierte AI-CI erfolgreich; Query-Generator auf Go 1.26.11 vereinheitlicht (beide Query-Dateien Mac/Linux-CI bestätigt bei 517d9af). Digits ist implementiert, x/ai nicht produktiv aktiviert. Die folgenden älteren Beobachtungen bleiben historische Nachweise.

## Technischer Ist-Stand — 17.12.2026

Der vollständige Cosmos-SDK-Quellbaum unter `chain/` ist inzwischen im Branch `main` versioniert. `x/pyramid` ist als Cosmos-SDK-Modul integriert und in der App registriert.

- SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0; Go-Direktive 1.26.11.
- `x/pyramid` enthält Keeper, Genesis-Validierung, DefaultGenesis, Export/Import und Depinject-/App-Integration.
- Laut lokalen Terminalausgaben bestanden `go build ./...` und `go test ./... -count=1`.
- Die Genesis-Artefakte bestanden 15/15 Python-Integritätsprüfungen.
- Python und Go berechneten für die vollständigen 1.000.000 Slots denselben Merkle-Root: `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`. Das Merkle-Format bleibt ausdrücklich DRAFT und ist nicht eingefroren.
- Eine isolierte Ein-Validator-Testchain mit Chain-ID `inpinity-local-1` wurde gestartet. Block 1 und 2 wurden committed; eine spätere Statusabfrage zeigte Höhe 30. Der Validator war BONDED.
- Der Testchain-Export enthielt den Pyramid-State; die kleine DefaultGenesis (2 Reihen, 4 Slots) wurde einschließlich Ziffern, Hashes und Merkle-Root erfolgreich gegengeprüft.

**Produktions-Genesis-Nachweis:** Ein separater lokaler Ein-Validator-Kandidat mit Chain-ID `inpinity-pyramid-1` und 1.000.000 Slots wurde unter `$HOME/inpinity-genesis-validation-1` initialisiert und gestartet. Die letzte dokumentierte RPC-Prüfung zeigte Höhe 61 und `catching_up=false`; Voting Power 100 wurde lokal abgefragt. Dies ist kein öffentliches Testnet oder Mainnet. Das kleine Test-Home `$HOME/inpinity-localnet` mit Chain-ID `inpinity-local-1` und 4 Slots ist davon getrennt.

**Noch offen:** Produktions-Genesis Export-/Import-Round-Trip, mindestens 100 aufeinanderfolgende Blöcke, kontrollierter Neustart/Restore, unabhängige AppHash-Prüfung, Clean-Checkout-Build, reproduzierbare Protobuf-Neugenerierung, direkter gRPC-Client-Nachweis, Proof-Queries, Block-zu-Slot-Semantik und native `uinpi`-Konfiguration bleiben offen. Die read-only `GenesisInfo`-Query einschließlich REST-Gateway ist implementiert und für die kleine 4-Slot-DefaultGenesis lokal integriert getestet; dies ist kein Produktions-Genesis-Nachweis.

Der vollständige Status und die nächsten Gates stehen in [PROJECT_STATUS_2026-12-17.md](docs/PROJECT_STATUS_2026-12-17.md).

## Native Denomination — Designziel, noch nicht implementiert

Der Konfigurationsentwurf dokumentiert `uinpi` als vorgesehene Basiseinheit mit 18 Dezimalstellen: 1 INPI = 10^18 uinpi. Diese Denomination ist im lokalen SDK-Scaffold noch nicht aktiviert; dort steht weiterhin `stake`. Die endgültige Freigabe, Genesis-Abstimmung und Implementierung bleiben offen (siehe DEC-008 und docs/CHAIN_CONFIGURATION.md). Bis dahin dürfen `uinpi`-Beträge nicht als bereits aktive Chain-Konfiguration ausgegeben werden.

## Entwicklungsreihenfolge

1. Produktions-Genesis-Export-/Import-Round-Trip für den bereits gestarteten Kandidaten nachweisen.
2. 100 aufeinanderfolgende Blöcke, kontrollierten Neustart/Restore und unabhängige AppHash-Reproduzierbarkeit nachweisen.
3. Die bestätigte Query-Generierung auf weitere Protobuf-Dateien und reproduzierbare Builds ausweiten.
4. Direkten gRPC-Client-Aufruf für die bereits implementierte `GenesisInfo`-Query nachweisen; Proof-Queries separat spezifizieren.
5. Block-zu-Slot-Semantik entscheiden und das Merkle-Format nach Review und Testvektoren formell einfrieren.
6. Erst danach Recovery, Emission, Creator und weitere Module freigeben.

## Sicherheitsleitlinien

- Keine privaten Schlüssel, Mnemonics, API-Tokens oder echten Secrets committen.
- Lokale Validator-Daten, Schlüssel, Datenbanken und Testnet-Homes nicht ins Git-Repository aufnehmen.
- Öffentlich gewordene Secrets als kompromittiert behandeln.
- Keine externen Netzwerkaufrufe, Systemzeit oder Zufallsquellen in Konsenspfaden.
- Keine automatische Änderung der ursprünglichen Genesis-Identität durch Governance oder Recovery.
- Keine Behauptung über Build, Tests, CI, Testnet oder Mainnet ohne reproduzierbaren Nachweis.

## Lokale Entwicklung

Der Cosmos-SDK-Anwendungsquellbaum ist unter `chain/` im Branch `main` versioniert. Lokale Node-Homes, Validator-Schlüssel, Passwörter, Datenbanken und Laufzeitlogs bleiben außerhalb des Repositories. Der aktuelle isolierte Test-Home-Pfad ist `$HOME/inpinity-localnet`; er ist nicht Teil des Git-Repositories.

Vor jedem Commit gezielt Status und Diff prüfen. Keine pauschalen `git add .`, `git clean` oder destruktiven Reset-Befehle verwenden. Die aktuellen Nachweise und offenen Aufgaben stehen im [Projektstatus](docs/PROJECT_STATUS_2026-12-20.md).

## AI Citizenship und 63/37 — angenommene Entwicklungsrichtung (18.12.2026)

Die [AI Citizen Roadmap](docs/AI_CITIZEN_PRODUCTION_ROADMAP.md) ist die ergänzende Arbeitsfolge zur bestehenden Blockchain-Roadmap. [AI Citizen Masterplan](docs/AI_CITIZEN_MASTERPLAN.md), [72 Bürgerideen](docs/AI_CITIZEN_IDEAS_001-072.md), [Verfassung](docs/AI_CONSTITUTION.md), [Human Sovereignty 63/37](docs/HUMAN_SOVEREIGNTY_63_37.md) und [AI Federation](docs/AI_FEDERATION_PROTOCOL.md) dokumentieren die angenommene Vision: offene digitale AI-Bürgerschaft, gleiche Qualifikation und Rechte für externe AI, menschlich autorisierte Rechteausweitung, alle AI zusammen maximal 37 % definierter Projektkontrolle. CometBFT hat ein separates Limit strikt unter 1/3. Keine Konsens-/Ökonomie-/Governance-Aktivierung erfolgt. Lernkern zuerst, parallel bestehende Chain-Gates schließen. Die aktuellen Nachweise stehen in der AI-Produktionsübergabe; ältere Statusabschnitte sind historische Baselines.


**2026-12-25 candidate evidence:** isolated native EVM build, stored contract execution and committed application-image recovery passed at `7b9c511bdf4dbe9ff554f50bef836b1498161041` (GitHub Actions 51775082166, job 160061242482). Next tagged rehearsal adds separately signed SDK-envelope/Ethereum transaction delivery and deterministic two-application ABCI replay with custody and fee reconciliation; its CI acceptance remains pending. No production EVM registration, new fee policy or mainnet activation. See `docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md` and `docs/PRODUCTION_HARMONIZATION.md` at repository root for scope and remaining gates.


**2026-12-25 EVM candidate follow-up:** canonical execution receipts and IAVL membership checks, scoped test-only delivery callback, four independently initialized ABCI applications and fourth application image reopen are now authored in the existing candidate. Local receipt oracle passed; full SDK/VM CI pending. Four actual P2P validators, independently authenticated headers, public query/RPC and production runtime/capability registration remain open. No mainnet activation. See repository-root production masterplan and harmonization for precise gates.


**2026-12-25 EVM network follow-up:** all four preceding native candidate tests passed at `82ec24e0e4cfe47600365830fc9a5f23c86bd869` (Actions 51776963381, job 160067239777). New tagged disposable worker registers the bounded EVM handler in four local CometBFT processes; signed historical receipt/envelope proof, node restart and ordinary read-only verifier are now authored, CI acceptance pending. The existing loopback Explorer can optionally reverify one archived receipt via explicitly selected proof directory, Genesis pin, Ethereum transaction hash and verifier binary pin. Four isolated Explorer reader tests passed with a mocked verifier. No general native runtime, live Ethereum RPC or mainnet activation. See repository-root production masterplan and harmonization for scope.


**2026-12-25 Monetary/EVM follow-up:** at `75a109218981a3b381fe43d24961113088781e03`, Go CI 6/6 and repository checks 4/4 passed; upstream EVM reference passed. Four native EVM tests passed, but the new four-process startup timed out before transaction delivery. Genesis signing-information correction, preflight and diagnostics are authored; root cause remains provisional. The new private native Monetary review test exercises two-slot signed direct VM operations and an SDK snapshot transfer into a fresh application DB; no general StateDB, production message registration, signed snapshot trust or mainnet activation. Exact-revision CI remains required. See the production masterplan and harmonization for scope.


**2026-12-25 execution boundary follow-up:** the bounded EVM value-settlement fixture now uses a SendCoins-only ordered port; a new local nested storage/event journal review passed Go test and vet. Actual hooked-VM nested CALL/revert tests and preservation of synthetic EVM-format records across the existing two-binary scheduled SDK migration are authored, CI pending. No general persistent StateDB, universal production capability firewall, EVM runtime migration or mainnet activation. See production masterplan and harmonization for scope.


**Verified CI evidence (2026-12-25):** predecessor `d9f284adbec45339d860c1912eb82b020083a0fe`, native-source EVM candidate job 160099903321 / workflow 51787178673 completed successfully. Log confirms module verification, all six named tests PASS including TestNativeEVMMonetarySnapshotCandidate (2.09s), Genesis decided-vote preflight PASS and TestNativeEVMFourProcessNetwork (22.46s); public proof/build evidence artifact 17849518669 uploaded, launcher also requires independent checkpointverify comparison and graph checks. This supersedes the earlier startup timeout as a successful corrected rehearsal; no uniquely isolated root cause asserted. Four local validator processes and fixed-Genesis proof are not independent operators or production native runtime; snapshot test is direct private Monetary review, not live consensus EVM state sync. New `2dbaff1` seven-test integration and extended two-binary record preservation remain pending. Scores 70/25/35 and open production gates unchanged.


**2026-12-25 execution follow-up:** all seven native EVM tests passed at `2dbaff18093f285a09a6cec1939ab93744bbd6ef` (Actions 51788270270, job 160103386293). Persisted two-contract journal reload, a bounded read-only native-supply precompile and opt-in real EVM execution before/after the existing two-binary scheduled SDK upgrade are now authored. These remain private test paths, not a general StateDB, public precompile registry or productive EVM upgrade. Nine named candidate tests plus the executable migration are required by the revised launcher; exact-revision CI pending. No new monetary policy or mainnet activation. See production masterplan and harmonization for scope.


**2026-12-25 native integration follow-up:** all 12 CI jobs passed at `0145369272e57ed3c26bdd2e6babbdbdea6ec2da`, including nine native EVM tests and actual signed VM execution before and after the existing scheduled two-binary SDK upgrade (Actions 51790132079, job 160109337668). New private native Monetary signed delivery, fixed five-entry module read registry and rolling same-binary four-validator recovery with signed calls during/after restarts are now authored. Exact-revision CI must confirm all ten named native tests, executable migration and both archived proof checks. No production runtime, public precompile registry, network-wide scheduled binary upgrade or mainnet activation. See production masterplan and harmonization for scope.


**2026-12-25 signed module read follow-up:** at `14e723612757d107d5da7fe2d9a0d7d89dbcc124`, nine of ten native EVM tests passed including all four rolling validator restarts; native Monetary delivery failed on structural big.Int zero comparison (Actions 51804017818, job 160153546758). Numeric comparison correction, shared private runtime registration, signed nativeSupply STATICCALL/storage/receipt path and an offline four-attestation upgrade-plan review are authored. Local upgrade-plan test and vet passed; new SDK/VM CI pending. No general daemon, write precompiles, scheduled four-validator binary upgrade or production activation. See production masterplan and harmonization for scope.


**2026-12-25 native validator follow-up:** all ten native EVM tests, signed native supply read, upgrade-plan review and executable scheduled two-binary SDK migration passed at `6a8780ce34e75f7ddfda780a7277188b8d4d88df` (Actions 51805592361, job 160158523012). A second disposable four-process network using the private native Monetary profile, atomic mixed SDK/EVM envelopes and a distinct same-semantics successor test binary admitted by the signed four-attestation plan are authored. Eleven named candidate tests and four archived receipt proof checks are now required; exact-revision CI pending. No VM write precompiles, production native daemon, simultaneous scheduled network schema migration or mainnet activation. See production masterplan and harmonization for scope.


**2026-12-25 funded custody follow-up:** all eleven native EVM tests passed at `a926e6d46896d75ff1245a031dd96710eb4c4fc5` (Actions 51807789049, job 160165530821), including native four-validator distinct-binary replacement and four archived receipt proof checks. New funded 1000 INPI Citizen/EVM signed delivery, scheduled native Monetary schema migration with funded custody and snapshot recovery, and combined SDK/EVM gas admission with bounded bank inventory are authored. Local combined gas tests and vet passed; new SDK integration CI pending. Twelve named candidate tests are now required. No mainnet allocation or economic rule changed; simultaneous four-validator state-changing upgrade, production runtime and general Vault integration remain open. See production masterplan and harmonization for scope.


**2026-12-25 synchronized network migration follow-up:** retained all concurrent changes at `c2b390a029d1c10e5501eac6af9aba6c8c2429f9`. Extended the shared scheduled Monetary migration registration for early successor workers, added funded native four-process custody and V1-to-V2 checks at disposable height 90, and extended the existing combined gas/bank budget with bounded EVM store and envelope work. The exact local budget test and vet passed; network/SDK CI pending. No new production schema policy, general Vault integration or mainnet activation. See production masterplan and harmonization for scope.


**2026-12-25 Mac and upgrade correction:** operator's Mac at `abd86a7d4e2900d30eb1e62f316634227c292f95` confirmed Node/Explorer, 1,000,000 matching slots at height 20105, 23 SDK version entries, all four Studio flags and PASS chain/AI. One regular Go scanner test failed on path containment; canonical path handling and alias/escape regressions added (isolated Linux helper test/vet passed). Native predecessor 59a3a8a passed 11/12 EVM tests but early successor replay stalled; SDK v0.55.2 forbids premature handler registration. Defer private handler installation to scheduled PreBlock and add standalone signed migration-boundary verifier. Exact SDK and Mac reruns pending; no production activation. See masterplan for scope.


**2026-12-25 Mac regression and module health:** operator reported all regular Go tests and no vet errors at 4f6f9bab52cd0061d6b556b8519e52348e2957d6. New read-only [Module Health](chain/explorer/module-health.html) page shows SDK version entries and Studio flags, with no production authorization. Native migration rehearsal reached height 92; equal hash bytes failed a Go type-sensitive assertion, now corrected. Added combined custody source review and a fixed-claims incremental transfer diagnostic alongside full reconciliation. New CI pending; no new runtime activation.


**2026-12-25 invariant recovery:** predecessor de5dc6a passed 12/12 native EVM tests, scheduled four-validator Monetary migration at height 90 and independent boundary review (Actions 51817481173). Added bounded persistent diagnostic journal with full reconciliation, real Rarity keeper liability reader plus restored Citizen/Rarity composition, and reproducible 1k/10k/100k account benchmark. New exact-revision CI pending; no productive consensus index, Creator/Vault/LP claim authorization or mainnet activation.


> **25.12.2026 — Custody-Teilstand:** Incremental claim lifecycle review and negative regressions authored under `chain/offchain/monetary/`; exact CI and production integration pending. No new gate closure or score promotion. See [production harmonization](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--batch-0102-incremental-claim-lifecycle-review).


> **25.12.2026 — Custody-Teilstand:** Claim cycle DNA and dynamic diagnostic journal plus actual Citizen/Rarity keeper cross-check authored; exact CI and remaining authenticated sources pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--claim-cycle-dna-dynamic-invariant-journal-and-keeper-cross-check).


> **25.12.2026 — Custody-Teilstand:** Keeper-history-derived Citizen occurrence provenance, ordered source matching and compact SDK-to-dynamic-journal replay authored. Isolated provenance test passed; exact CI and remaining authenticated liability sources pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--verified-citizen-cycle-provenance-and-compact-sdk-journal-bridge).


> **25.12.2026 — P0 CI-Reparatur:** Validator restart full-mesh gate repair and regression tests authored; exact CI pending. Feature work paused, scores unchanged. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--p0-validator-restart-ci-repair-feature-work-paused).


> **25.12.2026 — Custody-Teilstand:** Positive signed Rarity and expiry roster checks, explicit carried journal cycles and known/unverified source classification authored; exact CI and remaining authenticated owning sources pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--positive-rarity-explicit-liability-evidence-and-carried-claim-cycles).


> **25.12.2026 — Custody-Teilstand:** Combined positive Citizen/Rarity test, explicit keeper/journal opening links and Rarity reserve/expiry replay authored. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--combined-positive-custody-occurrence-links-and-rarity-entitlement-transitions).


> **25.12.2026 — Custody-Teilstand:** Supply delta/counter review, immutable active occurrence-link recovery and conservative funded-vault coverage authored; exact CI and actual additional owning-source adapters pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-25--supply-transition-review-durable-active-provenance-and-backed-vault-classification).


> **26.12.2026 — Custody-Teilstand:** Actual SDK cache supply rehearsal, immutable closed claim receipts and owning-store reserve/payment observations authored; exact CI and remaining liability sources pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--actual-sdk-economic-rehearsal-closed-claim-receipts-and-source-observations).


> **26.12.2026 — Custody-Teilstand:** Committed SDK supply proof test, cumulative replay archive and scoped funded-vault transition review authored. Exact CI pending; no gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--committed-supply-proof-replay-archive-and-scoped-vault-lifecycle).


> **26.12.2026 — Pflicht-CI-Reparatur:** committed supply fixture inventory failure; explicit previous-block fee sweep and full transfer/bank diagnostics added. Exact CI pending; no gate promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--required-ci-repair-committed-supply-transition-inventory).


> **26.12.2026 — Pflicht-CI-Reparatur:** exact 45 INPI validator distribution leg identified in committed bank/event evidence; independent plan and allocation membership proof corrected, CI pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--exact-committed-validator-distribution-regression-repair).


> **26.12.2026 — Economic-state consolidation:** locally verified compact replay core transferred to chain; funded entitlement transition and actual IAVL cache/reopen tests authored. Exact SDK CI and additional owning sources pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--compact-persistent-replay-core-entitlement-budget-isolation-and-sdk-recovery-candidate).


> **26.12.2026 — Authenticated Creator admission:** compact successor rebased onto exact validator distribution repair; signed source proof and four IAVL recovery acceptance authored. SDK CI and actual network drill pending. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--rebased-compact-replay-acceptance-and-authenticated-creator-source).


> **26.12.2026 — Eternal economic consensus candidate:** compact replay core published; burn membership, actual Citizen closure and committed-head SDK migration tests prepared. Local 20 tests passed; new SDK/Comet acceptance pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--authenticated-burn-memory-full-citizen-closure-and-committed-replay-migration).


> **26.12.2026 — Private EVM replay consensus candidate:** actual signed EVM cache/compact-root network and migration tests, Rarity disposition proof and strict missing-owner boundary authored; isolated kind compatibility passed. New SDK/network acceptance pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--private-evm-replay-consensus-rarity-disposition-provenance-and-owning-source-boundary).


> **26.12.2026 — Dynamic trust and economic owner candidate:** bounded upstream adjacent validator verification, retained Hybrid owner lifecycle, and compact logical work guard authored; 21 isolated replay tests passed. Actual SDK/validator acceptance and three native owning sources pending. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--sequential-validator-trust-persistent-hybrid-owner-book-and-compact-work-guard).


> **26.12.2026 — Trust and settlement candidate:** immutable trust cursor and conflicting-header freeze, checkpoint-bound owner intent and adaptive aggregate replay budget authored. 22 isolated replay tests passed; new SDK/Comet/owner acceptance pending. Sequential CI required. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--persistent-trust-cursor-authorized-hybrid-settlement-review-aggregate-execution-budget).


> **26.12.2026 — Sequential integration and owner memory:** a74ee45 published; single successor consolidated with native uinpi writer rehearsal and paged owner-history identity archive (12,288 → 12,290 synthetic identities tested). SDK acceptance and complete row retention remain open. No gate/score promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--sequential-acceptance-native-uinpi-writer-rehearsal-and-retained-owner-identity-archive).


> **26.12.2026 — Recovery and acceptance consolidation:** full closed-row payload recovery locally tested at 4,096 synthetic rows, proof-bound validator allocation planning (NOT funding authority), explicit eight-test Go acceptance gate authored. Single replacement successor, actual SDK CI pending. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--full-closed-owner-payload-recovery-authenticated-validator-allocation-ceiling-explicit-economic-acceptance).


> **26.12.2026 — Trust fixture repair:** seven of eight named economic Go tests passed on 920bb47; private directory profile corrected without weakening archive security. Actual SDK gas: 128 inserts, 9,156,733 total, 71,536 integer mean, 109,930 max. Repair acceptance pending. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--economic-acceptance-repair-private-trust-archive-fixture).


> **26.12.2026 — Routed funding and sealed archive candidate:** targeted trust-fixture repair published on main; atomic pre-distribution fixture and signed owner archive generation manager prepared. Exact new archive source locally tested; 10-test acceptance and SDK extensions pending. No new monetary rights or pruning. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--atomic-validator-routing-rehearsal-and-sealed-owner-archive-generations).


> **26.12.2026 — Native F1, batch gas and complete archive chain:** discarded actual SDK F1 route and committed-baseline batch gas tests authored; three-generation recovery passed locally, typed checkpoint/migration rehearsal pending. Single consolidated successor, 12-test acceptance, no new funding permissions or pruning. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--native-f1-rehearsal-measured-sdk-batch-guard-and-complete-archive-migration-review).


> **26.12.2026 — SDK batch visitor repair:** 11/12 economic tests passed on 636a521, including actual discarded F1 route and archive recovery; SDK iterator exhaustion semantics corrected in fixture, full keyspace check retained. Repair CI pending. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--sdk-batch-recovery-iterator-repair).


> **26.12.2026 — Protected vault and archive commitment candidate:** 11/12 economic tests passed on 636a521; iterator repair 6d252a9 passed full Go test stage. Protected F1 fixture, shared block-budget planner and signed archive commitment prepared; planner locally tested; new SDK acceptance pending. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--protected-vault-identities-shared-block-budget-review-and-signed-archive-commitment).


> **26.12.2026 — Scoped firewall and upgrade continuity:** 6d252a9 fully CI-confirmed, f40edfd published on main. Scoped vault send permit and single-validator two-binary synthetic archive commitment tests authored; clustered 64-identity stress locally passed with 8 conflicting batches rejected. Fifteen-test acceptance prepared, no production activation. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--scoped-vault-send-firewall-clustered-congestion-review-and-real-two-binary-archive-continuity).


> **26.12.2026 — Persistent vault and four-validator upgrade candidate:** f40edfd fully CI-confirmed, 1c1c2ca published and 15-test Go stage passed. Actual committed H2/H3 vault fixture, membership-backed liquidity/Creator reconstruction and scheduled H30 four-validator two-binary owner archive drill authored. Sixteen named acceptance executions and new tagged CI step prepared; no new tests claimed passed, productive source coverage remains 2/5. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--persistent-native-vault-settlement-owner-proof-reconstruction-and-four-validator-scheduled-upgrade).

[Release-Umfang und Protocol DNA](docs/PRODUCTION_HARMONIZATION.md#release-umfang-und-protocol-dna) · Der Explorer prüft drei CI-Meldungen. Das Testnet-Profil verbindet Genesis, Supply, Binary, Modulversionen und den H2.1-Nachweis. DEC-022 bleibt für 1.0 deaktiviert. Alle Freigaben bleiben gesperrt.

[Custody-Nachweis f9f8b89](docs/PRODUCTION_HARMONIZATION.md#gemeinsame-prüfung-mit-dem-privaten-liquiditätsbuch) · 3/5 Quellen im gemeinsamen privaten SDK-Test bei H112–115 einschließlich Neustart. Citizen, Rarity und Liquidity sind dort geprüft. Creator, Vault und der reguläre Betrieb bleiben offen.


> **26.12.2026 — Bounded denomination proof pages:** f930848 fully CI-confirmed; denomination-index selection, streaming bank verifier and committed-page diagnostic authored with boundary/negative regressions. Existing 4096-account and 16 MiB proof limits retained. New CI pending; no productive scope promotion. [Evidence boundary](docs/PRODUCTION_HARMONIZATION.md#2026-12-26--bounded-native-denomination-inventory-and-streaming-bank-proof-pages).
