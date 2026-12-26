# INPinity Cosmos-SDK-Chain

## Nacht-Audit — 26.12.2026, 22:28 EET

[Production audit](../docs/PRODUCTION_HARMONIZATION.md#26122026--nacht-audit-native-flow-integrität-proof-skalierung-und-produktionskomposition). 9eb84d3: denomination index + paged proofs, existing 4096/16 MiB caps. Private Flow ring 256, separate streaming diagnostic, complete five-source map still retained. f930848 CI confirmed performance and restart. Preserve private scope and exact CI.


## Aktueller Abendstand — 26.12.2026, 17:45 EET

[Abend-Audit](../docs/PRODUCTION_HARMONIZATION.md#26122026--abend-audit-fünf-custody-quelltypen-und-regulärer-release-pfad)

1c29e8a: private gemeinsame fünf Custody-Quelltypen, 17 Bewegungen an H112–115, Restart und stale-proof rejects PASS. 7b3053f ergänzt private Seitenrotation, neueste Gesamt-CI beim Abruf offen. native_committed_custody.go und native_journal_custody.go sind Read-only-Review, nicht öffentliches Runtime-Wiring. Nächster Fokus reguläre genehmigte native Integration, echte Multi-Owner-Quellen, vollständige Proof-/Write-Coverage; EVM bleibt für 1.0 deaktiviert laut DEC-022.


## Aktueller Produktionsstand — 26.12.2026, 13:01 EET

[Production Testnet Master Audit](../docs/PRODUCTION_HARMONIZATION.md#26122026--production-testnet-master-audit-und-automatisierter-release-pfad)

Basis `5aeaafb`: 12/12 EVM-Kandidatentests, unabhängiger CI-Archiv-Replay, 16 Economic-Testausführungen, Go Build/Vet und privater H30-Upgrade-Schritt erfolgreich. Committed Vault bleibt Test-Wrapper mit synthetischen Votes; reguläre Monetary/VM, drei weitere owning readers, vollständige Writes, dynamische Trust-Infrastruktur und öffentliches Testnet offen. Readiness verlangt drei exakte CI-Workflow-Beobachtungen, keine auto authorization. Separate Testnet Chain IDs/Keys/Genesis/Bestände. Vollständigen CI-Stand vor jedem Batch prüfen.


## Aktueller Produktionsstand — 25.12.2026, 22:09 EET

[Deep Audit](../docs/PRODUCTION_HARMONIZATION.md#25122026--deep-mainnet-audit-und-superierung) · [Modul-Inventur](../docs/CHAIN_MODULE_INVENTORY.md)

Basis `580413c`: 12/12 tagged native EVM-Kandidatentests, vier authentifizierte Wurzeln am H=90-Monetary-Upgrade, separater Archiv-Replay und Go-CI PASS. SDK-Send-Journal im Test umfasst Legacy-JSON, compact rows und 256er-Seals; 4096 synthetische neue Werte. Kein vollständiger produktiver Write-Pfad oder reguläre VM. Batch 01/02: fünf authentifizierte Claim-Quellen, vollständige Write-Coverage, persistente Rotation und Lasttests; DEC-022 und native Release-Wiring danach genehmigen. Keine Live-Migration oder Node-Reset.


## Aktueller Abendstand — 25.12.2026

[Abend-Audit](../docs/PRODUCTION_HARMONIZATION.md#25122026--abend-audit-und-priorisierte-mainnet-konsolidierung) · [Module Health](explorer/module-health.html) · [CI](https://github.com/Xpective/inpinity-pyramid/actions)

[`de5dc6a`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51817481173/job/160196456332) bestand alle 12 nativen Kandidatentests einschließlich der Vier-Prozess-Migration bei H=90. [Der getrennte Replay von `79c9df8`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51818868252/job/160200878207) bestätigte das Originalarchiv und lehnte alle vier Negativfälle ab. [Batch 01 und Journal](../docs/PRODUCTION_HARMONIZATION.md#custody-und-journal-am-25122026) · [Banknachweise und Zahlungsjournal](../docs/PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026) · [SDK-Journal und wechselnde Citizen-Ansprüche](../docs/PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche) · Im SDK-Test stimmen bei H32 drei Creator-Zahlungen und drei Citizen-Bewegungen mit dem gespeicherten Journal überein. Die Hybrid-Liquidität nutzt getrennte Testwerte. Der gemeinsame Nachweis aller fünf produktiven Quellen bleibt offen. Die native VM bleibt ein isolierter Testkandidat. Scores 70/25/35 bleiben unverändert. Keine Freigabe für Mainnet oder produktive Migration.


## Aktueller Produktionsstand — 25.12.2026

[Audit und Arbeitsbatches](../docs/PRODUCTION_HARMONIZATION.md#25122026--aktueller-produktionsaudit-und-verbindliche-arbeitsfolge) · [Masterplan](../docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md) · [CI](https://github.com/Xpective/inpinity-pyramid/actions)

Quellbasis `3be342b`: reguläre SDK-App und private native `uinpi`-Review-Profile unterscheiden. `app/native_release.go` baut ein privates 18-Dezimalstellen-Review-Profil, keine öffentliche Produktionsaktivierung. Native Balanceprüfung in `offchain/monetary/` und `app/evm_native_balance_fixture_test.go`; kein registrierter EVM-Runtime-Pfad. Vorgänger-CI: Mehrvalidatoren, P2P, SDK-Snapshot und isolierte EVM-Referenz erfolgreich. Head-Go-CI zum Abruf noch laufend. Die nachfolgenden historischen lokalen Node-Daten und Gates beziehen sich auf ihren jeweiligen Prüfstand; aktuelle Mac-Laufzeit nicht inspiziert.

Direkt auf `main` arbeiten, erst CI/Baseline, dann eingeschränkte native Bank/Auth-Integration, signierte VM-Tests, F/H/K/SC-Abnahmen. Keine produktive Denom-Migration, kein Reset, keine Aktivierung. Vor einer neuen Runde bestehende Dokumentations- und Mainnet-Readiness-Skripte ausführen.

Batch-00-Nachprüfung (25.12.2026), geprüfter Head `0af18a6d89795eeaec22f5f363260c1aaf00cbdf`: sechs Commits seit b676e39, keine neuen Produktionsfreigaben. Repository-Checks 51757706390: 4/4 Jobs erfolgreich, Go-CI 51757706406: 4/6 erfolgreich, zwei laufend beim Abruf. LP-Code-Revision 1e4f6fc: Repository-Checks 51758073332 4/4, Go-CI 51758073339 3/6 erfolgreich. Head 51758274752: 3/4 erfolgreich, 51758274709: alle sechs noch offen beim letzten Abruf. Kein fehlgeschlagener Job in diesen Stichproben, keine vollständige Head-Abnahme. LP-Proof und Reward-Review sind Diagnosepfade, keine produktive Custody-Sperre oder Finanzierung. Batch 01: bestehende geschützte Konten, eingeschränkte Bank/Auth-Rechte und atomare Negativtests gemeinsam prüfen.

> [Stand 20.12.2026 · Testchain](../docs/PROJECT_STATUS_2026-12-20.md#testchain)

Der kanonische Cosmos-SDK-Anwendungsquellbaum liegt in diesem Verzeichnis. Das Repository wird auf dem Branch `main` entwickelt. Das Modul `x/pyramid` ist in der App registriert; das generische `x/chain`-Modul bleibt bis zu einer gesonderten Ablösungsentscheidung bestehen.

## Testchain und Explorer auf dem Mac verwalten

Vom Stammverzeichnis des Projekts aus aufrufen. Die Skripte liegen unter `chain/scripts/`. Jeder Start läuft im Hintergrund und kehrt nach der Bereitschaftsprüfung zum Prompt zurück. Weder ein Git-Pull noch eine Statusabfrage startet einen Dienst.

| Aufgabe | Befehl |
|---|---|
| Beide Dienste prüfen | `./chain/scripts/status_testchain.sh` |
| Bestehende lokale Testchain starten | `./chain/scripts/start_testchain.sh` |
| KI-Studio und Explorer starten | `./chain/scripts/start_explorer.sh` |
| Explorer beenden | `./chain/scripts/stop_explorer.sh` |
| Testchain beenden | `./chain/scripts/stop_testchain.sh` |

### Erster Start nach der Pause

```bash
cd "$HOME/Desktop/inpinity-pyramid-main"
./chain/scripts/status_testchain.sh
```

Der letzte manuelle Mac-Lauf meldete Höhe 9250 und abgeschlossene Synchronisation vor dem Stopp. Der Prozess wurde beendet und der RPC-Port war frei. Die tatsächliche letzte Höhe kann beim Stopp bereits höher gewesen sein.

Erst wenn der Node wieder laufen soll, im selben Verzeichnis ausführen

```bash
./chain/scripts/start_testchain.sh &&
./chain/scripts/start_explorer.sh &&
./chain/scripts/status_testchain.sh
```

Danach [Explorer](http://127.0.0.1:8001/explorer/) oder [Bildgenerator](http://127.0.0.1:8001/explorer/ai.html#ai-generate) öffnen. Für reine Bildarbeit reicht das Explorer-Skript. Das Studio aktiviert Word Coach, Research Review und Answer Inbox wie im bisherigen manuellen Aufruf. Es nutzt bevorzugt `$HOME/.inpinity-ai/venv/bin/python`. Ohne Node bleibt die Chain-Prüfung offline. Der Explorer ersetzt keinen fehlenden Wörterbuchindex.

Die Bereitschaftsprüfung zeigt die RPC-Höhe und prüft die drei Studio-Optionen. Sobald die Chain synchronisiert ist, kann der ausführlichere [Systemtest](explorer/LOCAL_CHECK.md) mit `python3 -B chain/explorer/local_check.py --port 8001 --wait 120` folgen.


### Synchronisieren, alle lokalen Studio-Optionen starten und prüfen

Im vorhandenen Git-Checkout (keine neue Genesis, kein Reset). Bei lokalen Änderungen oder einem abweichenden Branch abbrechen und diese zuerst prüfen. Der Block startet nur nach erfolgreichem Fast-forward; keine automatischen Stashes oder Force-Pulls.

```bash
(
  set -e
  cd "$HOME/Desktop/inpinity-pyramid-main"
  git status --short
  test "$(git branch --show-current)" = main
  test -z "$(git status --porcelain)"
  git fetch origin main
  git merge-base --is-ancestor HEAD origin/main
  ./chain/scripts/stop_explorer.sh
  ./chain/scripts/stop_testchain.sh
  git merge --ff-only origin/main
  git log -1 --oneline
  ./chain/scripts/start_testchain.sh
  ./chain/scripts/start_explorer.sh --enable-visual-memory
  ./chain/scripts/status_testchain.sh
)
```

Das Bildgedächtnis ist bewusst explizit aktiviert; es speichert lokale Bildbeschreibungen und geprüfte Notizen, nicht die Originalbilder. Die vier Studio-Optionen werden danach getrennt geprüft:

```bash
cd "$HOME/Desktop/inpinity-pyramid-main"
python3 -B chain/explorer/module_check.py --require-visual
python3 -B chain/explorer/local_check.py --port 8001 --wait 120
```

Der Modulcheck liest die im SDK-Zustand gespeicherte Modulversionsliste über die lokale REST-API und prüft die Chain-ID über RPC und REST. Er ist kein vollständiger Funktionstest aller Module. Native Monetary-/EVM- und Citizen-Fixtures, externe Beweise und andere Review-Module bleiben separate Prüfprofile. Keine pauschale Aktivierung auf dem bestehenden Home. Kein automatischer Zugriff auf das MacBook aus GitHub.

### Verzeichnisse und Schutz vor Fehlstarts

- Voraussetzungen sind Bash, Python 3.10 oder neuer, ps, lsof und für den ersten Node-Build die zum bestehenden `chain/go.mod` passende Go-Toolchain.
- Der erste Node-Start baut `./cmd/chaind` mit `go build -mod=readonly` in `$HOME/.inpinity-local/bin/chaind`. Bei jedem Start eines gestoppten Nodes baut das Skript die aktuelle Quellbasis erneut; ein bereits laufender Prozess wird nicht ersetzt. Ein Git-Pull aktualisiert die Binärdatei nicht automatisch.
- Nur das vorhandene Home `$HOME/inpinity-genesis-validation-1` wird verwendet. Der Start prüft Chain-ID, Slotzahl, Reihen, Genesis-Root, vorhandene Konfiguration, Schlüsseldateien, drei bestehende Standard-Datenbankverzeichnisse und einen positiven Validatorstand. Diese Vorprüfung ersetzt keine vollständige Datenbankprüfung. Abweichende DB-Backends oder Pfade müssen gesondert geprüft werden. Keine leeren Ersatzdateien anlegen.
- Alle fünf Diensteingänge binden lokal an 127.0.0.1. Die Chain nutzt 26657, 26656, 1317 und 9090. Der Explorer nutzt 8001. Ein belegter Port oder ein bereits laufender Node mit demselben Home verhindert den Start einer weiteren Instanz. Niemals eine Kopie des Validators parallel starten.
- Prozessinformationen, Verwaltungssperre und Logs liegen privat unter `$HOME/.inpinity-local/`. Die Skripte prüfen vor SIGINT die gespeicherte Prozessidentität und den Portinhaber. Sie übernehmen keine fremden oder manuell gestarteten Prozesse. Bei Zeitüberschreitung zuerst Status und Logs prüfen. Es gibt keinen erzwungenen Stopp, Reset oder automatischen Neustart.

```bash
tail -n 40 "$HOME/.inpinity-local/testchain.log"
tail -n 40 "$HOME/.inpinity-local/explorer.log"
```

### Tagesabschluss

```bash
./chain/scripts/stop_explorer.sh
./chain/scripts/stop_testchain.sh
./chain/scripts/status_testchain.sh
```

Die Tests unter `python3 -B chain/scripts/test_local_services.py -v` benötigen freie Standardports. Sie nutzen ein temporäres HOME, einen simulierten RPC und den echten Explorer. Der erste Wiederanlauf der echten Mac-Datenbank steht noch aus.

## Voraussetzungen

- Go gemäß `go.mod` (aktuelle Direktive: 1.26.11; lokal wurde Go 1.27.4 verwendet).
- Buf für Proto-Prüfungen; die zuletzt dokumentierte lokale Prüfung verwendete Buf 1.50.0.
- Python-Abhängigkeiten für Genesis-Artefaktprüfungen stehen in der Repository-Root-`requirements.txt`.

## Lokale Prüfungen

Aus dem Verzeichnis `chain/`:

```bash
go test -mod=readonly ./... -count=1
go vet -mod=readonly ./...
$HOME/go/bin/buf lint
$HOME/go/bin/buf build
```

Die Buf-Befehle prüfen Proto-Quellen. Sie generieren keine Go-Dateien und beweisen keine Query-Server-Implementierung.

## Quellstruktur

- `app/` — Cosmos-SDK-App, Modulregistrierung und App-Konfiguration.
- `cmd/chaind/` — Node-CLI.
- `x/pyramid/` — kanonischer Pyramid-Genesis-State, Keeper, Validierung und Export/Import.
- `x/chain/` — generisches Modul; Ablösung ist noch nicht freigegeben.
- `proto/inpinity/pyramid/v1/` — Pyramid-Protobuf-Definitionen.

## Aktueller Query-Status

Die Read-only-RPCs `GenesisInfo` und `Digits` sind implementiert:

- Proto-Definition: `proto/inpinity/pyramid/v1/query.proto`.
- Query-Server und Keeper-Zugriff: `x/pyramid/keeper/query.go`.
- gRPC-Gateway-Registrierung: `x/pyramid/module/module.go`.
- REST-Route: `GET /inpinity/pyramid/v1/genesis_info`.
- Query-Unit-Tests: `x/pyramid/keeper/query_test.go`.
- Lokaler REST-Integrationstest am 17.12.2026 mit der kleinen DefaultGenesis (2 Reihen, 4 Slots): HTTP 200 und 7/7 unabhängige Antwort-/Genesis-Prüfungen bestanden; der Root wurde zusätzlich mit `merkle.GenesisRoot` neu berechnet und stimmte überein.

Am 20.12. bestand zusätzlich die REST-Stichprobe am Millionenprofil mit `GenesisInfo` und `Digits` für die ersten zehn Nachkommastellen von π und φ. Ein direkter Live-gRPC-Aufruf bleibt offen. Proof- und Slot-Queries sind nicht implementiert und benötigen eine separate Spezifikation.

## Genesis- und Node-Sicherheit

- `DefaultGenesis()` ist eine kleine Test-Genesis (2 Reihen, 4 Slots), keine Produktions-Genesis.
- Der lokale Produktions-Genesis-Kandidat wurde in einem separaten Home unter `$HOME/inpinity-genesis-validation-1` gestartet.
- Das kleine Test-Home `$HOME/inpinity-localnet` ist davon getrennt.
- Bestehende Node-Homes, Validator-Schlüssel und Datenbanken niemals durch Setup-/Reset-Befehle überschreiben oder löschen.
- Node-Homes, private Schlüssel, Mnemonics, Datenbanken und Laufzeitlogs gehören nicht ins Git-Repository.
- Ein lokaler Ein-Validator-Start ist kein öffentliches Testnet und kein Mainnet.

## Noch offene Abnahme-Gates

Produktions-Genesis Export-/Import-Round-Trip, 100-Blöcke-/Neustart-/Restore, unabhängige Multi-Node-AppHash-Reproduzierbarkeit, reproduzierbare Protobuf-Codegenerierung, Clean-Checkout-Build/CI, Query-/Proof-Implementierung und Block-zu-Slot-Semantik sind offen.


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


**2026-12-25 Mac regression and module health:** operator reported all regular Go tests and no vet errors at 4f6f9bab52cd0061d6b556b8519e52348e2957d6. New read-only [Module Health](explorer/module-health.html) page shows SDK version entries and Studio flags, with no production authorization. Native migration rehearsal reached height 92; equal hash bytes failed a Go type-sensitive assertion, now corrected. Added combined custody source review and a fixed-claims incremental transfer diagnostic alongside full reconciliation. New CI pending; no new runtime activation.


**2026-12-25 invariant recovery:** predecessor de5dc6a passed 12/12 native EVM tests, scheduled four-validator Monetary migration at height 90 and independent boundary review (Actions 51817481173). Added bounded persistent diagnostic journal with full reconciliation, real Rarity keeper liability reader plus restored Citizen/Rarity composition, and reproducible 1k/10k/100k account benchmark. New exact-revision CI pending; no productive consensus index, Creator/Vault/LP claim authorization or mainnet activation.


> **25.12.2026 — Custody-Teilstand:** Incremental claim lifecycle review and negative regressions authored under `chain/offchain/monetary/`; exact CI and production integration pending. No new gate closure or score promotion. See [production harmonization](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--batch-0102-incremental-claim-lifecycle-review).


> **25.12.2026 — Custody-Teilstand:** Claim cycle DNA and dynamic diagnostic journal plus actual Citizen/Rarity keeper cross-check authored; exact CI and remaining authenticated sources pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--claim-cycle-dna-dynamic-invariant-journal-and-keeper-cross-check).


> **25.12.2026 — Custody-Teilstand:** Keeper-history-derived Citizen occurrence provenance, ordered source matching and compact SDK-to-dynamic-journal replay authored. Isolated provenance test passed; exact CI and remaining authenticated liability sources pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--verified-citizen-cycle-provenance-and-compact-sdk-journal-bridge).


> **25.12.2026 — P0 CI-Reparatur:** Validator restart full-mesh gate repair and regression tests authored; exact CI pending. Feature work paused, scores unchanged. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--p0-validator-restart-ci-repair-feature-work-paused).


> **25.12.2026 — Custody-Teilstand:** Positive signed Rarity and expiry roster checks, explicit carried journal cycles and known/unverified source classification authored; exact CI and remaining authenticated owning sources pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--positive-rarity-explicit-liability-evidence-and-carried-claim-cycles).


> **25.12.2026 — Custody-Teilstand:** Combined positive Citizen/Rarity test, explicit keeper/journal opening links and Rarity reserve/expiry replay authored. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--combined-positive-custody-occurrence-links-and-rarity-entitlement-transitions).


> **25.12.2026 — Custody-Teilstand:** Supply delta/counter review, immutable active occurrence-link recovery and conservative funded-vault coverage authored; exact CI and actual additional owning-source adapters pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-25--supply-transition-review-durable-active-provenance-and-backed-vault-classification).


> **26.12.2026 — Custody-Teilstand:** Actual SDK cache supply rehearsal, immutable closed claim receipts and owning-store reserve/payment observations authored; exact CI and remaining liability sources pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--actual-sdk-economic-rehearsal-closed-claim-receipts-and-source-observations).


> **26.12.2026 — Custody-Teilstand:** Committed SDK supply proof test, cumulative replay archive and scoped funded-vault transition review authored. Exact CI pending; no gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--committed-supply-proof-replay-archive-and-scoped-vault-lifecycle).


> **26.12.2026 — Pflicht-CI-Reparatur:** committed supply fixture inventory failure; explicit previous-block fee sweep and full transfer/bank diagnostics added. Exact CI pending; no gate promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--required-ci-repair-committed-supply-transition-inventory).


> **26.12.2026 — Pflicht-CI-Reparatur:** exact 45 INPI validator distribution leg identified in committed bank/event evidence; independent plan and allocation membership proof corrected, CI pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--exact-committed-validator-distribution-regression-repair).


> **26.12.2026 — Economic-state consolidation:** locally verified compact replay core transferred to chain; funded entitlement transition and actual IAVL cache/reopen tests authored. Exact SDK CI and additional owning sources pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--compact-persistent-replay-core-entitlement-budget-isolation-and-sdk-recovery-candidate).


> **26.12.2026 — Authenticated Creator admission:** compact successor rebased onto exact validator distribution repair; signed source proof and four IAVL recovery acceptance authored. SDK CI and actual network drill pending. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--rebased-compact-replay-acceptance-and-authenticated-creator-source).


> **26.12.2026 — Eternal economic consensus candidate:** compact replay core published; burn membership, actual Citizen closure and committed-head SDK migration tests prepared. Local 20 tests passed; new SDK/Comet acceptance pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--authenticated-burn-memory-full-citizen-closure-and-committed-replay-migration).


> **26.12.2026 — Private EVM replay consensus candidate:** actual signed EVM cache/compact-root network and migration tests, Rarity disposition proof and strict missing-owner boundary authored; isolated kind compatibility passed. New SDK/network acceptance pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--private-evm-replay-consensus-rarity-disposition-provenance-and-owning-source-boundary).


> **26.12.2026 — Dynamic trust and economic owner candidate:** bounded upstream adjacent validator verification, retained Hybrid owner lifecycle, and compact logical work guard authored; 21 isolated replay tests passed. Actual SDK/validator acceptance and three native owning sources pending. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--sequential-validator-trust-persistent-hybrid-owner-book-and-compact-work-guard).


> **26.12.2026 — Trust and settlement candidate:** immutable trust cursor and conflicting-header freeze, checkpoint-bound owner intent and adaptive aggregate replay budget authored. 22 isolated replay tests passed; new SDK/Comet/owner acceptance pending. Sequential CI required. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--persistent-trust-cursor-authorized-hybrid-settlement-review-aggregate-execution-budget).


> **26.12.2026 — Sequential integration and owner memory:** a74ee45 published; single successor consolidated with native uinpi writer rehearsal and paged owner-history identity archive (12,288 → 12,290 synthetic identities tested). SDK acceptance and complete row retention remain open. No gate/score promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--sequential-acceptance-native-uinpi-writer-rehearsal-and-retained-owner-identity-archive).


> **26.12.2026 — Recovery and acceptance consolidation:** full closed-row payload recovery locally tested at 4,096 synthetic rows, proof-bound validator allocation planning (NOT funding authority), explicit eight-test Go acceptance gate authored. Single replacement successor, actual SDK CI pending. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--full-closed-owner-payload-recovery-authenticated-validator-allocation-ceiling-explicit-economic-acceptance).


> **26.12.2026 — Trust fixture repair:** seven of eight named economic Go tests passed on 920bb47; private directory profile corrected without weakening archive security. Actual SDK gas: 128 inserts, 9,156,733 total, 71,536 integer mean, 109,930 max. Repair acceptance pending. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--economic-acceptance-repair-private-trust-archive-fixture).


> **26.12.2026 — Routed funding and sealed archive candidate:** targeted trust-fixture repair published on main; atomic pre-distribution fixture and signed owner archive generation manager prepared. Exact new archive source locally tested; 10-test acceptance and SDK extensions pending. No new monetary rights or pruning. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--atomic-validator-routing-rehearsal-and-sealed-owner-archive-generations).


> **26.12.2026 — Native F1, batch gas and complete archive chain:** discarded actual SDK F1 route and committed-baseline batch gas tests authored; three-generation recovery passed locally, typed checkpoint/migration rehearsal pending. Single consolidated successor, 12-test acceptance, no new funding permissions or pruning. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--native-f1-rehearsal-measured-sdk-batch-guard-and-complete-archive-migration-review).


> **26.12.2026 — SDK batch visitor repair:** 11/12 economic tests passed on 636a521, including actual discarded F1 route and archive recovery; SDK iterator exhaustion semantics corrected in fixture, full keyspace check retained. Repair CI pending. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--sdk-batch-recovery-iterator-repair).


> **26.12.2026 — Protected vault and archive commitment candidate:** 11/12 economic tests passed on 636a521; iterator repair 6d252a9 passed full Go test stage. Protected F1 fixture, shared block-budget planner and signed archive commitment prepared; planner locally tested; new SDK acceptance pending. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--protected-vault-identities-shared-block-budget-review-and-signed-archive-commitment).


> **26.12.2026 — Scoped firewall and upgrade continuity:** 6d252a9 fully CI-confirmed, f40edfd published on main. Scoped vault send permit and single-validator two-binary synthetic archive commitment tests authored; clustered 64-identity stress locally passed with 8 conflicting batches rejected. Fifteen-test acceptance prepared, no production activation. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--scoped-vault-send-firewall-clustered-congestion-review-and-real-two-binary-archive-continuity).


> **26.12.2026 — Persistent vault and four-validator upgrade candidate:** f40edfd fully CI-confirmed, 1c1c2ca published and 15-test Go stage passed. Actual committed H2/H3 vault fixture, membership-backed liquidity/Creator reconstruction and scheduled H30 four-validator two-binary owner archive drill authored. Sixteen named acceptance executions and new tagged CI step prepared; no new tests claimed passed, productive source coverage remains 2/5. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--persistent-native-vault-settlement-owner-proof-reconstruction-and-four-validator-scheduled-upgrade).

[Release-Umfang und Protocol DNA](../docs/PRODUCTION_HARMONIZATION.md#release-umfang-und-protocol-dna) · Der Explorer prüft drei CI-Meldungen. Das Testnet-Profil verbindet Genesis, Supply, Binary, Modulversionen und den H2.1-Nachweis. DEC-022 bleibt für 1.0 deaktiviert. Alle Freigaben bleiben gesperrt.

[Custody-Nachweis f9f8b89](../docs/PRODUCTION_HARMONIZATION.md#gemeinsame-prüfung-mit-dem-privaten-liquiditätsbuch) · 3/5 Quellen im gemeinsamen privaten SDK-Test bei H112–115 einschließlich Neustart. Citizen, Rarity und Liquidity sind dort geprüft. Creator, Vault und der reguläre Betrieb bleiben offen.


> **26.12.2026 — Bounded denomination proof pages:** f930848 fully CI-confirmed; denomination-index selection, streaming bank verifier and committed-page diagnostic authored with boundary/negative regressions. Existing 4096-account and 16 MiB proof limits retained. New CI pending; no productive scope promotion. [Evidence boundary](../docs/PRODUCTION_HARMONIZATION.md#2026-12-26--bounded-native-denomination-inventory-and-streaming-bank-proof-pages).
