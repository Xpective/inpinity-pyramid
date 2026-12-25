# Inpinity – Produktionsharmonisierung

Basis: main 93bf827, 20.12.2026. Dieser Plan ergänzt den bestehenden
[Modulplan](MODULE_ARCHITECTURE.md), die [Roadmap](PROTOCOL_ROADMAP.md),
die [Einzelmatrix 1–391](IDEA_TRACEABILITY_MATRIX.md), [392–393](IDEENKATALOG_ERWEITERUNG_392-393.md), [394](RESTART_EVIDENCE_V1.md),
[395](PYRAMID_PROOF_ENGINE_V1.md), [396](GENESIS_GUARD_V1.md), [397](BLOCK_SLOT_STUDY_V1.md), [398](CREATOR_REGISTRY_V1.md), [399](INPI_ECONOMY_ENGINE_V1.md), [400](NATIVE_TOKENFACTORY_V1.md), [401](CREATOR_ASSURANCE_V1.md), [402–406](PYRAMID_TRANSPORT_INTEGRATION_V1.md), [407–412](APP_RECOVERY_V1.md), [413–415](CREATOR_REGISTRY_MODEL_V1.md), [416–421](CITIZEN_VALIDATOR_STUDY_V1.md), [422–424](VALIDATOR_WINDOW_V1.md), [425–427](VALIDATOR_PROFILE_V1.md),
den [AI Citizen Katalog](AI_CITIZEN_IDEAS_001-072.md) und
[AI-Masterplan](INPINITY_AI_MASTERPLAN.md). Kein zweites State-Modell.
Separater Governance-Forschungskatalog: [GOV-001–060](PLURAL_GOVERNANCE_MILLENNIUM_ROADMAP.md), keine neuen DEC-Freigaben.
Ergänzung: [GOV-061–070 / Humanity Fund](HUMANITY_SOLIDARITY_FUND_V1.md),
10-%-Sozialziel vom Projektinhaber vorgegeben, Einnahmebasis und Aktivierung offen.

## Inventar und Arbeitsvertrag

Alle Markdown-Dateien gehören in den [Index](DOCUMENTATION_INDEX.md).
Idee 393 prüft den vollständigen Git-Quellbestand, nicht nur den Ordner docs.
Die historischen gruppierten Ideen werden als einzelne IDs gezählt, nicht
als einzeln abgenommene Funktionen. Der AI-Masterplan enthält A01–A24,
B01–B12, C01–C07 und zusätzlich M01. Weitere lokale Lernkonzepte bleiben
über ihren Dokumentpfad erhalten; sie werden nicht willkürlich umnummeriert.

Vor jedem Modul-Commit: relevante Originalideen, Einzelmatrix, ADRs,
DEC-Register, konkrete Implementierung und Tests abgleichen; Widersprüche
explizit dokumentieren. Jede neue Idee bekommt eine eindeutige ID, eine
Quelle, Zuständigkeit, Abhängigkeit, Codepfad und Abnahmegrenze. Der
historische Matrixstand wird nicht rückwirkend als vollständig getestet
umgedeutet. Das Gate erfasst alle Dateien strukturell, ersetzt aber keine
inhaltliche Einzelprüfung. Ein grüner Test ist nur ein Nachweis für den
tatsächlich getesteten Umfang.

## Gemeinsame Produktionspfade

| Pfad | Originalquellen / Ideen | Ausführbare nächste Abnahme |
|---|---|---|
| Pyramid und Chain-Basis | 1–33, 157–213, 295–302, 351–391; ADR-0001/2/3 | Blocknachweis 392 und Restart 394 lokal bestanden; Kaltsicherung, CLI-Roundtrip und AppHash-Abgleich mit einem Full Node in CI geprüft; Draft-Proofs 395 und Genesis Guard 396 lokal bestanden; Offline-Studie 397, direkter gRPC-Transporttest 402 lokal bestanden, 403 lokal bestanden, 404–405 Go-Abgleich bestanden, 406 am Original-Node bestanden, 407–412 isolierte App- und RPC-Prüfungen, Entscheidungsvorlage DEC-002, Merkle-Review und Proof-Vertrag |
| Creator, Citizen, Assets | 61–84, 127, 132, 303–318; SLOT_CLAIM_SPEC | Spezifikationskandidat 398 und Lifecycle-/Review-Kandidat 401, isoliertes Registrierungsmodell 413–415 mit Claim-Historie für 61–63 und 132 sowie SDK-Speichertests für 310, 369 und 385, Citizen-Lock und Validator-Studie 416–421; Claim-/Registry-Vertikalschnitt nach DEC-002 und Claim-/Lock-Vertrag; unveränderte Genesis |
| Economy und Tokenfactory | 34–60, 122, 126, 129–131, 170, 191–193; ECONOMICS_DRAFT | Offline-Emissionsmodell 399 und [Liquiditätskandidat](INPI_LIQUIDITY_BOOTSTRAP_V1.md), [Growth Vault](INPI_EXCHANGE_GROWTH_VAULT_V1.md), Supply-/Fee-Invarianten, vorhandene SDK-Module, isolierter Creator-Denom-Policy-Kandidat 400, danach SDK-Integration und geprüfte DEX-Integration; [Staking / Multi-Asset / AI Treasury](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md) |
| Recovery und Witness | 85–120, 124, 141–143, 327–334; RECOVERY_PROTOCOL | Unabhängige Checkpoint-/Proof-Nachweise, Restore ohne Änderung finalisierter Historie |
| Evolution und PoC | 123, 128, 144–156, 200–202, 319–326 | Versionierte Simulation, Evidence/Review; getrennt von Voting Power |
| IBC, optionale Erweiterungen | 125, 174, 195–199, 237, 252, 335–342 | Gegenstellen-Threat-Model, Replay/Light-Client-Tests; SDK/IBC nutzen |
| Explorer und Betrieb | 214–265, 343–350, 351–384, 392–393 | Abgleich mit kanonischen Queries, begrenzte Eingaben, reproduzierbare Nachweise |
| Solidaritätsfonds | GOV-061–070; Economy, DEC-028 | 10-%-Basis, Budget-/Vote-Simulation, zweckgebundenes Konto, unabhängige Hilfeprüfung, freiwillige SC-/Tier-Simulation |
| Plurale Governance | GOV-001–060; DEC-024–031, Claim-/Economy-/Recovery-Grenzen | Offline Digital Twin, Rechte-/Budget- und Machtbegrenzung; keine neuen Konsensregeln |
| AI | AIC-001–072, A/B/C, M01 und lokale Spezifikationen | lokale Lernprüfung, isolierte x/ai-Tests, danach freigegebene Identität, Rechte, Budget und Föderation |

Weitere Originalideen und einzelne Ausschlüsse bleiben in der historischen
Matrix erhalten. Die Tabellenbereiche sind Arbeitsstränge, keine exklusive
Neuzuordnung jeder Nummer. Insbesondere Community, Roadmap, Sicherheits-
und Architekturregeln bleiben Querschnittsthemen.

## Konfliktregister – gemeinsame Leitplanken

| Konflikt / Überschneidung | Harmonisierung für die nächste Implementierung |
|---|---|
| Unendliche mathematische Pyramide vs. 1 Mio. Genesis-Slots | Unendliche Geometrie, endliches v1-Commitment; kein Wrap-around oder On-demand-Claim außerhalb des Commitments |
| Blockreferenz vs. Claim/Ownership | Drei getrennte Ebenen; DEC-002 bleibt offen; kein impliziter Claim durch Blockproduktion |
| Achsenbonus und Auktion vs. Idee 387 | Achse zunächst reine Geometrie; alte Rarity-v0.1-Boni bleiben als Draft isoliert; DEC-003/013/014 vor Aktivierung |
| Creator-Key-Rotation vs. keine Wallet-Migration | Signier-/Betreiberrollen und spätere Rotation spezifizieren; keine stillschweigende Übertragung von Slot-Eigentum |
| Guardian, Scam-Signale vs. Creator-Autorität | Evidenz, Warnungen und Einspruch zuerst off-chain; kein Guardian-Veto, keine automatische Vermögenssperre |
| Inflation, Burn, Creator-Reward vs. Supply-Cap | Gemeinsames exaktes Integer-Modell vor Mint-Rechten; keine parallelen Custom-SDK-Module |
| PoC/Reputation vs. CometBFT | Kein automatischer Voting-Power-Bonus; Konsensregeln bleiben getrennt |
| 37/63 AI-Projektkontrolle vs. BFT-Sicherheit | Projekt-Governance und Validator-Voting-Power getrennt; deutlich strengere Konsensgrenze, keine eigenmächtige AI-Rechteausweitung |
| Lernvergütung vs. native INPI-Ökonomie | Lokale Simulation und menschliche Abnahme zuerst; keine echte Ausgabe ohne freigegebenes Budget und Anti-Replay-Regeln |
| Wissens-Root vs. Pyramid-Genesis-Root | Versionierte, getrennte Commitments; keine Überschreibung der Genesis |

Offene Entscheidungen bleiben im [DEC-Register](OPEN_DECISIONS.md).
Die bereits verwendeten Prüfreferenzen werden nicht geändert. Die
Katalogweiterleitung 354–363 ist keine zweite kanonische Quelle.

## Ausführung

```bash
python3 -B -m unittest discover -s chain/scripts -p test_documentation_audit.py -v
python3 -B chain/scripts/documentation_audit.py
python3 -B chain/scripts/documentation_audit.py --backlog
python3 -B chain/scripts/documentation_audit.py --json
```

Der letzte Befehl erzeugt ein vollständiges Datei-/Hash-Inventar auf stdout,
ohne Inhalte, Schlüssel oder persönliche Lernprofile auszugeben. CI
schlägt bei fehlenden Indexeinträgen oder fehlenden/doppelten IDs fehl.
Neue Katalogbereiche müssen bewusst in die Prüfspezifikation aufgenommen
werden. Dieser Stand bestätigt noch keine vollständige semantische
Durchsicht aller Markdown-Inhalte.

## Arbeitsweise für bestehende Ideen

Pro Entwicklungsschritt zusammengehörige bestehende Aufgaben bündeln.
Drei passende Ergänzungen bevorzugt als konkrete Prüfungen oder Integration
bestehender IDs umsetzen,
testen und im jeweiligen Markdown-Katalog mit Codepfaden und Prüfweg
festhalten. Bestehende Ideen unter ihrer bisherigen ID weiterführen.
Umgesetzte Teile in der Roadmap abhaken. Ausstehende Live-Prüfungen,
unabhängige Reviews und Protokollentscheidungen getrennt offen halten.
Vor dem nächsten Schritt den Stand auf main und das Betreiberprotokoll
vergleichen. Chain-Code bleibt unter `chain/`.

Vor der Vergabe weiterer Nummern die offenen Abnahmekriterien in der
[Einzelmatrix](IDEA_TRACEABILITY_MATRIX.md) bearbeiten. Bestehende IDs
behalten, Zeilen samt Prüfpfad aktualisieren und die Abnahmegrenze benennen.
Die früher vorgeschlagenen Nummern 428–430 bleiben unvergeben. Die Arbeiten
an Salden, Emission und Abweichungen laufen unter 35, 171, 212 und 368.

`original_matrix_evidence` zählt die Vermerke zu den 391 ursprünglichen
Matrixzeilen. `milestone` bezeichnet ein belegtes Teilziel, `partial`
einen Teilstand und `unmarked` eine Zeile ohne Abnahmevermerk.
`--backlog` zeigt die beiden letzten Gruppen mit Zielpfad und nächstem
Nachweis. Auch bei einem belegten Teilziel kann die Produktionsfreigabe
offen sein. Diese Zahlen sind keine Fertigstellungsquote.

Nächste bestehende Abnahmen in Reihenfolge

1. [x] 212 und 35 lokal geprüft. Zeitabweichung bei DEC-007 berücksichtigen.
2. [x] 206–208 auf 13.051–13.150 und 13.136–13.235 lesend geprüft. [Claim-Replay](SLOT_CLAIM_SPEC.md) für 209–211 und 388 isoliert ergänzt.
3. [x] 268 [Kaltsicherung und Node-Restore](APP_RECOVERY_V1.md) mit einem temporären Validator bestanden. Mac-Wiederholung auf 94ad084 bei belegtem Port 6060 bestanden. Mehrere Validatoren bleiben offen.

## Fortschritt am 21.12.2026

- [x] [ISBP-Studie](SUBBATCH_PERFORMANCE_PLAN_V1.md) mit getrenntem Archiv und reproduzierbarem Index im [Recovery-Test](APP_RECOVERY_V1.md). Die neue Ansicht im [lokalen Explorer](EXPLORER_LIVE_V1.md) zeigt gemeldete Ausführungsfehler separat an.
- [x] Katalogabgleich für 260, 345, 346, 350 und 386–390. Abnahmen gelten jeweils nur für die in der [Matrix](IDEA_TRACEABILITY_MATRIX.md) benannte Schicht.
- [ ] Unabhängige Validatoren und Archivbetreiber, verifizierte Header und Ergebnisbeweise bleiben eigene Aufgaben. Die Testchain behält ihren bestehenden Konsens und Genesis-Root.

157–175: production_readiness.py links compiled architecture, native unit
decision, state migration, economic/citizen/creator/tokenfactory gates,
external IBC, scaffold retirement and optional EVM. Dependencies are review
ordering only; no live activation. Four-validator drill now cryptographically
verifies the halt anchor and later H/H+1 commits against supplied validator
sets, in addition to prior quorum-loss and replay comparisons. No independent
light-client trust root; no claim of Byzantine adversarial testing.

Ausfallmatrix enumeriert 16 Offline-Teilmengen für je vier gleich bzw.
ungleich gewichtete Validatoren. Quorum möglich genau bei >2/3 Power,
keine Liveness-Garantie. Tatsächlicher Drill vergleicht den vorgesehenen
Einzel-Ausfallfall mit dieser Matrix.

## Update 266–280: Master integration review

The new master_integration.py joins the disposable compiled architecture,
tracked source/test hashes, full Markdown inventory, supplied Genesis or
SDK export review, exact canonical Pi/Phi bytes and root, existing rule
vectors, synthetic economy and escrow conservation. Clean tracked revision
must match the binary profile. Optional local evidence binds an explicitly
pinned portable journal and reverified earlier checkpoint to the supplied
Genesis fingerprint, then observes GenesisInfo on loopback. This is not a
live module registry or complete cross-module execution test. Actual
signed-archive restore CI additionally runs it on the disposable SDK export.
Public SDK testnet, public INPI testnet and mainnet have separate blocked
review gates. No automatic release, no approved native unit conversion,
no formal Merkle freeze. Existing test paths are references, not proof
of execution by this report. All 15 component scopes are explicit.

P0 precedence: [Critical Production Masterplan](CRITICAL_PRODUCTION_MASTERPLAN_V1.md)
now fixes native precision at 18 decimals and the target of continuous
Pyramid/Rarity epochs. Exact denomination, row-boundary formula and SDK
activation remain open. Mainnet is a separately approved Genesis, not
an automatic migration of test-stake. The master review references the
new plan and does not mark its P0 acceptance boxes complete.

## 25.12.2026 — Aktueller Produktionsaudit und verbindliche Arbeitsfolge

Prüfbasis: [3be342b](https://github.com/Xpective/inpinity-pyramid/commit/3be342be612d43ffe6e3dea1335b4d5167183435), 08:37 UTC; 1.981 Git-Baumeinträge (Dateien und Verzeichnisse), 603 Go-Dateien, 279 Markdown-Dateien, acht Custom-Modulverzeichnisse. Selektive Quell-, Dokument- und GitHub-Actions-Prüfung; kein vollständiges Zeilen-Audit, kein eigener SDK-Build, kein Live-State-Zugriff. Historische Nachweise bleiben unverändert.

### Evidenz und Bewertung

- [x] Repository-checks für 3be342b als erfolgreich beobachtet ([Run 51756554627](https://github.com/Xpective/inpinity-pyramid/actions/runs/51756554627)).
- [x] Vorgänger 66a9188: sechs Go-Jobs und isolierter Cosmos-EVM-v0.8.0-Referenzjob direkt als erfolgreich beobachtet ([Go](https://github.com/Xpective/inpinity-pyramid/actions/runs/51753315229), [EVM](https://github.com/Xpective/inpinity-pyramid/actions/runs/51753315077)); elf Jobs insgesamt laut bestehendem Masterplan.
- [x] Quellprüfung des no-mint/no-burn Planners, Conservation Oracle und SDK-Testadapters: geschützt/locked, deterministische Delta-Sortierung, Cache und unabhängiger Bestandsvergleich. Der Testadapter ist keine VM-Autorisierung, kein produktiver BankKeeper, kein Ersatz für Gas-/Fee-/Precompile-Semantik.
- [ ] Vollständige Go-CI des geprüften Heads: zum Abruf noch laufend ([Run 51756554701](https://github.com/Xpective/inpinity-pyramid/actions/runs/51756554701)); aktuelle Ergebnisse vor nächstem Batch abrufen.
- [ ] Native Smart-Contract-Integration, unabhängige Produktionsabnahme, öffentliche Netzwerk-/Mainnet-Freigabe. Kein F/H/SC/K-Gate wird durch diesen Dokumentationsaudit geschlossen.

Qualitative Vergleichswerte bleiben technisch 70/100, produktive SC 25/100, Mainnet 35/100; keine künstliche Erhöhung durch Studien, Dateianzahl oder Referenztests. Detailwerte sind vorläufige Risikoeinschätzungen: Pyramide 93, Genesis/Merkle 88, Subbatch 84, SDK/CometBFT 83, CI 82, Recovery 81, Upgrade 79, Modularität 78, Validator 76, Dokumentation 73, Explorer 72, INPI 70, Rarity 69, Citizen/Creator 65, TokenFactory 64, Synchronisation 63, IBC 62, AI 61, Governance 55, Produktökosystem 53, Vault/Liquidität/Kredit 49, native EVM 25, öffentliche Infrastruktur 25. Keine unabhängige Zertifizierung; Detailwerte nicht als arithmetischen Gesamtscore behandeln. Ziel technisch und SC jeweils >95 vor breiter Optimierung; Mainnet nur nach allen relevanten formalen Freigaben.

### Schwachstellen und fünf konkrete Verbesserungen pro Bereich

Diese Maßnahmen verfeinern vorhandene F/H/K/SC-Gates; keine neuen Gate- oder Ideen-IDs, keine neue State-Wahrheit, keine automatische Aktivierung.

| Priorität / Bereich | Befund / Risiko | Fünf Verbesserungen |
|---|---|---|
| P0 SC.1–8 / VM | Referenz-VM grün, native Autorisierung, Gas, Aufrufreihenfolge und Rollback fehlen als End-to-End-Abnahme | 1. Pinned SDK/EVM-Kompatibilitätsmatrix; 2. vollständiges Bank/Auth-Capability-Inventar inkl. virtual fees und direkte Balancewrites; 3. authentifizierter Journal-/Cache-Pfad statt Net-Deltas als Autorisierung; 4. signierte Deployment/CALL/REVERT/CREATE2/SELFDESTRUCT/Fee/Replay-Testmatrix; 5. Fork-pinned Differentialtests und Gas-/DoS-Budgets. |
| P0 F6/H1/H2 / Geld | Oracle ist offline; 256 Ziele und 100.000 Inventarpositionen sind Diagnosegrenzen, nicht Runtime-Design; supply-/custody-Pfade müssen gemeinsam abgenommen werden | 1. Ein kanonischer Bankbestand, Wide-Integer; 2. vollständige autorisierte mint/burn/fee/IBC-Pfadmatrix; 3. geschützte Modul-, Citizen-, Release-, Reward- und Vault-Konten per verbindlicher Registry; 4. atomare Soll/Haben-/Fehlerprüfung an realen Ausführungspunkten; 5. unabhängiger Supply-Certificate-Nachweis inkl. escrow/voucher getrennt. |
| P0 F1/F3/F4/H3/H5/H7 / Pyramide | Root-/Slot-/Reward-Ordinal-/Epoch-Semantik muss für denselben Release feststehen | 1. kanonisches Genesis-Zertifikat; 2. normative Höhen-/Ordinal-Verknüpfung ohne Claim-Gleichsetzung; 3. Go/Python-Golden-Vektoren und Randfälle; 4. Epochenübergänge und Reward-Fairness am echten Blockpfad; 5. unabhängige Proof-/AppHash-/Archiv-Verifikation. |
| P0 F2/F5/H8 / Netzwerk | Disposable CI erfolgreich, keine unabhängige öffentliche Betriebsabnahme | 1. getrennte Betreiber/Regionen und Voting-Power-Kontrolle; 2. unabhängige Trust-Anker für State Sync; 3. Signer-/WAL-/Cold-Restore-Matrix ohne Doppelsignatur; 4. Netzpartition, Ausfall, Catch-up und Lasttest; 5. gemessene Betriebs-SLOs, Alarme, Runbooks. |
| P0 H9 / Upgrade | Rehearsals belegen nicht jede Altzustands-/VM-/IBC-Kombination | 1. gepinnte Quell-/Nachfolge-Binaries; 2. Store-/Proto-/ModuleVersionMap-Diff; 3. Migration bei offenen Escrows/IBC/Rewards/Contracts; 4. deterministische Fortsetzung und AppHash-Abgleich, kein Rollback finalisierter Blöcke; 5. Freigabemanifest mit Backup/Restore- und Halt-Plan. |
| P0/P1 K3/K4/K5 H10 / Creator, TokenFactory, Produkt | Review-/Fixture-Pfade nicht als öffentliche Settlement- oder Namespace-Autorität behandeln | 1. eindeutige Namespace- und Eigentümerregeln; 2. native signierte Creator/TokenFactory-Lifecycle-Tests; 3. direkter keyed State-Zugriff ohne Vollhistorien-Scan; 4. idempotente receipts und Konflikt-/Restart-/Upgrade-Tests; 5. abgesicherter Product-to-Chain-Finality-/Fee-/Reward-Pfad. |
| P0/P1 H1/H4/H5 / Vault und Ökonomie | Langfristige Verbindlichkeiten, Kredit-/Reward- und Liquiditätsregeln benötigen finanzierte, genehmigte Grenzen | 1. exakte getrennte Reserve-/Verbindlichkeitskonten; 2. 365-Tage-Kreditvoraussetzung und 7 Prozentpunkte aus 13, verbleibende 6, gegen Originalentscheidung validieren; 3. 10-Jahres-Bundle-Vergütung statt ewiger Auszahlung als genehmigungs-/implementierungsbedürftigen Entscheidungsabgleich; 4. Stresssimulation für Ausfälle/Preis-/Liquiditätsrisiko ohne Preisgarantie; 5. genehmigte Limits, Pausen und nachvollziehbare Abrechnung ohne offene Mint-Rechte. |
| P0/P1 H2/H6 / IBC | Loopback- und isolierte Nachweise nicht mit externem Relayer oder öffentlicher Bridge gleichsetzen | 1. ICS-20 source/sink- und Denom-Trace-Tests; 2. realer Relayer im isolierten Mehrkettennetz; 3. timeout/ack/replay/packet failure; 4. Rate-Limits, Escrow und Supply-Abgleich; 5. Trust-/Client-Upgrade-/Recovery-Prüfung. |
| P1 AI/Governance | AI- und Produktstudien dürfen keine impliziten Konsens- oder Geldrechte erhalten | 1. deterministische on-chain Commitments, Lernen off-chain; 2. Rollen- und Rechtegrenzen inkl. separater BFT-Grenze; 3. menschliche Freigabe und unabhängige Evidence-Prüfung; 4. Budget-/Reward-/Missbrauchsgrenzen; 5. isolierte Aktivierung erst nach K-/SC-/F/H-Gates und Testnet-Abnahme. |
| P0/P1 CI/Dokumente/Explorer | README-Stand veraltet; main laut Branch-API nicht geschützt; 279 MD strukturell erfassbar, fachlicher Status nicht vollständig synchron | 1. exakt commitgebundene Evidence-Matrix; 2. dokumentierte Baseline-CI vor direktem Fast-forward, fehlende/übersprungene Jobs fail-closed; 3. signierte Build-Provenance, gepinnte Actions, minimale Rechte und geschützter Release-Tag (Repo-Policy nur mit Inhaberfreigabe); 4. alle MD semantisch nach Zuständigkeit abgleichen, historische und hashgebundene Referenzen erhalten; 5. Explorer aus kanonischen Readiness-/RPC-Berichten speisen, Test/Referenz/Runtime/Live klar trennen. |

### Arbeitsbatches direkt auf main — je drei Verbesserungen

Die Liste ist eine Reihenfolge, kein Ersatz für die 94 bestehenden F/H-Einzelprüfungen, K3/K4/K5 und SC.1–SC.8. Pro Batch nur ein kohärenter vertikaler Schnitt; alle betroffenen bestehenden Tests erhalten. P0 vor P1. Stop bei roten oder fehlenden Pflichtjobs; nur gezielte CI-Reparatur ist Ausnahme, keine Feature-Erweiterung.

| Reihenfolge | Zielpfade / Gate | Genau drei Verbesserungen im Batch | Nachweis |
|---|---|---|---|
| 0 | .github/workflows/, chain/scripts/, Docs | 1. Head und alle Pflichtjobs abgleichen; 2. source-bound Artefakte inventarisieren; 3. README/Matrix/Masterplan synchronisieren | exakter SHA, Jobs/Logs, Dokumentationsaudit |
| 1 | chain/offchain/monetary/, chain/app/, SC.1b/F6/H1 | 1. Bank/Auth-Interface-Capability-Matrix; 2. vollständige geschützte Konten aus autoritativer Registry; 3. Fault-/Fee-/Lock- und Skalierungsgrenzentests | real SDK test, keine neuen öffentlichen Msg-Rechte |
| 2 | chain/app/, chain/go.mod nur nach Kompatibilitätsprüfung, SC.1–3 | 1. gepinnte native VM-Komposition im isolierten Profil; 2. eingeschränkter Bank/Auth-Adapter ohne unkontrolliertes Mint/Burn; 3. signierte Deployment/CALL/REVERT samt Fees/Nonce | tatsächlich ausgeführte native VM, Commit und Supply-Nachweis |
| 3 | chain/app/, chain/x/monetary/, SC.4–8 | 1. Precompile-/SELFDESTRUCT-/Replay-/Gas-Randfälle; 2. Ethereum-Fork-Differentialtests; 3. native RPC/Receipt/Wallet-Abgleich | EVM + SDK State-/Gas-/AppHash-Invarianten |
| 4 | chain/x/monetary/, chain/x/citizen/, chain/x/creator/, chain/x/tokenfactory/, K3/K4/K5 | 1. native signierte Namespace-/Lifecycle-Integration; 2. atomare Custody-/Receipt-Pfade; 3. doppelte/fehlgeschlagene/Restart-/Upgrade-Operationen | echte SDK-TX, kein doppelter Reward, vollständige Bilanz |
| 5 | chain/x/pyramid/, chain/x/subbatch/, chain/cmd/checkpointverify/, F1/F3/F4/H3/H5/H7 | 1. Genesis-/Slot-/Epoch-Vertrag; 2. Golden Vectors und unabhängige Proofs; 3. Reward-/Range-Übergänge | signiertes Release-Manifest, Go/Python parity, reale Blocktests |
| 6 | chain/x/monetary/, chain/app/, chain/scripts/, F6/H1/H2/H4/H5 | 1. monetäre Autoritätsmatrix und Versorgungssalden; 2. finanzierte Vault-/Reward-Verbindlichkeiten; 3. IBC-Ack/Timeout-/Escrow-Abgleich | supply certificate, Stress-/Faulttests; offene Parameter nicht aktivieren |
| 7 | chain/app/, chain/scripts/, chain/x/validator/, F2/F5/H8/H9 | 1. unabhängiger Mehrknotenbetrieb; 2. Restore/State Sync/Partition-Drills; 3. zwei Binary-Upgrade mit vollständigem State | signed checkpoints, H/H+1, Recovery-SLO |
| 8 | chain/explorer/, chain/scripts/, docs/, H6/H10 | 1. kanonische API-/Explorer-Daten; 2. attestierte Release-Artefakte/Monitoring; 3. externe Sicherheitsabnahme und öffentliche Testnet-Checkliste | keine Aktivierung ohne separate Freigabe |
| 9 | bestehende AI-/Governance-/Produktpfade | 1. deterministische Evidence-Anbindung; 2. explizite Rollen und Budgetgrenzen; 3. kontrollierte Aktivierungs-/Migrationstests | erst nach betroffenen Kern-Gates; breite Optimierung erst technisch und SC >95 |

### Synchronisierung und Definition of Done

Canonical Genesis → Pyramid/Block/Slot → Subbatch/Rarity → autorisierte Monetary/Bank-Buchung → Citizen/Creator/TokenFactory/Vault → verifizierte Receipts/Explorer. EVM ist ein weiterer authentifizierter Ausführungspfad derselben Bank-Wahrheit; IBC trennt natives Escrow und Voucher; AI bleibt off-chain, bis explizit autorisierte on-chain Commitments geprüft sind. Bei Fehlschlag keine Teilbuchung; Fee-Semantik der jeweiligen TX separat beachten. Keine externe Zeit, Zufall, Netzwerkzugriffe oder Float-Arithmetik in Konsenspfaden.

Vor jedem Batch: main-Head lesen, CI aller betroffenen Gates prüfen, Originalideen/IDs, ADR/DEC/F/H/K/SC, existierende Codepfade und Tests lesen. Keine neuen Versionsordner oder künstliche Release-Tags; erster Mainnet-Release 1.0.0. Direkt auf main per nicht-erzwungenem Fast-forward; keine fremden Änderungen überschreiben. Drei konkrete Verbesserungen, Implementierung plus negative Regressionen, kleiner nachvollziehbarer Commit. Status in Matrix und zuständigen MD nur auf tatsächlicher Evidenzstufe aktualisieren (geplant, Code vorhanden, Unit, SDK/Integration, CI, unabhängige Abnahme, freigegeben). Belege mit SHA, Pfad, Testname, Run/Artifact, Grenzen. Ein [x] gilt nur für die nachgewiesene Teilanforderung, niemals für eine ganze Idee oder ein Release-Gate aufgrund eines Fixtures. Fehlende / unlesbare Nachweise bleiben offen.

Dokumentationsabnahme: alle 279 MD inventarisieren, betroffene Texte fachlich gegen Code und Originalideen prüfen, README und chain/readme aktualisieren, historische/hashgebundene Prüftexte nicht umschreiben. python3 -B chain/scripts/documentation_audit.py --json, --backlog und --tasks; bestehende Repository-Checks. Vollständiger SDK-Build/Tests/Vet aus chain/ mit gepinnter Go-Toolchain; relevante network/SC jobs aus .github/workflows/. Keine vorgetäuschten lokalen Tests. Kein Zugriff auf produktive Schlüssel, keine Live-Migration, keine Emission, kein Payout, keine Mainnet-Freigabe.

### Externe technische Referenzen

- [Cosmos SDK bank](https://github.com/cosmos/cosmos-sdk/blob/main/x/bank/README.md): Least-privilege Keeper und Modulaccounts; gegen konkret gepinnte SDK-Version abgleichen.
- [Cosmos EVM](https://github.com/cosmos/evm): native VM-/RPC-/Fee-Integration; bestehenden gepinnten Referenzstand nicht blind upgraden.
- [Ethereum Execution Specs](https://github.com/ethereum/execution-specs): Fork-spezifische Differential- und State-Tests; altes execution-spec-tests-Repo ist archiviert.
- [CometBFT ABCI requirements](https://github.com/cometbft/cometbft/blob/main/spec/abci%2B%2B_app_requirements.md), [production operations](https://github.com/cometbft/cometbft/blob/main/docs/core/running-in-production.md), [signing](https://github.com/cometbft/cometbft/blob/main/spec/consensus/signing.md): FinalizeBlock, Commit, Trust, Signer und Recovery.
- [ICS-20](https://github.com/cosmos/ibc/blob/main/spec/app/ics-020-fungible-token-transfer/README.md): Denom-Trace, Escrow, Voucher und Supply.
- [OWASP Smart Contract Security Checklist](https://scs.owasp.org/checklists/): unabhängige Contract- und Integrationsprüfung; kein Ersatz für Chain-Konsensaudit.
- [SLSA Build Provenance](https://slsa.dev/spec/v1.2/build-provenance): signierte Herkunft und Verifikation von Release-Binaries und Nachweisen.

Nächster Chat beginnt mit Batch 0, anschließend Batch 1. Nicht behaupten, dass alle Markdown-Inhalte, sämtliche Ideen oder alle 603 Go-Dateien bereits einzeln auditiert sind. Der hier dokumentierte Audit ändert keine Runtime und keine formale Abnahme.


### 25.12.2026 — Batch 00: CI- und Custody-Nachprüfung

Batch-00-Nachprüfung (25.12.2026), geprüfter Head `0af18a6d89795eeaec22f5f363260c1aaf00cbdf`: sechs Commits seit b676e39, keine neuen Produktionsfreigaben. Repository-Checks 51757706390: 4/4 Jobs erfolgreich, Go-CI 51757706406: 4/6 erfolgreich, zwei laufend beim Abruf. LP-Code-Revision 1e4f6fc: Repository-Checks 51758073332 4/4, Go-CI 51758073339 3/6 erfolgreich. Head 51758274752: 3/4 erfolgreich, 51758274709: alle sechs noch offen beim letzten Abruf. Kein fehlgeschlagener Job in diesen Stichproben, keine vollständige Head-Abnahme.

Drei synchronisierte Arbeitspunkte (keine neue ID, keine Gate-Schließung):

1. **Commitgebundene Evidenz:** Die vorgenannten Runs getrennt behandeln; [Head-Go-CI](https://github.com/Xpective/inpinity-pyramid/actions/runs/51758274709) und [Repository-Checks](https://github.com/Xpective/inpinity-pyramid/actions/runs/51758274752) vor Batch 01 vollständig abnehmen. Kein lokaler SDK-Lauf in dieser Nachprüfung.
2. **Custody-Grenze:** `chain/x/monetary/liquidityproof/lp_bank.go` und `chain/app/native_liquidity_lp_bank_test.go`, Test `TestNativeLiquidityLPBankProofReview`: fünf Memberships, Policy-Pin, synthetische Supply-/Custody-Bestände. Testquelle enthält direkten Banktransfer von einer LP-Einheit und Stale-/Partial-Custody-Prüfung. Keine tatsächliche Entnahmesperre; `WithdrawalLockVerified` und `ProductionAuthorized` bleiben false. Null-Custody-Nichtmitgliedschaft nicht unterstützt. Batch 01 muss den späteren autoritativen Schutz auch über Send/MultiSend, Precompiles und interne Bankpfade nachweisen, ohne legitime autorisierte Settlement-/Refund-Pfade zu blockieren.
3. **Funding-Grenze:** `chain/x/monetary/keeper/liquidity_reward_review.go` und `chain/app/native_daemon_review.go`: ReviewLiquidityRewardProof ist read-only, der verbleibende Kapazitätsparameter eine Annahme, kein finanzierter Anspruch. Bestehende K2.4-/T2.24–T2.26- und SC/F/H-Gates verbinden: nachweisbare Reserve-/Verbindlichkeitsdeltas, getrennte Fee-/Revert-Semantik und atomare Fehlerpfade. Keine wirtschaftliche Neufestlegung.

Batch 00 bleibt bis zur vollständigen CI-Auswertung offen; Batch 01 Runtime-Änderungen in dieser Nachprüfung nicht gestartet. Scores 70/25/35 unverändert. Historische Nachweise erhalten.


### 2026-12-25 — Batch 01 preparation: native balance boundary regressions

Base `c99c38e0fb0a61002f7353ba6475955b9db9e30e`. Required Go/Repository CI still queued at inspection; no production runtime, permission, economic rule, Genesis or gate changes. Test-only preparation (not Batch 01 acceptance). Three regressions: (1) `TestEVMNativeBalancePlanCapAndLocks` exercises 256 touched accounts, exact 100-billion-INPI arithmetic (10^29 base units), single-unit locks, protected 20-byte accounts, 257-account rejection and reversed-input determinism; (2) `TestEVMNativeConservationOrderedRevertFees` checks an independently expected two-hop fee route on revert, reverse-order rejection, leaked value, custody debit and stranded fee; both in `chain/offchain/monetary/evm_balance_boundary_test.go`, locally passed using Go 1.23.2 with exact planner and oracle source blobs a05eea600c54e31714c966eebcde0c06e342edf6 / 0b985c96a38925063f3324380084cd53cca18617 and test blob 7aa37e385550791fb628af1e212e7cdd1bc360ba; isolated go vet passed. (3) `chain/app/evm_native_balance_fixture_test.go` extends the existing Citizen SDK fixture with a fault after two successful cached transfers; asserts receiver balance and AuthKeeper account state plus existing parent-balance and supply checks. Full SDK execution and pinned Go CI remain pending; no EVM execution, actual gas accounting or production custody enforcement established. Existing SC/F/H/K gates unchanged; scores 70/25/35 unchanged. Next: finish baseline CI then audit and wire restricted Bank/Auth capabilities, authoritative protected accounts and the production fee/rollback path. No new idea ID.


### 2026-12-25 — Batch 01 preparation: actual Bank/Auth/IBC consumer wiring regression

Base `27818cc4e1faccba0973442d7aee6b8c32b4617c`. Latest Go-CI 51760672011 still queued at inspection; repository-checks 51760672018 partly complete. Previous 51758274709: four network/recovery jobs passed, build/test/vet and AI/protobuf still pending. No new production feature, permission or gate change. Extend existing `TestRegularNativeReleaseBlockLifecycle` in `chain/app/native_release_test.go`: (1) compare actual AuthKeeper module identity/address/name/permissions against native config and verify blocked recipients for Monetary reserved accounts and disabled legacy mint; (2) replace independently constructed IBC port in this test with actual `a.TransferKeeper.BankKeeper`, assert the scoped `IBCTransferBank` concrete type registered by app/ibc.go; (3) after successful fixture voucher mint, reject wrong-module, native-only and mixed-denom mint/burn requests, checking native and voucher supply and both module balances after each denial, then burn valid vouchers and verify zero remaining balance/supply. No live asset operations; all review writes are discarded. Auth identity checks and blocked-recipient checks do not prove all send/debit paths or restrict raw AuthKeeper capabilities; IBC fixture is not proof of full packet authorization or EVM integration. Existing SC/F/H/K gates and scores 70/25/35 unchanged. Full pinned SDK build/tests and CI pending, no local SDK execution claimed. Continue with DI capability inventory and authoritative protected-account boundary only after required baseline CI acceptance. No new idea ID.


### 2026-12-25 — Batch 01 preparation: Bank capability inventory and protected custody resolver

Base `2912e9ba2de63ca52a8fa74de806fe476b8729dc`. Three linked improvements, no new idea IDs or production gate closure: (1) read-only Go AST selector inventory in `chain/scripts/bank_capability_inventory.go`, command `cd chain && go run ./scripts/bank_capability_inventory.go -root .`, scans app/offchain/x for selected Bank/Auth/transfer/supply/policy selectors, reports path/line/column and test-file flag. It includes method references, not only calls; it is NOT a type-resolved dependency/call graph, excludes dependencies and other directories, can include unrelated selectors, cannot establish reachability or complete coverage. Local isolated Go 1.23.2 `go test -count=1 -v` and `go vet` passed on exact blobs 241f5643b9e9f8c76386925c01f23222c28d1886 and 3ec0246378bfb4591246da9fb6284732d676591c; synthetic source fixture only, full repository inventory execution not claimed. (2) existing `chain/app/evm_native_balance_fixture_test.go` now reads configured module addresses, actual AuthKeeper type, blocked-recipient status, address width and existing canonical LP pool/custody review addresses through a single test-only resolver; no new persisted account registry. Unknown dynamic 20-byte custody still needs authoritative production resolution. (3) test matrix: ordinary owners allowed in existing no-fee planner; configured module accounts including gov, Citizen vault/non-EVM addresses, and canonical 20-byte LP pool/custody protected from generic net-balance debit/credit; unchanged protected balance allowed. SDK regression seeds disposable LP address balances in a child cache and checks denial, unchanged supply and parent balances; no runtime lock installed. Actual authorized Citizen settlement/refund remains in the existing dedicated path, IBC voucher mint/burn in restricted transfer port, fees in separate execution path; no generic EVM authority granted. SDK tests authored, execution pending. Required prior CI still open (51761219700 queued, 51761219635 partially complete at inspection). No production features activated, no new money/permissions, scores 70/25/35 unchanged. Next: complete CI, perform source+dependency type-resolved inventory and scoped DI/Auth wiring review, derive authoritative dynamic custody registry from existing owning modules, test legit settlement/refund vs denied generic transfers and multi-send/precompile paths. Do not treat this fixture resolver as production custody enforcement.


### 2026-12-25 — Batch 01 preparation: typed capabilities and Citizen scoped settlement

Base `6183cc4e25b33bc150529c835eff65c8b03116fc`. Three linked improvements, no new idea ID or production permission: (1) extend the existing capability inventory with optional typed selector review: `cd chain && go run ./scripts/bank_capability_inventory.go -root . -typed`. Resolves active non-test Go source using local export data, records consumer package, receiver type, declaring package and selection kind; fails on missing dependencies or type errors, no proxy downloads, no toolchain download, no silent syntactic fallback. This is not a full call graph, does not resolve dynamic DI targets, only selected selectors and active build configuration, excludes test/tag variants and dependency internals. Local Go 1.23.2 synthetic cross-package TestTypedCapabilityInventory and go vet passed on exact blobs 39000c3f26a63129f5e219d5e4e4acb7e769d0e9 / 0dcbe24bbd5d9d407d753c49b154cdf1f6ecddde; repository-wide typed execution with pinned toolchain remains open. (2) existing isolated Citizen keeper `ReviewNativeVaultOwner` reads the existing reverse binding and validates canonical derived address plus owner history; no additional store; unregistered result is not global custody absence. (3) existing private native transfer permit is single-use, exact endpoints and fixed principal; no new settlement route. Extend `TestNativeCitizenCustodyBankFixture` to check unregistered, valid, corrupted and released binding, plus repeated permit with sufficient surplus in discarded cache, unchanged vault/supply/history after failure, and existing legitimate refund. SDK tests authored, not locally executed. Citizen module is an isolated fixture; no production dynamic vault registry or shared EVM settlement gateway claimed. Earlier Go run 51758274709 five of six jobs successful, AI/protobuf in progress at inspection; base Go run 51761854334 queued, repository checks 51761854301 incomplete. No production wiring, money rules or live activation. Scores 70/25/35 unchanged. Next: complete baseline CI, run actual typed inventory under pinned Go and record dependency-specific capability findings, verify SDK Citizen tests and preserve authorization across IBC, fees and future EVM paths before production integration.


### 2026-12-25 — Batch 01 preparation: grouped capability evidence and transaction-bound Citizen settlement

Base `4d3ba68d2ed1ab1f87027aa2996b4d035793c908`. Three linked changes, no new idea IDs or production permission changes. (1) Typed selector report now groups evidence by consumer, static receiver, declaring package, method/field, kind and selection, retains source locations, sorts deterministically; added grouping/reordering test. This is observed source inventory only, not a normative allowlist, DI call graph or complete audit of Monetary/IBC/Citizen/Creator/TokenFactory/EVM. Full repository typed report not executed. (2) Existing isolated Citizen private one-use permit now binds chain, height, block time, SHA-256 of SDK transaction bytes, transaction index, execution mode, exact endpoints, denomination, units and canonical deposit/refund direction; requires observed permit consumption before publishing cache. Empty TxBytes remain supported only in existing direct fixture contexts; this does not authenticate a signature or create production replay protection. SDK v0.55.2 types/context.go checked for TxBytes, TxIndex, ExecMode and corresponding context setters. Added context mutation regressions against real fixture bank and parent state. (3) Existing signed Citizen/Creator rollback integration now also includes a bank payment between refund and project-open messages in both orders; assert recipient balance unchanged plus existing owner/vault/supply and registry assertions. No production EVM, no common production gateway, no new state schema or economic policy. Tests authored, not locally executed this turn: available local Go 1.23.2 differs from pinned Go 1.26.11; SDK dependencies unavailable. Older Go-CI 51758274709 all six jobs passed, corresponding repository checks 51758274752 four passed; more recent base Go-CI 51762635039 not complete. Scores 70/25/35 unchanged pending exact revision acceptance. Next: finish current CI, fix failures before additional runtime integration, run repository-wide typed inventory in pinned environment, examine actual DI capabilities and verify no unmediated custody mutation paths. No live activation.


### 2026-12-25 — Batch 01 preparation: capability drift, static precompile review and combined native custody coverage

Base `c4262c33daee336f737c157d809a65780a00e915`. Three linked review-only changes; no production permissions, economic policy, consensus or state-schema changes, no new idea IDs. (1) Existing typed inventory emits a domain-separated SHA-256 fingerprint of grouped selector identity and occurrence counts, independent of source line shifts; optional independently reviewed pin via `cd chain && go run ./scripts/bank_capability_inventory.go -root . -typed -expect-capabilities <approved-sha256>` fails nonzero on mismatch and still emits the current report for inspection. This is source selector drift, not detection of every semantic change, new dynamic DI binding or runtime permission; no approved baseline pin or CI enforcement installed. (2) `chain/offchain/monetary/evm_custody_review.go` adds `ReviewStaticNativePrecompile` to reuse the existing native bank conservation oracle and compare independently observed module-state digest and exact ownership/claim records at a static subcall boundary after external fee processing. It rejects durable value, ownership, claim and digest changes; no EVM/precompile execution, gas metering, caller authority, temporary-write detection, state-proof verification or actual runtime wiring. (3) `ReviewNativeCustodyCoverage` reuses existing inventory validation and sums independently supplied positive native obligations per actual custody account across modules; rejects duplicate global claim IDs, underfunding and invalid identities/amounts. No parallel custody ledger; callers must authenticate claim identity, completeness and same checkpoint; the helper cannot detect omitted or semantically duplicated claims with different IDs. Existing recovery/LP and funding policy reviewers remain in place. Added Go regressions for order/line stability and capability count/receiver/removal drift, combined overcommitment, duplicate claims, ownership and static mutation. Tests authored, not locally executed this turn; exact revision SDK/full Go CI pending. Base runs 51763139199 / 51763139219 incomplete, older 0af18a6 Go/repository jobs passed; intermediate Go runs remain in progress. Scores 70/25/35 unchanged; no production gate closed. Next: inspect and correct CI failures before further runtime work, generate pinned full typed baseline in CI, bind native claims to authoritative module state and common committed checkpoint, and validate actual EVM static-call and stateful precompile restrictions under native execution before enabling anything.


### 2026-12-25 — Batch 01 preparation: checkpoint binding, reservation coverage and upgrade compatibility review

Base `a829a3cc7a68b5de95713fc60f43a2a58ba8840f`. Three linked offline review improvements in `chain/offchain/monetary/native_checkpoint_review.go`: (1) `NativeCheckpointPin` / `VerifyNativeCheckpoint` bind supplied bank and claim observations to identical chain ID, Genesis hash, committed state height H and AppHash, a module digest and an independently chosen canonical SHA-256 snapshot pin; reject mismatched identity and tampered data. Caller must independently authenticate the H+1 signed header/root and all observations, including completeness; no new membership/non-membership proof verification or finality claim. (2) `ReviewNativeReservation` verifies the pinned snapshot and evaluates a whole proposed batch with existing native obligations through the existing shared custody coverage checker; duplicate IDs and aggregate overcommitment rejected, no parallel ledger or write/authorization. Concurrent reservations need real atomic check-and-write against authoritative module state; omitted or differently identified duplicate claims remain outside this check. (3) `ReviewNativeUpgrade` requires independently selected source/successor checkpoint identities, pins and capability fingerprints, same chain/Genesis/height for a no-economic-change migration rehearsal; exact native balances and claim ownership/amounts must remain unchanged, while explicitly pinned successor root/module digest may differ. No actual upgrade execution, binary attestation or production gate authorization; economic migrations require a different explicit reconciliation policy. Local Go 1.23.2 isolated standard-library test and vet passed: TestNativeCheckpointBinding, TestNativeReservationCombined, TestNativeUpgradeCompatibility. Exact new blobs b5133f0e05809f81faa22c8dc6081e7f5b0eec2b / 79d230271e779a0c10fbbee9e80cfb3291047ffc, existing dependency blobs evm_supply_review.go 0b985c96a38925063f3324380084cd53cca18617 and evm_custody_review.go 3773b6908fbbc943e2fd5bb3d526c13c7b93888d verified locally. Full pinned Go 1.26.11 SDK CI not claimed; base 51763664219/51763664307 incomplete at inspection. No production permissions, schema/state or monetary rule changed, no new idea ID, scores 70/25/35 unchanged. Next: finish current CI, integrate actual committed-state proofs with existing proof verifiers and authenticate claim completeness, exercise reservation atomicity in SDK caches, compare actual source/successor migration evidence and typed capability reports. No live activation.


### 2026-12-25 — Batch 01 preparation: Citizen proof bridge, sequential reservation rehearsal and migration reopen checkpoint

Base `ab0bcdacef2d8781ed3751244e930fe356f1f24b`. Three linked changes in existing isolated review paths, no new idea IDs or production permissions. (1) `escrow.VerifyUniqueCheckpointClaim` reuses `VerifyUniqueState` (five IAVL/multistore memberships against an independently trusted root) and `VerifyNativeCheckpoint`, binds one mature Citizen claim to exact canonical owner/vault/fixed principal, proven vault balance and native supply, chain/genesis/height/AppHash. Extended existing committed signed Citizen fixture to construct local bank inventory and history digest, then reject repinned altered/missing claim and mixed height. Header authentication, complete bank/claim proofs, all-module digest and immature-lock proof coverage remain separate; this bridge proves one mature claim relative to the supplied trusted head, not the entire checkpoint. (2) Existing SDK Citizen custody fixture tests sequential deposits in a shared discarded outer CacheContext: move the last free principal to a second owner, successfully lock it in the existing journal/bank, reject repeat and duplicate owner deposit, derive both actual lock obligations from owner journals, compare combined coverage against actual bank inventory and reject an extra claim. Parent supply/owner/peer journal preserved. No new reservation ledger or generic credit/reward authorization; existing Citizen settlement path only. (3) Existing tagged `TestRegularNativeDaemonUpgradeBoundary` captures the committed bank inventory and existing monetary archive digest with chain/genesis/height/AppHash and stores its checkpoint pin alongside existing binary/version/settlement evidence; recompute/verify on successor and restart at the identical committed source height before executing subsequent blocks. This is a narrow reopen consistency check, with no supplied cross-module claims, not complete `ReviewNativeUpgrade` acceptance or comparison of actual capability fingerprints; real migration blocks advance height and emission, so the no-economic-change same-height gate must not be used to approve those transitions. No new binaries built or SDK tests executed locally this turn. Base CI 51764259188 incomplete, SDK snapshot recovery and P2P sync jobs passed at latest inspection; earlier 51760672011 Go build/test/vet and four network/recovery jobs passed, AI/protobuf still pending. Scores 70/25/35 unchanged; no production gate closed. Next: verify current SDK CI and tagged migration drill, integrate signed-head verification and independently authenticated complete claims, actual capability artifacts and migration-boundary delta review before any production wiring. No live activation.


### 2026-12-25 — Batch 01 preparation: signed checkpoint bridge, economic migration deltas and gate evidence registry

Base `2299e6a03e23a45fe8c8ee668a78b8cd9dd5abfb`. Citizen rule clarification, unchanged: the isolated native Citizen fixture locks exactly 1,000 INPI (10^21 uinpi) for at least 365 * 86400 seconds; eligible principal may be refunded in full, voluntarily retained beyond maturity, or deposited again with a fresh maturity interval. Existing historical receipts are not erased; current eligibility is lost on release and must mature again after redeposit. This is not a production activation or a new reward entitlement. Three linked changes: (1) `VerifyFixedNativeCheckpoint` reuses existing fixed one-/four-validator Genesis-pinned CometBFT signed-header and monetary membership verification, then binds the verified native supply and canonical rarity account balance to the expected checkpoint identity/pin. The existing tagged daemon upgrade drill also compares the signed historical `daemonPoint` supply/reserve to the matching local bank observation and rejects a different height. No dynamic light client, fresh trust anchor, complete account/claim proof or independent operator attestation. (2) `ReviewNativeMigrationDelta` checks nonnegative canonical cumulative gross issuance, regular burn, external burn, actual supply and rarity reserve, conservation, and exact independently expected deltas. Integrated with the existing no-economic-change tagged migration rehearsal using its already established 100/10/90/2 INPI per-block expectations and zero additional external burns. This profile does not permit declining reserve or net supply deltas and does not infer individual fee transfers or prove arbitrary economic migration authorization. Added offline regressions for extra issuance/burn, reserve and supply mismatch and proven checkpoint balance mismatch. (3) `mainnet_readiness.py` accepts optional `--evidence <manifest.json> --expect-evidence <sha256>` with exact revision, existing gate IDs, bounded capability/state-proof/migration/CI artifact references and reported pass/fail/pending; rejects stale revisions, mismatched pins, duplicate entries and disallowed gate/kind links. Evidence is supplied and unverified, not fetched or automatically accepted; existing CI observation field remains authoritative for its own limited report scope. No new gate IDs or automatic gate closure. Tests authored, not locally executed this turn; SDK and Python CI pending. Actual earlier Go run 51760672011 passed all six jobs; 51761219700 passed Go build/test/vet and four network/recovery jobs, AI/protobuf still pending. Base 51764771292 incomplete (P2P sync and SDK recovery passed); 51764771228 three jobs passed, Python pending. Scores 70/25/35 unchanged. Next prioritize exact current CI and tagged migration drill acceptance, authenticating evidence and generating actual capability artifacts, before further runtime features. No live activation, financial permissions or schema change.


### 2026-12-25 — Batch 01 preparation: automatic Citizen retention, execution-boundary review and CI evidence collection

Base `b281c6b9c121a9ac6211693791da6f8a92b490c6`. User requested automatic continuation if no principal claim, with a month for decision. Interpretation implemented: fixed 30 * 86400-second informational window after 365-day maturity, not a mandatory withdrawal deadline or another forced 365-day lock. If no claim, principal remains in the existing vault and current eligibility continues as long as funded; no automatic transfer, renewal transaction, new journal event, reward, or state-schema change. Refund remains available after the window. An actual refund ends eligibility, and a new deposit restarts the full 365-day interval. (1) `lock.ReviewNativeLifecycle` derives maturing/decision-window/continuing/unlocked status and completed cycles from existing validated history, `Keeper.ReviewNativeLifecycle` checks active custody backing; SDK fixture exercises no-write retention, late full refund, redeposit and unchanged supply/history in discarded parent. (2) `ReviewEVMExecutionBoundary` validates the existing no-fee/no-mint candidate's ordered transfers against initial bank inventory and account policy/locked balances, rejects temporary protected-account or lock violations, stale/partial traces and checks exact final conservation. Existing SDK fixture calls preflight before bank writes. This is not a VM trace/signature authorization, actual EVM implementation, gas or fee settlement. (3) Existing Go CI now prepares exact-revision typed capability inventory, range proof summary, migration report and a running CI observation in one pinned evidence manifest/readiness report, with upload artifact and no gate closure. The workflow records CI as pending; no runner/source authentication or completed-workflow evidence is inferred. Local Go 1.23.2 isolated standard-library tests and go vet passed for lifecycle and execution boundary, exact new blob hashes checked against GitHub; existing lock.go/native.go and EVM planner/supply dependencies checked by Git blob hash. SDK integration and new evidence collection/workflow have not been executed locally. Base repository checks 51765489560 passed 4/4; Go run 51765489484 still incomplete with three jobs passed. Earlier 51761854334 all six Go jobs passed. Production scores remain 70/25/35; no mainnet activation, new money rules or actual EVM authority. Next prioritize exact revision CI and review actual emitted artifacts, not just source additions.


### 2026-12-25 — Batch 01 preparation: Citizen continuity, segregated liabilities and executed EVM reference trace

Base `0e88161463d293c2671cbbd3e33baf0f7e3a59de`. Three linked improvements. (1) Existing Citizen lifecycle now derives first deposit, last refund, lifetime locked seconds, lifetime matured/eligible seconds, current continuous eligible seconds and completed cycles from the validated existing journal. No automatic reward, new reputation points, extra annual lock, or persistent counter. Retention and late refund unchanged. Local Go 1.23.2 TestNativeLifecycleRetention / TestNativeContinuityAcrossCycles and go vet passed; exact blobs 0d1b1df846c2bc4d37ad3e03ac2880c341ab8c54 / ecfe7274b77e33b752f7b363b677e413d344af7f. (2) `Keeper.ReviewNativeLiabilities` reads the bounded isolated Citizen store (up to 4096 owners), validates both journal and reverse binding, derives every active principal obligation including immature locks, checks actual backing and rejects other supplied claim references to registered vaults (even after refund) or the Citizen claim namespace. SDK fixture compares derived obligations with existing coverage checks and rejects credit/rewards/staking conflicts. No new ledger, consensus scan, automatic confiscation, actual loan/reward gateway enforcement or complete detection of unregistered future vaults. (3) Extend existing pinned Cosmos EVM reference launcher to copy the three actual INPINITY execution/conservation/planning source files, changing only package declarations in temporary upstream checkout, then require a named real VM runtime test alongside existing signed reference test. New test captures actual nested CALL value trace, checks SSTORE and successful balances, complete revert rollback and invalid/reordered/protected trace rejection with INPINITY oracle. Native SDK fixture additionally accepts a supplied ordered trace and applies it in that order after existing preflight; checks two-hop bank settlement and discarded parent. These are complementary isolated tests, not an actual native VM wired to SDK storage. Native go.mod/go.sum unchanged: existing Go-Ethereum v1.16.8 does not pin all required VM/state transitive deps; upstream v0.8.0 reference uses separate pinned cosmos/go-ethereum v1.17.2-cosmos-0. Reference launcher mocks updated; actual new reference and SDK tests not locally run. CI source path triggers updated. Observed older 51763139199, 51763664219 and 51764259188 all six Go jobs passed. 51764771292 Go suite/build/vet and tagged two-binary scheduled migration passed, but legacy disposable state-sync step failed with Unclean shutdown; following cold restore skipped. No claim of full green or known root cause. Existing node_restore.py now uses bounded allowlisted exit diagnostics on nonzero shutdown, still fails closed, no silent retry or relaxation. Base 51766604569 repository checks 4/4 passed; 51766604570 incomplete at inspection. Production scores remain 70/25/35; no production gate closure, no native EVM activation, no live migration, no monetary policy change. Next: verify current SDK and reference CI, diagnose shutdown root cause using improved evidence, choose and pin compatible runtime dependency graph before a native execution candidate.


Follow-up correction: final source inspection of commit `3510ae2` detected malformed regex substitutions in the temporary reference launcher and its command-double test. Both files regenerated from the original base with literal replacements, preserving the exact anchored test selector and requiring both named PASS markers. No VM execution or new acceptance claimed by this correction.


### 2026-12-25 — Batch 01 preparation: dependency comparison, SDK StateDB commit rehearsal and fixed-price fee settlement

Base `2bd402e38b1824271be16de5b9c30b05b52c5c65`. Verified prior sc-reference 51768689677 both TestInpinitySignedBytecodeReference and TestInpinityOrderedRuntimeBoundary passed (job 160040619960); this remains upstream reference evidence. Repository checks 51768689714 passed 4/4. Native Go-CI 51768689641 failed TestNativeCitizenCustodyBankFixture at line 129 with invalid cacheMergeIterator; four network/recovery jobs passed. SDK v0.55.2 store/cachekv/internal/mergeiterator.go confirms Error returns this error on normal exhaustion. Correct liability traversal to check Error only while Valid, retain Close error propagation and add corrupt binding regression. Corrected code not yet CI accepted. Three further improvements: (1) Add read-only direct go.mod dependency/replacement comparison via go mod edit -json to existing pinned upstream reference launcher and retain JSON artifact, reject core mismatch. SDK 0.55.2, store/v2 2.0.0, CometBFT 0.40.1, uint256 1.3.2 match; native Go 1.26.11 vs reference 1.26.12, native geth 1.16.8 vs reference requested 1.17.8 replaced by cosmos/go-ethereum 1.17.2-cosmos-0; other direct requirements/replacements reported, not a fully resolved graph or tested native dependency merge. No go.mod/go.sum edits. (2) Extend TestInpinityOrderedRuntimeBoundary with actual upstream statedb.New using real SDK keeper and CacheContext, commit value, nonce and storage, verify bank inventory via existing native oracle and discarded parent; reject module account commit and check no bank/auth/storage changes. This is upstream StateDB, not an installed INPINITY VM; upstream balance writer and supply effects require native redesign/review before registration. (3) Add fixed-price gas quote bounded to 256-bit maximum, exact charged and unused amounts; native SDK fixture performs actual fee transfer to canonical fee collector in outer cache, attempted ordered transfers in inner cache, explicit revert discards message effects and retains fee, invalid settlement discards both. No native fee market, actual gas metering, signature or ante/nonce policy; unused maximum is retained rather than actually escrowed and refunded; no production fee authorization. Local isolated Go 1.23.2 TestEVMGasQuoteExact and go vet passed; blobs c59cca94a6b9177ba541454fa8e7c2659bc51af8 / 4859ef9965f2965f075ca41d53d33ee028d45269 and dependency 0b985c96a38925063f3324380084cd53cca18617 verified. New SDK/StateDB and dependency CI not executed locally. No new gate closure, scores 70/25/35 unchanged, no activation or economic policy changes. Prior shutdown root cause remains open. Next prioritize exact revision green CI, full resolved dependency/build graph and native runtime design, followed by authenticated Ethereum tx/ante and actual gas/fee/revert integration.
