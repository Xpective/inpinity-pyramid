# INPinity Pyramid — Implementierungs-Blueprint

> **Abend-Audit 25.12.2026:** [Aktuelle Evidenz, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--abend-audit-und-priorisierte-mainnet-konsolidierung). [`de5dc6a`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51817481173/job/160196456332) bestand alle 12 nativen Kandidatentests einschließlich der Vier-Prozess-Migration bei H=90. [Der getrennte Replay von `79c9df8`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51818868252/job/160200878207) bestätigte das Originalarchiv und lehnte alle vier Negativfälle ab. [Batch 01 und Journal](PRODUCTION_HARMONIZATION.md#custody-und-journal-am-25122026) · [Banknachweise und Zahlungsjournal](PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026) · [SDK-Journal und wechselnde Citizen-Ansprüche](PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche) · Im SDK-Test stimmen bei H32 drei Creator-Zahlungen und drei Citizen-Bewegungen mit dem gespeicherten Journal überein. Die Hybrid-Liquidität nutzt getrennte Testwerte. Der gemeinsame Nachweis aller fünf produktiven Quellen bleibt offen. Originalmatrix 106 Teilziele / 267 Teilstände / 18 ohne Abnahme. Scores 70/25/35 bleiben qualitative Produktionsbasis; keine Gate-Schließung.



> **Aktueller Produktionsaudit 25.12.2026:** [Arbeitsfolge, Risiko- und Evidenzmatrix](PRODUCTION_HARMONIZATION.md#25122026--aktueller-produktionsaudit-und-verbindliche-arbeitsfolge). Basis `3be342b`; vorheriger Referenzlauf grün, native EVM bleibt offen. Technisch 70/100, produktive SC 25/100, Mainnet 35/100 (qualitativ). Keine neue Freigabe oder Gate-Schließung. Historische Angaben unten behalten ihren jeweiligen Prüfstand.


> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

- **Stand:** 17.12.2026
- **Branch:** `main`
- **Geltungsbereich:** Architektur- und Umsetzungsstruktur für den Ideenkatalog 1–391; die zwölf Ökonomieideen 122–133 sind Teil des Ursprungskatalogs
- **Kanonischer Chain-Quellbaum:** `chain/`
- **Leitentscheidung:** PYRAMID-FIRST gemäß [ADR-0001](ADR-0001-PYRAMID-FIRST.md)
- **Status:** Strukturvorschlag zur schrittweisen Umsetzung; keine pauschale Freigabe aller Ideen

> Dieses Dokument übersetzt die nummerierten Katalogquellen in eine technische Struktur. Der Bestand liegt in sechs Dokumenten: 1–294, 295–350, 351–353, 354–371, 372–384 und 385–391. Die ursprünglichen Projektinhaber-Ideen 1–353 bleiben erhalten; 354–384 sind Assistentenvorschläge; 385–391 sind vom Projektinhaber angenommene Architekturprinzipien. Eine Idee ist erst dann implementierungsreif, wenn sie einen klaren Status, eine Spezifikation, Abnahmekriterien und – bei Konsenswirkung – eine ADR und deterministische Testvektoren besitzt.

## 1. Architekturregeln

1. **Eine Chain, ein Quellbaum:** Cosmos-SDK-App und alle konsensrelevanten Module liegen unter `chain/`.
2. **Pyramid-first:** `chain/x/pyramid/` definiert die kanonische Genesis-Identität. Andere Domänen dürfen diese Identität referenzieren, aber nicht umschreiben.
3. **Keine parallelen Implementierungen:** Kein zweites Chain-Scaffold, keine zweite Pyramid-State-Implementierung und keine konkurrierende Genesis-Wahrheit.
4. **On-chain nur, was Konsens benötigt:** Suche, Medien, Analytics, Monitoring, Witness-Sammlung und Explorer-Projektionen bleiben off-chain, solange keine zwingende Konsensanforderung begründet ist.
5. **Modulgrenzen vor Code:** Neue `x/*`-Module erst anlegen, wenn Spezifikation, Abhängigkeiten, State-Owner, Genesis-Verhalten und Tests definiert sind.
6. **Konsensänderungen sind explizite Entscheidungen:** Kein Block-/Slot-Mapping, Claim-, Gebühren-, Emissions- oder Guardian-Konsenscode allein aus einem Ideeneintrag ableiten.
7. **Keine vorzeitige Bereinigung:** `x/chain` bleibt bestehen, bis seine App-Wiring- und Abhängigkeitsprüfung abgeschlossen und die Ablösung separat freigegeben ist.

## 2. Bestehende technische Struktur

Der tatsächlich vorhandene Chain-Quellbaum ist:

```text
chain/
├── app/                 # Cosmos-SDK-App, Depinject und Modul-Wiring
├── cmd/chaind/          # Node-CLI
├── proto/               # versionierte Protobuf-Definitionen
├── x/
│   ├── pyramid/         # projektspezifisches Kernmodul
│   │   ├── keeper/      # kanonischer Genesis-State und Queries
│   │   ├── merkle/      # Genesis-Merkle-Berechnung
│   │   ├── geometry/    # Reihen, Positionen und Indizes
│   │   ├── module/      # SDK-/Gateway-Registrierung
│   │   └── types/       # Genesis- und Modul-Typen
│   └── chain/           # generisches Scaffold, derzeit noch integriert
├── go.mod
└── Makefile
```

### 2.1 Was `x/pyramid` heute tatsächlich besitzt

- kanonische Genesis-Validierung und Keeper-Persistenz;
- Pi-/Phi-Ziffern, Reihenanzahl, Slot-Anzahl und Genesis-Merkle-Root;
- Geometrie- und Merkle-Funktionen;
- Genesis-Export-/Import-Validierung;
- read-only `GenesisInfo`-gRPC-Query und REST-Gateway;
- Unit-Tests für Keeper-Queries und Merkle-Verhalten.

### 2.2 Was noch nicht implementiert ist

- Proof-/Slot-Queries und ein eingefrorenes externes Proof-Format;
- mutable Slot-Zuweisung, Ownership und Claims;
- Block-zu-Slot-Semantik;
- Creator-/Projekt-Registry;
- INPI-Emission, Fees, Vesting und Tokenfactory-Funktionen;
- Recovery-/Guardian-Konsensfunktionen;
- Proof-of-Contribution als Einfluss auf Voting Power;
- produktive IBC-Verbindungen oder EVM-Ausführung.

Diese Liste ist die Grenze zwischen vorhandenem Code und zukünftigen Ideen. Ein Eintrag im Katalog ändert diese Grenze nicht.

## 3. Zielarchitektur nach Domänen

Die verbindliche Modulzuordnung, einschließlich der vom Projektinhaber bestätigten Zielmodule und der zwölf Ökonomieideen 122–133, ist in [MODULE_ARCHITECTURE.md](MODULE_ARCHITECTURE.md) festgehalten. Sie ordnet State-Ownership, On-chain-/Off-chain-Grenzen, Abhängigkeiten und Freigabegates zu.

| Domäne | Zielort | Status |
|---|---|---|
| Pyramid Identity | `chain/x/pyramid` | Bestehendes V1-Kernmodul; Produktions-Node-/Restore-Gates und Proof-Spezifikation offen |
| Creator & Ownership | später `chain/x/creator` | Nach Block-/Slot- und Claim-Spezifikation |
| Recovery | später `chain/x/recovery` | Nach Checkpoint-/Proof-/Restore-Spezifikation |
| Guardian / Witness | off-chain; kein on-chain Gatekeeper | Attestationen dürfen keinen Chain-State automatisch ändern |
| Evolution / Epochs | zunächst Analyse und ADR; später ggf. `chain/x/evolution` | Epochengrenzen und Block-Cap sind konsensrelevant |
| Proof of Creator / Contribution | zunächst off-chain; später ggf. `chain/x/poc` | Kein Einfluss auf Validator-Voting-Power |
| Tokenfactory | später `chain/x/tokenfactory` | Creator-Admin, Gebühren und Denom-Regeln offen |
| Mint / Emission | vorhandenes Cosmos-SDK-Modul `x/mint`; ggf. begrenzte Erweiterung | Supply-Modell, Cap und Inflationsregeln nicht freigegeben |
| Distribution | vorhandenes Cosmos-SDK-Modul `x/distribution`; ggf. begrenzte Erweiterung | Reward-Pools, Vesting und Rundung offen |
| IBC | vorhandene IBC-Go-Module in `chain/app`; ggf. INPI-spezifische Adapter | Light-Client-/Upgrade-/Asset-Threat-Model erforderlich |
| EVM | optional `chain/x/evm` | Nicht V1-Kern |
| Explorer / Indexer | off-chain | Keine Autorität über kanonischen Chain-State |

**Wichtig:** Das sind Zielgrenzen, keine Anweisung, alle genannten Module jetzt anzulegen. Ein Modul wird erst angelegt, wenn mindestens ein vollständiger vertikaler Anwendungsfall spezifiziert und testbar ist.

## 4. Technische Abhängigkeitsreihenfolge

```text
chain/app + CometBFT + Cosmos SDK
             |
             v
       x/pyramid Genesis
             |
             v
   Produktions-Genesis-Abnahme
             |
             v
 Merkle-/Proof-Spezifikation + ADR Block/Slot
             |
       +-----+-------------------+
       |                         |
       v                         v
 x/creator                 Explorer / Indexer
       |                         |
       v                         v
 Asset Provenance          Proof-Verifikation
       |
       +-------------------------+
                 |
                 v
       Recovery / Witness
                 |
                 v
   Interoperability / IBC
                 |
                 v
    Emission / Governance-Erweiterungen
```

Die Skizze ist eine Abhängigkeitsübersicht, keine endgültige Reihenfolge für alle späteren Releases. Ökonomische Module können unabhängig entwickelt und simuliert werden, dürfen aber nicht vor ihrer Freigabe in den Konsenspfad integriert werden.

## 5. Umsetzungsphasen und Abnahmekriterien

**Kompatibilitätsgrundlage:** Die Bestandsaufnahme und der erste automatisierte Modul-Genesis-Vertrag stehen in [GENESIS_COMPATIBILITY_MATRIX.md](GENESIS_COMPATIBILITY_MATRIX.md). Die Matrix unterscheidet App-Binärversion, SDK-Modul-ConsensusVersion und Pyramid-Genesis-Schema-Version; sie erklärt keine dieser Versionen für upgrade-kompatibel, solange dafür keine Migrationstests existieren.

### Phase A — Chain-Basis reproduzierbar machen

- [x] Cosmos-SDK-Anwendung unter `chain/` versioniert.
- [x] `x/pyramid` in App und Depinject integriert.
- [x] GenesisInfo Query und REST-Gateway implementiert.
- [ ] Protobuf-Neugenerierung aus Clean Checkout byte-reproduzierbar nachweisen.
- [ ] Clean-Checkout-Build und CI vollständig grün nachweisen.
- [ ] Direkten gRPC-Client-Aufruf für GenesisInfo dokumentieren.

**Gate A:** Keine ungeklärte Scaffold-Doppelstruktur; reproduzierbare Build-/Proto-Toolchain; vollständige Tests auf `main`.

### Phase B — Produktions-Genesis und State-Recovery

- [ ] Vollständige Produktions-Genesis mit 1.000.000 Slots in isoliertem Node-Home laden.
- [ ] ExportGenesis → neue Genesis → InitGenesis Round-Trip lokal ausführen und Ergebnis dokumentieren.
- [x] App-Integrationstest für Produktionsartefakte ergänzt und lokal bestanden: Produktions-Genesis → Export → Import in frische App-Instanz → erneuter Export; vollständiger Go-Testlauf `go test ./... -count=1` bestanden. GitHub Actions für den korrigierten `main`-Commit `8743df45` waren ebenfalls erfolgreich. Node-Level-Export/Import, Blockproduktion und Restore bleiben separat offen.
- [ ] Pi-/Phi-Längen, SHA-256 und Merkle-Root unabhängig vergleichen.
- [ ] Mindestens 100 aufeinanderfolgende Blöcke nachweisen.
- [ ] Kontrollierten Neustart und Restore durchführen.
- [ ] AppHash und Zustand auf unabhängiger Node-Umgebung vergleichen.

**Gate B:** Gleiche kanonische Genesis-Daten und reproduzierbarer Zustand nach Export/Import, Blockproduktion und Restore. Bestehende Node-Homes bleiben unangetastet.

### Phase C — Pyramid-Protokoll vervollständigen

- [ ] Merkle-Encoding unabhängig prüfen, Testvektoren vervollständigen und erst danach einfrieren.
- [ ] Proof-Format und Slot-/Proof-Queries spezifizieren.
- [ ] Block-zu-Slot-Semantik in eigener ADR entscheiden.
- [ ] Fehlerfälle, Replay-Schutz, Mehrfachtransaktionen und Gas-/Speichergrenzen festlegen.
- [ ] Python-/Go-Cross-Tests und deterministische Replay-Tests ergänzen.

**Gate C:** Keine offene Konsenssemantik in den implementierten Pyramid-Operationen.

### Phase D — Creator und digitale Herkunft

- [ ] Creator-/Projektzustandsmaschine definieren.
- [ ] Claim-Receipt, Konflikt- und Einspruchsprozess spezifizieren.
- [ ] Mehrere Slots pro Creator und getrennte Projektlimits festlegen.
- [ ] Asset-Hashes, Revisionen, Herkunftsbelege und Lizenzdeklarationen modellieren.
- [ ] Off-chain große Medien speichern; Chain nur für notwendige verifizierbare Referenzen verwenden.

**Gate D:** Creator-State verändert niemals Genesis-Identität oder Genesis-Root; jede Berechtigung und jeder Zustandsübergang ist getestet.

### Phase E — Recovery, Witness und Betrieb

- [ ] Checkpoint-Serialisierung und AppHash-Bezug festlegen.
- [ ] Snapshot-Manifest und Chunk-Hash-Konzept testen.
- [ ] Unabhängige Restore-Drills durchführen.
- [ ] Witness-Finalität netzwerkspezifisch definieren.
- [ ] Guardian-Verfahren off-chain halten, bis eine separate Sicherheitsentscheidung etwas anderes beschließt.

**Gate E:** Wiederherstellung ist reproduzierbar und ersetzt niemals stillschweigend Genesis-Identität oder Chain-Historie.

### Phase F — Interoperability und Ökonomie

- [ ] IBC-Verbindungen mit konkreten Light-Client- und Upgrade-Annahmen spezifizieren.
- [ ] Asset-Mapping, Mint-/Burn-Verantwortung und Replay-Schutz definieren.
- [ ] INPI-Cap, Emission, Rundung, Fees und Vesting in Integer-Arithmetik simulieren.
- [ ] Denomination und Genesis-Konfiguration ausdrücklich entscheiden.
- [ ] Tokenomics erst nach eigener ADR und Freigabe in Module überführen.

**Gate F:** Keine unbestätigten Tokenomics-Parameter im Konsenscode; jede Cross-chain-Verbindung besitzt ein Threat Model.

## 6. Ideenkatalog-Zuordnung (1–391)

Die Katalogideen 1–353 bleiben vollständig erhalten. Die Nummern 354–384 sind separat als Assistentenvorschläge gekennzeichnet; keine davon darf bestehende Katalogideen verdrängen oder als vom Projektinhaber bestätigt gelten. Die Leitlinien 385–391 wurden als Architekturprinzipien angenommen, wählen aber keine konkrete Block-/Slot-Konsensregel. Die folgende Übersicht ist eine erste Architekturzuordnung und ersetzt keine Einzelprüfung. Der Ursprungskatalog 1–294 steht in `IDEENKATALOG.md`; die Ergänzungen 295–350, 351–353, 354–371, 372–384 und 385–391 stehen jeweils in den zugehörigen Erweiterungs-/Optimierungsdokumenten. Die Zielmodul-Zuordnung und die zwölf Ökonomieideen 122–133 sind zusätzlich in `MODULE_ARCHITECTURE.md` zusammengeführt. Herkunft und Status müssen in der Einzelmatrix getrennt erfasst werden; Nummern allein bedeuten keine Zustimmung oder Implementierungsfreigabe.

| Ideen | Domäne | Erste Einordnung |
|---|---|---|
| 1–16 | Geometrie, Pi/Phi, Spiegelrelation | V1-KERN / BESTÄTIGT gemäß bestehender Spezifikation |
| 17–25 | Muster und Rarität | SPÄTER / OFFEN; niemals Teil des Genesis-Leaf |
| 26–29 | Slot-Zuweisung | OFFEN; keine Implementierung ohne Block-/Slot-ADR |
| 30–33 | Genesis-Daten und Unendlichkeit | V1-KERN mit klaren v1.0-Grenzen |
| 34–60 | INPI-Tokenomics | SPÄTER / OFFEN; Werte nicht freigegeben |
| 61–84 | Anti-Scam und Creator-Schutz | SPÄTER; Oracles, Einspruch und False Positives nötig |
| 85–120 | Recovery und Witnesses | SPÄTER; Guardians bleiben off-chain |
| 121–133 | Ökonomie-Erweiterungen | SPÄTER / OFFEN |
| 134–156 | Community, Guardians, Evolution und PoC | SPÄTER / FORSCHUNG |
| 157–178 | Konsens, Module und PrepareProposal | technische Leitplanken; konsensrelevante Vorschläge benötigen ADR |
| 179–190 | Genesis und Merkle | V1-KERN; Encoding bleibt bis Freeze DRAFT |
| 191–205 | Tokenfactory, IBC, EVM, DePIN und RWA | SPÄTER / optional |
| 206–213 | Versionierung und Invarianten | V1-KERN als technische Sicherheitsregeln; Claim-/Supply-Invarianten erst mit Modulen |
| 214–237 | Sicherheit und Schlüsselhygiene | BESTÄTIGTE Betriebsleitplanken bzw. konkrete Sicherheitsmaßnahmen |
| 238–265 | Infrastruktur und Betrieb | Betriebsplanung; Werte müssen Lasttests und Betriebserfahrung standhalten |
| 266–276 | Roadmap | mit den tatsächlichen Gates in diesem Dokument abgleichen |
| 277–283 | Architekturentscheidungen | BESTÄTIGT gemäß ADRs und Projektentscheidungen |
| 284–290 | v1.0-Ausschlüsse | AUS V1.0 AUSGESCHLOSSEN |
| 291–294 | Vesting und Achsenrechte | OFFEN; keine Code-Annahme |
| 295–302 | Genesis-Integrität und Proof-Format | teilweise V1-KERN; Proof-Bundle/Format erst nach Spezifikation |
| 303–310 | Ownership und Creator Registry | SPÄTER |
| 311–318 | Provenance und digitale Assets | SPÄTER; überwiegend off-chain |
| 319–326 | Reputation und Contribution | SPÄTER / FORSCHUNG; kein Voting-Power-Einfluss |
| 327–334 | Recovery und Witness Network | SPÄTER |
| 335–342 | Interoperability | SPÄTER |
| 343–350 | Explorer und Data Intelligence | SPÄTER; off-chain Projektionen |
| 351 | Genesis-Provenienz-Paket | ASSISTANT-/KATALOGVORSCHLAG; OFFEN |
| 352 | Batch-Merkle-Proofs | KATALOGVORSCHLAG; nach Merkle-Freeze |
| 353 | Validator-Genesis-Preflight | KATALOGVORSCHLAG; off-chain vor öffentlichem Testnet |
| 354 | Production Genesis Round-Trip Gate | TEILWEISE UMGESETZT; Produktions-App-Round-Trip lokal getestet, Node-Level-Gate offen |
| 355–357 | Import-Ressourcenbudget, Kompatibilitätsmatrix, Failure Injection | ASSISTENTENVORSCHLÄGE; OFFEN |
| 358–360 | AppHash-Reproduzierbarkeit, Snapshot-Restore, Cross-Platform-Fixtures | ASSISTENTENVORSCHLÄGE; OFFEN |
| 361 | Module Genesis Lifecycle Contract | APP-LEVEL TEST BESTANDEN; lokale Ausführung und vollständige Suite bestätigt, Node-/Restore-Gates offen |
| 362–363 | Genesis-Provenienzbericht und Consensus-Safe Diagnostics | ASSISTENTENVORSCHLÄGE; OFFEN |
| 364 | Module State Invariant Registry | TEILWEISE; zehn fehlende-/beschädigte-State-Feld-Testfälle lokal bestanden; modulübergreifender Harness offen |
| 365 | Block-to-Slot ADR | DRAFT erstellt; Modellentscheidung und Transition-Tests offen |
| 366 | Versioned Merkle Commitment | Draft-Audit und gemeinsame Go-/Python-Vektoren lokal geprüft; NOT FROZEN, unabhängiges Review offen |
| 367 | Module Authority & Parameter Change Policy | TEILWEISE; Eingabe-/Ausgabe-Authority isoliert, Regressionstest, Gesamttests, vet und build lokal bestanden; fachliche Params leer |
| 368 | Native Denomination & Supply Invariant Gate | ASSISTENTENVORSCHLAG; OFFEN; Tokenomics/Denomination nicht freigegeben |
| 369 | Module State Schema & Migration Harness | ASSISTENTENVORSCHLAG; OFFEN |
| 370 | Verifiable Query & Proof Contract | ASSISTENTENVORSCHLAG; OFFEN |
| 371 | Validator Genesis Preflight & Release Manifest | ASSISTENTENVORSCHLAG; OFFEN |
| 372–384 | Pyramid-Moduloptimierung, Genesis-Identität, Audit, Queries, Provenienz und Preflight | Status gemäß `PYRAMID_MODULE_OPTIMIZATION_372-384.md`; lokale Python- und Go-Gesamtprüfungen am 17.12.2026 bestanden; Ideen 376 und 380 bleiben BLOCKED |
| 385–391 | Sieben angenommene Block-/Slot-Architektur-Leitlinien | ANGENOMMEN; konkrete Konsensregel, State-Spezifikation und Upgrade-Tests bleiben offen |

### Statusregeln für die spätere Einzelmatrix

Jede einzelne Nummer 1–391 besitzt eine Zeile in [IDEA_TRACEABILITY_MATRIX.md](IDEA_TRACEABILITY_MATRIX.md). Die Matrix enthält die erste Einzelzuordnung, ist aber noch kein abgeschlossenes technisches Audit; Quellgruppierungen und Code-/Testnachweise werden domänenweise weiter verifiziert. Die ursprünglichen Ideen 1–353, die Assistentenvorschläge 354–384 und die angenommenen Architekturprinzipien 385–391 bleiben als unterschiedliche Herkunfts- und Statusgruppen erkennbar. Die zwölf Ideen 122–133 sind bereits im Ursprungskatalog enthalten und werden nicht erneut nummeriert. Jede Zeile enthält:

- Originalnummer und Kurzbezeichnung;
- Status: BESTÄTIGT, V1-KERN, SPÄTER, OFFEN, AUS V1.0 AUSGESCHLOSSEN oder VERWORFEN;
- Layer: on-chain, off-chain, Betrieb oder Forschung;
- Abhängigkeiten und Konflikte;
- zugehöriger ADR-/Spezifikationsverweis;
- betroffener Codepfad oder explizit „noch kein Code“;
- Test-/Abnahmekriterium und Freigabebedarf.

Gruppierte Nummern im Ursprungskatalog werden in der Einzelmatrix getrennt aufgelöst. Die Gruppierung hier ist nur eine erste Navigationshilfe.

## 7. Repository-Regeln für die Weiterentwicklung

- Ausschließlich Branch `main`; keine neuen Branches.
- Chain-Code ausschließlich unter `chain/`.
- Vor jeder Codeänderung vorhandene Implementierung und alle Aufrufer prüfen.
- Keine Dateien blind ersetzen oder löschen.
- Kein `x/*`-Modul nur als leeres Scaffold anlegen.
- Jede konsensrelevante Änderung benötigt ADR, Testvektoren, Migration/Upgrade-Analyse und Review.
- Jede Änderung erhält einen kleinen, thematisch geschlossenen Commit.
- Nach jedem Commit GitHub Actions prüfen; ein abgebrochener Lauf ist kein bestandener Test.
- Nutzer synchronisiert lokal per `git pull --ff-only origin main`; Remote-Erfolg wird nicht als lokaler Test ausgegeben.

## 8. Nächster konkreter Entwicklungsschritt

Die Einzelmatrix 1–391 ist in `docs/IDEA_TRACEABILITY_MATRIX.md` angelegt. Die angenommenen Leitlinien 385–391 sind in `docs/IDEENKATALOG_ERWEITERUNG_385-391.md` spezifiziert; DEC-002 bleibt offen. Als Nächstes werden die Einträge domänenweise gegen Code, Tests, Proto und App-Wiring verifiziert. Es wird keine Block-/Slot-Transition implementiert, bevor das konkrete Modell ausdrücklich beschlossen und getestet ist. Anschließend wird die bestehende Chain-Struktur gegen die Matrix geprüft und nur die Phase-A-/Phase-B-Lücken werden technisch bearbeitet. Neue Module und spätere Funktionen bleiben gesperrt, bis ihre Abhängigkeiten und Spezifikationen vorliegen.

## Ergänzender AIC-Namensraum (18.12.2026)

Blockchain-Ideen 1–391 bleiben unverändert. Die [72 AI-Bürgerideen](AI_CITIZEN_IDEAS_001-072.md) werden separat mit [Masterplan](AI_CITIZEN_MASTERPLAN.md) und [Arbeitsfolge](AI_CITIZEN_PRODUCTION_ROADMAP.md) umgesetzt. Abhängigkeiten zur bestehenden Traceability vor jeder Codeänderung einzeln abgleichen; keine pauschale Freigabe. 37/63 als aggregierte Projektkontrollgrenze, externe AI gleichberechtigt nach menschlicher Freigabe; getrennte BFT-Sicherheitsgrenze.
