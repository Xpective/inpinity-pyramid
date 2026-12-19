# INPINITY PYRAMID CHAIN — MASTER CONCEPT v1.0

> [Stand 20.12.2026 · Ideen](docs/PROJECT_STATUS_2026-12-20.md#ideen)

## Aktueller ausführbarer Protokollkern

Das Repository enthält inzwischen den vollständigen Cosmos-SDK-Quellbaum unter `chain/`. Das Modul `x/pyramid` ist mit Keeper, Genesis-Validierung, Export/Import und Depinject-/App-Registrierung integriert. Es wird vor dem generischen `x/chain`-Modul initialisiert.

**Verifizierter lokaler Stand:** `go build ./...` und `go test ./... -count=1` bestanden laut Terminalausgaben. Die vollständigen Genesis-Artefakte bestanden 15/15 Python-Integritätsprüfungen; Python und Go berechneten denselben Merkle-Root für 1.000.000 Slots. Eine isolierte lokale Ein-Validator-Chain produzierte und commitete mindestens Block 1 und 2; eine spätere Statusabfrage zeigte Höhe 30. Die kleine 4-Slot-DefaultGenesis wurde über Export und erneute Hash-/Root-Prüfung verifiziert.

**Produktions-Genesis-Nachweis:** Ein separater lokaler Ein-Validator-Kandidat mit Chain-ID `inpinity-pyramid-1` und 1.000.000 Slots wurde unter `$HOME/inpinity-genesis-validation-1` initialisiert und gestartet; die letzte dokumentierte Prüfung zeigte Höhe 61 und `catching_up=false`. Das ist kein öffentliches Testnet oder Mainnet.

**GenesisInfo-Status:** Der read-only `GenesisInfo`-RPC ist implementiert, registriert und unit-getestet. Ein lokaler REST-Gateway-Integrationstest mit der kleinen DefaultGenesis (2 Reihen, 4 Slots) lieferte HTTP 200; die 7 Datenprüfungen und der erneute Go-Merkle-Root-Abgleich bestanden. Ein direkter gRPC-Client-Aufruf und ein Test mit der vollständigen Produktions-Genesis sind noch offen.

**Noch nicht nachgewiesen:** Export-/Import-Round-Trip der Produktions-Genesis, 100-Blöcke-/Neustart-/Restore-Gate, unabhängige Multi-Node-AppHash-Reproduzierbarkeit, Clean-Checkout-/CI-Nachweis, reproduzierbare Protobuf-Neugenerierung und Proof-/Slot-Queries. Das Merkle-Format bleibt Draft und ist nicht eingefroren.

**Status:** Architektur-Zielbild mit teilweise implementiertem und lokal geprüftem Kern. Kein Audit-, Testnet- oder Mainnet-Versprechen.
**Ziel:** Langfristig betreibbare, dezentrale, multichain-fähige BFT-Chain mit Pi/Phi-Pyramiden-Struktur.

> Konzeptuelle Beschreibungen sind keine Implementierungsnachweise. Der jeweils aktuelle, nachgewiesene Stand ist in [docs/PROJECT_STATUS_2026-12-17.md](docs/PROJECT_STATUS_2026-12-17.md) dokumentiert.

## Visueller Explorer

Unter explorer/ liegt ein statischer, read-only Explorer für die Pyramidengeometrie
und die versionierten Genesis-Ziffern. Er stellt Pi und Phi getrennt dar, markiert
die Mittelachse und Spiegelrelationen, zeigt Koordinaten und Indizes und kann die
Genesis-Hashes im Browser prüfen. Die Referenzwerte der zweiten Reihe sind
unverändert Pi = [1, 4, 1] und Phi = [6, 1, 8]. Der Explorer ist keine
Cosmos-SDK-RPC-Anbindung und erzeugt keine Konsenszustände.
Siehe docs/EXPLORER_DESIGN.md.

## 1. TOKENOMICS

### 1.1 Emission mit Halving

| Epoche | Zeitraum | Ziel-Emission je Block |
|---|---|---:|
| 0 | Jahr 0–95 | **100 INPI** |
| 1 | Jahr 95–190 | 50 INPI |
| 2 | Jahr 190–285 | 25 INPI |
| ... | ... | jeweils halbiert |
| 10 | Jahr 950–1045 | ca. 0,09765625 INPI |

- **Maximaler Supply:** 100.000.000.000 INPI (hartes Protokolllimit).
- **Ziel-Blockzeit:** 6 Sekunden (CometBFT).
- **Halving-Intervall:** 499.320.000 Blöcke, entsprechend ungefähr 95 Jahren
  bei durchgehend sechs Sekunden Blockzeit.
- **Emission:** Die rechnerische Summe einer unendlichen Halbierungsreihe
  nähert sich 100 Mrd. INPI. Die tatsächliche Mint-Logik muss zusätzlich
  den Supply-Cap erzwingen und Rundungsreste deterministisch behandeln.
- **Präzision:** 18 Dezimalstellen. 1 INPI = 10^18 uinpi. Der maximale Supply
  entspricht 10^29 uinpi. Alle Konsensberechnungen verwenden ausschließlich
  Integer-Arithmetik; Rundungsreste werden nach einer verbindlichen,
  deterministischen Regel behandelt.

### 1.2 Verteilung jeder Block-Belohnung

| Empfänger | Anteil | Bei 100 INPI/Block |
|---|---:|---:|
| Validatoren | 45% | 45 INPI |
| Community-Pool | 20% | 20 INPI |
| Chain-Creator-Pool | 10% | 10 INPI |
| Token-Creator-Pool | 15% | 15 INPI |
| Burn | 10% | 10 INPI |

- Token-Creator-Pool: pro-rata nach dem im Protokoll noch exakt zu definierenden
  Block-Volumen.
- Token-Erstellungsgebühr: 1000 INPI; 50% Burn, 50% Community-Pool.
- Vesting der ersten 100 Creator: 25% sofort, 75% linear über 12 Monate.
- Diese Verteilung ist ein Zielmodell. Sie ist nicht durch die unveränderte
  Cosmos-SDK-Standard-Mint-/Distribution-Konfiguration umgesetzt.

---

## 2. ANTI-SCAM & CREATOR-REGELN

### 2.1 Das 1-Projekt-Prinzip

Jeder Creator hat genau **ein** aktives Token-Projekt.

### 2.2 Wallet-Blocking (gestaffelt)

| Verhalten | Vorgesehene Sperre |
|---|---|
| 3–4 Projekte/24h | 1 Monat |
| 5–9 Projekte/24h | 6 Monate |
| 10+ Projekte/24h | 12 Monate + Reputationsverlust |

Weitere vorgesehene Regeln:
- Token mit 90% Wertverlust in einer Stunde: Flag; zugehöriger Pool wird
  24 Stunden eingefroren.
- Creator mit drei geflaggten Token: dauerhafte Sperre.
- Wallet, die von einer gesperrten Wallet finanziert wird: 30 Tage Beobachtung.

### 2.3 Erstprojekt-Analyse

12-monatiger On-chain-Score von 0–100 anhand Volumen, Halter-Wachstum,
Nachhaltigkeit und Skalierung. Score unter 30: kein zweites Projekt.
Score ab 70: vorgesehener Bonus von 5% auf Block-Rewards.

### 2.4 Automatisierte Scam-Erkennung (x/guardian)

Vorgesehene Prüfungen: Creator-Reputation, Token-Alter unter 48 Stunden,
Liquidität unter 100 INPI, Halter-Verteilung über 90% beim Creator und
Supply-Änderung über 50% innerhalb einer Stunde. Datenquellen, Manipulations-
schutz, Schwellenwert-Governance und Einspruchsverfahren müssen vor dem
produktiven Einsatz spezifiziert werden.

---

## 3. RECOVERY

### 3.1 Genesis-Hash-Events

Vorgesehenes Block-Event recovery_anchor mit:
- SHA-256-Hash des Genesis-Blocks,
- Merkle-Root der Transaktionen seit Genesis,
- Blockhöhe.

Die kanonische Serialisierung, Merkle-Baum-Konstruktion, Domain-Separation,
Anker-Frequenz und externe Verifikation sind vor Implementierung festzulegen.

### 3.2 Pyramid-Recovery-Rat

- 12 Guardians in 3 Gruppen zu je 4.
- 3-von-4-Multisig je Gruppe.
- 2-von-3 Gruppen können eine Wiederherstellung autorisieren.
- Rotation alle 4 Jahre durch Chain-Bürger gewählt.
- Qualifikation: 5 Jahre Chain-Bürger und kein Slashing.

Recovery-Autorisierung darf keine beliebige rückwirkende Änderung finalisierter
Konsenshistorie ermöglichen. Recovery-Verfahren, Vertrauensgrenzen,
Schlüsselwechsel und Replay-Schutz benötigen eine gesonderte Sicherheits-
spezifikation.

---

## 4. 12 ÖKONOMIE-IDEEN

1. Dynamische Inflation (Blockbelohnung abhängig vom Transaktionsvolumen).
2. Creator-Scale-Reputation (1% + 0,1% je 1000 INPI Liquidität, maximal 10%).
3. Merkle-Proof-Recovery.
4. IBC-Pools für ETH/USDC/SOL/BTC.
5. Burn mit Rückkauf.
6. Genesis-Hash-NFT als Proof of Origin.
7. Block-Cap je Epoche (maximal 1% Supply/Jahr).
8. Creator-Pool-Distribution alle 100 Blöcke.
9. First-Creator-Bonus mit Vesting.
10. Token-Gebühr in INPI (50% Burn).
11. Pyramiden-Slot als Creator-Identität.
12. Automatisierte Scam-Erkennung (x/guardian).

Diese Punkte sind Konzeptideen. Sie sind nicht automatisch Teil des initialen
Konsensprotokolls. Insbesondere dynamische Inflation, Rückkauf und die
Creator-Reward-Formel benötigen präzise, deterministische Regeln. Der
zusätzliche Vorschlag eines jährlichen 1%-Supply-Caps steht in Spannung zur
Halving-Kurve und bleibt deaktiviert, bis eine Simulation die gewünschte
Emissionskurve bestätigt.

---

## 5. COMMUNITY-IDEEN

1. Quadratisches Funding.
2. Nicht-transferierbare Pyramid-Reputation-NFTs.
3. Dezentrale Botschafter-Validatoren (100 × 10.000 INPI Self-Stake).
4. Regionale Sub-DAOs (1% an Haupt-Chain).
5. On-chain-Bounty-System (Escrow + 3 Reviewer).
6. Reputation-basiertes Lending.
7. Chain-Bürger-Programm (1000 INPI für 12 Monate gelockt).

---

## 6. CHAIN-MASTER-IDEE

Der Pyramid-Recovery-Rat ist das vorgesehene Governance- und
Wiederherstellungsmodell. Seine Kompetenzen und Grenzen müssen durch
Protokollregeln und Sicherheitsreview abgesichert werden.

---

## 7. ULTRA-IDEEN

### Ultra 1 — Pyramid-Evolution

x/evolution analysiert alle 1000 Blöcke Raritätsmuster, Creator-Slots und
Pool-Wachstum. Vorgesehene Anpassung von Raritätsgewichten: maximal ±5% je
Epoche. Konsensrelevante Parameteränderungen benötigen deterministische,
governance-kontrollierte Regeln.

### Ultra 2 — Proof-of-Contribution statt reinem Proof-of-Stake

Vorgesehene Validator-Power: Stake × (1 + PoC-Score). Mögliche Beiträge:
Code-Commits, Moderation, Bounty-Erfüllung und Relayer-Aktivität.
Identitätsprüfung, Sybil-Resistenz, Score-Normalisierung und Auswirkungen auf
BFT-Sicherheitsannahmen sind vor einer Aktivierung zu spezifizieren.

### Ultra 3 — Genesis-Resonanz / Multi-Chain-Witness-Recovery

Alle 1000 Blöcke soll ein Merkle-Root an externe Netze wie Osmosis, Injective
und Ethereum übermittelt werden. Die externe Verfügbarkeit und unabhängige
Verifikation sind Voraussetzungen für einen belastbaren Recovery-Nachweis.

---

## 8. TECHNISCHE PHASEN

| Phase | Inhalt | Status |
|---|---|---|
| 0 | Vision, Spezifikation und Genesis-Artefakte | Dokumentiert |
| 1 | Cosmos-SDK-Basis kompilieren und testen | Lokal erfolgreich; Clean-Checkout-/CI-Nachweis offen |
| 2 | Lokale Chain initialisieren und Blöcke produzieren | Ein-Validator-Testchain gestartet; Block 1 und 2 committed, 100-Block-Gate offen |
| 3 | x/pyramid und deterministische Slot-Logik | SDK-Modul integriert; Proof-Queries und Slot-Zuordnung offen |
| 4 | Rarität, Spiegelung und Proof-Indizes | Offen |
| 5 | Native INPI-Emission und Reward-Verteilung | Offen |
| 6 | Creator-Regeln, Token Factory und x/guardian | Offen |
| 7 | Recovery-Anker und Pyramid-Recovery-Rat | Offen |
| 8 | IBC und externe Witnesses | Offen |
| 9 | Evolution und Proof-of-Contribution | Offen |
| 10 | Öffentliches Testnet mit unabhängigen Validatoren | Offen |
| 11 | Audit, Mainnet-Freigabe und Betrieb | Offen |

---

## 9. CHECKLISTE

Ein Haken in der Konzeptliste bedeutet nur, dass die Idee dokumentiert ist.
Technische Fertigstellung erfordert Code, automatisierte Tests und einen
reproduzierbaren Nachweis.

### Konzeptuell beschrieben

- [x] 100 Mrd. INPI Maximal-Supply als Ziel
- [x] 100 INPI je Block in Epoche 0 als Ziel
- [x] Halving-Intervall von 499.320.000 Blöcken als Ziel
- [x] Verteilung 45/20/10/15/10 als Ziel
- [x] Token-Erstellungsgebühr von 1000 INPI als Ziel
- [x] Creator-, Guardian- und Recovery-Ideen beschrieben
- [x] Pyramiden-, Community- und Ultra-Ideen beschrieben

### Technisch nachzuweisen

- [x] Dezimalpräzision: 18 Stellen; 1 INPI = 10^18 uinpi (Designentscheidung)
- [ ] Deterministische Rundungs- und Resteverteilung implementiert
- [ ] Emissionsmodell mit Integer-Arithmetik und hartem Supply-Cap getestet
- [ ] Reproduzierbare Genesis-Konfiguration
- [ ] Lokale Chain initialisiert und produziert Blöcke
- [ ] Transaktionen und Zustandsänderungen deterministisch verifiziert
- [x] x/pyramid Genesis-/Keeper-Kern integriert und getestet; Produktions- und Proof-Gates bleiben offen
- [ ] Native INPI-Tokenomics implementiert und getestet
- [ ] Guardian- und Recovery-Module implementiert und getestet
- [ ] Mehrere unabhängige Validatoren im Testnet betrieben
- [ ] Sicherheitsreview und Mainnet-Freigabe abgeschlossen


---

## 10. PROTOKOLL-LEITPLANKEN UND NEUE ENTWICKLUNGSIDEEN

Die folgenden Vorschläge erweitern die Vision. Sie sind ausdrücklich **Vorschläge**, keine bereits implementierten Funktionen.

### 10.1 Verifizierbare Pyramid-Identität

Jeder Slot erhält eine unveränderliche, versionierte Identität aus Chain-ID, Schema-Version, Reihe und Position. Ein Slot darf nicht durch UI- oder Indexer-Daten umbenannt werden. Änderungen am Schema benötigen eine Migration mit Aktivierungshöhe.

### 10.2 Proof-first statt Daten-Masse

Pi/Phi-Quelldaten werden als versionierte, hash-geprüfte Artefakte verwaltet. On-chain werden nur Wurzel, Version und tatsächlich benötigter Zustand gespeichert. Clients können Merkle-Proofs prüfen, ohne Millionen Ziffern erneut auf die Chain zu schreiben.

### 10.3 Treasury mit nachvollziehbaren Zweck-Budgets

Community-, Creator- und Entwicklungs-Pools sollten getrennte Buchungskategorien, Auszahlungsgrenzen, Timelocks und öffentliche Berichte erhalten. Vorschlag: Jede größere Ausgabe benötigt einen Antrag, eine Wartefrist, eine unabhängige Prüfung und eine nachvollziehbare On-chain-Entscheidung.

### 10.4 Schutz vor Governance- und Guardian-Missbrauch

Jede Sanktion braucht Begründung, Belege, Einspruchsfenster und eine unabhängige Überprüfung. Automatische Erkennung darf zunächst nur markieren und warnen. Vermögenssperren oder dauerhafte Ausschlüsse dürfen erst nach klarer, überprüfbarer Governance-Regel erfolgen.

### 10.5 Deterministische Risiko-Signale

Guardian-Regeln sollen auf öffentlich definierten On-chain-Fakten beruhen. Off-chain KI darf Hinweise priorisieren, aber keine direkte Konsensentscheidung treffen. Scores müssen versioniert, erklärbar, reproduzierbar und anfechtbar sein.

### 10.6 Gebühren- und Spam-Schutz

Vor öffentlichem Testnet sind Mindestgebühren, Ressourcenlimits, maximale Nachrichtengrößen, Rate Limits und Schutz vor Sybil-/Dust-Spam zu simulieren. Gebührenregeln müssen für Validatoren deterministisch und für Nutzer transparent sein.

### 10.7 Upgrade-Sicherheit

Jedes Konsens-Upgrade erhält eine eindeutige Version, Aktivierungshöhe, State-Migrationsplan, Export-/Import-Test und Rollback-/Notfallstrategie. Ein Upgrade wird erst freigegeben, wenn zwei unabhängige Nodes denselben resultierenden App-Hash erzeugen.

### 10.8 Nachhaltige Emissionssimulation

Vor Implementierung der 100-INPI-Startbelohnung werden Emissionskurve, Halving, Cap-Erreichung, Rundungsreste, Validator-Anreize und Treasury-Abflüsse über lange Zeiträume simuliert. Ein jährlicher Cap oder dynamische Inflation bleiben deaktiviert, bis sie mathematisch mit dem Halving-Modell vereinbar sind.

### 10.9 Keine versteckten Finanzversprechen

Rarität, Creator-Score, Reputation und Slot-Position sind Protokollmetadaten. Sie garantieren weder Marktpreis, Liquidität, Rendite noch Rückkauf. Jede ökonomische Funktion braucht eigene Risiko- und Governance-Regeln.

### 10.10 Interoperabilität mit Sicherheitsgrenzen

IBC und externe Witness-Netze werden erst nach einem stabilen lokalen Testnet eingeführt. Light-Client-Verifikation und Upgrade-Trust-Perioden haben Vorrang vor einfachen Bridge-/Oracle-Abkürzungen.

## 11. ENTWICKLUNGSREIHENFOLGE

1. Produktions-Genesis-Export/Import, 100-Blöcke-, Neustart-/Restore- und AppHash-Gates abschließen.
2. Protobuf-Neugenerierung und Clean-Checkout-Build reproduzierbar nachweisen.
3. Direkten gRPC-Client-Aufruf für `GenesisInfo` ausführen und Proof-/Slot-Queries separat spezifizieren.
4. Block-zu-Slot-Semantik per ADR entscheiden und Merkle-Encoding erst nach Review/Testvektoren einfrieren.
5. Zwei unabhängige Nodes mit identischer Genesis und identischen Transaktionen vergleichen.
6. Erst danach INPI-Emission in isoliertem Modul mit Cap-/Halving-/Rundungstests implementieren.
7. Creator-/Guardian-Funktionen mit Einspruch und Governance-Grenzen entwickeln.
8. Recovery-Anker, IBC und externe Witnesses erst nach Sicherheitsreview aktivieren.

Ein Phasenwechsel erfolgt nur mit dokumentierten Abnahmekriterien, Tests und reproduzierbarem Nachweis.

## Erweiterung 18.12.2026 — Human & AI Coexistence

Die [AI Citizen Masterplan](docs/AI_CITIZEN_MASTERPLAN.md)-Erweiterung mit 72 AIC-Ideen und [63/37-Souveränitätsprinzip](docs/HUMAN_SOVEREIGNTY_63_37.md) ist als Entwicklungsrichtung angenommen. Menschen behalten mindestens 63 % definierter Projektkontrolle; sämtliche AI zusammen höchstens 37 %. Externe AI können unter gleichen Bedingungen Bürger und nach separater Qualifikation Validatoren werden. AI-Rechte ausschließlich durch Menschen; Konsens strikt unter 1/3 AI-Voting-Power mit separater Sicherheitsreserve. Wissen ist unabhängig von Macht. PYRAMID-FIRST, Genesis, bestehende Ideen 1–391 und Freigabe-Gates bleiben unverändert. [Arbeitsfolge](docs/AI_CITIZEN_PRODUCTION_ROADMAP.md).
