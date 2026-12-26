# Protokoll-Roadmap und Abnahmekriterien

> **Abend-Audit 26.12.2026:** [Fünf Custody-Quelltypen, Scores, 45 Korrekturen und native/EVM-Release-Lanes](PRODUCTION_HARMONIZATION.md#26122026--abend-audit-fünf-custody-quelltypen-und-regulärer-release-pfad). Basis 7b3053f; letzter bei Erstprüfung vollständig grüner Stand 1c29e8a, 5/5 private Quelltypen und 17 Bewegungen, keine produktive Freigabe. Testnet-Planungsindex 51.64 (heuristisch); DEC-022 EVM für 1.0 deaktiviert, SC-CI bleibt Pflicht. Head-CI gesondert prüfen.


> **Production Testnet Master Audit 26.12.2026:** [Bewertung, Prioritäten, 66 Verbesserungen, Vergleiche und automatisierter Release-Pfad](PRODUCTION_HARMONIZATION.md#26122026--production-testnet-master-audit-und-automatisierter-release-pfad). Basis `5aeaafb`, 12/12 EVM-Kandidatentests, 16 Economic-Ausführungen und neuer H30-Upgrade-Schritt PASS; Custody 2/5, Testnet-Index 47.84 (heuristisch), keine formale Freigabe. Vollständigen Head-CI-Status gesondert prüfen.


> **Deep Mainnet Audit 25.12.2026:** [Modul-Scores, fehlende Fähigkeiten, Mermaid, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--deep-mainnet-audit-und-superierung). Basis `580413c`: alle drei Workflows erfolgreich, 13 Jobs PASS/1 übersprungen, 12/12 EVM-Kandidatentests und separater H=90-Boundary-Replay PASS. Keine Produktionsfreigabe. DEC-022 Scope explizit entscheiden.


> **Abend-Audit 25.12.2026:** [Aktuelle Evidenz, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--abend-audit-und-priorisierte-mainnet-konsolidierung). [`de5dc6a`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51817481173/job/160196456332) bestand alle 12 nativen Kandidatentests einschließlich der Vier-Prozess-Migration bei H=90. [Der getrennte Replay von `79c9df8`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51818868252/job/160200878207) bestätigte das Originalarchiv und lehnte alle vier Negativfälle ab. [Batch 01 und Journal](PRODUCTION_HARMONIZATION.md#custody-und-journal-am-25122026) · [Banknachweise und Zahlungsjournal](PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026) · [SDK-Journal und wechselnde Citizen-Ansprüche](PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche) · Im SDK-Test stimmen bei H32 drei Creator-Zahlungen und drei Citizen-Bewegungen mit dem gespeicherten Journal überein. Die Hybrid-Liquidität nutzt getrennte Testwerte. Der gemeinsame Nachweis aller fünf produktiven Quellen bleibt offen. Originalmatrix 106 Teilziele / 267 Teilstände / 18 ohne Abnahme. Scores 70/25/35 bleiben qualitative Produktionsbasis; keine Gate-Schließung.



> **Aktueller Produktionsaudit 25.12.2026:** [Arbeitsfolge, Risiko- und Evidenzmatrix](PRODUCTION_HARMONIZATION.md#25122026--aktueller-produktionsaudit-und-verbindliche-arbeitsfolge). Basis `3be342b`; vorheriger Referenzlauf grün, native EVM bleibt offen. Technisch 70/100, produktive SC 25/100, Mainnet 35/100 (qualitativ). Keine neue Freigabe oder Gate-Schließung. Historische Angaben unten behalten ihren jeweiligen Prüfstand.


> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

Diese Roadmap ist eine technische Reihenfolge, keine Zusage eines Veröffentlichungsdatums. Ein Schritt gilt erst als abgeschlossen, wenn die genannten Nachweise vorliegen.

> [!IMPORTANT]
> [**P0 / RELEASE BLOCKER — Critical Production Masterplan**](CRITICAL_PRODUCTION_MASTERPLAN_V1.md) (22.12.2026): Vor jedem Entwicklungsbatch prüfen. Native 18er-Einheiten, Reihen-/Halving-/Rarity-Kontinuität, atomare Emission und Sicherheitsgates zuerst. Keine ungeprüfte Aktivierung.

## Arbeitsstand — 17.12.2026

- Der vollständige Cosmos-SDK-Quellbaum unter `chain/` ist im Branch `main` versioniert.
- `x/pyramid` ist registriert und integriert; Genesis-Validierung, Keeper-State, DefaultGenesis und ExportGenesis sind vorhanden.
- Lokale Nachweise laut Terminalausgaben: `go build ./...`, `go test ./... -count=1`, 15/15 Python-Genesis-Prüfungen und Python-/Go-Merkle-Root-Abgleich über 1.000.000 Slots.
- Die lokale Ein-Validator-Chain `inpinity-local-1` hat Block 1 und 2 committed; eine spätere Statusabfrage zeigte Höhe 30. Der Validator war BONDED.
- Export/Import und erneute Hash-/Root-Prüfung sind für die kleine 4-Slot-DefaultGenesis nachgewiesen.
- Ein separater lokaler Ein-Validator-Kandidat `inpinity-pyramid-1` mit 1.000.000 Produktionsslots wurde gestartet (frühe Prüfung: Höhe 61, `catching_up=false`). 100-Block- und Neustartnachweis sowie isolierter App-Restore bestanden. Kaltsicherung und Wiederherstellung einer temporären Node bestanden. Unabhängige Validatoren, Clean-Checkout-/CI- und Protobuf-Reproduzierbarkeit bleiben offen.
- Das Merkle-Encoding ist weiterhin DRAFT — NOT FROZEN.
- Die lokale Testkonfiguration verwendet `stake`; native `uinpi`-Konfiguration ist nicht freigegeben.

Ein erfolgreicher lokaler Build oder ein einzelner lokaler Validator ersetzt keinen Clean-Checkout-, Mehrknoten-, Audit- oder Produktionsnachweis.

## Gate 0 — Repository und Spezifikation

- [x] Pi/Phi-Pyramiden-Geometrie dokumentiert.
- [x] INPI-Supply- und Präzisionsziel dokumentiert.
- [x] Sicherheits- und Determinismus-Leitplanken dokumentiert.
- [~] Zielgerichteter Konsistenzabgleich der Block-/Slot-Dokumente durchgeführt: ADR-0001 bis ADR-0003, DEC-002, Pyramid-Spezifikation, Claim-Entwurf, Recovery-Checkpoint-Grenze, Modularchitektur und Traceability-Matrix sind auf die Leitlinien 385–391 abgestimmt. Der vollständige Dokumentationsabgleich der übrigen Domänen bleibt offen.
- [ ] Protokollentscheidungen versionieren und offene Punkte als ADRs führen.

**Abnahme:** README, Master-Konzept, Konfigurations- und Pyramiden-Spezifikation widersprechen einander nicht.

## Gate 1 — Cosmos-SDK-Abhängigkeiten und Protobuf-Generierung festlegen

1. [x] Lokales Scaffold versioniert und integriertes Modul auf `main`.
2. [x] SDK v0.55.2 und CometBFT v0.40.1 im Modul festgehalten; IBC-Go v11.2.0 vorhanden.
3. [~] Go-Direktive 1.26.11 und lokale Go-Version 1.27.4 erfasst; verbindliches CI-Image und vollständige Toolchain-Matrix noch offen.
4. [~] Protobuf-Quellen und generierte Typen sind im Repository vorhanden; reproduzierbare Neu-Generierung auf Clean Checkout noch nicht nachgewiesen.
5. [x] Lokaler `go build ./...` und `go test ./... -count=1` bestanden.
6. [x] Reguläre Go-Tests, Vet, Build und Module Verification im GitHub-CI-Checkout bestätigt (d040853, regulärer Job). Isolierte Protobuf-/AI-Gates getrennt bewerten.

**Abnahme:** Teilweise bestanden. Regulärer Go-CI-Build bestätigt; isolierte AI-CI bestätigt; Go-versionsabhängige gzip-Differenz bei query.pb.go nachgewiesen (dekomprimiert identisch), Generator auf Go 1.26.11 gepinnt, Mac-/Linux-CI-Abnahme beider Query-Dateien bei 517d9af bestanden. Keine vollständige Toolchain-Reproduzierbarkeit. Siehe [P0 CI-Gates](AI_P0_CI_GATES.md) und [Projektstatus 18.12.](PROJECT_STATUS_2026-12-18.md).

## Gate 2 — Native Denomination uinpi konsistent konfigurieren

1. 18 Dezimalstellen sind seit 22.12.2026 bestätigt. Exakten Base-/Display-Denom (inpi/uinpi), sichere Power-Reduction und SDK-Kompatibilität gemäß DEC-008 und Critical Production Masterplan vor Umstellung abnehmen. Die aktuelle Testchain verwendet stake.
2. SDK-Bond-Denomination auf uinpi umstellen.
3. CLI-Defaults, Gebührenkonfiguration, Ignite-Profil, Faucet und Dokumentation synchronisieren.
4. Demo-Denominationen stake und token aus dem INPI-Profil entfernen.
5. Tests ergänzen, die unerwartete Denominationen ablehnen.

**Abnahme:** Alle Geldbeträge verwenden ganzzahlige uinpi-Einheiten; keine aktive Konfiguration verwendet stake oder token als INPI-Einheit.

## Gate 3 — Bank- und Staking-Genesis aufeinander abstimmen

1. Versioniertes lokales Genesis-Profil mit Chain-ID, Konten und Testbeträgen festlegen.
2. Bank-Genesis und Modul-Konten mit uinpi-Salden konfigurieren.
3. Validator-Self-Delegationen und Bonded-Pool-Bestand mit derselben Denomination konfigurieren.
4. Staking-Parameter, Mindestgebühren und Mint-Genesis auf Konsistenz prüfen.
5. Genesis-Validierung für Salden, Delegationen, Denominationen und Supply-Invarianten implementieren.
6. Keine Produktionsschlüssel oder echten Vermögenswerte verwenden.

**Abnahme:** Ein automatisierter Validator weist inkonsistente Bank-, Staking-, Gebühren- oder Mint-Denominationen zurück. Genesis-Beträge und Validator-Self-Delegationen sind nachvollziehbar und reproduzierbar.

## Gate 4 — Validator-Konfiguration und lokale Genesis-Validierung implementieren

- [x] 374 – Keeper-Audit gegen die kanonischen Git-Ziffern nach Creator-Commits. [ISBP-Studie](SUBBATCH_PERFORMANCE_PLAN_V1.md) mit PIC, neun Vektoren und Restore-Vergleich. Kein neuer Konsenspfad.
- [x] 362–371 [Teilprüfungen](IDEENKATALOG_ERWEITERUNG_354-371.md) für Release, Bank, Keeper, Migration und Slot-Proofs. DEC-002, Merkle-Freeze und INPI-Regeln bleiben offen.
- [x] 354–361 [Genesis-Tests und Wiederherstellung](GENESIS_COMPATIBILITY_MATRIX.md) mit Schreibfehlern, Versionsmatrix und AppHash-Replay. Plattformvergleich und Spitzenspeicher offen.
- [x] 351, 353, 371, 378 und 381 [Offline-Abgleich der ursprünglichen Genesis](IDEENKATALOG_ERWEITERUNG_351-353.md) mit dem kompilierten Modulprofil. Freigabe durch unabhängige Betreiber offen.

- [x] Isoliertes lokales Node-Home unter `$HOME/inpinity-localnet` angelegt.
- [x] Lokale Test-Genesis mit Chain-ID `inpinity-local-1` validiert.
- [x] Wegwerf-Validator initialisiert und als BONDED abgefragt.
- [x] Pyramid-State aus der kleinen DefaultGenesis exportiert und Ziffern, Hashes und Root erneut geprüft.
- [x] Separates Node-Home `$HOME/inpinity-genesis-validation-1` mit Chain-ID `inpinity-pyramid-1` und vollständigen 1.000.000 Produktionsslots initialisiert und gestartet (lokaler Ein-Validator-Nachweis).
- [x] Produktions-Genesis validiert; Gentx erzeugt und gesammelt; CometBFT-Blockproduktion dokumentiert.
- [x] [CLI-Export, Neuimport und Re-Export](GENESIS_PRODUCTION_IMPORT.md) der Produktionsartefakte in einer temporären Chain geprüft.
- [x] App-Integrationstest für Produktions-Genesis ergänzt und lokal bestanden (Artefaktprüfung, Import, Export, erneuter Import in frische App-Instanz und Root-/Ziffernvergleich); vollständiger Go-Testlauf bestanden und GitHub Actions für `main` erfolgreich. Der [CLI-Export/Import](GENESIS_PRODUCTION_IMPORT.md) bestand in CI und auf macOS (47de6f5). Kaltsicherung siehe Idee 268.

**Abnahme:** Produktions-Genesis lokal gestartet; isolierter CLI-Roundtrip und Cold Restore geprüft. State Sync und unabhängige Betreiber bleiben offen.

## Gate 5 — Lokalen Node starten und Blockproduktion nachweisen

- [x] Lokaler Ein-Validator-Node mit registriertem `x/pyramid` gestartet.
- [x] Block 1 und 2 nachweislich finalisiert und committed.
- [x] Spätere RPC-Statusabfrage zeigte Höhe 30 und `catching_up=false`.
- [x] Validator-Abfrage zeigte `BOND_STATUS_BONDED`.
- [x] Produktions-Genesis-Kandidat mit 1.000.000 Slots lokal gestartet; frühe Prüfung: Höhe 61, `catching_up=false`.
- [x] Mindestens 100 aufeinanderfolgende Blöcke mit Chain-ID, Genesis-Hash, App-Version und Blockhöhe protokollieren. [Block Evidence V1 / Idee 392](BLOCK_EVIDENCE_V1.md): lokaler RPC-Nachweis 9288–9387 und Offline-Prüfung am 20.12.2026 bei 0956592 bestanden.
- [x] 206–208 [Versionsvergleich](BLOCK_EVIDENCE_V1.md) und gemeinsame Go-/Python-Vektoren implementiert.
- [x] 206–208 Zwei [Regelfenster](BLOCK_EVIDENCE_V1.md) mit 185 verschiedenen Höhen und übereinstimmenden Regelwerten geprüft.
- [ ] Autorisierte Release-Bindung separat nachweisen.
- [x] 209–211 und 388 [isolierter Claim-Replay](SLOT_CLAIM_SPEC.md) mit Citizen-Prüfung, Reihenfolge und Negativtests.
- [ ] SDK-Transaktionen, Gebühren und persistente Claim-Invarianten nach Spezifikationsfreigabe prüfen.
- [x] Kontrollierten Neustart testen: [Restart Evidence / Idee 394](RESTART_EVIDENCE_V1.md), lokale Abnahme 20.12.2026 bei f8ddf29, zwei neue Blöcke nach Start und identische Historie.
- [x] [407–412](APP_RECOVERY_V1.md) Isolierte App-Wiederherstellung, AppHash-Vergleich, Abweichungsdiagnose und RPC-Prüfung implementiert.
- [x] 412 Einzelnode-Wiederholung auf `fa63a1b` für 100 Header bestanden.
- [x] 412 Zwei synchronisierte Prozesse mit getrennten Datenbanken auf demselben Rechner verglichen. 100 historische Header und eine lokale ABCI-Höhe geprüft.
- [x] 268 [Node-Kaltsicherung und Wiederherstellung](APP_RECOVERY_V1.md) in GitHub Actions auf 31769e8 geprüft. 100 historische Blöcke stimmen überein, Fortsetzung von Signierhöhe 103 bis 113.
- [ ] SDK-Snapshot und unabhängige Wiederherstellung über State Sync prüfen.

**Abnahme:** Lokaler Testchain-Start und erste Blockproduktion nachgewiesen; 100-Block-RPC-Nachweis erbracht; kontrollierter Restart bestanden; isolierter Node-Restore mit Produktionsgeometrie bestanden. CLI-Export/Import in CI bestanden.

## Gate 6 — Pyramiden-Protokoll

**Aktualisierung 17.12.2026:** Die sieben Architektur-Leitlinien 385–391 wurden angenommen; siehe [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md). DEC-002 bleibt OPEN. Die Leitlinien entscheiden weder Modell A–D noch eine EndBlock-/Slot-Aktivierungsregel.

- [x] Go-Geometriebibliothek und Invarianten-Tests.
- [x] `x/pyramid` als Cosmos-SDK-Modul integriert.
- [x] Genesis-Validierung, Keeper-State und ExportGenesis implementiert.
- [x] Python-/Go-Cross-Verification des vollständigen 1.000.000-Slot-Merkle-Roots.
- [ ] Merkle-Encoding nach unabhängiger Review und formalen Testvektoren einfrieren.
- [x] Read-only `GenesisInfo`-Query implementiert: Proto, Query-Server, Gateway-Registrierung und Keeper-Unit-Tests vorhanden.
- [x] Lokaler REST-Gateway-Integrationstest mit kleiner DefaultGenesis (2 Reihen, 4 Slots): HTTP 200, 7/7 Antwort-/Genesis-Prüfungen bestanden; erneute Go-Merkle-Root-Berechnung stimmte überein.
- [x] Direkter gRPC-Client-Aufruf: [opt-in Live-Transporttest 402](PYRAMID_TRANSPORT_INTEGRATION_V1.md) laut Betreiberlauf auf `743a504` lokal bestanden.
- [x] REST-Stichprobe mit 1.000.000 Slots über GenesisInfo und beide Digits-Präfixe am 20.12. bestanden.
- [x] Live-Grenzfälle am Millionenprofil in Test 402 lokal bestanden (10 gültige und 11 abgewiesene Anfragen).
- [x] [403](PYRAMID_TRANSPORT_INTEGRATION_V1.md) lokal mit 100 historischen Blöcken von 12.201 bis 12.300 auf `9c34817` bestanden.
- [x] 404 Go-Referenz für Modell A als isoliertes Paket mit Grenztests implementiert.
- [x] 405 Gemeinsamen Prüfwert für eine Million Slots hinterlegt und mit Python geprüft.
- [x] 406 Wiederholungsprüfung des festen historischen Fensters implementiert und mit Testdaten geprüft.
- [x] 404–405 Go-Tests und Übereinstimmung mit dem Python-Prüfwert auf [3d1e81a](https://github.com/Xpective/inpinity-pyramid/actions/runs/50631287484/job/156230439437) bestätigt.
- [x] 406 Originalfenster auf `84298cd` erneut geprüft. Quelle und Projektion stimmen überein.
- [x] 352 [Kosten gemeinsamer Zweige](IDEENKATALOG_ERWEITERUNG_351-353.md) an bestehenden Einzelpfaden messen. Multiproof-Format offen.
- [ ] Proof-Services separat spezifizieren und implementieren. [Offline-Draft-Proof-Engine / Idee 395](PYRAMID_PROOF_ENGINE_V1.md) lokal als Draft abgenommen; [Genesis Guard / Idee 396](GENESIS_GUARD_V1.md) lokal abgenommen; kein Proof-RPC und kein Freeze.
- [ ] DEC-002: konkretes Block-/Slot-Modell, Startblock, Referenz-vs.-Verbrauch, leere Blöcke, Fehler-/Replay-Semantik und Kapazitätsende entscheiden und deterministisch testen. [Offline-Studie 397](BLOCK_SLOT_STUDY_V1.md) vergleicht A/B ohne Transition; DEC-002 bleibt offen; fortlaufende Blockhöhen nach 1 Mio. bestätigt.
- [x] 385–389 – Trennung im isolierten Creator-Speicher, Achsenvergleich und Kapazitätsgrenze in Modell A getestet.
- [ ] Trennung bei jeder späteren App-Integration erneut prüfen. Kein EndBlock-Hook ohne Lifecycle-Vertrag.
- [x] 390 Getrennte Datenbanken von Validator und Full Node über [P2P-Test](APP_RECOVERY_V1.md) verglichen.
- [ ] AppHash mit mehreren stimmberechtigten Validatoren auf unabhängigen Rechnern vergleichen.

**Abnahme:** Modul und Genesis-Kern sind integriert; Konsens-Format-Freeze, Proof-Queries, Slot-Zuordnung und Mehrvalidatorenvergleich bleiben offen.

## Gate 7 — Native INPI-Ökonomie

- [x] 34, 36–53 Offline-Simulation mit Cap-, Halving-, Burn- und Rundungstests geprüft. [Ergebnisse](INPI_ECONOMY_ENGINE_V1.md)
- [x] 212 Salden und Supply für jede Denomination im SDK-Replay und nach Wiederherstellung geprüft, einschließlich Negativtests.
- [x] 35, 171, 212, 368 [SDK-Lauf](INPI_ECONOMY_ENGINE_V1.md) auf e70ffa3 bestanden. 198 stake netto in 99 Übergängen. Das 6-s-Ziel wurde im Fenster unterschritten.
- [ ] DEC-007 Kalender oder Blockhöhe festlegen. Die Messung allein ändert den Zeitplan nicht.
- [ ] Rundungsrest-Regel und Verteilungsbuchungen festlegen.
- [~] [Liquidity Bootstrap](INPI_LIQUIDITY_BOOTSTRAP_V1.md): Brutto-Cap ohne Remint und 100 Mio. Reserve bestätigt; 18er-Präzision seit 22.12.2026 bestätigt; LP-Simulation und Burn-Integration noch abnehmen, keine Aktivierung.
- [ ] Supply-Zähler und Mint-Cap als Konsenszustand implementieren.
- [ ] Halving-Grenzen, Cap-Erschöpfung, Überlauf und Genesis-Allokation nach Einbindung in die App testen.
- [ ] Treasury-Ausgaben mit Timelock und öffentlichem Audit-Trail definieren.

**Abnahme:** Keine Mint- oder Transfersequenz kann den Supply-Cap verletzen; alle Reward-Anteile buchen exakt.

## Gate 8 — Creator und Guardian

- [x] 61–63 Das [Go-Modell](CREATOR_REGISTRY_MODEL_V1.md) leitet Projekte aus Lock und Claim ab und prüft das Limit über mehrere Slots hinweg.
- [x] 310, 369, 385 [isolierter SDK-Speicher](CREATOR_REGISTRY_MODEL_V1.md) mit Commit, Neustart, Rollback und Importprüfung. Kein App-Wiring.
- [x] 202, 369, 391 [SDK-Upgrade-Probe](APP_RECOVERY_V1.md) mit Creator-Store ab Testhöhe 102 und AppHash-Vergleich bis 104.
- [x] 209, 211, 308, 310 und 349 im isolierten Test erweitert. [Signierte Claims](SLOT_CLAIM_SPEC.md) und [gRPC-Einzelabfrage](CREATOR_REGISTRY_MODEL_V1.md) bleiben außerhalb von chaind.
- [x] 303, 308, 388 [Signierter Eigentümerbeleg, Blockgrenzen und geordnete SDK-Claims](SLOT_CLAIM_SPEC.md) in der temporären App.
- [x] 304–306 [Projektnamen, Statuswechsel und Teamrechte](CREATOR_REGISTRY_MODEL_V1.md) im isolierten SDK-Store mit Widerruf und Genesis-Reimport geprüft.
- [x] 307–309 [Einspruch und Wechsel der Projektverwaltung](CREATOR_REGISTRY_MODEL_V1.md) sowie [rollendes Claim-Limit](SLOT_CLAIM_SPEC.md) im SDK-Test. Schlichtung, Sybil-Schutz und Schlüsselverlust bleiben offen.
- [x] 311–318 [Signierte Werkrevisionen, Herkunft und externe Medien](CREATOR_REGISTRY_MODEL_V1.md) im SDK-Test und lokalen CLI. Öffentliche Aktivierung und unabhängige Belegprüfung offen.
- [x] 149–153 und 319–326 [Beitragsprüfung mit Einspruch und gestuften Abnahmen](CONTRIBUTION_REVIEW_V1.md) offline getestet. Keine Auszahlungen oder Konsensrechte.
- [ ] Verbindliche SDK-Regeln für ein Projekt und Creator-Identität spezifizieren. [Idee 398 / State-Vertrag](CREATOR_REGISTRY_V1.md) als Entwurf, keine Claim-Implementierung.
- [x] [413–415](CREATOR_REGISTRY_MODEL_V1.md) Isolierte Projektreservierung für 398/400/401 mit Indexprüfung und Modellmigration implementiert.
- [x] [416–418](CITIZEN_VALIDATOR_STUDY_V1.md) Idee 140 als isolierte Lock-Historie mit getrennter Belegung und Creator-Prüfung umgesetzt.
- [x] 132, 140, 212 [Signierte SDK-Einzahlung und gedeckter Test-Claim](CITIZEN_VALIDATOR_STUDY_V1.md) in temporärer App. Erster Banktest auf 36f6aa2.
- [x] 132, 140, 211, 212 [SDK-Claim, Rückzahlung und erneute Jahresfrist](CITIZEN_VALIDATOR_STUDY_V1.md) mit Neustart im Test. Öffentliche Aktivierung offen.
- [x] 419–421 Validator-Anteile, Provision und Konzentration als Rechenmodell ergänzt.
- [x] [422–424](VALIDATOR_WINDOW_V1.md) RPC-Auswertung für Teilnahme und Konzentration sowie Laufzeit-, Delegations- und Reward-Modelle implementiert.
- [x] 422–424 Lokale Abnahme auf `af9a820` mit zwei Fenstern zu je 100 Commits und Laufzeitmodell.
- [x] [425–427](VALIDATOR_PROFILE_V1.md) SDK-Abgleich, Budgetprüfung und lokaler Explorer-Import mit Testdaten geprüft.
- [x] 425–426 SDK-Abgleich und offene Provision am Betreiber-Node auf Höhe 12.957 bestätigt.
- [ ] 427 Sichtprüfung im Explorer, unabhängige Validatoren und Betreiberzuordnung prüfen.
- [ ] Lock-Verwahrung, Denom, Unbonding, Slashing und Reward-Verteilung vor SDK-Integration entscheiden. Idee 148 bleibt Forschung.
- [~] [Tokenfactory 400](NATIVE_TOKENFACTORY_V1.md): isolierter Go-Policy-Kandidat, keine App-Registrierung; Creator-/Bank-/Fee-Gates offen.
- [~] [Creator Assurance 401](CREATOR_ASSURANCE_V1.md): isolierte Wartefrist-/Review-Policy, einjähriger Audit und optionaler früher Review; keine Claim- oder Score-Aktivierung.
- [ ] Risikoindikatoren zunächst nur als Warn-/Flag-System starten.
- [ ] Einspruchs- und Review-Verfahren implementieren.
- [ ] Sanktionen an klare Governance-Regeln und Timelocks binden.
- [ ] Sybil-, Manipulations- und Datenschutzrisiken prüfen.

**Abnahme:** Keine KI-Ausgabe kann allein Vermögen einfrieren oder Konsenszustand ändern.

## Gate 9 — Recovery und Interoperabilität

- [x] 327–334 [Lokaler Recovery-Drill](APP_RECOVERY_V1.md) mit Archivwechsel, Checkpoint-Abgleich, neuer Chain-ID und signierter Abschlusschronik. Unabhängige Betreiber und externe Verankerung offen.
- [x] 335–342 und 83 [Offline-Prüfung der Interoperabilität](INTEROPERABILITY_V1.md) mit Genesis-Belegen, Wiederholungsschutz und Deckungsalarm. Produktive IBC-Verbindungen bleiben offen.
- [x] 343–350 [Slot-Prüfung und Netzwerkdiagnose](EXPLORER_LIVE_V1.md) im lokalen Explorer. Automatischer Indexer und Chain-Events offen.

- [ ] Merkle-Format, Domain-Separation und Proof-Vektoren veröffentlichen.
- [x] Lokalen Cold Restore mit 100 identischen historischen Headern, zwei signierten Testtransaktionen und [Wiederaufbau des ISBP-Index](APP_RECOVERY_V1.md) geprüft.
- [x] [Explorer-Navigation](EXPLORER_LIVE_V1.md) von Position 0 bis 8191 mit separatem Ausführungscode und Herkunftshinweis.
- [ ] Wiederherstellung aus unabhängigen Archiven und Authentisierung der Ergebniscodes prüfen.
- [ ] IBC-Light-Client- und Upgrade-Risiken prüfen.
- [ ] Externe Witnesses unabhängig verifizieren.

**Abnahme:** Proofs sind reproduzierbar; externe Systeme können keine unbestätigten Zustände autorisieren.

## Gate 10 — Öffentliches Testnet und Mainnet

- [ ] Mindestens drei unabhängige Betreiber und getrennte Signier-Infrastruktur.
- [ ] Monitoring, Snapshots, Wiederherstellung und Incident-Response.
- [ ] Externes Sicherheitsreview und dokumentierte Behebung aller kritischen Findings.
- [ ] Genesis, Binaries, Source-Commit und Hashes reproduzierbar veröffentlichen.
- [ ] Governance- und Upgrade-Probe erfolgreich abschließen.

**Abnahme:** Unabhängige Betreiber können das Netzwerk anhand veröffentlichter Artefakte reproduzieren und sicher betreiben.

## Dauerhafte Qualitätsregeln

- Keine Konsensfunktion ohne Spezifikation und deterministische Tests.
- Keine Tokenomics-Aussage als implementiert kennzeichnen, bevor Code und Tests existieren.
- Keine Mainnet-Schlüssel oder echten Vermögenswerte für Entwicklungs- und Testzwecke.
- Jede Protokolländerung braucht Review, Migration und nachvollziehbare Versionshistorie.
- Kein lokales Testnet starten, solange die vorherigen Genesis- und Toolchain-Gates nicht bestanden sind.

## Ergänzender AI-Arbeitsstrang (18.12.2026)

Die [AI Citizen Production Roadmap](AI_CITIZEN_PRODUCTION_ROADMAP.md) ordnet die 72 [AIC-Ideen](AI_CITIZEN_IDEAS_001-072.md). Parallel zu den unveränderten Chain-Gates: lokale Lernfunktionen, unabhängige Nachweise, Identität/Sandbox, Föderationssimulation; erst nach gesonderten Entscheidungen echte Governance, Treasury und Validatoren. 37 % aggregierte AI-Projektkontrolle als Architekturgrenze, nicht BFT-Voting-Power; separate streng niedrigere Konsensgrenze. AI-Rechte ausschließlich durch Menschen. Keine Freigabe, keine Änderung an bestehender Genesis.

P0 candidate code: native_row_economy.py, pyramid_range_study.py,
monetary_shadow.py, offchain/monetary. Unit/negative tests and Go/Python
vectors added; P0 production acceptance remains open. See masterplan.

[Custody-Nachweis f9f8b89](PRODUCTION_HARMONIZATION.md#gemeinsame-prüfung-mit-dem-privaten-liquiditätsbuch) · 3/5 Quellen im gemeinsamen privaten SDK-Test bei H112–115 einschließlich Neustart. Citizen, Rarity und Liquidity sind dort geprüft. Creator, Vault und der reguläre Betrieb bleiben offen.

### 2026-12-26 — Nacht-Audit

> **Nacht-Audit 26.12.2026:** [Native Flow, Proof-Skalierung und 45 Korrekturen](PRODUCTION_HARMONIZATION.md#26122026--nacht-audit-native-flow-integrität-proof-skalierung-und-produktionskomposition). Basis 9eb84d3, f930848 alle drei Workflows grün, 22 gemeinsame private Bewegungen, 147 sends in elf Performance-Übergängen, median −46.04% ns/op; Testnet-Planungsindex 54.36 (heuristisch). Private Runtime, 256-Flow-Window und 4096-Konten-Cap bleiben Blocker. Head-CI gesondert prüfen.
Keine Runtime-, Parameter-, Scope- oder Gate-Aktivierung.
