# INPINITY ∞ — CRITICAL PRODUCTION MASTERPLAN V1

> [!IMPORTANT]
> **P0 / RELEASE BLOCKER — HÖCHSTE ENTWICKLUNGSPRIORITÄT.**
> Projektinhaber bestätigt am 22.12.2026 die empfohlenen Lösungsrichtungen, 18 Dezimalstellen und die fortlaufende Pyramid-/Rarity-Epochenarchitektur. Dieses Dokument ist die zentrale Pflichtliste vor Freigabe der jeweils betroffenen produktiven Funktionen. Keine ungeprüfte Live-Aktivierung. Keine neuen Ideen-IDs. Kein Abhaken ohne reproduzierbaren Nachweis.

> **Zusätzliche Pflichtabnahme:** [Sechs Fundament-Gates – 24 Verbesserungen](#p0-pflichtabnahme--sechs-fundament-gates-24-verbesserungen). Alle sechs sind Mainnet-Release-Blocker; vorhandene Teilnachweise bleiben erhalten.

> **Ergänzende Architektur-Pflichtliste:** [70 harmonisierte Sicherheits- und Architekturverbesserungen](#p0p1--70-harmonisierte-sicherheits--und-architekturverbesserungen) (H1.1–H10.7); mit F1–F6 und bestehenden P0-Aufgaben abgleichen.

Bestandsbasis: `a35fe89e2f85cf50106e2d23c8def0e07ed85e5a`. Ergänzt [Roadmap](PROTOCOL_ROADMAP.md), [Entscheidungen](OPEN_DECISIONS.md), [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md), [Pyramid-Spezifikation](02_SPEC_PYRAMID.md), [Economy](INPI_ECONOMY_ENGINE_V1.md), [ISBP](SUBBATCH_ARCHITECTURE_V1.md), [ISBP Performance](SUBBATCH_PERFORMANCE_PLAN_V1.md), [AI Economy](AI_ECONOMIC_OBSERVATORY_V1.md), [Matrix](IDEA_TRACEABILITY_MATRIX.md). Neuere Code-/Testnachweise werden weiterverwendet, nicht durch ältere Audit-Aussagen zurückgesetzt. Historische Nachweise bleiben unverändert.

## 1. Bestätigte Projektentscheidungen und Aktivierungsgrenzen

| Gegenstand | Verbindliche Zielrichtung | Noch nachzuweisen / entscheiden |
|---|---|---|
| Native Präzision | 18 Dezimalstellen; 1 INPI = 10^18 Basiseinheiten | SDK-Wide-Integer, tatsächlicher Bank-Denom-String, Metadaten, Power-Reduction und sämtliche Modulpfade |
| Mainnet | neue genehmigte Genesis, Wallet und Validator-Keys; alte Testchain erhalten | Genesis-Allokationen und Release-Zertifikat |
| Geldpolitik | 100 INPI Anfangsreward; 100 Mrd. kumulativer Brutto-Cap inkl. Genesis und Burns; kein Remint | exakter Emissionsordinal, Halving-Reihengrenze, Rundungsregel, atomare Integration |
| Verteilung | 45 Validator/Delegator, 13 Creator, 2 Rarity, 10 Chain Creator, 10 Community, 10 Humanity, 10 Burn | gedeckte Claims, Verteilung und Settlement testen |
| Humanity | 90% Hilfe / 10% zusätzlicher Burn bei endgültig genehmigter Abwicklung | keine Doppelabrechnung, keine zweite Emission |
| Pyramide | Genesis bleibt unveränderlich; Reihen, Slot-IDs und Pi-/Phi-Ziffernpositionen fortführen | Erweiterungscommitments, Datenverfügbarkeit und Normierung |
| Epochen | Epoche 1 nach Genesis; Epoche 2 nach erstem Halving am Abschluss einer Reihe; fortlaufend | exakte Zuordnung und Reihen-/Reward-Kalender gemeinsam spezifizieren |
| Rarity | bestehendes V1-Prinzip, Score >190, 2%-Pool, berechtigte Teilnehmer am Fundblock | qualifizierte Nachweise, Auszahlung, Sybil/MEV-Schutz und Budgetreste |
| Konsens | ein CometBFT-Konsens, keine Sub-Batch-Rewards oder eigene Sub-Batch-Finalität | getrennte kontrollierte SDK-Upgrades |
| AI | Lernen aus Evidenz, Simulation und begrenztes genehmigtes Treasury-Mandat als Ziel | unabhängig geprüfte Policy; keine realen autonomen Eigen-Token-Trades, keine Rechteausweitung |

18 ist die bestätigte Produktionspräzision; die alten 6-/9-stelligen Kandidaten sind keine Alternativen mehr für den nativen INPI-Standard. Historische 6er-Vergleichsrechnungen, Testfixtures und fremde Assets (z.B. USDC) nicht pauschal umschreiben. Die im Bestand diskutierten Namen inpi und uinpi müssen als tatsächlicher Base-Denom und Display-Denom eindeutig harmonisiert werden; keine stillschweigende Umbenennung. Kein automatischer Test-stake-zu-Mainnet-INPI-Anspruch.

## 2. P0.1 Native Unit Contract — BLOCKER (DEC-008)

- [ ] **1C** 18-stelliger Integer-Vertrag: 100 INPI = 10^20 units, 100 Mrd. INPI = 10^29 units. Beträge in SDK-kompatiblen breiten Ganzzahlen und JSON-Dezimalstrings; niemals float oder uint64 für Geld. Validierte Decimal-/Rundungsgrenzen für SDK-F1, IBC, CLI, Explorer und AI.
- [ ] Power-Reduction-Kandidat 10^18 (1 Power je ganzem INPI), alternativ feinere sichere Granularität nur nach Messung und Freigabe. Bei diesem Kandidaten Gesamtpower höchstens 10^11 am Cap, unter der CometBFT-Grenze (2^63-1)/8. Positive Kleinstdelegationen können zu Null-Power runden; Eintritt, Konzentration, Key-Rotation, Slashing und Set-Veränderungen testen. Nicht allein aus der Obergrenze auf SDK-Kompatibilität schließen.
- [ ] **1D** Separate Mainnet-Genesis mit endgültigem Base-Denom, Display INPI, Exponent 18, Supply-/Bonded-Pool-Abgleich und bewilligter Allokation. Keine Umrechnung alter Testguthaben. Migrationsstudien weiter zur Upgrade-Abnahme nutzen.
- [ ] Bestandsinventar: chain/scripts/native_migration_inventory.py, native_migration_plan.py, native_migration_modules.py, inpi_denom_drill.py, App-Defaults, Mint-/Bank-/Staking-/Distribution-/Slashing-/Gov-/IBC-/Feegrant-/Authz-Pfade, protobuf/REST/CLI und Wallet. Umrechnungsfaktor, opaque state, historische Rewards, Unbondings und F1-Verhältniswerte separat prüfen.

**Abnahme:** exakte 18er-Round-Trips, 0/1 unit, Cap, über Cap, Fehler/Overflow, 100-INPI-Reward, höchste plausible Stake-Konzentration, kleine Validatoren, Genesis-Export/Restore, SDK/Comet-Power-Gleichheit auf unabhängigen Nodes. 6/9 bleiben nur Vergleichshistorie, keine produktive Konfigurationswahl.

## 3. P0.2 PYRAMID FIRST — durchgängige Epochen und DEC-002 / 003 / 007 / 009

> [!IMPORTANT]
> **Nie Genesis neu schreiben, Slot-IDs zurücksetzen oder verbrauchte Fundrechte wiederverwenden.** Die mathematische Pyramide und die Ausgabeepochen sind unterschiedliche Zustandsgrößen; ihre Übergangsregel wird gemeinsam normiert.

### 3.1 Fortlaufende Reihen und Daten

Für globale 1-basierte Slot-ID s: Reihe r = isqrt(s-1)+1; Position p = s-(r-1)^2; Reihenbreite 2r-1; Reihenende s=r^2; Spiegelposition 2r-p; Achse p=r. Keine Floating-Point-Wurzeln, kein Modulo-Wrap. 0-basierte API-Indizes bleiben s-1. Genesis: Reihen 1–1000, Slots 1–1.000.000. Slot 1 bindet Ganzzahlziffern (3,1), alle weiteren die fortlaufenden Nachkommastellen in der bisherigen Ordnung. Reihe 1001 = Slots 1.000.001–1.002.001, 2001 Positionen; Ziffernfolge läuft lückenlos weiter. 1.000.000 ist das Ende des ursprünglichen Commitments, nicht zwangsläufig Ende der Reward-Epoche 1.

Neue vollständig geprüfte Reihen werden in getrennten Range-Commitments verankert; Manifest bindet Start-/End-Slot, Reihen, Pi-/Phi-Offsets, Root, Kodierungs-/Rarity-Version, Quellen-/Artefakthashes und Vorgängercommitment. Keine Änderung des original genesis_slot_root, keine neue Genesis bei Halving. Gleiche Leaf-Semantik wo kompatibel; abweichende Formate ausdrücklich versionieren. Große Datenmengen in geprüften Segmenten vorbereiten und unabhängig reproduzieren (Go/Python und unabhängige Ziffernquellen). Nicht darauf vertrauen, dass alle künftigen Pi-/Phi-Daten bereits verfügbar sind. Geometrie kann ohne verifizierte Ziffern fortlaufen; unbekannte Digits/Score = UNVERIFIED, niemals erfundene Rarity. Fehlende Erweiterungsdaten sperren betroffene Fund-/Claim-Funktionen, nicht MacroBlocks.

### 3.2 Vier bestätigte Lösungsrichtungen für Block/Slot

- [ ] **3A** Modell A als reine deterministische Referenz spezifizieren: Kandidat s=H-H0+1 für erste slot-tragende Höhe H0. Genesis-Datei/InitChain selbst ist keine Reward-TX und kein automatisch verbrauchter Slot. Ersten committed Block, Leerblock, Fehler, Mehrfachnachricht, Reward-Ordinal vs Blockhöhe, Restart, Überlauf und Upgrade eindeutig bestimmen.
- [ ] **3B** Creator-Claims separat autorisieren; (height, tx_index, msg_index) als kanonische Ausführungsordnung; kein Eigentum/Verbrauch durch Referenz, kein Double-Claim.
- [ ] **3C** Virtuelle Geometrie jenseits der Genesis mit fortlaufenden globalen IDs; 8192 Sub-Batch-Positionen bleiben unabhängig. Keine Sonderrechte für Mittelachse.
- [ ] **3D** Neue Pyramid-Range-/Epoch-Commitments mit separater Authentifizierung und veröffentlichten Testvektoren. Kein Keeper-/EndBlock-Wiring vor ADR-0003-Abnahme.

### 3.3 Epochen und Halving am Abschluss einer Reihe

Bestätigte Richtung: Genesis ist Ursprung; Epoche 1 ist erste Produktions-/Reward-Epoche nach Genesis mit 100 INPI, Epoche 2 nach erstem Halving mit 50, Epoche 3 mit 25 usw. Die Schreibweise der Reihen, Positionen, Slots und Ziffern wird niemals neu begonnen. Das bisherige Modell 95 Jahre bei 6 s Zielintervall = 499.320.000 Reward-Blöcke ist Referenz, kein exakter Kalenderzeit-Garant.

**Zwingender Konflikt:** 499.320.000 ist kein Quadrat und liegt mitten in Reihe 22.346. Der vorherige Reihenabschluss ist 22.345² = 499.299.025; der nächste Abschluss 22.346² = 499.343.716. Ein Halving exakt am alten Ordinal und zugleich am Reihenende geht bei 1 Slot pro Reward-Block nicht auf. Die gewünschte Reihenabschluss-Regel hat Vorrang als Entwicklungsziel; die exakte Grenzformel muss vor Aktivierung freigegeben werden.

Empfohlener prüfbarer Kandidat (keine bereits aktive Policy): bei linearer Zuordnung s=reward_ordinal, L=499320000, kumulative Sollgrenze k*L; tatsächliches Ende B_k=ceil_isqrt(k*L)^2, B_0=0. Abschlussblock gehört noch zur alten Epoche; B_k+1 ist erster Block der neuen Epoche. ceil_isqrt wird exakt ganzzahlig implementiert. Keine separate Rundung der jeweiligen Epochenlänge, keine rückwirkende Verschiebung. Reward = floor(100*10^18 / 2^(epoch-1)), begrenzt auf verbleibenden Brutto-Cap. Ist der tatsächliche Reward-/Slot-Bezug anders, müssen alle Grenzwerte neu abgeleitet werden. Wenn Cap erschöpft oder Reward null, läuft Chain ohne zusätzliche Emission weiter.

| Beispiel (Kandidat, linear 1:1) | Ende alter Epoche | Erster Block neuer Epoche | Alter / neuer Reward |
|---|---:|---:|---|
| Genesis-Commitment-Grenze | 1.000.000 | 1.000.001 | 100 / 100 (kein Halving) |
| Erste Halving-Grenze | 499.343.716 | 499.343.717 | 100 / 50 |
| Zweite Halving-Grenze | 998.686.404 | 998.686.405 | 50 / 25 |

Erste Grenzverschiebung = 23.716 Reward-Blöcke (39 h 31 min 36 s bei konstant 6 s), davon bis zum ersten Reihenende 2.371.600 INPI Brutto gegenüber einem Stopp bei der nominalen Grenze zusätzlich; im Vergleich bei gleicher späterer Blockhöhe ist der Nettoeffekt auf kumulierte **Bruttoemission** geringer (23.716 * (100-50) = 1.185.800 INPI). Alle bisherigen 4/20/250/1000-Jahre- und Cap-Berechnungen bleiben historische Referenzen des nicht reihenangepassten Modells. Neu berechnen, insbesondere Gesamtallokationen, Rundung, kumulierte Cap-Grenze und Langzeitdifferenz. Cap bleibt harte Obergrenze, keine zusätzliche Ausgabe um eine Reihe zu schließen.

```mermaid
flowchart TD
    G["Genesis: ursprünglicher Root, Reihen 1 bis 1000"] --> E1["Epoche 1: 100 INPI"]
    E1 --> R["Reihen und verifizierte Range-Commitments fortführen"]
    R --> B["Deterministischer Abschluss der Halving-Reihe"]
    B --> E2["Epoche 2: 50 INPI"]
    E2 --> R2["Nächste globale Reihe ohne Reset"]
    R2 --> E3["Epoche 3: 25 INPI nach nächstem Reihenabschluss"]
    R --> RP["Unveränderte Rarity V1"]
    R2 --> RP
    RP --> F["Fund und gedeckte Claims"]
```

- [ ] DEC-002/007/008 gemeinsam schließen: Start-/Leerblock-/Ordinal-Regeln, Reihenabschluss, Zeit vs Höhe, kumulativer Cap, Simulation 4/20/250/1000 Jahre und alle Off-by-one-Fälle.
- [ ] Keine Rarity-Abhängigkeit, die eine fehlende Ziffern-Datei zum Konsens-Halt macht; vorbereitete unabhängige Erweiterungsdaten und Datenverfügbarkeit abnehmen.
- [ ] Go/Python-Golden-Vectors für Reihe 1000/1001, 22.345/22.346/22.347, zweite Halving-Grenze, große IDs, Restart und nicht unterstützte Profile. Keine Änderung von Rarity V1 oder Genesis-Root durch diese Tests.

### 3.4 Rarity Reward Lifecycle — BLOCKER für wirtschaftliche Aktivierung

Bestehende lesende Version v1.0-axis-neutral, Schwelle strikt >190, unveränderte Feature- und Score-Gewichte, keine Achsenbonusrechte. 378 qualifizierende Genesis-Slots sind historisches Ergebnis, keine Quote für zukünftige Epochen. Derselbe Algorithmus gilt für vollständig verifizierte neue Reihen. Spiegel-/Nachbar-/Run-Features benötigen authentifizierten Kontext, auch über Segmentgrenzen; historische Genesis-Scores und abgeschlossene Fundentscheidungen dürfen durch neu verfügbare Nachbarziffern nicht rückwirkend geändert werden. Normative Rand-/Lookahead-Regel mit alten V1-Vektoren prüfen und in Manifest binden.

- [ ] **7A** Infinite Rarity Epochs: Epochen- und Range-Census unabhängig verifizieren; globale Fund-ID bindet Chain/Genesis, Epoch/Policy, Slot und referenzierten Fundblock; kein alter Slot als neuer Fund.
- [ ] **7B** Rarity Reserve Vault: ausschließlich 2% des autorisierten Bruttorewards (bei 100 INPI = 2, bei 50 = 1, bei 25 = 0,5). Guthaben aus ungenutzten/noch unverifizierten Bereichen bleibt zweckgebunden, auch bei Halving. Kein Remint, kein automatisches Umwidmen.
- [ ] **7C** Begrenzte Auszahlung aus tatsächlich vorhandenem und reserviertem Budget; erfolgreiche, gebührenzahlende authentifizierte Teilnehmer des qualifizierenden Fundblocks nach expliziter Policy. Gegen Bot-/Sybil-/Proposer-/MEV-Manipulation, künstliches Volumen, Gebührenrückfluss und mehrfaches Claiming testen. Bekannte Pi-/Phi-Slots sind vorhersagbar, keine Zufallslotterie. Auszahlungscap, Identitäts-/Gruppenregeln, Gas-/Fee-Kriterien und Fenster noch festlegen.
- [ ] **7D** Ablauf/Restbudget: unbeanspruchte Reservierungen nach eindeutig definierter Frist zurück in Rarity Reserve, nicht erneut als Bruttoemission. Keine rückwirkenden Eigentums- oder Auszahlungseffekte. Endgültige Claims und offene Verbindlichkeiten bleiben nachvollziehbar.
- [ ] Atomare Invarianten: Anfangsreserve + Zuweisungen - endgültige Auszahlungen = Endreserve; reservations <= balance; ein Fund/Claim nur einmal; kein negativ verfügbarer Bestand. Halving darf ältere finanzierte Ansprüche nicht entwerten. Fehlende Nachweise oder Limits führen zur Nicht-Auszahlung, nicht zum Block-Halt.

## 4. P0.3 Atomic Monetary Engine — BLOCKER

- [ ] **2D** Shadow Economy mit exaktem 18er-Referenzmodell, dokumentierter Test-stake-Abgrenzung, neuen Reihen-/Halving-Vektoren und unabhängiger Nachrechnung.
- [ ] **2A** Einen einzigen nativen Mint-Pfad mit vorhandenem SDK x/mint integrieren bzw. kontrolliert ersetzen; Standardinflation deaktivieren, niemals parallele INPI-Emission. Reward-Ordinal, versionierte Policy und historischer kumulativer Bruttozähler persistieren.
- [ ] **2B** Atomare Bank-/Distribution-/Creator-/Rarity-/Community-/Humanity-Buchung und Burn; getrennte finanzierte Modulaccounts, definierte Rechte, F1-Rewards ohne doppelte Validator-/Delegator-Auszahlung; scheitert eine Teilbuchung, keine halbe Verteilung.
- [ ] **2C** Monetary Conservation Guard: Genesis plus kumulativer Mint <= 100 Mrd.; native Bank-Supply = Brutto minus alle autorisierten Burns (IBC-Escrow nur einmal; fremde Assets separat). Reward, Gebühren, Claims, unclaimed liabilities und Burn-Rest getrennt. Ganzzahlige Split-/Restregel versionieren, insbesondere extrem kleine Rewards. Keine doppelte Zählung und keine Burn-Reöffnung des Caps.

```mermaid
flowchart TD
    U["18er Native Unit Contract"] --> M["Ein Mint-Pfad"]
    E["Reihen- und Reward-Ordinal"] --> M
    M --> C["Cap und Rundungsprüfung"]
    C --> V["45% Validator / Delegator"]
    C --> R["13% Creator + 2% Rarity"]
    C --> T["10% Chain Creator + 10% Community"]
    C --> H["10% Humanity"]
    C --> B["10% regulärer Burn"]
    H --> S["Genehmigtes Settlement 90/10"]
    S --> B
    V --> A["Atomare Supply- und Claims-Invarianten"]
    R --> A
    T --> A
    B --> A
```

## 5. P0.4 Authenticated Chain Proof / Trust (vier Lösungen)

- [ ] **4A** Genesis Trust Certificate: Chain-ID, Genesis-Dateihash, Pyramid-Root, initialer Validatorensatz, Build- und Protokollversion, unabhängige Veröffentlichung/Pins.
- [ ] **4B** Native Light Client: authentifizierter Trust-Anchor, Validator-Set-Transitions, Trusting-Period, H/H+1 DataHash/LastResultsHash/AppHash, Commit und Ergebnisbeweise. Selbst mitgelieferte Sets allein genügen nicht. Event-Attribute nicht mit deterministisch gebundenen TX-Codes verwechseln.
- [ ] **4C** Independent Witness Network mit separaten Schlüsseln, Rotation, Quellen und Konfliktprüfung; kein Guardian-Vetorecht über Konsens oder Vermögen.
- [ ] **4D** Externe Bitcoin-/Ethereum-Anker optional nach vollständigen Inklusions-/Finalitäts-/Trust-Proofs, Kosten und Ausfallmodell. Kein externer Broadcast oder Schlüsselzugriff durch diesen Plan.

## 6. P0.5 Upgrade Certification und Konsensparameter (acht Lösungen)

- [ ] **6A** Versionierte SDK-Upgrade-Handler, Store-Versionen, deterministische Migration, bekannte Aktivierungshöhe, unveränderte Historie.
- [ ] **6B** Digital Twin: isolierte Kopie/Restore, echte alte und neue Binaries, Export-/State-/AppHash-/Signaturvergleich; keine Testschlüssel auf Produktionsnode.
- [ ] **6C** Release-Zertifikat mit Quellcommit, reproduzierbarem Binary, Genesis-/Config-Hash, aktivierten Entscheidungen, Migrationsvektoren und Abnahme.
- [ ] **6D** Failure Drill: falsche Version, verspätete Validatoren, Fehler vor Commit, Recovery und korrigierendes Upgrade; kein Rollback bereits finalisierter Blöcke.
- [ ] **13A** Consensus Parameter Manifest: Blockbytes/Gas, Evidence, Zeiten, Validator-Power, Upgrade- und ABCI-Versionen.
- [ ] **13B** Semantic Safety Guard vor Freigabe: gültige SDK-/Comet-Grenzen, Ressourcenlimits, Quorum, Wechselwirkungen und Ablehnung inkonsistenter Konfiguration.
- [ ] **13C** Historische Parameter an tatsächliche Höhen und authentifizierte State-/Header-Nachweise binden.
- [ ] **13D** Isoliertes Adversarial Lab: Überlast, Grenzwerte, Netzwerkausfälle, fehlerhafte Konfiguration, nichtdeterministische Eingaben; kein aktiver Lastangriff auf Betreiber-Node.

## 7. P1.1 Skalierung, State Sync und Archive (acht Lösungen)

- [ ] **8A** Segmented Event Journal: begrenzter Append-Check mit signierten/authentifizierten Segment-Checkpoints, fortlaufenden Indizes und expliziter Lückenprüfung; periodischer unabhängiger Full-Audit statt vollständigem Replay bei jedem Append.
- [ ] **8B** Rekursive Commitments über abgeschlossene Segmente, Proofs, kanonische Kodierung, Datenverfügbarkeit; unveränderliche Originalbeweise.
- [ ] **8C** Indexed Creator State: pro Creator/Projekt/Asset/Revision eigene KV-Datensätze, bounded Pagination, Owner-/Slot-Indizes, (height,tx,msg) Ereignisschlüssel; keine Gesamt-JSON-Rewrites im Produktionspfad.
- [ ] **8D** Hot/Warm/Cold-Speicher: vorhandenes SQLite-/PostgreSQL-/portables Journal und ISBP-Archive weiterentwickeln; getrennte Backends, identische logische Evidenz; keine Datenlöschung ohne bewiesene Verfügbarkeit. 4/20/250-Jahre-Lastmodelle gegen Messdaten prüfen.
- [ ] **9A** Echter CometBFT State Sync auf frischem nicht-signierendem Node über unabhängig gepinnten Trust-Anchor, Chunk-/Snapshot-Verifikation und anschließende Live-Synchronisation.
- [ ] **9B** Snapshot Registry mit Höhe, AppHash, Format, Binary, Größe, Prüfsummen, Anbieter und Ablauf-/Trust-Regel.
- [ ] **9C** Unabhängige Archive: mehrere Betreiber/Ausfallbereiche, Originalblöcke, Commit/Validator-Sets, Ergebnisse, Decoder, Manifeste, Restore. Root-only ist kein Datenarchiv. Historische Krypto-/Formatmigration vorbereiten.
- [ ] **9D** Recovery Certification: wiederholter Restore, unabhängige Signatur-/State-Proofs, Ausfall/Manipulation/fehlende Segmente, eindeutige Vertrauensgrenzen.

1.000 Block Checkpoint, 10.000 Block Journal-Segment, 100.000 Block Snapshot sind reine Benchmark-Kandidaten; bestehende Tests mit anderen Segmentgrößen bleiben gültig. Aktive Parameter erst aus Kosten-/Latenz-/Recovery-Messung freigeben. Bereits vorhandene portable Journals, PostgreSQL-Rollback, Fragment-CID- und Checkpoint-Tests aus main als Belege übernehmen, keine Wiederimplementierung.

## 8. P1.2 Unabhängige Validatoren (vier Lösungen)

- [ ] **5A** Persönlicher Linux-VPS zunächst als nicht-signierender Full Node; verifizierte Synchronisation, Backups, Monitoring und kontrollierte Schlüsselübergabe. Niemals denselben Konsensschlüssel parallel betreiben.
- [ ] **5B** Vier tatsächlich unabhängige Server/Betreiber/Ausfallbereiche mit getrennten Schlüsseln, gewichteter Ausfall- und Quorum-Matrix, WAN-Latenz, Restart und AppHash-Replay.
- [ ] **5C** Community Validator Program mit klaren Betriebs-, Eintritts-, Konzentrations- und Governance-Regeln, keine doppelte Nutzung von Citizen-Lock und Validator-Stake.
- [ ] **5D** Sentry/Remote-Signer mit Schlüsseltrennung, Double-Sign-Schutz, eingeschränktem RPC und Recovery. Offline Operator-Wallet, separater Reward-Empfänger optional. Keine Mainnet-Secrets in Git.

## 9. P1.3 Vollständige Creator-Funktionskette (Querschnitt)

- [ ] Native Wallet -> Citizen-Escrow -> qualifizierter Claim -> Registry/Passport -> Tokenfactory -> finanzierte Rewards. Bestehende DEC-010/011/013 und Creator-Policy nicht stillschweigend entscheiden; Gebühren, Vesting, Volumenquelle, Wash-Trading-Schutz, Ownership und Transferregeln normieren.
- [ ] Signierte SDK-Messages, bank-backed atomare Abrechnung, Replay-/Expiry-/Rollback-Schutz, Rollen, Indexe und Upgrade/Recovery auf mehreren Nodes. Keine neuen konkurrierenden Bank- oder Mint-Pfade.

## 10. P2.1 Exchange und externe Liquidität (vier Lösungen)

- [ ] **10A** Native INPI/Test-USDC AMM: integer x*y=k, Gebühren, LP-Anteile, Slippage, Deadline, atomare Settlement-/Rundungs-/Reserveinvarianten und Angriffstests.
- [ ] **10B** Verifizierte IBC-USDC-Herkunft, Denom-Trace, Gegenstellenvertrauen, Escrow/Voucher, Ack/Timeout/Return. Echte USDC extern finanziert; INPI-Mint erzeugt keine USDC. Keine angenommene Circle-Unterstützung.
- [ ] **10C** Externes DEX-Gateway erst nach geprüfter Gegenstelle und IBC-Route; sichere Vermögensgrenzen, kein unautorisierter Transfer.
- [ ] **10D** Liquidity Growth Vault: genehmigte vorhandene Mittel, gesperrte Genesis-LP-Rechte, getrennte Budgets und transparente LP-Verteilung. Keine Preisstützungs-/Wash-Trading-Strategie, kein Zugriff auf fremdes Vermögen.

## 11. P2.2 AI Evidence und Digital Twin / P2.3 Treasury (vier Lösungen)

- [ ] **11A** Evidence Admission: verifizierte Quellen, Höhen/Hashes, synthetic/testchain/mainnet getrennt, Datengaps, Counter-Mind, Holdout, Revision und Human Review; vorhandene AI-Adapter und Memory Pyramid verwenden, keine zweite Knowledge Engine.
- [ ] **11B** Economic Digital Twin: drei Szenarien schlecht/normal/super, 30/365 Tage und 4/20/250 Jahre; Emission, Nachfrage, Slippage, Reserven, Deckung, Fees, Recovery, Rarity-Epochen und reale Messwerte vergleichen. Neue Halving-Regel separat versionieren, keine stillen Änderungen historischer Simulationen.
- [ ] **11C** Paper Trading mit ausschließlich simulierten Testbeständen: Buy/Sell/Hold/LP/Burn/Abstain, externe Finanzierung, Kosten, Depeg, Risiko, Interessenkonflikte, unabhängige Holdout-Auswertung. Keine Optimierung für KI-Eigenvermögen, Tokenpreis oder künstliches Volumen.
- [ ] **11D** Governed AI Treasury: separate genehmigte Budgets für legitime Zwecke, keine eigene Mint-/Admin-/Signer-Berechtigung; reale Operationen nur nach ausdrücklichem menschlichem Mandat, unabhängiger Prüfung, Rechts-/Sicherheitsfreigabe und durch getrennten autorisierten Signer. Eigen-Token-Handel im Pilot gesperrt; keine automatischen eigenen INPI-Käufe/-Verkäufe, keine Kursstützung. Burn eigener Mittel nur mit separatem menschlichem Beschluss. Allowlist, kumulierte Limits, Nonce/Replay, Ablauf, Widerruf, Notstopp und atomare Deckungsprüfung. Keine KI-Selbstvergütung, Ressourcen-/Rechteausweitung, keine fremden LP-/Stake-/Humanity-/Learning-Mittel. 63/37 Projektgovernance bleibt getrennt von BFT; initial 0 AI-Konsenspower, <1/3 mit Reserve als Sicherheitsgrenze.

## 12. P0 laufend / P3 Release — Dokumentation (vier Lösungen)

- [ ] **12A** Idea Evidence Registry: bestehende IDs, Codepfade, Tests, Commit, CI, Betreiberprotokoll und getrennte Abnahmestufe.
- [ ] **12B** Automated Documentation Auditor: bestehendes documentation_audit.py erweitern, 18er-Regeln, Rarity-/Epoch-Widersprüche und veraltete Nachweise erkennen; historische Fixtures und gepinnte Prüfreferenzen nicht umschreiben.
- [ ] **12C** AI Repository Observer: verifizierte Diff-/Testauswertung, Vorschläge und menschliche Review; keine automatischen Freigaben.
- [ ] **12D** Mainnet Release Certificate: Abnahme pro aktivierter Funktion, unabhängige Tests/Audit, Safety-Manifest, native Geldpolitik, Upgrade/Recovery, Betreiber/Wallet/Key-Plan. Nicht aktivierte optionale Module ausdrücklich deaktiviert, keine stillen Rechte.

Statusmodell S0 Konzept / S1 Spezifikation / S2 Code / S3 Unit-Test / S4 Integration / S5 unabhängiges Testnetz / S6 Audit / S7 aktivierte Produktion. Eine CI allein bedeutet nicht S7. Bestehende Teilnachweise nicht löschen; jede neue Abnahme mit konkretem Commit dokumentieren.

## 13. Priorität und Abhängigkeiten

| Phase | Pflichtarbeit | Release-Grenze |
|---|---|---|
| P0.1 | Native Unit Contract | Vor produktiver nativer Bank-/Stake-Migration |
| P0.2 | DEC-002, Rarity, Halving-Reihenende | Vor produktiver Slot-/Rarity-/Emissionsaktivierung |
| P0.3 | Atomic Monetary Engine | Vor produktiven INPI-Claims |
| P0.4 | Trust Anchor und Light Client | Vor öffentlichem Proof-/State-Sync-Vertrauen |
| P0.5 | Upgrade und Parameter-Sicherheit | Vor öffentlichem Testnet / jedem State-Upgrade |
| P1.1 | Segmentierung und State Sync | Vor öffentlicher Skalierung |
| P1.2 | Unabhängige Validatoren | Vor Mainnet |
| P1.3 | Native Creator-Funktionskette | Vor produktiven Creator-/Tokenfactory-Rechten |
| P2.1 | AMM / USDC / LP | Vor Echtgeld-Exchange |
| P2.2 | Evidence / Digital Twin | Vor wirtschaftlichen KI-Empfehlungen auf Live-Daten |
| P2.3 | Treasury Sandbox | Vor jedem echten Treasury-Mandat |
| P3 | Öffentliches Testnet, externe Prüfung, Mainnet-Release | Keine ungeklärten kritischen Findings |

```mermaid
flowchart TD
    P["Native Einheiten / 18 Stellen"] --> M["Atomare Emission"]
    G["Pyramid Epochen / Rarity"] --> M
    T["Trust / Upgrade / Parameter"] --> S["State Sync / unabhängige Validatoren"]
    M --> C["Citizen / Creator / Tokenfactory"]
    C --> D["AMM / IBC-Testassets"]
    T --> A["AI Evidence und Simulation"]
    D --> R["Release Gates"]
    S --> R
    A --> R
    R --> X["Öffentliches Testnet / Audit / genehmigtes Mainnet"]
```

## 14. VERBINDLICHE ARBEITSREGEL — NICHT ÜBERSPRINGEN

Vor jedem neuen Entwicklungsbatch main und Betreiberprotokoll abgleichen; diese Pflichtliste, OPEN_DECISIONS und PROTOCOL_ROADMAP zuerst prüfen. Bestehende IDs beibehalten, insbesondere 020–053, 171, 212, 260, 268, 351–391, 395–399, 402–427, sowie passende AIC-/Governance-IDs nach tatsächlicher Matrixprüfung. Keine neuen kanonischen Nummern aus diesem Plan ableiten. Kein doppeltes Implementieren bereits belegter Funktionen. P0-Blocker vor optionalen Features bearbeiten; unabhängige Arbeiten dürfen parallel erfolgen. Keine Freigabe betroffener produktiver Funktionen ohne zugehörige Gates. Alle Kästchen sind neue Abnahmekriterien, keine Behauptung, dass alle Teilfunktionen fehlen.

Implementierung unter chain/, Spezifikationen unter docs/, nur Git main, keine Force-Pushes. Tests/Vet/Build/Mod Verify/Docs-Audit, unabhängige Tests und Mac-Git-Abgleich dokumentieren. Laufende Testchain nicht stoppen, resetten oder neu initialisieren. Keine echten Vermögensbewegungen, Konsensänderung, Aktivierung oder Schlüsselgenerierung durch die Dokumentation selbst.

**Nächster Batch: Native Unit Contract (18), Reihen-/Halving-Grenzvertrag und Rarity-Lifecycle als zusammenhängende Integer-Referenz, Golden Vectors und negative Tests; parallel verifizierten Trust-Anchor und vorhandene Archive abnehmen.** Erst nach bestandenen Nachweisen konkrete ADR-/DEC-Aktivierungsfreigabe.

## P0 development evidence — native/row/rarity candidate

New code under chain/scripts/native_row_economy.py, pyramid_range_study.py,
monetary_shadow.py and chain/offchain/monetary. Exact 18-decimal amounts,
cap, integer power projection, row-boundary candidate and independent Go/
Python monetary vectors. Complete-row extension commitments use original
leaf encoding and a predecessor/pin, with supplied digit bytes only; no
authentication of future Pi/Phi sources or production commitment registry.
Rarity row score is a separate reference of existing same-row V1 features;
no historical score or Genesis root changed. Shadow uses existing ledger
and largest-remainder lexical tie split, ordinal=slot candidate, 2% pool,
unique funded reservations, group dedup, expiry/claim and Humanity settlement.
One pinned range inventory per study, bounded synthetic inputs; no signer,
real funds, eligibility proof, SDK wiring, state sync, activation or final
policy approval. All P0 acceptance boxes remain open pending independent
cross-checks, actual SDK integration and operator review.

Additional cross-check: Python exports actual Genesis rows 1, 2, 1000 and
synthetic complete extension rows 1001, 1002, with row roots and sampled
scores. Go uses existing Merkle and rarity functions to compare; the
artificial prefix used for same-row Go access is not a canonical sequence.
Missing extension inventory yields UNVERIFIED, and shadow constructor
rejects non-18 precision. A 195-point synthetic interior find is used,
not a claim about actual Pi/Phi beyond Genesis. CI and operator tests open.

Additional bounded cursor study: independently pinned prior cursor plus
new manifest pin permits contiguous segment-by-segment extension without
replaying all prior bytes, but does not authenticate the prior cursor or
supply a persistent consensus registry. Genesis scoring recomputes the
original root using canonical artifacts; extension reservations still use
one pinned bounded inventory per Shadow instance. SDK Coin JSON/wide-int
roundtrip tests cover 0, 1, unit, reward and cap, not actual staking/F1
configuration. Existing Python CI 50916877663 passed before this follow-up;
new CI and local acceptance still required. No P0 checklist closure.

## P0 SDK laboratory — follow-up evidence

Local 9b83bd1 acceptance: independent Go/Python vectors, SDK Coin wide
amounts, master fingerprint fix, full Go/Vet/Build/Mod Verify succeeded;
CI 50917398169 and 50917398284 SUCCESS. Local master pin
f8994a67676e86612728035b9b3479f18ffaf2a37720b2c175c52d92462a06d6.
New test-only SDK bank laboratory (chain/app/native_monetary_test.go) uses
nativefixture denomination in a disposable app and existing SDK mint/gov
module permissions solely in the test. Candidate issuance, burns, separate
bucket addresses, reservation and terminal fund records, expiry, Humanity,
late burn failure and application DB restore/replay are covered by the
fixture. No production mint authority, no signer/participant authentication,
no EndBlock wiring or actual native staking/F1 conversion. New test results
pending; P0 boxes remain open.

Persistent local registry candidate range_registry.py: append-only SQLite
complete-row manifests, source assertion records, exact digit bytes, fixed
width global slot keys, transactional re-read, external cursor pins, full
bounded replay, historic score lookup and missing-range fail-closed result.
Two source labels must agree on bytes and use distinct evidence hashes;
this is not independently authenticated source ownership or actual new
Pi/Phi generation. Bounded 1000 segments/32 MiB logical replay; no SDK
Range Keeper yet. genesis_trust.py re-verifies existing checkpoint bytes
and binds signed header, successor AppHash, validator-set hashes, pinned
master and compiled profile (current reviewed build, not historical binary).
Optional independently retained validator-set pin is compared, but no
trusted light-client transition, independent trust or release authorized.
New CI/local tests pending. No new idea IDs or checklist closures.

Additional SDK fixture cases: partial 101-unit final issuance, actual bank
burn and Humanity burn after cap, zero remint, persistent pending synthetic
fund at first row boundary, DB restart, 50-INPI next ordinal and one-time
claim. Boundary eligibility is synthetic; Genesis claims use existing
canonical V1 score. Intermediate ff76aff Go test/Vet/Build and repository
CI passed before newer commits cancelled its remaining integration steps.
Latest full CI still required; no production activation.

Canonical extension pipeline: chain/scripts/canonical_digits.py computes
actual decimal prefixes using GMP integer Chudnovsky binary splitting,
alternating partial-sum bounds, integer sqrt bounds for Pi and exact Phi
isqrt. Cross-check mpmath at guard precision, including the entire archived
Genesis prefix (also the extra unused decimal), and recompute original root.
Complete new rows use existing range registry and V1 census. Distinct
implementations may share formulae/GMP; not independent external source
identities. Full million-digit test in CI; bounded to rows 1001–1048.
Original artifacts remain untouched. No canonical on-chain commitment or
reward rights activated. Previous cd0d034 both CI passed (50921376351,
50921376101); latest local operator acceptance not yet supplied.

Native denomination rehearsal --wide: separate disposable uinpi base
candidate, inpi display exponent 18, 3-INPI allocation, 1-INPI self bond,
1/2-INPI governance deposit candidates, real bank metadata, pool, stake,
validator power and F1 outstanding/commission reads. Default SDK reduction
remains 10^6; 1 INPI would have power 10^12 and cap is unsafe at that
reduction. Does not change global SDK config or test a 10^18 reduction,
actual F1 withdrawal or final native denom. New CI pending.

Non-wired SDK Monetary Keeper candidate chain/x/monetary/keeper: own
module-account permission plan (minter/burner only on monetary account,
none on six buckets), explicit config persisted, single ordinal per
candidate eligible block, cache atomicity, bank supply and bucket deltas,
reopen and cap tests. Its isolated fake Bank port uses the same SDK
multistore; actual BankKeeper integration remains in the previous app
laboratory. No new app registration or account permissions. Emission only;
additional burn/claim settlement integration deliberately not enabled.
chain/x/monetary/eligibility binds signed receipts to exact fund context,
verified rarity and committed transaction resolver, success, actual paid
fee, single signer, one owner/tx/index per batch. Resolver must be backed
by authenticated committed execution; synthetic test resolver is not that
implementation. No Sybil identity proof, real payout or consensus change.

Adjacent trust laboratory: checkpointverify --adjacent verifies every
consecutive signed header (bounded 129 headers), explicit trusted block
hash, validator-set hash transitions, last block/commit links, monotonic
time, explicit verification time and max 14-day candidate trusting period.
Existing real signed checkpoint drill adds anchor, repeated height and
expired trust negative cases. adjacent_trust.py re-verifies saved
checkpoint before optional 32 historical additional headers; no skipping,
independent trust, adversarial validator-set transition drill or actual
snapshot download/SDK state-sync yet. All P0 acceptance boxes open.

Actual network snapshot drill candidate: chain/scripts/state_sync_drill.py
uses fresh temporary homes, one disposable validator, one separate RPC
witness and a third non-signing state-sync follower. Snapshot interval 10,
explicit H20 trust hash checked on both RPCs, Comet state-sync config,
requires actual Snapshot restored log marker and truncated block history,
compares resulting SDK AppHash at H with both witnesses' H+1 and runs
Pyramid HTTP proof checks. Two RPCs in one synthetic operator environment
are not independent external trust. Added dedicated Go-CI step; actual
execution outcome pending. No production config or home arguments.

State-sync blocker: first full CI follower timed out (50990715336).
Explicit snapshot provider flags, preflight chunk presence and two peer
addresses added, plus safe startup diagnostics. These changes are a
candidate fix, not a confirmed root cause or passing state-sync test.

Next P0: test-only Go overlay p0_sdk_overlay.py installs proposed actual
module accounts and a no-op SDK MintFn, removes legacy mint permission
and blocks ordinary sends to new vault accounts. Tagged test sets actual
SDK process-global DefaultPowerReduction=10^18 and default denom uinpi,
checks real BankKeeper emission, one-unit/large power, actual delegation,
F1 allocation/withdrawal and slash, paid signed bank tx, persistent
admission replay after DB reopen. No changes to tracked production App
configuration. Explicit privileged emission call (not a registered hook),
ABCI block hash and ordinal mapping are fixtures; no real Comet proof or
Sybil protection. Unaccounted slash must fail the emission invariant;
unified burn accounting and full replacement hook remain open. CI pending.

Canonical SDK range store candidate chain/x/pyramid/rangestore: exact
Python manifest pin, complete-row geometry, existing Merkle encoding,
immutable predecessor, atomic append, indexed historic rows with byte
availability and full bounded segment re-verification. Real Python
canonical vectors for rows 1001–1002 are passed to Go CI; all 4004 V1
scores/histogram and qualifying IDs compared, not just sample scores.
Rarity complete-row helper reuses existing feature functions without
allocating global prefix. SDK multistore disk reopen and negative tests.
Approved manifest pin is an explicit trusted input, not a proof of source
identity. No live module registration, state-proof or reward authority.

CI c823ac9: Go tests/Vet/Build and tagged SDK fixture through native
reduction, bank issuance and signed admission succeeded; F1 payout
assertion failed at same starting height. Fixed by committing delegation
before reward allocation and withdrawal. Workflow range command was
malformed in df7861e; restored exact Go run filter and separate vet step.
New CI required. Snapshot retry remains unverified.

CI 3c93fae: repository-checks 50995031934 SUCCESS; go-ci 50995031632
passed all Go tests, actual native overlay (including F1 and slash), and
all 4004 canonical range V1 cross-checks (root e64b61dee6b6b181ac270205e3f5f3809deb6799a6d4f7b340c1c03d7455ed2e;
qualifying slots 1002499 and 1003507). Snapshot follower still timed out
in discovery despite chunks on both providers (heights 20 and 10).
CometBFT 0.40.1 default AllowDuplicateIP=false blocks same-IP peers;
explicit loopback-only test configuration and peer evidence added.
Candidate monetary accounting now separates policy burn and external
staking burn, exact same-cache supply delta and persistent replay ID.
Actual current-height SDK slash fixture executes through adapter, then
emission resumes; cap-near test rejects mismatch and remint. Historical
unbonding/redelegation burns not covered, no automatic slashing hook or
production migration. New CI pending; no P0 production boxes closed.

Next isolated integration: temporary Go overlay now supplies a real SDK
MintFn callback to the candidate keeper for every block from height 2;
legacy mint permission remains absent. Test initializes at height 1,
verifies exactly one emission per empty or transaction block, atomic
current-height slash accounting and post-reopen next-block AppHash
identity. Store key is injected only via test AppOptions. No production
app.go or app_config.go edit, no production authority or height mapping
approval. Actual hook and restart CI pending.

Unified burn/vault follow-up: private shared accounting path with global
operation replay key, direct privileged voluntary, Humanity 90/10, and
approved gov/fee-account burns. Actual isolated SDK overlay exercises
all four paths plus current-height slash. No automatic fee/deposit
forfeiture rules or public message authorization. Native Rarity vault
uses signed admission in same cache as fully funded equal-share reserve,
exact height/ordinal/slot binding, one permanent fund per slot, fixed
recipient claims and expiry. Candidate policy budget/minimum/expiry
remain privileged inputs, resolver authentication still required. New
CI pending. c556da9 passed tagged MintFn and State-Sync steps;
full cold-restore workflow still pending at observation.

Block receipt candidate authentic_receipts.py reuses full externally pinned
checkpoint verification (signed header linkage, DataHash and LastResultsHash)
and emits exact block/tx index/hash/code records, not fee or signer claims.
Real disposable 20-transaction drill cross-checks 10 success/10 failure.
Range proof candidate uses same Merkle domains, pinned manifest and local
segment index, full byte re-verification and historical slot proofs. Read-only
unregistered HTTP handler has bounded work and explicit non-authenticated
score/chain/economic rights; score requires row evidence beyond membership.
Rarity vault negative tests use synthetic resolver, including rollback after
admission, equal shares, fixed recipient, expiry, no reserve reuse. Actual
native multivalidator economics and public Msg authorization not yet done.

Native network laboratory candidate: native_network_drill.py builds a
short-lived Go overlay binary guarded by four exact temporary homes and
one random native-test chain ID. Uses actual 10^18 reduction and uinpi,
new module accounts and replacement MintFn, initializes ledger in block 1,
issues from height 2. Four signing validators with 100 power each; compare
all historical bank balances/supply, six reserves and header AppHashes
against exact Python model; one-validator outage and restart, signed
checkpoint verification. No operator arguments, no production binary,
no registered public payout/claim handlers. New CI execution pending.
Previous c556da9 complete Go/Repository workflows SUCCESS (50998061118,
50998061147) including real snapshot and cold restore; two loopback
provider connections confirmed. Later b139121 repository checks and Go
unit, canonical range vectors, vet, build and actual overlay including
voluntary/Humanity/gov/fee burns passed; later Go steps pending at check.

Native network preflight uses SDK wide integer parser for allocation,
not uint64 height parser. Range HTTP response includes complete manifest
with uint64 fields as canonical decimal strings; reconstruct original
integer manifest before hashing. Tests reject method/duplicate/malformed
query, unverified slot and validate full manifest response. No route
registration or independent trust bootstrap. New CI pending.

65cb957 full Go and repository CI SUCCESS (51000900913,51000900902),
including four native validators, actual SDK reserve reconciliation,
outage/restart and signed checkpoint. Real archive receipts: 20 tx, 10
success, 10 failure. Next candidate ObserveBankSend decodes actual SDK
single-signer MsgSend and fee payer, rejects grants/multiple tx or msgs,
checks both balance deltas and committed success. Trusted before/after
snapshots and execution result are still caller inputs; no AppHash proof
or general ante-handler witness. Isolated tagged test derives receipt
from actual decoded signed transfer and bank reads; synthetic fund hash
remains. AllocateValidatorReward routes exact current ordinal 45% share
from funded reserve to SDK distribution with atomic F1 callback, replay
key and balance invariants. Test uses actual single-validator F1 allocation
and withdrawal. Multivalidator vote allocation policy and hooks not wired.
New CI pending; no production gate closure.

Local range observer now replays external pinned SQLite cursor within one
read transaction, derives full historical manifest/path/score, labels
source method and missing slots. Explorer rarity page GET endpoint opt-in
via explicit --range-database and --range-pin; no live registration. AI
range-observation CLI reads same archive, never mutates learning or reward.
Negative route/pin tests use synthetic fixture; real digits via existing
canonical_digits pipeline. No automatic archive selection.

Materialized migration draft native_migration_draft.py explicitly transforms
a deep copy of known bank, staking, mint, distribution and governance
fields. uinpi target, exponent 18, exact integer/decimal conversions,
unchanged delegation shares/historical reward ratios, source owner and
pool reconciliation, preserved Pyramid. Two scenarios 10^12 (assumed
6-decimal legacy precision; preserves 10^6 -> 10^18 validator power) and
10^18 (assumes old units whole tokens; power changes). Neither is approved.
Actual disposable SDK export drill now constructs both in-memory copies;
no runnable Genesis or SDK import/migration claim. Opaque state, historical
gross issuance, F1 rounding and same-chain index conversion still blocked.
production_upgrade_review.py binds exact source/master/draft/package/spec
pins and target binary bytes, recomputes draft, future height, predecessor
revision; all execution, recovery and governance gates remain blocked.
New CI tests include tampering and source identity, no live writes.

403be01 completed both full CI workflows (51003304616 and 51003304696),
including native four-validator network, real state draft and F1 fixture.
New candidate SplitCommitRewards consumes SDK finalized previous votes,
requires >2/3 commit power, rejects duplicate/unknown votes, excludes nil
and absent votes, exact largest-remainder base-unit split and canonical
address tie-break. In guarded native network overlay the current ordinal
emission and F1 allocation run in a common cache. Network checks funded
F1 outstanding liabilities and zero validator reserve, outage/restart.
Candidate timing is previous decided commit eligibility for current ordinal;
not a final policy decision. Production app unchanged. CI pending.

Range-state candidate verifies actual SDK IAVL + multistore membership
for row index and complete segment against successor signed header AppHash
(checkpointverify --range expected-successor-hash). Recompute manifest,
all bytes and row score. Guarded network overlay admits actual independently
cross-checked canonical extension 1000001–1004004 only in fixture block 1.
Historical ABCI proof query and successor signed commit from native network
before and after restart, tampered value/wrong anchor rejected. Caller
must retain trusted successor hash; no independent chain trust or production
range registration. CI pending.

Native SDK import rehearsal candidate: actual existing disposable cold
restore export copied and materialized using 10^12 factor (assumed prior
six decimals; not approval), new chain ID, isolated guarded overlay binary
with 10^18 reduction and legacy mint paused. Validates Genesis, signs
successor blocks, checks every owner's balances for all exported denoms,
native supply, pool, voting power, Pyramid HTTP, re-export bank identity.
Only copies synthetic stopped validator identity with signing state, not
operator keys. This is a new-chain import, not same-chain in-place upgrade;
F1 withdrawal after import, opaque modules, gross history and governance
remain blocked. Full range KV membership unit test includes wrong root,
wrong store, changed bytes. CI pending.

Rarity lifecycle tagged SDK test now advances real ordinals consecutively
through first actual qualifying Genesis slot 108 (height 109 at start 2),
executes real signed paid MsgSend, binds explicit ABCI fixture hash to
predecessor AppHash and Tx, uses actual balance observations and signed
receipt, reserves only at following height, pays fixed owner from existing
2-INPI reserve, rejects replay and checks unchanged supply. ABCI hash is
not a network consensus header. Native four-validator overlay additionally
executes real paid SDK bank transfer, verifies sole Tx inclusion/code
against actual signed H/H+1 via checkpointverify --single-tx, checks both
historical SDK balance deltas. Bank balance proofs not yet verified;
network itself does not yet execute Rarity payout or external burn beyond
regular emission burn. No public claim message or production authority.
New CI pending; do not mark production gates closed.

5385776 full Go and repository CI SUCCESS (51007933576, 51007933697).
Actual native import preserved per-owner all-denom balances and power 100,
source factor 10^12 assumption unchanged; real SDK Rarity slot 108 paid
successfully under ABCI fixture; four actual validators passed automatic
F1, paid transfer and range state proofs. New paid-bank verifier derives
exact bank collection keys with pinned SDK codec, requires one successful
native MsgSend, direct single secp256k1 signer, no grant/tip/extensions,
verifies four historical IAVL + multistore memberships against H and H+1
signed header AppHashes and reconciles exact amount and fee. Positive
balance only; trusted successor hash remains required, no independent
ante replay or Rarity authority. Network negative tests stale proof/wrong
anchor. New CI pending; no production gates closed.

Receipt Recorder candidate wraps genuine SDK ante handler, observes exact
fee debit after signature/fee checks, captures actual FinalizeBlock
header hash/height/ordinal/index/tx hash, persists only after successful
post-handler execution with exact sender debit/recipient credit. Uses
per-transaction SDK context and rollback, no RPC event assumptions.
Isolated overlay installs recorder only before Load; ordinary app untouched.
Canonical slot 108 payout fixture now reads actual persisted observation
via historical CommittedResolver and re-derives score from Pyramid state;
failed transfer exclusion and forged fund identity tested. Native network
paid-bank proof adds optional fifth committed membership for execution
receipt, matched against header/tx/fee; not itself a payout. Latest CI
required, no network-wide rarity claim handler, no production authority.

Native import F1 follow-up uses the existing stopped disposable test
keyring only inside its temporary directory, validates the single self-
delegation owner, submits a genuine signed SDK withdrawal in the isolated
native successor, verifies H/H+1 receipt and integer payout against the
SDK's pre-withdrawal F1 quote intersected with outstanding rewards.
Checks exact recipient/distribution reserve deltas, unchanged total
supply, zero remaining claimable reward and re-export reconciles every
account against the adjusted expected map. No operator credentials,
legacy mint remains paused, distinct chain ID, no same-chain upgrade.
CI pending. 411d770 Go tests/vet/build passed before cancellation by
new commit; fbc672b tagged SDK ante/post payout and failed transfer
exclusion passed in CI before this follow-up. Full latest CI still needed.


## P0-Pflichtabnahme — sechs Fundament-Gates (24 Verbesserungen)

> [!IMPORTANT]
> **VERBINDLICH / RELEASE BLOCKER / NICHT ÜBERSPRINGEN.**
> Vom Projektinhaber am 22.12.2026 zusätzlich als Pflichtarbeit bestätigt: alle sechs Gates und jeweils vier Verbesserungen. Vor Freigabe der jeweils betroffenen produktiven Funktionen vollständig abnehmen; alle sechs Gates sind für das öffentliche Mainnet erforderlich. Teilnachweise, lokale CI und isolierte Overlays sind keine Produktionsfreigabe. Bestehende Belege bleiben gültig für ihren jeweiligen Commit und Testumfang. Die Kennungen F1.1–F6.4 sind lokale Aufgabenreferenzen, keine neuen Ideen-IDs.

Bestandsbasis: `2968833902d978ea40cb1ef21d1a65b9d46c46d9`. Die nachfolgende Pflichtabnahme ergänzt P0.1–P0.5 und die bestehenden Recovery-/Release-Gates, ersetzt keine früheren Aufgaben und erzeugt keine neue Konsensregel. Keine Änderung der laufenden stake-Testchain. Status der Kästchen bezeichnet die noch offene **abschließende Abnahme**, nicht das Fehlen sämtlicher Teilimplementierungen.

| Gate | Pflichtgegenstand | Bekannter Teilnachweis vor dieser Ergänzung | Noch erforderliche Endabnahme |
|---|---|---|---|
| F1 | Produktions-Genesis Export/Import | App-Roundtrip mit 1 Mio. Slots; CLI-Roundtrip auf Linux-CI 091c495 und macOS 47de6f5 | Reproduzierbare unabhängige Freigabe der endgültigen Genesis und des Ziel-Binarys |
| F2 | 100+ Blöcke, Restart und Snapshot-Restore | Cold Restore, 100 historische Header und lokaler State Sync in CI (c556da9 / 5385776 dokumentiert) | Wiederholung mit finalem Profil, unabhängigen Providern und verifizierter Fortsetzung |
| F3 | DEC-002 Block-zu-Slot | Modell-A-Richtung bestätigt; Offline- und isolierte Kandidaten | Normativer Vertrag, gemeinsame DEC-Freigabe und deterministische Integration |
| F4 | Merkle-Format | Go-/Python-Root, Einzel-/Multiproof- und Range-Vektoren | Formales unabhängiges Review, Versionierung und Freeze |
| F5 | Unabhängiger AppHash | Mehrere getrennte Prozesse auf gemeinsamem CI-Host | Eigenständig berechneter State auf getrennten Rechnern und vertrauenswürdige Header |
| F6 | Native uinpi / 18 Stellen | Isoliertes natives Vier-Validator-Netz, 10^18 Power-Reduction und F1; Import-/Withdrawal-Kandidat | Reguläre freigegebene Zielanwendung, vollständige Modul-/Supply-Abnahme und separate Mainnet-Genesis |

### F1 — Produktions-Genesis Export/Import (P0 / Pflicht)

Ziel: dauerhafte Reproduzierbarkeit aller 1.000.000 Genesis-Slots; spätere Fortsetzung darf den ursprünglichen Genesis-Root nicht verändern. Quellen: [GENESIS_PRODUCTION_IMPORT](GENESIS_PRODUCTION_IMPORT.md), [MERKLE_ENCODING_AUDIT](MERKLE_ENCODING_AUDIT.md), Roadmap Gates 3–4.

- [ ] **F1.1 — Canonical Genesis Certificate.** Release-Manifest mit Chain-ID, initial_height, exakt 1.000 Reihen, 1.000.000 Slots, Ganzzahlteilen (3,1), kanonischen 999.999 verwendeten Nachkommastellen je Konstante, Artefakt-/Genesis-Dateihashes, Schema-/Encoding-Version, Root und Binary-Hash. Die vorhandenen vollständigen Eingabeartefakte können 1.000.000 Nachkommastellen enthalten; die ungenutzte letzte Ziffer und die Normalisierung müssen ausdrücklich spezifiziert und getestet werden. Keine stillschweigende Änderung der Leaf-Bytes.
- [ ] **F1.2 — Full SDK Roundtrip.** Vollständige Genesis in frischem isoliertem Home validieren, importieren, alle Module inventarisieren, exportieren, erneut importieren und re-exportieren. Pyramid-Bytes, Koordinaten, Root, beide Ziffernfolgen und alle relevanten Bank-/Staking-/Modul-Invarianten prüfen. Erwartete Unterschiede bei Exporthöhe, Chain-ID und Signier-/Netzwerkkontext getrennt dokumentieren; keine pauschale AppHash-Gleichheit zwischen unterschiedlichen Chains oder Blockhistorien verlangen.
- [ ] **F1.3 — Independent Reproduction.** Clean Checkout desselben Release-Commits auf macOS und Linux sowie mindestens einem getrennt administrierten Rechner; gepinnte Toolchain und Artefakte. Go-/Python-Root und kanonischen Pyramid-Exporthash unabhängig berechnen, Laufzeit/Spitzenspeicher protokollieren, Ergebnisse mit vollständigem Manifest und CI-Referenz verbinden. Kein Vertrauen in einen ausschließlich vom Quellnode gelieferten Root.
- [ ] **F1.4 — Genesis Corruption & Boundary Lab.** Manipulierte Ziffern, fehlende/zusätzliche Daten, falsche Dekompressionslängen, Root/Version, Reihen-/Slot-Anzahl und Padding absichtlich testen; ungültige Daten fail-closed zurückweisen. Grenzen Slot 1, Achse, letzter Genesis-Slot und erster Range-Slot prüfen. Reproduzierbaren Restore-Bericht, freigegebenes Genesis-Manifest und unabhängigen Review hinterlegen.

Endabnahme: alle vier Kriterien bestanden; unveränderter Genesis-Root, exakt identische kanonische Pyramid-Daten über den vollständigen Roundtrip und dokumentierte SDK-Invarianten. Keine Geheimnisse im Manifest.

### F2 — 100+ Blöcke, kontrollierter Restart und Snapshot-Restore (P0 / Pflicht)

Ziel: die Chain kann ohne Reset ihrer Historie zuverlässig weiterproduzieren. Quellen: [APP_RECOVERY_V1](APP_RECOVERY_V1.md), [RECOVERY_PROTOCOL](RECOVERY_PROTOCOL.md), Roadmap Gates 5/9.

- [ ] **F2.1 — Continuous 100+ Block Certificate.** Mindestens 100 aufeinanderfolgende committed Header mit dem freizugebenden Binary und vollständiger Genesis aufzeichnen, inklusive Chain-ID, Höhe, Block-ID, Commit, DataHash, LastResultsHash und AppHash. Gemischte echte signierte erfolgreiche/fehlgeschlagene TX, Leerblöcke und nichttriviale State-Änderungen einschließen. Für einen State nach H den AppHash im Folgeheader H+1 verifizieren; das erforderliche zusätzliche Headerfenster erfassen.
- [ ] **F2.2 — Controlled Restart.** Isolierten Validator kontrolliert stoppen, konsistente DB und Signierzustand sichern, denselben unveränderten State laden, historische Header verifizieren und mindestens 10 weitere Blöcke erfolgreich produzieren. Keine zwei Signer mit demselben Konsensschlüssel, kein Reset und kein Zurücksetzen des letzten Signierstands. Abweichungen vor weiterer Signatur fail-closed melden.
- [ ] **F2.3 — Trusted Snapshot State Sync.** Einen tatsächlich frischen, nicht-signierenden Node über SDK-Snapshot/CometBFT-State-Sync synchronisieren. Snapshot-Format, Höhe, Prüfsummen, unabhängigen Trust-Height/Hash und mindestens zwei geeignete unabhängig betriebene RPC-Quellen prüfen. Manipulierte/fehlende Chunks und veraltete Trust-Anker testen. Synchronisierten State, Pyramid-Queries und AppHash vor und nach Catch-up vergleichen; Snapshot ist kein vollständiges Transaktionsarchiv.
- [ ] **F2.4 — Recovery Failure Matrix.** Cold Restore und State Sync getrennt testen; beschädigte Archive, unterbrochenen Download, fehlenden Provider, falsche Binary-Version, Ausfall und wiederholten Neustart abdecken. Recovery-Zeit, Speicherbedarf und historische Datenverfügbarkeit messen. Originaldaten erhalten; Rückfall auf geprüfte Kopien ohne Überschreibung finalisierter Historie.

Endabnahme: 100+ zusammenhängende Header, mindestens 10 Folgehöhen nach Restart, erfolgreicher Snapshot-Restore mit verifiziertem State und unabhängigem Vergleich; tatsächliche Fehlerfälle und Recovery-Protokolle dokumentiert. Die existierenden lokalen Tests bleiben Teilnachweise.

### F3 — DEC-002 Block-zu-Slot-Semantik (P0 / Pflicht vor produktivem Hook und Creator-Zuordnung)

Ziel: eine eindeutige, versionierte mathematische Referenz ohne automatische Eigentums- oder Verbrauchseffekte. Quellen: [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md), [OPEN_DECISIONS](OPEN_DECISIONS.md), [Pyramid-Spezifikation](02_SPEC_PYRAMID.md).

- [ ] **F3.1 — Normative Reference Contract.** Bevorzugtes Modell A als reine fortlaufende Referenz formalisieren. InitChain/Genesis, initial_height, erste slot-tragende Höhe H0, erster Reward-Ordinal, erste Epoche, leere Blöcke, Fehler und ausgeschaltete Emission ausdrücklich unterscheiden. Kandidat s=H-H0+1 nur bei freigegebenem Höhenvertrag; Verhältnis von Höhe, Reward-Ordinal und Slot-ID normativ bestimmen. Blockreferenz niemals mit Creator-Claim gleichsetzen.
- [ ] **F3.2 — Continuous Row & Epoch Contract.** Ganzzahlige Geometrie r=isqrt(s-1)+1, p=s-(r-1)^2, Reihenende r² und fortlaufende Pi/Phi-Offsets testen. Ursprüngliches Commitment bleibt unverändert. Neue Range-Commitments verifizieren; keine erfundenen Digits, kein Wrap, kein Genesis-Reset. Halving am Reihenende mit dem Masterplan-Kandidaten B_k=ceil_isqrt(k*499320000)^2 gemeinsam mit DEC-007/008/009 abnehmen; keine eigenmächtige Aktivierung der Grenzformel.
- [ ] **F3.3 — Deterministic Transition & Claim Separation.** Bestehende Go-/Python-Kandidaten ohne lokale Uhr/I/O zum versionierten Zustandsvertrag ausarbeiten; Explorer-/ISBP-Adressen, Blockreferenz, Rarity-Fund und Creator-Eigentum getrennt halten. Testvektoren für Anfang, Leer-/Fehlerblock, mehrere Nachrichten, doppelte Claims, 999.999/1.000.000/1.000.001, Halving, Überlauf, Restart und Upgrade. Fehlende Range-Daten dürfen betroffene Ansprüche sperren, nicht die Blockproduktion.
- [ ] **F3.4 — ADR Freeze & Integration Gate.** Alle offenen Pflichtfragen im ADR beantworten, unabhängige technische Review und ausdrückliche Projektinhaber-Freigabe einholen, DEC-002 mit betroffenen Entscheidungen und Testnachweisen schließen. Erst danach verbindliche EndBlock-/FinalizeBlock-/Keeper-Integration und produktive Creator-Zuordnung vorbereiten; auf mindestens zwei unabhängigen Rechnern gleiche Ergebnisse und AppHashes nachweisen. Live-Aktivierung separat genehmigen.

Endabnahme: normative DEC-/ADR-Version, eindeutige Start- und Übergangsregeln, bestandene Golden Vectors, deterministische State-Integration und keine neue Emission oder Eigentumsrechte durch Sub-Batches. Die vorhandene Freigabe der Entwicklungsrichtung ist noch keine Freigabe eines Hooks.

### F4 — Merkle-Format einfrieren (P0 / Pflicht)

Ziel: langfristig überprüfbare historische Proofs ohne Änderung des ursprünglichen Roots. Quellen: [MERKLE_ENCODING_AUDIT](MERKLE_ENCODING_AUDIT.md), [PYRAMID_PROOF_ENGINE_V1](PYRAMID_PROOF_ENGINE_V1.md), [Pyramid-Spezifikation](02_SPEC_PYRAMID.md).

- [ ] **F4.1 — Byte-exact Merkle Specification.** Tatsächliche v1-Domains, Feldreihenfolge, uint64-Breiten/Endianness, numerische Ziffernbytes, row-major-Ordnung, SHA-256, Links/Rechts, Padding und Root-Interpretation normativ festhalten. Genesis: 1.000.000 echte Leaves, 1.048.576 Kapazität, 48.576 Padding-Leaves, 20 Ebenen. Leaf-Encoding-, Manifest-, Commitment- und Proof-Versionen getrennt führen. Root mit authentifizierter echter Leaf-Anzahl und Formatkontext verbinden; neuer Envelope darf bestehenden Root nicht ersetzen.
- [ ] **F4.2 — Cross-language Golden Vectors.** Gemeinsame maschinenlesbare Preimage-/Leaf-/Internal-/Padding-/Root-Vektoren aus echten Daten in Go und Python, einschließlich asymmetrischer Zweige, 1/2/3/4/5 Leaves, Zweierpotenzgrenzen, ungültiger Koordinaten, Maximalwerte sowie Einzel-/Multiproof und Range-Proofs. Manipulierte Position/Version/Hash/Helper, Padding-Mitgliedschaft, fehlende und überzählige Elemente ablehnen.
- [ ] **F4.3 — Independent Crypto Review & Fuzzing.** Dritte unabhängige Implementierung oder unabhängiger Reviewer; Domain-Separation, kanonische Kodierung, Proof-Bounds, Überlauf, Speicher-/CPU-DoS, externe Trust-Bindung und historischen Kompatibilitätsvertrag prüfen. Fuzzing mit dokumentierter Seed-/Toolchain-Version; keine Behauptung neuer kryptografischer Sicherheit allein aufgrund eines gleichen Roots.
- [ ] **F4.4 — Formal Freeze Certificate.** Freigegebene Spezifikation, Vektor-Hash, unveränderter Genesis-Root, geprüfte Decoder-/Verifier-Versionen und Review-Nachweise gemeinsam versionieren. Neue Range-/ISBP-/State-Proofs separat definieren und authentifizieren. Künftige Formatänderungen nur als neue Version mit expliziter Übergangsregel; alte Proofs bleiben prüfbar. Freigabe durch Projektinhaber und unabhängigen Review erforderlich.

Endabnahme: Root `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356` bleibt unverändert; identische normative Vektoren und bestandene Negativtests; Status ausdrücklich FROZEN erst nach Freigabe. Kein Freeze allein durch diese Dokumentation.

### F5 — Unabhängige AppHash-Prüfung (P0 / Pflicht)

Ziel: nachweisen, dass nicht nur RPC-Ausgaben verglichen werden, sondern voneinander unabhängige SDK-Instanzen denselben committed State berechnen. Quellen: [APP_RECOVERY_V1](APP_RECOVERY_V1.md), [RECOVERY_PROTOCOL](RECOVERY_PROTOCOL.md), Masterplan P0.4 und P1.2.

- [ ] **F5.1 — Independent Execution Nodes.** Mindestens zwei getrennt administrierte Rechner mit derselben freigegebenen Genesis, Protokollversion und eigenen Node-Schlüsseln; mindestens ein Node berechnet die Zustände eigenständig aus den gleichen kanonischen Blöcken. Keine gemeinsame State-DB, kein bloßes Kopieren eines AppHash und kein zweiter Prozess mit identischem Signierschlüssel. Für Mainnet zusätzlich die bestehende Anforderung unabhängiger Validator-Betreiber erfüllen.
- [ ] **F5.2 — Authenticated Historical Comparison.** Unabhängig gepinnten Trust-Anker verwenden, Commit-Signaturen und Validator-Set-Übergänge prüfen. An vorab festgelegten Höhen H den lokal berechneten SDK-State-Hash mit dem authentifizierten AppHash im Header H+1 vergleichen, einschließlich mindestens 100 zusammenhängender Zustände, TX-/Result-Commitments und ausgewählter SDK-State-Proofs. Unterschiedliche Ketten oder Eingabeblöcke nicht als Determinismusvergleich behandeln.
- [ ] **F5.3 — Determinism & Divergence Lab.** Gleiche Blockdaten mit unterschiedlichen Plattformen, Start-/Restart-Pfaden und Netzwerkverzögerungen ausführen; Bank, Staking, Monetary, Rarity, Range Registry und sonstige tatsächlich aktivierte Module einschließen. Kontrolliert manipulierte Werte und falsche Versionen erkennen; erste divergierende Höhe, Feld und Modul eingrenzen. Kein Zugriff auf Produktionsdatenbanken für Fehlersimulation.
- [ ] **F5.4 — Independent Quorum & Evidence Certificate.** Vier getrennt betriebene Validatoren als Ziel der öffentlichen Netzabnahme mit gleichgewichteter und gewichteter Ausfallmatrix, sicherer Quorum-Prüfung, Restart/State-Sync und signierten Betreiberprotokollen. Nachweis bindet Release-Commit, Genesis, Binaries, Trust-Anker, Vergleichshöhen, Hashes und Prüfmethode. Bei Mismatch keine Freigabe; keine automatische Reparatur finalisierter Historie.

Endabnahme: identische lokal berechnete AppHashes bei gleichem kanonischem Verlauf auf unabhängigen Rechnern; authentifizierte Header-Belege und bestandene Negativtests. Vier lokale CI-Prozesse bleiben wertvolle Vorstufe, ersetzen aber keine unabhängigen Betreiber.

### F6 — Native Denomination uinpi, 18 Dezimalstellen (P0 / Pflicht)

Ziel: ein eindeutiger nativer Geldstandard, der Wallet, SDK, Konsensgewichtung, Emission und übrige Module konsistent verbindet. Quellen: [INPI_ECONOMY_ENGINE_V1](INPI_ECONOMY_ENGINE_V1.md), [OPEN_DECISIONS](OPEN_DECISIONS.md), Masterplan P0.1/P0.3 und Roadmap Gates 2–3/7.

- [ ] **F6.1 — Native Unit Freeze.** Ziel-Basisdenom `uinpi`, Anzeige INPI, Exponent 18; 1 INPI=10^18 uinpi, 100 INPI=10^20 uinpi, Brutto-Cap 100 Mrd.=10^29 uinpi. Tatsächliche Metadaten-/Display-Denom-Schreibweise und CLI-Parsing normativ festlegen, SDK-breite Integer/Dezimalstrings statt float oder uint64 für Geld. Die bereits bestätigte Präzision nicht erneut zur 6-/9-stelligen Auswahl machen. Fremdassets und historische Testdenoms getrennt lassen.
- [ ] **F6.2 — Power, Staking & Distribution Contract.** Erfolgreichen 10^18-Power-Reduction-Kandidaten in regulärer Zielanwendung und über alle relevanten SDK-Pfade abnehmen: Delegation/Redelegation, Unbonding, historische Slashes, Validator-Set-Wechsel, F1, Gebühren, kleinste Stake-Beträge, Cap und Power-Grenzen. Keine doppelte Reward-Auszahlung; keine native Burn-Lücke. Bank-Supply = kumulierte Bruttoausgabe minus autorisierte native Burns; IBC-Escrow/Voucher getrennt. Nur ein autorisierter Emissionspfad.
- [ ] **F6.3 — Native Profile Integration & Wallet Compatibility.** Bank, Staking, Mint, Distribution, Slashing, Gov, Authz, Feegrant, IBC, CLI-/REST-/gRPC, Explorer und Wallet mit eindeutiger uinpi-Semantik prüfen. Legacy-stake-Standardinflation darf im nativen Profil nicht parallel laufen. Echte signierte Testtransfers, Delegation, Claim, Fee-/Gas-Handling, Cap-/Rundungsgrenzen, Export/Re-Import, Restart und Fehlermeldungen testen. Reguläre registrierte Module und releasefähiges Binary statt ausschließlich Test-Overlay; bestehende stake-Testchain unverändert.
- [ ] **F6.4 — Independent Native Genesis & Activation Certificate.** Neue genehmigte Mainnet-Genesis mit neuen Wallet-/Validator-Schlüsseln, korrekten Genesis-Allokationen, Bank-/Bonded-Pool-/Cap-Abgleich und vollständigem F1–F5-Nachweis vorbereiten. Separates natives Testnetz mit unabhängigen Betreibern und vollständiger Geldpolitik-/Burn-Abnahme. Kein automatischer Anspruch oder Umrechnungsfaktor für alte Test-stake-Guthaben; bestehende Import-/Upgrade-Studien als getrennte Testbelege erhalten. Endgültige DEC-008-/Geldpolitik- und Aktivierungsfreigabe ausdrücklich protokollieren.

Endabnahme: reguläres Release-Binary, uinpi/18-Einheitenvertrag und Power-Parameter freigegeben, vollständige SDK-/Wallet-/Supply-Konsistenz, keine unzulässigen Alt-Denom-Pfade und unabhängig verifizierte Genesis. Keine echte Geldbewegung oder Migration allein aufgrund dieser Checkliste.

### Gemeinsame Freigabekette

```mermaid
flowchart TD
    F4["F4 Merkle-Format und unabhängiges Review"] --> F1["F1 Genesis-Roundtrip"]
    F3["F3 DEC-002 / Reihen- und Epochensemantik"] --> I["Versionierte Zielanwendung"]
    F6["F6 Native uinpi / 18"] --> I
    F1 --> I
    I --> F2["F2 100+ Blöcke / Restart / Snapshot"]
    I --> F5["F5 Unabhängige State-Ausführung"]
    F2 --> G["Gemeinsame Produktionsabnahme"]
    F5 --> G
    G --> R["Alle weiteren Masterplan-Gates und externe Sicherheitsprüfung"]
    R --> A["Separate Mainnet-Freigabe"]
```

Arbeitspakete können parallel vorbereitet werden; der finale integrierte Abnahmelauf muss denselben gepinnten Release-Kandidaten verwenden. Alle 24 Kriterien sind Pflicht, keine optionale Ideenliste. Für jedes Kriterium Evidenz mit Commit, Pfad, Testname, CI-Lauf/Betreiberbericht, Prüfer, Abnahmestufe und ggf. offenen Abweichungen dokumentieren. Bereits bestandene Teilnachweise wiederverwenden, nicht neu erfinden. CI-Erfolg allein schließt keine unabhängigen Betreiber-, Review- oder Aktivierungsgates. Bei jedem Entwicklungsbatch diese sechs Gates zusammen mit den bisherigen P0-Blockern prüfen; offene Punkte dürfen nicht durch neue optionale Features verdrängt werden. Keine neue Ideen-ID, kein Live-Upgrade, kein Reset, keine Änderung des Konsensalgorithmus und keine Vermögensbewegung durch diesen Eintrag.

2968833 full Go and repository CI SUCCESS (51017732470,51017732442):
all four historical bank proofs and persisted execution receipt verified;
actual imported native F1 payout 259308000000000 base units, unchanged
supply and exact re-export. 09d4e4c mandatory F1–F6 acceptance additions
preserved. New guarded four-validator rarity lifecycle candidate uses
actual slot 108 / ordinal 108 / height 109 with normal consensus timing,
pre-signed fund transfer, existing test keyring detached receipt signature,
fixture-only authenticated bank-send memo carrier; same sender verified
via recorder, canonical Pyramid score, atomic reserve/claim, 2-INPI budget,
invalid signature and replay rollback. Signed successor AppHash proves
closed fund record, all four peers compare after restart, expected rarity
reserve net of payout. No general public claim message or first-come fund
policy; memo is temporary fixture transport and not an approved interface.
Timing-sensitive network test and latest CI pending. No production gate
closed or live mutation. Final F3/DEC-002, regular release wiring and
independent F5 validators still mandatory.

Native rarity drill explicitly budgets 30M gas for full stored Genesis
digit verification (two ~1MB reads at SDK gas cost 3/base byte, plus
settlement). Test-only limit, not a normative production gas design.
Four distinct local node databases now compare 100 consecutive native
historical header records and verify the terminal signed H/H+1-linked
window. This extends F5 local precursor only; independently managed nodes
and externally retained trust anchors remain mandatory. CI pending.


## P0/P1 — 70 harmonisierte Sicherheits- und Architekturverbesserungen

> [!IMPORTANT]
> **Pflicht zur Berücksichtigung in jedem Entwicklungsbatch.** Vollständige Sicherung der 70 Vorschläge aus dem Architekturreview vom 22.12.2026 auf Wunsch des Projektinhabers. Die sechs P0-Fundament-Gates F1–F6 und alle bisherigen Masterplan-Aufgaben bleiben verbindlich. Diese Liste konkretisiert und harmonisiert vorhandene Arbeit, erzeugt keine neuen kanonischen Ideen-IDs. H1.1–H10.7 sind lokale Referenzen. Empfehlungen sind keine endgültige DEC-/Aktivierungsfreigabe. Bereits nachgewiesene Teilimplementierungen übernehmen und anhand des neuesten main/CI abgleichen; kein Abhaken ohne Evidenz. Optionale externe Anker/Signer und spätere Ecosystem-Features werden nicht zu unnötigen Mainnet-Blockern erklärt.

## Übersicht der 70 Vorschläge

| Bereich | Anzahl | Priorität | Bezug |
|---|---:|---|---|
| 1. Production Monetary Keeper | 7 | P0 | F6; P0.1/P0.3 |
| 2. Universal Burn Accounting Protocol | 7 | P0 | F6; P0.3 |
| 3. Rarity Network Settlement Protocol | 7 | P0 | F3/F4/F5/F6; P0.2/P0.3/P0.4 |
| 4. Rarity Fairness, Budget und Manipulationsschutz | 7 | P0 | F3/F6; P0.2 Rarity-Lifecycle |
| 5. Pyramid Epoch Constitution | 7 | P0 | F3/F6; DEC-002/007/008/009 |
| 6. INPINITY Trust Anchor Network | 7 | P0 | F4/F5; P0.4 |
| 7. Infinite Pi/Phi Production Pipeline | 7 | P1 | F1/F3/F4; P0.2/P1.1 |
| 8. Independent Validator and State Sync Network | 7 | P1 | F2/F5; P1.1/P1.2 |
| 9. INPINITY Generational Upgrade Protocol | 7 | P1 | F1/F2/F5/F6; P0.5 |
| 10. Native Citizen, Creator and Tokenfactory Economy | 7 | P1 | F3/F6; P1.3 |
| Gesamt | 70 | P0/P1 | bestehende Gates |

### H1 — Production Monetary Keeper (P0)

**Schwachstelle:** Isolierte native Geldpolitik ist noch kein reguläres Release-Modul.

**Referenzen:** [Cosmos SDK v0.55.2 MintFn](https://pkg.go.dev/github.com/cosmos/cosmos-sdk%40v0.55.2/x/mint), [WithMintFn](https://pkg.go.dev/github.com/cosmos/cosmos-sdk%40v0.55.2/x/mint/keeper).

- [ ] **H1.1 — Single Monetary Authority.** Ein autorisierter nativer Mint-Pfad; Standardinflation im nativen Profil ersetzen. Kein zweiter INPI-Minter.
- [ ] **H1.2 — Monetary Constitution.** Versionierter Vertrag für Genesis-Root, uinpi/18, Brutto-Cap, Reward-Ordinal, Split und Halving; Aktivierung getrennt freigeben.
- [ ] **H1.3 — Seven-Account Architecture.** Ein Emissionskonto und sechs logisch getrennte Reward-Reserven (Validator/Delegator, Creator, Rarity, Chain Creator, Community, Humanity); vorhandene SDK-Distributionkonten wiederverwenden, minimale Berechtigungen; Burn ist kein dauerhaftes Guthaben.
- [ ] **H1.4 — Atomic Block Settlement.** Mint, Zuweisung, F1-Verteilung und regulärer Burn im gemeinsamen atomaren SDK-Zustandsübergang; Rollback bei Fehler.
- [ ] **H1.5 — Native Liability Ledger.** Offene Rewards, reservierte Rarity-Ansprüche, verfügbare und ausgezahlte Bestände getrennt, gedeckt und ohne Doppelzählung führen.
- [ ] **H1.6 — Dual Monetary Verification.** Exakte Go- und unabhängige Python-Referenzberechnungen, gemeinsame Golden Vectors; KI nur lesend außerhalb des Konsenses.
- [ ] **H1.7 — Versioned Activation Gate.** Reguläre registrierte Module mit deaktiviertem nativen Profil vorbereiten; genehmigte Genesis bzw. koordinierter Upgrade, niemals bloßer Test-Overlay als Release.

**Abnahme und Empfehlung:** Identischer AppHash und identische Pool-/Supply-Bestände auf unabhängigen Nodes nach Restart, Halving und Upgrade. Fehler in jeder Teilbuchung testen. Alle sieben empfohlen.

### H2 — Universal Burn Accounting Protocol (P0)

**Schwachstelle:** Historische Slashes, Unbondings und sonstige SDK-Burn-Pfade müssen vollständig erfasst werden.

**Referenzen:** [Cosmos Staking](https://github.com/cosmos/cosmos-sdk/blob/main/x/staking/README.md), [Slashing](https://github.com/cosmos/cosmos-sdk/blob/main/x/slashing/README.md), [EIP-1559](https://eips.ethereum.org/EIPS/eip-1559), [ICS-20](https://github.com/cosmos/ibc/blob/main/spec/app/ics-020-fungible-token-transfer/README.md).

- [ ] **H2.1 — Universal Burn Gateway.** Sämtliche autorisierten nativen Burn-Pfade auf BankKeeper-Ebene im selben SDK-Cache erfassen; indirekte Aufrufe und Rollback prüfen.
- [ ] **H2.2 — Burn Classification.** Emission, Humanity, Slashing, Governance, freiwillige und nur ausdrücklich genehmigte Gebühren-Burns eindeutig unterscheiden.
- [ ] **H2.3 — Historical Slashing Adapter.** Historische Verstöße einschließlich betroffener Unbondings und Redelegationen abnehmen; nur tatsächlich vernichtete Beträge buchen.
- [ ] **H2.4 — Immutable Burn Passport.** Kanonische Operations-ID, Höhe, TX-/Msg-/Hook-Position, Denom, Betrag und authentifizierbare Herkunft; kein Doppelzählungs-/Replay-Pfad.
- [ ] **H2.5 — IBC Supply Separation.** Native INPI, Escrow und Voucher getrennt abrechnen; Transfer/Lock ist kein nativer Burn, Voucher-Burn kein nativer Supply-Verlust.
- [ ] **H2.6 — Gross Cap Firewall.** Burn reduziert niemals kumulierte Bruttoausgabe oder öffnet neue Mint-Kapazität.
- [ ] **H2.7 — Burn Coverage Laboratory.** Alle Mint-/Burn-Aufrufpfade inventarisieren, Rollback, Replay, Rundung, Fremd-Denom und historische Slashes testen. Keine administrative Umdeklaration beliebiger Abweichungen.

**Abnahme und Empfehlung:** Native Bank-Supply = kumulierte Bruttoausgabe inkl. Genesis minus autorisierte native Burns; lückenlose Herkunft jeder Änderung. Alle sieben empfohlen.

### H3 — Rarity Network Settlement Protocol (P0)

**Schwachstelle:** Rarity-Settlement, tatsächliche Netzwerk-TX und authentifizierte Teilnehmer-/Gebührennachweise müssen in einem freigegebenen Pfad zusammenlaufen. Neuere Receipt-Recorder und Netzwerk-Fixtures als Teilnachweise übernehmen.

**Referenzen:** [Ethereum State-/Receipt-Roots, EIP-1767](https://eips.ethereum.org/EIPS/eip-1767), [ICS-07 mit ICS-23-Proofs](https://github.com/cosmos/ibc/blob/main/spec/client/ics-007-tendermint-client/README.md). SDK-Ante-/PostHandler gemäß gepinnter App-Version.

- [ ] **H3.1 — Native Execution Receipt.** Deterministischer Datensatz aus committed Höhe, TX-Index, Hash, Signern, Gebührenzahler, tatsächlich bezahlter Gebühr und Ausführungscode; fehlgeschlagene TX unterscheiden.
- [ ] **H3.2 — Authenticated Fee Proof.** Gebühr im tatsächlichen SDK-Ante-/Post-Ausführungspfad beobachten, committed State authentifizieren; keine bloße RPC-Behauptung, keine fehlerhaften Balance-Differenzannahmen bei komplexen TX.
- [ ] **H3.3 — Multi-Transaction Rarity Engine.** Alle TX und explizit unterstützte Nachrichtentypen im Fundblock verarbeiten; Mehrfachsignatur, Feegrant, Refund, Fehler und nicht unterstützte Fälle normieren.
- [ ] **H3.4 — Sub-Batch Receipt Binding.** ISBP-ID deterministisch aus kanonischer TX-Reihenfolge und versionierter Gruppierung ableiten; kein Einfluss lokaler Empfangszeit oder zusätzliche Emission.
- [ ] **H3.5 — Historical Fund Settlement.** Fund erst nach Commit und eindeutigem Abschluss des Teilnehmerfensters abrechnen; authentifizierte H/H+1-Verknüpfung, feste Fund-ID.
- [ ] **H3.6 — Native Rarity Claim Message.** Autorisierte SDK-Msg, festgelegter Empfänger, Ablauf, Nonce/Replay und atomare Zahlung aus gedeckter Reserve; keine Fixture-Memo-Schnittstelle als Produktions-API.
- [ ] **H3.7 — Full Network Rarity Laboratory.** Echter Fundblock mit mehreren bezahlten signierten TX, Ausfällen, Restart, Recovery, negativen Claims und identischem Settlement auf vier Validatoren.

**Abnahme und Empfehlung:** Identische vollständige Teilnehmerliste, Kosten, Ansprüche und Auszahlungen auf allen Nodes; keine Auszahlung durch Explorer/KI/Admin-Auswahl. Alle sieben empfohlen.

### H4 — Rarity Fairness, Budget und Manipulationsschutz (P0)

**Schwachstelle:** Vorhersagbare seltene Slots sind kein Zufall; Farming, Sybil, Proposer-Zensur und Gebührenerstattungen müssen berücksichtigt werden.

**Referenzen:** [CoW Batch-Auktionen](https://docs.cow.fi/cow-protocol/concepts/introduction/fair-combinatorial-auction), [Penumbra Batch Swaps](https://protocol.penumbra.zone/main/dex/swap.html). Reihenfolgeneutralität ist Inspiration, keine Garantie gegen Sybil/MEV.

- [ ] **H4.1 — Deterministic Rarity Budget.** Öffentliche feste Budgetformel aus tatsächlich verfügbarer zweckgebundener Reserve; keine privilegierte spontane Fundhöhe.
- [ ] **H4.2 — Complete Participant Census.** Alle nach Policy berechtigten Teilnehmer des Fundblocks deterministisch ermitteln; keine willkürliche Teilmenge.
- [ ] **H4.3 — One Identity – One Entitlement.** Mehrfach-TX je Konto zusammenfassen; zusätzliche Citizen-/Identitätsnachweise nur nach genehmigter Policy. Ein Wallet/Passport beweist keinen einzigartigen Menschen.
- [ ] **H4.4 — Order-Neutral Settlement.** Keine höheren Rechte aufgrund TX-/MicroBatch-Position; exakte kanonische Rundungsrestregel.
- [ ] **H4.5 — Economic Anti-Farming Guard.** Angriffskosten, Mehrfachkonten, Gebührenrückfluss, Validator-Kollusion, Zensur und künstliche Aktivität simulieren. Begrenzung auf nachweislich nicht rückgewinnbare Teilnahmekosten als Kandidat, kein behaupteter absoluter Sybil-Schutz.
- [ ] **H4.6 — Rarity Reserve Protection.** Cap je Fund/Teilnehmer/Periode, atomare Reservierung und Ablauf; nicht beanspruchte Mittel bleiben zweckgebunden, kein Remint.
- [ ] **H4.7 — AI Rarity Fraud Observatory.** KI beobachtet Wallet-Muster, ungewöhnliches Volumen und Validator-Konzentration; nachvollziehbare Hinweise zur Prüfung, keine automatischen Sanktionen oder Entitlements.

**Abnahme und Empfehlung:** Drei Auszahlungsmodelle und adversarielle Wirtschaftsszenarien prüfen. Empfehlung A (Gleichverteilung mit Schutz und Caps), C parallel simulieren; finale Formel offen. Rarity V1 und >190 unverändert.

### H5 — Pyramid Epoch Constitution (P0)

**Schwachstelle:** Exakter Start-, Slot-, Reward- und Reihenübergangsvertrag ist noch normativ abzunehmen.

**Referenzen:** [Bitcoin BIP-42](https://github.com/bitcoin/bips/blob/master/bip-0042.mediawiki): endliche ganzzahlige Subsidy; keine Übernahme eines fremden Halving-Kalenders.

- [ ] **H5.1 — Genesis Origin Contract.** Genesis/InitChain von erster reward-tragender Höhe, H0 und Ordinal unterscheiden; Block 1 vs Block 2 ausdrücklich freigeben.
- [ ] **H5.2 — Global Pyramid Ordinal.** Fortlaufende globale Slot-IDs ohne Reset/Wrap; unabhängig von TX-Anzahl und Sub-Batches. Blockreferenz ist kein Creator-Eigentum.
- [ ] **H5.3 — Row-Aligned Halving.** Halving am vollständigen Reihenabschluss nach gemeinsamer Normierung; bisheriger Kandidat B_k=ceil_isqrt(k*499320000)^2, Abschlussblock alter Reward, Folgeblock neuer Reward.
- [ ] **H5.4 — Integer Monetary Precision.** Exakte breite Integer mit 18 Stellen, definierte Pool-Rundung und letzter Cap-/Reward-Basiseinheit.
- [ ] **H5.5 — Epoch Continuity Manifest.** Anfang, Ende, globale Reihen, Reward, Rarity-Version und zugehörige Range-Commitments dokumentieren; mehrere Ranges je Reward-Epoche.
- [ ] **H5.6 — Millennium Conservation Proof.** 4/20/250/1000 Jahre und bis zum letzten nichtnull Reward nachrechnen; Cap inkl. Genesis, Rundung und alte vs neue Vektoren prüfen.
- [ ] **H5.7 — Post-Emission Economy.** Null-Reward/Cap-Ende ohne Chain-Halt; langfristiges Gebühren-/Validator-Sicherheitsbudget, finanzierte Creator- und Rarity-Verbindlichkeiten sowie Handel getrennt untersuchen.

**Abnahme und Empfehlung:** Alle sieben empfohlen; Startblock und konkrete Grenzformel weiterhin freigabepflichtig. Ende der Million-Slot-Genesis löst kein zusätzliches Halving aus.

### H6 — INPINITY Trust Anchor Network (P0)

**Schwachstelle:** Ein intern gültiger Proof braucht einen unabhängig authentifizierten kanonischen Vertrauensanker.

**Referenzen:** [ICS-07 Tendermint Client](https://github.com/cosmos/ibc/blob/main/spec/client/ics-007-tendermint-client/README.md), [Ethereum Weak Subjectivity](https://ethereum.org/developers/docs/consensus-mechanisms/pos/weak-subjectivity/).

- [ ] **H6.1 — Genesis Identity Passport.** Chain-ID, Genesis-Dateihash, ursprünglichen Pyramid-Root, initialen Validatorensatz und genehmigte Protokollversion binden.
- [ ] **H6.2 — Native Light Client.** Geprüften CometBFT-Light-Client statt nur Adjacent-Verifier verwenden; Set-Transitions, Trusting Period und authentifizierte Header.
- [ ] **H6.3 — Independent Trust Witnesses.** Unabhängige Betreiber publizieren geprüfte Checkpoints; Schlüssel, Quellen und Ausfallbereiche getrennt.
- [ ] **H6.4 — Checkpoint Trust Rotation.** Vertrauensanker mit Trusting-/Unbonding-Perioden aktualisieren, Konflikte und Ablauf prüfen; kein stiller Reset des Trusts.
- [ ] **H6.5 — Misbehaviour and Conflict Registry.** Widersprüche, ungültige Signaturen und abgelaufenen Trust erkennen; betroffene Proof-Clients fail-closed, kein automatisches Konsens-Veto.
- [ ] **H6.6 — Multichain Witness Anchoring.** Optional Bitcoin/Ethereum-Commitments mit geprüfter Inklusion, Finalität und Kosten; kein externer Broadcast ohne Freigabe.
- [ ] **H6.7 — Universal Proof Passport.** Gemeinsame versionierte Nachweise für Wallet, Explorer, Creator, Rarity, ISBP, AI; Vertrauensstufe und Proof-Grenzen explizit.

**Abnahme und Empfehlung:** 6.1–6.5 und 6.7 zuerst. 6.6 optional später. Externe Verankerung beweist Veröffentlichung, nicht die gesamte State-Korrektheit oder Datenverfügbarkeit.

### H7 — Infinite Pi/Phi Production Pipeline (P1)

**Schwachstelle:** Neue tatsächliche Pi-/Phi-Daten müssen skalierbar berechnet, geprüft und verfügbar gemacht werden.

**Referenzen:** [y-cruncher](https://www.numberworld.org/y-cruncher/), [Google Cloud: 100 Billionen Pi-Nachkommastellen (2022)](https://cloud.google.com/blog/products/compute/calculating-100-trillion-digits-of-pi-on-google-cloud?hl=en).

- [ ] **H7.1 — Canonical Digit Foundry.** Eigenständige reproduzierbare Pipeline mit mathematischen Fehlergrenzen, Checkpoints, Wiederaufnahme und deterministischen Outputs.
- [ ] **H7.2 — Independent Mathematical Verification.** Mindestens zwei Berechnungsverfahren sowie möglichst unabhängige Betreiber, exakt übereinstimmende Ziffernbereiche.
- [ ] **H7.3 — Complete Row Manifest.** Vollständige Reihen, Ziffernoffsets, Manifest-/Encoding-Version, Vorgängercommitment und Root authentifizieren.
- [ ] **H7.4 — Predictive Range Buffer.** Neue vollständige Ranges mit gemessener Sicherheitsreserve vorbereiten, bevor Referenzen sie erreichen; KI prognostiziert nur Bedarf.
- [ ] **H7.5 — Compact Digit Storage.** Zwei numerische Dezimalziffern in einem Byte (4 Bit je Ziffer), kanonische Dekompression prüfen; unveränderte historische Merkle-Preimages.
- [ ] **H7.6 — Hierarchical Range Proofs.** Begrenzte Slot-/Reihen-/Segment-Proofs, ohne vollständiges Archiv je Abfrage; versionierte Range-Commitments.
- [ ] **H7.7 — Mathematical Availability Guard.** Fehlende oder ungeprüfte Ziffern als UNVERIFIED; nur abhängige Rarity-/Creator-Rechte zurückstellen, niemals MacroBlock-Produktion stoppen.

**Abnahme und Empfehlung:** Alle sieben empfohlen. 10 Mio. Ziffernpaare als erstes Messziel, danach 100 Mio./1 Mrd. anhand realer Kosten. Keine Annahme effizienter beliebiger dezimaler Sprünge.

### H8 — Independent Validator and State Sync Network (P1)

**Schwachstelle:** Getrennte CI-Prozesse auf einem Rechner sind keine unabhängigen Betreiber.

**Referenzen:** [CometBFT ABCI++ State Sync](https://github.com/cometbft/cometbft/blob/main/spec/abci/abci%2B%2B_app_requirements.md), [Bitcoin AssumeUTXO](https://github.com/bitcoin/bitcoin/blob/master/doc/design/assumeutxo.md). Snapshot-Modelle sind verschieden.

- [ ] **H8.1 — Independent Genesis Operators.** Mindestens vier getrennt administrierte Validatoren mit eigenen Keys, ausgewogener Power und unabhängigen Ausfallbereichen für öffentliche Abnahme.
- [ ] **H8.2 — Geographic Network Laboratory.** WAN-Latenz, Paketverlust, verschiedene Serverleistung und geografische Trennung; gewichtete Quorum-Ausfälle testen.
- [ ] **H8.3 — Sentry Protection Layer.** Öffentliche RPC/REST/P2P-/Explorer-Dienste vom Validator trennen; Firewall, Limits, private Peers und Monitoring.
- [ ] **H8.4 — Secure Signer Architecture.** Operator-Wallet, Consensus-Key und P2P-Key trennen; Remote-/Threshold-Signer erst nach Versions-, Sicherheits- und Double-Sign-Tests; Seed bleibt offline.
- [ ] **H8.5 — Verified Snapshot Marketplace.** Unabhängiger Snapshot-Katalog mit Höhe, AppHash, Format, Prüfsummen, Anbieter und vertrauenswürdigem Anchor; kein Zwang zu einem kommerziellen Markt.
- [ ] **H8.6 — Quorum Risk Observatory.** Voting-Power-Konzentration, Betreiber-/Provider-Abhängigkeit, Ausfälle und >2/3-Quorum beobachten, keine AI-Konsensrechte.
- [ ] **H8.7 — Independent Recovery Certification.** State Sync, Cold Restore, Archiv-Wiederaufbau, Ausfall und fortgesetzte Blockproduktion unabhängig nachweisen.

**Abnahme und Empfehlung:** Alle sieben als Entwicklungsrichtungen empfohlen. Threshold-Signer bleibt optional. Persönlichen VPS schrittweise aufbauen; mindestens vier unabhängige Betreiber für Mainnet-Gate.

### H9 — INPINITY Generational Upgrade Protocol (P1)

**Schwachstelle:** Isolierter Import mit neuer Chain-ID ist kein Same-Chain-Binary-Upgrade.

**Referenzen:** [Cosmovisor](https://pkg.go.dev/cosmossdk.io/tools/cosmovisor), [Cosmos SDK Cosmovisor README](https://github.com/cosmos/cosmos-sdk/blob/main/tools/cosmovisor/README.md). x/upgrade und StoreLoader gemäß gepinnter SDK-Version.

- [ ] **H9.1 — Versioned Protocol Releases.** Commit, Binary-Hash, Go/SDK/Comet-Version, Modulversionen und eindeutige Release-Identität.
- [ ] **H9.2 — Native Upgrade Handler.** SDK x/upgrade, StoreLoader und Modulmigrationen nutzen; kein zweites Upgrade-System.
- [ ] **H9.3 — Complete Migration Inventory.** Bank, Staking, Distribution, Gov, Vesting, Authz, Feegrant, IBC und interne Indizes/opaque State vollständig inventarisieren.
- [ ] **H9.4 — Historical Liability Preservation.** Validator-Rewards, Creator-Ansprüche, Rarity-Reservierungen, Unbondings, Treasury und sonstige Verbindlichkeiten korrekt erhalten.
- [ ] **H9.5 — Same-Chain Digital Twin.** Isolierte echte alte/neue Binaries, identische Chain-ID und feste Upgrade-Höhe, verifizierter Vor-/Nach-State und Replay.
- [ ] **H9.6 — Coordinated Cosmovisor Deployment.** Vorab geprüfte Binaries mit gepinnten Hashes und genehmigtem Upgrade-Plan; keine ungeprüften automatischen Downloads.
- [ ] **H9.7 — Generational Recovery Protocol.** Fehlerhafte Migration, verspätete Validatoren, Abbruch und Wiederanlauf testen. Nach Finalisierung keine Historie zurücksetzen; koordinierte Korrektur.

**Abnahme und Empfehlung:** Alle sieben empfohlen. Lokale stake-Testchain erhalten, Upgrade-Lab isoliert, Mainnet neue genehmigte Genesis und Keys. Faktor 10^12 bleibt nur Testannahme alter sechsstelliger Basiseinheiten.

### H10 — Native Citizen, Creator and Tokenfactory Economy (P1)

**Schwachstelle:** Isolierte Citizen-/Creator-/Tokenfactory-Kandidaten müssen mit der nativen Ökonomie integriert werden.

**Referenzen:** [Osmosis Token Factory](https://docs.osmosis.zone/build/chain/tokenfactory/). SDK Vesting, x/authz und Collections nach gepinnter Version prüfen. Osmosis-Admin-Rechte nicht ungeprüft übernehmen.

- [ ] **H10.1 — Native Citizen Escrow.** Vorgesehenes 1.000-INPI-/365-Tage-Modell tatsächlich bank-backed abbilden; Rückzahlung, erneute Bindung, kein doppeltes Validator-Stake. Parameter noch final abnehmen.
- [ ] **H10.2 — Pyramid Origin Passport.** Chain-ID, Genesis-Identität, globale Slot-ID, nachgewiesene Berechtigung und Projekt-ID kryptografisch binden.
- [ ] **H10.3 — Unified Creator Registry.** Einzelne indexierte Projekte, Teamrollen, Werke, Lizenzen und Revisionen; begrenzte Abfragen, kein wachsender Gesamt-JSON-Rewrite.
- [ ] **H10.4 — Native Tokenfactory.** Eindeutiger Creator-Namensraum, eigene Denoms, Caps, Metadaten, begrenzte Mint-Rechte, unwiderrufliches Mint-Close; keine native INPI-Emission oder unautorisierter Zugriff auf Nutzerbestände.
- [ ] **H10.5 — Funded Creator Reward Settlement.** 13%-Reserve zweckgebunden; nachgewiesene, genehmigte und vollständig gedeckte Ansprüche, Wash-Trading-/Replay-Schutz.
- [ ] **H10.6 — Creator Lifecycle and Vesting.** Projektentwicklung, Milestones, Teamwechsel, Eigentumsübertragungen, finanzierte Vesting-Regeln, Revision und Einspruch.
- [ ] **H10.7 — Verified Ecosystem Integration.** Creator-Assets mit Wallet, Explorer, ISBP, DEX-Kandidaten, Inpinity City und AI-Herkunftsnachweisen verbinden. Kein ungeprüfter Transfer realer Assets.

**Abnahme und Empfehlung:** Alle sieben empfohlen; konkrete Citizen-, Claim-, Reward- und Transferregeln vor Aktivierung freigeben. Signierter End-to-End-Test Wallet → Escrow → Claim → Registry → Tokenfactory → gedeckter Reward.

### Gemeinsame wirtschaftliche und mathematische Regeln

Bestätigtes Ziel: uinpi/18, 100 Mrd. Brutto-Cap inkl. Genesis und Burns, Epoche 1 mit 100 INPI je Reward-MacroBlock, 45 Validator/Delegator, 13 Creator, 2 Rarity, 10 Chain Creator, 10 Community, 10 Humanity, 10 regulärer Burn. Netto 90 vor weiteren Burns; Sub-Batches 0. Humanity bei endgültig genehmigter Abwicklung 90/10. Keine zweite Emission; kein Burn-Remint. Beispiele sind keine aktive Geldpolitik.

```mermaid
flowchart TD
  B["MacroBlock / Reward-Ordinal"] --> M["Monetary Constitution / einziger Mint"]
  M --> R["Sechs finanzierte Reserven"]
  M --> U["Universal Burn Gateway"]
  H["Humanity / Slashing / genehmigte Burns"] --> U
  R --> L["Liability Ledger"]
  U --> C["Gross Cap / Supply Audit"]
  L --> C
  C --> A["Committed State / AI lesend"]
```

Burn-Beispiel: 10 Mio. Brutto, 1 Mio. regulärer Burn, 500.000 genehmigte Humanity-Abwicklung (50.000 Burn), 10.000 Slashing, 50.000 freiwillig = 1.110.000 Burn und 8.890.000 Supply. Verbleibende Brutto-Cap-Kapazität 99.990.000.000; zusätzlich Halving begrenzt.

```mermaid
flowchart TD
  T["Signierte TX"] --> E["Ante/Post Execution Receipt"]
  E --> B["Committed MacroBlock"]
  B --> I["ISBP deterministischer Index"]
  B --> P["Authentifizierter State-Proof"]
  I --> C["Vollständiger Teilnehmer-Census"]
  P --> C
  S["Verifizierter Rarity V1 Score >190"] --> C
  C --> F["Fund und deterministisches Budget"]
  R["Rarity Reserve"] --> F
  F --> W["Autorisierter Claim / Replay-Schutz"]
```

40 TX bei 16 TX je MicroBatch ergeben Gruppen 16/16/8; beispielhaft 34 erfolgreich, 6 fehlgeschlagen. Erfolg allein genügt nicht für einen Claim. Bei 100 INPI Beispielbudget und qualifizierten Gebühren 1/2/7/10 INPI: A Gleichverteilung 25/25/25/25; B Gebührengewichtung 5/10/35/50; C 50% gleich + 50% gewichtet = 15/17,5/30/37,5. Alle vor Caps/Kostenprüfung; keine beschlossene Auszahlung.

| Epochen-Kandidat | Letzte Reihe | Letzter Reward-Ordinal | Reward/Block |
|---|---:|---:|---:|
| 1 | 22.346 | 499.343.716 | 100 |
| 2 | 31.602 | 998.686.404 | 50 |
| 3 | 38.704 | 1.497.999.616 | 25 |
| 20 | 99.932 | 9.986.404.624 | ca. 0,000190734863 |

Reward-Epoche = zwischen Halvings; Reihe = 2n−1 Slots; Range-Commitment = geprüfter Bereich vollständiger Reihen. Genesis-Commitment-Grenze ist kein Halving. 6 s Zielintervall, kein Kalenderzeitversprechen. Rarity-Finanzierung 2% des Rewards mit festgelegter Integer-Rundung. Alle Werte Kandidat linearer Ordinal-Zuordnung.

### Trust, mathematische Pipeline und Infrastruktur

```mermaid
flowchart TD
  G["Genesis Passport"] --> T["Unabhängiger Trust Anchor"]
  T --> L["Light Client"]
  L --> H["Authentifizierte Header H/H+1"]
  H --> A["AppHash / State-Proof"]
  H --> D["DataHash / TX-Proof"]
  H --> R["LastResultsHash / Result-Proof"]
  A --> P["Universal Proof Passport"]
  D --> P
  R --> P
  P --> W["Wallet / Explorer / AI"]
  P -.-> X["Optionale externe Verankerung"]
```

T0 beobachtet; T1 Proof relativ zu übergebenem Root; T2 authentifizierter Light-Client-Root; T3 zusätzliche unabhängige Witness-Nachweise. Guardians keine zusätzlichen Konsensrechte.

```mermaid
flowchart TD
  N["Bedarf zukünftiger Reihen"] --> A["Berechnung A"]
  N --> B["Unabhängige Berechnung B"]
  A --> C["Exakter Byte-Vergleich"]
  B --> C
  C --> R["Vollständige Reihen / Range Manifest"]
  R --> V["Genehmigte Registry"]
  V --> P["Slot-Proofs / Rarity V1"]
  V --> AR["Unabhängige Archive"]
```

Reiner Ziffernspeicher in dezimalen MB bei konstant 6 s und linearer Referenz, ohne Merkle-/Archiv-/TX-Overhead:

| Zeitraum | ASCII | Zwei Ziffern je Byte |
|---|---:|---:|
| 4 Jahre | 42,048 | 21,024 |
| 20 Jahre | 210,24 | 105,12 |
| Erstes Halving Kandidat | 998,687432 | 499,343716 |
| 250 Jahre | 2.628 | 1.314 |

Vier gleichgewichtete Validatoren: 25% je Betreiber, bei einem Ausfall 75% und rechnerisch Quorum möglich (>2/3); keine Garantie für Liveness. Schlüsseltrennung, Sentry, Snapshot/Archive und unabhängige Betreiber bleiben Pflicht gemäß F2/F5.

```mermaid
flowchart TD
  A["Altes Binary / State"] --> T["Same-Chain Digital Twin"]
  T --> M["SDK Migrationen / Liability Preservation"]
  M --> G{"Invarianten und Replay bestanden?"}
  G -->|Nein| T
  G -->|Ja| R["Unabhängige Abnahme / Release Manifest"]
  R --> U["Genehmigter Upgrade-Plan"]
  U --> N["Neue Version an definierter Höhe"]
```

```mermaid
flowchart TD
  W["Wallet"] --> C["Citizen Escrow"]
  C --> S["Autorisierter Pyramid Claim"]
  S --> P["Origin Passport / Creator Registry"]
  P --> T["Tokenfactory"]
  P --> A["Digitale Assets / Werkhistorie / Teamrollen"]
  P --> V["Finanziertes Vesting / Rewards"]
  T --> E["Exchange-Kandidat"]
  A --> CI["Inpinity City"]
  P --> AI["AI Evidence"]
```

### Sieben gemeinsame Datenverträge und KI

| Vertrag | Verantwortlichkeit |
|---|---|
| Monetary State | Supply, Emission, Burns, Reserven und Liability |
| Pyramid Identity | globale Slots, Reihen, Range-Commitments |
| Execution Receipt | Signaturen, Gebühren und TX-Ergebnis |
| Entitlement Record | Berechtigung, Betrag, Empfänger, Claim-Status |
| Trust Certificate | authentifizierte Header/State-Proofs |
| Release Manifest | Versionen, Migrationen, Aktivierung |
| AI Evidence Record | Herkunft, Verifizierung, Interpretation |

Keine konkurrierenden Keeper oder Wissensarchitekturen. Rarity-Claims benötigen Pyramid Identity, Execution Receipt, Entitlement Record und Monetary State; Upgrades erhalten/migrieren alle Verträge. KI übernimmt nur authentifizierte oder klar als synthetisch klassifizierte Evidenz; keine selbstständige Änderung von Emission, Konsens, Rarity-Gewichten, Sanktionen oder eigenen Berechtigungen.

```mermaid
flowchart TD
  M["Monetary State / Burn / Rarity / Creator"] --> E["Economic Observatory"]
  P["Pi/Phi Pipeline"] --> MP["Mathematical Observatory"]
  R["Rarity Settlement"] --> F["Fraud Observatory"]
  V["Validator / Trust Proofs / Recovery"] --> S["Security Observatory"]
  U["Upgrade Reports"] --> D["Development Observatory"]
  E --> EV["Evidence Engine"]
  MP --> EV
  F --> EV
  S --> EV
  D --> EV
  EV --> CM["Counter-Mind / Holdout"]
  CM --> K["Memory Pyramid"]
  K --> DT["Digital Twin / schlecht-normal-super"]
  DT --> HR["Verbesserungsvorschläge / menschliche Freigabe"]
```

### Arbeitspakete und Entscheidungsvorlage

| Paket | Umfang | Priorität |
|---|---:|---|
| Monetary Integrity H1–H2 | 14 | P0 |
| Pyramid Economy H3–H5 | 21 | P0 |
| Mathematical Trust H6–H7 | 14 | P0/P1 |
| Production Infrastructure H8–H9 | 14 | P1, notwendige Sicherheitsvorbereitung parallel P0 |
| Creator Ecosystem H10 | 7 | P1 |

Alle 70 bei der Planung berücksichtigen. Pflicht vor Mainnet: F1–F6, native Einheiten, deterministische Geldpolitik, vollständige Burn-Abrechnung, Trust, unabhängige Betreiber, Recovery und Upgrades. Rarity/Creator jeweils vor eigener Aktivierung vollständig abnehmen. Externe Anker, Threshold-Signer und volle autonome Wirtschaft sind optional bzw. spätere Funktionen. P0-Blocker nicht durch optionale Erweiterungen verdrängen.

| Offene Auswahl | Empfohlener Kandidat | Alternativen / Vorbehalt |
|---|---|---|
| Rarity-Auszahlung | Gleichverteilung mit Manipulationsschutz | Gebührengewichtung; 50/50-Hybrid simulieren |
| Fundbudget | Begrenzte Reserve nach fester Formel | Nur Blockanteil; Kopplung an nicht rückgewinnbare Kosten |
| Reward-Beginn | Block 1 im Mainnet als Vorschlag | Block 2 wie Testprofil; DEC-002/007 explizit abnehmen |
| Halving | Nächster vollständiger Reihenabschluss | Vorheriger Reihenabschluss; exakte Formel freigeben |
| Trust | Light Client und unabhängige Witnesses zuerst | Bitcoin, später Ethereum optional |
| Citizen | 1.000 INPI / 365 Tage als bisheriger Kandidat | Wirtschaftlich erneut simulieren; genaue Policy offen |

**Abnahmeprozess:** Für jede lokale H-Referenz vorhandene Idee-/DEC-/F-Gates zuordnen, tatsächlichen Codepfad und Testname, Commit, CI/Betreiberbeleg, Abnahmestufe und Restabweichung dokumentieren. Eine bestandene Fixture ist kein Nachweis für eine produktive Schnittstelle. Neue Erkenntnisse zuerst gegen die neuesten main-Nachweise abgleichen. Keine Live-Migration, kein Reset, keine Geldbewegung, keine Konsensänderung durch diesen Eintrag. Ziel: Immutable Origin, Infinite Continuity, Monetary Conservation, Verifiable Intelligence, Generational Security.


### Entwicklungsnachweis — vollständiger Census, Burn und Store-Version

F1–F6 und H1–H10 (70 Architekturpunkte, ed10f106) bleiben verbindlich.
CI fb79824 repository-checks SUCCESS, Go unit/Vet/Build, native SDK,
State Sync und Cold Restore SUCCESS; letzte native network step cancelled
by documentation commit, not a confirmed test failure. ed10f106 repository
SUCCESS, Go still in progress at review. No completed singleton network
settlement evidence claimed yet.

- H3.3/H4.2/H4.3: eligibility.CompleteReceipts enumerates all committed
  observations for the historical block in canonical index order, earliest
  eligible receipt per owner, below-minimum excluded, duplicate or corrupted
  entries and bounded overflow fail closed. ReserveCompleteRarity requires
  exactly all canonical signed participants; omission, duplicate owner,
  under-fee and order-neutral split tests. Existing isolated SDK and network
  reserve callers now use strict path. Missing signatures may block fund;
  independent signature collection and final liveness/budget policy open.
- H2.3/H2.6: typed ApplyHistoricalSlash invokes the actual SDK staking
  operation in a cache and reconciles total supply decrease with both pool
  balances; SDK residual return is only one part. New tagged test actually
  undelegates then slashes earlier infraction, checks unbonding balance,
  replay and gross conservation. Redelegation and universal bank-level
  capture remain open.
- H9.2/H9.4: State schema v1->v2 migration moves exact monetary state into
  a versioned envelope with both-version and replay guards. Actual SDK
  x/upgrade handler in tagged test, version map, retained closed fund,
  genesis root, subsequent emission and same-chain restart AppHash.
  This is a storage migration rehearsal, not a stake->uinpi conversion,
  separate release binaries or live upgrade.
- H1.1/H1.3/H1.4/H1.7/F6: shared InitNative / SettleNativeBlock validate
  uinpi, 10^18 reduction and exact seven-account permissions, absent
  legacy mint authority; atomic issuance/F1. Guarded network overlay now
  consumes shared keeper adapter instead of duplicating integration logic.
  Regular release module registration and activation remain open.

All new tests require CI. No production gate closed. Normal daemon, live
Genesis, consensus, economic policy and operator state unchanged.

- H3.6/H3.7/H4.2: staged protobuf MsgRegisterRarityFund and MsgClaimRarity
  with explicit SDK signer annotations. Configured authority only, server
  derives fund terms and canonical receipts from trusted keeper, complete
  roster, no caller-supplied score, payout amount, destination or budget.
  Owner is the actual SDK signer for claim. New tagged test generates
  bindings with existing pinned Buf, registers actual SDK Msg service on
  the temporary native app before Load, signs two real Bank sends in one
  FundBlock, submits signed protobuf registration (omitted and wrong
  authority rejected), both signed claims and replay. Existing ABI/SDK
  integration, historical slash and storage migration run in same fixture.
  Candidate policy still requires all detached receipt signatures; no
  independent deadline/collection liveness or general fund budget policy.
  Generated bindings staged outside checkout; regular release registration
  and removal of fixture memo carrier pending CI. The two-participant test
  has an ABCI test hash, not a real CometBFT network block. New CI pending.

CI d48b357 (51024605865) found actual SDK cache iterator exhaustion
returns "invalid cacheMergeIterator" despite normal completion. Pinned
store/v2.0.0 implementation verified: Error() returns invalid on !Valid().
Roster now follows Valid()/Next(), checks errors while valid and propagates
Close() failure. No truncation or admission-rule relaxation. Full regression
still required. The staged Msg service and new integration tests are not
yet certified.

CI 52ea2a5: repository checks, Go unit tests, vet/build and AI/protobuf
checks passed; tagged Rarity service actually executed both signed claims,
rejected omission/unauthorized registration/replay, and historical
unbonding slash passed in both SDK fixtures. Both jobs then rejected early
upgrade handler registration (SDK BINARY UPDATED BEFORE TRIGGER guard).
Fix preserves the guard: old app commits H-1; pinned database image opens
as separate app, new handler registered at H only, migration and restart
checked on the new database. This remains a same-binary ABCI rehearsal,
not separate old/new release binaries or live migration. CI pending.

CI 7be0fa2 (51030136788) progressed through actual upgrade and checks,
then SDK downgrade protection rejected the reopened app without the last
completed plan handler. Pinned SDK x/upgrade/abci.go requires that handler
on restart. Register the same migration handler with reopened keeper;
assert it executed exactly once. No bypass or skip heights. New CI pending.

H2.2/H2.4/H2.6/H2.7: BurnPassport v2 now persists operation ID, chain/root,
denom, classification, height/ordinal and exact before/after supply and
external-burn counters at the existing replay-protected key. AuditBurns
is a bounded read-only full scan, fail-closed on budget/missing/invalid
records, validates per-record deltas, recomputes regular emissions via
monetary.Project, reconciles record sum to external burns and SDK supply.
Legacy records remain readable and explicitly counted without invented
provenance. Added tamper/missing/budget/legacy tests and actual tagged
post-upgrade restart audit. Not universal bank-level interception; no
redelegation or independent operator certification. Operation authority
still determined by privileged caller.

CI reliability: separate native network job (pinned digit dependencies,
12-minute step timeout, stage-only safe diagnostics) no longer depends
on serial Go tests reaching that step. Main push Go workflow concurrency
uses commit SHA, so each active main run can finish instead of being
cancelled by a subsequent docs/code commit; PR updates still cancel.
Tradeoff: overlapping main runs can consume more CI minutes. No tests
removed or production gates waived. No live migration.


65b0ce0: independent network CI job 157555946204 SUCCESS; real fund height
109, 2 INPI payout, invalid signature and replay rejected, closed fund
membership verified, 100 historical blocks matched across four nodes,
terminal signed power 300/400. Staged protobuf two-participant SDK test,
historical slash, v1->v2 same-chain state migration, retained upgrade
handler restart and burn audit passed. Repository workflow SUCCESS;
remaining serial Go regression in progress at review.

H3.6/H3.7/H4.2/F5: additional independent native network matrix variant
stages existing generated protobuf Msg service in a guarded disposable
binary after deriving the explicit fixture authority from generated account.
Two pre-signed opposing native sends at actual block 109, complete raw
transaction list and result commitment, each execution receipt membership
under signed successor AppHash. New --fund-roster proof rejects omitted
transactions, swapped receipts and wrong anchor. Strict scope: ALL block
txs must be successful supported direct native sends; no general proof
for unsupported txs, failed txs or zero-balance nonmembership. Two signed
registration/claim message types replace memo carrier in new variant;
omitted/unauthorized registration, both actual 1 INPI claims and replay
checked, closed two-owner fund proof, outage/restart/100 historical blocks.
Original confirmed memo fixture retained as independent matrix variant.
2s block interval and fixed 2-INPI budget only test parameters, not policy.
New CI pending; no claim that regular-msg network has passed yet, no
production wiring or independent operator certification. F1–F6 and all
H1–H10 gates remain binding.


### Rarity expiry queue candidate (H4/F6)
3388b9c repository checks SUCCESS; memo network and isolated protocol jobs
SUCCESS; regular-msg network and remaining serial Go regression in progress
at review. New expiry index uses canonical decimal ordinal/slot order,
maintained atomically with fund/reserve state. Fresh initialization marks
index complete; legacy stores require explicit bounded rebuild with full
held-reserve reconciliation, no partial migration. ProcessRarityExpiries
reads at most limit+1 keys, closes iterator before writes, atomically
releases due reserves in bounded deterministic batches; native candidate
settlement processes eight entries per block. Claims reject expired
ordinals independently of backlog. No bank transfer or mint from expiry.
Regression covers equal deadlines, backlog, future entry, corruption,
legacy rebuild failure, reserve/supply conservation and idempotent empty
sweep. Default eight/max sixteen are engineering candidates, not an
approved economic policy. Larger legacy histories need separate paginated
migration. CI pending. No production gate closed, no live activation.

CI 3388b9c regular-msg network job 157562036463 SUCCESS: actual two-owner
FundBlock, complete signed census, regular SDK claims, outage and 100-block
comparison. Memo regression and repository CI also SUCCESS. Serial Go job
157562036843 failed only at snapshot-follower restore: accepted/rejected
snapshot and failed fetch; no proven root cause. Prior 65b0ce0 full CI
SUCCESS. In accelerated disposable state-sync fixture retain all snapshots
(verified pinned SDK store/v2 manager prunes only when KeepRecent>0), require
common available snapshot height >=20 with nonempty chunks on both providers
before discovery. Hypothesis: rotating five-snapshot retention during slow
chunk fetch; this is a targeted mitigation, not confirmed diagnosis. All
light-client trust, real restore marker, truncated history, dual RPC AppHash
and HTTP proofs remain mandatory. No retries masking errors, no operator
config changes. Additional readiness regression; fresh CI required.


### Historical redelegation and block-settlement boundary (H2/F6)
473695d repository CI SUCCESS, tagged native SDK integration and memo
network SUCCESS; final regular-msg and serial Go regression in progress
at review. New real SDK fixture creates a second validator through a
signed MsgCreateValidator, calls BeginRedelegation, and applies the
existing historical slash adapter to an infraction at redelegation height.
Verifies actual source and destination token deltas separately, older
unbonding unchanged, gross preserved, external burn and supply equal,
replay rejected; existing versioned upgrade/restart follows this state.
VerifyBlockSettlement is a bounded read-only check of current ordinal,
SDK supply, cap, derived gross/regular burn, external burn and held
Rarity reserve. Tests unbooked actual BankKeeper burn in a discarded
cache, synthetic unexpected mint/burn, and balanced counter drift.
This is a precursor to the universal burn gateway, NOT interception of
all bank calls: offsetting unapproved mint/burn can evade net checks,
external authority and real module wiring still required. New tests
require CI; no production gate closed. Ordinary daemon and live state
unchanged.


### Native Monetary AppModule lifecycle (H1/H2/H9/F6)
bda0a25 repository CI SUCCESS, tagged native integration (historical
redelegation, unbooked burn detection, same-chain migration), memo network
and snapshot recovery SUCCESS at review; regular network and cold restore
still in progress. 473695d full reference CI SUCCESS.
New x/monetary/module.AppModule (consensus version 1) uses real SDK
RegisterModules, BeginBlock and EndBlock in the guarded native network
binary. Explicit order after disabled legacy mint callback and before F1
distribution/slashing, EndBlock last after all other modules/transactions.
First block initializes native permissions/supply; subsequent blocks
invoke existing atomic issuance/F1/expiry keeper. No duplicate MintFn
issuance. First-block ordinal 0 invariant now explicitly supported.
All four nodes query actual x/upgrade module version map and reconcile
end-block settlement observations with actual bank supply at two pinned
heights including restart. RPC event attributes are not independently
authenticated. Tagged SDK regression dispatches a real unbooked burn
through ModuleManager.EndBlock and requires rejection, plus clean success.
No live app registration, no full monetary export/import, no activated
v2 module migration, no public economic-policy authority. EndBlock fails
closed on unbooked changes; complete universal bank interception must
precede any production activation or the chain could halt. Fixed fresh
fixture start 1/2, existing test home guard, no upgrade of live state.
New CI pending; no F-gate closed.

CI bda0a25 final result: both native network variants and repository/
isolated protocol jobs SUCCESS; actual historical redelegation and
same-chain SDK regression SUCCESS (job 157574753865), snapshot sync
SUCCESS. Serial cold restore failed on CheckTx during rapid sequential
20-transfer fixture, no detailed error code previously retained. Possible
stale account sequence before SDK commit/recheck, not confirmed root cause.
Cold restore now waits for a committed successor via ABCI info and status,
validates exact execution result index/code (alternating 0/5), retains
first 100 historical block window, logs only numeric CheckTx diagnostics.
Disposable release-check block interval 400ms (other fixtures unchanged)
allows time for sequential signing without extending archival window.
No automatic resubmission or weakened evidence. Added regression mocks.
Also account for SDK baseapp.endBlock automatically appended mode=EndBlock
attribute when comparing native module settlement event. New CI pending.


### Monetary store archive / recovery boundary (H2/H9/F6)
a23c5fb repository SUCCESS, memo network with actual registered native
AppModule and EndBlock SUCCESS, isolated protocol SUCCESS at review;
regular-msg and serial cold-restore still running. New bounded exact
monetary KV archive preserves both ledger schema versions, fund state,
expiry index, observations, replay markers, validator-reward records,
burn passports. Domain-separated external SHA256 pin, canonical ordered
rows, known key namespaces, explicit size limits and empty-target-only
atomic import at identical chain/denom/height with matching SDK bank
supply and all monetary account balances. Validates monetary invariants,
external burn audit and exact held-reserve/expiry reconciliation, then
byte-identical re-export. Independent fixture database tests tamper,
wrong backing, replay and next-block equivalence; actual SDK tagged test
reimports monetary history into discarded cache after V2 upgrade,
retains closed fund and historical slash replay protection. Does NOT
export the complete SDK application, authenticate a canonical AppHash,
validate all receipt provenance independently, or implement arbitrary
height InitGenesis/production migration. Limits 16 MiB encoded archive,
20k rows, 10k burn records; paginated large-state protocol remains open.
No live state, genesis or ordinary daemon changes. New CI pending.


### SDK versioned migration registry candidate (H9/F6)
a23c5fb complete CI SUCCESS (51039781086,51039780970): both registered
Monetary AppModule native network variants, cold restore, snapshot sync,
SDK upgrade/restart, Go regression and repository jobs all passed.
Successor module UpgradeV2 advertises SDK consensus version 2 and
registers actual migration 1->2 via Configurator.RegisterMigration.
Explicit scoped RunScheduledMigration requires exact activation height
and existing V1 version, calls SDK ModuleManager.RunMigrations in cache,
checks V2 state and preserves every other module version. V2 block hooks
reject premature activation or missing V2 state. Existing real SDK
x/upgrade rehearsal now uses registry path on new app and restart,
asserting other version-map entries unchanged and one migration only.
This is not yet a full V2 production runtime registration nor separate
release binaries; no arbitrary-height InitGenesis or live upgrade.
Universal BankKeeper interception remains open; no production gate
closed. CI pending for archive and registered migration additions.


### Restricted BankKeeper burn port (H2/F6)
ffcdf1c and eac87f2 repository CI SUCCESS; Go unit and SDK integrated
archive/registered upgrade steps passed at review; remaining network and
cold-restore results pending. New BurnGateway implements the pinned SDK
staking and governance bank interfaces, backed by the same real bank
keeper and ledger. Only positive uinpi burns from bonded/not-bonded
staking pools and gov account in FinalizeBlock at the current ordinal;
explicit mint denial. Uses exact module balance and supply deltas and
existing atomic BurnPassport accounting, plus a persisted deterministic
sequence included in archive validation/recovery. Failed burns do not
advance it. Actual SDK test routes two gov-account burns in a discarded
cache, rejects mint/foreign denom/other module/check mode/unfunded burn,
verifies supply, gross, two passports and sequence roundtrip. The port
is NOT wired into SDK staking/gov dependency injection yet, and does not
authenticate the higher-level slash or deposit decision. Do not mix with
operation-level burn wrappers for the same burn. Sequence is accounting
identity, not upstream replay prevention. Universal interception, all
other bank consumers, complete production authority and independent
validator acceptance remain open. No live migration or ordinary daemon
change. New CI pending.


### SDK consumer constructor rehearsal (H2/F6)
d9b6d56 repository CI SUCCESS and Go unit/tagged native tests passed at
review; full network/cold-restore CI still pending. Pinned SDK gov
DeleteAndBurnDeposits calls BurnCoins with an empty set on empty deposits.
The gateway now accepts an empty set ONLY for permitted source, valid
FinalizeBlock/current ordinal/native profile and reconciled ledger; no
passport/sequence or bank mutation. Separate narrow staking and governance
ports reject cross-source burn calls and do not expose mint methods.
Actual SDK staking.NewKeeper with existing fixture store and hooks runs
historical redelegation slash through restricted bank port in discarded
cache, verifies full multi-burn accounting, and compares exact settlement
and source/destination validator state with independently run existing
operation adapter on same starting state. Actual gov.NewKeeper with
restricted port executes SDK ChargeDeposit (30 base units, 15 refund,
15 burn) and empty DeleteAndBurnDeposits on seeded disposable deposit,
checks removed records, sequence and passport/supply reconciliation.
This proves constructor-level consumer integration only: no authenticated
slashing evidence or actual proposal cancellation Msg, no runtime DI
replacement in ordinary daemon or native network yet. Scoped runtime
binding is a distinct step; Cosmos depinject resolves other narrower
interfaces too, so no unreviewed global bank replacement. All new tests
require CI. No production gate closed, no live migration.


### Guarded runtime bank dependency injection (H2/F6)
36f9316 repository SUCCESS, Go unit/actual SDK constructor tests and
isolated protocol job passed at review; native network and serial cold
restore still running. New NativeBurnDI uses two exact interface-typed
providers before AppConfig (pinned depinject v1.2.1 resolution rules),
not a global concrete bank wrapper with implicit interface ambiguity.
Staking/gov modules receive narrow ports; raw BaseKeeper remains for
Monetary and other consumers. Dedicated temporary SDK overlay and CI
case signs real MsgSubmitProposal and MsgCancelProposal, rejects other
proposer and repeated cancellation, checks actual 2 INPI deposit, 1 INPI
refund/burn, persisted passport and sequence, continued issuance. Also
executes current-height slash through actual runtime-injected staking
keeper in discarded cache (not authenticated evidence). Candidate test
params only, not production governance policy. No ordinary daemon or
four-validator DI integration yet. Existing test variants retained.
FinalizeBlock-only port does not implement successful cancellation gas
simulation yet; native key rotation fee pool, IBC voucher/native and
other bank consumers require explicit policy review. CI pending. No
production gate closed or live migration.

CI configuration correction: 4e36d8c had a duplicate timeout-minutes
key in the added step; restored separate 8-minute limits for both SDK
steps. Invalid workflow was rejected before Go jobs started, not an
application test failure. New complete CI required.

CI da271c5: repository, Go unit/vet/build, existing native SDK and
isolated protocol jobs passed, memo network SUCCESS. New runtime DI
fixture compiled, initialized and successfully submitted signed proposal;
failed at test line 97 comparing sdk.Coins with protobuf []sdk.Coin.
Normalize actual slice to sdk.Coins for exact comparison, not a change
to balances or expected amount. Cancellation and injected slash have not
yet passed this new runtime test. Fresh CI required.


### Monetary archive row-page transport (H9/F6)
New archive_pages.go adds deterministic ordered row pages over the
already validated bounded V1 export, domain-separated SHA256 previous
links, page index and original archive identity, externally pinned
manifest (header, row/page count, final link). Bounded reconstruction
rejects missing/reordered/tampered pages, changed manifest backing and
wrong pin; reconstructs exact V1 archive and delegates atomic import to
existing empty-store/bank-backing and invariant checks. Go regression
extends independent store recovery and next-block equivalence test.
Engineering limits: 256 rows / 1 MiB per page; original V1 20k rows,
16 MiB encoded archive and 10k burn audit limit remain. This is segmented
transport, not yet streaming/paginated reads from a large SDK database,
not an AppHash proof or complete SDK backup. CI pending. No live change.


### Part 2 — combined native network governance burn (H1/H2/H3/H9/F5/F6)
Baseline 69436fe: repository CI 51048482646 and Go CI 51048482495
all seven jobs passed, including signed isolated Runtime DI, both native
network profiles, state sync and cold restore. The earlier type assertion
was corrected by cfb17a7. Archive row pages accepted at baseline.
Next increment composes the already tested narrow NativeBurnDI into the
regular-Msg four-validator overlay only. Retains the memo control profile.
After the existing complete two-participant Rarity settlement, submits a
real signed SDK governance proposal, rejects cancellation by the other
signer, cancels with the proposer, then rejects replay. Checks deposit,
refund, native supply delta, sequence and full EndBlock settlement;
all four local stores must agree after restart. New CI pending. No
successful gas simulation, authenticated slash evidence or independent
operator claim. Sequence observation is not an independently verified
state proof. No ordinary daemon activation, no production gate closed.

Additional owner-approved direction: [AI knowledge recovery checkpoints](AI_LEARNING_EPOCHS.md#100-block-wissensstand-und-recovery-part-2)
bind versioned evidence, model/configuration, source inventory and
recoverable artifacts to a future 100-block checkpoint. Separate from
consensus, private content and existing 12-block learning reports.
No automatic activation or extra reward; checkpoint is not a monetary
or Genesis state proof.


### Part 2 — verified combined network baseline and PFCS candidate

At b4b5706 all seven jobs passed (Go CI 51051497110 and repository CI 51051497041), including combined regular Rarity/Governance burn, EndBlock settlement, restart, and cold restore. Local multi-node evidence only; no gate closed. [PFCS/CAF V1](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md) is a new non-consensus geometry/knowledge candidate; pure bounded integer code and tests, no application integration or monetary rule change. New CI pending. P0 F1–F6, burn simulation, remaining SDK paths, and independent network evidence retain priority.


### PFCS progressive resolution follow-up (non-consensus)

Owner confirms growing post-Genesis geometry. Section 8 of [PFCS/CAF](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#8-wachsender-himmel--progressive-celestial-resolution) derives complete rings from explicitly supplied verified/view slot prefixes, not unapproved height mapping. Pure Go projection and error tests added; prior repository CI passed and prior Go unit/vet/build passed at review, complete prior Go workflow still running. No production gate closed. No migration or monetary change.


### Geometry Atlas follow-up (non-consensus)

PFCS baseline 4dbc214 full Go and repository CI passed. Progressive resolution 3c3035a repository and Go test/vet/build passed; remaining network jobs pending at review. New independent axial lattice and exact Platonic templates with topology tests and offline atlas pin, see PFCS section 9. No application activation, no production gate closed; P0 F1–F6 and H1–H10 remain release priorities.


### Celestial registry follow-up (non-consensus)

Full Go and repository CI passed at 3c3035a and eebe483. PFCS section 10 adds bounded offline catalog, lineage, four source-transcribed ICRS stars and Summer Triangle asterism, growing projection and map digest. No independent source artifact authentication, no SDK wiring, new CI required. F1–F6 and H1–H10 remain release blockers; no migration.


### Celestial source/recovery candidate (non-consensus)

Full repository CI 51063448651 and Go CI 51063448637 passed at f815483 (all seven jobs). PFCS section 11 introduces bounded normalized CSV adapters, source manifest and offline recovery receipt with catalog/atlas/map recomputation. Derived fixtures are not provider originals. New CI pending. No P0 gate closed, no production activation, no live migration. F1–F6 and H1–H10 remain release priorities.


### Temporal geometry candidate (non-consensus)

Full repository CI 51070836783 and Go CI 51070836791 passed at 6fec288. PFCS section 12 introduces exact-time bounded ephemeris frames and temporal map digest over pinned static recovery and synthetic ephemeris inputs. No provider data or astronomical prediction claimed; no P0 gate closed. F1–F6 and H1–H10 remain release priorities. New CI pending; no migration.


### Horizons source archive candidate (non-consensus)

Full repository CI 51073976107 and Go CI 51073976227 passed at 0270bef. PFCS section 13 adds explicit local Horizons capture and offline pinned archive normalization with synthetic Python-to-Go cross-check in Go CI. Direct provider retrieval unavailable at development; no real response or format certification claimed. No production gate closed. F1–F6 and H1–H10 remain release priorities; no migration.

CI correction: 4b398a5 Go workflow 51095831470 was rejected before any job started because the insertion corrupted YAML. Reconstruct the workflow from the last successful 0270bef version and insert exactly one offline Horizons step, retaining all original steps byte-for-byte. Fresh CI required; no new tests claimed passed.


### Constellation atlas candidate (non-consensus)

Corrected Horizons CI 51096012263 accepted workflow and passed Go tests and Python-to-Go Horizons step at review; full network workflow pending. PFCS section 14 archives actual Roman 1987 identification data from pinned Astropy upstream, 357 rows / 88 IDs, B1875-only integer classifier with explicit rounded edge convention and SHA-256 atlas pin. New Go tests pending. No P0 gate closed, no ICRS transform, no production activation or migration.


### Celestial Explorer candidate (non-consensus)

Full Go and repository CI passed at 2ec2db8 and 42c8adb. PFCS section 15 adds local read-only Explorer view, allowlisted source assets, exact BigInt projection, model extent and study export with explicit evidence limits. New tests and CI required. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Celestial Explorer V2 candidate (non-consensus)

7454658 repository-checks 51100836095 passed including mobile Celestial navigation/export. Its full Go workflow remains in progress at review. Add separate camera/solid rotation, exact-coordinate wireframe artifact and reference tests; CI required. No P0 gate closed, no migration, no live state claim.


### Temporal Explorer candidate (non-consensus)

Full repository and Go CI at eea6cdf passed (51102098738, 51102098978). PFCS section 17 adds browser-only exact-time archive navigation with explicit evidence label, supplied manifest pin and table integrity. Provider authenticity, real response availability and on-chain activation remain open. No P0 gate closed; no migration.


### AI Celestial Laboratory candidate (non-consensus)

Time Navigator CI 51110933536 / 51110933469 in progress at review. Add read-only celestial hypothesis report, fixed policy, catalogue pin, alternative triples, and existing commitment helper. No independent holdout or learning claim; new CI required. F1–F6 and H1–H10 remain release priorities; no migration.


### AI Celestial Explorer candidate

At 5e69d85 AI Python suite passed, remaining repository and Go jobs in progress at review. Add fixed read-only same-origin AI bridge, report identity/hash check and alternative-triple display/export. New CI required. No training, promotion, P0 gate closure or migration.


### AI Celestial hash correction and Flower symmetry candidate

2a7f4ca Go CI 51112996508 passed; repository 51112996641 failed mobile browser report hash after successful 89 bridge/unit tests. Existing Python language-report domain ends in literal backslash-zero, unlike catalogue NUL. Correct browser only, preserve historical hashes. New CI needed. Add bounded read-only D6 axial symmetry study; no SDK, P0 closure or migration.


### Knowledge Continuity study candidate (non-consensus)

845737d repository-checks 51117343620 passed, including repaired browser hash and Flower symmetry suite; Go 51117343945 in progress at review. Add local bounded 100-block study history, original catalogue bytes, replayed reports, missing windows and externally pinned lineage. No active AI snapshot, authenticated chain anchor or on-chain write. New tests pending. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Genome V3 recovery candidate (non-consensus)

c2e371a AI Python suite passed at review (51118633677), remaining workflows pending. Add selected 26-artifact V3 recovery and separate study link, preserving existing frozen roots and continuity format. Synthetic fixture tests added; actual owner-local snapshot and full runtime/active learning recovery unverified. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Paged Knowledge Continuity candidate (non-consensus)

3297702 AI Python suite passed at review (51119530036), remaining workflows pending. Add immutable pages, content reuse, legacy passport import, semantic full-prefix verification and historical lookup beyond the previous 64-entry limit. Test fixture spans 131 passports, three pages, one content blob; new CI required. No independent chain anchor, production-scale benchmark or full private Genome archive claim. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Independent knowledge verification candidate (non-consensus)

44be8fd repository-checks 51120543230 passed including paged archive tests; Go workflows in progress at review. Add Go study page and content integrity verifier, existing CLI extension and fresh Python-to-Go cross-check in CI. No semantic replay or authenticated chain anchor claimed by Go; no P0 gate closed, no migration. F1–F6 and H1–H10 remain release priorities.


### Knowledge Merkle Index candidate (non-consensus)

fe6a39b repository-checks 51121561400 passed and Python-to-Go history cross-check passed in 51121561434; remaining Go jobs pending at review. Add local derived SQLite membership index and portable Go/Python proofs over existing study passports. New CI required. Index construction still replays full prefix; no signed chain anchor, nonmembership proof or production-scale performance claim. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Signed knowledge association candidate (non-consensus)

cb0ae4b Python AI suite and Python-to-Go Merkle witness cross-check passed at review (51123914103 / 51123914210); remaining CI pending. Reuse checkpointverify signed H/H+1 and portable study proof with explicit external successor/index/network/genesis/window inputs. Disposable cold-restore drill extended to actual signed 100/101 and peer/corruption cases. New CI required. No historical publication or application state proof, no P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Native knowledge checkpoint keeper candidate

Signed knowledge association c78e65d passed repository 51124867768 and Go 51124867805; Merkle index cb0ae4b also fully green. Add private SDK keeper transition at reserved new prefix 7, authority comparison, membership witness, expected predecessor and separate window/inclusion heights. Tests prepared; new CI required. Legacy genesis export intentionally fails closed for populated checkpoint state. No message routing, actual signed submission, full codec, app-state proof, production activation or migration. No P0 gate closed; F1–F6 and H1–H10 remain release priorities.


### Versioned checkpoint recovery candidate (isolated)

13edb6f repository AI Python suite passed at review (51127433065); remaining repository/Go keeper and network tests still pending (51127433172). Add separate tagged versioned archive codec combining legacy AI state and checkpoint records, detached pin, head/lineage validation, exact roundtrip and atomic import. Tests prepared; new CI required. Original app genesis guard retained. No actual signed submission, authenticated state proof, app codec activation, P0 gate closure or migration. F1–F6 and H1–H10 remain release priorities.


### Knowledge message and query admission candidate

13edb6f repository 51127433065 passed, isolated AI candidate job in 51127433172 passed at review; 505bc93 AI Python suite passed, other jobs pending. Found tagged keeper filter omitted TestCheckpoint; fix filter to run recovery and checkpoint tests. Add signer-annotated protobuf service, provisional deterministic proof gas, exact-window query, DIRECT signature and isolated router tests. New CI required. Actual signed ante/FinalizeBlock, app genesis integration, state proofs and mainnet calibration remain open. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Signed knowledge ABCI transaction candidate

046b682 repository jobs 51129375640 succeeded at review; tagged recovery/message/router and remaining Go tests 51129375806 pending. 505bc93 legacy tagged job passed but its filter did not select the new archive tests. Add separately configured temporary account-authority overlay and signed ABCI transaction drill with actual Python index witness, negative ante/admission tests, duplicate rollback, paid fee, committed record and cold restore/continuation. New CI required. No independently signed network header/state proof, production authority or app genesis codec activation. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Knowledge state proof candidate (isolated)

505bc93 full CI succeeded; 046b682 tagged AI message and recovery suite succeeded (51129375806), remaining jobs pending at review. Signed ABCI drill 1caeca3 still awaiting execution evidence (51130508433). Add fixed AI store/key proof verification, record digest and witness binding, signed actual-inclusion successor CLI, and extend signed ABCI test to committed historical query proofs and restore. New CI required. No positive real-network signed state-proof acceptance yet; no P0 gate closed, production wiring or migration. F1–F6 and H1–H10 remain release priorities.


### Gap-aware knowledge scheduler candidate

1caeca3 full Go CI jobs 51130508433 succeeded, including signed ABCI admission and cold restore; repository 51130508517 succeeded. fe2bac7 repository 51131585886 succeeded, Go/state-proof tests 51131585852 pending at review. Add explicit local scheduler plan/capture/prepare with supplied observed tip/head, independent archive/index pins, missing-window handling and unsigned work output. New CI required. No authenticated head acquisition, automatic broadcast, background process, active AI mutation, P0 gate closure or migration. F1–F6 and H1–H10 remain release priorities.


### Proof-backed scheduler observation candidate

1caeca3 full CI passed; fe2bac7 repository and isolated tagged state-proof tests passed (51131585886 / 51131585852), remaining Go jobs pending at review. 6544346 scheduler Python AI tests passed (51132720192). Add same-root nonempty head/record verification, signed adjacent observation CLI, bounded loopback capture and archive reconciliation. New CI required. Empty-head proof, positive real-network combined observation, independent trust and production authorization remain open. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Knowledge History Explorer candidate

6544346 scheduler repository and Go CI passed (51132720192 / 51132720149); 3c340fc observation repository CI passed (51134127793), Go 51134127810 pending at review. Add local browser history and portable witness verification with explicit archive/index pins, no upload or writes, mobile Python-vector test and separate evidence labels. New CI required. Authenticated empty head, positive combined network observation, freshness and production integration remain open. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Authenticated empty knowledge namespace candidate

3c340fc observation repository and Go CI fully passed (51134127793 / 51134127810); 87165a3 repository CI passed including mobile browser archive/witness tests (51135705306), Go pending at review. Add whole-prefix IAVL nonmembership, signed observation absence mode, explicit read-only RPC capture and advisory zero-head plan. Extend signed ABCI test with legacy registration, actual pre-admission absence and populated-prefix counterexample, historical restore. New CI required. Unprovable empty store fails closed. Positive combined network observation, independent trust, first real network submission and production admission remain open. No P0 gate closed, no migration; F1–F6 and H1–H10 remain release priorities.


### Real network knowledge cycle candidate (disposable)

87165a3 full CI passed (51135705306 / 51135705296); c5c6c0f repository CI passed (51137031901) and tagged AI app absence proof tests passed (51137031546), remaining Go jobs pending at review. Add guarded four-validator AI overlay with first signed network submission, real scheduler archive/index, empty/head/record and signed successor proof checks, two-node report comparison and four-node immutable record check after duplicate/unauthorized transactions. New CI required. No independent operators/trust, active learning, production authorization, P0 gate closure or migration. F1–F6 and H1–H10 remain release priorities.


### Multi-epoch knowledge continuity candidate

c5c6c0f and fa9c51c full repository/Go CI passed. First actual signed four-validator knowledge submission confirmed window 100 at height 105, 400/400 signed power and four matching records (51138699266, job 157928324354). Extend existing guarded fixture with rolling retained header verification, three further signed epochs, stale predecessor rejection, intentional gap, deduplicated content and historical proofs on restarted validator. New CI required. No independent operators/trust, active AI, production authority, P0 closure or migration; F1–F6 and H1–H10 remain release priorities.


### Persistent observation journal candidate

fa9c51c first network cycle fully green; a09d4f6 repository 51141451705 passed, multi-epoch Go 51141451781 in progress at review. Add immutable policy-pinned observation evidence journal, full paired verifier replay, externally retained tail, atomic exclusive publication and bounded recovery; extend disposable network drill with disk-prefix reload and final replay. New CI required. Historical evidence does not refresh trust, prove independent peers, or authorize execution. Full transaction evidence export, active AI continuity, production authorization and F1–F6/H1–H10 remain open. No P0 closure or migration.


### Portable knowledge evidence vault candidate

a09d4f6 full CI passed (51141451705 / 51141451781), four admitted windows at 105/209/406/505, two distinct contents, 16 validator comparisons, four restarted-node proofs (job 157937969812). a6e6716 repository 51143297227 passed; Go journal replay 51143297170 pending. Add bounded portable public evidence package, strict successful direct SDK message verification, exact admission successor and full archive/journal lineage, fresh-directory restore and real fixture transaction recovery tests. New CI required. No independent trust, full active AI backup, production authorization, P0 closure or migration; F1–F6 and H1–H10 remain release priorities.


### Private active lesson-core continuity candidate

273b33f repository CI 51145218953 passed; Vault Go 51145218799 and journal network replay 51143297170 pending at review. Add actual lesson-core ordered snapshot and exact deterministic restoration with detached pins, derived state commitments and explicit local salted association to a verified public vault window. Synthetic network fixture and regression tests prepared. New CI required. Private plaintext must not be published; no full AI state, historic existence claim, on-chain association, production authority, P0 closure or migration. F1–F6 and H1–H10 remain release priorities.


### Private Memory evidence and recall continuity candidate

54f95a5 repository CI 51146651096 passed; Go/network 51146651200 pending at review. 273b33f repository and ordinary Go/native jobs passed; full vault network 51145218799 pending. Add existing Memory ledger replay with original checkpoint, exact review links, two recall artifact profiles and adaptive plan reconstruction, exclusive local restore and synthetic integration tests. New CI required. Other evidence dependencies, coherent multi-store snapshot, source provenance, encryption, native privacy commitment and production authorization remain open. No P0 closure or migration; F1–F6 and H1–H10 remain release priorities.


### Image Studio continuity and local acceptance

273b33f and 54f95a5 full CI passed; 3347934 repository/ordinary Go/native jobs passed, full Memory network pending at review. Existing generator assets confirmed present in main, local launcher omitted visual-memory opt-in. Preserve original image code, add direct route, explicit optional managed start flag, exact served-asset/capability diagnostic and synthetic Chrome regression. New CI required. Owner browser state not inspected; no private data migration or reset. Dictionary/model recovery and F1–F6/H1–H10 remain open; no P0 closure or live migration.


### Private visual recovery and mobile generator correction

3347934 repository and Go CI fully passed (51147827048 / 51147827176). 9eb7fdb Go 51150195002 passed; repository 51150195042 failed focused mobile overflow assertion after four style renders/PNG export. Correct intrinsic layout, preserve strict viewport assertions and add geometric construction diagnostics. Add explicit private visual snapshot with separate browser/server data, original validator, exact reconstruction and sequence watermark. New CI required. No independent capture root, full AI backup, private encryption, production authorization, P0 closure or migration. F1–F6 and H1–H10 remain release priorities.


### Dictionary source replay candidate

2806d72 repository 51153860338 passed, including mobile InpImage and visual snapshot checks; Go 51153860382 pending at review. Add streaming original dictionary source recovery, exact existing schema/row fingerprints and Registry re-import into fresh database with explicit mappings, bounded expansion, detached pin and tamper tests. New CI required. No independent source provenance, upstream dump closure, active AI integration, P0 closure or migration. F1–F6 and H1–H10 remain release priorities.


### Character model dependency replay candidate

2806d72 full CI passed; 38189ee dictionary repository 51155848368 passed; Go 51155848183 not fully accepted at review. Add original character-model report replay against restored dictionary sources, baseline dependency closure, exact scores/artifact comparison and original model inventory-compatible restoration. New CI required. Historical PDF and other unresolved evidence dependencies, coherent unified snapshot, private encryption, independent benchmarking and production admission remain open. No P0 closure or migration; F1–F6 and H1–H10 remain release priorities.


### Unified private recovery composition candidate

59d2f58 model repository 51157238033 passed; model Go 51157238124 pending at review. Dictionary repository 51155848368 passed. Add fixed-slot unified manifest with five required components, optional historical Genome V3, explicit detached selection and model/dictionary dependency, ordered Merkle root and declared-row proof, full replay and isolated restore integration tests. New CI required. Private plaintext, independently captured components, unresolved source/runtime dependencies, no production authority or active-state admission. No P0 closure or migration; F1–F6 and H1–H10 remain release priorities.


### Coordinated SQLite recovery candidate

048f92b repository CI 51158691999 passed; Go 51158692062 pending at initial review. Add four-database SQLite writer barrier with bounded copy budgets, temporary copies, early reservation release, original five-component verification and separately pinned capture receipt. Actual contention/WAL/rollback and recovery tests prepared. New CI required. No independently authenticated capture time, full application transaction consistency, atomic browser capture, private encryption or native admission. No P0 closure or migration; F1–F6 and H1–H10 remain release priorities.

### P0 Protocol Freeze — gemeinsame Kandidatenprüfung

1a439b7 repository-checks und go-ci erfolgreich bei Abruf. Drei zusammenhängende Verbesserungen: (1) expliziter gemeinsamer Block-/Slot-/Reward-Startvertrag, (2) durchgängige Epochen- und Gross-Cap-Projektion über vorhandene Arithmetik, (3) identische feste Go/Python-Grenzvektoren und Abgleich mit der endlichen Genesis-Referenz. Details im [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md); Bezug 1C, 3A, 3C, F3, F6, H1, H5. Neue CI und unabhängige Abnahme erforderlich; keine Checkbox geschlossen. F1–F6 und H1–H10 bleiben verbindlich. Keine aktive Policy, kein SDK-Wiring, keine Live-Migration.


### Encrypted private genome transport candidate

1a439b7 full CI passed (51160134467 / 51160134666); unified/model/dictionary full CI also passed. Integrate after 7c4404b, preserving offline protocol candidate vectors. Add native age file transport, bounded fixed inventory, explicit primary/recovery recipients, detached ciphertext and original private pins, fully authenticated decrypt and semantic replay before exclusive plaintext-package restore. Actual synthetic age tests mandatory in new repository CI. Plaintext staging, trusted local runtime, key handling and no scale benchmark are explicit limitations. No native admission, independent historical capture proof, P0 closure or migration. F1–F6 and H1–H10 remain release priorities.


### Governance Burn Passport verification (H2/F5/F6)
1a439b7 incorporates 44 commits since 69436fe, including b4b5706 native
network scoped burn DI, celestial and private AI recovery. All seven CI
jobs passed (51160134666 / 51160134467); actual signed runtime governance
submit/cancel and injected staking slash passed (job 158002944590).
Preserve subsequent protocol candidates as well (base 7d55797).
Extend checkpointverify with --governance-burn: narrow existing V1 native
fixture, single successful MsgCancelProposal, signed H/H+1 relative to
supplied successor, prior and following Monetary state and bank supply
memberships, committed BurnPassport and sequence membership (six total).
Recompute operation ID, regular issuance via monetary.Project, 1 INPI
external burn and 89 INPI net supply delta. Network test captures actual
proofs and rejects wrong-height ledger, swapped passport key and wrong
anchor. No changes to keeper, genesis, live state or economic policy.
Does not prove independent chain trust, all burn paths, general cancellation
policy or independent operator acceptance. New CI pending. No P0 gate
closed; F1–F6 and H1–H10 remain release priorities.


### P0 Merkle Freeze — gemeinsamer Byte-Corpus und Release-Bindung

Basis d8386e4: repository-checks bestanden; Go CI noch in Arbeit.
7c4404b repository-checks bestanden; Go CI noch in Arbeit.
Drei Verbesserungen zu F4, Ideen 302/366 und Release-Evidenz:
(1) gemeinsame Byte-Preimages und 1–5-Leaf-Roots einschließlich
uint64-Reihenbreitengrenze, (2) separat gepinnter versionierter
Merkle-Descriptor ohne Genesis-Root-Änderung, (3) optionale Bindung
von Descriptor und Corpus an bestehendes release_check.
[Details](MERKLE_ENCODING_AUDIT.md). Neue CI erforderlich; keine
formelle Freeze-Freigabe oder unabhängige Abnahme, keine P0-Schließung.
Keine Live-Migration; F1–F6 und H1–H10 bleiben verbindlich.


### Supply-changing source inventory (H2.5/H2.7)
Base afdf099 retained. At review d8386e4 repository and memo
network passed (51166528738 / 51166528195); new governance proof regular
network and remaining serial/AI jobs still pending. Add read-only
cmd/supplypaths inventory over go list -mod=readonly -deps -json of
ordinary daemon plus untagged monetary candidate. Uses Go AST rather
than text grep: records selected supply-changing selector calls, method
references, direct calls and declarations; package, filename, line and
function context, explicit review category, deterministic source digest
and module identities. Includes SDK/IBC/project and cosmossdk.io/x
packages, explicitly lists excluded modules. Bounded source read,
rejects selected module replacements and parsing/listing failures.
CI prints grouped evidence with source digest, and requires IBC and
bank findings. No call graph, interface dispatch, tagged overlay,
reflection, indirect bank store writes or runtime authorization proof;
lexical inventory is NOT universal coverage. No release gate closed.
No live migration, genesis, consensus or keeper changes. CI pending.


### Private opaque genome admission candidate

7d55797 repository 51166323629 passed (real age tests); Go 51166324177 pending at review. Preserve d8386e4 signed governance burn evidence. Add local recovery-verified salted opening and public allowlist, cross-language vector, isolated prefix-8 keeper with monotonic 100-block admission, gap/authority/rollback guards and fail-closed old export/import. No SDK registration, independently verified hidden opening, production authorization or full genesis codec yet. New CI required. No P0 closure or migration; F1–F6 and H1–H10 remain release priorities.


### P0 Native Monetary Release — typed assembly candidate

Base fd41f75 preserves the SDK/IBC supply source inventory. At review
afdf099 repository checks passed (51167774858); Go CI 51167774681
pending. Three improvements: (1) move the disposable network's actual
SDK AppModule registration into an internal typed pre-Load assembly
seam under chain/app/native_candidate.go, without changing ordinary New;
(2) fail closed on legacy mint privilege, missing or unblocked native
accounts, incorrect permissions, unexpected mint accounts, incorrect
denom/power and non-fixture identity. Transfer voucher permissions remain
and native IBC supply interception is NOT established. Negative tests and
ordinary architecture nonactivation regression added. (3) bind actual
selected disposable binary and exact four-node Genesis bytes, chain ID,
unit profile and fixture activation height into the network report,
recheck bytes after restart. Existing four-validator tests now exercise
the typed assembly helper. No reproducible independent build certificate
or external trust claimed. First issuance at 2 is a fixture convention,
not DEC-002 closure. Store mounting, order, legacy mint callback and
fixture-only Msg/receipt routes still come from the guarded overlay.
No ordinary native release binary, production activation, live migration,
or F/H gate closure. New CI required. Continue regular Genesis lifecycle,
configuration and independent release tests before any native release.


### IBC supply separation (H2.5/H2.7)
Base 325cfd2 retained. d8386e4 regular-msg network job
158025142024 SUCCESS (actual governance cancellation proof with six
historical memberships); serial Go and memo network SUCCESS, isolated
AI still running at review. fd41f75 repository SUCCESS, supply path
inventory step passed as serial job reached later SDK steps; remaining
network and recovery CI pending. Pinned IBC-Go v11.2.0 transfer
expected_keepers.go and relay.go reviewed at upstream lfdt-ibc/ibc-go.
New IBCTransferBank restricted port implements exact transfer bank
interface. Only transfer module can mint/burn single positive canonical
ibc/<uppercase SHA256> vouchers, with atomic bank delta and unchanged
native uinpi supply checks. No native mint/burn, no Monetary passport for
foreign voucher activity. Ordinary transfer/escrow APIs remain SDK
operations. Guarded --burn-runtime overlay constructs the actual IBC
transfer keeper with this port; regression uses actual native escrow and
unescrow and checks total escrow, bank and unchanged Monetary ledger;
actual voucher mint/transfer/burn, failed burn rollback, local denom and
cross-module rejection. This is local SDK accounting, not an actual
relayed IBC packet, not full trace authentication, channel/timeout proof,
remote backing verification or universal interception. Exact pinned
IBC-Go type and regular app constructor reviewed. CI pending. Ordinary
daemon and existing live test home unchanged; H2.5/H2.7 remain open.


### P0 Supply integrity — operation checkpoints and historical passport replay

Base 0ceca34 retains scoped IBC voucher firewall and actual SDK escrow
regression. At review 325cfd2 and afdf099 repository checks passed;
their Go CI pending. Three changes to H1/H2/F6: (1) check native bank
supply and central module balance immediately after mint, require supply
unchanged after each reserve transfer, exact remaining burn balance and
post-burn supply/zero balance; catches compensating overmint/overburn
at operation boundaries in the existing atomic cache. (2) external
burn adapter requires current emitted ordinal and projected accounting,
rejects nested ledger mutations or duplicate operation-key writes.
(3) V2 burn passport audit verifies exact historical height/ordinal,
projected gross and supply before the operation including scheduled
burns and prior external burns. V1 legacy records still readable without
invented provenance. Tests cover compensating fake bank, stale height,
nested accounting rollback and altered historical passport counters.
Existing guarded SDK/network tests also exercise the changed keeper.
No state encoding change, new public Msg, permission expansion or
ordinary daemon activation. These checks are not a complete bank call
graph or proof that arbitrary raw-bank mint/burn pairs cannot occur
inside one operation. All runtime paths and independent operator review
remain required; H1/H2/F6 stay open. New CI pending. No live migration.


### Phase 49A private genome genesis recovery candidate

1fd3c68 repository 51168625395 passed; Go 51168625594 pending at review. Preserve concurrent P0 changes through 0caa195. Add complete versioned AI keeper archive with exact nested public bytes/pin, separate private lineage and explicit authority, strict original height/window/predecessor validation and cache-atomic import with byte-identical re-export. Legacy public-only guards retained. Tagged mixed-history, continuation, rollback and tamper tests prepared; new Go CI required. No independent state proof, authenticated SDK admission, production authority, P0 closure or migration. F1–F6 and H1–H10 remain release priorities.


### P0 Rarity integrity — historical budget, entitlement and payout boundaries

Base 0caa195 retains Supply integrity and IBC firewall. Three candidate
improvements for H3/H4/F6: (1) derive the maximum new fund budget from
the exact historical ordinal's Rarity allocation, including halving,
largest-remainder split, partial cap reward and zero issuance. No
cross-slot subsidy from accumulated reserves; still require reserve
backing. This is a restrictive candidate policy, not DEC-003 activation.
(2) validate canonical unique owners, equal shares and deterministic
remainder order, open/closed/expired lifecycle and remaining balance
on fund read, archive audit and fixture state-proof verification.
Original roster/order authentication remains a separate proof obligation.
(3) verify exact reserve debit, recipient credit and unchanged native
supply in the same SDK cache before marking a claim paid. Tests cover
cap and halving boundaries, oversize historical fund with enough
pooled reserves, no-op payout bank rollback, duplicate owners,
noncanonical shares, premature closure and replay. No new keys or
record encoding; older allocations are not retroactively capped.
This does not solve Sybil resistance, detached-signature withholding,
all Msg coverage or external trust. Rarity remains a guarded test
candidate; new CI and independent review required. No gate closure,
live migration or production economic activation.


### Burn Coverage Registry — source-bound review obligations (H2.5/H2.7/F6)
Base f8f889d retained, including 0caa195 operation-level
supply and historical passport checks. d8386e4 full CI SUCCESS.
fd41f75 Go build/test/vet job 158030377446 SUCCESS: 1331 selected files,
40 lexical references (21 Monetary, 6 bank, 3 staking, 3 legacy mint,
3 IBC, 2 gov, 2 unclassified), source SHA256
12260e797e1dc3398c97089c964f81684973dbe9c370449e51f87f479c5928ba.
These are reference counts at that specific build, not vulnerability
counts. Both network jobs and repository checks passed, AI still pending
at review. 0ceca34 tagged native runtime test step 16 SUCCESS (including
IBC local SDK escrow/voucher regression); final Go/network jobs pending.
Extend supplypaths with one review entry for every lexical reference,
source-bound deterministic ID (including index for same-line duplicates),
seven explicit control/related-test/open-obligation rules, stale source
path checks and domain-separated registry digest. All entries OPEN_SITE_REVIEW;
related tests are candidates, not authenticated site execution evidence.
CI verifies exact count/identity/classification and false release flags,
retains full JSON as revision-specific 14-day Actions artifact. Tests cover
source changes, duplicates, misclassification, missing sources and unknown
sites. No runtime call graph, signed review decision, independently
attested coverage or production authorization; H2.5/H2.7/F6 remain open.
Real relayed IBC lifecycle and release certificate still required. No
live state, permission or consensus changes. New CI pending.


### P0 Genesis and Recovery — SDK module inventory and atomic export publication

Base e46eec0 preserves supply-path review artifact. Rarity and Supply
repository checks passed; Go CI still running at review. Three improvements
for F1/F2/H6/H9: (1) introduce separately pinned SDK export module manifest,
binding network, state height H, export initial height H+1, immutable
Pyramid root, existing fragment pin, raw export bytes and sorted per-module
canonical JSON hashes. Expected inventory supplied by caller; actual
disposable drill uses existing compiled architecture coverage review.
(2) reconstruct valid fragments even when a replica lost its manifest,
provided at least one independently pinned manifest is available. Every
fragment is still checked against that exact manifest. (3) verify complete
export and module inventory before staging private mode-0600 file and
atomic exclusive hard-link publication; existing output and source-replica
paths refused. No partial published file on verification failure.
Existing archive schema preserved, no key material copied by new helper.
Unit regressions and existing actual SDK export drill wired. No claim
of arbitrary module semantic correctness, original AppHash recovery,
private AI archive coverage, independent providers or production scale
(the current bounded archive limits remain). File publication requires
same-filesystem hard-link support; not power-loss durability certification.
No live migration, consensus changes or P0 closure. New CI required.


### Phase 49B private genome SDK candidate

1fd3c68 repository/Go CI passed; f05b0e2 repository CI passed, Go pending at review. Correct isolated test filter to execute tagged PrivateGenome archive/genesis tests previously omitted. Add signed opaque private message to existing temporary protobuf overlay, read-only record/head queries, provisional 25000 admission gas and paired signed ABCI regression after public-state recovery. Preserve concurrent P0 changes through 9308b60. New CI required, no independent state proof or actual private four-validator network result, production authority, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### P0 Migration — explicit predecessor settlement and binary process boundary

Base 87d8a2d retains isolated AI private-genome SDK tests. Native Monetary
325cfd2 full CI succeeded (51168890112); Supply and Rarity repository
checks passed; Recovery and later Go CI pending at review. Three
improvements: (1) scoped SDK Monetary V1->V2 handler verifies exact
H-1 settlement before and after schema transformation, no ordinal gap,
counter changes or other module version changes. (2) existing disposable
SDK overlay compiles separate tagged source and successor app test
executables, verifies different SHA-256 values, opens the same persistent
SDK DB in three separate processes: prepare H-1, scheduled upgrade H,
restart H+1. Source has no successor handler, target installs scoped
handler. No live home or daemon selection. (3) compare original
Genesis, committed source and restart AppHash, version map, exact
non-state Monetary rows, closed Rarity fund, replay rejection, supply
and scheduled emission. CI step added. Synthetic eligible receipt is
only for the boundary; actual signed bank-send coverage remains in
existing integration tests. This is a separate SDK test-binary process
boundary, not a two-version production daemon or CometBFT network
upgrade, no old-daemon halt/restart proof and no independent operator
test. No legacy stake conversion, no new activation flag, no actual
migration approval or F/H closure. New CI pending.


### P0 Validator network — release identity and multi-RPC signed checkpoints

Base 2964bd0 retains separate SDK migration binaries; its repository
checks passed, Go CI pending at review. Three improvements for F5/H6/H8:
(1) bind exact local binary and Genesis SHA256, network, four node IDs,
Ed25519 public keys/address derivations and voting power into a pinned
identity; compare after restart. (2) exact strict >2/3 integer quorum
and margin tied to the same identity, tested against equal and weighted
outage scenarios (240/360 cannot commit; 241 required). (3) for halt
and resumed checkpoints, independently capture each of four local RPCs'
H/H+1 commits, sets and results, verify using existing pinned CometBFT
Go verifier, require exact expected public-key/power inventory, anchor,
matching successor header and AppHash, and complete unique peer reports.
Regression tests for key/power mismatch, duplicate/missing witnesses,
wrong pin, quorum and AppHash divergence added to repository CI.
No claim of independent operators, trusted external anchor, replayed
state or production readiness: these are same-host disposable nodes.
The report binds verifier observations, not remote binary attestations.
No production deployment, consensus change, live migration or F/H closure.
New CI pending.


### Phase 49C private state proof candidate

49A f05b0e2 repository and Go CI passed (tagged private archive tests subsequently included by 49B). 49B 87d8a2d repository/ordinary Go/native jobs passed; isolated job reached final public network drill, conclusion pending at review. Add prefix-8 record/head/empty proof profiles, signed successor/adjacent CLI modes, actual ABCI historical proof and second cold recovery regression. Preserve concurrent P0 through d9279f8. New CI required. Actual private signed-header CLI and four-validator acceptance remain open. No P0 closure, production admission or migration; F1–F6 and H1–H10 remain priorities.


### Two-app ICS-20 callback lifecycle (H2.5/H2.7/F6)
Base 20290b4 retained, including the separate SDK migration
binary rehearsal if present. e46eec0 and 0ceca34 all seven CI jobs SUCCESS
(51170717402/51170717336 and 51169321620/51169321401). At review 2964bd0
repository and memo network SUCCESS, remaining Go/AI/network pending.
Extend existing guarded --burn-runtime regression with a second SDK app
and separate in-memory database, distinct fixture chain ID, cloned test
genesis and the actual IBC transfer port. Use real ICS-20 SendTransfer,
OnRecvPacket, OnAcknowledgementPacket and OnTimeoutPacket callbacks;
canonical traced voucher, successful native send 100 base units, return
30, native timeout 20/error ack 15, voucher return timeout 10/error
ack 5, final return 70. Compare native ledger snapshots on both apps,
actual escrow/module-independent bank balances, total escrow, remote
voucher supply and pending coverage at each transition. Both working
caches discarded. This exercises the actual application accounting,
NOT IBC core client/channel handshake, packet membership/nonmembership,
timeout-height verification, duplicate packet protection or a relayer.
No claim of real relayed packet or independent chain trust. Next require
core end-to-end proofs with independently progressing chains. No ordinary
app wiring, live state, genesis or production policy change. CI pending.


### P0 Control Center — existing Explorer navigation and evidence boundaries

Base 20290b4 preserves AI private-genome state proof work. Recovery
9308b60 full CI succeeded; Migration and Validator repository checks
passed; Go CI pending at review. Three improvements: (1) integrate a
responsive basic/advanced Control Center into existing explorer/index.html
without replacing geometry, diagnostics, subbatch or AI pages. (2) add
public-account-only local SDK balance observation with Bech32 checksum,
fixed loopback routes, bounded complete coin inventory, RPC network/node
checks before and after, exact decimal strings; no keys, signing,
height-pinned proof or claim eligibility. Offline economy/Rarity model
remains explicitly separate. (3) expose existing InpImage generator and
workshop directly, local studio capabilities, reference evidence and
security/archives with distinct source labels and unavailable states.
Existing bridge Host/CSP/GET boundaries retained. Bridge regression and
existing mobile generator browser test extended to cover new entry.
No public deployment, wallet custody, live native supply or consensus
activation. Cross-port SDK identity/state proof remains unverified;
public address may appear in local logs. New CI pending; no gate closure.


### P0 Public testnet — release comparison, local config audit and acceptance inventory

Base 77906d7 includes existing Control Center and scoped IBC callback
tests. Migration 2964bd0 full CI succeeded (51172520951); Validator
repository checks passed, Go CI and Control Center CI pending at review.
Three improvements: (1) compare two separately supplied exact release
reports and distinct binary files against the existing release fingerprint,
actual Genesis bytes and compiled clean source revision. Separate testnet
namespace required; matching bytes do not prove independent builders.
Native module/denom observation is not native policy approval. (2) audit
selected explicit TOML settings for validator/RPC/archive roles: loopback
RPC/REST/gRPC, unsafe RPC off, pprof/metrics disabled, private peer policy,
validator APIs disabled, archive retention. This is config evidence, not
deployed firewall/TLS, actual key inventory or public gateway verification.
(3) compose a pinned offline report from the existing 24 F and 70 H
checklist rows, revision-bound supplied CI observations and role evidence.
No automatic gate closure; checked Markdown is not an acceptance proof.
Proposed 30-day observation is a candidate, not an approved launch date.
All readiness/authorization flags remain false. Tests in existing
archive/deployment suite. No live migration, node start, new Genesis
creation or public exposure. The existing stake testchain remains intact.


### Phase 49D private genome network candidate

49B 87d8a2d full repository/Go CI passed; 49C 20290b4 repository passed and Go pending at review. Extend existing disposable four-validator runner with signed private windows 100/200/400, negative admissions, prefix-8 empty/record/head proofs, rolling signed header trust, gap observation, four-node record comparisons and restarted-node historical proofs. Synthetic openings, no actual private archive replay in network; no independently administered validator trust. Preserve concurrent P0 through 77906d7. New CI required; no production admission, migration or P0 closure. F1–F6 and H1–H10 remain priorities.


### IBC Core proof boundary (H2.5/H2.7/F6)
Base dc2add9 retained, including Explorer control center.
c838623 repository CI SUCCESS; tagged native runtime step including the
two-SDK-app ICS-20 callback lifecycle passed, remaining Go/AI/regular
network CI still running at review (51174175731). New nested fixture
uses separate SDK app B, actual escrow/voucher operations and committed
IBC packet commitment, receipt and acknowledgement records. ABCI queries
return IAVL/multistore proofs at a fixed committed height. Use actual
07-tendermint initial client with explicit fixture-trusted SDK root,
fixture-installed open connection/channel, and real IBC core RecvPacket,
AcknowledgePacket, TimeoutPacket methods. Require exact proof path,
value, height, receipt absence and timeout time; reject changed payload,
sequence, proof type, height, premature timeout and replay; callback
only after successful core transition. Reconcile both native ledgers
and bilateral escrow/voucher balances. This is NOT a signed H+1 client
update, actual connection/channel handshake, full relayed SDK Msg
lifecycle or independent trust. B-side receive and initial packet
commitments are fixture-installed. No new runtime or consensus code,
no ordinary daemon modification or live migration. New CI pending.


## Production Certification — Integrationsreaudit der zehn Pakete

Prüfbasis: `6059ceb471d6f53d7db09930d412b6cf79f91f49`.
Git-Compare ab `1a439b737674a99236a01452035895d2cca03a91`:
22 Commits, 101 geänderte Dateien, einschließlich parallel integrierter
AI- und IBC-Arbeiten. Baum vollständig enumeriert (1.324 Blob-Dateien,
250 Markdown-Dateien, 1.443 Einträge inklusive Verzeichnisse).
Kein vollständiger manueller Zeilen-/Security-Audit aller Dateien.
Die historische Matrix enthält weiterhin 106 Teilziele, 267 Teilstände,
18 ohne Marker; keine Gleichsetzung mit Mainnet-Reife.

| Paket / Commit | Repository-Run | Go-Run | Abnahmebezug (Teilnachweis) |
|---|---:|---:|---|
| Protocol 7c4404b | 51165436444 success | 51165436300 success | F3 / H5 |
| Merkle afdf099 | 51167774858 success | 51167774681 success | F1 / F4 |
| Native 325cfd2 | 51168890213 success | 51168890112 success | F6 / H1 |
| Supply 0caa195 | 51169735066 success | 51169735140 success | F6 / H1 / H2 |
| Rarity f8f889d | 51170551169 success | 51170551190 success | H3 / H4 |
| Recovery 9308b60 | 51171364072 success | 51171364136 success | F1 / F2 / H6 |
| Migration 2964bd0 | 51172520814 success | 51172520951 success | H9 / F2 |
| Validator d9279f8 | 51173652771 success | 51173652737 success | F5 / H8 |
| Control Center 77906d7 | 51174807916 success | 51174808091 in progress | F6 / H6 |
| Testnet 09dc17b | 51175695327 success | 51175695112 in progress | F1 / F5 / H8 / H9 |

Snapshot of GitHub workflow observations, not signatures or current-head
certification. No F/H criterion formally closed: 24 F + 70 H, all open.

Harmonisierung dieses Schritts:
- Eine gemeinsame F/H-Inventarfunktion in documentation_audit und
  testnet_readiness; fenced examples excluded, duplicate/missing/unknown
  IDs fail, checked marker remains separate from verified acceptance.
- Ordinary compiled architecture review explicitly rejects Monetary module,
  reserve account names and creator fixture; no automatic native
  enablement through old readiness logic.
- Testnet release report separates reported module/denom from regular
  native profile proof; name and denom alone cannot prove lifecycle,
  reduction or authority. No claimed native profile acceptance.

Nächste Reihenfolge (keine neuen Ideen-IDs): (1) vollständige CI des
Gesamtstands und saubere lokale Synchronisierung, ohne Start/Reset;
(2) F6.3 regulär kompilierbares, standardmäßig deaktiviertes natives
Release-Profil unter Beibehaltung der alten stake-Anwendung; gleiche
monetary-, burn-, IBC- und rarity-Pfade, kein zweiter Keeper;
(3) F3/F4 explizite Entscheidung und Review zu H0, gemeinsamem Ordinal,
Reihengrenze und Merkle-Freeze; (4) F1/F2/F5/H8 unabhängige
Reproduktion, State Sync, echte Daemon-Upgrades und Betreiberabnahme.
H7/H10 und private AI-Software können getrennt weiterentwickelt werden;
keine ungeprüften konsensrelevanten Rechte. Keine Live-Migration.


### Phase 49E private knowledge outbox candidate

49C full CI passed (51174121461 / 51174121781). 49D dc2add9 repository CI passed; Go 51175862956 pending at review. Preserve concurrent P0 through 6500aac. Add explicit two-evidence signed-head verification, conservative window plan, encrypted recovery-gated private outbox, immutable retry nonce and anchor-linked reconciliation. New repository CI required; mock unit boundaries are not combined encrypted-to-network evidence. No unattended execution, current-tip proof, production registration, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### F6.3 — regular compiled native application review, stage 1

Base 6500aac: package 9 full CI succeeded; final package and
certification CI pending at review. Three related improvements:
(1) introduce a private typed native release assembly selected only by
a dedicated regular, non-overlay inspection executable
`chain/cmd/nativeprofile` (no arguments, no node start, no external
home/database or keyring). Ordinary chaind remains stake-only.
(2) compose account permissions and block order from the existing
application configuration, preserve legacy module ordering, use the
same Monetary module/keeper, scoped staking/governance burn providers
and ICS-20 voucher firewall, disable legacy mint in the review
profile. No second issuance implementation. Existing overlay anchors
retained and scoped IBC overlay adapted to the typed bank port.
(3) inspect the actual registered architecture/store/module accounts
and candidate 18-decimal reduction, restore ordinary SDK defaults after
isolated review, test real SDK InitChain/FinalizeBlock/Commit at heights
1 and 2 (synthetic ABCI vote, actual bank/Monetary lifecycle).
Normal Go test and build include the new code; new CI required.
This is the first non-overlay application construction path, not a
regular persistent native daemon release. SDK globals require a
dedicated process or serial test. No public Rarity Msg or general
native Genesis import/export, no actual operator network, no F6.3 or
other gate closure. No live migration or authorization.


### Phase 49F encrypted recovery-to-network candidate

49D dc2add9 full repository/Go CI passed; 49E 6fdaf0d repository CI passed, Go pending at review. Preserve concurrent F6.3/P0 through 1199db1. Extend disposable four-validator test with actual synthetic five-component capture, native age dual recipients and replica, proof-backed outbox preparation/retry, signed window-100 admission and anchored reconciliation. Remove generated originals; require replica opening replay and restored component files after validator restart. New Go CI required. Later windows remain random opening fixtures. No owner data, independent validator trust, production scheduler, production registration, P0 closure or migration. F1–F6 and H1–H10 remain release priorities.


### F6.3 — native fresh-genesis guard, persistent replay and receipt wiring

Base 1199db1: CI job 158065847476 failed in
TestRegularNativeReleaseBlockLifecycle with "no validator signing info
found"; all other ordinary Go packages shown passed. SDK v0.55.2
simulation helper imports bonded validators without gentx signing-info
creation. Add matching slashing Genesis signing info to the fixture,
not a bypass of the real slashing module. Latest earlier integration
6059ceb completed both workflows successfully; certification 6500aac
Go CI was still running.

Three related changes: (1) private native InitChainer preflight
requires exact isolated chain ID, height 1, existing 1M-slot Genesis
root and full digit validation, uinpi bond/mint denomination, valid
bank balances/supply, empty Monetary/mint reserves and gross-cap
bound; rejects Monetary imports. This is not a final allocation or
protocol decision. (2) private test helper opens fresh temporary
GoLevelDB, commits heights 1/2, closes and reopens, checks exact
AppHash/Monetary archive pin/root/settlement, proceeds to 3, compares
all three heights to independent fresh replay of identical fixture
ABCI inputs. No operator home, external database or public daemon.
(3) install the existing eligible signed bank-send ante/post recorder
in the regular native review assembly, test receipt persistence and
historical complete-roster read. No public registration or claim Msg;
generated rarity_service bindings and final settlement policy remain
separate work. Synthetic ABCI commit votes/header hashes, actual SDK
execution; not independent CometBFT replay. New tests require CI.
Ordinary stake app unchanged, no live migration, gate closure or
production approval.


### Authenticated IBC client update candidate / native release CI (F6.3/H2.5/H2.7)
6059ceb all seven CI jobs SUCCESS, including IBC core proof/absence/replay
(51176088846/51176089106). 1199db1 regular native release fixture failed
with missing validator signing info (158065847476). Concurrent 246a6a4
already seeds matching SDK slashing genesis signing info and adds
persistent replay and signed receipts; preserve this correction instead
of overwriting it. Its new CI is not yet complete. Base 246a6a4 retained.
Extend the established two-app IBC core regression: retain only the
actual disposable single genesis validator key, trust an earlier SDK
commit, construct adjacent H+1 header with new committed SDK AppHash,
actual fixture validator hash and real CometBFT precommit signature.
Other header metadata is explicitly synthetic. Real 07-tendermint
UpdateClient rejects changed signature/root, preserves old height on
failure, admits valid update before existing packet proofs. Neither a
live consensus-produced header nor independent trust; initial client,
channel/connection and outbound commitments remain fixture-installed.
No live keys, production runtime changes, full handshake or relay.
CI pending, no gate closed.


### F6.3G-I — regular tagged Rarity service and pinned persistent review

Base 246a6a4 ordinary Go tests (job 158069564480, step 5) passed,
including corrected native lifecycle, signed receipt and persistent
replay. Remaining workflow steps pending at review.

Three changes: (1) private explicit tagged Rarity service registration
reuses existing generated SDK Msg definitions, historical slot 108
fixture, canonical Pyramid score, historical issuance budget and
complete roster. No default activation even in tagged nativeprofile.
(2) disposable persistent review DB has an exact local identity marker
binding chain, root, denomination, reduction, Genesis app-state SHA256
and service authority. Reject wrong marker before opening DB; InitChain
checks exact pin. No external home or startup API, no reset, not a
consensus-authenticated marker. (3) CI exports only committed sources
to a temporary directory, generates protobuf using existing pinned Buf
command, compiles ordinary tagged nativeprofile (no source overlay),
checks repeat inspection and runs real signed SDK registration/claim
test at slot 108, incomplete/unauthorized registration, close/reopen,
wrong pin/authority, payouts and replay. No production daemon started.
Generated binding remains a build-time artifact, not checked into Git.
Separate process native inspection is not independent CometBFT replay.
The full native persistent daemon/Genesis CLI still needs a separately
reviewed activation and export/import contract, final Rarity authority
and general fund policy. No gate closure, no public exposure or live
migration. New CI pending.


### Phase 50A paired knowledge observation dashboard candidate

49D full CI passed; 49E/49F repository CI passed. 49F ordinary Go job 158068118349 failed in concurrent F6.3 TestRegularNativeReleaseBlockLifecycle (missing validator signing info); targeted fix 246a6a4 already on main, acceptance pending. Preserve through 803d3ea. Add bounded local public/private signed-head replay at same root, canonical allowlisted report and browser integrity-only comparison in existing explorer, mock boundary and mobile tamper tests. New CI required. Real network dashboard export, automatic acquisition and production admission remain open. No P0 closure or migration; F1–F6 and H1–H10 remain binding.


### F6.3J-L — standalone native CometBFT disposable rehearsal

Base b860502: full CI on 246a6a4 (51179379074), eefda94
(51180416161) and b860502 (51180673421) completed success, including
the regular tagged Rarity study. Three changes: (1) separate regular
`cmd/nativedrill` executable, no arguments or operator home, starts
actual single-validator CometBFT with the existing native app and
fresh temporary directory; no HTTP RPC, PEX, state sync, public
metrics or external signer; P2P loopback only. (2) construct disposable
Genesis from verified existing Pi/Phi artifacts and fresh consensus,
node and funded account keys; exact serialized Genesis and app-state
SHA256 pinned; reload same private-validator signing state and key
identity only inside the ephemeral rehearsal. No general Genesis CLI
or allocation decision. (3) run consensus, verify actual signed
adjacent H/H+1 headers and historical native settlement/Monetary archive
pin at H=2, stop and reopen persistent SDK/CometBFT state in the same
process, reverify H=2 and compare H=7 (500 gross, 450 net incremental).
CI builds regular executable with no overlays and tests refusal of
external home. New run not yet verified. Does not establish independent
operators, separate-process restart, persistent operator daemon,
public Rarity activation or a production release. The rehearsal is
bounded and deletes its own temporary directory. No live migration,
mainnet activation or gate closure.


### Weighted IBC Light Client quorum and validator rotation (H2.5/H2.7/F6)
803d3ea and b860502 all seven CI jobs SUCCESS (51180134947/51180134991
and 51180673421/51180673789). Verified job 158074102309 log explicitly
reports signed adjacent update, invalid signature/root rejection and
actual IBC core proof/replay regression PASS. Retain regular Rarity
service and Explorer knowledge observation changes (base c258b37).
New nested test creates a separate synthetic Tendermint chain/client in
a discarded cache, four disposable validators with unequal powers
5/3/3/1. Manually builds canonical ordered CometBFT commit signatures
with absent slots for subquorum cases. Real IBC UpdateClient must reject
7/12 despite 3/4 signers and exactly 8/12, admit 9/12, commit next
validator set hash, reject fully signed retired set and wrong trusted
set, then admit rotated 9/12. Roots and header metadata synthetic; no
actual consensus network, no independent trust, no handshake or relay.
Previous committed SDK proof regression retained. No state or production
configuration changes. CI pending; no P0 gate closed.


### Phase 50B automatic local knowledge evidence acquisition candidate

b860502 full CI passed (51180673789 / 51180673421), including 49F encrypted network integration and 50A mobile dashboard; 246a6a4 F6.3 full CI passed. Add explicit two-loopback RPC collector with shared header sequence, exact pointer discovery and whole-prefix absence, matching public witness, same-root replay and exclusive evidence/report/receipt publication. Unit tests and actual restarted-validator paired collection added; new CI required. No unattended scheduler, production registration, independent current-tip proof, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### Bilateral IBC handshake candidate (H2.5/H2.7/F6)
Base f44fbb8 retained, including paired Explorer peer proofs.
20eb8ac Repository CI and native runtime step 19 SUCCESS (51269589560,
51269589700 job 158370926156); memo network passed, remaining Go/AI/regular
network jobs in progress at review. New two-app nested rehearsal uses
actual SDK ConnectionKeeper ConnOpenInit/Try/Ack/Confirm and actual
ChannelOpenInit/Try/Ack/Confirm Msg handlers with ICS-20 callbacks.
Each of eight transitions committed to the corresponding disposable SDK
store, then verified with IAVL+multistore proof and adjacent signed
Tendermint update of the opposite client. Initial local roots explicitly
trusted; same disposable validator used for the two distinct fixture
chain IDs; other header metadata synthetic. Negative wrong connection
path, wrong channel version and repeated ACK/CONFIRM. Final bilateral
OPEN state, initial channel send sequences and unchanged escrow/external
burn accounting, regular emission reconciled. Does not use signed
transaction admission, independent Comet networks, external relayer or
production release assembly. No live state or ordinary daemon changes.
CI pending, no production gate closed. Real network headers remain next.


### F6.3M-O — four regular native processes and historical agreement

Base f44fbb8 (includes parallel Explorer paired-proof work): regular
Go tests/build and the single-validator native CometBFT signed-block
restart step completed successfully on c258b37 and f44fbb8; full
workflows still running at review.
Three changes: (1) generalize existing disposable Genesis assembly
to four equal-power consensus keys; correct SDK simulation helper's
bonded pool balance to the actual sum, and initialize signing info for
every validator. No monetary rules changed. (2) tagged regular Go test
binary starts four independent OS processes using the same existing
native assembly, distinct new temporary homes, loopback P2P, no
external peers or HTTP RPC. Stop all four after observations, reopen
all four with same keys and Genesis, require distinct process IDs,
continue at height beyond every previous stopped height. (3) compare
eight historical observations of signed adjacent headers, SDK
settlement, Rarity reserve, archive pin and original root; reverify
pre-restart checkpoint on every restarted node. Exact gross/net/burn
and reserve delta checks. No Go source overlays, no synthetic ABCI votes.
CI added; execution of new test pending. This tests same-host
process isolation, not independent operators, outage tolerance, general
public Rarity payout or state membership proof for each queried value.
No persistent public startup API, live migration or F/H gate closure.

CI correction: the initial four-process workflow at 42be50c was rejected before jobs started (51271533614) due to malformed workflow substitution. Restore the complete prior workflow and add only the literal dedicated test step. No test result inferred from the rejected workflow.


### Phase 50C knowledge evolution visualization candidate

50B f44fbb8 repository 51269797119 passed; ordinary Go and both native network jobs passed, isolated AI network still running at review. Extend existing integrity-checked dashboard with bounded exact BigInt timeline, observed/referenced/declared-gap/unknown classification, selected hash details and cumulative observed-only counts. Add Node and mobile browser regression. New CI required. No independently authenticated browser proofs, backup status, production admission, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### F6.3P-R — native quorum outage, historical memberships and Explorer evidence

Base 17621d1. Existing four-process regular native restart step on
acba6af (51271669688, job 158377681267 step 14) completed success;
remaining workflow steps still running. Three related changes:
(1) extend the same four-node process test with a third restart phase:
stop one validator, require three remaining to progress at least three
blocks beyond its exit height; stop a second, allow in-flight delivery
to settle, require stable heights for five seconds with advancing
worker heartbeat counters, then restart all and compare again.
This is a finite outage rehearsal, not universal liveness proof.
(2) verify three actual IAVL/multistore historical memberships (V1
ledger, native supply, positive Rarity reserve) against H+1 signed
AppHash in the existing daemonPoint, compare exact SDK settlement,
reject changed root and supply. Held claims, zero central balance,
V2 absence and universal mint/burn coverage are NOT proven by these
three memberships. (3) retain actual local CI observations as
a JSON artifact and add local file import to existing Tokenomics page,
exact BigInt accounting and peer consistency checks, explicit imported
untrusted report label. Browser does not replay cryptographic proofs,
connect to live native RPC or authenticate report origin. No new
production service, no live migration, no gate closure. New CI pending.


### Real CometBFT headers in the IBC light client (H2.5/H2.7/F6)
Base 2893d48 retained, including 2893d48 quorum outage/restart
and three Monetary memberships, plus Explorer epoch timeline. b51c041
repository, Go build/test/vet and tagged native runtime step 19 SUCCESS
(51271120124/51271120098 job 158375926075); bilateral handshake passed
that step, overall cold restore/AI/network CI still in progress at review.
New native_daemon_ibc_review.go extends existing single-node and four-
process regular native daemon checkpoint review. Uses actual consensus-
produced adjacent H/H+1 headers from local RPC, already checked against
disposable Genesis validator set. Initialize IBC 07-tendermint at H,
update to H+1 with real signed header and authenticate the three existing
Monetary state, native bank supply and rarity reserve memberships via
actual ClientKeeper.VerifyMembership. Reject invalid commit signature,
modified root, wrong path and value; failed updates preserve prior height.
All client writes confined to discarded historical SDK cache. Reports
bound to heights and ledger hash, compared across workers and restart;
CI validates fields. No second independently running destination chain,
relay, signed packet transaction or authenticated operator trust. Initial
source trust explicitly fixture-pinned; no public daemon or live migration.
CI pending, no P0 gate closed.


### Phase 50D local recovery health candidate

50C 17621d1 repository 51271979923 passed; ordinary Go and both native jobs passed, isolated AI network pending at review. Preserve concurrent P0 through d04c680. Add explicit actual coordinated/age backup replay, minimal private aggregate health report and separate browser integrity-only view with real fixture and mobile/Node tests. No current live-state proof, private chain binding, learning improvement, production autonomy, P0 closure or migration. New CI required. F1–F6 and H1–H10 remain binding.


### F6.3S-U — isolated persistent local node and native Explorer observation

Base 2893d48: regular native signed block and four-process quorum outage
steps (job 158381949997 steps 13/14) succeeded; full CI still running.
Three changes: (1) explicit nativenode init/start in fixed new private
home ~/.inpinity-native-local-v1, unique random chain ID, fresh keys,
pinned Genesis and exact executable, exclusive startup lock. No reset,
arbitrary home, key import, public RPC, Rarity Msg or automatic upgrade.
(2) loopback-only read endpoint 27658 with a cached historical signed
checkpoint and three server-verified memberships using existing
daemonPoint. Strict freshness, no raw RPC forwarding. (3) opt-in
Explorer bridge with external Genesis pin, exact integer arithmetic,
candidate ordinal/row/position and separate Tokenomics live section;
extension geometry remains unverified beyond genesis. No independent
browser or bridge cryptographic verification. CI rehearses init,
wrong pin rejection, duplicate start rejection and separate process
restart in a disposable HOME. Linux/macOS flock path only; no Windows
support asserted. Exact binary pin intentionally blocks rebuild upgrade;
separate reviewed local upgrade mechanism required. A failed init leaves
its private directory for inspection rather than deleting signing files.
No public deployment, existing home modification, actual local user node
start or formal gate closure. New CI pending.

Merged parallel IBC 07-tendermint review d04c680: preserve its proof
checks in daemonPoint and validate against the explicitly selected native
chain identity. Local node observations include the same discarded-cache
IBC client checks; no independent destination chain is claimed.


### Certification 09 — local native preflight and upgrade preparation

Base c22e4a4 repository checks succeeded, but Go ordinary tests and
both native network builds failed before executing the new local
restart drill: unused money import in native_local.go (job 158386997360).
Remove it; retain proof-failure diagnostics and extend the existing
local CI drill to reject altered executable bytes and non-allowlisted
HTTP methods/targets.

Add native_local_tools.py: fresh build only from a clean synchronized
main into a private, content-addressed executable path, no overwrite.
Existing native home must match its exact Genesis bytes and original
executable; never rebuild or replace that binary automatically.
The preflight prints commands, never starts a process or edits legacy
home. Existing manually installed binaries are not searched or imported
automatically. Offline review-upgrade compares explicitly pinned
candidate bytes with current identity and original binary, prints
required evidence and a deterministic report pin; does not execute,
change identity or approve an upgrade. No live migration.

Local operator sequence, only after successful CI:
from repo root git fetch origin main, git pull --ff-only origin main
with clean main; python3 -B chain/scripts/native_local_tools.py prepare.
Run the printed init command only for fresh home; keep the printed
GenesisSHA256; rerun prepare to obtain the exact start command.
Use a separate terminal for the existing Explorer bridge, e.g.
python3 -B chain/explorer/server.py --port 8002 --native-genesis-pin PIN
(with explicit pin substituted). Browse /explorer/tokenomics.html.
No auto-start, no reset, no existing Explorer port replacement.
Tests of preflight added to repository CI; new Go CI pending.


### Bilateral committed IBC clients (H2.5/H2.7/F6)
Base 0fc8773 retained, including private native local node and
pinned Explorer observations. d04c680 repository SUCCESS; Go job
158384329293 steps 13/14 SUCCESS (real CometBFT header and Monetary
memberships in single and four-process review), remaining CI pending at
review. Reuse newer private native network field, no new public network
selector. New tagged test native_ibc_review runs two separate actual
CometBFT engines, different fixed chain IDs, generated validators, node
keys, funded test signers and persistent databases in one disposable
process. Both apps constructed before consensus start to avoid SDK
global configuration races. Each direction relays actual signed H/H+1
headers via real signed MsgCreateClient/MsgUpdateClient through local
RPC, rejects tampered root without advancing client, verifies three
source Monetary memberships against destination's committed client,
then verifies destination consensus-state membership against its own
signed successor AppHash. Reconcile native ledgers; no packet transfer,
full on-network handshake, independent operators or external relayer.
No live migration or ordinary daemon change. New CI pending.


### Phase 51A private knowledge orchestration candidate

50C full CI passed (51271979923 / 51271979916); 50D repository 51274262160 passed, Go 51274262335 pending at review. Preserve concurrent P0 through c22e4a4. Add explicit two-evidence plan and config-pinned capture, age dual-recipient replay, health and existing unsigned outbox; exclusive per-window private stage receipts and completion pin. Real synthetic local integration tests with fixture observation; new CI required. Plaintext retained on protected storage, no automatic restart, independent latest tip, production autonomy, P0 closure or migration. F1–F6 and H1–H10 remain binding.

Bilateral review API check: CometBFT Header.Hash returns named
HexBytes, unlike ValidatorSet.Hash and Tx.Hash. Normalize both header
hash comparisons to []byte and compare consensus timestamps by instant.
No change in cryptographic or amount expectations. Fresh CI required.


### Certification 10 — portable native proof and separate Explorer verification

Base 06102f8: repository checks succeeded; the corrected persistent local
node start/restart CI step on 0fc8773 (51275374097, job 158389831614
step 16) passed, remaining workflow steps pending. Parallel actual
CometBFT hash/time comparison corrections preserved.

Three changes: (1) export actual two signed adjacent headers and the
three historical Monetary memberships in the existing local observation,
without a new raw RPC or write endpoint. (2) extend checkpointverify
--native-local GENESIS_FILE GENESIS_SHA256: independently check the
exact externally pinned Genesis bytes, its fixed single validator,
adjacent signed headers and the three memberships. Reject changed
Genesis, signature or supply; CI re-verifies saved old evidence after
process restart. Does not verify held claims, full historical replay,
independent operators or general changing validator sets. (3) optional
Explorer separate verifier process, explicitly pinned executable,
fixed local Genesis path, exact matching returned fields, signed time
freshness and in-process checkpoint regression/conflict guard. Default
unverified observation remains visibly distinct. No fallback to
unverified on configured verification failure. No live upgrade,
identity change or migration. The portable proof can support a later
upgrade rehearsal; actual two-binary persistent daemon activation
remains open. New CI pending.


### Signed bilateral network handshake (H2.5/H2.7/F6)
Base 6670774 retained. b56ff65 CI job 158390216145 failed on
named HexBytes versus []byte assertion before client creation. Corrected
06102f8 passed Repository CI and Go job 158391396288 step 15: actual
bilateral committed clients, six source memberships, destination state
proofs and tamper rejection. Full latest Go CI still running at review.
New tagged native_bilateral_handshake_test.go extends the SAME two
running consensus engines with eight signed connection/channel Msg
transitions via local RPC, eight real signed successor header updates,
eight committed IBC store memberships checked by destination clients.
Fresh client/connection/channel identifiers; wrong path/version and
repeated ACK/CONFIRM must fail. Bilateral OPEN checks, initial sequence,
ordinary emission and native supply reconciliation. Uses fixed fixture
validator sets for skipping header updates. No synthetic header or
direct keeper mutation. Same process, no external relayer, independent
operator trust or packet transfer. CI pending. No P0 gate closed, no
live migration or Genesis/ordinary daemon changes.


### Phase 51B private cycle recovery candidate

50D full CI passed; 51A repository 51275765973 passed. Concurrent bilateral IBC test failed in 51275766061; targeted 06102f8 header/timestamp fix on main, acceptance open. Add explicit private stage inspection and pin-gated safe continuation, local cooperating lock, full original package and dual-recipient replay, original outbox verification and completion receipt recovery. Fail closed on orphan artifacts; actual local age interruption tests added, new CI required. No independent stage trust from local rehash, automatic recapture, live signing, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### Bilateral handshake historical query correction
7bd4dfe Go job 158395034415 failed at the handshake's connection-confirm
transaction signer (native_bilateral_ibc_test.go:129): RPC Status had a
future height relative to the SDK application commit. Earlier bilateral
client phase passed, but complete network handshake not yet accepted.
Use exclusive fixture signer account sequence from last committed tx
height, initialized at height 2 and advanced on every committed receipt
(including failed DeliverTx); CheckTx-only rejection leaves it unchanged.
Read the supply at that same historical committed height, not moving tip.
No weaker transaction admission, retries of failed txs, or runtime
changes. Preserve base 248170b private AI resume changes.
New CI required; no release gate closed.


### Certification 11 — two-binary regular native CometBFT upgrade rehearsal

Base 248170b (parallel AI verified-stage continuation preserved).
0fc8773 full repository and Go CI completed success; 6670774
portable proof/local restart step (job 158394689040 step 17)
succeeded, remaining workflow steps pending at review.

Three related changes:
- Preserve existing V1 proof interfaces and add explicit V2 envelope
  membership verification, with historical schema selected by the
  committed SDK module version map. IBC discarded-cache verification
  uses the same keys; wrong version rejected. Portable local proof
  schema remains V1-only, no implicit V2 authorization.
- Build two distinct regular tagged SDK/CometBFT test executables
  (no overlay). Fresh disposable genesis and keys, schedule the
  existing SDK upgrade at H=6 via test-only InitChainer. Source stops
  deliberately at H=5; successor installs existing Monetary UpgradeV2
  and scoped migration handler, and continues the same database.
  Reopen successor in a third process. No changes to operator
  identity, binary pin, live startup or production app.
- Compare exact committed state, versions, original Genesis bytes,
  signer identity/last-sign state, signed historical checkpoints and
  V1/V2 memberships across process boundaries. Require unchanged
  non-Monetary module versions, done height and expected emission
  deltas. CI hashes both binaries. New test not yet executed.
  Controlled pre-activation stop, not proof of unplanned crash or
  old binary automatic halt. Test scheduling not governance acceptance.
  Native snapshot/state sync, public multi-operator upgrades, and
  V2 portable proof contract remain open. No live migration or formal
  gate closure.


### Phase 51C private recovery replica candidate

51B repository 51277446739 passed; 06102f8 full Go CI passed. 51B Go ordinary bilateral IBC test failed again; fix 82027e0 on main, acceptance open. Preserve through 37f1eec. Add exact ciphertext copy, separate age-encrypted original work/opening capsule, dual-recipient replay, detached replica and cycle pins and isolated source-loss restoration. Default different filesystem device check, explicit same-device fixture, no independent physical storage proof. Real local age recovery/tamper tests added; new CI required. No live signing, activation, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### Signed bilateral ICS-20 round trip (H2.5/H2.7/F6)
Base e3dcf38 retained, including the scheduled native upgrade
rehearsal. 82027e0 repository checks SUCCESS; Go job 158399123595
step 15 SUCCESS, confirming the full signed bilateral network
handshake after historical signer query correction. Remaining CI in
progress at review. New native_bilateral_transfer_test.go reuses the
actual OPEN channel, signed SDK tx and signed successor relay helpers.
Three packets: native 100 base units A->B, return 30 and 70 B->A.
Verify actual packet commitment, receipt, success ack commitment,
source commitment deletion, trace, native escrow and remote voucher
balances at pending/received/settled checkpoints, exact regular emission
and external burn accounting. Reject altered payload; freshly signed
repeated receive/ack are SDK NOOPs and must not change asset accounting.
Test amounts in base units, not whole INPI. No direct keeper writes.
Same isolated process, no external relayer, independent operators,
actual packet timeout or production approval. New CI pending. No live
migration, ordinary daemon or Genesis change.

Separate the eight handshake receipts/proofs from the nine packet
send/receive/ack receipts and six packet commitment/ack memberships
in the bilateral test report. Retain all evidence; no new authorization
claim. New CI pending.


### Certification 12 — native SDK snapshot identity, restore and live sky frontier

Base e3dcf38 includes the parallel encrypted AI recovery work.
0fc8773 and 06102f8 full CI succeeded; 6670774 portable proof step
passed. New two-binary scheduled migration workflow 51278522906 was
still pending its specific migration test at review, so no acceptance
is inferred.

Three related changes:
1. Explicit SDK snapshot at historical H=4 on a real single-validator
   regular native CometBFT chain. Bind SDK descriptor/metadata,
   bounded ordered chunk hashes, exact genesis SHA256, signed H+1
   AppHash, historical Monetary archive pin and root in a deterministic
   transport manifest. The manifest pin is not a consensus signature.
2. Transfer actual SDK chunks through OfferSnapshot/ApplySnapshotChunk
   into a separate empty application DB, require corrupt-chunk RETRY,
   verify exact restored committed AppHash, Monetary settlement, archive
   pin, Pyramid root and three historical memberships; reopen the DB
   and repeat. No consensus key created for the target; no live data
   copied. This is native SDK state restoration, NOT P2P CometBFT
   state sync or proof of follower catch-up. Existing legacy state-sync
   drill stays unchanged. Native network state sync remains open.
3. Existing Celestial Flower page can explicitly select/follow the
   local native bridge's candidate ordinal. Extent = max(1M,ordinal)
   for the existing Model A candidate, not an approved consensus
   rule. Reproject original catalogue angles on complete-ring changes;
   partial rings do not move stars. Show source evidence and separate
   monetary verification from unverified extension digits. Manual
   model selection and native unavailability remain explicit; exported
   study carries a native anchor only when available. No astronomy
   source, consensus, economics or learning changes.
New CI pending, no migration, public deployment or F/H gate closure.

CI correction (37f1eec, job 158400188918 step 23): source worker
panicked on SetInitChainer after BaseApp sealing. Attach a private
native fixture-only init hook in the existing pre-Load InitChainer,
bind the SDK scheduling callback before CometBFT initialization and
keep the normal version map and Genesis validation. Ordinary and
local operator profiles never set the hook. New CI pending; the
failed two-binary test is not accepted.


### Phase 51D recovery-gated unsigned review candidate

51C repository 51278787127 passed; 51B isolated AI and native network jobs passed, overall bilateral IBC failure separately corrected by 82027e0 (acceptance pending). 51C ordinary Go job failed in concurrent native upgrade boundary (sealed BaseApp); fix ae12b0c on main. Preserve concurrent P0 through ae12b0c. Add explicit two-step review with original and replica encrypted replay, distinct devices/identities, fresh signed evidence relative to original plan, provisional 180s/12-block bounds and detached review pin. Second call reveals original unsigned message only after full revalidation. Actual local age fixture tests with mocked signed boundary; new CI required. No independent tip, physical independence, execution authority, live signing, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### Certification 13 — native sync anchor, contiguous range prefix and historical sky comparison

Base ae12b0c; the corrected upgrade and new snapshot CI were still
running, not accepted. Three related changes:
1. Extend the existing four-process native test to retain actual
   signed successor headers from every recovered node. Reverify all
   four against the exact Genesis fixed validator set, retained
   successor hash and one-hour trust period; reject duplicate witness,
   wrong hash and expired anchor. Produce a future state-sync anchor
   in the CI report. This does NOT enable P2P snapshot transport or
   restore a consensus follower; no operator config is written.
2. Add bounded Go VerifyPrefix and VerifyCommittedPrefix in the
   existing rangestore, reconstruct complete contiguous segments from
   Genesis, bind exact supplied digit hashes and global-coordinate
   Merkle roots through every manifest pin, verify exact committed
   cursor membership against a separately authenticated AppHash.
   Actual isolated store test includes two synthetic complete rows
   and mutation, fork, gap, truncation and wrong-root rejection.
   Not independent mathematical digit verification, no native store
   registration, no new admission authority or rewards. The existing
   Python range study and real-vector tests remain unchanged.
3. Existing Celestial Flower page compares Genesis or the previous
   native checkpoint with the current extent using the same catalogue
   angles. Partial rings preserve the projection; exact complete-ring
   change and quantization ceilings displayed. In-session last anchor
   remains available for regression checks after a failed request;
   a manual reset explicitly clears history. Export includes previous
   anchor only with current valid observation. Tests use synthetic
   boundary observations; no new astronomical source or commitment.
New CI pending. Full P2P state sync and authenticated real extension
admission remain open. No live migration or F/H gate closure.


### Signed bilateral network timeout refund candidate (H2.5/H2.7/F6)
Base 3d479c4 retained, including e6f4119 native snapshot restore
and ae12b0c scheduled migration fixture hook. ba209e1 Repository CI
51279663606 SUCCESS; Go job 158403958361 step 15 SUCCESS, confirming
actual signed transfer/receive/ack round trip with tamper and replay
checks. Full Go CI was still running at review. Extend same actual
OPEN ICS-20 channel with two signed timeout paths while 70 native
base units back 70 remote vouchers: outbound native 20, voucher return
10. For each, construct real signed MsgTransfer with explicit timeout
height, verify source commitment and pending accounting. Capture
counterparty receipt absence at an earlier signed height (timeout must
fail), then at the exact encoded deadline using real committed
IAVL/multistore nonmembership and signed client update. Real signed
MsgTimeout refunds escrow or remints vouchers, deletes commitment;
freshly signed duplicate timeout must be a NOOP. Resume full return
and reconcile both native ledgers, escrow and voucher supply. Separate
report counters: 3 successful packets, 2 timeouts, 13 packet tx receipts,
6 memberships, 4 nonmemberships, 10 client updates; 8 handshake
receipts remain separate. No wall-clock-only timeout, direct keeper
writes, production change or independent operator claim. Error-ack
refunds through real signed network, external relayer and independent
processes remain open. New CI pending; no P0 gate closed.


### Certification 14 — unblock native recovery acceptance and recompute real extension provenance

Base e89fa30 preserves parallel bilateral IBC timeout refund tests.
The ae12b0c repository checks passed. In job 158405125659, step 23,
the source native CometBFT process reached H=5 and stopped with
upgrade not executed. Successor failed at line 118 solely on named
module.VersionMap vs map[string]uint64 comparison (identical entries
in the log). Convert the two comparisons to the same concrete type;
retain exact equality. No migration success claimed. Step 24 was
skipped as a result. Move the native SDK snapshot test to its own
independent CI job, so upgrade failures cannot skip it.

The existing canonical_digits.py already computes real Pi/Phi with
exact integer bounds and separate mpmath implementation; do not
duplicate those algorithms. Extend the existing real cross-language
test with committed contiguous frontier verification, five boundary
and interior slot proofs, and altered real digit rejection. Add an
explicit read-only verify-existing mode that recomputes every supplied
registry segment against the mathematical prefixes, validates the
external cursor pin and returns a bounded deterministic provenance
report for later Explorer/AI ingestion. The report does not write
learning data, register ranges on-chain or authenticate an institution.
Tests reject synthetic data even with an internally consistent pinned
registry. New CI pending.

This package prioritizes restoring reliable acceptance over adding
an untested P2P follower on top of unaccepted snapshot restore.
Actual native P2P snapshot transport, independently operated sources,
and Explorer/AI ingestion of recomputation reports remain open.
No live migration, authority changes or F/H gate closure.


### Phase 51E multi-epoch knowledge integration candidate

51D repository 51280530386 passed; 82027e0 full Go CI 51278198095 passed. 51C isolated AI/native jobs passed; 51D ordinary Go failed in concurrent upgrade boundary version-map type comparison. cb955f2 targeted correction on main, acceptance pending. Add actual four-window orchestrator/replica/two-step review with genuine signed evidence and explicit test signer, advancing synthetic lesson ledger, historical proofs, source-cycle loss and exact replica recovery. Disposable interval 1s, same-device fixture only; new CI required. No independent storage/validator trust, production daemon, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### Signed bilateral error acknowledgement refunds (H2.5/H2.7/F6)
Base 7af019e retained, including cb955f2 named VersionMap
comparison fix and independent SDK snapshot recovery job, plus 7af019e
private multi-epoch knowledge drill. e89fa30 job 158408495732 step 15
SUCCESS (actual native and voucher timeout paths); scheduled migration
failed later at equal-valued distinct Go map types. Latest snapshot
job 158414375614 SUCCESS; corrected scheduled migration pending at
review. Extend same signed actual ICS-20 channel with two transfers
with invalid destination addresses (15 native base units, 5 voucher
base units) while backed 70/70. Receive commits genuine error ack,
without crediting assets. Recover ack bytes from exactly matching
transaction event (untrusted transport only), verify exact commitment
and signed successor membership; forged success ack rejected. Actual
signed error ack refunds and clears packet commitment; duplicate ack
NOOP and conservation checked. Final full return unchanged. Report
3 successful packets, 2 timeout refunds, 2 error ack refunds, 19 packet
receipts, 10 memberships, 4 nonmemberships, 14 client updates. No external
relayer, separate OS processes, independent operators, live migration
or production authorization. New CI pending; no P0 gate closed.


### Phase 51E disposable interval correction
7af019e AI network job 158414375520 failed before network setup:
knowledge_network_drill requests 1s, node_restore.configure allowed only
150ms/400ms. Permit exactly 1s as the additional explicitly reviewed
fixture interval, preserve existing default and strict rejection of
other strings; add regression for 1s and no writes on invalid intervals.
No live configuration, freshness policy or authorization change.
Bilateral timeout step on 7af019e also passed. Scheduled migration still
pending at review. Preserve concurrent e56e33b error-ack tests.
New CI required.


### Certification 15 — native P2P follower and canonical research consumers

Base 7af019e preserves the parallel encrypted AI multi-epoch admission
fixture. The cb955f2 Go job 158412197367 passed the real canonical
range cross-check (step 10), four native processes (step 14) and
actual two-binary scheduled migration (step 23). Independent native
SDK snapshot job 158412197940 passed. These are isolated acceptance
tests, not formal production approval. Remaining workflow steps were
still running at review.

Three changes:
1. Separate native P2P state-sync CI job reuses the four existing
   regular native provider workers, with explicitly scoped temporary
   loopback RPC ports and SDK snapshots at H=10. A fifth fresh
   non-voting follower uses CometBFT's real P2P state sync, two RPC
   witnesses and the signed fixed-Genesis trust anchor. Its ABCI
   wrapper forbids InitChain, records actual accepted chunks and
   checks restored H=10 AppHash; then compares H=12 signed historical
   state, ledger/supply/reserve proofs and archive pin to providers.
   No source DB copy or imported validator key. New test not yet run.
2. Optional --canonical-range-review on the existing local Explorer
   bridge recomputes the exact pinned registry at startup. The
   /api/v1/ranges/canonical endpoint rechecks cursor on each read and
   Celestial page exposes a distinct mathematical frontier mode.
   No implicit association with native block height or on-chain range.
3. Existing AI range-observation command accepts --canonical to
   recompute mathematical provenance and supply the bounded read-only
   slot context. Unsupported slots remain unverified. No learning,
   reward, source-authority or production mutation. Tests extend the
   actual canonical fixture and browser/bridge checks.

New CI pending; no public node or independent operator acceptance.
No live migration or formal F/H gate closure.


### Phase 52A AI production admission audit

51E repository 51282811462 passed; isolated AI job 158414375520 failed before validator start (unsupported 1s disposable interval). Add exact allowlist correction and regression, new CI required. Native profiles and independent snapshot job passed; ordinary Go pending at review. Preserve e56e33b. Source-specific AI release inventory records ten open/blocked gates: regular wiring, complete AppModule genesis, historical authority, long-horizon storage, budgets, governance, independent recovery, runtime isolation, upgrade and acceptance. Diagnostic Go rotation regression, exact 100k-record archive capacity forecast; no blocker closure. F1–F6 and H1–H10 binding; no live migration.


### Certification 16 — native snapshot replicas, private committed range and frontier overview

Base de9ee49 preserves parallel AI release diagnostics. Certification
14 cb955f2 complete CI passed (51282153545 / 51282153600).
Certification 15 repository checks passed (51284783798); native
P2P state sync independent job 158420929291 step 4 and SDK snapshot
job 158420928592 passed. Full Go CI was still running at review.

Three changes:
1. Extend actual SDK snapshot restoration to rebuild the original
   descriptor's ordered chunks from bounded local replicas using
   the externally pinned transport manifest. Manifest-only replica,
   corrupt fragment and valid manifest-less sources, missing
   fragment and wrong pin rejection; restore actual reconstructed
   bytes and reverify signed AppHash. Not independent providers or
   IPFS upload, no operator data writes.
2. Private native_range_review tagged test mounts the existing
   range keeper only in the native review app. Test-only InitChain
   callback registers the real Python vector selected by an explicit
   fixture manifest pin, rejects incorrect approval/replay, verifies
   committed cursor and slot memberships against signed H+1 AppHash,
   reopens same application DB and rechecks. Ordinary, local
   operator and standard native profiles remain unchanged. No
   public Msg, governance admission, economic rights, post-genesis
   append lifecycle or final consensus rule. The fixture pin is
   generated from the same CI vector, not an external authority.
3. Existing Control Center displays native ordinal and separate
   canonical mathematical frontier, their coverage gap and links to
   the Celestial/AI workspaces. Distinct local evidence labels,
   no on-chain extension inferred; browser summary does not verify
   cryptography itself. Tests cover disabled, invalid and differing
   frontier observations. No AI learning mutation.

New CI pending. No live migration or formal F/H gate closure.


## Contributor Liquidity Waves — Pflichtabnahme vor wirtschaftlicher Aktivierung (23.12.2026)

[Contributor Liquidity Waves V1](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md) ist die gemeinsame Erweiterung zu
Idee 399 und H1/H2/H10, nicht ein konkurrierender Monetary Keeper.
20.000 USDC netto und 1.000–4.000 Contributors sind Finanzierungsziele,
40/10/10/10/10/10/10 Mio. INPI sieben jährliche Matching-Obergrenzen,
7 % innerhalb der 10 % Chain-Creator-Allokation ein freizugebender
Contributor-Kandidat (0,7 % der Gesamtemission). Keine Zusatzemission.
Alle L01–L20 und T1–T3 berücksichtigen: T1 Offline-Integer-/Stressprüfung,
T2 native Testasset-Integration inkl. Claims, IBC, Migration, T3 unabhängige
Sicherheits-/Rechts-/Betriebsabnahme. Vier siebenjährige Offline-Szenarien
sind berechnet; vollständige Tests und Freigaben offen. Kein echtes Geld,
kein öffentlicher Finanzierungsaufruf und keine Live-Migration. Vor jeder
Wave gesonderte Freigabe. Bereits verdiente Ansprüche erhalten; neue
Einlagen dürfen keine alten Verpflichtungen finanzieren. Kein Zwang zur
Ausschöpfung der Genesis-Reserve und keine garantierte Kursentwicklung.
F1–F6 und alle bisherigen Mainnet-Blocker bleiben unverändert; eine spätere
Liquiditätsaktivierung darf die sichere Foundation-Entwicklung nicht blockieren.


### Supply certificate review candidate — exact CI artifact binding (F1–F6/H2.5/H2.7)
Base 397d7da retained, including concurrent native snapshot/range
and AI admission work. 2362ffe Repository CI SUCCESS (51284569796),
Go job 158420216641 step 15 SUCCESS including signed error acknowledgement
refunds. 7af019e job 158414375048 step 23 SUCCESS (two-binary scheduled
migration after named map correction). New certificate collector stores
bilateral summary with actual test executable hash and Genesis root,
retains existing migration summary with distinct binary hashes, and
binds both to the lexical supply inventory by exact artifact byte hashes,
Git revision, CI run/attempt and deterministic detached certificate pin.
Checks receipt order/uniqueness, exact counters, final zero escrow/voucher,
module version transition and actual supply/issuance deltas in reported
migration snapshots; new unit tests for tampering and incomplete reports.
CI emits a 14-day supply-certificate-review artifact with all three inputs.
This is a summary reconciliation, NOT authentication of CI execution,
raw proof replay, independent operator trust, selected production binary
or runtime coverage of lexical sites. All registry sites remain OPEN;
all release and authorization flags false. CI step precedes remaining
checks, so cannot assert full CI passed. No live migration or gate closure.


### Certification 17 — scheduled range admission, bounded lookahead and paired frontier evidence

Base 8bd3d5b preserves contributor liquidity / seven-year stress model
documentation. Certification 16 independent SDK snapshot recovery
job 158424876226 and P2P state sync job 158424876326 succeeded.
The real range commitment step was still pending at review.

Three related changes:
- Preserve the existing InitChain range fixture and add a separate
  scheduled H=3 case on the regular native CometBFT app. A private
  pre-Load PreBlocker delegates to the ordinary SDK module order then
  calls a review-only range hook. Exact canonical fixture pin, rejected
  incorrect approval/replay, unchanged H=2 cursor, signed H=3 cursor
  and slot proofs, exact emission delta and historical reopen checks.
  No public Msg, governance authority or operator activation.
- Add a bounded read-only lookahead planner for the existing verified
  registry. Complete row target with default two rows ahead, cap at
  1048 complete rows (existing computation budget); explicit uncovered
  slots and exhausted budget, no automatic append or mint. CLI
  canonical_digits.py --verify-existing PIN --plan-ordinal N.
- Existing bridge /api/v1/frontier pairs separately scoped native and
  canonical observations with a deterministic digest and optional
  lookahead plan. Missing or invalid sources remain null. Control
  Center exports the paired report; Celestial anchors carry its pin;
  AI range-observation --canonical can optionally consume the
  exported pair using a separately retained pin, recomputes canonical
  digits and compares the report, does not independently verify native
  signatures or mutate learning. No claim of atomic snapshot, actual
  consensus extension or economic rights. New tests pending.

No live migration, formal gate closure or public deployment.

Supply certificate source identity correction: regular native fixture
uses inpinity-native-release-review, not the older overlay Genesis test ID. Keep exact
bilateral chain identity check, no relaxed acceptance. 2362ffe job
158420216641 also completed scheduled migration step 23 SUCCESS.
New CI required for certificate artifact.


### Phase 52B admission and recovery measurement candidate

52A de9ee49 repository 51285330810 passed; Go pending, native P2P follower/memo/snapshot jobs passed. Corrected 51E network drill pending. Preserve e52bf02. Add fixed-stage monotonic timings and observed block margins in actual disposable drill, local orchestrator duration and tagged SDK handler gas samples including maximum-size malformed witness. New CI required; no worst-case guarantee, consensus clock, fee change, production authority, P0 closure or migration. F1–F6 and H1–H10 remain binding.


### Certification 18 — reviewed range certificates, incremental canonical append, rarity separation

Base db09f8b: complete repository and Go CI succeeded (51287533240,
51287533553), including scheduled range commitment. Earlier e48f057
Go failure was in source-bound supply certificate assembly, not in
the range test; current base is green. Preserve parallel AI gas and
knowledge-cycle evidence.

Three related changes:
1. Add review-only Ed25519 threshold certificates to existing
   rangestore. Explicit externally selected authority pin, fixed
   ordered distinct public keys, epoch, chain, exact Genesis hash,
   prior head, manifest and interval, bounded activation window.
   Atomic AppendReviewed writes both existing range and certificate
   or neither; duplicate signer, insufficient quorum, invalid
   signature, wrong pin and replay rejected. Existing Append
   intentionally unchanged. Scheduled native H=3 fixture uses
   deterministic 2-of-3 test keys, verifies persisted receipt and
   no earlier admission. No real governance election, public Msg
   or production authority. Keys are fixture-only.
2. Extend canonical_digits.py with --extend-existing CURSOR_SHA256
   --rows N. Recompute the full mathematical prefix with both existing
   algorithms, compare all previous segments, append only the next
   complete rows under the existing atomic cursor CAS. Reject stale
   pins, shrinkage, and budget overflow. Test real row 1003 after
   rows 1001-1002 and reverify the two-segment history. This is
   incremental storage, not incremental Chudnovsky computation;
   no automatic background append.
3. ReviewRarityAt exposes the existing axis-neutral score and
   certificate admission height, distinguishes future, reached or
   late candidate height under Model A start=2. All results retain
   economic rights and production authorization false. Scheduled
   native test verifies future slot score cannot imply payout.
   No monetary keeper or Rarity policy change, no retroactive
   reward, no final DEC-002/003 decision.

New CI pending; no public deployment, live migration or formal gate closure.

Review correction: derive the row directly through existing geometry.FromGlobalIndex; SlotProof has no Row field. Avoid redundant Merkle construction in read-only score review. CI pending.


### Bilateral loopback HTTP JSON-RPC transport boundary (H2.5/H2.7/F6)
2362ffe all eight CI jobs SUCCESS (51284570146/51284569796), including
signed error ack refunds, scheduled native migration and four-window AI
network recovery after interval correction. db09f8b all nine CI jobs
SUCCESS (51287533553/51287533240), including independent P2P state sync
and supply certificate candidate. Retain latest c1474ac range/AI work.
Reuse the same bilateral tagged test with two distinct ephemeral IPv4
loopback RPC listeners and actual HTTP JSON-RPC clients. No environment
proxy/redirect or off-fixture dial; unsafe RPC disabled. Signed txs,
headers, historical ABCI memberships/nonmemberships and ack events now
cross the socket transport; direct SDK reads remain fixture assertions.
Check node identity and remote ABCI committed height before reads.
Retain complete existing 8 handshake/19 packet receipts, 3 successes,
2 timeouts and 2 error ack refunds. Extend source-bound certificate
summary and require exact transport scope in new CI; older summary
verification unchanged. Same OS process; generated fixture validator
sets, no public RPC, external relayer or independent operator trust.
No ordinary daemon changes, no live migration, no gate closure. CI pending.


### Phase 52C AI authority candidate

52B db09f8b full repository/Go CI passed (51287533240 / 51287533553), including corrected 51E four encrypted windows, 16 validator comparisons, recovered lesson versions 1–4 and measured handler gas/timing. Add isolated pure network/genesis-bound stable-principal policy with initial pause, exact one-window scoped delegation, revision-checked replacement, revocation and pause, plus test-only existing keeper record compatibility. No authenticated/persisted routing, live pause enforcement or production governance approval; 52A blockers remain open. New CI required. F1–F6 and H1–H10 binding; no migration.


## Permanent Liquidity Growth Vault — Variante A (23.12.2026) — Pflicht vor wirtschaftlicher Aktivierung

Projektinhaber bestätigt Variante A als Entwicklungsrichtung. Zentraler Vertrag: [Contributor Liquidity Waves / Permanent Vault](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#12-permanent-liquidity-growth-vault--bestätigte-variante-a). Alle L01–L20 und LV01–LV22 (42 lokale Anforderungen, teilweise überlappend) in vorhandene Idee 399, F1–F6, H1/H2/H8/H9/H10 und T1–T3 einordnen. 5 % der bestehenden Validator-Emissionsallokation, kein zusätzlicher Mint; bei 100 INPI Reward 42,75 F1, 2,25 Permanent Vault. Bestehende F1-Ansprüche, Gebühren, Stake und Slashing unberührt. 15 Mrd. INPI absolute Obergrenze als zu normierender Cap-Vertrag; keine erzwungene Ausschöpfung. 7 % des 10%-Chain-Creator-Vaults separat. Aktivierung der Akkumulation und Matching-Freigabe getrennt, standardmäßig deaktiviert. Reale Quote und LP-Rechte atomar buchen, keine einseitige INPI-Zufuhr oder doppelte USDC-Buchung. 50k/100-Nutzer und 1–2 Mio. Pilottranche sind zu validierende Kandidaten, nicht beschlossene Live-Schwellen. Budgetmodell bis 10.000 Jahre gerechnet; vollständige neue Stressläufe, Go/Python-Vektoren, SDK-Integration, unabhängige Betreiber-, Sicherheits- und Rechtsabnahme offen. Mainnet Foundation nicht von späterer AMM-Aktivierung abhängig machen. Kein Live-Upgrade, keine Vermögensbewegung, keine automatische Änderung der Geldpolitik.


### Certification 19 — authority lifecycle, historical review proof, long-horizon growth economics

Base e0d8422 preserves confirmed liquidity variant A documentation.
Certification 18 c1474ac repository checks passed. Its regular-msgs
network job 158525245809 failed at remote Buf generation deadline,
not at the range implementation. On e0d8422 the regular-msgs job
158528248771 and real canonical range SDK step in 158528248931 passed;
remaining Go CI was still running at review.

Three changes:
1. Isolated keeper lifecycle with explicit bootstrap Genesis/authority
   pin, threshold-signed staged proposal, pending/ready/expired/stale/
   superseded/executed states and atomic execution. Rotation requires
   old AND new threshold signatures, next epoch and exact activation
   height. Prior proposals remain historical and cannot execute under
   the new authority; the same manifest can be proposed in a new
   epoch. Native H=2 stages, H=3 executes; unit test rehearses
   rotation, expiry, replay and re-proposal. No public Msg/elections,
   real committee, emergency recovery or production integration.
2. Historical review verifier binds existing row/segment and admission
   certificate memberships at one externally authenticated AppHash,
   exact chain, Genesis and historical authority pin. Recompute
   complete-row score and candidate height, reject altered receipt or
   wrong authority; native test compares historical proof to keeper
   read before and after reopen. Does not independently prove the
   entire authority rotation lineage, entitlement or public admission.
3. growth_economy.py reuses existing integer monetary/row model to
   report complete-row digit demand, budget exhaustion, epoch,
   scheduled/actual issuance, gross/net/burn and Rarity allocations
   at explicit ordinals, including halving and cap exhaustion.
   Reviewed frontier is an input assumption, not authenticated.
   No market forecast, game-resource policy or claim simulation
   invented; resource production explicitly null. No economic change.

New CI pending. No live migration, public activation or formal gate closure.


### Bilateral IBC separate OS process boundary (H2.5/H2.7/F6)
Base a51297d retained, including e0d8422 permanent liquidity
variant A documentation (no financial activation). faee391 Go job
158526111726 SUCCESS including HTTP bilateral lifecycle, scheduled
migration and supply certificate; separate AI protobuf comparison failed.
e0d8422 repository CI SUCCESS and Go 158528248931 bilateral/migration/
certificate SUCCESS; corrected protobuf stage passed, full CI pending
at review (51316385892/51316385943). Add independent tagged two-process
client regression, not a rewrite of the accepted full HTTP packet suite.
Fresh private temp root, two distinct child PIDs, network IDs, Genesis
hashes, node/validator keys and databases; exact pins and bounded worker
spec, loopback-only RPC, no funded owner key in worker input. Parent's
empty SDK app used only for encoding/signing. Historical account query
via RPC; actual signed CreateClient/UpdateClient in each direction,
modified root rejected, prior/updated client state and consensus state
proved against real signed destination AppHash. Three source Monetary
memberships per direction checked against committed client root (raw
ICS23 in parent, not another destination VerifyMembership call). Child
shutdown and bounded test report; distinct CI artifact. Full packet
relay across OS processes, standalone relayer, independent operators
and supply certificate inclusion of this new artifact remain open.
No ordinary daemon or live state change. New CI pending.


### Phase 52D.1 complete tagged AI app genesis candidate

52C repository/ordinary Go/native passed; isolated staged Pyramid protobuf comparison failed. Subsequent e0d8422 complete CI passed (51316385943 / 51316385892). Preserve a51297d. Integrate existing complete bounded archive in tagged AppModule export/validate/init, retain legacy registry-only compatibility, context checks, exact re-export and tagged router regression. New CI required. Embedded integrity pin is not external authentication. AI-P0-02 remains blocked pending full daemon height-preserving export/import and upgrade acceptance; long-horizon segmented archive and persistent authority pending. F1–F6 and H1–H10 binding; no migration.


### LV23–LV25 — produktfinanzierte Liquidität und Sicherheitsreserve (23.12.2026)

Der Projektinhaber bestätigt die korrigierten LV23–LV25 als Entwicklungsanforderungen in der [zentralen Liquiditäts-MD](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#13-produktfinanzierte-liquidität-validator-sicherheit-und-auktionen--lv23lv25). Gesamt 45 lokale L/LV-Referenzen, vorhandene Ideen 399/400 und F/H-Gates wiederverwenden. Reihenfolge: Foundation zuerst; Variante A und getrennte Vaults; atomare Matching-/Depth-/Proof-Abnahme; Creator-Pools und tatsächliche Serviceeinnahmen; eigenständig gedeckter Validator-Sicherheitsfonds. Darlehen und öffentliche Token-Auktionen optional P2 mit eigener Rechts-/Sicherheits-/Governance-Freigabe, keine Mainnet-Foundation-Blocker. Keine neue Emission, keine doppelte LP-/Quote-Buchung, kein Zugriff auf fremde Ansprüche, keine Preisstützung. T1–T3 gelten auch für LV23–LV25; nur Offline-Rechenbeispiele, vollständige Tests offen. Keine wirtschaftliche Aktivierung oder Änderung der laufenden Chain.


### Separate-process IBC compile correction
0388334 and 0f3a70d repository CI and five of six Go jobs passed;
Go jobs 158543138218 and 158543789201 failed compiling tagged tests:
IBC-Go v11 exported.ClientState has no GetLatestHeight method. Neither
new process test was executed. Assert decoded concrete Tendermint
ClientState, validate chain identity and state, compare LatestHeight
field. Give process test its own native_ibc_process_review build tag
and CI invocation so compilation cannot prevent the established
native_ibc_review HTTP suite from running. Preserve f3c65d7
including AI checkpoint archive work. No proof relaxation or live
changes. Re-run both tests; process evidence and full CI pending.


### Certification 20 — authority lineage, partitioned arithmetic and growth explorer

Certification 19 a51297d completed both CI workflows successfully
(51320305081 / 51320305176). Subsequent parallel AI archive and
liquidity documentation preserved. Parallel bilateral native IBC
test on 0f3a70d failed compilation because exported ClientState no
longer exposes GetLatestHeight; use checked concrete Tendermint state
and its LatestHeight field, retaining the exact assertion.

Three improvements:
1. Full bounded (16 epochs) authority lineage proof at a single
   separately authenticated AppHash: exact active pointer, bootstrap
   pin, every committed epoch record, consecutive epochs, increasing
   heights, old AND new threshold signatures. Historical admission
   must fall within that authority's activation interval. Tests
   cover real IAVL membership after rotation, truncated and altered
   history, wrong bootstrap and future epochs; scheduled native
   H=3 fixture also checks the single-epoch proof. No public election.
2. Refactor the existing exact integer algorithm to optionally combine
   ordered Chudnovsky term partitions, with diagnostic triple hashes
   and existing mpmath comparison. Separate canonical_compute_experiment.py
   explicitly permits precision above 1.1M up to 2M decimal digits.
   Default canonical registry, append and frontier limits unchanged.
   Tests compare small exact partitions; full 2M run not performed.
   No persistent computation checkpoints, measured scalability or
   new registered digits claimed. No automatic append.
3. Existing Tokenomics page exposes read-only /api/v1/tokenomics/growth
   using existing growth_economy model. Fixed explicit 100M Genesis and
   1,004,004 assumed frontier, exact decimal strings, row boundaries,
   halving and long-horizon digit demand. Browser labels model and
   checks arithmetic, not consensus or report hash. No market, resource,
   payout or live-supply claims. New CI pending.

No live migration, economic changes, public activation or F/H gate closure.


### Certification 21 — persistent computation work, worker review and range history explorer

Certification 20 cddf5b1 both workflows succeeded (51331151177,
51331151237). Three changes:
- Persistent explicit local work plan pinned by SHA256, immutable
  per-interval files, bounded resume after interruption, no automatic
  registry append. Reuse existing exact Chudnovsky splitter; final
  assembly rechecks every triple and compares mpmath. The higher
  experimental ceiling remains 2M, no claim of a full 2M run.
- Separate local process workers (up to four), standalone interval
  export/import, external part pin and exact arithmetic recomputation,
  duplicate/mutated part rejection. This is portable work exchange,
  not a remote network scheduler, authenticated worker identity or
  demonstrated speedup. Rechecking all triples intentionally costs
  compute; resume avoids losing stored results but not final review.
- Existing native range fixture exports portable row, admission and
  authority lineage memberships for four slots. checkpointverify
  --range-history CHAIN GENESIS_SHA256 APPHASH BOOTSTRAP_PIN HEIGHT
  verifies them against externally supplied identity. CI produces a
  bundle and summary artifact, with SHA256 of exact summary bytes;
  CI fixture identity is not an independent production trust anchor.
  New read-only range-history page imports the pinned summary,
  navigates epochs and slots and clearly labels external AppHash
  trust and absent economic rights. Browser does not verify proofs.
New CI pending. No new registered digits, production governance,
economic changes, live migration or formal gate closure.


### Certification 22 — measured arithmetic rehearsal, signed worker attribution, AI research context

Base fa74c2c: repository checks 51348690838 passed, actual canonical
range SDK/export step (job 158638358295 step 10) passed, native P2P
and SDK snapshot jobs passed. Remaining Go CI was running at review.

Three changes:
1. Separate CI benchmark job for 2,000,000 decimal digits, using
   actual persisted work plan, one saved part, bounded process
   resume, exact recomputation and mpmath plus archived Genesis
   comparison. Measure wall time by stage, archive size and parent
   RSS (not total worker memory). Upload actual JSON report only
   after success. No benchmark measurement or speedup claimed yet.
   Small regression test and prepublication work storage budget.
2. Explicit Ed25519 worker roster pin bound to job, signed interval
   and exact part digest; local key generation is exclusive mode
   0600, no secret in report. Separate archive verifies signature
   and recomputes arithmetic before acceptance, rejects duplicate
   intervals, wrong roster, altered signatures and correctly signed
   wrong arithmetic. This proves key possession and valid result,
   not who calculated it, unique human identity, worker time,
   network independence or entitlement. No automatic import into
   the existing arithmetic work directory. Single local coordinator.
3. AI mathematical-contributions command recomputes signed archive
   evidence from pinned inputs, supplies bounded research context,
   does not trust a submitted summary or modify training, rewards,
   consensus or registry. Tests exercise actual read-only context.
   Partial and complete interval coverage are distinct from final
   independent Pi/Phi prefix verification.

New CI pending; no new registered digits, production authority, live
migration, token rewards or formal gate closure.


### Separate-process signed IBC handshake candidate (H2.5/H2.7/F6)
758c9b4 and cddf5b1 all nine CI jobs SUCCESS (51330851324/51330851376
and 51331151237/51331151177). Separate-process signed bilateral clients,
full same-process HTTP packet lifecycle, migration and supply review
passed. Base 9be381d retained, including persistent range worker
checkpoints and historical proof export; latest base CI still running
at review. Extend the existing tagged two-worker/controller fixture with
actual signed Connection and Channel INIT/TRY/ACK/CONFIRM. Read all
states over loopback HTTP RPC against real signed successor roots;
controller keeps only an empty SDK codec/signing app. Eight transitions,
eight client updates, eight source memberships, sixteen destination
client and consensus memberships and twelve initial/final Monetary
memberships with exact native emission reconciliation. Reject wrong
connection path, channel version, and repeated ACK/CONFIRM; both
channels OPEN and initial send sequence proved. Bounded extended
worker/test timeouts; CI validates report fields. Same-process HTTP
suite retained; cross-process packet relay, durable standalone relayer,
independent operators and formal release approval still open. No live
migration, ordinary daemon or Genesis changes. New CI pending.


### Certification 23 — controlled research assignment, pinned history and Research Center

Certification 22 actual two-million-decimal-digit benchmark succeeded:
workflow 51349697754, job 158641847627, step 5. CI runner measured
total 5.970445 s, first saved part 0.010427 s, resume 0.750542 s,
final recomputation 5.208435 s, initialization 0.001041 s. Artifact
constant-work-benchmark ID 17670291262. Exact recomputation, separate
mpmath comparison and Genesis prefix assertions passed. No measured
parallel speedup or general performance guarantee. Other CI still
running at review. Base 996b710 preserves parallel IBC worker proofs.

Three changes:
1. Deterministic pinned round-robin assignment of exact existing
   Chudnovsky intervals to registered keys. Explicit worker CLI
   checks assignment and signs existing canonical contribution
   envelope; research review rejects valid signatures from wrong
   assigned key. Manual portable files, no networking or scheduler.
2. Append-only bounded local research review history (64 reports),
   external retained head, previous digest, monotonic immutable
   interval evidence and recomputed per-key counts/terms. Context
   rechecks the entire current signed archive and exact latest review.
   Historical reports are hash-linked, not separately signed;
   external head required. Single local coordinator; no proof of
   work effort, reputation token, human identity, anti-Sybil or
   consensus authority. Legacy contribution archive is unchanged.
3. Research Center linked from existing Control Center; local
   pinned JSON report import, interval progress, per-key counts
   and AI evidence identifiers. Browser recomputes canonical
   digest and counts, not worker signatures/arithmetic. AI optional
   pinned history input uses same recomputation, read-only.
   New tests cover stale heads, dropped/replaced intervals,
   assignment mismatch and UI scope. CI pending.

No registry limit change, live migration, rewards, learning writes,
public activation or formal F/H gate closure.


### Separate-process signed ICS-20 round-trip candidate (H2.5/H2.7/F6)
996b710 Repository CI SUCCESS (51349996526); Go job 158642904316
passed both bilateral HTTP and separate OS process handshake steps
(51349996598). Full latest workflows still in progress at review.
Preserve base 19cace1 and mathematical interval assignment and
contribution history. Extend the actual OPEN two-worker channel with
three successful packet cycles: 100 native base units outbound, then
30 and 70 voucher base units returning. Signed send/recv/ack, exact
packet and ack commitments, receipt, source commitment nonmembership
after settlement, denomination trace, and actual duplicate NOOPs.
Controller queries historical SDK store proofs via HTTP only; authenticate
bank escrow, transfer module total escrow, remote voucher supply/balance
and native Monetary ledger/supply/reserve at every checkpoint, including
zero via nonmembership (or decoded zero). Check escrow = outstanding
vouchers + pending transfer and ordinary issuance only. Reject tampered
payload with absence of receipt. Report distinct eight handshake and
nine packet receipts, six additional client updates, 18 economic points
and 108 balance plus 108 Monetary proof observations (not necessarily
unique keys or independent proofs). This is success-path packet relay
across OS processes; timeout/error ack paths remain in existing passing
same-process HTTP fixture. Standalone persistent relay journal, recovery,
independent operators and formal supply certificate inclusion still open.
No live migration, ordinary daemon or Genesis changes. New CI pending.


### Certification 24 — threshold research review, typed tasks, explicit AI evidence admission

Certification 22 9be381d both workflows succeeded (51349697751,
51349697754). Certification 23 repository checks 51350705944
succeeded; remaining Go CI running at review. Base 75e35a7 includes
parallel signed ICS20 round-trip process work; repository checks green.

Three changes (100–102):
- Bounded task-specific Ed25519 reviewer authority, externally retained
  pin, at least two distinct registered reviewers, threshold
  signatures over task/authority/result. Each explicit attest and
  certify call recomputes the actual result. For Pi/Phi reviewers
  must be disjoint from the worker roster. Reject wrong result,
  duplicate signers, insufficient threshold, wrong pin or signature.
  This is review-key quorum, not independent operators or blockchain
  consensus, and never grants rewards.
- Versioned allowlisted task protocol supports existing Pi/Phi
  pipeline (requires complete signed assigned history and matching
  finalized work archive) and bounded Fibonacci (exact iteration
  and fast doubling, n<=10000). No arbitrary code dispatch,
  new digit limits or automatic registry write. Small real prefix
  and Fibonacci test fixtures.
- Explicit AI mathematical-evidence admit/read command: independently
  retained task, authority and certificate pins, recomputation,
  explicit confirm, exclusive immutable per-task certificate in
  the existing AI home. Lookup rechecks the full evidence and source
  paths, if required. This is typed local research evidence, not
  lexical lesson injection, model training, autonomous learning,
  genome inclusion or proof of human identity. Tests cover
  tampered certificate, wrong pin, replay and read-only lookup.
New CI pending; no public deployment, migration, monetary change
or formal F/H gate closure.


### Persistent offline relay observation and intent journal (H2.5/H2.7/F6)
Base 03b761d retained. 75e35a7 repository CI 51352561768
SUCCESS; Go job 158651695605 completed ordinary Go regression, four
native validators and same-process HTTP packet lifecycle; separate-
process round trip still running at review. Add chain/scripts/
relay_journal.py and six offline regressions. Route identity binds both
network/Genesis hashes and channel paths, source+sequence, ICS-04
packet commitment (timeout timestamp/revision/height + data hash).
SQLite atomic initial creation, transactional append, externally pinned
hash chain, strict fields, bounded replay, idempotent exact duplicate,
conflicting packet rejection and monotonic lifecycle (send, receive
success/error, matching acknowledgement or matured timeout claim).
Persist prepared transaction hash before any future broadcast; observed
conflicting settlement retained with ambiguity and further preparation
blocked. No signing material, no actual submission, no retry scheduler,
no chain proof verifier. Claimed receipt/timeout metadata references
external artifact digests; cannot authenticate actual execution or
maturity alone. Fresh authenticated chain evidence required before any
later relay action; manual reconciliation interface still open. No live
mutation or production approval. Repository CI exercises tests; fresh
CI pending. Separate-process refund paths and journal integration into
real relayer/controller remain open.


### Phase 52D.2 segmented AI checkpoint transport candidate

52D.1 repository and isolated AI passed; separate IBC compiler failure corrected in parallel, ordinary Go 51349996598 passed. Preserve 75e35a7. Add direct bounded keeper segment export, pinned descriptor and lineage validation, selective lookup and protected filesystem adapter, exact historical record bytes; new CI required. No full SDK genesis/import expansion, legacy registry transport, pruning, independent state proof, P0 closure or migration. F1–F6 and H1–H10 binding.

Crash between SQLite commit and external pin export: add read-only
recover --trusted-prefix to verify the retained prefix and present a
hash-consistent candidate suffix, explicitly unauthenticated and not
automatically adopted. Normal append/status still require exact current
external head. Regression covers stale pin, unknown prefix, tampered
suffix and no implicit broadcast/adoption. 75e35a7 Go step 17 SUCCESS:
actual separate-process success-path ICS20 round trip and historical
supply proofs passed; remaining full CI in progress at review.


### Certification 25 — exact arithmetic tasks, mathematical evidence graph, Genome companion

Certification 24 repository checks 51354119948 passed, including
the research protocol tests. Go CI was still running when inspected.
Preserve concurrent IBC relay packet / prepared intent journal.

Three changes (103–105):
1. Add three allowlisted mathematical task kinds to the existing
   threshold research protocol: prime-list-v1 (Eratosthenes and
   trial division through 10,000), sqrt2-prefix-v1 (integer square
   root and exact bisection), e-prefix-v1 (exact factorial-series
   remainder interval and mpmath). Both constant prefixes bounded
   to 1,000 fractional digits; output is floor-scaled integer,
   not rounded floating-point text. Existing task formats and
   certificate signature domain unchanged.
2. Mathematical graph reads a pinned explicit selection of up to
   12 previously admitted local certificates, recomputes each
   certificate and derives typed relations: exact Fibonacci ratios
   bracketing Phi, listed primes dividing a nonzero Fibonacci
   value, strict decimal intervals, ordering only when bounds
   are disjoint. Pi/Phi certificate hashes do not themselves
   assert numeric relationships; short exact prefixes are freshly
   recomputed for the graph. No guessed relationships, complete
   factorization claim or automatic lexical learning.
3. Mathematical Genome companion uses existing unified_genome.verify
   and existing ordered Merkle/proof code. Commits base manifest/root,
   selected reverified graph and each selected certificate. Explicit
   build and verify CLI, no overwrite or writes inside source
   package. Actual unified fixture test replays base and evidence,
   checks inclusion proofs and missing certificate rejection.
   Existing unified/private/encrypted archive schemas and hashes
   unchanged. Companion is NOT yet included in encrypted recovery
   archives; no atomic capture, model training or on-chain admission.

New CI pending; no public activation, live migration, rewards or
formal production gate closure.


### AI checkpoint filesystem boundary regression correction
cbae8cb Repository CI 51354946559 SUCCESS (journal recovery included).
Go jobs 158659927649 and 158661205255 failed TestKeeperDiagnosticsBoundary:
parallel checkpoint segment adapter directly imported os in a keeper.
Tagged AI job 158659928156 failed two outdated export test invocations
(missing directory argument). Move filesystem export/read/verify adapter
to chain/offchain/checkpointfiles, with no keeper dependency; keeper
retains deterministic selected manifest verification and lookup through
bounded reader callbacks. Preserve pin domains, semantic checks, private
filesystem checks, manifest-last publication and selective file lookup;
validate content-addressed filenames at adapter boundary. Update existing
fixture tests to exercise adapter and correct export directory argument.
Do not weaken diagnostics boundary or enable AI consensus wiring.
Preserve base 59edec5 exact arithmetic and verified math evidence
work. No live change. New Go and tagged AI CI required before expanding
separate-process timeout/error-ack integration.


### Certification 26 — encrypted mathematical recovery, Knowledge Explorer, bounded hypotheses

Certification 25 repository checks 51355314890 passed, including
new arithmetic and Genome tests. Go CI 51355315072 failed in parallel
AI keeper boundary and tagged tests; subsequent 3dc1663 moves the
filesystem adapter outside the keeper and repairs tagged tests.
Newer Go CI still running at review. Preserve concurrent work.

Three changes (106–108):
- Native age-encrypted mathematical companion sidecar binds the exact
  base Genome manifest and companion pins. Replay each selected
  source-free certificate and graph, using the existing unified
  Genome verifier, and recover only into a fresh directory with
  hash-named artifacts and relocated selection. Existing base
  encrypted archive schema unchanged; decrypt base with the existing
  tool first. Pi/Phi source-dependent certificates explicitly excluded
  until complete portable worker archive recovery is supported.
  No signing secrets included, no live AI restoration, no claim of
  atomic capture. Test includes actual age seal/open and relocated
  graph replay. Original graph identity retains the original selection
  pin; relocated paths yield a new selection pin.
- Mathematical Knowledge Explorer links from Research Center;
  import pinned graph JSON, verify digest/node IDs and structural
  references, filter nodes and navigate connected relations. Browser
  does not verify signatures or arithmetic.
- AI mathematical-hypothesis command recomputes selected certificates
  and evaluates allowlisted constant-order or Fibonacci primality
  questions. Exact disjoint bounds, divisor witnesses, sufficient
  prime coverage or explicit inconclusive; no universal conjecture
  proof or arbitrary code. Test covers positive, refuted and
  inconclusive cases. No automatic knowledge mutation.

New CI pending; no deployment, live migration, rewards or formal gate closure.


### Adaptive Pi-Phi Liquidity Protocol — LV26–LV49 (23.12.2026)

Projektinhaber bestätigt Aufnahme von 24 zusätzlichen Liquiditätsanforderungen (LV26–LV49) in die [zentrale MD](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#14-adaptive-pi-phi-liquidity-protocol--lv26lv49), insgesamt 69 lokale L/LV-Referenzen. Bestehende Ideen 399/400, F/H-Gates und T1–T3 wiederverwenden. Variante A unverändert, fünf adaptive Faktorobergrenzen, 70/20/10 als Testkandidat, Zero-Bonus-Settlement (identischer normaler Referenzoutput), echte Bucket-/TX-/Block-/Periodencaps, unabhängige Price-/Depth-Gates, Fee-Parität, LP-Benefit-Firewall, Proofs, Recovery und autorisierte Policy-Versionen. 15 offline Integer-Vektoren mit unmittelbarem Rückverkauf geprüft, kein Beweis allgemeiner Arbitragesicherheit. Vollständige siebenjährige Hybrid-Stressmatrix, unabhängige Go/Python-Vektoren, SDK-Integration und unabhängige Sicherheits-/Rechts-/Wirtschaftsabnahme offen. Keine Garantie eines INPI-Preises. Hybrid Default OFF und gesondert freizugeben; keine Mainnet-Foundation-Blockade durch optional nicht aktivierte Funktion. Keine Live-Änderung oder Gate-Schließung durch Dokumentation.


### Certification 26 follow-through — paired recovery and hypothesis evidence navigation

A concurrent main commit already implemented the three base Certification 26
items. Reuse mathematical_archive, mathematical_hypotheses and the existing
Knowledge Explorer rather than adding duplicate modules. Preserve adaptive
liquidity LV26–LV49 planning. Repository checks for 59edec5 passed; Go keeper
boundary correction 3dc1663 repository checks passed, full Go CI pending at
inspection.

- Extend the existing archive with mathematical-recovery: both original age
  ciphertexts, detached base ciphertext/capture/manifest and companion pins,
  optional separate identities. Decrypt and replay both in private staging,
  publish only a fresh verified recovery directory. Rebase relocated task
  paths to the final destination and issue a new selection pin. Regression
  deletes original plaintext base/math home/task files and replays recovered
  graph; wrong pins, corruption and destination reuse rejected. Still
  source-free certificates only, no Pi/Phi worker archive recovery, no
  cross-store atomic capture claim, no new archive format.
- Extend existing bounded hypotheses with exact Fibonacci divisibility
  witnesses and prime-list parity counterexample (2); optional reverified
  report import against externally retained report pin, exact replay.
  No general theorem proof, autonomous learning or economic rights.
- Existing Knowledge Explorer adds pinned hypothesis report import, checks
  graph/request/report hashes and evidence-node links, exposes witness and
  navigates supporting nodes. Browser does not repeat CLI proofs.
  New tests pending. No new public writes, live migration or F/H gate closure.


### T1.1/T1.2 — bounded hybrid study and independent annual fixtures (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Offline module and tests reuse existing Pool, actual validator allocation and bounded zero-bonus budget ladder; 15 JS/Go/Python integer vectors and 140 independently generated annual accounting rows (51,100 daily reconciliations), four previous scenarios across five ceilings. Public LP excluded in pilot; fixture gates assumed, not authenticated. No-buy stress unchanged; growth maximum ceiling falls to Phi on six days. New repository/Go CI pending. No new mint/keeper wiring, no economic activation, no formal gate closure. Full adaptive risk controller, adversarial matrix and T2/T3 remain open. Prior adaptive-planning CI 51358743821/51358743819 successful.


### Certification 27 — portable Pi/Phi worker recovery and reviewed finding revisions

Certification 26 2bcae46 passed both workflows (51359543831 and
51359543908). AI keeper boundary correction 3dc1663 also passed both
workflows. Preserve parallel offline zero-bonus Pi/Phi liquidity
settlement and seven-year model on main.

Changes 109–111:
- Extend existing mathematical age sidecar with v2 portable worker
  inventory (v1 source-free format retained). Embed plan, roster,
  assignment, ordered signed contributions and pinned review history.
  Reconstruct work parts from the signed envelopes, then replay
  signatures, complete arithmetic, history and certificate through
  the existing protocol. Bound worker source inventory to 32 MiB,
  sidecar plaintext to 40 MiB; no private keys or arbitrary archived
  paths extracted. Paired recovery rebases worker source references.
  Test actual age recovery after deleting original sources, using
  a 100-digit fixture; full two-million-digit portable recovery not
  measured. No new registered ranges or production authority.
- Append-only finding journal (16 revisions) with retained external
  head, explicit reason, exact report replay from prior pinned
  selections, stable question identity and immutable previous
  evidence. Fibonacci primality can gain stronger prime coverage
  under the same question. Contradictory decisive results or rollback
  fail closed rather than silently rewrite mathematics. Single local
  coordinator; prior input files must remain available.
- Explicit mathematical-cycle review/record/verify CLI. Review may
  propose a larger bounded prime-list task after insufficient coverage;
  no automatic task execution, signing, certificate admission or model
  training. Record requires exact cycle pin and confirmation; replays
  historical revisions. New tasks use existing quorum/admission flow.
  Regression checks inconclusive to established, tampering, stale head,
  no-op and decisive regression. New CI pending.

No live migration, rewards, autonomous learning, production activation
or formal F/H gate closure.


### Certification 28 — prioritized research queue, geometric evidence comparisons, research cycle UI

Certification 27 de3603a: both workflows still queued at inspection
(51393876546 / 51393876488); no acceptance claim yet. Certification
26 remains fully green. Preserve parallel liquidity work.

Changes 112–114:
- Read-only mathematical-queue over up to eight externally pinned
  finding journals. Replay every revision, reject duplicate question,
  deduplicate next task proposals, rank by dependent-question count,
  smaller prime bound then digest. Distinguish resolved, blocked and
  proposal-ready. No background scheduler, execution, signing or
  reward. Explicit local inventory pin; output excludes journal paths.
- mathematical-geometry compares exact rational candidate pyramid
  row-width/row, Flower squared distance ratios (D6 invariants), and
  existing rounded celestial triangle ratios to certified graph
  intervals. Uses existing geometry implementations, does not alter
  address spaces. Squared ratios compared to squared positive bounds.
  Celestial observations are descriptive, source trust and physical
  inference remain unestablished. Inside an interval is not equality
  or a claimed physical connection. Explicit pinned request.
- Existing Research Center imports pinned queue JSON, checks scope,
  task order, counts, nested digests and navigates finding revisions.
  CLI replays actual evidence; browser does not reverify arithmetic
  or signatures. Regression tests for queue, geometry and UI scope.
New CI pending. No new monetary policy, migration, production
activation, automatic learning or F/H gate closure.


### Separate-process signed timeout and error acknowledgement candidate (H2.5/H2.7/F6)
75e35a7 and 2bcae46 all ten CI jobs SUCCESS, including process packet
round trip, monetary migration, supply review and journal recovery
(51352561702/51352561768, 51359543908/51359543831). Preserve current
base de3603a, including the offline hybrid economy and research
recovery work; newer CI queued at review. Extend the existing two-worker
HTTP-only proof controller, not ordinary daemon. Two native/voucher
timeouts (20/10 base units) and two genuine error ack refunds (15/5)
while 70 units remain backed. Early signed receipt absence must fail;
exact deadline proof must admit refund. Error ack bytes from matching
event are checked against committed acknowledgement, forged success
rejected. All settlement commitment absences, duplicate no-ops, escrow,
voucher and native ledger checked via signed historical proofs. Three
success packets, two timeouts, two error acknowledgements; 19 packet
receipts, 14 updates, ten memberships, four nonmemberships, 28 client/
consensus proof observations, 36 accounting points, 216 balance and 216
Monetary proof observations. Not unique independent proofs. Existing
same-process regression preserved; CI pending. No journal integration,
autonomous relay, independent operators, live migration or authorization.


### Certification 29 — bounded task executor, descriptive pattern controls, unified research dashboard

Certification 27 and 28 workflow runs were still queued at inspection
(51393876546/51393876488 and 51394871094/51394871089). No new test
acceptance claimed. Certification 26 remains green. Preserve parallel
signed IBC timeout and error acknowledgment refund tests.

Changes 115–117:
- Explicit mathematical-execute replays the pinned queue and checks
  its detached digest before evaluating a priority prefix of existing
  prime-list tasks. At most four tasks and sum of prime limits 20,000
  per invocation, user supplies smaller limits and confirmation.
  Budget is a bounded work proxy, not wall-clock or memory isolation;
  historical evidence replay uses separate existing bounds.
  Results are unsigned candidates, not certificates. No learning,
  reward or automatic admission; no scheduler or persisted job state.
- mathematical-patterns uses all other valid triangles in the existing
  pinned celestial catalogue as descriptive controls, comparing exact
  rational distances of rounded angle ratios to certified intervals.
  Count closer/tied/farther and rank range, exclude degenerate controls.
  No p-value, independent sample, validated pre-registration, source
  authenticity or physical inference. No discovery claim.
- mathematical-dashboard replays selected graph, three geometry
  requests, celestial control census and unified Genome companion.
  Common graph digest and existing base manifest pin; no atomic
  cross-store capture. Existing Research Center imports the report,
  checks outer/nested digests and evidence scope, navigates six
  component views. Browser does not redo CLI arithmetic or signatures.
  New tests cover budget, ties, actual unified fixture and UI structure.
New CI pending; no live migration, monetary change, new consensus
rules, automatic training or F/H gate closure.


### Portable relay journal export and reconstruction (H2.5/H2.7/F6)
35e3119 already extends the separate-process IBC regression with native
and voucher timeout/error-ack refund candidates; its CI was queued at
review. Retain all latest research and monetary studies (35e3119).
Extend the existing offline journal with bounded canonical JSON export
from a single read transaction after exact external head verification.
Rebuild only a NEW database from the profile and ordered records:
validate field schema, limits, lifecycle, duplicate rejection and
entire digest chain against the separately retained external head,
then replay a staged SQLite database and publish without overwrite.
Preserve unresolved intents and conflicts, never grant retry/broadcast
or proof authentication. Added regression for actual deletion and
reconstruction, wrong pin, tampered/omitted/duplicate rows, noncanonical
archive, no overwrite and concurrent competing intent compare-and-swap.
No external relayer, automatic recovery action or live migration.
Repository CI already discovers test_relay_journal.py; new CI pending.


### Certification 30 — consolidation, persistent execution and full research integration

CI observation before changes: Certification 27 de3603a both workflows
passed (51393876546 / 51393876488). Certification 28 9376f85
repository checks 51394871089 passed; ordinary Go, native networks,
P2P and SDK recovery jobs passed, isolated AI candidate still running
in 51394871094. Certification 29 6f57b55 repository checks 51396239665
passed; native network/P2P/SDK recovery jobs passed, ordinary Go and
isolated AI jobs still running in 51396239499. Latest parallel relay
journal base 5a51f0e repository checks passed, Go CI running.
Do not mark remaining workflows or formal production gates complete.

Changes 118–120:
1. Consolidate actual acceptance evidence above. Preserve the existing
   main branch, parallel portable relay journal and IBC refund tests.
   No further new architecture until this backlog is reviewed.
2. Refactor existing executor to reuse one bounded plan, exact result
   and report implementation. mathematical-execution-journal init /
   inspect / resume persists a detached plan and immutable prefix
   checkpoints with sequence/previous hash. Every saved result and
   source queue is reverified on reopen, stale heads and altered
   arithmetic rejected. Resume requires confirmation and at most
   four new tasks; cumulative selected budget fixed by original plan.
   Inspect can recover the computed head after interrupted output;
   compare with retained head for rollback detection. Final report
   equals one-shot execution. Single local coordinator, no OS resource
   sandbox, no signing, admission, reward or training.
3. Full integration regression uses actual admitted Fibonacci and
   prime certificates, inconclusive question, queue, persistent task
   execution, separate reviewer quorum, explicit certificate admission,
   revised finding and resolved queue, then unified Genome and
   dashboard. Real Python outputs exercised through existing Node
   Research Center validators and canonical digest checks (not a
   browser automation test). No synthetic proof of operator independence.
   New tests pending. No live migration, monetary change or F/H closure.


### Certification 31 — research acceptance and cross-module Mainnet readiness

Certification 29 6f57b55 both workflows passed (51396239499 /
51396239665). Parallel portable IBC journal 5a51f0e both passed
(51396585767 / 51396585972). Certification 30 c01cc2d repository
checks 51401285767 passed including AI Python integration job
158821001333 (persistent execution and research-to-Genome/JS
regression); Go 51401285835 still running at inspection.
No new research architecture. Preserve parallel IBC work.

Changes 121–123:
- Consolidate the actual research acceptance above; distinguish
  green development CI from formal release approval.
- Read-only mainnet_readiness.py reuses the 94 F/H gates in this
  masterplan and existing AI source review (10 separate AI gates).
  Report groups all 16 F/H areas, overlapping tracked path counts,
  tracked module directories (not compiled registration), exact
  checkout revision, tracked cleanliness and masterplan digest.
  Optional externally supplied exact-revision CI observations and
  existing legacy compiled architecture report are explicitly
  unauthenticated/not reexecuted; no inference from green CI,
  source presence or document markers. Mainnet/public testnet,
  migration and formal gate acceptance remain false.
  This is a source/checklist composition, not a fresh binary,
  consensus, independent operator, security or live-state audit.
- Existing Control Center links to the read-only local review and
  dedicated production evidence page. Fixed local GET endpoint
  exposes no user-controlled file paths or upstream RPC; optional
  CLI report imported against an independently retained hash.
  Browser checks inventory, scope and digest; test pipes actual
  Python report into Node validator. No live CI polling, external
  trust authentication or deployment action. New CI pending.
No new gate closure, monetary policy, migration or public activation.


### Bind separate-process CI packet observations to portable journal (H2.5/H2.7/F6)
35e3119 and 5a51f0e all ten CI jobs SUCCESS (51395520195/51395520211,
51396585767/51396585972). Preserve ed6443f research-to-Genome
work; latest Go CI still running at review. Extend actual process packet
regression with 19 raw observation artifacts: packet data/commitment,
matching signed transaction receipt reference, actual historical proof
bytes and signed successor header, receipt and ack or terminal absence,
plus remote ack/timeout proof. Offline relay_ci_import checks exact
externally pinned report bytes, closed fixture scope, route, transition,
packet/ack digests, proof keys/values and receipt anchors, then replays
seven packet lifecycles into a new staged SQLite journal. No independent
verification of the exported signatures, proof bytes, tx inclusion or
canonical chain trust by Python; CI Go capture verified fixture proofs.
Retain report (artifact hashes refer to its exact decoded bytes), archive
and restored status; compare restored status to original. Synthetic
importer tests for archive round trip, wrong pin and mismatched receipt,
proof value and payload. No prepared intent export or live execution;
standalone relay process and prebroadcast crash/restart remain open.
CI pending, no gate closed, no live migration or ordinary daemon change.


### Phase 52D.3 segmented AI recovery candidate

52D.2 already present; subsequent 5a51f0e full CI passed (51396585972 / 51396585767). Preserve c01cc2d. Add offline registry-bound segmented genesis, exact context-bound cached restore and re-export, late-failure rollback and protected filesystem adapter tests. No constant-memory import claim, daemon wiring, production approval or migration; new CI required. F1–F6 and H1–H10 remain binding.


### Durable prebroadcast fixture intent bridge (H2.5/H2.7/F6)
a63141f Repository CI SUCCESS (51403326026); separate process network
step and actual import still running at review (51403326007). Preserve
base 7e8bae4 segmented AI checkpoint/registry recovery.
New tagged fixture journal helper and restricted Python subprocess
adapter. Every valid relay receive, ack or timeout (12 total) arms a
one-shot hook after signing and before BroadcastTxCommit. Journal
records exact signed transaction hash and packet identity under current
external head; a new OS subprocess reads back the identical pending
intent before controller may submit. No raw signed transaction or keys
stored. After verified observation, require exact hash/action match;
seven sends + twelve prepared operations + twelve settlements = 31
journal rows. Failed/replay probes remain separate; no automatic retry.
Export prepared journal with report, restore into fresh DB and compare
all 19 observation rows in order against independent post-test import
(same fixture, not independent network trust). Offline regression for
wrong/missing intent, conflict and archive rebuild. No production
relayer, forced crash across BroadcastTxCommit or tx inclusion verifier;
subprocess exit/reopen is a persistence check, not a network crash
recovery claim. New CI pending. No live migration or authorization.


### Certification 32 — native Genesis candidate, monetary obligations, operator enrollment

Certification 30 c01cc2d both CI workflows passed (51401285767 /
51401285835). Certification 31 ed6443f repository checks 51403019552
passed, Go 51403019487 running at inspection. Preserve parallel exact
relay-intent persistence commit 83a7505 (CI pending at inspection).

Changes 124–126:
- native_genesis_candidate.py checks supplied fresh review Genesis
  (testnet, mainnet-review or isolated local fixture), canonical
  artifact hashes and recomputed existing Merkle provenance, draft
  proof corpus, 1,000 rows/1,000,000 slots with 999,999 used decimals,
  native bank supply/cap, staking/mint/gov denom and initial
  validator public-key addresses/power. Binds exact Genesis and binary
  bytes and declared source revision to detached candidate manifest.
  No binary execution or build provenance authentication, no SDK
  validation replay, full bonded-pool/auth ownership checks or
  allocation approval; not a new production Genesis constructor.
  Actual existing local native CI drill now produces this report
  for its isolated one-validator Genesis and exact binary.
- native_supply_release_review.py binds raw lexical inventory pin
  and manifest, requires every existing review entry to remain open,
  groups outstanding burn/mint obligations and projects integer
  gross/burn/net at start, Genesis frontier and first two halving
  transitions, plus long horizon. Does not authenticate source
  revision or prove runtime reachability/coverage, or project external
  burns. Go CI composes actual inventory and candidate artifacts.
- testnet_operator_review.py offline four-validator roster and
  separately registered Ed25519 review-key signatures, exact
  manifest/roster binding, distinct declared operator/failure-domain
  labels/node IDs, one/two-outage power matrix. No consensus-key
  signing, no human/operator independence or remote service
  attestation, no provisioning, public testnet or mainnet launch.
  Synthetic four-operator and malformed candidate/coverage tests.
New CI pending; no formal gate closure, migration, production
activation or changes to existing testchain.


### Disposable broadcast child interruption and committed receipt recovery (H2.5/H2.7/F6)
Base f0edd84 retained. 83a7505 Repository CI 51405068634 all
four jobs SUCCESS, including intent adapter; Go network CI 51405068792
still running at review. Add tagged test-only sender child using exact
private worker identity/Genesis pin and in-memory presigned bytes only.
First prepared receive: exit 71 before submission, controller explicitly
submits original bytes once (known fixture exit, NOT retry of ambiguous
RPC error). Second prepared ack: exit 72 after successful BroadcastTxCommit
before receipt return; controller recovers by tx hash only and never
resubmits. Enable kv tx indexing solely for disposable process workers.
Bound read-only index polling; verify exact tx bytes, Merkle inclusion
against signed H.DataHash and indexed deterministic result list against
signed successor LastResultsHash, code zero, link and validator signatures.
Both recovered receipts still match durable journal intents and existing
historical packet state proofs; CI binds exit evidence to exact receipts.
No claim of authenticated RPC events, arbitrary noninclusion proof,
mid-flight network crash, controller death, automatic retry or standalone
production relayer. Actual forced exits of test sender children, not
production processes. New CI pending; no live migration or authorization.


### Relay wire correction and interrupted journal writer review
83a7505 Go job 158834224369 failed in the first prepared receive at
native_ibc_fixture_journal_test.go:68 after a successful signed
separate-process handshake. Python emits intent_verified, while Go's
anonymous struct had no snake_case JSON tags. The valid readback
was incorrectly decoded as false before submission. Repository CI
passed but did not exercise this Go/Python boundary. Add explicit
wire tags and require present true intent_verified and explicit false
broadcast_enabled; finish requires present false broadcast_enabled,
production_authorized and evidence_authenticated. Tagged no-network
wire regression executes before the process integration. Add real
offline writer subprocess exit 73 after durable prepare, before pin
return; verify stale pin rejection, exactly one candidate suffix, known
row/hash review, separate reader restart and replacement-intent rejection.
No automatic adoption or retry; synthetic observations only for this
crash test, not a controller or mid-flight network crash. Preserve
b40bb0d broadcast exit and release candidate work. New CI
pending; no live changes or production gate closure.


### Certification 33 — direct Genesis accounts, actual bank authority probes, four-operator review kit

Certification 31 ed6443f passed both workflows (51403019552 /
51403019487). Certification 32 f0edd84 repository checks 51406146692
passed, Go 51406146788 still running at review. Preserve concurrent
relay interruption / receipt recovery b40bb0d.

Changes 127–129:
- Direct-bonded fresh Genesis reconciliation uses actual SDK auth,
  bank and staking codecs/validation, checks declared module accounts
  against native permissions, canonical account addresses, initial
  balance ownership (SDK-created module pool allowed), supply/cap,
  bonded-pool tokens, delegation share totals, positive unique
  consensus powers and optional exact Comet validator inventory.
  No gentxs, vesting, exported, unbonding or rotated state in this
  narrow review. Existing native fixture constructor checks this
  before returning. Dedicated no-start nativegenesisreview inspects
  exact supplied public Genesis in disposable app; local-node CI
  retains actual report. Not all SDK genesis states or ownership
  of private keys certified.
- Reject unexpected burner configuration, preserve explicit SDK
  key-rotation fee pool permission as OPEN runtime obligation.
  Regular native lifecycle test probes actual resolved SDK module
  permissions in discarded cache, denies legacy/reserve mint/burn
  and native IBC mint/burn at restricted port. Deliberate direct
  privileged raw transfer mint demonstrates known remaining bypass
  surface; settlement must detect it, parent supply unchanged.
  No claim of full production call-site mediation; no change to
  ordinary daemon or key-rotation policy.
- Deterministic USTAR offline four-operator review kit includes
  exact public Genesis/binary, candidate, pinned account report,
  signed operator roster and checksummed inventory. Replays
  candidate inspection and review-key signatures; requires
  single-outage quorum. Fixed metadata, reread member bytes, fresh
  output. Synthetic test checks byte identity, changed bytes,
  account conservation and no overwrite. Supplied account report
  provenance not authenticated; no private keys, live configs,
  startable four-operator release or independent builder claim.
New CI pending. No formal F/H gate closure, migration, production
activation or changes to existing testchain.


### Phase 52D.4A actual AI daemon export candidate

52D.3 7e8bae4 full CI passed (51403582380 / 51403582383). Preserve c794866. Fix SDK export chain-ID context and reject zero-height AI export; extend guarded network with actual selected-module CLI export, exact eight-record comparison, same-store restart and one subsequent signed opaque fixture. New CI required. Not a fresh full-genesis import or upgrade, no production authority or migration. F1–F6 and H1–H10 remain binding.


### Supply review includes process relay recovery
c794866 Repository CI 51407765537 SUCCESS; Go job 158843579034
bilateral HTTP, separate-process lifecycle (including both sender
interruptions and prebroadcast intents), journal import/reconstruction
and supply candidate steps SUCCESS. Remaining Go CI in progress at
review. Preserve 8aa8862 height-preserving AI daemon export
and same-store continuation. Extend existing supply_certificate.py
with optional process artifact (required in current CI invocation).
Validate route, distinct process identities, signed-receipt references,
full 36-point escrow/voucher/pending accounting, two interruption
claims bound to exact packet receipts, and reconstruct both observed
and prepared journals from report bytes in a fresh temporary directory.
Bind both journal heads and prepared archive digest into certificate.
Historical three-input certificate remains reproducible. Synthetic
regression rejects bad receipt/hash, retry/relayer flags and accounting
changes. Retain raw process report beside certificate. This checks
supplied fixture consistency only, not independent Comet/ICS23 proof
verification, authenticated CI execution or production operator trust.
No live migration, standalone relayer or release gate closure; CI pending.


### Phase 52D.4B full AI Genesis cold successor candidate

52D.4A repository 51409253363 passed; Go 51409253282 native networks and snapshots passed, ordinary/AI jobs pending. Preserve 7019b5c. Add disposable full SDK export and fresh four-node Genesis startup, all old processes stopped, moved unchanged signing files, start strictly above prior signatures (explicit at most two-height gap), exact nine-record comparison, new anchor head proof and later signed fixture. No cross-genesis signed history proof, full semantic module certification, production migration or gate closure. New CI required. F1–F6 and H1–H10 binding.


### Certification 34 — scoped native mint firewall and deterministic four-operator Genesis rehearsal

Certification 33 6244a00 repository checks passed (51408273312);
Go 51408273298 running at initial review. Certification 32 Go
51406146788 failed separate-process IBC journal wire decoding,
not the native monetary single-process tests. Later relay wire
correction and parallel AI export / IBC recovery work preserved.

Changes 130–132:
- Install scoped SDK mint restriction on native App.BankKeeper
  before manual monetary/IBC assembly. One-use private in-process
  ticket binds exact coin set, chain and height. Only monetary
  scheduled issuance and restricted ICS20 voucher mint supply
  the ticket. Earlier DI-resolved copies and raw SDK BurnCoins
  (no symmetric restriction hook) remain open H2 obligations.
  Regression probes direct raw mint denial, valid voucher mint
  and burn, and detected raw native burn in discarded cache.
  Key-rotation fee-pool behavior remains an open runtime question.
- Public-only nativegenesisbuild constructs a separate review
  chain from four consensus public keys, four account addresses
  and explicit UTC time. Sort identities, distinct delegations,
  fixed synthetic 10 liquid + 1 bonded per operator. Existing
  canonical artifact and account validation reused. No private
  key generation/import by builder or allocation approval.
- Existing isolated tagged four-process CometBFT network test
  now consumes exact builder-produced Genesis for distinct
  review chain, checks byte reproducibility under reversed
  input order, four auth accounts/delegations, supply 44 INPI;
  retains signed checkpoints, independent stores, full restart,
  one/two-validator outage and state sync anchor checks.
  All processes remain disposable, loopback-only on one host.
New CI pending. No formal F/H gate closure, production or
migration authorization, or change to existing live chain.

Certification 33 final Go workflow 51408273298 passed. Added a narrow mint ticket unit regression for missing ticket, wrong amount/height/network, replay, foreign denomination and canonical voucher. Certification 34 remains pending full CI.


### Certification 35 — legacy mint DI and key-rotation fee accounting (133)

Certification 34 fb593b2 repository checks 51412168327 passed;
ordinary Go and the deterministic four-process rehearsal had advanced
past their respective steps; full Go 51412168489 still running at
inspection. No formal acceptance inferred.

The exact SDK mint consumer interface now receives a deny-mint port
through the existing native DI provider composition. SDK v0.55.2
staking MsgRotateConsPubKey charges a fee into KeyRotationFeePoolName
then burns through the staking port. Route this dedicated pool through
existing staking-bank passport/sequence accounting, not an unrestricted
burn path. Discarded-cache regression exercises that bank sequence,
rejects cross-consumer use and unfunded repeat, checks supply and
sequence conservation. Not yet a signed rotation/maturity/evidence
lifecycle test. Other raw DI copies, unchecked setters and raw burn
remain open H2 obligations. No ordinary profile or production change.


### Phase 52D.5A persistent AI authority candidate

52D.4A 8aa8862 full CI passed (51409253363 / 51409253282); 52D.4B repository passed, native networks/snapshots passed, ordinary Go/full cold successor pending at review. Preserve fb593b2. Add independent revision-keyed policy receipts/head and internal atomic scoped dispatch, existing checkpoint-route denial if policy exists, fail-closed complete genesis export. No authenticated delegate message, policy initialization or live migration; policy archive and SDK routing remain blockers. New CI required. F1–F6 and H1–H10 binding.


Certification 35 changes 134–135:
- nativevalidator init/bind/start, four fixed private persistent homes,
  locally generated independent node/consensus keys, exclusive genesis
  and roster binding and exact executable pin, no reset/import/upgrade.
  Same-host loopback-only P2P (27660–27663), no raw RPC or public
  endpoints. Start checks signer identity and existing lock. Each
  node reports historical signed checkpoint verification from the
  existing daemonPoint function in an atomic local observation file.
  A new CI drill uses four actual CLI processes in temporary HOME,
  verifies common checkpoint, duplicate startup rejection and full
  stop/restart with preserved public identities. CI pending.
- Read-only local validator monitor on existing Explorer API and
  Control Center, fixed homes only. Distinguishes missing, stale,
  stopped, syncing and malformed observations. Compares same-height
  checkpoints only; flags conflicting Genesis/roster, duplicate
  identity, divergence, fewer than three fresh observations. Files
  are untrusted local claims; neither remote operators, quorum nor
  signatures independently authenticated by monitor. Unit and route
  tests included. No production authorization or live migration.


### Certification 36 — CI repair, signer recovery floor, portable four-validator proofs

Certification 35 5f23e43 Go CI 51415785512 ordinary build failed
at untagged AI admission_policy.go: undefined badGenesis (helper
defined only with ai_knowledge_tx). Memo fixture checkpointverify
failed for the same compile dependency. Corrected the error path
without weakening fail-closed export rejection in e658c6e.
Certification 34 ordinary Go, native networks, SDK/P2P recovery
passed; final isolated AI job still running at review.

Changes 136–138:
- Re-run the existing persistent four-slot integration after compile
  repair. No completed acceptance claimed before CI.
- Fresh bound validator installs a signer watermark; stopped audit
  compares height/round/step and exact state hash at equal HRS.
  Before start reject regression; after orderly consensus stop
  advance local watermark atomically. No restoration/import/reset,
  no rotation activation, no protection against rollback of both
  local files or copied keys. Retain external audit separately;
  crash may leave floor older than actual signer state. Previous
  unwatermarked fixture homes fail closed, no implicit migration.
- Portable fixed-set four-validator proof reuses existing signed
  adjacent-header and three monetary-membership verifier, exact
  Genesis pin, four equal-power Genesis keys; separate --native-four
  command preserves single-node scope. Node exports proof with its
  observation. New persistent drill verifies actual proof before
  and after restart, rejects foreign pin and deliberately stale
  signer state in disposable test only. No dynamic validator-set
  light client, operator authentication or production authority.

Explorer optional fixed-set verifier requires three explicit startup
arguments (executable path, binary pin, Genesis pin). It compares
the exact same observation against the separate --native-four verifier,
labels each historical proof and count, and never claims live quorum,
individual reporter authenticity or proof of the archive pin. Default
local file comparison remains unchanged. CI drill now also exercises
the actual optional verifier path and requires orderly process exits.
New CI pending; no public node deployment or live action.


### Phase 52D.5B governance archive candidate

52D.5A repository passed; untagged badGenesis reference broke ordinary build/native verifier, fix included. 52D.4B reached cold successor proof but CLI stderr was shadowed by lesson snapshot, fix included. Add bounded complete v2 policy-aware genesis and exact cached recovery, historical policy replay and tamper tests. Prior codecs reject policy state, segmented policy transport and authenticated routes remain open. New CI required; no release closure or migration. F1–F6 and H1–H10 binding.

Certification 34 final Go CI failed only isolated AI cold successor (51412168489, job 158858879713): private lesson snapshot shadowed the subprocess log file handle, causing AttributeError dict.fileno. Rename the log binding and preserve the private snapshot object. Revised CI remains pending. Certification 35 repository checks 51415785373 passed; Go failed at untagged AI helper as recorded above.

Certification 36 repository run 51417525017 caught a Handler/Server reference error in the new validator-monitor route. Corrected to use the server-owned pinned verifier. Final CI pending.


### T1.3–T1.5 — bounded risk windows and adversarial regression candidate (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Previous 3a847f2 CI successful, but new hybrid Python files were not in explicit CI selection; existing ci.yml now includes both suites. Deterministic offline 100-ordinal risk windows, 3-confirmation upward ladder, immediate safe downgrade, stale/replay/gap checks, current route depth check and caller-carried global budget, actual reward/halving/cap-tail helper. Independent JS BigInt 640 repeated round trips reconciled, none individually profitable; subsidy consumption still possible. Regression candidates for public LP, split buys, depeg, price decline, shared budgets. Thresholds illustrative, observations not authenticated, no persistent owner/MEV proof. Dynamic seven-year policy integration, fee parity, native integration and independent acceptance open. New CI pending. No live change or formal gate closure.


### Certification 37 — CI repair, external recovery receipts and private multi-host topology

Certification 36 f4346cd repository checks 51418089151 passed.
Go 51418089366 native memo/regular-msgs, SDK and P2P recovery
jobs passed; ordinary Go failed on an untagged admission-policy
test calling tagged exportLegacyKnowledgeGenesis. Fixed in
d262122 by retaining untagged guard assertion and moving the actual
export regression to a tagged test. Full CI acceptance remains open.

Changes 139–141:
- Consolidate previous CI failures and preserve actual export guard.
- testnet_recovery_checkpoint.py prepares externally signable,
  manifest/roster-bound recovery statements from a stopped signer
  audit and separately pinned checkpointverify --native-four proof.
  Separate review-key signature, detached previous receipt pin,
  monotone height/round/step, identical same-HRS state hash,
  same-height checkpoint conflict rejection. Offline verification
  requires original artifacts and explicit previous pin. Does not
  authenticate the audit as a consensus signature, automatically
  enforce remote floor during node startup, prove current state
  or permit restoring signer keys. External retention is operator work.
- testnet_private_topology.py prepares deterministic private IPv4
  peer inventory for four existing enrolled, equal-power review
  validators. Distinct RFC1918 addresses, three pinned peers per
  node, no public RPC/API, disabled discovery proposal; all four
  separate review-key acknowledgements bind the exact topology.
  Offline proposal only, not configuration applied to a daemon,
  no networking probes, firewall verification or independence claim.
  Synthetic signed receipt/topology regressions added to repository CI.
No production authorization, formal F/H gate closure, migration,
economic policy change or live node action.


### Phase 52D.5C typed AI SDK authority candidate

f4346cd repository passed; native networks/snapshots passed, isolated AI cold successor pending at review. Ordinary Go test build failed on tagged export reference; d262122 correction retained. Add staged signer-annotated policy/scoped messages, provisional deterministic gas, scoped handlers, signed ABCI and explicit tagged policy test selection. New CI required. No independent signer proof query, regular wiring, gate closure or migration. F1–F6 and H1–H10 binding.


### T1.6–T1.8 — adaptive scenarios, fee parity and pinned local journal (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Existing fixed-ceiling fixtures retained. 12 synthetic adaptive seven-year paths (84 annual rows, 30,660 daily reconciliations independently calculated in JS BigInt); optimistic repeated daily snapshot observations, not authenticated intraday data. Middle/growth clean reach at most 1%; missing evidence falls back to normal model. Split-fee candidate preserves full-input 30-bps reference, separates actual input-asset protocol fee, no sell subsidy. Separate bounded SQLite fixture with fixed ordinal/versioned policy/route state, shared budget, expected-head and operation replay checks, atomic journal append, externally pinned genesis/head recovery. No rollover, real signing or SDK wiring. Existing CI wildcard includes new integration tests; previous b900065 runs still queued at inspection. New test execution not confirmed. Split-fee, adaptive scenario and journal remain separate offline studies; integration, verified risk sources, native state and formal acceptance open. All 69 requirements retained. No monetary change, live deployment or gate closure.


### Offline relay proof verification relative to fixed fixture anchors
7019b5c all ten CI jobs SUCCESS (51410577878/51410577802). 5f23e43
ordinary Go and two four-validator jobs failed due to badGenesis being
available only under ai_knowledge_tx; later main already corrects this
with a wrapped ErrInvalidGenesis, new CI queued at review. Preserve
ecfe321 monetary risk and research changes. Add standalone
chain/cmd/relayverify, no node required. Export separate public fixture
validator anchors (one fixed Ed25519 validator per chain, power 1),
externally supplied exact report and anchor SHA256 pins. Recompute
packet commitment and IBC keys, verify signed successor header and
validator set against pinned key, verify actual two-level ICS23 proof
for each expected packet commitment, receipt, ack or absence. Reject
conflicting same-height headers. 19 observations, 22 memberships and
9 nonmemberships expected. CI independently reruns proof cryptography
and checks mutated proof, signature, key and wrong anchor pin; retain
anchor and review. Anchors are generated by same disposable fixture,
NOT independent canonical-chain trust or production validator admission.
Does not prove transaction inclusion or all economic proof points;
existing journal/supply consistency checks remain. No production
relayer, auto-retry, live migration or authorization. New CI pending.


### T1.9–T1.11 — unified profile, reward ordinals and pinned observation evidence (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Exact A/70-20-10 row-based projection with actual upstream validator split, cumulative allocation cap and tail rounding; independent Python arithmetic executed for six horizons to 10,000 years and five small cap cases. Existing pinned SQLite journal V1 preserved; V2 unifies controller, route/ordinal/reserve-bound fixture observation manifest, split fees and monotonically projected block/day/year funding. Current-block hybrid accrual as conservative cap candidate, no additional emission. Regression suite added, prior and new CI not yet confirmed. No actual reward receipt, signature or oracle authenticity, wallet custody or SDK registration; earlier daily seven-year studies separate. All 69 requirements retained. No live migration, monetary change or gate closure.


### Certification 38 — CI repair and mandatory external restart evidence (142–143)

Certification 37 CI was queued at initial review. Repository checks
on d262122 passed. Ordinary Go tests, tagged four-process network,
native single-node restart and independent native network/recovery
jobs passed in 51420567785 before persistent CLI drill failed
(158887781312): builder used chain/artifacts rather than root
artifacts. Corrected in 51198d8. Full CI remains pending.

New local nativevalidator profile requires fresh pre-start protect
enrollment (separate review key and exact manifest/operator roster
pins), externally retained policy digest, explicit one-use first-start,
and on every subsequent start an externally pinned, canonical signed
recovery receipt from Certification 37. While holding run lock,
verify signature and scope, and exact current stopped signer HRS
and state hash, before loading signer. CI drill now produces actual
candidate and enrolled operator receipts using genuine historical
four-validator proofs, rejects wrong pins and stale signer state.
No automatic restore or remote floor discovery; external operator
must retain latest policy and receipt and verify the proof before
signing. A local marker is not rollback-proof and first-start
consumption before consensus may require a new disposable fixture
if boot fails before first checkpoint. Older unprotected review
homes fail closed, no implicit migration. This does not authorize
public operation, independent operators or dynamic signer rotation.


Certification 38 change 144 — private installation preflight:
testnet_private_preflight.py rebuilds signed topology and generates
a deterministic per-validator selected configuration profile. Compare
exact Genesis/binary hashes and supplied TOML settings for disabled
RPC/API/gRPC/metrics/discovery, pinned peers and private P2P bind.
Optional explicitly confirmed TCP checks to exactly three declared
RFC1918 peers, fixed two-second timeout, local source IP; otherwise
no network action. Tests use injected connector, no real hosts.
Not peer authentication, firewall validation, active config verification
or a multi-host-capable nativevalidator daemon. No config writes,
provisioning or production authorization. Full CI pending.


### T1.12 / T2.1–T2.2 — CI evidence, read-only SDK reward review and signed observations (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). b900065 repository CI 51421204661/job 158889990491 verified all 16 hybrid Python tests; newer unified journal CI still pending at inspection. Read-only SDK monetary settlement-derived reward review and fixture-bank tests added; candidate split is not funded vault balance and no native writes/registration. Off-chain Ed25519 observation verifier binds external roster pin, chain/genesis/policy/pool/denom/window/snapshot and evidence. Exact Git blobs independently tested locally with Go 1.23.2: signature regression PASS; signer/price truth, real state proofs and persistent admission still open. Independent local Python reconfirmed six horizons, halving and cap cases; current-block-only 0.45 INPI limit impractical for ordinary start-pool buys, retain strict fixture and evaluate separate bounded funded burst policy. Full CI, actual bank-backed receipt owner, independent evidence admission and testasset settlement remain open. No live changes, economic activation or formal gate closure. All 69 requirements retained.


### Certification 39 — persistent lifecycle stabilization and signed private P2P runtime (145–147)

Certification 37 4914d41 repository checks 51421441199 passed.
Go 51421441065 ordinary job 158890804330 failed only at the
persistent CLI test's already corrected root artifact lookup;
other native memo/regular, SDK recovery and P2P state sync jobs
passed. Isolated AI still running at review. Certification 38
11890ad CI queued. Preserve parallel liquidity evidence changes.
Do not declare full lifecycle acceptance before a green workflow.

- Preserve the last observation if shutdown cancels a status/proof
  query; test now additionally requires all three actual authenticated
  Comet SecretConnection node IDs at each node before/after restart.
- Optional protect-private consumes canonical signed topology and
  four acknowledgments from existing Python topology builder, bound
  to exact Genesis, executable, local node roster, canonical operator
  roster, manifest and distinct review keys. Retain the topology pin
  in the immutable external recovery policy. Startup verifies files
  and assigned private interface before consuming first-start;
  configures exact private listen address and three persistent peers.
  Default loopback mode retained; no public RPC/API, discovery or
  wildcard addresses. No host provisioned or started by this change.
- Enable CometBFT's ABCI address and authenticated NodeID filters on
  both nativevalidator modes, with separate fixed allowlists; observe
  actual authenticated node IDs and remote socket IPs, disconnect
  mismatched pairs on sampling. Separate filter phases do not prove
  atomic ID/IP pairing before admission. No public-network exposure,
  operator independence, OS firewall or source route attestation.
  Private runtime is new and not yet tested on separate machines.
Full CI pending; no F/H gate closure, migration or monetary change.

Certification 39 follow-up:
- Unit tests cover the actual ABCI query filter and four signed topology
  acknowledgments, foreign pins, wrong review key, public addresses and
  signature mutation. Existing preflight now distinguishes private runtime
  availability in source from unverified capability of a supplied binary.
- testnet_peer_evidence.py prepares a challenge-bound four-operator
  report, all twelve directed peer claims, same historical checkpoint,
  separately pinned checkpointverify verification and detached review
  signatures. Signatures attest reported connections, not independent
  proof of live sockets, current freshness or organizational independence.
  Synthetic tests inject a fixture proof verifier; CLI reuses real
  checkpointverify. No external hosts contacted or keys read.


### T2.3–T2.5 — funded burst candidate and isolated SDK recovery fixtures (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Pure bounded accrued-credit budget with sequential funding and actual-period limits, local two Go budget tests passed; exact Python comparison 100/1000 quote trades, candidate 3141/6480 burst. Strict V2 retained. Isolated SDK CacheContext fixture-bank transfer/reopen regression and signed observation cursor persistence/replay regression added; tests await CI. No actual BankKeeper funding, native risk controller, live permissions or state changes. Capacity projection still hypothetical full A, only Hybrid transferred in test. All 69 requirements retained; no formal gate closure. No live migration or additional emission.


### Phase 52D.5D cryptographic policy observation candidate

f4346cd isolated network job in 51418089366 passed full cold successor (source 614, initial 615, 36 comparisons, subsequent admission 703). Native networks/snapshots passed; ordinary test compile correction retained; 52D.5C full CI pending. Add read-only same-root policy head/current/predecessor proof, prefix absence and signed-header CLI, actual committed-root regression. No new write routing, independent trust or latest-tip claim. New CI required. Preserve 2f66633, F1–F6 and H1–H10; no migration.


### Certification 40 — consolidate validator acceptance and isolated private runtime (148–149)

At initial review Certification 37 repository checks passed;
Go 51421441065 retained the already corrected canonical artifact
path failure in persistent CLI step. Certification 38 51424622279 /
51424622378 and 39 51426857189 / 51426857286 queued.
Current concurrent liquidity documentation 939c11f preserved.
No green full lifecycle claim; do not infer acceptance from queue.

Extend the existing native_validator_drill (not a second daemon)
with explicit --private-namespaces Linux CI mode. Fresh random
network namespace names, isolated bridge in its own namespace,
four veth interfaces and distinct RFC1918 addresses, no default
route or host bridge. Run validator binaries as the original
unprivileged user, with temporary HOME and separate signing homes.
Use existing four signed topology acknowledgments and protect-private,
verify rejection outside assigned interface before first-start marker,
all three authenticated peer IDs and socket IPs per node, common
signed checkpoint, external recovery receipts, rollback rejection
and same-state restart. Produce signed peer evidence with actual
checkpointverify and a fresh challenge from a common snapshot.
Retain loopback and private reports in CI. Cleanup only created
namespaces. No real external host, no WAN or firewall certification;
requires Linux CI sudo/iproute2, and actual execution remains pending.
No production authorization, migration or formal gate closure.


Certification 40 change 150 — existing Mainnet readiness review:
map each of the 16 F/H groups to one advisory next acceptance
obligation, preserving all 94 normative IDs exactly once. Prioritize
height/slot and Merkle decisions, monetary constitution and full
native bank-path coverage, epoch decisions, then release Genesis,
native wallet/staking, recovery, independent operators and trust,
upgrades and remaining ecosystem scope. The existing Control Center
shows this guidance for the selected group. Correct root artifacts
inventory path. This is a conservative source-based planning review,
not an independent security audit or closure of any formal gate;
release scope and order are proposed, not owner-approved. No AI or
optional ecosystem feature gains economic rights or launch authority.
Python and JS fail-closed coverage tests added. CI still pending.


### Phase 52D.5E two-peer policy evidence

52D.5D integrated as 995cddf. 52D.5C repository 51422001540 passed; native network/snapshot jobs passed, isolated AI network pending. Ordinary Go failed nativegenesisbuild artifact path; fix explicit chain cwd. Add dual verified policy observation and private head same-state binding, five signed disposable policy states, mixed-root rejection. New CI required. No manual scoped outbox authorization, independent trust, production activation or migration. F1–F6 and H1–H10 binding.


### T2.6–T2.8 — actual SDK bank rehearsal candidate, integer buy core and signed risk ladder (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). b900065 Go CI failed only at old four-slot builder relative Genesis path; normal tests/vet/build and other jobs passed. Current main already corrects builder to ../artifacts/genesis; rerun pending. Actual isolated SDK BankKeeper test candidate uses synthetic assets, grouped reward ordinals, all three A buckets, atomic buy/fee/vault/budget transfers and rollback; authored, not executed. Exact independent Python 100/1000 quote vectors and local standalone Go buy/risk tests passed with seven matching Git blobs. Signed snapshot risk ladder implements all five tiers and current depth checks; not a Merkle/AppHash proof or integrated native authorization. Later CI, signed membership proofs, actual isolated SDK test execution, persistent settlement and independent review remain open. No live changes, economic activation or formal gate closure; 69 requirements retained.


### T2.9–T2.11 — committed fixture memberships, risk-bound settlement and recovery (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Verified repository-checks 51422607555/job 158894768831 passed 20 hybrid Python tests (9.376 s), later V2/native CI outstanding. New synthetic liquidity three-membership verifier and checkpointverify signed-successor command, fixed bank keys and LP fixture record; not actual LP-token ownership or independent trust. Extended existing actual BankKeeper test candidate with signed synthetic risk windows, atomic order ID/receipt, local committed state proofs and separate restored DB replay rejection/second order. New SDK/CLI regressions authored but not executed. Actual independent Python sequential integer comparison passed, remaining 53.747035358171116675 INPI after 1000+100 quote buys from 6300. Post-trade local root proof distinct from actual signed predecessor admission; real quote/LP state, user signing, current oracle and independent trust remain open. No live change, additional mint, monetary activation or formal gate closure. All 69 requirements retained.


### T2.12–T2.14 — verified V2 CI, signed order constraints and proof-bound observation admission (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). fc365bc repository CI 51423997357/job 158899513338 passed 24 hybrid Python tests including unified V2 recovery/halving. Older Go 51422607493 same already-corrected relative Genesis path failure; newer Go pending. Detached order candidate binds independently registered key, identity, nonce, deadline, minOut, maximum tier and explicit fallback; local standalone Go test PASS with seven exact Git blobs. Extended existing SDK fixture atomic signed second-order/nonce and proof-to-risk admission regression, authored but not executed. Exact independent Python sequential vectors reconfirmed. Committed local fixture root is not actual signed successor; real LP/quote/current market truth, SDK account signatures, consensus settlement and later CI remain open. No live change, economic activation or formal gate closure. All 69 requirements retained.


### Phase 52D.5F scoped knowledge outbox candidate

52D.5C isolated AI job 158892705330 passed policy archive, signed private delegation and fresh Genesis recovery (36 comparisons). Ordinary native cwd failure correction retained. 52D.5E CI queued at review. Preserve b1de525. Extend manual two-step scoped review with dual verified policy evidence, same-state binding, explicit operator/revision/lease and message pin, unchanged opening and backup replay. New tests require CI. No automatic signing, live migration, gate closure or independent network certification. F1–F6 and H1–H10 binding.


### T2.15–T2.17 — relay fixture identity correction, signed-anchor admission and committed order review (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). fc365bc Go run 51423997333 failed at relayverify anchor identity after five independent jobs passed. Fixed fixture source identity and destination-derived timeout revision, added two regressions; rerun pending. New read-only signed successor-to-risk admission command binds explicit prior risk and roster pins, three memberships and signed evidence commitment. No actual signed liquidity successor end-to-end execution yet. Extended isolated detached-order SDK test to commit height 3 and reopen, four exact order/signature/receipt/nonce memberships and replay guard; authored, not executed. Not a signed Cosmos transaction through CometBFT. Independent Python packet commitment and sequential buy arithmetic executed. Prior 24 Python tests passed; all 69 requirements retained, no formal gate closure, no live changes or economic activation.

### P1 Creator-Kaltstart / PoC — ergänzendes Paket 8 (23.12.2026)

[CA01–CA22](INPI_CREATOR_ATTRACTIVENESS_V1.md) harmonisieren die bestätigten Creator-Ideen; bestehende F1–F6, H1–H10, ISBP, L01–L20/LV01–LV49 und alle historischen Nachweise bleiben verbindlich. Lokale Referenzen, keine kanonischen IDs. Kein Mainnet-Gate als bestanden markieren.

- [ ] P0 Vertical Slice zuerst: aktuelle CI, native Creator-/Tokenfactory-/Bank-Wiring, signiertes PITRONE-TEST create/mint/transfer, isolierte Test-AMM Swaps/LP und Explorer-/Recovery-Nachweis.
- [ ] P1 Paket 8 Creator-Kaltstart: CA03 Pre-Launch, CA06 Milestone Escrow, CA01 Time-Weighted, CA07/CA18 gedecktes Micro-Matching, CA13 Bounty Board; ergänzend CA14 Lock, CA16 Gas Sponsorship, Genesis 100 und Graduation. Je drei zusammenhängende Verbesserungen, nachvollziehbare Abnahmen.
- [ ] P0 vor jeweiliger Förderaktivierung: getrennte LP-/Kredit-/Vault-Budgets, Portfolio-/Verlustlimits, 180/365-Locks, 90-Tage-Review, atomarer Risk Hook, AI Shadow Mode und Emergency Exit nach Eigentumsrechten.
- [ ] P2 optional Creator Credit CA02: Kredit frühestens nach 365 Tagen aktiver authentifizierter Projektregistrierung, separat finanziertes und genehmigtes Kreditbudget, Default OFF. Der Projektinhaber präzisiert: 7 der 13 Prozentpunkte des Blockrewards, nicht 7% von 13. Bei vollständiger Creator-Allokation und 100 INPI Reward: 6 INPI Creator, 6 INPI Tilgung, 1 INPI Liquiditätsbeitrag; bei mehreren Creatorn nur anteilig aus dem individuell gebuchten Reward C des Kreditnehmers: R=min(Restschuld,floor(6*C/13)), L=min(floor(C/13),floor(R/6)), CreatorNet=C-R-L. Andere Creator unverändert. Abzug endet bei Volltilgung, keine neue Emission, keine ungefinanzierte Vorauszahlung, keine fremden LP-/Contributor-/Validator-Bestände. L zunächst separat gedeckt verbuchen, nur mit passender Gegenreserve genehmigt in LP einsetzen; R zurück an Kredit-Principal-Bucket. 1:6 Kostenanteil entspricht bei voller Rate rund 16,67% des Principal über die Gesamtlaufzeit, kein APR; separate Rechts-/Budget-/Governance-/Sicherheitsfreigabe. Abnahme 364/365/366 Tage, individuelle Reward-Zuteilung, Null-/Teilreward, Halving, letzte Tilgung, Rundung, Replay/Recovery, fehlende Deckung, konservatives Kreditlimit und vollständige Bank-/Debt-Konservation.
- [ ] P2/P3 weitere optionale CA-Studien erst nach Foundation und realen Produktnachweisen; keine automatische Kredit-, Collateral- oder Community-Allokation. Unabhängige Betreiber, Audit, Recht, Betriebsbudget und echte Testnutzer bleiben reale Gates.

Keine neue produktive Implementierung, keine Live-Migration oder wirtschaftliche Aktivierung.


### T2.18–T2.20 — isolated signed SDK consensus rehearsal and executable admission gate (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Existing fc365bc 24 Python tests confirmed; later full CI including relay corrections still queued. New tagged disposable ordinary SDK/Comet liquidity consensus test candidate uses synthetic assets/grouped rewards and synthetic historical risk warmup, real SDK wallet-signed fixed escrow payment with private test-only post handler and existing authorized bank settlement, signed H/H+1 proof and inclusion checks, rejected fresh-SDK-sequence detached replay and restored receipt/nonce. Explicit new Go CI gate exports evidence for checkpointverify liquidity-admission and single-tx; authored, not executed locally or accepted yet. Exact independent Python arithmetic executed. Actual native uinpi-only Genesis, native mint permissions and public Msg registry unchanged. Real reward backing, LP state, independently anchored risk/market data, full CI and production acceptance open; all 69 requirements retained, no formal gate closure or live/economic activation.

**T2.18 CI configuration correction:** new workflow initially failed before launching jobs (run 51442071070, no jobs). A literal Go test regex ending in dollar-sign/apostrophe was accidentally interpreted as a replacement-string suffix while inserting the YAML, duplicating old content. Repaired in 77a2bcd by rebuilding from the exact previous 553-line workflow and inserting the intended 37 lines without replacement interpolation. Read-back proves removing the new step restores the original workflow byte-for-byte; all previous gates preserved. Corrected go-ci run 51442237800 and repository-checks 51442237827 queued at inspection. No SDK execution result yet.


### Phase 52D.5G scoped network admission candidate

52D.5E/F CI queued at review. Add separate synthetic scoped backup/replica, revision 5 one-window grant, two-step review, signed rejection and acceptance, four membership proofs, original opening recovery. Preserve 919db0a. New CI required. No gate closure, independent operator claim or migration. F1–F6 and H1–H10 binding.


### T2.21–T2.23 — budget compilation repair, funded delta review and LP/policy identity (23.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). 939c11f repository CI 51427202452/job 158910513705 passed 24 hybrid Python tests. Go 51427202529 failed on missing LiquidityBudgetState field in period test; corrected named fields in 0a668ac. Ordinary app/keeper/checkpointverify packages passed at that older revision, not the later liquidity consensus fixture. Added pure funding bank-delta/cap reconciliation, LP supply/custody comparison and canonical versioned policy manifest, not native wiring or actual ownership/lock. Five standalone local Go tests passed with six exact Git blobs plus reproduced helper definitions. Later full CI and actual consensus gate remain pending, no authenticated actual reward transfer or LP proof yet. All 69 requirements retained, no formal gate closure, no live migration, monetary change or economic activation.

### P0 Repository-Integrität / State-Owner-Readback (23.12.2026)

Ausgangsrevision `03b2b504aa593f76c96a29525027f1cd76a6ea3b`. Vollständiger Git-Tree: 252 Markdown-Dateien, 251 Indexeinträge, einzig fehlend INPI_CREATOR_ATTRACTIVENESS_V1.md. Index korrigiert, vorhandenes documentation_audit.py erweitert: L01–L20, LV01–LV49, CA01–CA22 und CA-Matrix jeweils auf Lücken, Duplikate und unbekannte IDs; Markdown-Beispiele in Fences zählen nicht. Positive und negative Regressionstests im vorhandenen Testpfad. GitHub-Tree-/Quellenabgleich der vier ID-Listen ausgeführt; Python-/Go-CI für diese Revision noch nicht nachgewiesen. Go 51444609368 und Repository 51444609543 am Ausgangsstand queued; keine Clean-Build-Abnahme.

App-Readback: app.go und app_config.go binden SDK Bank, Mint, Distribution, Pyramid und x/chain ein; Creator und TokenFactory sind dort nicht als App-Module registriert. Native Mint-Restriction ist im nativen App-Pfad sichtbar, keine vollständige Prüfung aller Supply-Aufrufpfade. Siehe ergänzten [Modulplan](MODULE_ARCHITECTURE.md). DEC-002/007/008 bleibt trotz Offline-Vektoren offen. Kein neuer Keeper, keine Konsensänderung, keine Live-Migration oder wirtschaftliche Aktivierung. Nächstes P0: CI-Ergebnisse prüfen; bestehende Profile und tatsächliche Supply-/State-Owner-Pfade abgleichen; DEC-002 normativ abnehmen lassen und erst dann integrieren.

### P0 State Harmony — compiled boundary and supply authority guard (23.12.2026)

Base `95f93a71e6796b572829647ade03e2b50882ff21`. Existing architecture inspection extended without changing v1 JSON or consensus startup; new pure Go contract in app checks core module/Genesis/store/versions, candidate isolation, ordinary/native monetary separation, exact mint/burn account sets and duplicate permission entries. Native scoped burn and IBC voucher ports unchanged. Local standalone Go 1.23.2 explicit-file test passed (two positive fixtures and 17 negative subtests); no SDK dependencies or actual app execution in that local test. Full Go toolchain requested by go.mod is 1.26.11; local network cannot clone GitHub. Existing TestCompiledArchitectureProfile and TestRegularNativeReleaseProfileIsolated exercise the inspection path in CI. Previous Go 51446109646 and repository 51446109712 queued at review. Source comparison recorded in MODULE_ARCHITECTURE.md; complete store census, SDK/IBC dynamic supply call coverage, native module Genesis export/import and DEC-002 remain open. No F/H acceptance, new financial authority, live migration or activation.


### P0 Block, Slot & Reward Harmony — bounded window and ISBP separation

Base e50e31ccee1ac73f61850512050c277de3088c74. Previous Go 51447795094 and repository 51447795175 queued at review. Reused the existing DEC-002/007/008 Go/Python candidate and existing ISBP builder; added bounded window projection with per-height/cumulative gross conservation, both start profiles, Genesis and halving boundaries, partial/full cap, int64 edge and split/replay checks. New negative cases and synthetic ISBP grouping regression authored in existing test suites. Independent JavaScript BigInt cross-check executed: 17 existing point vectors and 9 new window expectations matched. No Go/Python repository test result yet; no live state or authority introduced. Existing historical block_slot_replay finite-reference behavior remains unchanged. Normative start/claim/upgrade contract and independently reproduced SDK settlement remain open; no F/H gate closure or economic activation.

### P0 Genesis, Merkle & Trust — canonical input and pinned observation review

Base 350f0c2a74fc2831b9b3d100a3ba0a5fcd8e1066. Previous Go 51449511565 and repository 51449511456 queued. Reused the existing Genesis reference, compact integrity verifier and historical state comparison; added bounded duplicate-free manifest parsing and exact JSON integer checks, strict compact proof structure, optional external artifact set pin and external evidence/RPC Genesis pins for offline state comparisons. Added positive/negative regression tests to existing suites. Full repository CI and independent production AppHash replay remain pending; no new state owner, root change, Merkle freeze or F1/F4/F5 acceptance. No migration or economic activation.

P4 follow-up: repository-checks explicitly executes scripts.test_genesis_merkle and test_state_compare.py beside the existing Genesis/restart tests. Local focused Python harness (copied changed function bodies, minimal independent SHA-256 reference helpers and synthetic historical bundle validation): 12 manifest cases, 15 compact proof cases, 6 pinned historical comparison cases using 100 synthetic headers, and 14 independent corpus hash/root checks all passed. This is not a full checkout test or an independent node execution; complete CI still pending. No new gate closure.

### P5 Monetary & Liquidity Core — shared split and credit arithmetic (24.12.2026)

Base 45ba5b37170594050f3e5a9b6f238fb2b14cb57b; Go 51451537402 and repository 51451537169 queued. Reviewed existing VerifyBlockSettlement (gross/burn/net invariant, not universal mint/burn coverage), reused existing liquidity backing allocation via shared pure helper; added separate 10 ppm gross seed review within existing Hybrid (default OFF interpretation, not activated). Added CA02 365-day eligibility and 6/13+1/13 repayment arithmetic in existing creator policy. Independent JS BigInt invariant checks 56 vault scenarios and 36 credit scenarios passed; Go regression cases authored, full CI pending. No new module/store, no modification of native reward path or manifest, no economic activation. Actual receipt and bank atomicity, LP quote/custody, loan state and legal approval remain open; no F/H/L/LV/CA closure.


### P6 Recovery, Upgrade & Economic Persistence (24.12.2026)

Base 02b97a723651fe45f2e86cc0f5f83ddcc98ea12f; prior Go 51452965640 and repository 51452965787 queued. Reviewed existing V1-to-V2 monetary store migration and native fresh-genesis guard (full monetary import still unsupported). Added exact original capacity/ordinal/actual-balance restoration review to existing offchain liquidity backing. Replaced the previous Hybrid-only SDK fixture (which deducted entire allocation capacity but transferred only Hybrid) with all three 70/20/10 credits and bank delta reconciliation, rollback, replay, reopen and existing monetary V1-to-V2 migration tests. Added pure CA02 recovery review for a separately pinned loan identity, principal conservation, lifetime contribution ceiling and monotonic personal reward ordinal. No new store/module or production transfer; credit is a hypothetical typed snapshot, not actual persistence. New Go tests authored, execution pending. The 10-ppm seed remains default OFF and within existing Hybrid, not a second credit. No F/H/L/LV/CA closure, no live migration.

P6 follow-up — actual local test evidence: Go 1.23.2 linux/amd64, GO111MODULE=off GOMAXPROCS=2 go test -count=1 -v policy.go policy_test.go, 10/10 top-level tests PASS. Copied exact Git blobs from 8d5e4a0, verified git hash-object outputs 66be76ff1b25760c71ae73c456bfdc4882517004 (policy.go) and 11d3dcdbd228b0cac74d676ee62ef751efff6aba (policy_test.go). Includes existing 7 creator tests plus credit eligibility, personal reward conservation and recovery/replay. This is stdlib-only execution, not the pinned SDK toolchain or actual persisted credit. Full vault/SDK tests and CI remain pending. No production acceptance.

### P7 Citizen / Passport / Creator Registry (24.12.2026)
Base e745785208abe55d1a292b546da4c1ac8ddac342; prior Go 51454622321 and repository 51454622427 queued. Three focused changes: reverse escrow binding rechecked on eligibility, passport lock shortening invalidates reviewed benefits, read-only active token charter bridge from existing creator registry plus current funded citizen eligibility. Controller rotation conservatively blocks token authorization until a separate reviewed admin-transfer protocol. Added regression cases to existing SDK and policy suites; no executed SDK result yet, CI pending. No new store/module, no mint authority, no F/H/CA closure, no production activation.

P7 follow-up: the existing actual SDK BankKeeper test now authors an isolated, unpublished cache scenario from a funded claim through 30-day charter opening, active PITRONE test charter and funded read-only authority review, including wrong owner, insufficient bank backing, no store mutation and loss of eligibility after refund. The underlying deposit is from signed SDK transactions; the charter opening is a fixture call, not a signed Msg. No token mint or live state. Execution pending in full SDK CI.

### P8 Native TokenFactory (24.12.2026)

Base 1c709af86a934799b166909a723ce97798d756dc; prior Go 51455856781/repository 51455857081 queued. Added nonregistered keeper candidate using existing tokenfactory policy as sole arithmetic and creator funded-authority port. State/receipt canonical encoding and unique denom reservation, atomic mint/send and holder burn with explicit supply/module/holder deltas, no remint after burn, close, replay and restart regression authored. Fixture uses real SDK cache/store with simulated bank and authority; full execution pending. No new production module permissions, no Msg/proto/fee/IBC/Genesis activation or economic changes. Native INPI separate. H10 and other gates remain open.

P8 follow-up: existing CitizenBankClaim SDK fixture mounts the unregistered factory key and exercises zero-supply registration with the actual SDK BankKeeper and funded creator authority, within an unpublished cache. Authenticated deposit precedes fixture charter creation; no signed factory Msg. Duplicate registration/operation, unchanged creator store, parent-cache isolation and rejected mint after escrow refund are authored. SDK v0.55.2 bank port method signatures checked against upstream source. No mint module permission installed; successful mint/burn remain simulated-bank fixture only. CI execution pending.

### P9 AMM / Liquidity (24.12.2026)

Base f8ed963a6f4750cea3c1f8e7e8b5ae3e9b934964; prior Go 51457952935 and repository 51457952913 queued. Existing Python fee/LP model reviewed, existing Go quote and snapshot/budget reused. Added normal buy/sell, proportional LP add/withdraw/actual snapshot reconciliation and optional funded micro-seed using same hybrid Spend and original capacity. Corrected full protocol custody review to reject public LP as its existing test requires. Authored Go regression groups for 30/5 fee symmetry, LP proportionality/ownership/minima, seed no double allocation/approval/quote/replay. No actual execution or new state owner. P8 SDK tests still pending; actual factory/AMM bank integration, authenticated quote and independent gates open. No production activation.

P9 follow-up: VerifySeedDepositDelta now also compares exact funded hybrid debit, actual quote source debit, pool reserve credits, unchanged base and quote supply, unchanged other vault/validator balances, and aggregate account balances against both asset supplies. Host still binds distinct accounts, independently authenticates quote/reward provenance and recomputes the plan, enforces locks, and commits globally shared state atomically. Authored negative cases cover missing/incorrect quote debit, quote-supply mutation and native-supply/validator mutation. Separate actual local Python integer arithmetic check: 3024 scenarios PASS (2000 buy/sell product and rational-output comparisons, 1000 proportional LP mint/withdraw, 24 seed/cap cases). This was independent arithmetic, not execution of Go source or SDK integration; full CI pending.

### P10 Risk / Protection (24.12.2026)
Base f1455605f24e711ecfca14832fee5d839b7101e0; Go 51459883101/repository 51459882853 still queued. Three focused changes: uint256 observation and restored risk-state guards; route-bound review-only circuit with three healthy complete windows and independent resume; public exit bank-delta and 180/365-day term-release reviews. Authored regressions. Existing policy and economic rules retained, no production wiring or new state owner. P9 arithmetic evidence re-executed in this turn via independent Python (2000 swap, 1000 proportional LP, 24 seed cases = 3024 PASS), not Go/SDK execution. Prior P9 note was premature before this actual execution; this entry records the verified rerun. Full SDK CI and policy/lock authorization remain open; H/L/LV gates not closed.

P10 follow-up: the opt-in ReviewProtectedAuthorizedLiquidityBuy wrapper binds the independently selected governance circuit to the same route as the signed trader order, retains the original signature/nonce/max rate, delegates to existing settlement, and only allows zero-subsidy fallback when the order permits it. Tightened restored circuit healthy-window lower bound and required post-trip risk evidence at least as recent as the last recovery window. Regression cases cover parity, paused fallback, strict refusal without nonce change, missing enforced-lock evidence and foreign circuit. Older fixture callers remain explicitly outside this stronger wrapper pending atomic host wiring. No production activation; CI pending.

### P11 Creator Economy / AI (24.12.2026)
Base 1bbd3bc1fc340c1e309a5b541f8d135d6f4c5f3e; prior Go 51461671464 and repository 51461671381 queued. Added bounded shared credit principal and personal reward-bank delta review, six-stage reserved award and maintenance review, and known-no-lock versus unknown-expiry monitor correction. Existing credit recovery, eligibility, arithmetic and AI/Guardian authority boundaries reused; no new keeper, automatic sanctions, live credit or financial activation. Authored tests pending; full CI, draw/award bank integration, authenticated receipt/reviewer/lock and legal/economic acceptance open. All CA/L/LV/F/H IDs retained.

P11 follow-up: VerifyCreditDrawDelta checks exactly one newly initialized loan, unchanged existing loan records, actual principal debit and borrower credit, unchanged native supply and aggregate account bounds. ReviewMilestoneReserve checks unique award IDs, committed caps and lifetime paid against a single pinned nonrevolving envelope and actual remaining bank cash; no paid grant restores capacity. Both require independently authenticated/replayed records and same-context bank observations, no execution authority. Independently executed local Python on this turn: 1,000 personal reward split cases, 1,000 portfolio sequences (20 operations each), 1,000 milestone rounding cases, all PASS; additionally 2,000 AMM buy/sell, 1,000 proportional LP and 24 seed cases PASS. Total 6,024 scenario checks. This is actual independent integer arithmetic execution, not execution of repository Go code or SDK integration. No production acceptance; CI pending.

### P12 Testnet / Explorer / release evidence (24.12.2026)
Base 9c8db5f973ca314117a12ff8b5a75c43c6ddf1fa. Actual repository-checks run 51463366007 job 159034056364: 24 hybrid, 6 base AMM, 5 growth, 8 treasury, 7 recovery/topology and 4 review-kit/candidate tests passed. Production preflight 5/6 failed because corrupt manifest error omitted manifest.json; strict rejection was intact. Catch GenesisValidationError at file boundary without relaxing parser; authored duplicate/NaN/UTF8/size regression. Go 51463365857 queued. New read-only local transaction observation endpoint validates canonical transaction ID, bounded bytes and SHA256, height/index/code, stable local node; explicitly distinguishes reported execution from inclusion/finality proof. Wallet adds uint256 bound. No raw TX bytes or broadcast. Existing testnet readiness report adds revision-bound detached CI blocker labels and explicit unsigned wallet/faucet/vertical-slice/recovery gates. No live faucet, signing UI, public gateway or independent validator start, no production or migration authority. All formal acceptance gates remain open; authored tests pending CI. Previous P9–P11 independent arithmetic claims are not substitutes for actual repository test logs; this entry uses verified CI results only.

P12 follow-up: existing local Explorer adds Transaction lookup UI with strict response validation, no raw bytes, no proof or signing claims, stale response suppression and fixed GET route. Added explicit static allowlist, authored HTTP success/failure/invalid hash/query/POST tests and JS validation tests wired into repository-checks. Actual local focused Python result: 5/5 PASS, standalone stdlib synthetic reader fixtures only; git hash-object verified byte-identical with b5cc9e8 blobs wallet_observation.py 3e0271957d384eb2501e40ca23063afb93653ba1, transaction_observation.py 9043ce1136bb01d9e5af981acacf8986ea1ca8ea, test_transaction_observation.py a4b55c5b4f7d930c76a05c84e96243ad39fd2e96. No full HTTP, RPC, SDK, signing, independent validator or live release execution in this turn. Consolidation next: CI repair/abnahme before extending any production module. All 94 formal gates still unverified in readiness reporting. No deployment/migration.

### K1 — consolidation and regression review (24.12.2026)
Base f60abf0ffe1f4d2d8b9bf86535b1d4e1ba291ba8. Verified GitHub repository-checks 51465459649 completed success (all four jobs); previous 51464967232 also completed success including strict preflight regression. Go 51465459754 all six jobs queued; no Go SDK success claimed. Static review found missing fmt import in chain/app/citizen_bank_test.go from P8; restored import, no behavior change. TokenFactory historical receipt read now reuses current record validation, rejects malformed actor/amount/action and invalid supply deltas/cap; newly written receipt checked before cache publication. Historical receipt need not equal current supply; semantic validation is not cryptographic inclusion or complete historical journal proof. Added isolated SDK regression for closing mint before gross cap, burn after close, historical receipt and corrupt receipt rejection; not executed here. No new module, permissions or production routes.
Actual local standalone reruns with Go 1.23.2 / Python / Node: architecture boundary test including 17 negative subtests PASS (blobs b4e2ea9ddd44487ec07943def659baf4bd942be9, 282876ee50429583399bf4f7257aca8843e042e2); creator policy 10/10 PASS (66be76ff1b25760c71ae73c456bfdc4882517004, 11d3dcdbd228b0cac74d676ee62ef751efff6aba); wallet/tx 5/5 PASS and JS observation 15/15 PASS (same exact P12 blobs). These are actual byte-checked standalone source tests, not full SDK compilation or production certification. All 94 formal gates still open for independent acceptance. Prioritize compilation and verified CI before K2; no migration or activation.

K1 follow-up — actual Creator Go compilation (24.12.2026): reconstructed five source/test files byte-for-byte, checked Git blob hashes (funding.go 3f607231ccda5f79c150e51c081a5b79f0b8a949; funding_test.go 176ac236a488626481a0998276af2a79a87a9f5c; risk.go 24cecfe8baafae5360703eb4dd9281c40fb12689; policy.go 66be76ff1b25760c71ae73c456bfdc4882517004; policy_test.go 11d3dcdbd228b0cac74d676ee62ef751efff6aba). Actual Go 1.23.2 standalone test initially FAILED to compile at funding.go:139, ReviewMaintenance missing nil error in five successful returns. Corrected only the return arity, local corrected blob c93363f1e4b836c8cf9c099b578113b891972aed. Actual `GO111MODULE=off GOMAXPROCS=2 go test -count=1 -v *.go` then passed all 13 test functions, including shared credit principal, milestones/maintenance, credit draw and reserve deltas. `GO111MODULE=off GOMAXPROCS=2 go vet *.go` also exited successfully. No economic change. This is a standalone stdlib subset, not full Go 1.26.11/SDK compilation; no new authority or production approval. K1 remains open pending actual full CI.

### K1 follow-up — actual AMM, liquidity and risk source tests (24.12.2026)
Base 6efbeddd64df85bfba69067da6e60b6351e29dcf. Repository-checks 51466875723 completed success; 51467317328 in progress at initial observation; Go 51467317308 queued. Local Go 1.23.2 standalone source reconstruction (temporary module, no SDK or external dependencies): exact Git blobs verified for the 20 monetary source/test files and 3 geometry dependencies used. Initial expanded 12-test run reproduced TestLiquidityLPCoverage failure: P9 had incorrectly changed the return convention for a consistent public LP snapshot. Restore false,nil for valid but not fully locked LP; malformed/mismatched state still returns error, all protected callers check both error and eligibility. This corrects the earlier P9 claim that the test required an error for public LP. Added explicit protected-order public-LP normal fallback/strict refusal and funded seed refusal tests. No policy or monetary change.
Actual final local run: `GOTOOLCHAIN=local GOMAXPROCS=2 go test -count=1 -v .` 18/18 test functions PASS, including funding recovery, exact cap tail, budget periods, ordinary and hybrid swaps, Ed25519 observation/order signatures, cursor replay, proportional LP, funded seed, circuit latch, public exit/term lock and malformed risk recovery. `go vet ./...` and `go test -race -count=1 .` PASS in the same standalone module. Corrected local tested blobs: liquidity_backing.go 5a361c654553bc7a17f7bf406294fec1130e92fd; liquidity_order_test.go 4a8d7bff00b9022c6b9e4dad672accc8ddf0fcdf; liquidity_pool_review_test.go 1d8f436fa11ef0a9115d7d6970784ff802d12f19. No full Go 1.26.11/SDK run or live financial operation. Inspection of 13 named adjacent liquidity SDK/proof Go files found no direct ReviewLiquidityLPCoverage invocation; not an exhaustive whole-repo call graph. K1 remains open pending full Go CI; no formal gate closure, migration or activation.

K1 follow-up — actual full-SDK CI observation: Go run 51467317308 job 159047404620 on 6efbedd failed Run Go tests in TestNativeLiquidityRealBankReview at native_liquidity_review_test.go:128 (SDK Coins.safeAdd panic "Wrong argument: coins must be sorted") and TestLiquidityLPCoverage (already reproduced and fixed locally in 3fee316). Actual v0.55.2 types/coin.go confirms NewCoins sanitizes/sorts and validates; safeAdd requires both coin lists sorted. Wrap the fixture's two additional coins in sdk.NewCoins before owner.Coins.Add. No economic change, no changed amounts or production code. Tagged native liquidity consensus fixture already uses sdk.NewCoins. SDK test fix awaits CI; no claim it now passes. Same CI log reports x/creator/policy, x/creator/store, x/tokenfactory/keeper and x/monetary/keeper packages passed. At observation native SDK snapshot recovery, P2P state sync and native network memo-fixture jobs completed success; regular-msgs and isolated AI jobs in progress. Repository-checks 51467317328 completed success. The full workflow is not green and later Go test/vet/build steps remain unverified. No formal acceptance or activation.

### K1.3 — tagged consensus syntax regression (24.12.2026)
Base f45d30f9ca0aa671c194383f79f2bf5fa4b49f66. Repository-checks 51469968212 completed success. Go job 159056350923 in run 51469968100: regular `go test -mod=readonly -count=1 -timeout 30m ./...` succeeded (including app and offchain/monetary), confirming prior coin sorting and public LP fixes under the actual SDK/toolchain. Next tagged liquidity consensus step failed at app/native_liquidity_consensus_test.go:100, "expected declaration, found '('". Go inserts a semicolon after a terminal ')' on the declaration line. Move opening result-list parenthesis onto the signature line, without changing types or test assertions. New read-only early Go syntax gate parses every tracked Go file under chain (472 in base tree), including files excluded by build tags, using git ls-files and gofmt -e; no formatting rewrite or format-conformance requirement. Local Go 1.23.2 synthetic git fixture actually tested both branches: old newline defect rejected, corrected multiline declaration accepted, shell pipeline exit status verified. This is not a full repository parse or SDK rerun. Actual tagged test and later Go vet/build/cross-check stages remain pending. No changed economic rules, production module, live migration or authorization. K1 remains open pending full CI.

### K1.4 — actual signed consensus test reaches hash linkage (24.12.2026)
Base e177cbc277c617ef07fe8ca6efdc1bcfcd693d0d. Go run 51471068491 job 159060078855: all tracked Go sources parse successfully, dependency verification and ordinary Go test suite completed success. Tagged TestNativeLiquidityConsensusReview compiled and ran; signed SDK transaction CheckTx and execution codes were zero, verified both signed headers and their adjacent BlockID, then failed at line 252 because require.Equal compared CometBFT HexBytes with []byte. The logged 32 bytes are identical. Upstream CometBFT v0.40.1 types/block.go confirms Commit.Hash returns HexBytes; validator set, Txs and ABCIResults Hash return []byte. Use one test-only helper with []byte parameters and explicit 32-byte length/equality for validator-set, previous-commit, transaction-data and execution-results commitments. No bypass or altered hash; remaining proof, nonce, replay and restart assertions preserved. Actual local Go 1.23.2 standalone reproduction with the exact logged hash: named slice versus []byte reflect mismatch reproduced; normalized bytes equal; one-bit altered, truncated and empty hash checks rejected. This is a focused stdlib reproduction, not execution of the full CometBFT helper or tagged integration.
Move unchanged go vet and go build steps directly after ordinary Go tests (before the tagged consensus test) so basic build/vet results are available even if a later integration test fails. No steps removed or made optional. All later tagged/proof/IBC stages remain mandatory and unverified for this commit. No production authorization, economic change, live migration or formal gate closure. K1 remains open until full CI acceptance.

### K1.5 — signed liquidity consensus evidence checkpoint (24.12.2026)

Verified reference revision `e190036ed9742bd3dcebcb29f32e278330121ff5`, Go run [51471764928](https://github.com/Xpective/inpinity-pyramid/actions/runs/51471764928), job 159062429478; repository-checks [51471765046](https://github.com/Xpective/inpinity-pyramid/actions/runs/51471765046) completed success, all four jobs. GitHub step summaries confirm success for full tracked Go syntax gate, module verification, ordinary Go tests, go vet, go build, isolated signed SDK liquidity consensus review (including its offline checkpointverify assertions), artifact retention, draft proof Python/Go cross-check, Horizons cross-check, knowledge history cross-check, canonical range SDK store cross-check, regular CometBFT signed blocks/restart and four validator processes/full restart. These are revision-specific CI results, not a live production deployment or independent operator attestation.

The signed liquidity workflow executes a disposable SDK/Comet node with synthetic assets, verifies successful signed transaction, adjacent headers, exact bank/LP membership relative to a retained anchor, detached-order replay rejection and restored receipt/nonce. Its Python post-step independently invokes checkpointverify for liquidity admission and single-transaction inclusion/result code, rejects altered successor/roster/prior-risk pins and checks production_authorized=false. The whole step succeeded. Market truth, actual production LP token ownership and independent trust anchor authentication remain outside this fixture.

Retained artifact metadata (observed via GitHub run artifact inventory, not independently downloaded/rehashed):
- native-liquidity-consensus-review, artifact 17720239203, 7807 bytes, SHA-256 archive digest `2825e9d46ad42195182ea9b5f7535081f156be01d1ba93da7e8841e7304cb486`.
- native-range-history-review, artifact 17722085289, 12407 bytes, SHA-256 archive digest `22cb9eb8ca8ca17d3ced14077b58e168a39a7f40d4ab03948811541be77ed4a9`.
Neither reported expired at inspection. Artifact availability is finite; archive digest is not the digest of each contained evidence file.

At final pre-commit observation the six Go jobs were: native SDK snapshot recovery SUCCESS, native P2P state sync SUCCESS, memo-fixture network SUCCESS, regular-msgs network IN_PROGRESS, AI/protobuf IN_PROGRESS, main Go build/test/vet job IN_PROGRESS (bilateral native CometBFT clients). No full Go workflow success or formal production acceptance asserted. K1 remains OPEN; all F/H formal gates retain existing status. This checkpoint is documentation only, does not alter the already tested executable or workflow, and does not transfer CI approval to a new source revision.


### K2 preparation — execution order after K1 passes

Use the existing supplypaths inventory, coverage registry, native_supply_release_review.py and monetary keeper as the baseline, not a second ledger or scanner. No implementation or gate acceptance yet.

| Order | Existing path / obligation | Required evidence before acceptance |
|---|---|---|
| K2.1 | chain/cmd/supplypaths/main.go, coverage.go; source scope | Retain source/module/environment inventory and registry digests from the exact selected release revision. Resolve every open site, including unclassified references, with reachable caller, authorization, denomination and test evidence. Current scanner is lexical and covers ordinary chaind dependencies plus x/monetary; detached candidates (including TokenFactory if not reachable) need their own inventory before integration. Tests and tagged profiles are not automatically covered. |
| K2.2 | chain/x/monetary/keeper/keeper.go; native release assembly | Prove only authorized gross issuance, exact ordinal and remaining gross-cap tail, all seven allocation buckets, atomic bank delta and gross minus cumulative burns equals actual native bank supply. Genesis counts toward gross cap. Burn never reopens issuance. |
| K2.3 | Scoped native burn/IBC/legacy mint boundaries | Distinguish authorized staking/governance burns from IBC voucher mint/burn and native escrow/refund; examine every dynamically dispatched writer, permission and upgrade path. No inference from lexical matches or package success alone. |
| K2.4 | chain/offchain/monetary/liquidity_backing.go and x/monetary/keeper review adapters | Reconcile original approved capacity, cumulative allocation and actual bank balances; 5% of validators inside existing allocation, 70/20/10 buckets, proposed 100M principal counted toward 15B cap, hybrid spends and micro-seed do not restore or duplicate capacity. Preserve default-disabled candidate scope. |
| K2.5 | Native supply release review and migration/recovery | Repeat exact-cap, rounding, halving boundaries, zero reward, external burn, malicious net-zero compensating mutations, cache rollback, restart/export/import and source-successor upgrade tests. Record which release path each test exercises and which remain open. No new mint permissions, no live migration. |

Go green on the reference revision is necessary but insufficient: complete CI first, then independent source/runtime coverage and signed production acceptance remain separate. Do not mark the 94 formal gates or public testnet ready based on fixture results.

### K1 acceptance and K2.1A — legacy local mint path containment (24.12.2026)

Technical reference `e190036ed9742bd3dcebcb29f32e278330121ff5`: GitHub Go-CI [51471764928](https://github.com/Xpective/inpinity-pyramid/actions/runs/51471764928) completed success, all 6 jobs; repository-checks [51471765046](https://github.com/Xpective/inpinity-pyramid/actions/runs/51471765046) completed success, all 4 jobs. K1 technical regression acceptance on this reference only. Current base `f8a5eb8a792d0d97f92e2dafbe91ac50ca4b8845` changed documentation only; repository-checks 51472898995 completed success, Go-CI 51472898992 still in progress at initial observation. No formal F/H gate, independent operator acceptance or launch authorization inferred.

K2.1 begins from actual reference inventory artifact 17722715462: archive SHA-256 b88379e6f5bdb17cb3bb3884e367b7c7f4fd37fc48714ac74b153c58f67a2f3d locally recalculated; SourceSHA256 2637dff517f561875ef580f0878e0874fe32eb9b5d8ba027d383c5ceeddc33af, RegistrySHA256 0d71b9fed877bb82fa8397ceea013781db18446b535c74bf16d5ae3ae9ac378e. All 45 original lexical references remain open for runtime review; no ID reuse on source changes.

- Site 18 (zero-based), project cmd/chaind/cmd/testnet.go:185, initAppForTestnet, MintCoins: old registered CLI modified existing consensus/application state and funded accounts via legacy mint outside native ledger. Remove that implementation entirely from source; preserve only an explicit disabled command that refuses before inherited initialization and on direct RunE. No old flag, profile or chain ID enables this route. Ordinary start, fresh testnet generation, existing isolated native fixtures and recovery paths are untouched. This is a conservative removal of a developer-only workflow, not an assertion of a remotely exploitable vulnerability. Verified SDK v0.55.2 server/util.go AddCommandsWithStartCmdOptions does not itself register the in-place creator; separate AddTestnetCreatorCommand would require explicit use. Test exercises actual root refusal and direct callback, CI inventory rejects reintroduction of supply-changing references in testnet.go.
- Site 0, SDK testutil/sims/address_helpers.go:70, initAccountWithCoins, MintCoins: assign narrow SDK_TEST_HELPER_REACHABILITY_REVIEW category for exact package/symbol only. Do not equate category with reachability, denied runtime mint or a closed gate. New test covers exact category, near-match rejection and open status. Existing registry schema retained; refreshed source digest and site IDs must be obtained from new CI. No inferred 44-site total until fresh inventory.
- Remaining original sites 1–17 and 19–44 retain their existing controls and open statuses. Next audit: actual SDK test helper callers/dependency paths, native bank primitives and all scoped burn/mint dispatch. TokenFactory detached candidate scope still separate.

New tests authored, actual pinned SDK/CLI and regenerated inventory CI pending. No new mint authority, financial rule, live migration, state rewrite or production acceptance. The disabled legacy command intentionally no longer creates a testnet; use the existing separate disposable workflows. Preserve previous source in Git history, not an alternate build flag.

### K2.1B — scoped IBC bank delta hardening (24.12.2026)

Base `a9c00811995721c44342f28b4df8982e49abb204`. Actual Go run 51476322123 job 159077757025: ordinary Go tests (including new in-place CLI refusal and narrow classification regressions) and go vet completed success. Build and later inventory/integration stages still pending at observation; no full K2.1A acceptance. Existing native wiring reviewed: private native options remove legacy mint permissions, exact DI staking/governance ports route burns, legacy mint DI port refuses MintCoins, restricted app bank copy requires a scoped ticket, native transfer port distinguishes canonical IBC vouchers. App bank copy alone does not restrict previous DI copies; full dynamic dispatch and SDK helper reachability remain open.

K2.1B corrects concrete IBC adapter issues: avoid unconditional before.Add on burn (which panics at the SDK 256-bit ceiling); use actual pinned SDK SafeAdd and reject overflow before calling bank; check nonnil positive coin input; reconcile exact voucher supply AND transfer module balance, and preserve native supply AND native transfer-module balance in the same nested cache. Check module balance <= supply before and after, reject unfunded module burns before dispatch. Existing canonical denomination, module identity, native supply checks, packet authentication responsibilities and cache rollback preserved. New SDK multistore fixture regression covers burn at max uint256, mint up to max, overflow without bank call, corrupted voucher/native module balance, native supply drift, partial underlying failure for mint/burn, insufficient module balance, nil input and invalid initial coverage. Authored, not executed here; full pinned SDK CI required. This is a bounded port reconciliation, not proof of every unrelated account/denomination or all dynamic supply writers. No changes to native issuance, caps, tokenfactory permissions or consensus activation; no live migration. Review exact SDK test helper callers next and retain all source-level supply references as open until runtime evidence is mapped.

### K2.1C — immutable single-use mint tickets (24.12.2026)

Base `cd26701d4c9e41c07f83a5d829ea5fdf4d177e61`. K2.1B repository-checks 51476926968 completed success; Go run 51476926659 job 159079787067 confirmed regular tests, vet, build and signed SDK liquidity review, remaining extended integration pending. The new K2.1A inventory from run 51476322123 artifact 17722743448 was downloaded and locally SHA-256 hashed: 5d50040bec306bed77567a4506ad9a1be60874d51b8f04ce6080407ab7e4473a (8142 bytes). JSON shows 279 packages, 1365 files, 44 sites, 44 pending, zero unclassified; source 42c5fb9e6821f6178fb5b9d4711cf8b6b4f4a44413a25401b6b9b4177f34544e, registry 8e5bc3b7b39796c1d95a5aacd8a3b6660781e7c17a98f44ea7fd3762f8ff248d. No old testnet.go supply reference. Remaining SDK test helper at site 0 is classified but runtime reachability is not resolved.

Mint ticket previously retained mutable sdk.Coins including sdkmath.Int backing pointer. Replace with exact immutable denom and decimal integer snapshot, chain/height, explicit native emission or canonical IBC voucher purpose, and atomic one-use consumption. Only the two existing private production-candidate callers create tickets: Monetary EmitBlock and guarded IBC mint branch. Invalid, nil, mixed, nonpositive, oversized or wrong-purpose requests rejected before bank call; wrong amount/denom/chain/height or replay rejected. Invalid attempts do not consume valid ticket. No new mint role or Msg; no external ticket persistence. Existing monetary keeper issuance is explicitly native uinpi; generic non-native mint using this candidate is intentionally not authorized. IBC simulation behavior retained (no new Finalize-only requirement). Actual SDK v0.55.2 bank keeper MintCoins callback receives context and coins only, not module name; thus ticket cannot by itself prove caller module or protect prior DI copies. Exact module scoping remains at the fixed call sites and module-account permission checks. SDK bank itself still unwraps SDK context before callback; direct callback's non-SDK context rejection is not a blanket SDK panic guard. No independent execution/call-graph acceptance.

Added SDK unit regressions for purpose, wrong chain/height, nil and overflow input, mutable coin slice and BigIntMut alias, exact voucher denom and concurrent single-ticket consumption (no concurrent bank writes). Authored not yet executed at new revision. Actual SDK helper caller/import path and runtime dispatch census remain next K2.1 tasks; refreshed 44-site baseline is lexical only, no formal gate closure. No live migration or policy/issuance amount change.

### K2.1D — source-bound package import evidence (24.12.2026)

Base `d225c25813c9615d0311b04e1ff3c7124a69f9d0`. Actual Go-CI 51478963966 job 159086545733 completed ordinary Go tests (including immutable mint ticket tests), vet, build and signed SDK liquidity review successfully. Extended integration and repository checks remained in progress at initial observation. K2.1A main Go job completed success; AI job still running. No failed step observed in these runs at inspection.

Extend existing supplypaths scanner without introducing a second scanner or ledger. From the same go list -deps -json invocation retain all package import edges, including excluded source families and standard-library intermediates; resolve ImportMap, omit pseudo-import C. Distinguish ordinary daemon root from explicitly listed Monetary roots; deterministic shortest package path from each scope and sorted direct importers for every package with a supply reference. Bind source digest, normalized graph digest and review digest; separate additive DependencyReview field, existing lexical site IDs and coverage schema preserved. Reject missing imported package, invalid edges, roots and unreachable targets. CI checks package coverage, root/target identities and all non-authorization flags. This evidence is package import topology, NOT a static function call graph, linked-symbol census, interface dispatch analysis or runtime authorization. Graph digest can be reproduced from the exact selected go list inputs; full adjacency is not embedded in artifact. The SDK helper's actual import path will be reported from CI; no claim it is dead or reachable at function level until further evidence. Detached TokenFactory inventory remains a separate requirement.

Actual standalone Go 1.23.2 tests of new dependency.go and dependency_test.go passed 2/2 functions (seven negative subtests) and go vet; local tested Git blobs 73989d346c6114e4a761cd7a8d2dd6ee881518a0 and c6395811b2bec76a64989710e8c22122214e8aed. Tests prove deterministic paths, direct importers, source/graph digest changes and invalid-scope refusal on synthetic graph. Integration with actual pinned Go 1.26.11 dependency listing and new CI report pending. No new supply permission, monetary parameter, live migration or formal gate closure. All lexical sites remain OPEN_SITE_REVIEW. Next inspect real helper import chain and symbol/caller evidence, then K2.2 issuance and burn accounting.

### K2.1E — independent supply-inventory integrity check (24.12.2026)

Base `9796d7c56cb4762db4d68c25aa4c30821683e911`. K2.1D commit verified on main; actual Go-CI 51479954737 job 159089823746 regular tests, vet, build and signed SDK liquidity review passed. At observation bilateral CometBFT clients still running; complete import inventory step pending, no actual SDK helper import chain reported yet. Prior K2.1A main Go job completed success; full workflows still subject to remaining AI/network steps.

Add independent Python verifier for canonical Go JSON field ordering and escaping. Recompute every source-bound lexical site ID and registry digest; validate counts, exact field sets, category rules and open status. For import-aware inventories also validate target coverage, unique path/root/importer consistency, false authorization flags and recompute the DependencyReview summary digest. GraphSHA256 is a retained commitment only: complete graph adjacency is not embedded, so no independent full graph digest recomputation or dynamic function reachability is claimed. This verifies consistency, not authenticity of inputs from an untrusted source. New CI inventory step runs verifier tests and requires import-aware verification. Supply certificate incorporates verified summary for new reports, preserving historical v1 behavior for earlier reports without DependencyReview. No state or economic changes.

Actual local Python 3.13.5 executed 3/3 test functions PASS, including 10 tamper cases and 2 rehashed structurally invalid cases. Read actual previously downloaded Go-generated inventories: baseline 45/45 site IDs + registry 0d71b9fed877bb82fa8397ceea013781db18446b535c74bf16d5ae3ae9ac378e and K2.1A 44/44 site IDs + registry 8e5bc3b7b39796c1d95a5aacd8a3b6660781e7c17a98f44ea7fd3762f8ff248d reproduced exactly with legacy-only option. New import-aware local tests use synthetic topology, not actual full Go dependency listing. Tested blobs c2c40d81d2283d23da11ef5c9c62f4376f81f5fd and 99538d16fc92eec06956c606109173343d41452d. Full CI for new revision remains pending. All supply sites remain OPEN_SITE_REVIEW; no formal gate closed. Next inspect real SDK helper import chain, linked symbols/callers and then K2.2 issuance cap and burn accounting. No live migration or authorization.

### K2.2A — exact source and final allocation deltas (24.12.2026)

Base `f1285eb91a8877e08f784d1b26d8c0433ef9898c`. Actual Go-CI 51480942218 job 159093071207 regular tests, vet and build completed success; full inventory/independent verifier CI pending at initial observation. K2.1D inventory still pending; SDK helper function reachability and complete dynamic dispatch remain open. No K2.1 formal closure. Begin focused K2.2 work in parallel with that evidence, preserving existing gross cap and reward policy.

EmitBlock previously verified each recipient immediately after transfer and native total supply throughout, but did not recheck earlier recipients after later transfers or regular burn. A faulty trusted bank adapter could redistribute between already checked reward accounts while preserving total supply. Snapshot all six destination balances before mint, reject invalid initial balances; require each destination unchanged until its allocation; verify exact cumulative source-module debit after each transfer; recheck all six final deltas after burn and before saving counters/publishing the same SDK cache. No new state keys, mint authority, cap or distribution change. This is bounded account-delta protection, not proof against arbitrary unrelated account writes or all possible compensating mutations inside a single trusted bank call. New SDK multistore fixture covers late-transfer redistribution, burn redistribution, early credit and incorrect source debit, each with existing nonzero allocation balances, rollback of state and balances and successful clean retry. Tests authored, actual pinned SDK CI pending. No live migration or formal gate closure.

### K2.2B — lifetime emission ceiling and halving settlement (24.12.2026)

Base `cf31571631e1a6ce0d073e5890a0e353708f2b12`. Actual Go-CI 51481514905 job 159094965949 regular Go tests passed, including K2.2A allocation-drift regressions; remaining extended stages in progress at inspection. K2.1D inventory stage in run 51479954737 passed. Downloaded artifact 17725436234 (8615 bytes), locally recomputed archive SHA-256 4f12a294d064fe195469965865dddd71ac254ab007ce8c0ba7b233236a75f36e; exact Python verifier from K2.1E recomputed 44/44 site IDs, registry f4bd5f72aa0cd7ee9bce7ce073aa40c98e81eb65897d440fc8396d663ae6832e and import summary c296cf81a6e00bfa88b497c6ed158858d667c5bf400b49ace88285e703cfc92c. 2152 packages, 22789 import edges, 7 target packages, zero unclassified. SDK helper package path chaind -> app -> cosmos-sdk/testutil/sims; no path from selected monetary roots. Package import does not establish function invocation or authorization. All 44 sites remain open; full adjacency and dynamic reachability not independently proved.

Independent Python integer oracle: use ceil_sqrt(k*499320000)^2, initial 100*10^18 shifted right k-1, per-block largest remainder with lexical ties. Positive reward epochs 1..67. Last positive reward ordinal 33454604836, one base unit; subsequent reward zero. Uncapped cumulative scheduled issuance (excluding genesis) = 99866970080299457634856196986 base units; cumulative regular burn = 9986697008029945766281580798; net = 89880273072269511868574616188. Cap 100000000000*10^18 is a ceiling, not a guarantee of reaching it. Minimum Genesis amount for scheduled lifetime gross to reach cap = 133029919700542365143803014 base units. With hypothetical entire Genesis of 100 million INPI, unissued residual = 33029919700542365143803014 base units; do not confuse proposed 100M liquidity reserve with final total Genesis. No automatic top-up, altered halving or extra emission. User must separately approve any economic policy change.

New pure Go schedule tests verify all 67 boundaries (134 adjacent ordinals with all seven allocation deltas), 201 cap-tail amounts 0..200 base units, zero reward through uint64 max, exact independent lifetime golden gross/burn and Genesis threshold +/- one base unit. Actual local Go 1.23.2 run 2/2 test functions and go vet passed in isolated module with exact original row.go blob 168c31c2ff53303340ab73b14c5b4a658094e503 and three original geometry blobs 349135e328ba2d008c6589d7260851df26042601, 89a2ac04bbcb4f5fb1b7c2e1d55f01bab06ddbcc, 21e44a89a8c8f58b0a64406015af81eec4851dab. Tested new file blob a2b9325e07f2e0f8cf58f1271f26bef9839d415c. This is not full SDK execution.

EmitBlock now also validates cumulative projection for the new ordinal inside the same cache before saving (rather than discovering a discrepancy at next issuance); gross and regular burn checked independently of external burns. Uses existing Project, no second ledger and no new state keys. Added SDK boundary tests with explicitly seeded projected history at epochs 1, 2 and 67, subsequent block settlement and replay refusal. Authored, not executed locally; not a replay of billions of actual blocks. Existing cap and burn tests retained. Full CI pending for new revision. No live migration or policy change.

### Owner decision 24.12.2026 — exact fresh Genesis total and revenue-funded liquidity

The project owner explicitly selects the K2.2B exact Genesis threshold and gradual funding as USDC or other receipts arrive. New planned **total** Genesis = **133,029,919.700542365143803014 INPI** = 133029919700542365143803014 uinpi. This is not an extra mint on top of existing Genesis, not a balance in a live wallet, and not approval of individual accounts. Existing Halving schedule = 99866970080299457634856196986 uinpi; combined theoretical lifetime gross = 100000000000000000000000000000 uinpi (100B INPI). Burn never restores issuance capacity. No change of row boundaries or block allocation percentages.

Conservative implementation decision pending exact allocation approval: reserve the ENTIRE planned Genesis total against the cumulative 15B protocol liquidity principal ceiling, including any Genesis stake needed, until bonded and custody allocations are separately reconciled. Maximum additional counted principal = **14,866,970,080.299457634856196986 INPI** (14866970080299457634856196986 uinpi). Reservation is not actual liquidity, funding or approval. Keep former 100M matching ceiling and 40/10/10/10/10/10/10M tranche ceilings as provisional ceilings, not mandatory disbursements. Remaining 33,029,919.700542365143803014 INPI above that ceiling is not automatically spendable; final validator stake, other authorized allocation and segregated reserve must sum EXACTLY to Genesis target. Do not promise all Genesis coins are in the LP while validator stakes also exist. Existing 100M Genesis and 14.9B remaining-cap scenarios, historic projections and v1 review manifests remain reproducible historical examples, not current planned release parameters. New v2 review pins exact revised capacity, native uinpi and all existing policy constants. Future release must explicitly use v2; legacy reviewers remain laboratory only and do not by themselves enforce the new release plan.

Funding sequence: keep unpaired INPI in segregated approved custody; record genuinely received, finalized, authorized net quote receipts in a separate account, with unique receipt ID, denomination/issuer, source, chain/transaction and amount. USDC must be authentic and spendable; BTC/ETH or other approved revenue must be separately authenticated and either converted to approved quote net of costs or used in a separately approved backed pair. No fabricated quote, credit for unconfirmed receipts, double-count of swap proceeds already belonging to AMM/LP, trapped operational budgets or existing contributor claims. Actual positive proportional deposit only when both asset balances, applicable tranche/cumulative capacity, risk and price checks, LP lock, authorization and atomic bank settlement are verified. Preserve previous 20k USDC pilot and 50k Permanent-Vault review gates and default-off activation. Pause if funding, price evidence or approvals fail. No forced launch date, fixed exchange price, guaranteed return, automatic release or live migration. Existing LP/funding reconciliation is reused; actual Genesis custody and net-revenue receipt registry/pairing implementation belongs to K2.4 and remains open, not claimed complete.

Technical implementation: new Go PlannedGenesisFunding, exact supply check, v2 BuildPlannedLiquidityPolicyManifest and initial funding-state helper reuse existing projection and budget. Legacy v1 stays valid for fixture reproduction; no new state keys. Python fresh candidate includes independently derived plan and actual-supply match flag; optional --require-planned-supply refuses a mismatch, while historical/disposable fixture manifests are still inspectable, never authorized. Existing app native Genesis guard only allows a narrow direct-bonded profile (no initial monetary reserve balances). Designing and testing the final segregated Genesis allocation account/lock and permissions is a separate release blocker; do not bypass current guard to force this target. No real Genesis file or existing chain state changed.

Base c3eb298164fda2971750ba11ccf2b7e29d3d1c81: K2.2B ordinary SDK Go tests, vet, build and all 4 repository jobs passed; extended CI still running. Actual local Go 1.23.2 isolated monetary suite: 20/20 test functions (18 existing liquidity tests and 2 new plan/policy tests), go vet passed; new tested blob IDs 5479bd3442042f8ea61249f7684cfc71b484485d, 7c120ee597f335adbe54bedd3837330249712d14, updated policy 0af6f659f0a082dc097fe4b7aa85de6419ac01cf. Python regression authored; new CI and full SDK/Genesis verification pending. No formal gate closure. K2.3 burn conservation continues next; K2.4 must reconcile actual receipt funding and all global capacity paths. Mainnet authorization unchanged.

### K2.3A — cumulative burn interval reconciliation (24.12.2026)

Base `77cfdb87314f506c8d7b6bdf5d7f215de0e85dc0`. Actual Go-CI 51483947179 job 159103069157 ordinary Go tests, vet and build passed; independent SDK snapshot and P2P sync jobs passed. Repository-checks 51483946952 all four jobs success. Extended CI remains in progress. Previous K2.2B supply inventory step passed. No K2.1 runtime coverage or formal production closure.

AuditBurns formerly checked each v2 passport's identity, historical projected supply, local deltas and total external burn sum, but two distinct IDs could claim overlapping cumulative burn intervals while retaining the correct sum. Sort bounded v2 intervals by external-before, external-after, height; reject overlap (including zero records inside positive intervals), reject decreasing heights, require uncovered total exactly equal legacy record total. Zero records at a shared boundary remain permitted, hash-key ordering is irrelevant. Legacy records retain their historical three-field shape; gaps only establish aggregate compatibility, not legacy execution order or authentication. No new persisted fields, no per-block full scan, no change to mint/burn policy. Existing 10,000-record diagnostic bound retained. This detects inconsistent archived accounting, not an unauthorized compensating mint/burn inside an untrusted adapter, and does not prove complete runtime interception.

New SDK multistore tests cover valid out-of-key-order records, zero records at boundaries, locally plausible duplicated intervals, reversed historical heights, zero inside interval and mixed legacy history. Additional boundary test seeds projected history for the newly approved exact Genesis total, executes final positive reward to 100B gross cap, burns 17 base units, advances three zero-reward ordinals and checks bank supply, gross cap and passport audit. This is a deliberately seeded fixture, not a replay of actual billions of signed blocks. Tests authored, full SDK execution pending; no claim of local SDK tests. No live migration or asset transfer. Next K2.3B exact source/recipient deltas for approved burn paths, then K2.4 Genesis custody and net revenue matching.

### K2.3B — exact approved burn source and recipient settlement (24.12.2026)

Base `4124632f518ba64e345a7407cb38d52e20f4374a`. Actual Go-CI 51484833373 job 159106011713: ordinary Go tests (including K2.3A interval/cap regressions), vet, build passed. SDK snapshot recovery and P2P sync independent jobs passed; repository-checks 51484833262 completed success. Extended signed/network/inventory tests still in progress at inspection. No production gate closure.

Extend the existing detached privileged BurnOwn, SettleHumanity and BurnApprovedModuleFunds paths, not a second burn ledger. Capture source and recipient balances in the same applyBurn cache. Check unchanged supply after transfers, exact source debit, exact staging credit, final empty Monetary account and original source balance after actual burn. Humanity retains floor(n/10) burn and remainder payout, validates distinct reserve/staging/recipient and nonoverlapping balance coverage, verifies both intermediate transfers and final recipient credit including zero-burn tail. Reject source aliasing staging. Existing applyBurn final supply, counter, passport and replay checks remain. No new Msg, signer permission, monetary parameter, migration or allocation authorization. Caller authentication/spendability/approved settlement and arbitrary unrelated bank-account effects remain separate obligations; bounded named-account reconciliation is not universal interception.

New SDK multistore fixture: four operation classes (voluntary, humanity, approved governance, approved fees), five injected faults each (incorrect debit/credit, supply drift, late account mutation, late bank error), clean cases and clean retry after rollback; check unchanged balances/counters and absent passport on rejection, exact success and replay rejection. Additional zero-burn and source/recipient alias checks. Tests authored, not locally executed; new full SDK CI pending. No new source of liquidity, no live burn or asset movement. Next K2.4A: fresh Genesis custody/account allocation review without bypassing direct-bonded guard; K2.4B net revenue receipt and K2.4C common cap matching.

### K2.4A.1 — exact fresh Genesis account allocation review (24.12.2026)

Base `f123cc5802bb43a25242336b420228bbbd09c982`. Actual Go-CI 51485630331 job 159108651402: regular Go tests (including K2.3B's 24 named-account settlement scenarios), vet and build succeeded; isolated SDK snapshot and P2P state sync jobs succeeded. Extended integration jobs in progress; repository-checks 51485630315 had 3/4 completed success, Python job in progress at initial observation. No full new CI or formal production acceptance asserted.

Existing app/native_genesis_accounts.go validates direct-bonded SDK account/module identities, shares and bank amounts, and app/native_release_genesis.go refuses nonempty initial Monetary reserves. Retain both guards unchanged. New offchain/monetary/genesis_allocation_review.go is a detached, deterministic account-plan reconciliation using the existing exact PlannedGenesisFunding and v2 LiquidityPolicyManifestPin. Exact total 133029919700542365143803014 uinpi. Canonical unique 20-byte lowercase hex account IDs, positive canonical integer amounts, bounded account list, single bonded and matching role, optional single restricted reserve and separately enumerated other balances. Matching is a reserve, not actual LP, and capped at the provisional 100M INPI. Bonded amount >= one whole power unit is only a minimum arithmetic condition, not a validator security or individual power assessment. All roles together must equal the exact Genesis target. No new mint or duplication. Entire Genesis total continues to reserve capacity against the 15B cap; additional maximum remains 14866970080299457634856196986 uinpi.

Domain-separated SHA-256 binds exact account roles/amounts, chain, Genesis bytes digest, denomination and v2 policy pin. Require independently accepted plan pin and complete separately obtained bank snapshot; reject any missing/extra account, duplicate, amount mismatch, balanced redistribution, foreign chain/Genesis or substituted policy. The verifier does not itself extract SDK accounts or authenticate externally supplied snapshots/pins. It returns BankAmountsMatched only, not lock, ownership, approval or production authority. No exact account amounts assigned by the developer: test amounts (100M matching, 4M bonded, 1M other and residual restricted) and raw account IDs are deliberately synthetic, not a proposed allocation or real custody. Singleton reserve role layout and positive matching reserve are conservative design decisions for review, not user-approved final account distribution. No new module registration, permissions, startup path, live Genesis or migration.

Local Go 1.23.2 actual isolated monetary test suite: 23/23 test functions passed (20 previous + 3 allocation functions), including 13 malformed manifest subtests, 8 bank snapshot subtests, substituted roles/plan and three substituted policies; go vet ./... passed. Existing local plan/policy source hashes match prior GitHub blobs 5479bd3442042f8ea61249f7684cfc71b484485d and 0af6f659f0a082dc097fe4b7aa85de6419ac01cf. New exact tested blobs a3d380b50652508dcd45137a2eab87bc7302a09f and a9809a684c9a2effba5a1da37ff9708b0f990c5e. Full pinned SDK CI pending.

Next K2.4A.2: bind plan to actual SDK module/account types and raw Genesis bank snapshot; design separately isolated no-mint custody, no unrestricted transfers, lock/authorized release and direct-bonded startup checks without weakening existing guard. Keep all allocation amounts and account addresses unapproved until owner selection and independent verification. K2.4B must bind net revenue receipts to real confirmed quote balances and replay protection, K2.4C uses existing common cap and LP settlement. No real funds accepted, no invented quote, no live activation.

### K2.4A.2 — detached SDK custody account review (24.12.2026)

Base `7652b4e849a53e3488cdc9c4448af69f52f54e7d`. Actual Go-CI 51486719177 job 159112264198: regular Go tests, vet and build succeeded, independent SDK snapshot and P2P state sync jobs succeeded; repository-checks 51486719136 all four jobs success. Other integration steps in progress at inspection.

Extend existing app/native_genesis_accounts.go only with a separately invoked detached account-review mode. Two proposed deterministic SDK module names inpinity_genesis_matching and inpinity_genesis_restricted, neither registered with application nor granted any permission, must be declared ModuleAccounts at canonical derived addresses, with nil public key, zero sequence and empty permission list. Reject base account aliases, missing declared custody account and nonzero initial balances in unrelated modules. Existing bonded-pool/delegation and validator reconciliation retained. Ordinary direct-bonded account reviewer remains closed to proposed custody; startup guard explicitly rejects these addresses in auth and funded bank rows. Existing monetary initialization empty-reserve rule unchanged.

New InspectNativeGenesisCustody is an account-level, public-bytes-only SDK review under the disposable native profile. Binds exact raw Genesis SHA256 and chain identity to independently pinned allocation and v2 policy, extracts full typed SDK bank/auth inventory, compares deterministic bonded/matching/restricted addresses and separately declared base accounts, reuses exact allocation reconciliation. Does not perform full Genesis validation, startup, account registration, authenticated operator approval or prove a lock. All lock/activation/production flags remain false. No actual Genesis allocation selected; no live state or mint rights. New test uses existing SDK native profile fixture and synthetic amounts only; covers valid typed account review, rehashed role substitution, old profile rejection, minter/burner permissions, base alias, undeclared custody account, actual startup guard refusal. Authored, not executed locally; pinned SDK CI pending. No new standalone CLI or state-changing endpoint. Next implement enforceable custody/release port in isolated fixture, then bind net revenue receipts and common matching cap. All formal production gates remain open.

### K2.4A.3a — owner proposal: controllable 30% vault growth incentives (24.12.2026)

Owner requests that 30% of the growing vault funded from 5% of the 45% validator allocation support INPI staking and LP staking (INPI/USDC, later BTC/ETH and other approved pairs), while retaining a vault route for exchange expansion. Interpret as **up to 30% of each NEW, actually reconciled validator-vault contribution**, not 30% of accumulated principal every period. Proposed sub-allocation, subject to final policy approval: existing 70/20/10 becomes economically 40 protected long-term / 30 incentive envelope / 20 hybrid / 10 matching at maximum incentive rate; the 30 percentage points come from the old LongTerm increment, not a new mint or another cap credit. Existing 70/20/10 funding ledger and v2 base manifest remain unchanged in this review stage; no current withdrawal is enabled. Per-block 100 INPI gross: validator net 42.75, vault 2.25, protected 0.9, reward intents up to 0.675, hybrid 0.45, matching 0.225. 6-second 365-day pre-halving scenario with uninterrupted approved allocation: 11,826,000 INPI vault/year; at 30% max, 3,547,800 INPI incentives, 4,730,400 protected, 2,365,200 hybrid, 1,182,600 matching. Not a forecast, guaranteed APR or actual revenue.

Control: separate pinned VaultIncentivePolicy, rates in basis points for staking and LP, sum <=3000, start ordinal >=1, exact existing planned v2 policy pin. Zero rates possible; no retrospective claim against prior vault deposits. Before start no intents. At split rounding both rewards floor individually and residual remains protected. 15%+15% of vault used ONLY as synthetic test/example, not approved recipient or asset weights. Review validates original capacity, actual before/after funding deltas via existing ReconcileLiquidityFunding, expected validator share via ReviewLiquiditySeed (host still authenticates actual block receipt), consecutive ordinal and post-state. Return same existing funding state plus per-increment intents; no second ledger, no persistent earmark/claim or payout. PayoutAuthorized and ProductionAuthorized always false. A caller could replay an unpersisted review: real replay protection requires atomic persisted state and authenticated inputs. Separate approval/policy change scheduling, pause, lock/release enforcement, recipient eligibility, epochs, and funded claim state remain to implement. Do not spend or count both the full LongTerm account and reward intents as freely available funds; existing ValidateLiquidityFundingRecovery deliberately disallows LongTerm withdrawals and must be harmonized in a separately tested successor before payout. No use of Genesis matching/restricted balances, hybrid budget, other vaults or contributor credit to fund incentives.

Staking and LP incentives: separate SDK validator/delegator security from optional INPI lock/incentive and independently owned LP positions; do not double-reward the same underlying position across incompatible claims. Global financed reward envelope across all eligible pools, never 30% per pair. Weighted time/depth/real liquidity contribution and pre-funded epochs, deterministic integer distribution, no fixed APR, no unsecured claims, no protocol-owned LP claiming private incentives, no artificial volume. USDC first; BTC/ETH only once authenticated bridge/IBC asset, distinct denom/precision, custody and liquidity/risk review available (existing USDC six-decimal review cannot simply accept BTC/ETH). Public LP cannot enable existing fully protocol-custodied hybrid bonus. All separate user funds remain theirs.

Exchange path: DEX pools may use approved matching or separately earmarked protected long-term principal; Coinbase is a centralized exchange (CEX), not a DEX. CEX admission and custody/market-making agreements require independent acceptance, legal/compliance review, real quote and operational funding, segregated wallet/account and signed transfer limits. No promise of listing, no automatic transfer, no market manipulation or guaranteed price, no using staking claim reserves as exchange collateral, no double spending protocol-owned LP or user assets. Exchange release requires a separate signed, expiring, destination-bound mandate with replay protection, amount, purpose, counterasset, risk, actual custody/bank reconciliation and global principal cap. Never restore capacity on payout, burn, withdrawal or migration. Keep entire exact Genesis reservation of 133029919700542365143803014 uinpi against 15B cap; additional maximum 14866970080299457634856196986 uinpi unchanged. Restricted Genesis stays closed. Existing 20k/50k gates and default-off activation unchanged; no new quote receipts or staking claims are actually booked.

Technical evidence: base 109ed92c6945a2818b1d90a8bac2ed33eed2820f, actual Go-CI 51487720271 job 159115556162 regular tests, vet and build succeeded, independent SDK snapshot and P2P state sync and memo fixture jobs succeeded; repository-checks 51487720421 four jobs succeeded. Extended integration ongoing. Local isolated Go 1.23.2 suite 26/26 test functions passed (23 previous + three new), go vet passed; new tests include exact split, before-start and zero reward, rate overflow, changed policy pin, corrupt cap, unbacked bank delta, replay after advanced state, 201 cap tails x five rate combinations = 1005 conservation cases. Tested blob hashes 555b7038ee4099969ba7df820a832d19543ed93a and 109a6dc5f13925cc7fda2dc1161b66367d30b143. New source is detached review only, no SDK bank write, no actual custody lock or independent reward proof. Full pinned CI pending. No new canonical idea IDs; existing L/LV/399 requirements extended, not checked off. K2.4A.3 enforceable custody/release port remains next, followed by receipt registry, global matching and funded rewards. No live migration, financial activation or production approval.

### K2.4A.3b — signed Genesis matching staging review (24.12.2026)

Base 8937f908a20b23af7ca6c5c940f5e4389b177222 (30% new vault-contribution incentive envelope). Actual Go-CI 51489125069: regular tests and vet passed, snapshot and P2P jobs passed; build and remaining jobs pending at first inspection. Repository 51489124935 three jobs passed, Python still running. No full CI acceptance.

New detached Genesis release reviewer: independently pinned allocation and v2 base policy, chain/Genesis, distinct matching/restricted/staging addresses, separate canonical release roster (minimum two-thirds; test 2/3), positive per-transfer limit, start ordinal. Domain-separated Ed25519 order commits policy, quote receipt and pool evidence hashes, amount, nonce and <=100 ordinal validity span. Exact matching debit and staging credit, unchanged restricted reserve and native supply, staged principal equals segregated staging balance, cumulative staged <= original matching allocation; cap never reopens. State nonce and cumulative amount plausibility, no replay against advanced state. Test-only deterministic signing keys, not real operator keys or approved production addresses. This is intentionally a staging reconciliation review, not a transfer port: no bank call, no actual lock, no on-chain state, no authenticated quote receipt or price proof. Caller must independently reconstruct and authenticate policy, bind actual accounts/balances, persist nonce and receipt consumption atomically with settlement. Reused receipt hash in distinct new orders is NOT prevented yet; K2.4B must add a global receipt registry. No spending staged principal before that integration. Restricted Genesis has no release path. 30% incentive envelope is separate and unchanged; no double counting or additional mint.

Local isolated Go 1.23.2 suite 29/29 test functions passed (26 previous + three new), go vet passed. New tests cover two sequential signed orders, duplicate/insufficient signatures, mutated signed fields, expired/premature authorization, substituted policy, amount and bank deltas, and final cap tail using a seeded review state, not actual historical transfers. Locally tested formatted blobs 532cc06ca21ea76396571a38bfebf839ec3cc26b and 8285855b2b95e408a195b2fc8104984d7a635cb7; verify committed content against these before claiming exact source equivalence. Full pinned SDK CI pending. No live migration, asset movement or production gate closure. Next: isolated SDK cache/state integration for guarded staging and K2.4B actual revenue receipt accounting; K2.4C LP settlement, shared incentive claims and global cap.

### K2.4A.4 — persistent signed staging in isolated SDK multistore (24.12.2026)

Base `132cdf1cf311b5cd439084d1e2359a8ea5f71f75`. Actual Go-CI 51490387024: ordinary tests, vet and build completed success, independent snapshot/P2P jobs passed; repository-checks 51490387028 completed success (4/4). Other extended jobs running at inspection. No production gate closed.

Add chain/x/monetary/keeper/genesis_staging_review_test.go, deliberately test-only and analogous to the existing SDK liquidity-budget recovery fixture. Uses the actual SDK multistore/cache and Monetary VerifyBlockSettlement, but the bank port is the existing synthetic fixture bank, NOT real SDK BankKeeper. Fixed matching/restricted/staging module identities, exact planned Genesis supply, independently constructed v2 allocation/release policy, deterministic test-only 2/3 signatures. Preflight existing ReviewGenesisStaging against expected deltas, dispatch the single fixture route, verify again against actual cached balance deltas, then atomically persist cumulative staged amount, nonce and bounded receipt journal. Reject the same quote receipt hash even with a different newly signed nonce. Canonical serialized record, reconstruct sum/nonce/order and reject duplicate receipt hashes, compare remaining reserve and held staging against bank. Journal capped at 1024 only for this fixture; not a proposed unbounded per-block consensus scan. Receipt hash binds a signed intent, not authenticated revenue or global cross-pool receipt identity; deleted/replaced coherent entire history is not independently authenticated by this diagnostic.

Regression authored: post-debit failure, missing credit, restricted mutation, insufficient signatures, successful clean staging, replay with original and new nonce, LevelDB close/reopen, corrupted journal and bank snapshot, existing Monetary V1->V2 migration preserving the separate fixture record, and next distinct receipt. SDK execution pending; no local full SDK test claimed. No runtime custody enforcement, real BankKeeper permissions, actual lock, live module registration, production payout or Genesis modification. The 30% incentive envelope remains detached and unchanged. Next K2.4B authenticated net quote receipt registry with source transaction identity, amount/custody and global no-double-counting; real isolated BankKeeper staging integration and K2.4C LP/reward settlement remain explicit gates. No live migration or actual assets.

### K2.4B.1 — signed net revenue intake and shared source-event identity (24.12.2026)

Base `3e6aa92cffecd552e1f8e367eabfa0ed709b5796`. Actual Go-CI 51491356707 job 159127728235 ordinary tests (including SDK staging fixture recovery), vet and build passed. Independent snapshot and P2P jobs passed; repository-checks 51491356701 completed success, all four jobs. Extended integration still running. No production gate closed.

New detached revenue receipt review: independently pinned policy enumerates at most 16 canonical denomination/source-network/source-asset/custody/decimal mappings, distinct custody accounts and source identities, excludes uinpi. Chain, Genesis and approved Ed25519 quorum pinned; sign exact gross, costs, positive net, canonical transaction hash and event index, evidence digest and validity interval (max 100 ordinals). Require gross = costs + net; no currency conversion. Domain-separated source-event ID uses network, tx hash and event index only, independent of pool, amount, asset, evidence and policy. One bounded journal for all approved assets detects cross-asset replay even with fresh valid signatures. Before/after entire custody inventory must exactly equal cumulative admitted amounts by denomination. Unchanged assets checked too; no spending path. Local Go 1.23.2 isolated suite and go vet ./... passed, tested new blobs 83714138d628775a037bb248bdb0723ba5b3412b and 0a6be96f659162a6efa758c0d314c9157582aad2. New test covers valid intake, unfunded, insufficient/duplicate signatures, expiry, cross-asset replay, distinct event, underfunding, custody mismatch, wrong net, unapproved asset and noncanonical hash. Full SDK CI pending.

Synthetic BTC/ETH/USDC mappings in tests are NOT actual approved contracts or bridge routes. Canonical source-network naming and chain-specific event indexing, authenticity, finality, spendability, actual receipt provenance and custody snapshots must be independently verified by future adapters. Signatures attest evidence, not external chain consensus. Policy changes must preserve global consumed event IDs; detached state is not persistent and cannot prevent rollback or replay against replaced state. Journal limit 4096 is diagnostic only; indexed SDK integration, atomic actual bank movement and global linkage to staging orders still open. No AMM conversion: existing six-decimal quote policy must not price BTC/ETH as USDC. No release, no reward payment, no live asset transfer. Existing exact Genesis target and 30% incentive envelope unchanged. Next K2.4B.2 independently verify chain-specific receipt identity and bank backing, K2.4B.3 persistent global event consumption, K2.4C matching and reward controller.

### K2.4B.2a — Bitcoin output and checkpoint inclusion review (24.12.2026)

Base `9cbac4005bc5f72d5a157012d758ac0453cb615e`. Actual Go-CI 51492286369 regular tests, vet and build passed; four of six Go jobs completed success, extended state sync and AI jobs in progress on first inspection. Repository-checks 51492286245 all four jobs success.

First detached external-chain evidence adapter, using existing RevenuePolicy, RevenueReceipt and RevenueEventID. Explicit canonical bitcoin-mainnet/native mapping with eight decimals, independently approved P2WPKH or P2WSH custody script and binding pin. Independent anchor pin commits exact header hash, reported height/tip, transaction count and chain-evidence hash. Default minimum permitted reported confirmations six; this is a conservative proposed review bound, not a guarantee of irreversible finality or approved risk policy. Recompute double SHA-256 transaction ID from bounded non-witness serialization, parse canonical CompactSize and output index, require exact net satoshis and script; reject malformed/truncated/coinbase/over-limit transactions. Recompute Merkle root with explicit position/count, odd duplication and rejection of equal siblings except required odd padding. Compare exact 80-byte header hash and root, bind full proof digest to signed receipt evidence hash. Historical Bitcoin Genesis header vector checks hash byte order only; positive revenue proof uses synthetic header/transaction, not a real deposit or valid PoW chain.

InclusionVerified is conditional on independently trusted block hash, transaction count and correctly obtained stripped transaction. The header does not authenticate transaction count; independently validated checkpoint provenance is mandatory. This does not validate header-chain/PoW, consensus transaction validity, confirmations, reorg safety, current UTXO status, ownership/spendability, gross/cost truth or external finality. Reported confirmation count is arithmetic on pinned external observations. ExternalFinalityVerified, SpendabilityVerified and ProductionAuthorized remain false. No automatic RevenueReceipt admission, bank call, quote conversion or bridge registration. Ethereum/USDC need distinct validated adapters; existing six-decimal AMM must not treat satoshis or wei as USDC.

Actual local Go 1.23.2 isolated monetary suite 33/33 top-level test functions and go vet passed; three new tests include eight mutated proof subtests, malformed paths, every strict transaction truncation, noncanonical count, coinbase rejection and historical header vector. Local prior revenue source blobs verified exact 83714138d628775a037bb248bdb0723ba5b3412b and 0a6be96f659162a6efa758c0d314c9157582aad2. New tested blobs 9cc5a1480a2953956037d1c84f971c2276c7901d and abbb2a95ca84b0101140c0acc9a956f41abb09fb; pinned SDK CI pending.

Owner approved further common reward controller, time-weighted staking and controlled exchange expansion ideas; retain these in K2.4C after externally verified receipts and persistent global event identity. Shared 30% ceiling on NEW vault funding unchanged; no repeated draw on principal. Exact Genesis total unchanged. Next K2.4B.2b authenticated Ethereum/USDC receipt evidence with explicit finality trust boundary, then K2.4B.3 persistent global event consumption. No actual funds, new mint authority, live migration, formal gate closure or listing guarantee.

### K2.4B.2b — detached Ethereum transaction and receipt inclusion (24.12.2026)

Base `9a3d80e31586d8b08ed2cdecf8742cf31bac978b`. Actual Go-CI 51495337512 regular Go tests, vet and build succeeded, memo network, SDK recovery and P2P sync completed success. Repository-checks 51495337554 completed success (4/4). Other extended jobs still running. Bitcoin adapter remains conditional checkpoint review.

Add isolated chain/offchain/revenueevm package (not imported by ordinary daemon). Reuse existing pinned go-ethereum RLP and x/crypto Keccak libraries; no new module version or go.mod/go.sum change. First adapter deliberately accepts only Ethereum mainnet EIP-1559 type-2 transaction and receipt. Independent binding pin commits exact revenue policy, asset and external destination; native ETH requires 18 decimals, first ERC-20 quote mapping requires 6 decimals and an explicitly approved nonzero contract address. No particular real USDC contract or custody address is selected. Anchor commits exact block header hash, height, externally reported finalized height and evidence digest. Recompute header Keccak, transaction hash, extract transaction/receipt roots, verify bounded canonical RLP Merkle-Patricia paths at the SAME RLP transaction index; reject wrong root, malformed path, wrong value, missing or surplus proof nodes. Check receipt status=1 and chain ID 1. Native direct empty-calldata transfer matches recipient and net wei, reserved event index uint32 max. Token receipt-local log index (not global RPC logIndex), exact pinned contract, Transfer signature, canonical indexed addresses, nonzero distinct sender/recipient and exact 32-byte net value. This does not prove token issuer authenticity, net fee provenance, external finality, current ownership, recipient actual net balance or sender economic independence. In particular a token log is not a storage/balance proof; native direct transaction value is not proof of retained balance. Other transaction types, internal ETH transfers, L2 networks, conversion and bridge mint remain out of scope. Finality, spendability and production flags remain false. Never admit revenue solely on this detached result.

Regression authored: Keccak empty digest vector, synthetic leaf, embedded child and hashed extension, malformed proof/path/value, both native and token synthetic successful receipts, failed status, wrong net, event/transaction index and substituted trie proof/hash. No local execution of pinned Go dependencies possible in this container; new code and tests require actual SDK Go-CI. No live asset, real transaction, real finalized header or actual USDC contract asserted. Canonical event indexing across adapters and policy revisions must be preserved in the future persistent global registry. User approved reward controller, time-weighted staking and controlled exchange expansion; retain K2.4C after receipt consumption and custody reconciliation. Genesis total and common 30% contribution-funded incentive envelope unchanged. No live migration, payout, additional mint or production gate closure.

### K2.4B.3 — indexed revenue intake SDK recovery fixture (24.12.2026)

Base `b95e0acd29f8448ba958ab945cffc62ae7d899f5`. Actual Go-CI 51496699537 regular tests, vet and build completed success, independent snapshot/P2P jobs succeeded; repository-checks 51496699541 all four jobs success. Extended network/AI jobs still in progress at inspection. No formal gate closure.

Extract shared VerifyRevenueReceiptAuthorization from existing detached ReviewRevenueReceipt, preserving canonical policy/roster/amount/signature checks and global source-event identity. Existing bounded detached reviewer still reconciles all balances and rejects duplicate events. New SDK multistore test-only fixture uses separate global event keys and sequential journal records, one header of cumulative per-asset custody amounts, direct event lookup rather than historical scan on admission. Verify signatures and policy before transfer, move synthetic prefunded quote units, reconcile all custody balances, persist event pointer, signed journal and totals atomically in same cache. No new mint/bridge or actual SDK BankKeeper integration. Explicit recovery audit rechecks declared journal rows, signatures, sequence, event pointers and sums, bounded to 10000 entries; no scan at each admission. Global index namespace deliberately independent of policy hash; policy change itself not supported until explicit migration preserves and verifies all events. This diagnostic cannot authenticate a coherently replaced database or detect all undeclared orphan keys, and a missing index may bypass direct replay check until audit; authenticated state and production recovery checks remain mandatory.

New regression authored: four atomic failure paths (post-debit, missing credit, other asset mutation, journal failure), insufficient signatures, valid intake, cross-asset replay with fresh signatures, actual SDK multistore LevelDB restart, missing index and balance tampering, preserve journal during existing monetary V1-to-V2 fixture migration, distinct event after restart, bounded audit. No local execution claimed; pinned SDK CI pending. No new production module, automatic external admission or payout. Actual external finality, spendability, complete global event normalization, real bank custody and release linkage remain open. Next K2.4C.1 common matching budget; subsequent shared reward controller, time-weighted staking, exchange mandates and K2.5 recovery. Exact Genesis total and common 30% incentive envelope unchanged. No live migration or real assets.

### K2.4C.1 — shared pending Genesis matching review (24.12.2026)

Base `9f4cab5f131a2767de881e5f42fd5f6e0018da44`. Actual Go-CI 51497612249 job 159148184577 regular tests (including indexed revenue recovery fixture) and vet succeeded; build in progress at initial observation, independent snapshot/P2P jobs passed. Repository-checks 51497612174 three jobs completed success, Python pending. No new full workflow acceptance or formal gate closure.

Add bounded detached shared matching review, reusing existing planned v2 policy, signed Genesis staging reviewer, revenue custody validation and proportional LP planner. Independently accepted pool policy pins, common chain/Genesis/engine and budget, distinct pool IDs, LP denoms and named custody addresses, no LP denom aliasing a revenue asset. Existing AMM manifest uses six-decimal quote and USDC-like risk thresholds: only approved six-decimal quote routes are reviewed here, not BTC/ETH risk/price policy. Even for a six-decimal token, decimals alone do not prove stable value or issuer authenticity. Actual risk/price checks and pool account identity remain separate gates. Exact signed intent binds source event, target policy, quoted amount, minimum LP shares and prior pool snapshot; order separately signs base units. Validate entire supplied pending staging batch, one order per route (max 16), replay signatures/nonces against derived intermediate balances, compare complete final stage with supplied held balances, reject reused event/receipt/route or excess quote, check full recorded LP custody and exact proportional deposit. No incremental pool budget and no additional Genesis principal, no second liquidity cap: Genesis reservation remains 133029919700542365143803014 uinpi, additional capacity ceiling remains 14866970080299457634856196986 uinpi. This step does not verify actual subsequent validator funding or enforce a global live cap across all future funding paths.

This is a non-authorizing, intake-only batch planning review. The previous staging state still requires all staged principal held and revenue custody all net receipts held; no spending is allowed in this phase. Derived historical balances, detached receipt list and pool snapshot are not actual history or independent bank proofs. Host must authenticate exact complete persisted journal, policy pins, receipt evidence, current account and pool balances, price/risk, enforce LP locks, and atomically consume both staging and receipts in a future real BankKeeper settlement. Multiple batches cannot be treated as independently spendable; repeated review gives no authority. Partial receipts are not reusable within the batch; remainder stays held, no withdrawal logic added. Existing 30% incentive envelope, other vaults, genesis total, startup guard and all production permissions unchanged.

Actual isolated Go 1.23.2 suite 34/34 test functions and go vet passed with existing local Monetary source set (pre-refactor revenue reviewer; functions used here unchanged by the latest shared authorization extraction). New tested file blobs 72ed2de3a4bf197cbdc7f1ca7c3cdb10a808bf97 and 4cca31cbcfec0508e33c520e1ef07909ed8a8b8e; verify committed files against them. New test covers two valid signed routes and empty batch, twelve negative cases: omitted/replayed mandate, reused event/pool, changed amount/signatures, staged/retained balance drift, insufficient quote custody, freshly signed overbooking, aliased LP custody and incompatible precision. All synthetic amounts; no live orders or real assets. Full pinned SDK CI pending. Next K2.4C.2 global reward controller (one 30% funded envelope, per-program and per-pool allocations), C.3 time-weighted staking, C.4 controlled exchange mandates, K2.5 recovery. Real LP settlement/consumption and external finality remain open; do not mark production gates closed.

### K2.4C.2 — one funded global reward allocation controller (24.12.2026)

Base `2bff06fd000616b5fd51012908d8403e29575e0c`. Actual Go-CI 51498782620 regular tests, vet and build succeeded, independent snapshot/P2P and memo-network jobs succeeded; repository-checks 51498782768 completed success (4/4). Other extended network/AI jobs still running. No full production acceptance.

Add detached GlobalRewardPolicy and cumulative subledger of the existing LongTerm funded balance, not a second balance or mint. Bind to the exact VaultIncentivePolicy and independently accepted v2 pool policies; maximum 16 routes, distinct IDs, LP denoms and custody addresses, canonical policy-hash ordering, positive integer basis-point weights summing exactly 10000 within the ONE LP envelope. Native staking remains a single separate bucket; native plus LP rates cannot exceed 3000 bps of actual newly funded validator-vault contribution. Reuse ReviewVaultIncentiveFunding and its actual-bank-delta/cap checks once per ordinal, including zero and pre-start ordinals. Floor every program allocation; unused rounding remainder remains protected, not spendable or carried into another reward domain. Verify cumulative protected + native + LP amounts equal the original LongFunded, with cumulative per-domain and per-program upper bounds. Policy changes require separate migration; no claim/payout or arbitrary transfer method, no additional issuance, no new funding capacity. Current v2 six-decimal quote policy family only; this does not authenticate issuer or stable value or enable BTC/ETH markets. Actual pool eligibility, LP locking and funding provenance require independent enforcement. The 15/15 native/LP split and 60/40 pool weights in tests are synthetic examples, not approved production rates. Detached recovery proves arithmetic bounds only, not exact historic allocation or coherent state authenticity; persistent accepted funding history and atomic storage remain open. No withdrawals allowed by existing funding ledger.

Actual local isolated Go 1.23.2 suite 37/37 test functions passed (34 previous and 3 new); go vet passed. Test coverage includes exact 100-INPI block allocation, unchanged input state, zero reward and replay, attempted shift of protected principal, invalid weights, substituted policy, duplicate route, invalid funding delta, pre-start allocation and smallest-unit rounding. Local source set still uses pre-refactor revenue reviewer (revenuePin unchanged); no full SDK execution claimed. Tested new blobs 3431692686983ccfa2598c1a251281d62b5617ea and 5f4fbf934875434b0e7a12e9ab41789b51b9e83a (second includes comment-only correction after test). Verify committed blobs. Full pinned SDK CI pending. Exact Genesis target, 15B cap, hybrid and matching funding unchanged. Next C.3 time-weighted stake accounting and claim conservation, C.4 controlled exchange mandates, K2.5 recovery audit. No live migration, actual payout or production gate closure.

K2.4C.2 read-back correction: commit 52d41a48f20d5760b09be772008fb2c16c8b403f contained one extra argument in the small-reward regression call (transcription error found by independent Git blob hash comparison, not a reported CI failure). Restore the locally tested call without the duplicated validator argument. Expected corrected test blob 5f4fbf934875434b0e7a12e9ab41789b51b9e83a; production reviewer blob unchanged. Recheck new CI; no policy or state change.

### K2.4C.3 — prospective block-weighted staking accounting (24.12.2026)

Base `b9f2620a997e6c09b9319c969583c04e90a08fb1`. Actual Go-CI 51500468643 job 159157559369 regular Go tests succeeded; independent snapshot/P2P jobs succeeded. Vet in progress, build pending at first inspection; repository-checks 51500468657 three jobs success, Python in progress. No full CI acceptance.

New detached time-weighted reference review binds one native and every approved LP program to the existing global reward policy and exact denominations with distinct staking custody addresses (not protocol LP custody). Recomputes the existing global funding transition ONCE for all programs. The prior accepted positions share each funded ordinal increment in proportion to escrowed units, with exact integer floors; the new snapshot is eligible only for later ordinals. No retroactive accrual to new deposits, no reward when eligible stake is empty, no rounding carry to later entrants. Previously accrued amounts are retained after stake exit. Check canonical unique positions, matching previous positions, exact escrow aggregate, native supply and declared LP supply minus protocol-locked shares, per-program cumulative funded = accrued + unassigned. Unassigned funds remain in the original LongTerm balance, not a new budget or freely available balance. All errors return original three review states. No payout, stake transfer, claim execution, recycling of unassigned funds, new mint or extra funding. Existing 30% ceiling and policy unchanged.

This is a bounded reference calculation, not production staking: up to 4096 retained accounts per program, scans all accounts per ordinal. Production must implement scalable indexed/reward-per-share accounting with equivalent rounding semantics and independent review, authenticated ownership and bank/escrow snapshots, full-interval lock/eligibility enforcement, exclusion of protocol-locked LP, a minimum holding rule if selected, persistent history and atomic claim/withdrawal conservation. Snapshot equality does not prove continuous custody, correct account ownership, independently authenticated state, exact historic accrual or absence of all flash-loan behavior. No actual staking account registration, individual return guarantee, payout authorization or approved production addresses. Test weights and positions synthetic only. CEX/DEX expansion remains C.4.

Actual local isolated Go 1.23.2 TestTimeWeightedProspectiveAndConservation passed, complete isolated suite (38 test functions) and go vet ./... passed. Tested original global reward blobs 3431692686983ccfa2598c1a251281d62b5617ea and 5f4fbf934875434b0e7a12e9ab41789b51b9e83a; local dependency set inherited from previous isolated tests (pre-refactor revenue reviewer, same revenuePin). New exact tested blobs 16e1f7fba0f6c1c34909f17c0f28ec9d4d3b2594 and 62e39c092cfa441447259b2bed352cae009b6089. Test exercises three positive funded ordinals with native plus two LP programs, late entrant, exiting staker, no eligible stake, zero reward, replay, and six invalid transitions (previous position substituted, duplicate owner, escrow mismatch, protocol lock coverage, funding mismatch, inconsistent accrued state). Full pinned SDK CI pending. No formal gate closure. No live migration or actual assets.

### K2.4C.4 — bounded exchange expansion reservation review (24.12.2026)

Base `f3b251c70ceb64046ff651fac29f3b4c554050e1`. Both complete workflows confirmed success: Go-CI 51501473925 (6/6 jobs) and repository-checks 51501472334 (4/4 jobs), including regular Go tests, vet, build, disposable network, snapshot recovery, P2P sync and AI/protobuf checks. CI is not production acceptance.

New detached ExchangeMandatePolicy binds exact global reward policy, independent roster, positive protected reserve floor, cumulative ceiling, per-order limit, start ordinal and up to 16 distinct sorted DEX/CEX venue identities with separate destination, counterdenom, agreement digest and venue ceiling. Mandates commit policy hash, venue, evidence hash, positive base units, sequential nonce and <=100 ordinal validity span; verify canonical Ed25519 quorum with existing roster semantics. Complete bounded reservation journal rejects reused evidence hash, replay, unknown venue, changed signatures, per-venue and aggregate overbooking, and reduction below protected reserve floor. Uses existing validateGlobalReward and ValidateLiquidityFundingRecovery against the original LongTerm no-withdrawal bank ledger. Only Protected may be reserved; not native/LP rewards, hybrid, matching or Genesis reserves. Expired accepted mandates remain reserved; no cancellation, spend, transfer, new capacity or automatic listing. No actual venue or destination chosen; synthetic test policy values only. This is arithmetic reservation review, not proof of contract, finality, actual counterassets, legal/compliance approval, 20k/50k pilot gates, true timelock, market eligibility or custody. Existing activation gates remain separate. No per-block full journal scan proposed for production; 1024 diagnostic bound. Historical funding at admission, authenticated snapshots, indexed persistent consumption, complete account alias checks against all live roles, actual cancellation and atomic settlement must be implemented independently. No rollback/replay protection against a replaced detached state. No real assets or production release.

Authored regression covers two venue reservations, valid quorum, duplicate evidence/nonce, premature order, wrong venue, venue cap, protected floor, changed signed units, duplicate/insufficient signatures, bank coverage, destination alias, expiration not recycling capacity and zero-reward advancement. Full pinned SDK CI pending; no local test execution claimed in this turn. Exact Genesis total, 15B cap and common 30% incentive ceiling unchanged. Next K2.5A recovery and cross-ledger conservation; K2.5B evidence-based audit, then K3 only after checking current CI and documenting remaining production gates.

### K2.5A.1 — cross-ledger monetary checkpoint reconciliation (24.12.2026)

Base `400a6076f25f4a9f9f0a77caab232092154a468e`. Actual Go-CI 51510757718 job 159191337883 regular Go tests (including exchange reservations), vet and build passed; independent snapshot recovery and P2P sync jobs passed. Repository-checks 51510757644 completed success (4/4). Other extended Go jobs running at inspection. No production acceptance.

New detached MonetaryRecoveryPolicy binds existing global reward, time-stake and exchange policy pins, four independently designated funding accounts, and checks distinct custody/venue addresses across the included domains. Reuse ReviewExchangeReservations (which validates global reward and original no-withdrawal funding recovery), timeStakeSnapshot and ReviewLiquidityLPCoverage. Verify exact planned Genesis total, cumulative scheduled gross and regular burns at the same ordinal, external burn arithmetic, bank supply, cumulative vault funding upper bound from validator emission (5%, conservative aggregate rounding), native staking escrow plus named funding balances <= actual supply, per-program accrued + unassigned = funded, exact LP supply/locked amount consistency and position coverage. Exchange reservations remain a subset of Protected; staking entitlements are not additional bank balances. Canonical domain-separated checkpoint digest binds policy and complete supplied snapshot. This is a bounded current-state review, not historical replay, bank proof, complete account inventory, independent external burn proof or lock enforcement. Remaining native supply is unaccounted by these selected roles, not necessarily free or spendable. Genesis custody/matching/revenue and actual pool base/quote balances are not yet integrated in this checkpoint; next K2.5A.2 extends reconciliation to those domains and authenticated state/history. No mint, transfer, payout, migration, production wiring or formal gate closure.

Authored regression: exact planned Genesis + first funded ordinal, deterministic digest, 11 altered cross-ledger states (gross, regular/external burn, supply, ordinal, capacity, reward, stake, LP, exchange, combined account coverage), two cross-domain aliases and consistent external burn reducing net without reopening gross. Synthetic data only. Full pinned SDK CI pending; no local test execution claimed in this turn. Exact Genesis target, 15B cap and global 30% incentive ceiling unchanged.

### K2.5A.2 — combined pending Genesis/revenue/matching checkpoint (24.12.2026)

Base `44421b3021af1336833015b151f8f3f9eaff69c5`. Actual Go-CI 51511527376 job 159193848740 ordinary tests, vet and build passed; independent snapshot recovery and P2P sync jobs passed. Repository-checks 51511527430 3/4 completed success, Python still running at inspection. No production acceptance.

Extend the previous monetary checkpoint using existing Genesis allocation, reconstructed signed staging policy and shared matching review, not a second funding ledger. Bind allocation/release/revenue/core pins and ordered pool account identities. Reject cross-domain aliases across current funding, stake, exchange destination, LP custody, revenue custody, pool and historical Genesis addresses (conservative layout restriction). Count current matching + restricted + staging exactly once, actual observed pool base reserves once, native funding and native stake from prior review. Historical bonded/other balances are not treated as current balances. For each quote denom, sum admitted custody plus all listed pool reserves against a separately supplied same-checkpoint supply. Verify actual pool bank observations against the LP snapshot; pending signed pool snapshot must still match current pool or require new authorization. Reject duplicate receipt digest and reuse existing batch replay, cap and quorum checks. Full digest commits the policy and combined supplied checkpoint. Six-decimal quote only. This is a detached, pending-unspent matching review, not real bank proof, complete inventory, historical replay, finality, bridge or LP settlement. No withdrawal or cancellation allowed; a stale pending order is rejected, not silently replaced or freed. All snapshots, policy pins and addresses require independent authentication. No production activation.

Authored combined test reuses prior exact planned Genesis monetary checkpoint, synthetic funded receipt, one signed pending staging order, two pool reserves, exact combined supply arithmetic, seven altered snapshots and cross-domain alias rejection. New SDK CI pending; no local execution claimed. Existing 30% incentive envelope, Genesis total and 15B cap unchanged. Next K2.5B evidence-based audit, including explicit remaining real BankKeeper/production gates before K3. No live migration or real assets.

### K2.5B — Monetary consolidation audit, first pass (24.12.2026)

Audit basis `10a1b520753d37f3d5de5610ea3f03872e0441a5`. Actual Go-CI 51512292543 job 159196337352 failed in Run Go tests; the log identifies TestMonetaryRecoveryCrossLedger at monetary_recovery_review_test.go:70, "full recovery account alias". Vet and build were skipped on this revision. Repository-checks 51512292632 completed success (4/4). Native SDK snapshot 159196337500, P2P sync 159196337086 and memo fixture 159196337427 completed success; regular network and AI jobs in progress at inspection. Previous revision 44421b3 ordinary tests, vet and build passed; full earlier staking revision f3b251c had both workflows green. Do NOT infer full suite success for the current revision.

Root cause in the new synthetic combined recovery test: strings.Repeat("11",20) equals strings.Repeat("1",40), the native stake escrow address. Use "12" repeated twenty times instead; retain production alias rejection unchanged. Add explicit negative regression with the exact failing alias, including assertion that the test truly recreates the collision. No accounting or policy change. Corrected test authored; fresh CI required. K2.5B remains pending until corrected ordinary tests, vet and build and all relevant CI jobs are confirmed. Do not start K3 with red CI.

#### Evidence matrix and remaining activation gates

| Domain | Evidence in current code / previous green CI | Remaining production requirement |
|---|---|---|
| Emission and burns | Exact Project, 18-decimal native monetary keeper, cap exhaustion and burn passport/settlement regressions | Complete runtime mint/burn path coverage, actual historical receipt authenticity, independent supply certification |
| Genesis | Exact planned 133029919700542365143803014 uinpi; allocation manifest, typed SDK custody review | Actual approved allocation, enforced no-mint custody, full Genesis validation/export/import, independent release certificate; native_release_genesis.go still rejects detached custody accounts |
| Validator Growth Vault | 5% of validator 45% allocation; conservative 15B cumulative capacity; funding and bank-delta fixtures | Real registered account transfers, atomic settlement and persistence; default-off approval |
| Revenue | Signed net receipt, BTC conditional inclusion, ETH/EIP-1559 and ERC-20 conditional inclusion, indexed SDK fixture | Independent external finality, spendability, issuer/asset identities, authentic source event normalization, real BankKeeper, replay-safe policy changes |
| Matching and AMM | Shared pending matching, proportional deposit, LP custody checks, existing isolated signed liquidity tests | Actual atomic quote consumption and LP transfer/mint/burn, cross-pool accounting, real quote coverage and BTC/ETH-specific risk units |
| Reward controller | 30% maximum of NEW funded Growth Vault additions; native and LP program allocation; time-weighted reference accounting | Authenticated continuous stake custody, indexed scalable accrual, persistent claims and real transfers, no double entitlement |
| Exchange | Signed reservations limited to protected principal; reserve floor and venue limits | Actual agreements, compliance, separate authenticated custody, release/cancellation lifecycle, independent approval; no guaranteed listing |
| Recovery | Combined pending-unspent checkpoint and cross-account alias rejection | Independently authenticated complete checkpoint at same height, real historical replay, consumed receipts, post-settlement recovery, independently verified AppHash; fresh combined regression pending |

Preserve all approved ideas: exact Genesis, 100B gross cap (burns never reopen), provisional 100M matching ceiling, 15B global liquidity cap, funded 70/20/10 split with up to 30 percentage points of LongTerm redirected to shared native/LP rewards (40/30/20/10 at maximum), adaptive risk tiers and protected budgets, time-weighted staking, exchange mandates, BTC/ETH/USDC revenue adapters and separate creator credit rules. No user-approved individual venue/pool allocation, live payout or migration. No new idea IDs, no formal production checkboxes closed. Existing F1–F6 and H1–H10 remain release blockers until evidenced. Current recovery reviewer is not a complete historical certificate; a hash of supplied snapshots is not an independent state proof. K2 completion means candidate/review scope only, never Mainnet authorization.

Next: verify corrected CI and then close K2.5B candidate review with recorded evidence; K3.1 authenticated citizen registration, K3.2 funded creator registry, K3.3 native tokenfactory, K3.4 lifecycle/replay and K3.5 credit integration. Reuse existing keeper and policy files; architecture deny guard remains closed until isolated signer/SDK state/bank/recovery evidence and separate activation approval. K4/K5 remain responsible for actual AMM/vault/reward settlement and persistent global budgets. No live migration, actual asset movement or production gate closure.

### K2.5B — regular candidate acceptance and K3 entry gate (24.12.2026)

Evidence pinned to `a6e8830e7e7766ba32ce5866a72ff82f8aa3002d`. Actual Go-CI 51513545253 job 159200427944: Run Go tests, Run go vet and Build all Go packages completed success after the recovery fixture correction. This includes the combined monetary recovery positive case and the explicit native stake escrow alias regression. Repository-checks 51513545161 completed success (4/4). Go-CI independent P2P sync 159200427549, memo network 159200427818 and SDK snapshot recovery 159200427951 completed success. At the second inspection three jobs remained in progress: 159200427843 disposable regular-msg network, 159200427860 AI candidate/protobuf, 159200427944 extended native client integration. Regular K2 candidate acceptance confirmed; final K2 package exit remains conditional on all remaining relevant jobs finishing successfully. Do not mark full CI or F1–F6/H1–H10 production gates closed. New documentation-only commit does not change compiled candidate code. No live migration or activation.

K3 entry inventory (read from this exact revision, not a new implementation):
- chain/x/citizen/lock/lock.go: deterministic 1000-whole-unit model, continuous 365-day eligibility, release/relock resets maturity.
- chain/x/citizen/escrow/keeper.go: existing test-only per-owner derived vault and reverse binding; Deposit() currently uses SDK DefaultBondDenom and 1000 BASE units, NOT native 1000 INPI. Observe records deposit before debit and relies on surrounding cache; Eligible checks mature history and present coverage; Release uses authenticated caller contract and local cache.
- chain/app/citizen_bank_test.go and citizen_messages_test.go: actual signed SDK fixture deposit, claim and release, ante/rollback/replay/recovery coverage; custom messages are test-only, absent in chaind. Reuse these instead of creating parallel ownership stores.
- chain/x/creator/store/funded.go and projects.go: existing funded claim/SDK authorization and active-project token authority, repeat escrow checks; retain one active project, existing claim-window rules, 30-day project review candidate, fixed Genesis provenance, no Humanity/social score mint authority.
- chain/x/tokenfactory/keeper: existing isolated registry and mint/burn policy; no production permission or registered message activation. K3 requires actual authenticated message path and bank permission review, not merely another detached model.

Ordered next work (no new idea IDs, no new approved economic parameters):
1. K3.1A: pin native Citizen unit contract in isolated tests. For the existing 1000 whole-INPI study, exact conversion = 1000000000000000000000 uinpi; 365 * 86400 seconds of continuous chain-time eligibility. Do not reinterpret existing 1000 stake test balances. Confirm canonical owner, chain identity, dedicated vault address/denom, reverse-index collision rejection, exact source debit/vault credit/refund and rollback. Test no eligibility on unsolicited transfer, one-second-short maturity, refund/relock, corrupted history, and recovery. No real deposit or activation. Exact production lock/fee decisions remain separate.
2. K3.1B: extend real signed disposable SDK Msg tests with native-denom isolation, foreign signer, wrong chain, replay, multiple messages, underfunding and restart. Keep current ordinary and native startup deny guards; test-only account/store/routes until separately approved.
3. K3.2: bind creator project registration/management to current authenticated funded owner, immutable slot/Genesis root, one active project, agreed review delays, exact operation receipt, atomic state transition; no parallel authority.
4. K3.3–K3.4: isolated authenticated TokenFactory registration, actual SDK mint/burn/transfer lifecycle with approved test-only module permissions, gross cap and irreversible close, denomination collision, failed transaction rollback and restart. Native INPI supply must remain unchanged.
5. K3.5: integrate existing creator credit policy only after the funded creator-reward receipt path exists. Eligibility after 365 days; 7 percentage points of personal 13-point allocation while debt remains (6 principal, 1 liquidity, 6 retained), bounded by remaining debt and integer rounding; no extra issuance, no other creator charged. Preserve all earlier credit collateral/budget/approval conditions.

K4/K5 carry forward real AMM, revenue, staking and exchange atomic settlement and shared budget gates; K6 wallet/explorer; K7 independent validation/release. Preserve exact planned Genesis 133029919700542365143803014 uinpi, 100B lifetime gross cap, 15B liquidity capacity, 30% maximum of new growth-vault funding for incentives. No live assets, production account changes, or permission activation. K3 source changes await the K2 extended CI gate.

### K2 final candidate acceptance / K3.1A native Citizen fixture (24.12.2026)

Both K2 workflows on a6e8830 completed success: Go-CI 51513545253 six of six jobs, repository-checks 51513545161 four of four. Documentation follow-up ae7c7a9 also both workflows completed success (51514528013, 51514528077). K2 candidate development gate closed, NOT production release. F1–F6 and H1–H10 still require their independent evidence and explicit activation. Preserve all agreed economic ideas, including exact Genesis, 100B gross cap, 15B liquidity capacity, maximum 30% of new funded Growth Vault additions for shared rewards, time-weighted staking, exchange mandates and personal creator credit.

K3.1A extends the existing escrow.Keeper with explicit isolated native fixture profile (separate store citizen_native_fixture and deterministic vault namespace); original legacy default fixture API and existing 1000 base-unit tests unchanged. Exact 1000 whole INPI = 10^21 uinpi; use 18-decimal SDK coin, never uint64 for bank amounts. Reuse lock.Replay for whole-unit eligibility only. New native history checks length, chronology, historical refund maturity and bounded diagnostic 4096 events; exact owner/vault delta, preservation of excess balance and supply checked before commit. Profile bound to expected chain and initialized dedicated store; reverse binding checked before every operation. Explicit deposit/refund in SDK cache with private transfer permit; no automatic native deposit recognition. Native fixture send restriction conservatively denies all unrelated 32-byte sender addresses and direct self-vault sends; not a production bank policy. No Msg registration, real signer authorization, actual chain-time progression or global bank-path protection asserted. Calls require externally authenticated owner; next K3.1B integrates signed disposable transactions, policy bound message routing and committed restart. Existing Creator release/claim restrictions must remain integrated before any activation.

Actual local Go1.23.2 executed native.go/native_test.go against exact original lock.go blob 8a6d2d0244606bfa521d4258c788ae3028cf2e41: 2/2 functions passed, go vet passed. Tested new pure blobs ff2091c2d0699777d74eeb9db2247fe2a84dda7f and 33e848b3c34eebba3b17e6ac1aac3ae556df7729. Race test not confirmed this turn. SDK BankKeeper fixture authored: actual existing SDK bank genesis coins in isolated ordinary app, synthetic native denomination, excess donation without entitlement, direct send rejection, underfunding/wrong chain, injected error after actual bank send, duplicate lock, maturity, corrupted binding, exact refund and unchanged supply, re-lock and no publication of parent cache. No new SDK execution claimed until CI. Test is an unpublished future-time cache, not signed transaction, committed 365-day history, or native release node. No live migration, actual funds, changed production permissions or production gate closure.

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

### SC — deployable and composable smart-contract platform (24.12.2026)

Owner explicitly requires deployable addressable contracts/programs, interaction across distinct contract addresses, event readers and application integration comparable in usability to Ethereum and Solana. This is a mandatory platform goal alongside K3, not permission to change the live chain. Existing native modules, Pyramid provenance, Citizen and Creator/TokenFactory, one CometBFT consensus, 18-decimal uinpi, 100B lifetime gross cap and existing K2 policies remain the source of authority. No parallel native supply or unconstrained mint precompile.

Source inventory at `668aedcc2788ad27c05da064b47cd75de4988418`: SDK v0.55.2, CometBFT v0.40.1, ibc-go/v11 v11.2.0, Go 1.26.11. Existing offchain/revenueevm checks external receipts relative to pinned anchors; it is NOT an EVM execution engine. No installed EVM/WASM/SVM runtime identified in app wiring. Existing chain/scripts/event_index.py maintains a derived SDK event journal with attribute hashes, not searchable Ethereum contract event payloads. Previous portfolio candidate: Go-CI 51575180859 ordinary tests, vet and build succeeded, memo network, P2P and SDK snapshot jobs succeeded; repository-checks 51575180918 completed success (4/4). Other extended jobs still running. No production gate closed.

Runtime strategy (candidate selection, not final runtime approval):
- SC.1 (parallel design after K3.2B.2a, continue K3.2B.2b before changing authoritative project indexes): evaluate upstream Cosmos EVM compatible release family for the exact pinned SDK/Comet/IBC/Go dependency set, security advisories, deterministic gas and state commitments; pin source/build and run disposable builds. Official https://github.com/cosmos/evm/releases describes SDK v0.55 adaptations and 18-decimal gas requirements; exact compatible version and all transitive dependencies NOT yet certified. No dependency or production module change in this batch.
- SC.2: disposable EVM-only candidate profile with real Solidity deployment, chain-specific numeric EVM chain ID, wallet signatures (including replay protection), contract bytecode/code hash, persistent storage, gas and transaction fee accounting, SDK BankKeeper-backed native value; no extra native ledger or supply. Prove successful and reverted calls, creation and CREATE2 collision handling, cross-contract call, nested revert, reentrancy, out-of-gas, resource bounds, block/restart determinism, native bank balance and total supply invariants. Test one actual deployable factory plus two separately deployed counter/registry contracts and a token interaction, not merely a simulated address. Keep existing production profile deny boundary.
- SC.3: contract registry references (chain genesis/chain ID, runtime, canonical address, immutable deployment tx and code hash, versioned ABI, project ID, controller, upgrade history). Distinguish original Creator, current controller and contract-level authority. A project may own many addresses; a contract may be associated with a project without granting any native mint right. Verify actual code existence on an independently trusted state, deployment receipt and address; contract metadata alone is not ownership evidence. No fake deployments.
- SC.4: standard EVM JSON-RPC endpoint eth_chainId, eth_getCode, eth_getBalance, eth_call, eth_estimateGas, eth_sendRawTransaction, eth_getTransactionReceipt, eth_getLogs, block/transaction APIs and subscriptions; test MetaMask/Hardhat/ethers and signer/fee/revert semantics. RPC compatibility must be tested, not inferred from importing a library.
- SC.5: reuse existing event journal, add separate contract-event index namespace and persistent cursor with address/topic/height/transaction queries, ABI decoding pinned to code version, bounded pagination, idempotent backfill and restart, failed tx/no event authority, canonical block identity, quarantine conflicting logs/reorgs. Derived events never alter consensus or trigger financial action without independently verified proof/approval. SDK native event adapter and EVM logs kept typed and separate; future Solana program ID, instruction index and CPI logs separate.
- SC.6: expose explicit least-privilege precompiles/message interfaces to existing Creator, TokenFactory, Pyramid, AMM and Vault modules only after atomic SDK+VM rollback, capability checks and denomination/supply invariants; no arbitrary store access, mint authority or AI/network calls in consensus. Native modules remain the sole owners of their state. Cross-contract application assets can use distinct ERC20 supplies; native representations require explicit one-to-one backing and no duplicate issuance. Prove success and failure across two contract addresses and native keeper calls.
- SC.7: CosmWasm Rust/JSON-schema candidate if upstream compatible, not required for first EVM slice; https://github.com/CosmWasm/wasmd/blob/main/INTEGRATION.md. Solana UX analogy is not sBPF binary compatibility: actual SVM/loader, separate account ownership, PDAs and CPI require a separate security/runtime study or external Solana adapter; https://solana.com/developers/docs/core/programs and https://solana.com/developers/docs/core/cpi. Do not promise existing Solana programs run natively. External bridge finality/custody gates remain independent.
- SC.8: deterministic independent multi-validator execution, full restart/export/import/upgrade, security audit, release/activation approval and no regression of F1–F6/H1–H10.

This batch adds chain/scripts/contract_event_reader.py: functional offline reader of canonical lowercase EVM JSON-RPC receipt observations plus independently supplied expected chain/genesis/block/tx/index identity, exact log emitter and topic0 filtering, stable domain-separated event ID based on chain/genesis/transaction/receipt-local log ordinal, content digest including block and full log. Validate all logs before filtering; reject removed logs, mismatched identities, failed receipt with logs, nonconsecutive observed global log indices, noncanonical data/topics, malformed JSON and bounded oversized inputs. Different block after reorg keeps event ID and changes content hash; future persistent consumer must quarantine conflict and verify canonical state. This is not inclusion verification, an RPC collector, actual contract execution, ABI decoding, finality or settlement authorization; all proof/authority flags false. Independent chain identity remains a host input, not something proven by receipt JSON. Existing event journal unchanged. Local Python tests 6/6 passed and py_compile passed; exact tested file blob hashes 856688c2cdd7423c1e8d1aae1fce2699f9f4afbb and 706f8dbc765a51e2c090319e3df8f9207c30bf3e; CI command added. Guard now explicitly rejects unapproved wasm, svm, feemarket and erc20 wiring across inspected surfaces, in addition to evm; new Go negative cases authored, CI pending. No exhaustive runtime/store census implied.

K3.2B.2b remains the next Creator task: persistent V3 transition, independent launch history and public origin without fabricated claim, additional Citizen launches, signed lifecycle and tokenfactory authority. Contract deployment and economic launch entitlement are distinct. A generic deployed contract must not bypass public launch policy for native Creator rewards or credit; no restriction on arbitrary contract creation is implicitly approved yet. No runtime activated, no live migration, no actual funds, no new emission. No formal checkboxes closed or duplicate idea IDs created.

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


#### SC.1b — full pinned manifest inventory (24.12.2026, static evidence only)

Baseline `b3082e3d689ba8888985f897d31357982de8278b`. A concurrent main update already added the K3.2B.2c signed multi-project and legacy archive regression candidate; do not duplicate that work. Prior b294ed0 CI completed 10/10; for 52d69b2, repository-checks completed 4/4 and Go-CI 51599152551 had 5/6 successful jobs, isolated AI/Pyramid checks still running at last inspection. New b3082e3 runs 51602058449 and 51602058510 initially in progress. This documentation-only batch does not assert their final results.

Compared full `chain/go.mod` blob 27b289cfe69006a0425556c795aa2ea8ccfd76bc and pinned cosmos/evm revision 1c66b7619e68d300c69127c7db9697f4ace9eee9 go.mod blob 97ae0ec1561867c32f6ca1fc5eea1a456a7c5272. Parsed direct and indirect require blocks by module path: chain 326 entries, EVM 368, intersection 322, 100 shared version mismatches, 4 chain-only, 46 EVM-only. This is a declared manifest comparison, not resolved MVS graph, vulnerability scan or compile evidence.

| Replacement path | Chain | Pinned EVM |
|---|---|---|
| github.com/bytedance/sonic | v1.15.4 | absent |
| github.com/libp2p/go-libp2p | v0.50.0 | absent |
| github.com/quic-go/webtransport-go | v0.13.0 | absent |
| github.com/syndtr/goleveldb | v1.0.1-0.20210819022825-2ae1ddf74ef7 | identical |
| github.com/99designs/keyring | absent | github.com/cosmos/keyring v1.2.0 |
| github.com/ethereum/go-ethereum | absent | github.com/cosmos/go-ethereum v1.17.2-cosmos-0 |
| github.com/gin-gonic/gin | absent | v1.9.1 |
| github.com/tidwall/btree | absent | github.com/cosmos/btree v0.0.0-20250924232609-2c6195d95951 |

Additional shared require differences: grpc v1.84.0 / v1.85.1; quic-go v0.62.0 / v0.60.0; webtransport-go v0.13.0 / v0.11.1; sonic v1.15.1 / v1.15.5 (chain replacement v1.15.4); confix v0.2.0-rc.4 / v0.1.2. Resolve and review all replacements explicitly in a disposable separate module; never silently inherit or remove existing chain pins.

SC.1b acceptance sequence (existing requirement, no new IDs):
1. Pin exact native and EVM source revisions and Go toolchain; use disposable working directory, no existing node home, no production dependency edits, no runtime registration.
2. Resolve module graph and effective replacements; capture go.mod, go.sum, module graph, toolchain and build environment hashes; reject unreviewed drift. Compare reproducible candidate build outputs under equivalent environments.
3. Run upstream and native regression suites, especially P2P/state sync, IBC, bank/denom precision, gas and state commitments; inspect all failures. Native supply and state invariants must remain unchanged before SC.2 integration can begin.

No changes to chain/go.mod, no EVM build or dependency download performed in this batch, no runtime activation or release approval. SC.1b remains open. Next native priority: confirm exact latest CI, then K3.2B.3 public non-claim origin and authenticated atomic first launch, followed by K3.2B.4 current funded Citizen additional registrations. Preserve existing F/H, K2, L/LV, CA and SC gates. No live migration, actual funds, new mint or production permissions.


### Contract Studio — generational runtime compatibility (24.12.2026)

Owner-approved direction: keep INPINITY programmable and maintainable through successive SDK, CometBFT, EVM and Solidity releases; provide an easy Remix-like INPINITY Contract Studio with AI assistance. This is a refinement of H9.1–H9.7 and SC.1–SC.8, not a second upgrade protocol or new formal gate numbering. Names below are working product names. Baseline `6347fe5b9ff03618bc308ee3d70962cc09298d81`. EVM remains an isolated candidate; this specification does not activate it.

**A. Generational Runtime (H9.1–H9.7, SC.1/2/6/8).** Extend the existing SDK x/upgrade, StoreLoader, module version map and governed release/Cosmovisor pipeline. Each release manifest must pin source revision, binary hash, dependency graph, runtime implementation, supported EVM hard-fork schedule, activation height/time as required by the runtime, schema and precompile ABI/capability versions, gas/fee rules, chain identity and migration handler identity. Distinguish application release, EVM fork, state-schema, compiler and contract ABI versions. Consensus-visible runtime transitions must be deterministic and coordinated, never chosen by clients, AI or auto-downloaded plugins. Review upstream releases and advisories automatically if desired, but activation requires explicit human governance/operations approval and evidence. Prefer compatible protocol upgrades; incompatible changes require explicit decision and transition evidence, not an implicit hard fork.

Extend the same-chain digital twin: start actual old binary on disposable state, deploy factory and two interacting contracts, seed native balances and contract storage, emit logs, snapshot; upgrade at a fixed approved height using a pinned new binary and version map. Verify preserved contract addresses/code hashes unless explicitly authorized, storage, nonces, ERC20/NFT state, balances, allowances, native supply, vault and outstanding liabilities, Pyramid provenance, registry history, IBC state and receipt/log access. Compare deterministic outputs across independently administered validators on the same release; replay historical execution using its applicable fork rules and verify historical commitments. AppHash may legitimately change with schema/commitment changes: reconcile semantic state and independently reproduce the new AppHash rather than require equality to the old root. Exercise wrong binary/hash/height, partial migration, duplicate migration, insufficient disk, delayed validators, snapshot restore, bounded migration cost, invalid old state, new/old RPC clients and precompile compatibility. No destructive reset or finalized history rollback; before activation abort safely, after finalization use coordinated forward correction. Never create a second INPI issuance path.

Separate chain runtime upgrades from application contract upgrades: immutable contracts remain immutable; optional explicit proxy/implementation upgrades need storage-layout compatibility, authorization, initializer/reinitializer guards, code/ABI history, user-visible governance and rollback/forward correction semantics. No automatic rewriting of deployed user bytecode. Changes in EVM opcodes or gas behavior can affect old contracts; test compatibility and document exceptions rather than promise universal backward compatibility. Archive compiler artifacts, historical ABI, fork schedule, verified release binaries and receipts. No arbitrary parallel EVM ledgers or per-contract selection of consensus fork. Optional CosmWasm/SVM remain SC.7 research.

**B. Contract Studio (SC.2–SC.5, SC.8).** Browser-first editor/workspace with Solidity files, pinned imports, project manifest, versioned compiler selection and supported evmVersion detection from trusted release metadata. Three explicit environments: local disposable simulation, INPINITY testnet, eventually separately approved mainnet. Simulation is non-authoritative; match actual active INPINITY fork/fee/precompile behavior in a later integration test. Compile with pinned solc artifact hashes and exact settings, export standard JSON input/output, ABI, bytecode, source maps, storage layout, optimizer settings and source/dependency hashes. Warn/block unsupported compiler target, incompatible artifacts, wrong chain/genesis, unknown runtime and stale simulation before sending. Standard wallet JSON-RPC and external user signing; no custody of private keys or seed phrases. Transaction preview includes chain ID, recipient or creation, calldata, value, gas/fee estimates, spender/allowance and simulation outcomes. Explicit consent for writes, separate from read-only calls.

Deploy & Run: contract factory, constructor form, attach verified address/ABI, auto-generate read/write function forms, multiple addresses per project, event reader and explorer links, cross-contract call graph, transaction trace and revert debugger, reproducible artifact/source verification. Keep immutable deployment and upgrade metadata distinct from current code/ABI; event decoding uses code version at block height. No fabricated confirmations; trust only verified receipts with correct chain identity. External Remix/Hardhat/Foundry compatibility via standard RPC remains a goal, not a completed test. Generic deployments remain distinct from Creator economic launch eligibility and do not confer native token rights. First project draft does not require Citizen; no change to K2, first-launch admission, or credit policy. Suggested UX: beginner wizard + advanced developer mode; export ordinary Solidity/ABI/Hardhat-compatible artifacts to avoid lock-in.

**C. AI assistance (SC.2–SC.6, H9).** Natural-language contract scaffolds, explanations, compiler error diagnosis, test generation, static analysis and upgrade/storage-layout diff recommendations; show exact diffs and findings, never assert security solely from AI output. Sandbox untrusted source/imports and builds, no secret access, no autonomous signing/deploy/upgrade or vault/mint/governance authority, no AI calls in consensus. Users review generated code, approve changes and sign transactions themselves. Security tools and independently reviewed audited templates remain separate from AI suggestions. Rate limits and dependency allowlists for remote build services; no unreviewed code execution in privileged host.

**Ordered delivery using existing gates:** (1) SC.1b isolated pinned build; H9 release/version capability contract; (2) SC.2 working runtime, factory and interacting contracts; (3) SC.3/4 minimal Studio editor/compiler/ABI forms + wallet/RPC in disposable/test environment; (4) SC.5 events, traces, verification and AI-assisted tests; (5) H9/SC.8 actual old/new binary upgrade drill with legacy contracts and independent validators before release; (6) SC.6 native precompiles only after authorization, gas and rollback proofs. Prepare version manifests and migration boundaries from the first runtime implementation, not after launch. Do not block native Creator K3.2B.3–K3.4 on speculative UI. All F/H/K2/L/LV/CA/SC requirements remain open as previously tracked. No dependency changes, runtime implementation, live migration, funds, new mint or production activation in this documentation batch.

References: https://docs.cosmos.network/evm/latest/documentation/overview ; https://remix-ide.readthedocs.io/en/latest/run.html ; https://remix-ide.readthedocs.io/en/latest/compile.html ; https://remix-ide.readthedocs.io/en/latest/debugger.html ; https://docs.soliditylang.org/en/latest/using-the-compiler.html . These describe upstream capabilities, not proof of INPINITY compatibility.


### K3.2B.3a — typed launch origin candidate (24.12.2026)

Base `15efe7f7d0f9c9cb7496c9cff896219f3ed4f118`. At last pre-write inspection b3082e3 repository jobs 4/4 successful; its Go-CI 51602058510 had 4/6 successful jobs, regular build/test/vet and AI checks still running. Current docs-only baseline 15efe7f Go-CI 51603345845 and repository-checks 51603345957 still in progress. No unresolved failure observed, but no complete latest CI acceptance. This batch adds a standalone, unregistered pure policy candidate only, not a new function on the signed/native runtime path.

Three related improvements: (1) explicit public versus Pyramid origin with mutually exclusive fields, no fabricated slot/root for a public draft; (2) domain-separated deterministic SHA-256 pin over original owner, project, chain ID, independently pinned network genesis digest and exact provenance time/height/transaction/message positions; (3) compare against independently rebuilt expected origin, reject cross-owner, project, network and provenance substitution. Files `chain/x/creator/policy/launch_origin.go` and `launch_origin_test.go`. The network genesis hash is distinct from Pyramid asset root; the adapter must define and independently obtain a stable canonical network genesis identity. Public Slot=0 means absent, not a claim. Pyramid slots retain the existing 1..1,000,000 range. Chain ID syntax and nonzero canonical lowercase digest checks are candidate format constraints, not new public network policy. No actual evidence, signature, approval, funding, timestamp/finality or claim validation occurs in the pure policy; digest matching alone is not proof. No persisted state, no new registry, no authority or state migration. Existing Creator and TokenFactory code unchanged.

Executed isolated local file-list test using Go 1.23.2 linux/amd64: `GO111MODULE=off go test -v launch_origin.go launch_origin_test.go` PASS (TestLaunchOriginSeparation, positive public and Pyramid identities, eight substitution cases, eleven invalid public/identity cases, two out-of-range slot cases and absent Pyramid root). This is a standard-library-only test, not repository Go 1.26.11 SDK/CI evidence. Fresh exact commit CI required.

Next: reconstruct origin from existing authenticated ProjectDraft and claim receipt (never user-supplied digest), bind exact launch terms/denom and independently authenticated own-funding/approval references, then atomically promote draft and register using existing creator and TokenFactory state in one SDK cache, count committed registrations via existing history and prevent duplicate or retired identity re-use. First self-funded launch remains candidate without Citizen; additional launches require actual current escrow qualification. Keep legacy Pyramid record encoding and authority paths compatible until explicit versioned migration. No grant of native INPI mint authority, funding, credit, subsidy or rewards. No production route, live migration, actual funds, new emission or formal gate closure. H9/SC generational runtime/Studio work and all K2 rules remain unchanged.


### K3.2B.3b — origin reconstruction and exact launch intent (24.12.2026)

Owner approved Project Genesis Passport, Launch Intent Protection and Migration-Safe Project Identity. Reuse the existing Creator store, claim history and factory policy; no parallel registry, passport scoring authority or new requirement IDs. Baseline `aa0f5663eb82265a87f66440b6aae01078aa5d24`. Confirmed b3082e3 signed multi-project reference Go-CI 51602058510 6/6 and repository-checks 51602058449 4/4 success. Baseline aa0f566 repository-checks 51604285185 4/4; Go-CI 51604285271 four successes, Go build/test/vet and AI checks still running at last inspection. No known failed job in this inspection; full latest CI remains pending. New files are isolated, unregistered candidate reads and pure policy; no change to existing signed or native registration path.

1. Project Genesis Passport: `Store.ReviewProjectOrigin` reconstructs public origin from validated original wallet-scoped draft and Pyramid origin from original bound project and claim journal, not current controller. Reject foreign identity, missing origin, future source height and stale context. Public root and slot absent; Pyramid root uses existing AssetRoot. The host independently provides canonical network genesis hash and trusted chain context. Existing legacy claim evidence does not independently authenticate chain/genesis; no inclusion/finality proof or new authority implied. Read-only result, not a persisted new passport or launch.
2. Launch Intent Protection: separate domain-separated terms and intent pins. Exact origin, denom/subdenom, gross cap, decimals, operation reference and expiry height bind terms; funding and approval references bind intent. Reuse existing TokenFactory ValidateRecord on zero-supply record, no fabricated claim. Separate terms digest avoids circular approval hash. Matching rejects changed terms/evidence and outside-height use; does not itself verify evidence, authenticate signer or consume operation. Host must reconstruct expected intent from independently verified funding/approval bound to terms digest, enforce actual lifetime history/current Citizen coverage and consume operation in same SDK cache as registration.
3. Migration-Safe Identity: no persisted encoding changes or current-controller dependency. Added SDK fixture regression for public/Pyramid distinct same-name namespaces, owner/context rejection, V2->portfolio->V3 transition, archive, exact export/import, stable original fingerprints and no read mutation. Future public promotion and versioned factory record integration must preserve origin pin across H9 upgrades; real cryptographic state proof and native signed public registration remain open.

New files: `chain/x/creator/policy/launch_intent.go`, `launch_intent_test.go`, `chain/x/creator/store/launch_origin.go`, `launch_origin_test.go`. Authored tests, full exact-commit CI required; no local execution claimed in this commit. No live migration, actual funds, new mint, production registration or formal gate closure. No change to first self-funded launch candidate, additional Citizen qualification, separate credit/reward budgets, H9/SC or K2. Next bind independently authorized approval/funding evidence and implement atomic draft promotion plus existing TokenFactory registration, including replay/duplicate prevention and historical count consumption. Keep public generic EVM deployment distinct from economic launch.


### K3.2B.3c — signed evidence review and CI correction (24.12.2026)

Owner approved Single-Use Launch Authorization, Funding Provenance Guard and Unified Project Identity. Baseline `0cf52729ca5a1128ba4c69e0d42d1cc79e54e47f`. P0 correction first: repository-checks 51606566928 success; Go-CI 51606566929 job 159508052423 failed in Run Go tests, specifically TestProjectOriginSurvivesPortfolioMigrationAndArchive line 21, "invalid draft request". Pinned SDK v0.55.2 types/context.go confirms NewContext initializes txIndex/msgIndex to -1. Explicit fixture WithTxIndex(3).WithMsgIndex(1) and provenance assertions now supplied; do not weaken StartProjectFromSDK authentication/context checks. This is a source-based fix, not yet a passed rerun.

Funding Provenance Guard: new `chain/x/creator/store/launch_evidence.go` and test. Domain-separated signed statements bind stable underlying reference, exact terms pin, role and observed height; enforce separate configured reviewer identities distinct from owner, key/address binding, signature verification, exact references and observation/expiry bounds. Reuse SDK secp256k1 and existing intent; no private keys in keeper. These are signed reviewer attestations, NOT actual settlement, finality, source ownership or proof of funding. Host config must come from an approved authority, never the caller; actual bank/finality checks and canonical stable reference derivation remain mandatory. No production trust policy or reviewer appointments decided. Authored tests for valid signatures, wrong reviewer, role/terms/height substitutions, foreign key, changed signature, stale/future evidence and repeat read. No local execution claimed.

Single-Use Launch Authorization (approved, not complete): reuse existing TokenFactory operation receipt uniqueness and historical registration count, not a second launch ledger. Future versioned registration receipt must also retain exact origin/terms pins, stable funding allocation identity and approval reference; validate uniqueness across all existing registrations before consuming in same outer SDK cache as Creator promotion and actual factory registration. Legacy records without these fields retain encoding/history; cannot infer previously consumed evidence from missing data. Before enabling new public path, define canonical funding allocation identity (network, finalized tx/output or SDK transfer allocation, asset, source, amount, purpose) from independently verified state; ensure stable across re-signing, revisions and migrations. Split allocations only if explicitly backed and non-overlapping; no double counting or reliance on an arbitrary digest. Same operation/evidence cannot be re-used after archive, rotation, close, restart or upgrade. Failed transaction consumes neither funding reference nor launch count. Current signed review is deliberately repeatable/read-only; real single-use enforcement and actual registration still open.

Unified Project Identity (approved, design refinement): use existing immutable LaunchOriginPin as provenance link in Creator and future versioned factory receipt, EVM contract association, NFT metadata, explorer and AI read models. Store canonical network identity and source position, keep controller and artifact versions separate. Do not equate public draft with approved launch or grant native mint rights from EVM/NFT association. Existing H9/SC migration rules preserve pins and historical code/ABI references. No new identity registry, no new requirement IDs, no changes to K2 or production policy.

Next after fresh CI: verify fixed migration regression; define independently verified funding/approval source ports and exact versioned consumption in existing registration state, then atomic public draft promotion and factory registration with authenticated signer, real bank/escrow context, duplicate/rollback/recovery tests. First independently approved self-funded launch remains candidate without Citizen; additional registered launches require actual current Citizen qualification. No live migration, actual funds, new mint, production activation or formal gate closure.


### K3.2B.3d — CI repair and atomic recovery boundary (24.12.2026)

Owner approved Atomic Commit Guard, Launch Recovery Proof and Project Compatibility Manifest. Base `a52a419a2f18d6eb5019ac0b68afeb7178a75b22`. P0 first: repository-checks 51608061671 4/4 success, Go-CI 51608061696 2/6 success and four failures. All four failed job logs (159513086559, 159513087121, 159513087145, 159513087212) identify the same build error: launch_evidence.go redeclared evidenceDigest already defined as a regexp in controls.go. Fix by reusing existing regexp via uniquely named validLaunchEvidenceDigest helper; preserve strict nonzero lowercase hex semantics. No changes to existing objection checks, signatures, or admission logic. Prior migration regression still needs execution after this compiler fix. Do not claim green CI until the exact new revision completes.

Atomic Commit Guard / Launch Recovery Proof: add TestFactoryOuterLaunchCacheAndRecovery to the existing TokenFactory fixture. Stage registration in caller's SDK CacheContext; observe record/receipt inside, discard outer cache and verify absence in parent, retry same operation, explicitly publish, verify one lifetime registration, commit and reopen disk, verify exact history, reject same operation and same denom with new operation, recheck additional launch denial without Citizen, preserve zero token supply. Authored regression only, no local execution claimed. This checks existing claim-linked fixture cache/receipt composition, NOT public draft promotion, real bank-backed funding, or stable allocation consumption. No existing keeper state/schema/authority changes in this batch.

Approved next atomic transition: trusted signer and canonical original origin; reconstruct terms and independently verify signed approval and actual funding allocation from authoritative state; reject consumed operation, allocation, approval, project or denom against existing authoritative registry/receipt history; recheck current Citizen eligibility only as required for additional launches; stage all Creator/Bank/TokenFactory mutations in one outer SDK cache, reconcile zero initial supply and all native balance/claim invariants, validate post-state, publish once. Failures must not consume evidence or counts. No external I/O or callbacks with irreversible effects in consensus. Legacy registrations must remain readable and counted; new versioned records must not silently downgrade. Recovery uses the existing receipt and registry state plus independently trusted committed AppHash/height, not a second ledger or a digest alone. Exercise late-stage failures after each write, replay after archive/rotation/mint-close, disk reopen, snapshot restore and H9 versioned migration before activation.

Project Compatibility Manifest (approved design, not implemented): a canonical versioned read-model manifest keyed by immutable LaunchOriginPin, chain ID and independently pinned network genesis identity. Native registration link: exact denom, immutable cap/precision, registration operation and authoritative record/schema version. Contract links: runtime namespace, actual network identity, canonical contract address/program ID, verified deployment transaction and height, original code hash, versioned implementation/code hash and ABI digest, compiler artifact/settings digest, supported runtime/fork/capability profile, explicit upgrade lineage with effective height. Multiple contract addresses per project permitted. Distinguish current release compatibility from immutable identity; append historical artifact revisions, do not overwrite original provenance. Keep native supply, generic contract association, external chain evidence and funding admission independent. Derive from existing authoritative Creator, factory and future SC.3/SC.5 registries; no competing state owner, automatic authority, unverified contract deployment or mandatory EVM requirement for native-only projects. Contract Studio consumes this read model; H9 upgrades compare stable origin and historic manifest references, not expect all runtime version fields to stay unchanged.

P0 gate remains full new Go-CI and repository checks, then actual independently authenticated funding/approval source ports and versioned consumption in existing factory registration state, atomic signed public first launch, K3.2B.4 additional Citizen launches, K3.3/4 native TokenFactory/Pitrone. SC.1b isolated EVM build and H9 runtime foundation remain parallel priorities. All approved K2/F/H/L/LV/CA/SC requirements unchanged, no new formal IDs, no gate closures. No live migration, actual funds, new mint or production activation.


### K3.2B.3e — allocation identity and offline compatibility graph (24.12.2026)

Owner approved Canonical Funding Allocation, Migration Compatibility Matrix and Deployment Dependency Graph. Baseline `6ed147e4ab85a7294bd7805cd2dc2552f8eb4e3d`. Pre-write CI 51609756803 snapshot recovery and P2P state sync successful; remaining jobs and repository-checks not fully accepted at inspection. No production path change while this gate remains open.

Canonical Funding Allocation: pure candidate `chain/x/creator/policy/launch_funding_allocation.go` defines stable native transfer consumption key (domain + chain ID/genesis + tx hash/message index/transfer index), excluding project, amount, reviewer signature and interpretation to prevent re-attestation from creating a different key. Review checks exact independently reconstructed transfer, owner source, distinct approved destination, native uinpi, height bounds, exact FundingRef and positive canonical integer amount against host-provided approved minimum. Deliberately only whole native transfer, no splitting, external asset support or economic threshold chosen. Transfer index must be derived from authoritative execution semantics, not an arbitrary log ordinal; real proof of successful finalized transfer, spendable own funds, approved destination/minimum, non-overlap and durable consumption in existing factory history still required. No bank writes, no mint, no public registration. Tests authored for stable key, changed interpretation, different transfer/network, future or insufficient transfer and invalid amounts.

Migration Compatibility Matrix / Deployment Dependency Graph: new offline `chain/scripts/project_compatibility.py` with unit tests; reuse existing contract_event_reader canonical JSON digest/require. Compare independently pinned before/after declarations with same immutable origin and network genesis. Validate bounded unique components, native/contract/NFT/runtime/ABI types, exact artifact/interface pins and dependency references; classify changed, added, removed or unchanged declarations. Reverse traversal computes transitive affected components on union of old/new edges including removed dependencies and cycles. This is a conservative impact report, not actual ABI/storage-layout verification, discovered live dependencies, proven runtime compatibility or deployment authority. Inputs must later derive from authoritative Creator/factory and SC registry/evidence, not a second registry; explicit review required even if declarations unchanged. No actual upgrade scheduled. Tests authored for cycles, transitive impact, changes, foreign identities, duplicate/dangling references and wrong pins. No local execution claimed; full CI required.

Next P0: confirm exact latest CI, fix any failures before progressing state writes; implement actual authoritative native funding source, reviewer policy and single-use consumption in same existing factory receipt/cache as public draft promotion and signed registration, retain legacy records. Continue K3.2B.4 and K3.3/4; SC.1b build, H9 upgrade drills and Contract Studio remain parallel. No live migration, actual funds, new mint, new formal IDs or gate closure. No change to K2/F/H/L/LV/CA/SC requirements.


#### K3.2B.3e follow-up — pinned cache iterator exhaustion (24.12.2026)

During this batch, prior Go-CI 51609756803 job 159518845072 completed with failure: TestFactoryOuterLaunchCacheAndRecovery line 90 returned "invalid cacheMergeIterator". The previous duplicate digest compiler error is no longer present in that job. Inspected exact upstream tag `store/v2.0.0` file `store/cachekv/internal/mergeiterator.go` (https://github.com/cosmos/cosmos-sdk/blob/store/v2.0.0/store/cachekv/internal/mergeiterator.go): Error explicitly returns that text whenever Valid is false, even on ordinary exhaustion. The SDK merge iterator does not expose a distinct typed EOF or underlying completeness proof. Existing bounded isolated ReviewLaunchHistory scan now recognizes only that exact exhausted-state diagnostic, while other returned errors and unknown keys, missing/duplicate records, inconsistent receipts and capacity bounds remain rejected. Existing outer-cache regression retained unchanged. This narrow pinned-version workaround is NOT a production-grade complete-history proof and must be revisited on SDK upgrade; before admission uses it, require a bounded authoritative index with explicit completeness/atomicity invariants or upstream iterator contract correction. No local execution claimed. Exact new commit CI pending; no state writes or launch activation in this fix.


### K3.2B.3f — multichain project identity and runtime capability foundation (24.12.2026)

Owner approved multichain compatibility. Exact baseline `8766218e3aeec780e484e27d5f4723a0bc0d7b24`: Go-CI 51610633406 all six jobs success, repository-checks 51610633438 all four jobs success. This includes prior origin/intent/evidence/allocation and outer-cache regression changes; no production admission or EVM runtime proof inferred.

Implement offline versioned project compatibility V2 in `chain/scripts/project_multichain.py` and unit tests, reusing existing V1 dependency traversal and contract-event canonical JSON digest. V1 input/report semantics retained; no migration of persisted chain state. One immutable native Creator origin pin and network, with multiple declared network profiles. Network identity domain binds runtime family + canonical chain reference + independently pinned genesis hash; versions/capability declarations do not change the network identity. Candidate Cosmos SDK chain references, EVM decimal chain IDs (including Ethereum/Base/INPINITY EVM when real identities are known), and Solana full base58 genesis reference verified against its normalized 32-byte genesis bytes. No live network identities assumed from names. Internal namespace, not claimed CAIP compliance. EVM addresses and Solana account/program/mint locators validated in their own formats; duplicate deployable locator on same network rejected, identical address on distinct EVM networks allowed. Separate scoped component identity, code/artifact/interface pins and runtime version/capability declaration. Capability profiles are read-only candidate declarations, never permission or actual runtime detection. Project home/origin remains native; external projects may associate through future authenticated owner and deployment proof, no automatic account linking by identical address.

Cross-network dependencies must be explicitly external-observation or bridge-route with a pinned evidence reference. Ordinary local edges cannot cross network boundaries. Reverse impact traversal includes old/new network profiles, component additions/removals/locator/interface changes, changed route evidence and cyclic dependencies. Genesis change is a distinct network removal/addition, not a transparent migration. Tests authored for native+two EVM+Solana fixture, address isolation, profile changes, transitive impact, explicit routes, malformed locators, wrong capability, duplicate/dangling identities and wrong pins. All flags for network authentication, actual runtime capabilities, execution, external finality, compatibility, settlement and upgrade authorization remain false. No RPC, signing, production registration or local execution claim. Fresh CI required.

SC/H9 multichain policy: one canonical INPINITY Creator identity, multiple independently authenticated deployment/account associations (chain domain + genesis + locator + deployment transaction/height + code/interface and version lineage). Ethereum-compatible adapters can reuse JSON-RPC/event reader only after chain-specific identity/finality verification. Solana uses versioned transaction, instruction/inner-instruction position, program ID and IDL/account layout; not EVM ABI or EVM log semantics. Cosmos IBC remains separate authenticated client/channel/packet evidence, existing supply coverage retained. Future Bitcoin witness association remains read-only and existing witness path unchanged. Native/EVM access on same app may eventually share a bank settlement source, but namespaces do not imply balance duplication. Never count an external token balance, receipt, bridge message, same address or AI assertion as native funding or Citizen qualification. Cross-chain ownership requires separate authenticated wallet proof; cross-chain fund settlement requires explicit approved bridge/custody/finality/asset-conservation policy. No external funding enabled by this format; native uinpi allocation remains canonical and separate.

Remaining P0: authoritative bounded native registration index/completeness and atomic durable funding consumption (existing factory receipt/Creator state, not a new independent registry); actual authenticated native funding settlement and signed public launch, K3.2B.4 additional Citizen, K3.3/4 TokenFactory/Pitrone. Parallel SC.1b actual isolated EVM build and H9 runtime profile evidence, SC.3/5 live EVM/Solana observation adapters later, no autonomous deployments. Do not let multichain scope delay native launch. No changes to F/H/K2/L/LV/CA/SC gates, no formal gate closed, no actual funds, new mint, live migration or production activation.


### K3.2B.3g — indexed native registration fixture (24.12.2026)

Continue native P0 after multichain foundation commit `cd62f7652850c2419cdc3947ef9082406a124ffc`. Last fully green reference 8766218 Go-CI 6/6 and repository 4/4; intermediate multichain CI 51617721034/51617721038 pending at inspection. Add explicit version-1 derived registration index within existing isolated TokenFactory KV store (not independent ownership authority), `launch_index.go`, `launch_index_test.go`. Preserve existing legacy record/receipt encoding and legacy fixture mode. Index stores sorted denom, original register operation and domain-separated immutable charter/receipt pin. Marker + canonical encoding, exact chain, diagnostic 4096-entry bound; existing record and receipt reads validate entries, uniqueness of project/operation and original immutable charter fields. No current status or mint/burn/close data can erase past registration.

Explicit host fixture transition `ReviewLaunchIndexSource` / `InstallLaunchIndex` checks source digest, exact height, existing validated namespace, no repeat, and reconciliation before atomic publish. Host must independently trust committed state; source pin is not consensus proof. Existing `Register` in indexed mode now stages derived index entry in same SDK cache as existing record and receipt via save, with legacy behavior when not installed. Indexed history no longer relies on cache iterator for normal reads; `AuditLaunchIndex` still uses existing bounded full scan to reconcile completeness in migration/recovery. Marker/index mismatch, invalid entries, corruption and missing references rejected. Coordinated raw state replacement or a valid but omitted index entry cannot be detected from indexed point reads alone; explicit independent full reconciliation and trusted state commitment required. No claim of production-grade scalable index: full-list validation per registration is O(n), fixture capacity not product quota, future gas-bounded owner/operation/allocation point indexes and completeness proof needed. No new registered module, schema migration in live network or authority bypass. Existing claim-linked Register still does not apply public launch admission or verify/consume funding; legacy additional registration path remains unchanged, ReviewNextLaunch still review only.

Authored regression for nonempty legacy migration, wrong height/pin and duplicate migration, exact historical state, outer cache discard/retry, second registration append, mint closure preserving pin, disk commit/reopen, current Citizen review, missing marker/record/receipt/index and independently shortened index detected by full audit. No local execution claimed. Fresh exact CI required. Next P0: verify index test, implement actual native funding settlement and durable single-use allocation/approval identity within versioned factory receipt and same Creator/Bank/Factory cache; signed public launch and additional Citizen admission. All prior H9/SC multichain policies unchanged. No production activation, actual funds, new mint, live migration or formal gate closure.


### K3.2B.3h — funding consumption in existing registration receipts (24.12.2026)

Baseline `c176b1f0418258b0807e0fb3cb395a041d4f2d4a`. Pre-write repository-checks 51618229460 all four jobs success; Go-CI 51618229478 snapshot and P2P successes, other jobs pending. Last fully accepted reference 8766218 (10/10). Keep this change isolated and do not activate any production message or public authority.

Added `launch_funding_receipt.go` and regression. Optional versioned Funding evidence on original register Receipt only (omitempty preserves legacy JSON field ordering and absent-field bytes; existing immutable index entry pin includes receipt). Source port is unexported, host-injected, read-only; independently supplies original origin/terms, allocation, destination/minimum and reviewer policy/attestations by operation, not by accepting a caller's intent as verified. No actual source implementation beyond synthetic test. Candidate must match exact independently supplied terms, owner and existing claim-linked authority; signed attestations and native allocation checked at registration height, funding observation cannot predate transfer. Existing actual factory Register internals shared; no new public origin authority, no fake slot or bank movement. Historical receipt checks use registration height, not current expiry. Recheck lifetime history/current Citizen in the guarded path. Require installed and reconciled derived index; duplicate funding/approval reference across all funded registrations rejected by indexed validation and atomic append, including re-signed new terms. Legacy receipt without evidence remains legacy, not inferred consumed allocation. Legacy Register remains separate unchanged fixture admission and can bypass this new candidate path; do not enable either in production. Index/receipt deletion together in a funded database cannot silently fall back to legacy scan as long as funded receipts remain present. Independent committed state trust remains necessary.

Three connected improvements: (1) immutable versioned funding receipt preserving original transfer and reviewer references in the existing factory journal; (2) single-use reference checks in same cache as existing registration/receipt/index, verify before and after publication; (3) recovery revalidates original terms/signatures at historical height and rejects missing index. Authored tests for wrong terms/actor/missing source, late metadata collision, discarded outer cache/retry, exact persisted receipt, reused allocation and approval despite new signatures, Citizen denial for distinct additional launch, mint closure, disk restart/expiry and marker deletion. Synthetic authority/bank/source only; no local execution claimed. Exact latest CI required. Source must later independently verify real successful committed native transfer, canonical execution position and approved minimum/destination/authority history; no actual transfer proof or funds moved here. Full reconciliation/linear index remains bounded fixture diagnostic, not scalable consensus path. Public draft promotion, signed message and real bank-backed admission, production index gas/invariants, SC.1b EVM build and H9 gates remain open. No live migration, actual funds, new mint or formal gate closure. Existing K2/F/H/L/LV/CA/SC requirements unchanged.


### K3.2B.3i — multichain evidence and ownership candidates (24.12.2026)

Owner approved Multichain Ownership Passport, Universal Transaction Evidence and Versioned Runtime Adapters. Baseline `82a2236f05630bca4829b895f4858f4711c7524a`. Funding Guard repository-checks 51619202304 all four jobs success; Go-CI 51619202263 snapshot/recovery, P2P and memo jobs success, regular/AI/full Go pending at pre-write inspection. Index and multichain full Go acceptance also still pending. Last fully accepted 8766218 (10/10). Keep this parallel batch read-only/unregistered; actual native funding and public admission remain P0.

Ownership Passport: `chain/x/creator/store/wallet_link.go` and regression implement detached exact dual native SDK secp256k1 + external Solana Ed25519 signature review, same domain-separated canonical challenge binds original project origin, target family/genesis/account, host nonce, issued/expiry height. Solana public key/genesis normalized to canonical 32-byte hex for this proof; display/transport base58 conversion and wallet UX later. Independent expected challenge and trusted native origin/network required; expiry bounded to 1000 native blocks as fixture anti-staleness, not production policy. No stored association, no durable nonce consumption, no ownership rotation/revocation or signed SDK route. Proof deliberately repeatable until actual atomic link persistence; cannot grant funding, Citizen, mint or deployment rights. EVM ownership remains separate, must specify wallet-compatible EIP-712/EIP-1271 or other explicitly approved signature semantics and verify actual address/chain/domain, not reuse native secp address derivation. No EVM verification claimed.

Universal Transaction Evidence / Versioned Runtime Adapters: `chain/scripts/transaction_evidence.py` and tests reuse existing network identity/capability declarations and EVM full receipt parser. Exact version allowlist, family/capability match, independent detached observation pin, separate stable identity and report digest. Four candidate formats: Cosmos message/event position; Ethereum-compatible receipt-local log position (retain legacy event ID mapping, no second economic identity); Solana signature and outer/inner instruction position (normalized detached observations, no raw RPC transaction decoder); IBC source network/port/channel/sequence independent of relay transaction (requires future authoritative source route evidence). Stable position identity excludes adapter version, runtime version, block placement and payload; changing those changes the observation/report pin, not underlying reference. Distinct networks remain distinct even at same address. Existing native funding allocation ID remains unchanged and is the only candidate funding consumption key; no mapping from generic evidence to economic settlement. All proof/finality/authority flags remain false. Profile declarations are not runtime detection or authenticated capability proof. Adapter version upgrades must preserve identity semantics or require explicit migration mappings. No RPC, external transactions or deployment. Authored Go/Python tests for signature/context substitutions and expiry, namespace/position/revision differences, invalid adapter or capability, explicit packet identity and reused existing EVM reader with rejected foreign network/removed log. No local execution claimed; full CI required.

Remaining P0: resolve any fresh CI failures; implement authoritative successful native bank transfer observation with committed execution and canonical transfer position, independent reviewer policy, actual public-origin registry/charter authority and signed atomic registration. Existing funded claim-only fixture is not public entry. Scalable point index, Citizen additional launch proof, K3.3/4 native TokenFactory/Pitrone, isolated SC.1b EVM build and H9 runtime migration remain open. No new formal IDs, no production enablement, no live migration, actual funds or mint. All K2/F/H/L/LV/CA/SC requirements unchanged.


### K3.2B.3j — multichain event routing, finality boundary and interaction graph (24.12.2026)

Owner approved Multichain Event Router, Finality Intelligence Layer and Project Interaction Graph. Baseline `ea5ed48da58630356ffa4d6f43763e7f5ac413f5`. Pre-write Funding Guard 82a2236 repository checks 4/4; native regular/memo, snapshot and P2P jobs passed (Go-CI 51619202263), full Go and AI jobs pending. Wallet/evidence commit ea5ed48 CI 51620575733 snapshot and P2P passed, other Go jobs pending; repository 51620575679 three successes and Python pending at inspection. Last fully accepted reference remains 8766218. No new production state changes while exact full CI is pending.

Add `chain/scripts/multichain_event_router.py` and unittest regression. Reuse multichain manifest validation and existing transaction-evidence normalization, no alternative network IDs or economic receipt IDs. Bounded detached batch (1024 observation rows, max 16 component and 16 account associations per row) independently pinned with manifest and trust-profile declarations. Deduplicate identical reports by stable evidence ID and revision digest; keep all divergent variants rather than overwrite or select a winner. Divergence does not prove a fork. Explicit component/account associations constrained to the observation network, account format checked per family, roles are declarations not authenticated signers/ownership. Graph combines declared manifest dependencies and event associations, scoped component/account/event nodes and revision references. No new persistent store, RPC or actual decoded interaction graph claimed.

Finality Intelligence candidate: validate independently pinned per-network checkpoint/profile declarations with explicit CometBFT, Ethereum PoS, EVM rollup or Solana model. Compare observed height and block hash to checkpoint, report unconfigured, above checkpoint, ancestry required, declared match or declared conflict. Even exact match is NOT finality, inclusion, execution, or a trusted checkpoint proof. Required chain-specific verifier work exposed; rollup settlement distinct from Ethereum L1 consensus, IBC requires source commitment/counterparty client/packet lifecycle. Reuse existing witness/finality paths for future proofs; no verifier enabled by this layer and no caller-supplied verified flags accepted. All authority/proof flags false. The graph does not infer economic transfers, ownership, contract calls or bridges from supplied associations. Existing native funding allocation/receipt authority stays separate and unchanged.

Authored Python tests: idempotence, preservation of conflicting observations, graph edge dedup, exact checkpoint match not finality, before/after checkpoint, missing profile, foreign component/adapter/model, invalid account, modified input pin and forged verification flag. No local execution claimed in commit; exact CI required. Runtime adapters remain read-only/offline. Remaining P0 still actual authoritative native bank funding source and public-origin registration, signed admission, gas-bounded index and additional Citizen tests. SC.1b actual EVM build and H9 migration remain open; event routing must not delay native launch. No new formal IDs, no gates closed, no live migration, actual funds, new mint or production activation.


### K3.2B.3k — studio workflow rehearsal, risk review and Python CI coverage (24.12.2026)

Owner approved Smart Contract Interaction Simulator, Multichain Risk Intelligence and Visual Contract Composer. Base `f82b378584e73b356c086328f80fdff1c27f441f`. Funding Guard 82a2236 Go-CI 51619202263 regular/memo, snapshot and P2P passed; Go build/test/vet and AI pending at inspection. Native index c176b1f Go build/test/vet passed, AI pending. Event router f82b378 repository 51621408703 all 4 jobs passed, Go pending. Important correction: inspected `.github/workflows/ci.yml` and found explicit Python test discovery patterns, not broad discovery of chain/scripts. Prior green repository jobs do NOT establish that the newly authored project compatibility, multichain, transaction evidence and event router tests actually ran. Add explicit fail-on-error test invocations for test_project_compatibility.py, test_project_multichain.py, test_transaction_evidence.py, test_multichain_event_router.py and test_contract_composer.py in existing python-checks workflow. No local execution claimed. Fresh exact commit CI required; avoid declaring these modules accepted before their named tests pass.

New offline `chain/scripts/contract_composer.py` and regression: pinned workflow DAG over existing multichain component IDs, exact interface/input pins, read or hypothetical-call modes only, required declared read capabilities per network, bounded 256 steps / 16 parents, declared dependency edges, deterministic topological ordering and rejection of cycles in executable plans (manifest dependency cycles remain allowed). Scenario outcomes separately pinned to exact plan; supplied fixture success/revert/unavailable, blocked downstream and cross-network barrier results. Cross-network dependencies explicitly non-atomic and always block downstream rehearsal until a separate verified protocol is designed. No actual ABI encoding, VM bytecode execution, transaction simulation, rollback proof, gas calculation or real execution prediction. Composer returns nodes/edges for future visual UI, not implemented graphical editor. Risk report reuses existing event router, preserves divergent observations and finality requirements, flags network boundaries and blocked/reverted fixture steps; even all-success fixture never establishes risk-free, finality, atomicity or authorization. No new store or wallet permission. Authored tests for deterministic order, failure propagation, network barriers, rejected malformed/foreign/cyclic plans and event risks; CI explicit inclusion.

P0 remains actual native successful bank transfer evidence, public-origin charter/registration and signed atomic admission, not more unregistered economic features. Freeze additional production state changes until outstanding full Go CI confirmed and correct failures first. SC.1b actual EVM build and H9 migration remain parallel; later replace rehearsal with independently verified sandbox traces and ABI/IDL/compiler artifacts, real VM simulation, explicit user review and wallet signing. No automatic AI deployment or settlement; all authority flags false. No live migration, actual funds, new mint, new formal IDs or gate closure. Existing K2/F/H/L/LV/CA/SC requirements unchanged.


### K3.2B.3l — bank-backed public draft funding observation (24.12.2026)

Owner approved refocus on native launch P0. Baseline `626ac8bc151976abbd178304ff4c257c323097a2`. Repository CI 51622294264 passed 4/4; inspected Python job 159560876456 logs and confirmed all 16 named tests across the five newly included suites actually executed and passed (2 compatibility, 4 multichain, 3 evidence, 3 router, 4 composer). Funding Guard 82a2236 Go-CI 51619202263 Go build/test/vet and four native network/recovery jobs passed, AI still pending at inspection; index c176b1f fully 10/10 accepted. Exact latest Go CI still pending. This change remains entirely in the existing unregistered Creator fixture and test-only App message descriptor; no chaind routes or live migration.

New `chain/x/creator/store/draft_funding.go`: dedicated authenticated native transfer via trusted BankKeeper port in SDK Finalize execution mode, exact wallet-scoped public draft origin, independent host chain/genesis/destination/minimum, derive tx hash from actual SDK TxBytes plus MsgIndex and fixed single TransferIndex=0, canonical native amount, source debit/destination credit and unchanged supply checks. Record and bank transfer use one SDK cache; subsequent message failure must roll both back. Existing Creator Genesis/projectData optional DraftFunding records with version marker, canonical sorted allocation ID, source/draft/position/time/network validation and legacy absent-field compatibility. Read `ReviewDraftFunding` from trusted committed context at later height, exact origin/config; not cryptographic inclusion proof, no approval or consumption granted. No raw RPC event or ordinary balance difference treated as proof; unrelated bank send does not create draft evidence. Host config in test uses synthetic amount 100 base units and peer recipient, SHA-256 of exact fixture AppStateBytes (fixture network identity only, no production genesis format or economic threshold chosen). No public charter, fee/custody policy, refund or spend right inferred.

Added test-only MsgFundCreatorDraft to existing citizen fixture descriptor after original response index (all old descriptors preserved), handler disabled unless explicit trusted callback installed; no production message registration. New signed App test exercises actual BankKeeper with synthetic genesis balances, wrong signer, insufficient balance, below fixture minimum, later-message rollback, success, actual signed tx hash and position, same-height rejection, replay, foreign owner/genesis, ordinary MsgSend not evidence, snapshot reopen and original Pyramid genesis equivalence, unchanged native supply and zero project token supply. Test authored, not locally executed, exact CI required. Source remains partial: no durable public launch consumption integrated yet, no approval policy/actual production destination, custody/refund, independent committed state authentication or gas bounds. Next: use this recorded native observation in existing funded receipt source; add explicit public origin charter and state version (never fabricated slot), integrate approved authority and signed atomic registration with existing factory index and current Citizen additional-launch check. Verify complete latest CI and fix failures before next state integration. SC.1b and H9 remain parallel. No live migration, actual funds, new mint, production activation or formal gate closure.


### K3.2B.3m — public charter and factory admission review (24.12.2026)

Base `6263feb02d6a1419dc33ecc95cde99012c30f8ae`. Pre-write CI 51623451190 snapshot/P2P passed, full Go, native networks and AI still pending; repository 51623451219 three jobs success, Python pending. Previous 626ac8b Python named tests 16/16 and repository 4/4 confirmed; full Funding Guard 82a2236 10/10 accepted. No claim that bank-funded signed App test has yet run successfully. While exact CI is pending, add read-only integration, not new public registration writes.

1. `chain/x/creator/store/public_charter.go`: explicit public origin zero-supply charter review reconstructed from original wallet draft + dedicated recorded native BankKeeper transfer via ReviewDraftFunding. Match exact origin/terms/funding ID, later-height source, signed independent reviewer attestations, funding observation not before transfer, canonical factory record validation. Check existing global bound project name, live/unbound and retired denomination namespace (including historical archive) without creating another registry. Keep existing V3 Pyramid claim/slot checks unchanged. Public origin has no claim; no artificial slot, no fabricated CreatorView ClaimOwner. Trusted host configuration and authenticated context still required, not detached consensus proof.
2. `chain/x/tokenfactory/keeper/public_launch_review.go`: read-only composition of above with existing factory replay, bank metadata/supply/module balance collision checks, installed reconciled launch index, globally used funding/approval refs and project namespace, existing actual lifetime registration count/current Citizen review. Reuses existing receipt payload type as candidate only; claim-only persisted receipt validator remains unchanged and MUST NOT be bypassed. No registration count/evidence consumed, no mint or bank write. Exact checks must be repeated in one future outer SDK cache.
3. Extend existing signed native funding App regression: mount isolated factory store (no mint permission installed), explicitly install empty pinned index in fixture, review actual recorded bank transfer with separately signed synthetic reviewer attestations, first launch without Citizen, mutated terms/owner/early or missing signatures/expiry rejection, repeated review no state/receipt/count changes, snapshot recovery of identical review. New Creator namespace regression for unbound and archived collisions. Authored tests, no local execution claimed; full CI required.

Next implementation boundary: versioned unified Creator charter representation explicitly discriminates Public/Pyramid origins; public origin derives from validated draft and original dedicated allocation, not registry.Slot=0 as implicit sentinel. Existing directory/history/portfolio and retired namespace must reconcile both origins, preserve legacy bytes/read semantics and never apply Pyramid wait/slot archive indexing to public projects. Versioned factory state/receipt pin must explicitly bind public origin and the corresponding Creator charter, retain legacy claim path, fail closed for public mint until lifecycle/authority policy tested. In one outer SDK cache: re-run ReviewPublicLaunch, promote draft with exact original provenance, register zero supply through existing factory record/receipt/index, validate cross-store consistency, publish once. Failed stage discards all registration changes and leaves prior funding transfer untouched (its future custody/refund policy is still open). Signed launch/replay/rollback/recovery, current Citizen additional launch, bounded gas and complete index proof before production. No new authority or live migration, actual funds, new mint, production activation or formal gate closure. No unrelated studio feature work. H9/SC.1b remains parallel after P0 stabilization.


### K3.2B.3n — unified origin portfolio V4 migration preview (24.12.2026)

Base `7d49203b712d13b17876b14a81aff623b7e2f79c`. Pre-write CI 51623451190 four native network/recovery jobs passed, full Go and AI still running; 51624413285 snapshot/P2P passed, other Go jobs pending; repository 51624413265 three jobs passed, Python pending. No new failure observed at inspection. Last bank-funded signed App test and public review are not yet fully accepted. Keep existing persisted V2/V3 registry and portfolio encoding unchanged until exact CI is confirmed.

Added `chain/x/creator/registry/unified_portfolio.go` with V4 candidate projection, separate explicit Pyramid and Public row variants. Existing validated V3 PortfolioRows retained exactly, including legacy unbound, live, retired charter and slot data. Public rows carry exact LaunchIntent (typed public origin, no Pyramid slot/root), registration height and original charter, no fabricated creator handle or claim owner. Derive canonical sorted common name/denom/owner/controller/origin/slot indexes, public operation and funding/approval reference mappings; archived entries retain provenance but not live counts. Reject duplicate global name/denomination, public origin, operation, evidence references, malformed historical height/expiry and mismatched origin. Public controller rotation not supported here. Pure structural projection; legacy source pins are not consensus proof, public inputs are not independently authenticated by projection. Counts remain charter projections, not actual lifetime launch counts. Public reference mappings do not replace factory consumption authority or prove absence of reused claim-linked funding. No actual V4 persisted store, no new registry owner.

Connected `Store.PreviewPublicPortfolio` and existing `ReviewPublicLaunch`: after existing bank/reviewer/index/Citizen read checks, compute hypothetical post-registration V4 portfolio using independently reconstructed existing Creator journal, matching intent/charter. This active row is a preview only, not a persisted project. No state written. Authored pure regression for legacy byte preservation, explicit origin discrimination, archive/duplicate/capacity semantics and evidence reuse, plus signed App review assertions and existing recovery equality. No local execution claimed: container Go 1.23.2, repo pins 1.26.11; Git checkout unavailable (DNS failure). Exact CI required. No actual public state migration or registration installed.

Next P0: confirm both bank and public review CI, fix failures before state writes. Implement versioned authoritative charter/journal state with public variant in existing Creator store, including unified namespace across legacy lifecycle writes, no fake slot or claim cooldown for public rows, and reconcile V4 derived index on every transition/recovery. Factory public state discriminant and original receipt must preserve old encodings and immutable origin, disable mint until lifecycle authority tested. Re-run existing admission inside one outer SDK cache, write public charter + zero-supply factory record/receipt/index, validate cross-store completeness and publish once; no actual new funds transfer in registration. Test signed launch, failed later message rollback, replay, current Citizen additional launch, archive/retirement and recovery. No formal gate closure, production activation, live migration, actual funds or new mint. All previous K2/F/H/L/LV/CA/SC requirements unchanged.


### K3.2B.3o — persistent V4 derived index fixture migration (24.12.2026)

Base 2e87295f272782bc7be9d8ed717540900377b747. Pre-write CI 51623451190 four native network/recovery jobs passed, full Go and AI pending; 51624413285 three native/recovery jobs passed, full Go/regular/AI pending, repository 51624413265 4/4 passed; V4 preview 51625399942 snapshot/P2P passed, other Go pending, repository 51625399883 three passed/Python pending at inspection. No observed failure, but bank funding/public admission/new preview regressions not yet accepted. Keep public state writes disabled.

First persistent V4 derived index in existing Creator fixture: optional UnifiedPortfolio field in Genesis/projectData, marker "4", exact prior export hash and height host-only InstallUnifiedPortfolio, requires installed V3 registry and portfolio, reconstructs from existing authoritative legacy journal. No public rows yet; height argument 1 is unused for legacy-only rows. Existing V3 state/charter/claim bytes retained; old absent-field exports unchanged. Save rebuilds both derived views, load/import/ValidateGenesis independently reconcile V4; marker mismatch/downgrade rejected. InstalledUnifiedPortfolio distinct from detached PublicLaunchReview preview. Not a second registry authority or a change to module ConsensusVersion, chaind wiring, native supply or mint rights. Coordinated removal/replacement of all state and marker still requires independently authenticated committed state; no cryptographic proof claimed. This is an opt-in fixture migration implementation, NOT a live migration or actual public charter storage.

Authored regression for wrong prerequisites/height/pin, discarded outer cache, installation and duplicate denial, byte-identical old fields after removing new optional index, legacy pause/archive rebuilding both views, exact Genesis export/import recovery, missing marker, corrupted archived name, import rejection and downgrade. No local execution claimed; full CI required. Next P0: confirm pending bank/charter/V4 tests and fix failures, implement authoritative public charter journal with exact funding/approval/source and unified namespace validation on every legacy/public write. Reuse V4 projection and factory receipt/index, add explicit public factory state and atomic signed registration with fail-closed mint until authority lifecycle proven. No new public charter, token registration, actual funds, new mint, production activation, live migration or gate closure in this batch.


### K3.2B.3p — atomic public charter and zero-supply factory fixture (24.12.2026)

Base 768175b626f88bb4bc19643991e3cdbb85cac6f7. Native Bank Funding 6263feb Go build/test/vet and four network/recovery jobs passed (51623451190), AI pending. Public review 7d49203 four network/recovery jobs passed, full Go/AI pending. V4 preview 2e87295 repository 4/4, full Go pending; persistent V4 768175b snapshot/P2P passed, full Go pending. No new failure observed at inspection. Exact new CI is mandatory; no production enablement.

PublicCharters optional primary journal rows in the existing Creator state, no separate store; original public intent and registration position linked to actual existing DraftFunding record. Public projection uses explicit origin (never a fabricated claim slot), preserves V3 legacy rows; every legacy/public save rebuilds V4 and catches cross-origin name/denom collisions. Primary validation requires installed V4, exact original funding and earlier height, original owner/controller, active status only; public lifecycle remains disabled. Namespace review includes public rows; preview includes already registered public rows. Old absent-field encoding unchanged.

Explicit PublicSchema in existing factory State. Legacy root/slot fields empty for the public variant; original origin resides in funded receipt. Public registrations must have a funded receipt, exact signed terms and historical height, zero supply, and all Execute actions (including mint/close) disabled. Existing claim path unchanged. RegisterPublicFixture re-runs actual bank-backed public admission, stages Creator journal + existing factory record/receipt/index in one outer SDK cache, audits cross-store consistency before and after, publishes once. StagePublicCharterFixture is a trusted host-only port; standalone use can create an orphan and is rejected by AuditPublicRegistrations. The coordinator is not a registered signed message route. Public authority remains host fixture only, no production authority or external funding.

Extend existing signed bank funding App fixture with pinned V3/V4 installs, orphan detection, outer cache discard/retry, successful first public zero-supply registration without Citizen, exact receipt/portfolio, replay and mint rejection, unchanged native balances, commit and database image recovery beyond expiry, one lifetime registration and denial of additional launch without Citizen. Registration itself is a host call, not a signed SDK transaction. Tests authored, not locally executed, exact CI pending. No new actual transfer during registration; previous dedicated bank funding remains historical. Current index scans are bounded fixture diagnostics, not gas-scalable production proof. Audit must be invoked across both stores on future startup/migration; trusted committed state and reviewer authority policy/custody/refund still needed. Next after exact CI: signed public registration route in isolated App fixture, multi-message rollback, additional Citizen path, public lifecycle/mint authorization and Pitrone vertical slice. No live migration, actual funds, new mint, production activation, formal gate closure or changes to monetary policy.


### K3.2B.3q — signed public registration SDK fixture (24.12.2026)

Base 82e5ac1213462336d3c4d61550065db4e230b1d0. Pre-write 7d49203 Public Charter Review Go-CI 51624413285 all 6 jobs success, prior repository 4/4. Atomic Public Registration 82e5ac1 repository 51627253128 4/4 and memo/snapshot/P2P passed, full Go/AI/regular pending at inspection. Persistent V4 and V4 preview full Go pending. No new failure observed; do not claim new registration executed until exact CI verifies. Keep production state unchanged.

Add test-only MsgRegisterPublicProject descriptor after existing messages (retain old descriptor indexes), owner signer annotation, optional explicitly enabled fixture callback. Bounded canonical JSON transport of complete existing LaunchIntent and two signed attestations, rejects unknown/duplicate/noncanonical/oversized input through exact re-encoding; not a production Protobuf payload design. Owner is the SDK ante-authenticated signer, validated canonical address and Finalize mode, actual TxBytes and message positions required. Handler delegates to existing atomic RegisterPublicFixture, with trusted independently configured genesis, recipient, minimum and reviewer addresses in host callback, not accepted from message. No new state authority, economic changes, production route, mint, or public lifecycle action.

Extend TestSignedNativeDraftFundingRecovery after existing funding, review, snapshot and host-cache checks. Sign registration with real SDK key over exact payload, reject wrong signer, foreign actor, modified terms, noncanonical JSON and missing approval; assert both stores, history, receipt and bank balances remain unchanged. Multi-message transaction first registers then intentionally fails duplicate draft; assert actual later-message error text and full rollback, retry signed registration successfully, verify zero supply, original receipt and installed portfolio at actual registration height, reject signed replay, reopen database beyond expiry, reconcile cross-store and current Citizen additional-launch denial. Registration height stored in existing receipt; signed registration transaction hash/position is not yet a persisted separate proof. No local execution claimed; full CI required. Signed test is synthetic, disposable and unregistered in chaind. Existing host staging port remains fixture-only. Next P0: confirm exact latest CI, fix failures before state work, signed second public project with matured native Citizen custody and denial after withdrawal, gas-bounded index, public lifecycle/mint authorization and PITRONE vertical slice. H9/SC.1b remain parallel once stable. No live migration, actual funds, new mint or formal gate closure.


### K3.2B.3r — signed registration provenance (24.12.2026)

Base 46107ad3bdd464a623f410a0061533d3f7a9cc93. Pre-write atomic registration CI 51627253176 four network/recovery jobs passed, full Go and AI still running; repository 4/4. Signed route 51628625953 P2P/snapshot passed, full Go/AI/regular/memo pending; repository three jobs passed, Python pending. Persistent V4 full Go pending. Public review 10/10 accepted, V4 preview Go build/test/vet passed. No observed failure, no full signed-launch acceptance yet.

Add optional SignedRegistrationPosition in existing LaunchFundingReceipt, absent-field legacy encoding preserved, included in existing immutable registration index pin. RegisterSignedPublicFixture derives exact SHA-256 of SDK transaction bytes, block height, tx/message indexes, chain/genesis, actor and intent pin from trusted ante-authenticated Finalize context (not supplied by user); existing signed test handler now calls it. Host-only registration remains a separate fixture with no signed position, not falsely upgraded. Receipt validation checks historical context binding and canonical hash; uniqueness across signed tx/message and block/tx/message positions within existing index rejects duplicate use even with different operation/evidence refs. This is a stored execution observation, not a standalone signature verification or inclusion/finality proof. No new authority, registry, economic state transition or mint rights. Tests authored for mismatched positions, uniqueness and exact signed bytes/position on the successful ABCI registration and existing recovery. No local execution claimed. Exact latest CI required.

Next P0: confirm pending full Go tests and fix any failures before further state changes. Then signed second project using actual native matured Citizen custody, denial before maturity and after withdrawal, cross-store reconciliation, public lifecycle authority and Pitrone vertical slice. Keep H9/SC.1b separate; no live migration, actual funds, new mint or gate closure.


### K3.2B.3s — signed native Citizen multi-launch regression (24.12.2026)

Base 5fa501fc312a7d3583bc9ee61783863b66151524. Pre-write atomic registration 82e5ac1 repository 4/4 and four Go network/recovery jobs passed, full Go/AI pending; signed launch 46107ad repository 4/4, full Go pending; provenance 5fa501f full Go pending. Persistent V4 full Go passed. No failure observed at inspection. This batch modifies only test code and documentation, not admission, state schemas, monetary rules or production routing.

Extend existing signed native public launch integration to mount and initialize the existing native Citizen escrow, use actual BankKeeper custody and send restriction, with synthetic genesis principal plus original test funding balance. Keep first signed registration before any Citizen deposit. Prepare two more independent wallet-scoped drafts, actual dedicated funding transfers and reviewer approvals. Test second launch denial without custody, deposit, exact one-second-before-maturity denial and success at lock.Year boundary, receipt and index count, unchanged native supply and zero project supply. Test refund preceding third launch in one SDK transaction rejects launch and rolls back refund; successful later refund removes eligibility, third launch denied, redeposit restarts the maturity clock, recovery retains two registered projects and still rejects a third before maturity. Existing signed registration positions and immutable original receipts remain unchanged. No fake eligibility flags, no actual 365-day wall-clock wait (simulated consensus time). Test-only genesis balances; no real funding or custody. No new economic rules about refund AFTER a launch in the same transaction are introduced; that ordering and historical Citizen admission evidence still require policy review.

Authored regression, not locally executed; exact CI required. Next P0: resolve any pending full Go failures and verify named regression before lifecycle or mint state changes; independently reconstruct and persist historical Citizen admission evidence with existing custody, resolve same-second launch/refund ordering explicitly, then gas-bounded index and public lifecycle/PITRONE vertical slice. No live migration, actual funds, new mint, production activation or formal gate closure.


### K3.2B.3t — CI failure correction and measured fixture gas boundary (24.12.2026)

Base `619c13e10aa850f5d69c0fc0af2fe10a7a5c0581`. Actual Go-CI 51630133800 job 159587111343 failed TestSignedNativeDraftFundingRecovery at line 349, block 27 (second public registration at Citizen maturity): code 11, "out of gas in location: ReadPerByte; gasWanted: 1000000, gasUsed: 1000008". All other five Go jobs and four repository jobs passed (9/10). Previous atomic public registration 82e5ac1, signed public launch 46107ad and signed registration provenance 5fa501f full Go-CI 6/6 and repository 4/4 passed. Therefore first signed launch path is accepted in the isolated fixture; second mature launch and later refund/relock/recovery assertions were not reached successfully in this failing run. GasUsed at exhaustion is NOT the complete gas requirement.

Correction is strictly test/CI only: retain prior 1M gas budget for the accepted first-launch phase, use explicit bounded 5M ceiling for the expanded multi-launch phase, log actual ABCI gasUsed/gasWanted/code by height/transaction, assert successful execution respects signed gas limit, reject generic expected-failure assertions satisfied merely by out-of-gas, run named signed fixture regression verbosely before full Go suite to expose gas in actual CI logs. 5M is an experimental test ceiling, not a measured required amount, production fee, network consensus parameter, or performance fix. Do not weaken existing exact maturity, signer, namespace, funding, replay, rollback, custody, supply and recovery assertions. No local execution claimed; exact fresh CI and named regression must pass before claiming multi-launch acceptance.

P0 performance issue: current public registration repeats full factory index scans, receipt validation and full Creator journal/index reconstruction in pre-audit, admission, staging and post-audit. Inspect gas logs first; later design bounded owner-count, denom/project, operation, allocation/approval and signed-position point reads using existing primary receipts, with independent full reconciliation for migration/recovery and invariant proof of no omissions. Do not remove integrity checks or substitute cached flags. Historical Citizen admission evidence and explicit same-transaction launch-before-refund rule remain next after CI correction. Public lifecycle/mint disabled. No state schema, monetary rules, production gas limit, actual funds, new mint, production activation, live migration or formal gate closure in this batch.


#### K3.2B.3t follow-up — workflow integrity correction

Commit 7a24c9b initially generated an invalid workflow file due to replacement-string handling of the regex end anchor followed by a quote. GitHub run 51638176368 failed before creating jobs; this was a workflow generation error, not a Go test result. Restore exact workflow from 619c13e and insert only the intended named verbose step using a literal-safe replacement and YAML block scalar. Verify that removing the inserted block yields byte-identical prior workflow and that both the targeted regression command and full Go suite remain intact. Fresh CI required. Test gas changes unchanged; no production state changes.


### K3.2B.3u — point-index candidate, gas instrumentation and historic Citizen admission (24.12.2026)

Owner approved three improvements. Baseline `0aedc84d4355d4234d135cb2dba8555f487e7a94`, CI 51638318304 named Signed public launch fixture gas and custody regression step completed success at inspection (job 159614449038 still running full suite); other CI jobs pending. Thus the expanded signed second launch/maturity/refund/relock/recovery regression executed successfully at the corrected finite test ceiling. Exact full CI and actual gas logs still required. No production authorization.

1. Reduce duplicated reads in current fixture without dropping full pre/post checks: auditLaunchRows validates primary namespace once, rebuilds and compares complete immutable index, checks funding/approval/position uniqueness and optional point-index reconciliation. Public coordinator reuses exact rows returned by cross-store pre-audit for its internal review; count-based admission calls existing current native Eligible, not a second history scan. Standalone review still audits independently. Existing Creator full journal rebuild and V1 append remain; no claim of constant-cost signed registration.
2. Optional explicit pinned InstallLaunchPoints fixture transition builds separate derived per-key project/denom/operation/evidence/signed-position entries and fixed-width owner counts from existing immutable primary receipts. Existing V1 index and independent full audit remain. Registration stages additional keys in same cache, point query checks original record/receipt and exact pin. Missing key/zero count requires trust in previously reconciled committed state; a point read alone cannot establish completeness. Full audit detects missing, altered and extra point keys, marker mismatch. Do not activate point-only admission or remove full audit until write invariants, gas bounds, migration and recovery are proven. Test synthetic primary fixture sizes 1/10/100/1000; log actual SDK meter gas for count, point and full history; assert constant count and fixed first-record point gas versus growing full history. Not actual public transaction scaling, wall-clock benchmark or production fee. CI named verbose test added. Tests authored, not locally executed.
3. New optional CitizenAdmission in existing funded receipt only when public review requires additional launch. Capture current Eligible history, original native vault amount, prior count and consensus second, validate by reconstructing existing fixed native history and replay at that second; cross-store audit binds time to charter opening. Legacy/first receipts omit field. Historical snapshot not current qualification or independent cryptographic custody proof. Existing current qualification is rechecked on every additional launch. No new rule for refund after launch in same transaction; separate policy needed, and durable count/position reconciliation across historical mixed host/signed receipts is still open. Extended signed fixture verifies second receipt includes original mature deposit and remains unchanged after withdrawal/relock. 
All three remain isolated/unregistered. Exact fresh CI required. Next P0: measure actual named gas logs, fix failures, prove full signed transaction scaling and migrate primary Creator/factory journals toward incremental verified updates before production. Public lifecycle/mint remains disabled; PITRONE vertical slice and SC.1b/H9 remain pending. No live migration, actual funds, new mint, production activation or formal gate closure.


### K3.2B.3v — reconcile historical Citizen admission and remove duplicate Creator load (24.12.2026)

Base `af6bc82991a4b834a21909b6eaed8e18b47a8bad`. Pre-write Go-CI 51639361291 named signed public launch/point-index regression step in job 159617969273 completed success; this step includes both the signed custody regression and TestLaunchPoint(GasScaling|MigrationAndAtomicAppend). Repository 51639361382 all 4 jobs passed, snapshot/P2P passed, full Go and remaining jobs still running. Raw job logs not yet retrievable (temporary 404 BlobNotFound), so no measured gas values reported. Previous correction 0aedc84 named regression passed; full Go still pending at inspection. Exact new CI required.

Add read-only ReviewNativeHistory exposing the existing validated native escrow journal, NOT current eligibility, and audit historical public Citizen snapshots against exact original prefix of that independently loaded history. Reuse one validated history per owner in full cross-store audit. Later refund/relock preserves historical admission; missing/mutated prefix or omitted earlier event rejected. Existing timestamp-only escrow cannot prove ordering of later equal-second events or historical bank balance; do not pretend otherwise. Validate lifetime prior registration rank using the complete reconciled receipt set, ordered by immutable owner, height and known signed tx/message positions. Exact ranks when all positions known; mixed host/legacy same-height rows have bounded rank intervals, unique observed ranks and monotone signed offsets; old receipts do not gain fabricated positions or admission evidence. Missing optional historical snapshots remain legacy-compatible; later activation marker required for strict mandatory evidence. Current Citizen eligibility still checked for every additional launch. No new refund ordering or monetary rule.

InstalledPublicCharterRecords combines V4 prerequisite and validated Creator journal in one load, removing duplicate full portfolio reconstruction from cross-store audit. Keep full factory/Creator integrity checks; no point-only admission. New pure regression for prefix/maturity/omission, cross-height and same-height rank ordering, duplicate ranks and independent owners, plus actual signed custody recovery regression with deliberately altered original escrow timestamp in discarded cache. No local execution claimed. This is read/audit hardening, no mint/lifecycle state changes or new economic authority. Next: verify all CI and numeric gas logs, define explicit public lifecycle authorization (mint only approved original owner with active matching charter, holder burns and irreversible close independent of current admission subject to existing policy; pause/resume/archive rules and cap invariants must be tested before activation). Resolve same-second launch/refund ordering and future mandatory evidence marker with explicit policy; full signed registration scaling and PITRONE vertical slice remain P0, EVM/H9 parallel. No live migration, actual funds, new mint or gate closure.


### K3.2B.3w — public lifecycle authority review candidate (24.12.2026)

Base `f92820a8c13eb4800a1dd92c78804a719fd7d031`. Pre-write historical admission 51640278917 named signed public launch/point-index regression step in job 159620972210 completed success, snapshot/P2P passed, full Go and remaining jobs pending; repository 51640278971 all 4 passed. Earlier 51639361291 named tests passed; raw gas logs unavailable (job still running, temporary 404), no numeric gas results claimed. No full new CI acceptance yet.

Add `chain/x/tokenfactory/policy/public_lifecycle.go` pure candidate policy and regressions, reuse existing Record/ValidateRecord/Mint/Burn/CloseMint arithmetic, no alternative supply ledger. Mint requires active charter and original owner/controller, immutable gross cap and irreversible closure. Holder burn uses only own spendable balance and remains available in candidate after pause/dispute/archive/close. Management by original owner, no rotation, pause active -> paused, resume paused -> active without reopening closed mint, close irreversible. Conservative proposed archive prerequisite paused + permanently closed mint; remaining holders are not seized, frozen or forced to burn. No dispute resolution, administrative clawback or cap increase. These are candidate lifecycle choices, not approved production economic rules. In particular ongoing Citizen custody is required for additional launches, not for read-only plans on an already admitted public project; explicit production mint policy confirmation still needed.

Add `ReviewPublicLifecycle` in existing keeper, reuses complete validated cross-store snapshot with both Creator charters and original factory registrations, requires signed public origin and exact original intent pin, reads real bank supply and spendable balance, checks operation unused. No user-provided charter, controller, approval or balances. Existing auditPublicRows wrapper reuses the same internal snapshot rather than adding a second Creator load. No new write route, no production permission, no replay consumption in review. Existing public State and Execute continue enforcing zero supply and rejecting all lifecycle mutations. Detached plan is not executable authority. Original registration expiry does not invalidate historical receipt.

Authored pure tests for full gross cap, holder burn, pause/resume/close/archive transitions, closure irreversibility, foreign actor, invalid status/amount/supply and reserved native denom; extended signed recovered App fixture with actual bank-backed read-only public mint/pause/close review, foreign/cap/burn/replay rejection, unchanged state/supply and existing Execute denial even after review. No local execution claimed. Exact CI required. Next P0: explicit lifecycle fixture activation version and immutable receipt/history replay, isolated BankKeeper module account with tightly scoped project-only mint/burn (no native INPI), signed operation provenance, cache-atomic Creator transition + factory state + actual bank deltas, signed PITRONE mint/transfer/holder burn/close/archive and recovery; verify native monetary path cannot be reached. Need settle archive and ongoing qualification policy before production; no new authority enabled here. Full signed gas scaling remains open, H9/SC.1b parallel. No live migration, actual funds, new mint or formal gate closure.


### K3.2B.3x — isolated atomic public lifecycle execution, monetary firewall and receipt replay (24.12.2026)

Owner approved all three next improvements. Base `77cf4be21c34c807c8f6672ce0f854c21744ca43`. Pre-write 0aedc84 and af6bc82 full Go and repository CI 10/10 passed; f92820a named SDK regression passed, all four network/recovery jobs passed, full Go/AI pending. 77cf4be named signed/point test passed, repository 4/4 and four network/recovery jobs passed, full Go/AI pending. No new failure observed at inspection. Exact fresh CI required.

1. ExecutePublicFixture recomputes existing reconciled signed charter/bank lifecycle review inside its own outer SDK cache. Stage exact Creator status transition when needed, reuse existing policy.Record and Mint/Burn/CloseMint plans for bank settlement, persist existing factory record/receipt, audit and publish once. Existing generic Execute still rejects public records. Optional versioned lifecycle head permits mutable state only for isolated public lifecycle path; old absent-field bytes and original immutable registration pin retained. Creator journal permits active/paused/archived shape; host status stage checks original owner and exact intent pin, archive requires closed mint via coordinator and independent replay. No separate economic ledger.
2. Native monetary firewall: only exact canonical project denomination from immutable factory record can be sent to existing fixture module MintCoins/BurnCoins/send ports. Check bank supply, module settlement and actor project balance, plus native supply, native actor/module balance invariance. This is scoped adapter enforcement, not an app-wide proof of all bank paths. No change to ordinary app module permissions, no production module account or message. New synthetic SDK bank test covers mint, burn, rejected native denom, injected post-debit rollback and native supply invariant.
3. Existing operation receipt gains optional versioned lifecycle evidence (sequence, previous operation, before/after status, consensus second). Full primary namespace audit independently replays all public lifecycle receipts from zero-supply original signed registration using existing policy; exact predecessor/sequence, local supply deltas, immutable gross cap and final state/head/status/archive time checked. Cross-store audit binds head status and archive time to Creator journal. Historical receipt replay does not independently prove holder spendability or cryptographic transaction inclusion, and host-only operations do not yet persist signed tx positions. Old registration-only state remains valid.

Extended actual signed-registration App fixture with host-only pause/resume/close/archive on zero supply, discarded outer cache, forbidden mint after pause/close, archive prerequisite, foreign actor/native denom denial, original receipt preservation, archived portfolio and snapshot recovery. No actual project mint or burn in this App: ordinary BankKeeper lacks the fixture module account permissions; synthetic bank test exercises settlement only. No local execution claimed. Tests authored, exact CI pending. Next P0: confirm named/full CI and correct failures, introduce explicit private disposable SDK test module account with tightly scoped project-only permissions/restrictions, signed lifecycle route and actual PITRONE mint/transfer/holder burn/closure/recovery. Add corruption/omission regression for lifecycle receipts and signed provenance. Full signed gas scaling remains open. No live migration, actual funds, new productive mint, production activation or formal gate closure; INPI monetary policy unchanged.


### K3.2B.3y — CI correction, scoped settlement port, signed status and tamper regressions (24.12.2026)

Base `639a49eac8608331f07d8d0cf3b356ef66638f7d`. Actual Go-CI 51643545489 job 159631843127 failed at compile: public_lifecycle_execute.go:8 authtypes imported and not used. Independent snapshot and P2P jobs also reported build failure. No successful K3.2B.3x execution claimed. Remove unused import; no change to ordinary/native app configuration. 0aedc84, af6bc82 full 10/10 and f92820a full Go 6/6 passed at inspection; 77cf4be named test passed, full Go pending.

Owner approved three improvements. Add scoped per-operation mutation port around existing trusted bank, binding module, single exact project denomination, actor and mint/burn direction; rejects foreign module, native/foreign/mixed denomination, foreign recipient/holder and wrong action, then existing supply/balance invariants remain. Synthetic bank unit regression; no real module account permissions installed. Add test-only MsgPublicLifecycle appended at descriptor index 9 and signed Finalize adapter deriving operation ID from actual SDK tx SHA256, chain ID, msg index. Explicitly permits only pause/resume/close/archive; mint and burn rejected until private bank permission profile is separately tested. No new persisted schema or production route. Existing host-only coordinator remains. Extend current App regression on recovered PITRONE receipts with deletion of each receipt and mutated predecessor in discarded cache, and NOVA signed wrong signer/foreign actor/disabled mint/native denom, later-message rollback, success/replay/status/closure/archive and native invariant. No independent transaction inclusion proof, signed operation ID is not a full persisted execution position. No local execution claimed. Exact fresh CI must pass before any bank permission activation. If CI shows another defect, fix first. Remaining P0: private actual BankKeeper module-account scope with real signed mint/transfer/holder burn, exact signed lifecycle position, recovery of signed operations, full gas scaling. No live migration, actual funds, new productive mint, production activation or monetary rule change.


### K3.2B.3z — second build repair, signed status recovery and measured gas baseline (24.12.2026)

Base `7a2b03f3b9df1888695abbe18a2c1a2d4218da45`. Actual Go-CI 51644423727 job 159634749603 failed compilation at app/creator_native_funding_signed_test.go:457: duplicate initial variable (existing genesis []byte vs factory.State), also reported by independent snapshot and P2P jobs. Rename only that local to initialLifecycleState. Previous unused-import repair succeeded at keeper compilation, but neither 639a49e nor 7a2b03f has a successful full lifecycle execution regression yet. 77cf4be full Go build/test/vet job 159624527940 passed; AI job pending at inspection. No new permissions or state schema activated while lifecycle CI red.

Extend existing signed NOVA status sequence to check each actual SDK-derived operation ID, action, height, predecessor and sequence, then reopen database image after final signed archive at height 45 and compare all five receipts, both project states, exact Creator export, native balances/supply and cross-store audit. Tests authored, not locally executed. Real BankKeeper mint/burn remain disabled.

Actual gas logs retrieved from successful 77cf4be job 159624527940 (51641342475): first signed launch height 16 used 514113 of 1000000; second mature launch height 27 used 912725 of 5000000; rejected third height 33 used 267476 of 5000000. Earlier af6bc82 job 159617969273 (51639361291) first 546308, second 969979, denied third 298233 under same respective ceilings. These are isolated fixtures, not fees or production throughput; changes between versions affect gas. Both jobs logged identical synthetic point/history benchmarks:

| Primary records | Owner count | Fixed project lookup | Full history |
|---:|---:|---:|---:|
| 1 | 3273 | 15958 | 15066 |
| 10 | 3273 | 15958 | 130209 |
| 100 | 3273 | 15958 | 1282125 |
| 1000 | 3273 | 15958 | 12806631 |

Full history at 1000 is about 802.5 times the tested project lookup; not a claim that full registration is constant gas. Existing full Creator journal rebuilds and pre/post scans remain P0 for production. Next: exact fresh CI, fix any runtime failures before private actual BankKeeper mint permission profile. Signed public supply changes remain fail-closed. Actual PITRONE mint/transfer/holder burn, persisted signed lifecycle position, and permission-profile isolation still open. No live migration, actual funds, new productive mint, production activation or monetary rule change.


### K3.2B.4a — private actual BankKeeper PITRONE signed execution candidate (24.12.2026)

Owner approved three improvements. Baseline `fcf4f1195c33d2c57612f7cf6b5e7d2c31a01eeb`. CI 51644993216 named signed lifecycle/recovery and point-index step (159636622803) passed, snapshot/P2P passed; full Go and remaining jobs pending at inspection. Previous lifecycle preview 77cf4be full Go 6/6 passed. No failure in corrected named test. New code requires fresh CI; no actual new test result claimed.

Private constructor seam newAppWithConfig: ordinary New still passes exactly AppConfig(), native review branch unchanged. Test-only publicSupplyFixtureConfig copies ordinary permissions/block list, adds the factory module account Minter/Burner and blocks normal transfers to it in a separate disposable app. No global permission mutation, CLI option, default production change or live migration. SDK permissions are not denom-scoped by themselves; test-only bank wrapper restricts actual factory BankKeeper mutation calls to one original canonical PITRONE denom and network, additional SDK mint restriction on its bank copy, existing per-operation actor/denom/action guard and native invariants remain. Other modules' raw DI copies are not covered; no app-wide production monetary proof. Host-only signed supply adapter explicitly selected in test profile, ordinary signed status route remains fail-closed for mint/burn; no production Msg.

Optional SignedLifecyclePosition in existing receipt records actual transaction hash, chain, actor, height, tx/message index and original intent pin. Derives operation ID from actual SDK bytes; validate exact ID/actor/height and original registration pin, enforce monotonic signed positions per project during replay. Legacy absent-field host receipts unchanged; not an independent inclusion proof. Cross-project global signed position reconciliation and mandatory version activation remain open.

Extend existing signed SDK regression with separate DB fork at active height 33, retain original ordinary status/recovery branch. Private actual BankKeeper profile: native/foreign module denial, wrong signer/cap/native mint rejection, mint then later failing message rollback, signed gross-cap PITRONE mint (1000000 base units, 6 decimals, test only), ordinary signed bank transfer 250000, deny module transfer and overburn, signed peer burn 100000, reject cap reuse, close/pause/archive, additional peer burn 50000 after archive, supply 850000 base units, exact native bank invariants, module zero balances and total bank balance/supply reconciliation, original Pyramid genesis, restore at height 48, exact all lifecycle receipts and corrupted signed position detection. Tests authored, not locally executed. Fresh named/full CI required; no productive mint/burn or economic rule change. Gas scaling of full registration/lifecycle, historical Citizen same-second ordering, production bank authority audit, liquidity/Explorer/SC.1b remain open.


### K3.2B.4b — overlay repair and registered-project supply / liquidity / Explorer read model (24.12.2026)

Owner approved Global Supply Integrity, Native Liquidity Pool Integration and Explorer Project Intelligence. Base 000166543945693196ac206821f742e604831253. Actual CI 51645902023 named signed public launch/point-index step in job 159639648622 passed, including actual private BankKeeper mint/transfer/burn/archive/recovery in TestSignedNativeDraftFundingRecovery. Snapshot and P2P passed. Two native network jobs 159639648573 and 159639648608 failed before node startup: native_network_drill.py constructor anchor matched both ordinary and private constructors. Full Go/AI/repository Python pending at inspection. No production acceptance.

Fix both native_network_drill.py and p0_sdk_overlay.py to target exact private constructor body and prepend NativeBurnDI before its supplied config, not the New wrapper. Preserve temporary-home guards, native DI providers and all existing network assertions. Static test in test_native_p0 checks unique exact anchors and unchanged wrapper; CI includes test. No constructor, permission or monetary change.

Global signed execution namespace now independently reconciles registration and lifecycle positions across all projects during existing full scan: unique tx/message and block/tx/message, consistent tx hash to block/tx mapping, legacy unpositioned receipts remain explicit. ReviewProjectSupply derives JSON-ready report from existing reconciled Creator/factory/bank state with per-denom cap/gross/burn/current supply, original signed registration and historical Citizen snapshot, status and lifecycle count, native supply shown separately (never sum heterogeneous assets). VerifyProjectSupplyInventory checks an independently enumerated same-context bank supply against report including orphan factory denom detection. Does not authenticate detached inventory, prove balance sums or establish full app-wide monetary coverage. Actual App test enumerates bank supply and retains existing assertBankSupply invariant.

ReviewProjectLiquidityBacking checks positive exact native/project bank balances at one distinct candidate account against an active signed project in same SDK context. No pool identity, LP token, lock, price, budget or execution is authenticated or activated. Peer used only as candidate balance observation in existing actual test; archived project and wrong reserve rejected. Next real pool stage must use existing liquidity review/LP custody, budget, 180/365-day lock, actual paired transfers and slippage/cap rules; no new native issuance or hybrid funds. Explorer-ready read model serialized in fixture log, not yet HTTP/UI; UI must distinguish historical Citizen from current status and observed state from proof. No public endpoint or front-end deployment.

Fresh CI required, no local Go execution claimed. Next P0: confirm repaired network drills and full Go, check global position/inventory regressions and report; then bind real pool identity/LP receipt and actual atomic paired bank transfers in disposable profile, expose authenticated committed query and Explorer display. No live migration, actual funds, new productive mint or monetary policy change.

#### K3.2B.4b follow-up — knowledge network overlay anchor

Previous 0001665 AI/Pyramid job 159639648654 subsequently failed before network startup in knowledge_network_drill.py:34, same ambiguous app constructor guard. Use the shared exact private constructor anchor and strict replacement, retaining every disposable-home condition. No AI or monetary logic changed; fresh CI required. Source-level scan of all overlay callers not completed; any further anchor failure remains P0.


#### K1-R — cold restore private-constructor regression (P0)

Base 9810b5d, go-ci run 51647136653, job 159643775075: named signed native draft recovery passed; cold restore failed in native_migration_rehearsal.py before overlay build because the legacy constructor suffix occurs twice. Consolidate private constructor guard insertion in p0_sdk_overlay.py and use it in native migration, native network and knowledge network drills. Fail closed on missing, duplicate or misplaced private anchor; retain exact disposable-home and chain checks. Existing ordinary New, app configuration, mint permissions and full CI commands unchanged. Existing cold-restore unittest suite now includes source-bound guard rejection and migration overlay staging with mocked Go subprocess; this is not a real Go build or recovery proof. Fresh full CI, including actual cold restore, required before K3 progression. No gate closure, no supply or balance changes, no live migration. K3-S incremental reconciliation remains pending; do not activate any economic or runtime profile.


### 2026-12-24 — K1-R accepted in fixture CI; K3 staged execution identity

Baseline `2f2feaed7b3c4a3c9001ab82041510571fd67bdc`: go-ci run 51656226254 and repository-checks run 51656226244 completed successfully (10/10 jobs), including cold restore step 44. This clears the development CI blocker only; no production gate or live migration is authorized.

K3 first slice: unify global registration/lifecycle position derivation and atomic write planning in the existing receipt audit. Three isolated Go tests cover conflicting receipts, 10,000 synthetic positions (four logical key reads for a new position), and replay order. Full SDK CI for this change is pending. No new persistent namespace, no removal of full scans, no changed launch admission, bank permission, balance, issuance or runtime activation.

Next slices: (1) native keeper integration of a versioned derived index, with exact namespace reconciliation and authenticated source inventory; (2) actual bank/Creator pre/post conservation, including account-level balances and vault/counter invariants, not merely supplied synthetic inventories; (3) independent validator replay against authenticated committed AppHashes, failure injection, restart and migration journal. Detached cumulative SDK adapter, journal and capability candidates require separate review and complete SDK tests before merge. Existing F/H and 94 production gates remain in force.


### 2026-12-24 — K3 execution namespace rebuild / contract harmony direction

Baseline `32690cf9aa3c68bc1416f919b3723ba630606d51`: repository-checks 51659819708 and go-ci 51659819799 are green, including recovery. Next narrow K3 slice adds the isolated execution namespace rebuild, deterministic ordering, exact reconciliation and synthetic 10,000-receipt tests. No installed namespace or write-path change yet; SDK installation, authenticated required-version anchor, and bank/Creator inventory remain separate acceptance work. Full CI on this slice is pending.

Approved product direction: extend the existing project_multichain manifest, contract_composer and multichain_event_router rather than introduce another registry. Declarative source component/output → target component/input selection, exact type/unit/decimal/asset identity checks, interface and artifact/version fingerprints, explicit dependency edges, dry-run and re-review after upgrades. Offline harmony prototype and event replay digest remain candidates outside main; live ABI/bytecode verification, durable replay cursor, verified network-specific finality, actual VM execution, roles and cross-chain protocols are not implied. No automatic approvals or permission widening. Keep first project without Citizen, additional launches subject to Citizen, existing F/H and 94 production gates and no live migration.


### 2026-12-24 — K3 read-only SDK source review and product transaction study

Baseline `31315f334616f40fc3bf54a451196d414d818321`: repository-checks 51663449166 and go-ci 51663449270 passed all 10 jobs, including Cold Restore. Next narrow K3 slice adds a read-only source review after the existing full launch reconciliation, commits no new namespace and retains all current admission, BankKeeper and receipt checks. The new SDK fixture test requires full CI; source pins alone are not authenticated committed state. Persisted point index installation and authenticated required-version checks remain separate.

Approved Product Studio studies: normalized transaction review for Cosmos/EVM/Solana, pinned semantic receipt reconciliation including target, call, effect, fee asset and limit; signed recovery checkpoints with distinct witness keys and >2/3 quorum. Local candidate tests (51 Python tests including Ed25519 fixtures) are not SDK CI or proof of on-chain execution. The existing V2 local ledger is EVM-only, and the new detached adapter is not wired into settlement. Trusted latest head, independently authenticated receipt semantics, durable anti-equivocation, transport and atomic checkpoint publication remain open. No live migration, emission, production gate closure or permission changes.


### 2026-12-24 — Product Studio editable bundles / narrow Harmony integration

Baseline `c12d9b79abf77f73ffd9d2aaad3b5b127f25ded1`: go-ci 51667716247 and repository-checks 51667716226 completed successfully (10/10 jobs). After the read-only native source review, integrate only the offline Event Finality Gateway and Contract Harmony core plus their tests. These modules preserve existing event identities and use the existing project manifest; finality and graph links remain relative to independently authenticated host evidence, and typed interface compatibility is not proof of execution or settlement. No live authority, new ledger, economic activation or Go state change. New CI pending.

User-approved next direction: editable script bundles, shared Python/JavaScript/TypeScript SDK, transaction signing preflight and isolated integration testnet. V11 local candidate: 84 Python tests, five Node template checks, strict TypeScript typecheck, actual baseline parser blobs verified. The full remaining bundle candidate is not yet merged. Five fixture templates use synthetic addresses; signing preflight does not sign, and supplied Foundry fixture is not compiled/executed in this environment. Next acceptance work: compile and execute disposable VM contracts, bind real ABI/code and raw receipts to a complete bundle workflow. Native K3 persistent execution point installation and K4/K5/SC gates remain open. No live migration, emission, production gate closure or permission widening.


### 2026-12-24 — Product Studio template core and V14 community knowledge candidate

Baseline `7d6dfbfc7143a5a09e6af38482c2d8719572920c`: go-ci 51671259273 and repository-checks 51671259362 completed successfully (10/10 jobs). Integrate only the already tested offline product template and connection discovery core plus tests, reusing the existing manifest and Harmony checks. All adapter hints and interfaces remain declarations, not live verification; no execution, deployment or settlement permissions. Five templates and bounded deterministic discovery; six local unit tests. New CI pending.

V14 local candidate extends the same V13 community SQLite library: 4096-dimensional deterministic hashed concept vectors (not trained embeddings), explicit synchronization, read-only AI-engine entry point, evidence-relative reputation (no token wealth), static Python/JSON and declarative bundle review queue without source execution. 118 Python tests passed twice including 11 new tests after fresh V13 patch application. Full V14 is not merged. Actual AI inference integration, authenticated evidence, language embeddings, worker isolation and VM tests, scalable indexing, and productive community reward settlement remain open. No live migration, emission, reward activation or permission widening. Native K3/K4/K5/SC and all production gates remain open.


### 2026-12-25 — Consolidate Product Studio V17 in chain/main

Baseline `3c43bff507bc9e8481b96911a7b15e7298723262`: go-ci 51674749173 and repository-checks 51674749206 passed all ten jobs. User explicitly requested that tested Product Studio candidates be integrated in main under chain/. Reconstruct V11–V17 from the retained exact patches, preserve existing identical blobs, verify resulting Git object IDs, and add the previously isolated contract/community regression to repository CI. This consolidation includes editable bundles, catalog and AI retrieval, reward proposals (not payments), Merkle source archive, local restricted workers and the University/Scheduler/Branch studies. Previous V17 isolated regression: 145 Python tests. Full repository acceptance is pending. No new native consensus state, live migration, emissions, signer permission, financial activation or production gate closure. The encrypted private vault, fragmentation and function graph are the next approved slice; native K3/K4/K5/SC gates remain open.


### 2026-12-25 — Integrate V18–V21 Unique and Code Genome under main/chain

User requires direct repository integration rather than detached ZIP candidates. V18–V20 reconstructed from retained tested patch and V21 local code added. Existing native Citizen eligibility uses 1,000 INPI / 365 days and current custody; Unique prompts, scripts, bundles and derived AI context are restricted to qualified Citizens. V21 adds a bounded five-layer restricted view, private evidence-only reuse with group/replay checks and host-wrapped keyring rotation plus process-local session revocation. No actual budget reservation, public export, automatic training, new mint, production message, live migration or permission activation. 166 local contract tests plus four Event Finality Gateway tests passed. Documentation index reconciled exactly. Previous repository-checks completed successfully; native baseline CI status checked immediately before branch update. New native SDK adapter acceptance and full CI pending; no production gate closed. Native K3/K4/K5/SC still P0.


### 2026-12-25 — V22 native proof and shared knowledge review

Approved three integrations on V21 `8fef3ac735726d3fd7c90153021ff1d930951bdd`: actual native Citizen KV/bank membership verifier (requires authenticated AppHash and current H/H+1 headers), same existing Community Pool proposal reconciliation across six contribution channels (no reservations), and Python/Go public Merkle anchor candidate verification using the existing V17 manifest and active catalogue. SDK proof checks are wired into the existing signed custody regression; not compiled locally. 177 Python tests and two isolated standard-library Go anchor tests passed; Go vet for the isolated anchor passed. No new registry store, signed message, native activation, monetary movement or permission. Public/Unique separation remains mandatory. Full baseline CI must be green before main ref update; full candidate CI pending. No production gate closed. Native K3/K4/K5/SC remain P0.


### 2026-12-25 — V23 public knowledge registration, synthetic settlement and ten-year reward term

User approved three integrations and explicitly limited bundle compensation to ten years. V22 `5b98cec5f514d136b5c16f54769775f5452f7f84` is the current main base. V23 adds a native signed SDK test-only registration path with immutable family root and SDK block time, a shared synthetic settlement using V22 budget/replay review, mandatory ten-calendar-year term evidence for new public/Unique reuse claims (no renewal via forks/revisions), and public browser bundle Merkle review inside Knowledge History Center. Existing proposals are not payments. Local selected snapshot: 174 Python tests passed including seven new settlement tests, isolated Go lineage test/vet and Node witness test passed. Native signed fixture and full CI pending. No new productive consensus message, registry activation, migration, real fund debit, emission or gate closure. The native root/time proof into settlement, common proposal expiry, anti-copy/relabelling policy, and native K3/K4/K5/SC gates remain P0.


### 2026-12-25 — V24 reward evolution, active use and legacy status

User approved three additions to the binding ten-year reuse term. Extend the existing V23 synthetic settlement in place: proposed annual 100/90/.../10/0% basis-point schedule, net integer accounting, V2 canonical family/product/receipt evidence, independent economic identities, and public-only read status without access changes. Prior V1 reuse records block new reuse until reviewed migration; no actual transfer. Native first publication/time and actual integration/identity verification, unified proposal expiration and multi-contributor settlement remain open. Local selected snapshot: 180 Python tests passed (176 contract + 4 event gateway), 13 settlement tests including six new. V21 memory tests not present in the selected local snapshot; full repository CI required. No live migration, emissions, payment activation, permission widening or production gate closure. Native K3/K4/K5/SC remain P0.


### 2026-12-25 — V25 bounded copy review, native bundle time proof and public Legacy Hall

User approved three additions on V24 `b5449162c9c010250235b72ac7cd8cedefa6f4d6`. Public normalized full-source comparison includes historical revisions, blocks ambiguous cross-family synthetic rewards and preserves existing family clocks. This is not plagiarism proof; symmetric conflict freeze, bounded scans and language limitations require a separate production resolution path. Native fixture time verifier checks exact root and selected publication memberships at one authenticated H/H+1 observation; no actual product-use proof or trusted header ingestion yet. Public Legacy Hall uses pinned selected active expired family records, no private or Unique export and no payout. Local selected snapshot: 183 Python tests (179 contract + 4 event gateway), two isolated Go tests/vet and Node Legacy regression passed. Nine source/test blobs verified. Full SDK and repository CI pending. No new productive consensus message, registry activation, migration, real fund debit, emission or gate closure. K3/K4/K5/SC remain P0.


### 2026-12-25 — V26 production focus / owner priority

Owner approved V26 Fair Attribution, Native Proof of Product Integration and Sustainability Guardian, then explicitly directed the team to prioritize technical quality (previous 70/100) and productive Smart Contract Platform (previous 25/100) above 95/100 before broad module optimization. See `PRODUCT_TECHNICAL_FOCUS_V26.md`: existing F/H, 94 gates and K3/K4/K5/SC.1–SC.8 retained; immediate priorities baseline CI, native K3-S/F installation and isolated SC.1b dependency/build, then actual signed VM execution, native monetary integration, versioned contract registry, standard RPC/event index and independent security/upgrade/recovery acceptance. No extra feature expansion or score increase based on studies. V26 implements a same-chain host-attested attribution review (does not override copy freeze), read-only synthetic sustainability cap with reserve/commitments, and extends existing checkpointverify with exact product message plus signed inclusion/success-code review relative to externally authenticated successor and plan. Not proof of actual VM effect or product integration. Local selected snapshot 186 Python tests passed (182 contract + four event; three new), Go SDK test authored/formatted but not locally compiled. Four new source/test blobs verified. No live migration, emissions, actual payout, new consensus authority or gate closure.


### 2026-12-25 — K3-S fixture integration and SC.1b isolated upstream baseline

Production focus is mandatory: technical overall 70/100 and productive smart-contract runtime 25/100 remain provisional qualitative baselines; user requires both above 95 before comprehensive optimization. No increase for isolated helper or upstream-only tests. The next candidate is based on V26 86fee8ce0ba299ae571e0b4a0e078717bf02aa95; V24–V26 must be accepted in order before main ref update.

K3-S: integrate the existing independently rebuilt execution point namespace with a height/source-pin checked explicit fixture installation, deterministic writes and complete primary-receipt reconciliation. Existing launch history/legacy point indexes remain authoritative or reconciled; no competing receipt identity. Four derived keys at most per signed receipt; separate derived-row bound 4*LaunchAuditLimit+1 preserves the previous primary/launch-index scan bound. A shared forward/reverse tx pair may not be partially repaired. Exact lookup by transaction hash/message or height/tx/message revalidates the primary receipt and all four keys, without a historical scan. Required-index audit fails if all keys disappear; legacy-compatible AuditLaunchIndex alone cannot detect complete removal. No live upgrade registration, no new message, no mint or permission. Same existing SDK cache encloses bank, record and derived writes. Local isolated Go 1.23.2 structural receipt-double harness: six top-level tests and five named subtests passed; 10,000 receipts, 40,000 keys and four planning reads per signed position; go vet passed. The two exact new guard blobs matched. SDK installation, signed lifecycle and restore assertions prepared in existing tests but not locally compiled or run. Must execute complete SDK suite and real signed gas/rollback/restore evidence before acceptance. No claim that current entire write path is O(1): existing admission/lifecycle full audits are retained.

SC.1b: upstream https://github.com/cosmos/evm/tree/1c66b7619e68d300c69127c7db9697f4ace9eee9 (v0.8.0), root and evmd go.mod Git blob pins verified. SDK v0.55.2 / CometBFT v0.40.1 / store/v2 v2.0.0 match current chain. IBC v11.3.0 vs v11.2.0 and Go 1.26.12 vs 1.26.11 differ; transitive/replacement graph and security review still required, no claim of safe merge. The separate manually dispatched sc-reference workflow invokes a pinned, disposable upstream checkout and read-only dependency build plus upstream StateDB/runner and evmd integration tests. No production credentials, no INPINITY go.mod edits, no existing node connection. Shell/YAML syntax and rejection on local Go 1.23.2 tested; upstream build and VM tests not executed. Passing reference tests would only establish upstream baseline, not INPINITY runtime readiness. Next isolated INPINITY integration must prove signed deploy/call/cross-call/revert/gas, one native gas-token custody path and native supply invariants, then migration and reproducible restart. No live migration, emissions, payout, authorization widening or gate closure. Existing 94 production gates and SC release gates remain binding.


### 2026-12-25 — K3-S recovery and SC.1b native supply acceptance (V28)

Extend V27, not a separate feature track. ExecutionRecovery binds chain ID, height, independently rebuilt receipt source pin and exact sorted index rows with row count. The required installed-index audit rejects total namespace removal; the expected checkpoint must be retained externally and bound to an authenticated committed AppHash/genesis. The existing signed SDK supply recovery test now compares before/after checkpoints at height 48 and rejects a wrong height and damaged derived row. Full SDK execution remains pending, no recovery activation. Local structural receipt-double Go harness (7 top-level tests, 5 subtests) plus standard-library native conservation review (1 top-level test), go vet passed in both packages. Four local source/test Git blobs verified.

SC.1b: the pinned upstream x/vm/wrappers/bank.go exposes UncheckedSetBalance via SetBalance, and x/vm/keeper/statedb.go also has a burn path. The upstream evmd app enables virtual fee collection. Matching SDK versions do not establish safe monetary integration. Extend the isolated upstream reference run with BankWrapper tests, dispatched Ethereum transaction denial and recursive precompile balance-handler regression. Trigger the reference workflow on main changes to its script/workflow (and manual dispatch), so no unavailable dispatch connector is required. It is a separate CI result; require all applicable workflows and retain ordinary go-ci/repository-checks. The upstream build is not executed locally (Go 1.23.2 vs required 1.26.12). No chain/go.mod modification. Reference tests never imply INPINITY runtime readiness.

Add a read-only, bounded acceptance oracle in existing offchain/monetary: exact integer 18-decimal uinpi inventory before/after, all positive balances including module accounts, initial no-mint/no-burn test profile, independently expected ordered movements including actual fees, rejects one-base-unit inflation, incorrect recipient, supply mismatch and retained call value after revert. This is not a BankKeeper wrapper, cannot authenticate snapshots or detect transient writes or bypasses; real signed EVM traces, virtual fee reconciliation and actual SDK permission boundary are mandatory before any native runtime integration. No production authorization, financial changes, live migration, gate closure or score increase. Keep native supply custody and existing monetary policy as sole authority. Technical overall 70/100, productive SC 25/100, mainnet 35/100 unchanged.


### 2026-12-25 — SC.1b signed bytecode reference regression and V28 script correction (V29)

Found a real transfer defect in the prepared V28 shell blob 657293a97b98e33e1f0c749ed193fb61def3f22b: two regex replacement strings expanded shell-tail text and broke the script. Replace it in full with a locally syntax-checked script; verify all three exact Git blobs. Do not publish the known-defective V28 script alone: after V27 acceptance, integrate V28 and its V29 correction in one fast-forward batch, then require all three applicable workflows (go-ci, repository-checks and sc-reference). No bypass of prior CI or production activation. The reference workflow timeout is increased to 60 minutes to include the new isolated test.

Add a pinned-upstream-only test copied into a disposable evmd checkout. It prepares two real EVM bytecode contracts, signs transactions through the upstream factory, submits via NextBlockWithTxs, and requires code/address, nested CALL return, storage and LOG1 identity/data, actual recipient value, nonce, exact gas fee debit, reverted storage/log/value and duplicate signed transaction denial. It checks bank inventory equality and unchanged reference native supply (18-decimal example denomination, not INPI) at committed boundaries; no claim about transient writes or INPINITY bank authority. Default reference genesis with base fee disabled; 1 gwei legacy fee, gas limit 500000, ephemeral funded test keys. No live node access or production secrets. Named test PASS must appear; a green go test with no matching tests or skipped tests fails the new gate. This is a prepared test, not executed here: local Go 1.23.2, no EVM dependencies. Local evidence: Go source parsed/formatted, two bytecode layouts and jump targets checked, shell syntax and YAML parse passed, old Go rejected, mocked named-test gate passed for explicit PASS and rejected no-test output. The new source is not compiled against SDK locally. No score increase or production gate closure. No change to chain/go.mod. INPINITY-specific runtime and restricted BankKeeper/monetary integration remain P0.


### 2026-12-25 — SC.1b reference launcher regression (V30)

Close the concrete V28 shell-transfer failure class before more feature work. Test the exact V29 reference launcher end-to-end using local command doubles; no network, SDK or EVM execution. One successful path and eight negative scenarios verified locally (wrong Go, missing fixture, wrong upstream module pin, failed module verification, missing named test, skipped named test, failing test despite PASS output, changed dependency files). Verify temporary cleanup and exact fixture copy. The first two unittest methods passed; the four final negative scenarios passed in separate runs after the local tool timeout interrupted the combined suite. Add Bash syntax and this regression to repository-checks; full real sc-reference remains separate and mandatory. Do not count mocks as executed contract transactions. Reviewed pinned upstream x/vm/types/interfaces.go: BankKeeper includes direct unchecked balance writes, mint/burn, metadata mutation, virtual fee moves and inherited auth keeper methods. A simple transfer filter is insufficient; future native integration must explicitly constrain all mutation paths, preserve locked/protected accounts, reconcile virtual fees and verify transaction-level conservation and rollback. No runtime bank adapter activated or claimed. No changes to chain/go.mod, live state, token supply or production permissions. Scores and all production gates unchanged. V26–V30 are sequential candidates pending baseline acceptance; V28 must not be integrated without V29 correction. Prefer closing CI and executing actual reference before more candidate expansion.


### 2026-12-25 — Repair real SC reference CI failure

Main bd10c45667274907e8fd9a6c06aabf88b2833e4c, reference run 51752232537: module verification, actual upstream StateDB and VM runner tests passed. BankWrapper TestSetBalance panicked because ResetTestConfig requires the test build tag; upstream pinned Makefile confirms -tags=test for tests. The EXIT trap also failed on Go module-cache read-only directories. Narrow CI repair: add -tags=test to all test commands only, keep reference binary build without test hooks, use -modcacherw in the isolated disposable module cache while retaining -mod=readonly and dependency verification. Existing fail-closed named-test checks and dependency pins unchanged. Local Bash syntax and all nine command-double scenarios passed after repair (positive path separately, eight negatives in parallel); not an actual VM run. The ordinary repository CI passed on the preceding main; native Go tests passed, network/restore jobs still running. This repair can go directly to main before the failed reference gate is green, solely to unblock CI; no native runtime code, chain/go.mod, live state, monetary permissions or production gates changed. Re-run all applicable workflows and retain their results. EVM signed deployments and INPINITY-specific runtime and BankKeeper integration remain unverified. Scores unchanged. No pre-mainnet release version; first mainnet release 1.0.0.


### 2026-12-25 — Native balance conservation planner and protected custody SDK fixture

Accepted main 66a91882305271bc1215af7063289b437e398cc6: all 11 jobs passed across go-ci 51753315229, repository-checks 51753315094 and sc-reference 51753315077, including Cold Restore and actual signed upstream bytecode deployment, nested CALL, event, gas, revert and replay tests. Upstream aatom reference is not an INPINITY runtime. No production gate or qualitative score increase merely from this reference.

Add a bounded deterministic no-mint/no-burn final-balance planner in the existing offchain/monetary package, reusing the existing integer and conservation oracle. Sort debits/credits by canonical address; reject duplicate and zero addresses, invalid amounts, under-locked balances, unequal aggregate deltas and changes to protected or non-20-byte accounts. At most 256 target entries. Local Go 1.23.2: three top-level tests, eleven negative subtests, 1000 fixed-seed 16-account scenarios with conservation and shuffled-input equivalence passed; go vet passed. Three local Git blobs verified. The actual SDK fixture invokes the existing Citizen custody test after lock, derives starting balances/locked funds/module reservations/blocked status from the ordinary SDK app, uses only normal SendCoins in a nested unpublished CacheContext, independently reconciles whole native inventory before publishing the child cache, and checks rejection of unauthorized supply changes, vault/fee-collector changes, post-transfer failure and wrong-recipient transfer. SDK interface signatures reviewed against v0.55.2; full SDK compile and execution pending main CI. This fixture uses synthetic uinpi and no registered transaction route or EVM execution. Whole-inventory scan is a bounded diagnostic oracle, not a scalable transaction implementation. Net delta matching does not reproduce call order, execution authorization, gas or precompile effects. Actual runtime needs authenticated VM effects, a complete restricted bank and auth capability boundary, fees/virtual fee accounting, rollback, protected native release and other vault identification, and explicit handling of selfdestruct/burn paths. No live migration, emissions, payout, permissions, production registry or chain/go.mod modification. Technical overall 70/100, productive SC 25/100, mainnet 35/100 remain provisional. Continue directly on main with descriptive commits; first Mainnet release 1.0.0.

### 2026-12-25 — Produktionsaudit und nächste Arbeitsfolge

> **Aktueller Produktionsaudit 25.12.2026:** [Arbeitsfolge, Risiko- und Evidenzmatrix](PRODUCTION_HARMONIZATION.md#25122026--aktueller-produktionsaudit-und-verbindliche-arbeitsfolge). Basis `3be342b`; vorheriger Referenzlauf grün, native EVM bleibt offen. Technisch 70/100, produktive SC 25/100, Mainnet 35/100 (qualitativ). Keine neue Freigabe oder Gate-Schließung. Historische Angaben unten behalten ihren jeweiligen Prüfstand.

Die drei nächsten Batch-1-Punkte: vollständige Bank/Auth-Capability-Matrix, autoritative geschützte Konten, Fault-/Fee-/Lock- und Skalierungsgrenzentests. Bestehende Gate-/Ideen-IDs unverändert; keine pauschale Abnahme. CI des geprüften Heads vor Weiterarbeit vollständig prüfen.


### T2.24–T2.26 — confirmed isolated consensus gate, native reward proof parity and LP bank coverage (25.12.2026)

See [central liquidity specification](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md). Base 3be342b repository CI 51756554627 passed; Go 51756554701/job 160001575590 ordinary tests/vet/build, tagged signed SDK liquidity consensus gate and retained offline evidence, relay verification and four-slot validator installation passed; full run still ongoing. Prior sorted-coins fix already present. New read-only native reward proof parity checks in existing signed historical daemon review (three diagnostic caps, V1/V2, wrong-root/schema rejection). New five-membership synthetic LP bank proof binds supply/custody to full policy pin; test candidate for 100000 vs 99999 custody and stale record. No actual withdrawal lock or trade integration, no actual native reward transfer. New revision 1e4f6fc CI queued; new tests not executed locally. Preserve planned Genesis cap, K2.4 incentive/staging work and 69 requirements. No live change or formal gate closure.


### 2026-12-25 — Batch 00 CI / native custody evidence boundary

See [Batch 00 CI- und Custody-Nachprüfung](PRODUCTION_HARMONIZATION.md#25122026--batch-00-ci--custody-nachprüfung). Reviewed main 0af18a6d89795eeaec22f5f363260c1aaf00cbdf, six commits after b676e39. Audit revision repository-checks 51757706390: 4/4 jobs passed; Go 51757706406: 4/6 passed, two pending. LP revision 1e4f6fc repository-checks 51758073332: 4/4; Go 51758073339: 3/6 passed. Reviewed head repository-checks 51758274752: 3/4; Go 51758274709: six pending at inspection. No failed jobs observed, no complete head acceptance.

Existing T2.24–T2.26, K2.4 and applicable F/H/SC gates remain open at their documented scope. Code inspected: `chain/x/monetary/liquidityproof/lp_bank.go`, `chain/app/native_liquidity_lp_bank_test.go` (`TestNativeLiquidityLPBankProofReview`), `chain/x/monetary/keeper/liquidity_reward_review.go`, `chain/app/native_daemon_review.go`. Five proof memberships and policy pin are a candidate for synthetic LP coverage, not an enforced withdrawal lock. Direct fixture transfer and partial/stale proof regressions are authored, not locally executed in this review. Read-only reward calculation takes assumed capacity, not authenticated funding. No status/checkbox promotion. Before Batch 01 close CI baseline, then integrate existing restricted Bank/Auth capabilities, authoritative protected accounts and fault/fee/lock/scale regressions; include custody withdrawal and funded-liability checks in the existing paths, without duplicate state or changed economic policy. No runtime change or live authorization. Scores 70/25/35 unchanged.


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


### 2026-12-25 — Batch 01 preparation: disposable native-source EVM build, signed dynamic transaction and actual gas rehearsal

Base `a8be862c8eb7ed87f7c32eb4f614eab4b8f3232f`. Verified previous sc-reference run 51771320315 completed successfully, job 160049111162 named PASS for TestInpinitySignedBytecodeReference, TestInpinityOrderedRuntimeBoundary and its SDKStateDBAtomicCommit subtest. Repository checks 51771320259 4/4 passed. Previous native Go run 51771320319: Go test, vet and build steps succeeded, including corrected Citizen liability iterator; four independent network/recovery jobs passed, main integration and AI jobs still running. Three linked new changes: (1) `chain/scripts/evm_native_candidate_build.sh` and existing sc-reference workflow add a disposable actual native-source candidate. Archive exact tracked chain at checked-out revision, Go 1.26.12, select requested geth 1.17.8 replaced by cosmos/go-ethereum 1.17.2-cosmos-0; resolve missing dependencies only in scratch, verify module checksums and selected core SDK 0.55.2, store/v2 2.0.0, CometBFT 0.40.1, uint256 1.3.2 and Ethereum replacement, retain proposed module graph/files/pins, build ordinary daemon with candidate graph and require named tagged SDK/VM test PASS in readonly mode. This is a proposed graph, not yet resolved or approved, no production go.mod/go.sum edits, no EVM-linked production binary. (2) `TestNativeEVMBuildCandidate` reuses existing isolated native SDK/Citizen bank fixture and authenticates a bounded canonical EIP-1559 type-2 signed call for deliberately nonproduction EIP-155 chain ID 31337; recover sender, match actual SDK account/sequence, reject wrong chain, wrong sender, future/stale nonce, malformed encoding, protected endpoints and insufficient max fee plus value. Real geth VM executes allowlisted test-supplied SSTORE/STOP or REVERT code, empty calldata/no access list or creation, records observed value CALL trace, checks in-memory storage and balance outcomes. SDK nonce updates within outer cache including explicit revert; replay rejected. Code/storage are not authenticated as deployed contracts or persisted in native chain; no general EVM transaction handler, RPC, ante, native account key migration, or mainnet chain ID. (3) `ReviewEVMDynamicFee` exact cap, effective tip, base and priority portions, maximum, charged and unused; positive-effective-fee bounded profile. Local Go 1.23.2 TestEVMDynamicFeeCaps / TestEVMGasQuoteExact and vet passed, new blobs 6fa8ea837a910b1517c88da8dbcdd589a2333d0c / f601a2cda53abbdfd656517e6ec725a10cc30fd8 and dependency 0b985c96a38925063f3324380084cd53cca18617 verified. Existing native SDK fixture now actually transfers maximum to canonical collector, refunds unused in same unpublished cache and reconciles each leg, then validates ordered message effects; internal error discards all, explicit revert retains used fee and nonce. Candidate uses measured runtime gas plus fixed 21000 intrinsic for empty calldata, synthetic base price 1, all fees to collector, no base burn or block-derived fee market, no exceptional VM failure fee policy, no live fees. Full native tagged candidate, SDK changes and CI job not executed locally, must verify exact revision and proposed dependency artifacts before integration. No production gate closed; scores 70/25/35 unchanged. Next prioritize actual native candidate CI and dependency conflicts, persistent native StateDB with scoped code/storage and bank authority, and authenticated fee-market/ante design. No live activation, monetary policy change or migration.


### 2026-12-25 — Batch 01 follow-up: reproducible candidate graph observation and rejected-transaction evidence

Base `9e4e49e93e230b5f9543f6bbe437bc68d40a9834` already contains the three requested native-source candidate, Ethereum authentication and dynamic-fee rehearsal changes. Preserve that implementation, do not duplicate or activate it. (1) Replace the inline candidate core-pin review with `evm_candidate_graph.py`: canonical sorted module observation of selected module identity/version/checksum/GoVersion/replacement fields, independent of temporary runner paths, rejects duplicate/error/unversioned dependency records, local replacements and core/Ethereum drift. Optional independently selected INPINITY_EVM_EXPECT_GRAPH pin; record before/after readonly build/test and compare. No approved graph pin yet; observation is not SBOM completeness or proof of byte-identical binary reproducibility. (2) Extend tagged native candidate test so rejection of wrong chain, wrong signer, future nonce, malformed encoding, unsupported test bytecode, insufficient maximum-fee funds and replay must leave actual SDK sender/recipient/collector balances, sender nonce and supply unchanged. Code still supplied by allowlisted test fixture, not authenticated deployed code; no native handler or ante registered. (3) Add deterministic 5,304-case dynamic-fee accounting regression plus exact uint256 maximum; base+tip, effective cap, charged+unused compared independently against integer expectation. Local Python 3.13.5 graph tests 3/3 passed, exact blobs 2df8ac3331c89350474a9d8d69f7dcd271605392 and 43707d66f62440dd1cabfc05cc81990f9ad315fb. Local Go 1.23.2 TestEVMDynamicFeeAccountingIdentities, TestEVMDynamicFeeCaps and TestEVMGasQuoteExact and go vet passed; new blob da545c6f32479d9bb2006adf910a2a0b42657883 and existing fee/supply blobs verified. Full native SDK/VM candidate and graph extraction not run locally. At inspection previous a8be862 repository checks 4/4 and upstream sc-reference 1/1 passed; native Go integration/AI still running, four network/recovery jobs passed. Base 51772552788 candidate/reference jobs in progress; 51772552726 native CI incomplete. No production go.mod/go.sum edits, live fees, activation, schema changes or gate closure. Scores 70/25/35 unchanged. Next review actual candidate graph and signed test result, then persistent native code/storage and authenticated execution and block-derived fee policy; do not activate or increase scores based on test source alone.


### 2026-12-25 — Batch 01: Genesis archive correction, stored contract candidate and bounded adaptive base fee

Base `8f41893636dab69790218b9de8e8e77c64f656b3`. Evidence: native-source candidate job 160053163796 / run 51772552788 resolved the proposed graph, built the daemon and compiled the tagged test, then failed at loadProductionGenesis (missing scratch/artifacts/genesis/manifest.json). Archive the tracked artifacts/genesis directory at the same revision with chain/, check required files, retain existing canonical Genesis validation and Merkle/hash checks, require both named candidate test PASS markers; upload available artifacts even on failure, not acceptance. Prior a8be862 native Go run 51771320319 now main build/test/vet and four network/recovery jobs passed, AI job pending; base 51773231299 repository checks 4/4 passed; current native/reference candidate and main integration still pending. Three linked changes: (1) Existing Citizen SDK test helper mounts a separate EVM fixture KV store only when a tagged candidate callback is provided. Bounded immutable code+Keccak hash record per address and slot zero stored in SDK cache; reload each execution from this store and reject missing/tampered code or storage. Successful write shares outer SDK cache with fee/nonce/value settlement; explicit revert preserves slot; parent discard verified by authored test. No committed database restart, snapshot, export/import, full storage keyspace, general StateDB, module registration or production schema yet. (2) Shared bounded EIP-1559 authentication allows exact signed zero-endowment CREATE init programs only in the new tagged path. Actual geth runtime.Create checks derived CREATE address, code result, owner nonce, no balance creation; fee and code stored atomically with SDK nonce. Existing legacy direct-code fixture retained for regression, new path disallows supplied code. Tests authored for deployment, replay, two calls from stored code, success/revert, tampered hash and parent discard; candidate CI not yet executed at this revision. No general contract bytecode, nested creation, deployed contract account mapping, RPC/ante or native production execution. (3) NextEVMBaseFee is bounded EIP-1559-style integer parent-utilization model (even gas limit, target half, denominator 8, minimum upward tick 1, positive min/max clamp). New fixture derives base from synthetic stored parent height/base/used/limit observation and rejects stale height; same base for each transaction at that height. No live block-derived fee market, new fee policy or base-fee burn. Local Go 1.23.2 isolated TestNextEVMBaseFee and go vet passed, 2,100 grid cases plus explicit bounds and uint256; exact new blobs bae9ed4140770b0c03a3b121200ed160277e08f1 / dbeddb539ea2f8f884572fd361d9a51b095d4da8 verified, existing amount parser extracted verbatim (not full supply/SDK test). All changes reviewed as test candidates. No go.mod/go.sum edits, live activation or gate closure, scores 70/25/35 unchanged. Audit priorities remain F1/F2/F4/F5/F6, H1/H2/H3/H4/H6/H8/H9/H10 and SC.1–SC.8: get actual candidate green, review resolved dependencies and pin approved graph, persistent commit/restart/export/import and migration evidence, universal scoped Bank/Auth capability and custody enforcement, complete signed-state evidence, then actual native execution/ante/gas/fee policy. Do not equate source or isolated reference tests with production readiness.


### 2026-12-25 — Batch 01: verified native EVM candidate, committed-state recovery rehearsal and bounded block gas

Base `ebb474bea0a3d09d644737fea2a19676895ab544`. Verified actual native-source candidate job 160058166273, run 51774093379: all modules verified, daemon built, TestNativeEVMBuildCandidate and TestNativeEVMStoredContractCandidate both PASS, artifact 17844143783 uploaded. This supersedes prior missing-Genesis fixture failure (51773231292/job 160055387101), not a production VM or signed consensus delivery. Base repository checks 51774093412 all 4 passed; base Go run 51774093334 P2P, SDK recovery, memo jobs passed; regular msgs/main integration/AI still running; upstream reference job still running at inspection. Three linked extensions: (1) TestNativeEVMStoredContractRecovery uses existing synthetic native fixture, executes direct signed candidate deployment/call against disposable SDK state before an empty ABCI block, commits, copies the full application DB with existing recoveryImage/restoreImage digest checks, reopens same app with mounted fixture stores and compares commit ID, stored code/hash, slot, block gas, nonce, full native inventory, fee collector, rejection of replay and tampered image. Not actual network transaction delivery, snapshot transport, upgrade, full module export/import or OS-process restart; test authored, not run yet. (2) Shared candidate authentication now explicitly rejects pre-existing SDK pubkey bindings rather than assuming Cosmos and Ethereum address derivations identical; both stored CREATE/CALL reject contract-origin sender. New recovery test derives both addresses from the same key and verifies rejected alias leaves balance/nonce unchanged. Existing bank/auth/custody and fee cache checks retained. No common production ante/gateway, key migration, or all-module protected-address guarantee; still open P0. (3) EVMBlockGas admits declared tx gas only within remaining block budget and records measured consumption on success/explicit revert atomically alongside fee/nonce/storage. Stored candidate writes current height, limit, used; tests reject oversubscription and preserve fee/nonce, record call gas, advance synthetic height using measured previous gas to derive next base. This does not enforce consensus SDK+EVM aggregate block gas or live fee market. Local Go 1.23.2 TestEVMBlockGasBudget and go vet passed; exact blobs 2db876ec2b3dd308334a122a5cf2f3634f5adeb0 and 28f4ee59ac907010296d4ab9ee508bf389491b66 verified. Require all three named tagged candidate tests PASS. New SDK/VM integration not executed locally, full revision CI pending. No new gate closure, no production dependency/state-schema/fee policy change, no live activation. Scores 70/25/35 unchanged pending production-level evidence. Remaining P0: examine and approve resolved graph, verify committed recovery candidate, implement actual message delivery/ante/shared identity and block gas authority, scoped Bank/Auth universal custody, state proof and migration gates; preserve audit F/H/SC and K obligations.


### 2026-12-25 — Batch 01: verified EVM recovery, signed ABCI delivery and independent application replay

Base `7b9c511bdf4dbe9ff554f50bef836b1498161041`: verified actual native-source candidate job 160061242482/run 51775082166, all modules verified, daemon compiled, TestNativeEVMBuildCandidate, TestNativeEVMStoredContractCandidate and TestNativeEVMStoredContractRecovery all PASS; uploaded artifact 17844399298. Base repository checks 51775082192 4/4 passed; base native Go 51775082133 P2P, snapshot recovery and memo network passed at inspection, remaining jobs pending. Three linked extensions: (1) Extend existing test-only Protobuf message descriptor/router with MsgEVMDeliveryFixture, disabled by default; separate SDK relayer signs an SDK envelope containing canonical hex of independently signed EIP-1559 transaction. Handler in tagged evm_native_delivery_test.go requires Finalize mode, scoped fixture chain, independently recovers Ethereum signer, rejects conflation with relay, dispatches bounded stored CREATE/CALL through existing candidate, charges measured VM gas in addition to SDK message gas. No public raw Ethereum tx decoder, mempool, production ante, RPC, or registration in chaind. Outer SDK ante sequence can advance on rejection of inner tx; separate inner Ethereum nonce must not. (2) Review-only outer cached guard derives actual existing Citizen liabilities before/after, checks shared custody coverage and unchanged native supply, deterministically sorts union of native bank account IDs and rejects changes to known protected accounts except exact reconciled fee collector path. Existing protected-account checks and fee/value reconciliation remain. Not a universal keeper restriction: unknown dynamic custody, all-module liabilities, IBC packet authorization, production mint/burn capability enforcement and full StateDB remain open. (3) New TestNativeEVMConsensusDeliveryCandidate prepares identical genesis and identical signed SDK envelopes on two independently initialized disposable apps, mixes signed Citizen lock and regular SDK send with two signed Ethereum deployments, stored successful call, stored revert, inner replay and forbidden LP/fee recipient calls. Requires actual FinalizeBlock result codes, gas used/wanted, identical AppHash/commit, code/slot, Ethereum nonce, Citizen principal and measured block gas, exact full native inventory reconciliation including only principal, SDK payment and VM fee. Synthetic block fee initialization only; no real validator network or aggregate production consensus gas policy. All four named tagged candidate tests required by existing launcher; CI triggers updated. New integration authored, not locally executed, exact-revision CI pending. No new production gate closed, no production dependency/state-schema/economic policy changes, no activation. Scores 70/25/35 unchanged. Next: verify four named PASS results and inspect errors, then authenticated persisted receipts and storage proof, narrow registered runtime candidate with explicit capability wiring and aggregate SDK/EVM block gas, multi-validator network replay and migration/recovery. Maintain open F/H/SC and K gates.


### 2026-12-25 — Batch 01: canonical EVM receipts, scoped delivery binding and four-application replay

Base `fa4739eb120097af06d52b607045bd152497feed`. Verified previous native EVM candidate and upstream reference workflow 51775082166 both jobs passed, including three named native tests (signed bounded VM, stored contract, committed application-image recovery). Base repository checks 51776033860 passed all four; base Go 51776028593 three recovery/network jobs passed, other jobs pending at inspection; base four-test native candidate job 160064249526 still running. (1) Canonical bounded execution receipt in existing SDK candidate store keyed by Ethereum tx hash, atomic with fee, nonce, gas and code/storage settlement; binds SDK envelope SHA256, committed height/index, sender, distinct relayer, contract, nonce, creation/call, success/revert, code hash, slot before/after, gas and exact dynamic fee. Reuses existing fee oracle and reconciles actual fee collector delta. Emits SDK receipt event; no arbitrary VM logs, Ethereum receipt trie, public RPC or explorer integration. Duplicate receipt rejected; rejected inner tx creates no new receipt. Test queries actual IAVL/multistore receipt and final code/slot memberships against local committed AppHash, rejects altered value/root, compares summed receipt gas and signed envelope hashes. Header authentication and historical intermediate slot proof remain separate. (2) Scoped callback binding only to non-native-release fixture app with exact expected stores; router receives only execution callback, not raw keepers. Underlying adapter still uses App and existing guard; this is test registration, not a production dependency-injection or capability boundary. Full monetary/custody restriction, actual native runtime module, authorized precompiles and production ante remain open. (3) Extend existing independent ABCI replay from two to four disposable apps with identical genesis and transactions; compare commit/AppHash, result codes, gas, full native inventory, receipts/proofs, then reopen fourth application's copied committed DB and verify receipt and inventory. No independent validator operators, P2P consensus, signed quorum or actual four-node network; those remain mandatory open tests after a restricted runtime daemon exists. Local Go 1.23.2 TestEVMReceiptReview and go vet passed with existing fee/supply code; new blobs 0b936a07aa15cb8e25bd24a1fe2bde361b0cd3fe / 4c4d0040935d3f3b78930774e2ac94a43da82964, dependencies 6fa8ea837a910b1517c88da8dbcdd589a2333d0c / 0b985c96a38925063f3324380084cd53cca18617. New SDK integration not locally executed, exact-revision CI pending. No new gate closure, no production dependency/state-schema/fee policy change, no activation. Scores 70/25/35 unchanged. Next: review actual tagged ABCI acceptance, resolve any failures, then explicit registered nonproduction runtime with scoped bank/auth/custody capabilities, signed four-node CometBFT network receipt proofs and public read-only query/RPC review; maintain F/H/SC and K obligations.


### 2026-12-25 — Batch 01: registered disposable EVM workers, fixed-quorum receipt proofs and archived Explorer query

Base `82ec24e0e4cfe47600365830fc9a5f23c86bd869`. Verified actual native EVM candidate job 160067239777/run 51776963381: all modules verified and all four named tests PASS (signed bounded VM, stored contract, committed recovery, four independent ABCI applications with receipts/proofs). Artifact 17844778162 uploaded. Upstream reference same workflow success; repository checks 51776963421 4/4 passed; four network/recovery jobs in Go run 51776963378 passed, remaining main build/test/vet and AI checks pending at inspection. Three linked extensions: (1) New dual-tagged TestNativeEVMNetworkWorker registers the existing bounded EVM handler in an actual CometBFT node process with its own disposable application DB, reuses existing workerConfig's temp-home, peer and identity restrictions and exact pinned genesis, permits loopback RPC only. Uses lazy fixture Citizen initialization and bounded block gas catch-up inside the message cache, with existing Citizen hook and no direct custody transfers at bootstrap. No normal chaind runtime registration or public Ethereum RPC; ordinary app fixture profile only, not native release monetary runtime. (2) TestNativeEVMFourProcessNetwork creates four real local processes with separate fresh consensus keys and same Genesis, corrects SDK test helper's four-validator bonded pool balance, broadcasts signed SDK envelopes carrying signed Ethereum creation/call, retrieves historical receipt and slot proofs over RPC, verifies same fixed-Genesis quorum and AppHash on all four, stops one node, requires other three to advance, restarts the same home and rechecks receipt. New read-only VerifyEVMReceiptProof checks exact externally supplied Genesis and Ethereum tx hash, fixed four equal-power Genesis validators, H/H+1 commits and linkage, receipt IAVL/multistore membership and outer SDK envelope Merkle inclusion against H DataHash, rejects altered receipt/tx proof/genesis or tx pin. It does not independently decode the inner Ethereum transaction from the envelope or verify all historical storage/fee effects, dynamic validator transitions, freshness, independent operators or production authorization. Reuses exported membership helper for existing local tests. Existing candidate build launcher requires fifth named network PASS, retains public genesis/proof/verified JSON, independently invokes ordinary checkpointverify --evm-candidate-receipt GENESIS PIN TX_HASH and compares results. No signing keys exported. (3) Optional read-only archived receipt endpoint /api/v1/native/evm/receipt on the existing loopback Explorer and panel on validator-monitor.html. Explicit evidence directory, Genesis pin, tx hash and verifier binary pin required; bounded file/response, no request-selected file/network, no shell, nonblocking concurrency guard; verifier rechecks cryptographic evidence on each read. Historical scope only, no live Ethereum JSON-RPC, wallet signing or broadcasting. Local Python tests 4/4 passed for exact pins, scope and receipt identity, drift/symlink, busy and verifier failure (mocked verifier); exact new blobs d8aa209c316e8b47c06f2771bfc67a2304295cd3 and d62a7cc1b7de449248248bfda6f2a67fb133e2af checked. New Go worker/proof/CLI and full Explorer server tests not locally executed; exact-revision CI must confirm. No production go.mod/go.sum edits, economic policy, new production gate closure or activation. Scores remain 70/25/35. Remaining P0: confirm actual five named tests and proof artifacts, fix failures before expansion, approved graph pin, native-release-compatible registered runtime and least-capability Bank/Auth, aggregate consensus gas, full StateDB and precompiles, multi-operator trust and migration/recovery. Maintain all F/H/SC and K obligations.


### 2026-12-25 — Batch 01: correct four-process startup, native Monetary two-slot VM and SDK snapshot rehearsal

Base `75a109218981a3b381fe43d24961113088781e03`: verified Go CI 51779663961 6/6, repository checks 51779663965 4/4, upstream reference 51779663964/job 160075911538 passed. Native candidate job 160075911730 compiled and passed all four prior named tests, then TestNativeEVMFourProcessNetwork timed out after 210 seconds at line 275 (initial wait for height 3, before any EVM transaction); artifact 17846187427 retained. No network/proof acceptance claimed. Correct likely missing slashing signing infos for imported bonded validators using existing native Genesis builder pattern; match mint denom; coordinator runs identical Genesis with actual decided votes in two ABCI blocks before spawning workers. Enable CometBFT logging, report early process exits, last height/RPC error and bounded worker log tails on failure, preserve original timeout. Root cause remains provisional until new CI evidence. Three approved extensions: (1) Test-only balance/fee/authentication adapter accepts the existing private native Monetary review chain as well as ordinary restore fixture, protects detached Genesis custody names in native profile, no public EVM message binding to native release. New TestNativeEVMMonetarySnapshotCandidate uses canonical native Genesis builder and actual native bank/monetary module; signed direct CREATE/CALL tests require exact fee delta, full native inventory reconciliation, unchanged monetary archive/state and Rarity reserve during VM operations, denial of protected Rarity destination. No universal keeper restriction, no native Citizen module registration or production runtime. (2) Two additional explicitly allowlisted runtimes store slots 0 and 1 (42 and 7) or revert both, only in private native release direct test path. Existing single-slot records/receipts unchanged, missing or unexpected second slot rejected, both slots committed with fees and nonce in existing cache. No general StateDB, nested calls, arbitrary events, precompiles or multi-slot receipt format yet. (3) New combined test commits direct fixture state with next empty ABCI block, creates real SDK snapshot, loads chunks into fresh native app via OfferSnapshot/ApplySnapshotChunk, requires corrupted chunk retry, compares locally committed root, native ledger, complete native bank inventory, nonce, both contract slots, code and last EVM gas observation, then reopens target. No independently signed snapshot root, EVM P2P state sync, receipts on native profile or two-binary migration yet. Existing launcher requires sixth named PASS and preserves fifth network PASS. Full new integration authored, not executed locally; no new gates closed. No tracked production dependency changes, no economic policy changes, no activation. Scores remain 70/25/35. Next: obtain actual CI evidence for six tests and fix startup or integration failures first, then explicit scoped registered native-runtime capability boundary, general StateDB/journal + controlled precompiles, authenticated EVM P2P snapshot and two-binary upgrade; maintain F/H/SC and K obligations.


### 2026-12-25 — Batch 01: scoped value capability, nested execution journal, cross-binary record preservation

Base `d9f284adbec45339d860c1912eb82b020083a0fe`. Repository checks 51787178640 all four passed; Go 51787178680 P2P snapshot, SDK snapshot recovery and memo network passed at inspection, remaining jobs pending; native candidate and reference 51787178673 still running. Previous four-process startup timeout remains open; no new root-cause claim. Three approved extensions: (1) Existing test-only SDK value settlement now receives a SendCoins-only interface and a context-bound, copied, exact ordered transfer plan with one-use progression, sticky failure on mismatched/repeated/out-of-order operation or underlying bank error, protected endpoint recheck, and completion requirement before full inventory reconciliation and cache commit. Adds TestEVMOrderedValueCapability for order, incomplete, duplicate, error and sticky rejection. No authority for mint/burn, module fee transfers or Auth writes is exposed to this port; the surrounding fixture still owns raw Bank/Auth and dedicated fee paths, not a universal production DI firewall. (2) New bounded ReviewEVMStorageJournal supports dynamic 32-byte slot keys within an explicit address set, nested frames, commit/revert, deterministic sorted nonzero storage and ordered surviving events. Local Go 1.23.2 TestEVMStorageJournal and go vet passed; exact blobs 53820f786b41cea19203f984415ad7ab4f84411e and 878121911972d9a11c191568a72b857ebe2dc4fd verified. New tagged TestNativeEVMNestedJournalCandidate uses actual geth hooked StateDB/VM, nested CALL, SSTORE and LOG0, four child/root success/revert combinations; compares observed frame effects against actual VM state and logs. Not yet executed, not persistent general StateDB, VM authorization or precompile integration. (3) Extend existing P0 two-binary scheduled SDK migration test to mount the same candidate store name and seed five synthetic format-compatible records (code/Keccak hash, slot, receipt, gas and parent fee observation). Revalidate code/receipt linkage and canonical receipt; compare domain-separated length-framed row digest across source, scheduled upgrade and successor reopen/next block, alongside existing monetary, supply and Rarity checks. No actual EVM execution, EVM schema transformation, signer nonce migration or production runtime upgrade in those binaries. The existing candidate launcher now requires seven named PASS results and adds journal path triggers. New SDK/VM/migration tests not locally executed, exact-revision CI required. No production go.mod/go.sum edits, economic policy, gate closure or activation. Scores remain 70/25/35. Next: resolve outstanding CI and network startup, review native monetary snapshot, then actual persisted multi-contract journal with explicit capabilities, authenticated EVM state sync and two-binary execution; keep F/H/SC and K obligations open until evidence.


**Verified CI evidence (2026-12-25):** predecessor `d9f284adbec45339d860c1912eb82b020083a0fe`, native-source EVM candidate job 160099903321 / workflow 51787178673 completed successfully. Log confirms module verification, all six named tests PASS including TestNativeEVMMonetarySnapshotCandidate (2.09s), Genesis decided-vote preflight PASS and TestNativeEVMFourProcessNetwork (22.46s); public proof/build evidence artifact 17849518669 uploaded, launcher also requires independent checkpointverify comparison and graph checks. This supersedes the earlier startup timeout as a successful corrected rehearsal; no uniquely isolated root cause asserted. Four local validator processes and fixed-Genesis proof are not independent operators or production native runtime; snapshot test is direct private Monetary review, not live consensus EVM state sync. New `2dbaff1` seven-test integration and extended two-binary record preservation remain pending. Scores 70/25/35 and open production gates unchanged.


### 2026-12-25 — Batch 01: persisted nested execution, read-only precompile and executable upgrade rehearsal

Verified code predecessor `2dbaff18093f285a09a6cec1939ab93744bbd6ef`: native EVM job 160103386293 / workflow 51788270270 completed successfully, all seven named integration tests PASS including real nested CALL/storage/log journal, native Monetary snapshot and four-process network (20.97s); artifact 17850126041 retained. Upstream reference same workflow success, repository checks 51788270281 4/4 passed; four network/recovery Go jobs 51788270322 passed, build/test/vet and AI pending at inspection. Base `f04a5a1d0bafae9929f8bb7de759875650e64072` is the documentation follow-up. Three extensions: (1) Existing hooked VM journal test now uses incrementing nested programs. New TestNativeEVMPersistentJournalCandidate stores immutable hash-checked allowlisted programs and slot zero under existing candidate code/storage prefixes, reloads both contracts for each execution, applies reconciled surviving journal effects and ordered event observations in a single SDK cache, rejects duplicate/out-of-order ordinals, corrupt code and outer revert, proves successive values 42/7 then 84/14, commits and reopens copied application DB with identical root and inventory. No general persistent StateDB, signed transaction routing, arbitrary storage, native value transfer or gas/fee settlement in this nested fixture. Event observations are not consensus-authenticated receipts. (2) TestNativeEVMReadPrecompileCandidate implements actual fork PrecompiledContract with isolated per-execution registration, immutable 32-byte native supply snapshot obtained from existing BankKeeper, explicit caller, target, read-only context, zero value, exact ABI selector and fixed 5000 test gas. No keeper or SDK context inside precompile. Tests authored for successful reads, copied result, unauthorized caller, invalid input, insufficient gas, mutable CALL and value CALL rejection, unchanged native inventory. Only supply read; Citizen/Rarity/Pyramid and all write precompiles remain disabled/unimplemented. No public registration, signature-bound contract authorization or approved gas policy. (3) Extend existing P0 SDK scheduled two-binary rehearsal with opt-in `--evm-executable` using candidate dependency graph in scratch only. Extra disposable execution store separates real execution observations from existing synthetic record preservation. Source performs actual signed CREATE and CALL via existing bounded EVM adapter; upgrade preserves code, slot, nonce, sender/contract balances and length-framed row digest; successor reopen rejects replay and executes another signed CALL, records actual tx hash, gas, fee, code and slot and verifies earlier observations unchanged. Fixed public fixture scalar only. Existing SDK-only migration path stays available. This is direct VM test execution around a real scheduled Monetary upgrade, not registered EVM consensus delivery, EVM schema transformation, receipt proof migration or general production EVM runtime upgrade. Actual signed envelope receipts are not fabricated; historical synthetic receipts remain separately checked. Candidate launcher resolves additional test dependencies before graph freeze, requires nine named tagged PASS tests plus successful existing two-binary executable mode, and checks dependency pins again. New source reviewed, not locally compiled or executed; exact-revision CI required. No tracked production dependency changes, no economic policy changes, no new production gate closed, no mainnet activation. Scores remain 70/25/35. Next: verify all nine tests and executable upgrade evidence; fix failures before expansion; general registered native-release runtime, explicit least-capability read/write precompiles, authenticated envelope/receipt linkage and P2P migration, approved graph pin remain P0. Keep F/H/SC and K obligations open.


### 2026-12-25 — Batch 01: native Monetary signed delivery, module read registry and rolling network continuity

Base `0145369272e57ed3c26bdd2e6babbdbdea6ec2da`: verified Go CI 51790132055 6/6, repository checks 51790132015 4/4, upstream reference and native candidate 51790132079 both passed (12/12 jobs). Actual native candidate job 160109337668 logs confirm nine named PASS tests including persistent nested journal, read-only precompile, native Monetary snapshot and four-process network (17.22s). Executable two-binary scheduled SDK upgrade also completed with actual_evm_execution=true, distinct binary SHA256 values 977f8b001d5ed5ac203beb1e8e5d728b9facd1fd97f809ca3996ce50b4d51c1c and ae7f72c77600d11902c6f8c7a7ec7554c1b74de0c977d88ec93f15791e3bf147; artifact 17850856370. Three linked extensions: (1) Test-only bindNativeCandidateDelivery requires the private pinned native release profile and expected fixture stores, wraps existing signed SDK-envelope/Ethereum execution with an outer cache and native ledger export, settlement and Rarity reserve checks before/after. Existing ordinary binding remains restricted to ordinary fixture. New TestNativeEVMMonetaryDeliveryCandidate uses identical native Genesis and signed SDK envelopes in two serial independent apps, checks signed CREATE/CALL, replay, protected Rarity target, rejects two-slot code under single-slot receipt format atomically, checks ordinary signed bank transfer eligibility observation, native settlement, gas sum, local committed receipt proof and equal root/inventory. No public registration, general StateDB, persistent multi-contract signed delivery, complete production Bank/Auth firewall or funded Citizen liability integration in this native test; native Citizen fixture starts empty. Other native module fee/emission paths retain existing authority. (2) Refactor existing native read precompile into immutable caller/address/selector/word capability and fixed five-entry registry over one native review SDK context: actual supply, monetary net emission, Rarity reserve, count of observed Citizen fixture liabilities and Pyramid Genesis root. Per-execution map; rejects occupied target accounts, unauthorized caller, invalid selector, insufficient gas and nonzero value, preserves ledger and native inventory. Fixed 5000 test gas, read-only observations, no production address/gas assignment, no keeper or SDK context exported into the VM, no signature-bound registry authorization or native write precompile. Tested in separate in-memory VM from native committed state, not integrated into signed message execution. (3) Extend existing four actual local CometBFT process test: execute a further signed call with one validator offline, require all three active nodes agree on authenticated historical receipt, restart fourth from original home and verify both receipts, roll remaining three sequentially with quorum progress, execute final signed call, compare all three historical proofs across all four and nonce continuity. Archive pre- and post-restart proofs; ordinary checkpointverify independently rechecks both and CI compares same Genesis/contract/code/slot, increasing height and nonce, distinct tx/root. This is same-binary rolling recovery, not a scheduled multi-validator two-binary upgrade; combine later with verified separate executable two-binary rehearsal. New integration authored, not locally compiled or run. Existing candidate launcher requires ten named tests and executable migration, plus both archived proof checks. No tracked production dependency change, economic policy change, new gate closure or activation. Scores remain 70/25/35. Next: verify current CI before further expansion; explicitly bounded registered native daemon, signature-bound read registry and generalized receipt/state handling; actual scheduled multi-node binary upgrade and independently trusted signed snapshot; approved module graph and universal capability boundary remain P0. Keep all F/H/SC and K obligations open until evidence.


### 2026-12-25 — Batch 01: signed native read capability and planned four-validator upgrade admission review

Base `14e723612757d107d5da7fe2d9a0d7d89dbcc124`: repository checks 51804017868 4/4 passed; four network/recovery jobs in Go run 51804017813 passed, main Go and AI pending at inspection. Native candidate job 160153546758 / run 51804017818 compiled and passed nine of ten named tests, including FourProcessNetwork (47.56s) with signed execution under three-validator quorum and after all four same-binary restarts. MonetaryDeliveryCandidate failed in precompile test line 141 comparing mathematically equal zero big.Int values with different internal big.nat representations. Artifact 17856295705 retained; launcher stopped before independent archive comparisons and executable migration for this revision. Correct numeric comparison using Cmp, not a weakening of numerical equality; rerun required. Previous `0145369` remains last fully green 12/12 revision. Three scoped extensions: (1) Factor private native review registration into registerNativeEVMReview, requiring the private native assembly and named mounted fixture stores, using existing guarded handler and router. No production daemon, operator option, automatic store mounting or general StateDB added; executable network host integration remains open. (2) Add fixed native-only CREATE/CALL program which performs actual STATICCALL nativeSupply(), rejects failed read, persists the exact returned uint256 in slot zero. Existing signed transaction verification, fee, nonce, custody, gas and receipt settlement reused; per-execution immutable registry built from the same native context and caller contract; rejects precompile code collision, nonzero value and missing private read capability; no write precompile or arbitrary bytecode enabled. Extend two-app native delivery test with signed read deployment, call, replay rejection, exact Supply storage and receipt membership, gas sum and deterministic root. Existing receipt format remains single-slot; old multi-slot direct fixtures remain restricted. (3) New offline EVMUpgradePlanReview validates private chain scope, explicit Genesis/Checkpoint AppHash, distinct source/successor binary SHA256, successor graph SHA256 and bounded future height. VerifyEVMUpgradeAcknowledgements requires exact independently selected plan hash and four distinct preselected operational Ed25519 attestation keys, rejects changed plan, missing/duplicate/bad acknowledgements; separate from consensus signatures and no automatic action. Local Go 1.23.2 TestEVMUpgradePlanReview and go vet passed; exact blobs 395f26b627c130dff261cf5ae0f5a1feeb6ae982 and 045e59750a3c394ed3db35aef6e598dccec5f828 verified; candidate launcher explicitly requires the test. This is coordination preparation, not installed binary verification or a scheduled four-node upgrade. No live keys or actual validator acknowledgements used. New SDK/VM integration not locally compiled/executed, exact-revision CI required. No tracked production dependency changes, monetary policy change, new production gate closed or activation. Scores remain 70/25/35. Next: restore ten named tests to green including new signed read path and independent archive checks; combine actual native worker host with pinned plan and distinct successor executable, scheduled coordinated four-validator upgrade; general state/receipts and narrowly authorized write gateway remain P0. Keep all F/H/SC and K obligations open.


### 2026-12-25 — Batch 01: native Monetary validator host, atomic mixed SDK/EVM envelopes and admitted successor binary rehearsal

Verified base `6a8780ce34e75f7ddfda780a7277188b8d4d88df`: native candidate job 160158523012 / workflow 51805592361 passed all ten named native EVM tests, including the corrected MonetaryDeliveryCandidate (2.22s), signed supply read and rolling FourProcessNetwork (48.69s). TestEVMUpgradePlanReview passed; executable two-binary scheduled SDK migration completed with actual_evm_execution=true, distinct binary SHA256 values 4d6ae3b3505035bfc2a2b545cbbf650a334c247a19b1367c844d82290f960dde and 6e8fc0e266174c204b622be04c92045488f0f7f6cff69701160683c5a2adb18e, base launcher independently rechecked both ordinary pre/post-restart archives; artifact 17857040383 retained. Upstream reference same workflow success, repository checks 51805592356 4/4 passed, four network/recovery Go jobs 51805592360 passed, remaining main Go and AI jobs in progress at inspection. Three approved extensions: (1) Reuse bounded private runtime registration and gas/Citizen bootstrap helper for a second four-process network rehearsal in the actual native Monetary review profile using the existing canonical native Genesis builder and native SDK denom/reduction. Workers preserve local-only config and pinned Genesis, use separate application DBs, register existing guarded SDK/EVM handler, compare native-profile historical receipt and slot proofs across four processes; original ordinary network remains unchanged in scope. Separate explicit native receipt proof verifier and CLI selector retain the old ordinary-chain restriction; tests reject cross-profile proofs. Native EVM network calls use fixed ordinary single-slot contracts and empty Citizen liability store, not funded Citizen custody or general EVM; native monetary ledger guards remain inside signed EVM settlement. (2) Extend signed native ABCI test to combine SDK MsgSend and bounded EVM CALL in one authenticated envelope, test both failure orders (bank payment then EVM replay, valid EVM call then insufficient bank funds), then commit both in a valid envelope; require exact recipient balance, five surviving receipts, final receipt envelope hash, nonce, gas sum and no single-transfer rarity observation for multi-message envelopes. Verify distinct intended errors; SDK ante fees/sequence remain separate. This is native SDK writes with existing authority and shared message cache, not a VM write precompile, general authorization gateway or permission to write monetary state. (3) Candidate launcher compiles distinct role-tagged successor test executable with identical state semantics. Native four-process coordinator derives checkpoint from verified historical receipt, pins Genesis, source/successor binary SHA256 and observed module graph, selects bounded future admission height, uses four newly generated non-consensus fixture attestation keys and verifies plan before rolling replacements; each successor checks own executable hash, private network scope, plan/signatures and local minimum database height before startup. The existing rolling network test then verifies receipts before/during/after replacement of all four workers, and archives public plan acknowledgements plus before/after receipt proofs. Ordinary checkpointverify independently rechecks four archives across both profiles. No actual operator identities, independently approved dependency graph, simultaneous scheduled SDK upgrade at an exact height, state-schema change or production binary installation asserted; a same-semantics role binary replacement at or after the admission height is distinct from the separate successful scheduled two-binary migration. New source authored, not locally compiled or run; exact-revision CI must confirm eleven named EVM tests, executable migration and four archived proof checks. No tracked production dependency changes, monetary policy change, new gate closure or activation. Scores remain 70/25/35. Next: verify current CI and fix failures; unify persistent general runtime, funded custody/native write capability and bounded gas, combine native network with real scheduled state-changing two-binary SDK migration and authenticated state sync. Keep F/H/SC and K obligations open until evidence.


### 2026-12-25 — Batch 01: funded Citizen custody, scheduled native schema and combined gas admission

Verified base `a926e6d46896d75ff1245a031dd96710eb4c4fc5`: native candidate job 160165530821 / workflow 51807789049 passed all eleven named EVM tests, including mixed SDK/EVM atomic delivery (2.17s), four-process ordinary recovery (40.61s) and native Monetary four-process distinct-successor replacement (48.90s). Launcher independently verified all four archived receipt proofs and actual executable scheduled two-binary SDK migration completed; artifact 17856299603 retained. Upstream reference passed; repository checks 51807789027 4/4 passed; four network/recovery jobs 51807789046 passed, main Go and AI pending at inspection. Three approved extensions: (1) Test-only fundedNativeEVMGenesis increases just the disposable owner's initial test allocation to twice the fixed principal, recomputes bank supply and reuses native Genesis validation. Extend signed native delivery with lock-then-replay rejection, actual signed Citizen lock plus valid EVM call in one envelope, and actual subsequent signed revert contract deployment/call. Verify one canonical 1000 INPI liability, full vault principal, successful/reverted receipt statuses, no extra eligible single-transfer observations, gas sum and deterministic roots. Existing failure case now attempts three principal units to remain demonstrably insufficient. No new minting, production allocation, refund/retention rule or general Vault deployment. (2) Reuse existing native scheduled SDK Monetary V1->V2 registration through installPrivateMonetaryMigration, preserving the prior native upgrade worker wrapper. New TestNativeEVMFundedMigrationSnapshotCandidate extends existing real native snapshot test: actual directly funded and locked Citizen fixture, two stored contracts and signed direct VM operations; schedule x/upgrade at height 4, verify V1 at 3, run existing state migration with V2 module at 4, check only Monetary version changes and done height, preserve liability and exact pre-existing contract slots, execute again with nonce/fee reconciliation, commit height 5, transfer real SDK snapshot into fresh DB and reopen, compare AppHash, supply inventory, ledger, gas, code, both slots, nonce, custody and V2 version/done height. Existing V1 snapshot test retained. This is a serial native ABCI migration and query recovery, not a simultaneous four-validator state-changing upgrade, not a new binary in this test, not registered EVM delivery after snapshot or authenticated P2P state sync. Prior verified four-node replacement uses identical state semantics; integration of the two is still open. (3) Extend existing EVMBlockGas with AdmitCombined (declared VM budget must fit existing block budget and SDK transaction gas remaining), recheck actual gas before final charge, bound signed delivery/precompile native bank inventory to 4096 total coin rows (including non-native), fail closed without partial inventory, verify actual bank fixture rejects deliberately smaller/invalid limits. Existing Monetary archive and Citizen history/owner bounds remain unchanged. Exact Go 1.23.2 local blobs 74865bb32c242b9ff3667922fa65a6d943aba113 and 1b42fb8aeb5a1a0dd7ccecfd8c9e8ace69763b17 passed TestEVMBlockGasBudget, TestEVMCombinedGasAdmission and go vet. These are conservative disposable limits, not a complete production resource meter, capacity policy or indexed custody system; new SDK/VM code not locally compiled/executed. Candidate launcher now requires twelve named tests plus combined gas test, executable migration and four archived proof checks. No tracked production dependency changes, economic policy change, new gate closure or activation. Scores remain 70/25/35. Next: verify current CI, fix failures, combine real scheduled state-changing migration with four native validators (coordinated preheight handoff, same historical proof and all post-upgrade roots), fund liabilities in network host and establish indexed, metered runtime with explicit capabilities. Keep F/H/SC and K obligations open until evidence.


### 2026-12-25 — Batch 01 harmonization: funded four-validator scheduled Monetary migration and bounded persistent EVM review

Concurrent main advancement from `a926e6d46896d75ff1245a031dd96710eb4c4fc5` to `c2b390a029d1c10e5501eac6af9aba6c8c2429f9` was detected before publication. All concurrent changes retained, including fundedNativeEVMGenesis, signed Citizen lock/replay/VM-revert test, new funded serial migration + snapshot test, shared installPrivateMonetaryMigration, 4096-row bank limit, combined gas admission and final SDK gas check. Previous a926e6d actual eleven-test candidate CI 51807789049/job 160165530821 passed including FourProcessMonetaryNetwork (48.90s), ordinary network (40.61s), separate executable two-binary scheduled migration and four archived receipt proof checks; artifact 17856299603. Concurrent revision CI 51810278467 pending at inspection; its new tests are not claimed passed. Three incremental extensions: (1) Reuse the concurrent funded Genesis helper for the native four-process network, sign Citizen lock alongside first EVM deployment (after lazy initialization), check exact 1000 INPI custody bank membership plus Citizen journal and owner binding before and after the planned migration against authenticated quorum roots, and additionally reject a direct vault debit in discarded serial test cache. General Vault and other module liabilities are still outside this fixture. (2) Reuse the shared Monetary migration registration rather than introducing a second migration implementation: factor registerPrivateMonetaryMigration with explicit early successor admission, retain original lifecycle before H and existing UpgradeV2 lifecycle at/after H. Disposable native Genesis hook schedules x/upgrade at fixed test height 90, prior four-signature admission plan pins that height; source has no successor handler, all replacements must occur before H and after verified checkpoint, successors inspect actual pending schedule and V1 version before joining. At H-1/H require native monetary V1/V2 memberships and exact supply/Rarity values, signed adjacent headers from pinned equal-power Genesis set, matching roots and settlement across four processes, SDK AppliedPlan height and ModuleVersions responses, preserved Citizen principal/journal/binding; final signed EVM execution after upgrade and historical receipts. Public node-zero migration-boundary.json contains signed headers and proof rows; independent standalone replay verifier remains open. This is a private scheduled Monetary schema transition in existing EVM fixture network, not an EVM state migration or production release. (3) Retain concurrent AdmitCombined, final SDK gas check and 4096-row bank bound; unify bank bound constant with new review budget; additionally require bounded SDK envelope (65536 bytes), Ethereum transaction (4096 bytes), declared VM gas (500000), SDK gas remaining, claim count (4096) and persistent EVM store (4096 rows, 4 MiB total key/value bytes) before/after accepted message including receipt. Count keys and values overflow-safely, fail closed. Local Go 1.23.2 TestEVMReviewRuntimeBudget and go vet passed after reconciliation, exact blobs 03a95374ac351ef7626eaf7cd3ab8943e7ec6e2d and e9820e1d433d2d5d18d8fff24d488758bccf52d5. Existing expensive full-inventory and Monetary archive scans remain; not complete resource pricing, consensus meter or production capacity. New SDK/network code not locally compiled/executed; candidate launcher retains all twelve concurrent named tests, combined gas and new budget test, prior proof/migration checks, plus required network migration log and archived boundary data. No production go.mod/go.sum edits, economic policy change, new gate closure or activation. Scores remain 70/25/35. Next: verify current CI and fix failures; independently replay signed boundary evidence, extend funded custody to other authorized modules, replace whole-state diagnostic scans with bounded incremental invariants, general production runtime/receipts and native write gateway remain P0. Keep F/H/SC and K obligations open.


### 2026-12-25 — Local Mac synchronization and module inventory

Retain current main `59a3a8a57b8452a2b5d0200fcec7d579daeca41c` with scheduled native test migration, funded custody and runtime budget. Previous a926e6d eleven named EVM tests passed; the new scheduled network migration CI (51811049111) was still running during this local operations review. No further consensus changes while awaiting it. Three local improvements: (1) document clean-worktree main-only fast-forward synchronization and managed stop/rebuild/start without resetting the existing million-slot Genesis or validator state; (2) add read-only chain/explorer/module_check.py, verifies expected chain ID via RPC and REST, positive synced height, bounded committed SDK module version inventory (including legal version zero), duplicate/missing core entries, four separate Studio flags and explicit visual opt-in; (3) add four synthetic regression tests, automatically included in existing Explorer CI discovery, and integrate the new check with the existing local acceptance procedure. Local Python unittest passed 4/4; exact blobs 093789c3b72dd17b50675262b9789870f8d2813e and b4e9b3f049bb5c4dcb3bd6debcda4fbb5d37007a. This is read-only version/flag observation, not cryptographic proof of all module behavior or production authorization; actual Mac services and data not accessible from the review environment, live verification remains outstanding. Do not register native candidate, Citizen or EVM fixture modules into the existing ordinary node. No migration, payment, reset or gate closure. Independent migration artifact replay, additional funded custody modules and incremental invariant review remain P0 after exact CI evidence. Scores unchanged.


### 2026-12-25 — Mac live acceptance, canonical capability paths and exact-height upgrade registration

Operator supplied terminal evidence at `abd86a7d4e2900d30eb1e62f316634227c292f95`: clean fast-forward to main (772 files changed relative to the old checkout), ordinary local chain inpinity-pyramid-1 rebuilt with Go 1.27.4 darwin/amd64, running at observed height 20105, one validator, 1,000,000 slots and matching reference, 23 persisted SDK version entries (including version-zero entries), all four Studio flags true. Existing local_check returned PASS chain and PASS ai, 36 lessons, 31 contexts, five dictionary candidates and unchanged memory. Regular go test ./... passed all reported test-bearing packages except chain/scripts TestTypedCapabilityInventory: source outside review root; no vet failure output supplied, do not claim independent vet exit status. Actual Mac processes, database and logs not directly accessible; evidence is operator-reported. Repository checks for abd86a7 (51812301116) passed. Native candidate at predecessor 59a3a8a (51811049111/job 160175938197) compiled and passed eleven of twelve named tests including funded serial snapshot migration, but native four-process successor remained at height 12 waiting for 14 while other nodes attempted height 90; artifact 17859500147 retained. Cosmos SDK v0.55.2 x/upgrade/abci.go explicitly rejects a handler registered before its scheduled trigger. This explains the likely early replay rejection; the noisy final log tail does not itself contain the exact SDK error. Three corrections/extensions: (1) Canonicalize typed scanner review root and listed directories, accept equivalent macOS /var and /private/var aliases while rejecting out-of-root sources, traversal, nested directory links and nonregular source files; report go list stderr. Isolated exact path-helper regression and Go vet passed on Linux Go 1.23.2; full alias inventory regression added, Mac and exact CI rerun required. (2) In tagged disposable successor only, retain old Monetary lifecycle before H and defer installing the existing scheduled migration handler until H through a private wrapper of the original SDK upgrade AppModule.PreBlock. Verify actual stored name/height and reject skipped height; delegate to unmodified SDK PreBlock, no skip or production code change. Existing funded snapshot test now exercises pre-H replay with handler absent, H activation, V2 state and recovery. Network waits have bounded stage diagnostics. Actual four-process run must confirm the fix. (3) Add independent ordinary checkpointverify --evm-migration-boundary GENESIS_FILE GENESIS_SHA256 OWNER_HEX HEIGHT, reusing fixed four-validator adjacent signed-header validation and exact Monetary membership V1/V2, Citizen profile/journal/binding and bank vault proofs at H-1/H. Bind owner to prior verified receipt relayer in CI, compare linked headers, unchanged principal and history, ordinal and external burn; reject wrong version, owner, height and mutated vault proof in actual network test. One selected funded lock, not maturity, all claims, upgrade authorization or production proof. New archive contains profile proof and is independently replayed by untagged CLI after successful network run. No locally compiled SDK changes, exact-revision CI required. No gate closure, no production activation, no tokenomics change. Scores 70/25/35 unchanged. Generalized funded Vault integration and incremental invariant replacement remain open, do not broaden runtime while migration CI is red. Reference: https://github.com/cosmos/cosmos-sdk/blob/v0.55.2/x/upgrade/abci.go (PreBlocker rejects BINARY UPDATED BEFORE TRIGGER).


### 2026-12-25 — macOS green, module health and incremental custody review

Operator-provided terminal output at 4f6f9bab52cd0061d6b556b8519e52348e2957d6: all four targeted capability tests passed (including the macOS canonical path regression), every regular test-bearing Go package passed, and the chained go vet invocation reported no error. Previous local chain/AI system evidence remains distinct. GitHub repository checks 51815792114 passed 4/4; native candidate job 160191044498 (51815792109) passed 11/12 tests, including funded snapshot migration, and all four successor workers reached at least height 92. The boundary test failed at line 511 comparing equal hash bytes with distinct Go types ([]byte versus HexBytes). Replace those assertions with bytes.Equal and explicitly verify header hash against signed block ID; no cryptographic check removed. Complete archived boundary proof and standalone replay still require passing CI. Three approved extensions: (1) read-only Module Health page /explorer/module-health.html and fixed /api/v1/module-health route reuse the existing module_check observation logic, show version entries and Studio enabled/disabled flags (uint64 decimal strings to avoid JS precision loss), no inferred functionality or activation, fail closed on unavailable source. Existing Control Center links to the page; Python server and JS inspection tests added to CI. (2) ComposeNativeCustodyReview combines explicitly selected module sources at one expected checkpoint, rejects missing/duplicate sources, mixed identities, wrong claim provenance and overbooking shared bank balances. Synthetic five-domain Citizen/Vault/Rarity/Liquidity/Creator tests only; actual source completeness and authenticated state remain host obligations, no new ledger or payout rights. (3) NativeCustodyReviewIndex initializes from full validated balances and fixed claims, stages up to 4096 ordered native transfers with exact touched balances, unchanged supply and per-step custody coverage, rejects underfunding even if later restored, publishes only after all checks, retains full reconciliation for omitted writes or claim drift. Add shadow comparison with actual funded Citizen claims and EVM fee movement in existing tagged migration snapshot test. No production authorization, consensus index, mint/burn, claim mutation, persistent index, concurrency or complete observation proof; full scans retained. New changes not locally compiled/executed (container cannot reach GitHub, Go 1.23.2 only); exact revision CI and Mac rerun pending. No mainnet activation or gate closure, no changes to existing economics. Scores 70/25/35 unchanged pending formal integrated production acceptance. Next: finish signed boundary replay, actual authenticated custody adapters for additional modules, persistent incremental journal with completeness proof and restart/replay, and bounded performance measurements.

### 2026-12-25 — Abend-Audit: nächste Produktionsabnahme

> **Abend-Audit 25.12.2026:** [Aktuelle Evidenz, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--abend-audit-und-priorisierte-mainnet-konsolidierung). [`de5dc6a`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51817481173/job/160196456332) bestand alle 12 nativen Kandidatentests einschließlich der Vier-Prozess-Migration bei H=90. [Der getrennte Replay von `79c9df8`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51818868252/job/160200878207) bestätigte das Originalarchiv und lehnte alle vier Negativfälle ab. [Batch 01 und Journal](PRODUCTION_HARMONIZATION.md#custody-und-journal-am-25122026) · [Banknachweise und Zahlungsjournal](PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026) · [SDK-Journal und wechselnde Citizen-Ansprüche](PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche) · Im SDK-Test stimmen bei H32 drei Creator-Zahlungen und drei Citizen-Bewegungen mit dem gespeicherten Journal überein. Die Hybrid-Liquidität nutzt getrennte Testwerte. Der gemeinsame Nachweis aller fünf produktiven Quellen bleibt offen. Originalmatrix 106 Teilziele / 267 Teilstände / 18 ohne Abnahme. Scores 70/25/35 bleiben qualitative Produktionsbasis; keine Gate-Schließung.

P0 zuerst: korrigierten 12-Test-Lauf, vier Validatorzustände und ungetaggten Boundary-Replay vollständig bestätigen. Danach authentifizierte weitere Custody-Domänen, persistentes inkrementelles Journal und reguläre VM. Keine Runtime-Änderung durch diesen Audit.


### 2026-12-25 — Green scheduled native migration; persistent invariant review and owning-keeper adapters

Retained concurrent documentation-only main advancement to `b038ad7ca08c622c2837a82595b0a8278e1df56e`. Exact predecessor de5dc6ad0f6011cf0de693c199c17ff306993e7c EVM candidate job 160196456332 / run 51817481173 completed successfully: all twelve named tests, funded snapshot (2.62s), ordinary four-process network (49.20s), native four-process network (137.60s), explicit scheduled Monetary V1 -> V2 at height 90 with four matching authenticated roots and unchanged funded principal, independent CLI boundary/receipt verification and separate executable two-binary migration (actual_evm_execution=true). Artifact 17860039908. Upstream reference job 160196456632 also passed. Repository checks 51817481319 passed 4/4; four Go network/recovery jobs 51817481211 passed at inspection, general Go and AI still running. No production authorization or formal gate closure inferred from these disposable-network proofs.

Three approved scoped improvements: (1) NativeInvariantJournal bounded to 256 ordered batches; domain-separated entry hashes chain from independently retained initial checkpoint pin to expected head; replay invokes existing incremental index and rejects wrong order, stale head, invalid observations. Save only after full final reconciliation; protected local directory, synced temporary file and exclusive hard-link publication, directory sync, no overwrite; bounded canonical JSON read/replay. Tests cover actual reopen, duplicate/reordered/truncated sequence, wrong head and noncanonical bytes. Funded migration snapshot test saves/reopens a segment for observed EVM fee movement, with local checkpoint/ledger archive pins and full reconciliation. This is diagnostic file persistence, not consensus storage, independently authenticated journal completeness, or a continuous append-only writer. (2) ReviewRarityLiabilities derives unclaimed obligations from the actual owning Monetary keeper's bounded Rarity fund inventory, validates existing fund identity/arithmetic, includes expired open funds until closed, reconciles sum with held reserve and invariant. Existing real keeper lifecycle test checks reserved/claimed/expired and corrupt held state. Existing restored native snapshot combines actual Citizen and Rarity keeper reads at the same local committed checkpoint, with Citizen vault isolation; Rarity is empty in that fixture, positive Rarity exercised separately. No generalized cryptographic complete-state proof or authorization; no invented claim for Creator funding transfers, Vault earmarks or LP vouchers. Those three owning-module adapters remain open until outstanding liability semantics and authenticated provenance are verified. (3) BenchmarkNativeInvariantReview measures full conservation plus coverage versus bounded touched-account review at 1k/10k/100k synthetic accounts, alternating exact transfers and mandatory final reconciliation; records ns/op, B/op and allocations/op in candidate CI artifact invariant-benchmark.log. No gas or real validator throughput claimed, timing excludes index initialization/final scan and does not establish speedup until measured. Local command: go test -mod=readonly -run '^$' -bench '^BenchmarkNativeInvariantReview$' -benchmem -benchtime=100ms -count=1 ./offchain/monetary. New tests and benchmarks authored but not executed locally (container Go 1.23.2, GitHub DNS unavailable). Exact revision CI required. Scores remain 70/25/35 formal planning estimates until systematic reassessment and acceptance. No runtime permission, economics, mainnet, go.mod/go.sum or live database change. Next: verify current tests, retain benchmark data, actual outstanding Creator/Vault/LP adapters with completeness proof, journal segment linking/rotation and independent authenticated checkpoint retention. Keep all F/H/SC/K obligations open unless individually proven.


### 25.12.2026 · Nachweise für F6, H1 und H2

[Einzelprüfungen und Grenzen](PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026). Die gemessene Deckung einzelner Testprofile ersetzt keine Freigabe. Priorität haben die gemeinsame Zustandswurzel, eine vollständige Erfassung der SDK-Schreibvorgänge und ein Journal für veränderliche Verbindlichkeiten. DEC-022 und die Produktionsbewertungen bleiben unverändert.


### 25.12.2026 · Gemeinsame Prüfung bei H32

[Abnahmeprotokoll für c1f5814, 691347a und 3a68013](PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche). Der SDK-Test prüft drei Creator-Finanzierungen und drei Citizen-Bewegungen unter einer Wurzel vor und nach dem Neustart. Nächste Prioritäten sind die Abdeckung weiterer Bankpfade, die Integration der echten Rarity-Verpflichtungen und die Trennung von Testliquidität und nativer Deckung. Die 94 F/H-Gates sowie SC.1–SC.8 und K3/K4/K5 behalten ihre eigenen Abnahmekriterien.

### 2026-12-25 — Deep Mainnet Audit

> **Deep Mainnet Audit 25.12.2026:** [Modul-Scores, fehlende Fähigkeiten, Mermaid, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--deep-mainnet-audit-und-superierung). Basis `580413c`: alle drei Workflows erfolgreich, 13 Jobs PASS/1 übersprungen, 12/12 EVM-Kandidatentests und separater H=90-Boundary-Replay PASS. Keine Produktionsfreigabe. DEC-022 Scope explizit entscheiden.
Nächste P0: vollständige Custody-Quellen und Write-Journal; reguläre VM erst nach Scope und Kompatibilitätsabnahme. Keine Gate-Promotion.

### 2026-12-25 — Batch 01/02: incremental claim lifecycle review

Base: `6139d9d` (repository checks green; Go CI pending at inspection). Three scoped code changes in `chain/offchain/monetary/`: (1) share canonical claim identity and amount validation between full coverage and incremental review; (2) review exact owner-to-custody funding and partial/full settlement of the exact prior claim with staged shared obligations and atomic diagnostic rollback on rejected transfers; (3) add `TestNativeClaimLifecycleReview` for duplicate open IDs, invalid claims, reserve protection, incorrect observations/supply, wrong owner, overpayment, stale partial/full settlement and full reconciliation after each phase. Run `cd chain && go test -mod=readonly ./offchain/monetary -run '^TestNativeClaimLifecycleReview$' -count=1`. Authored tests, exact commit CI pending; no full repository checkout or pinned local toolchain available. Diagnostic only: no keeper integration, historical ID uniqueness after reopening, proof of source completeness, fee atomicity across multiple messages, persistent dynamic journal, new rights or live state changes. Five-source production custody, F/H/SC/K gates, DEC-022 and planning scores 70/25/35 remain unchanged. Next: authenticate real module claim transitions and persist/replay them alongside all authorized bank writes using existing journal and SDK cache.


### 2026-12-25 — Claim cycle DNA, dynamic invariant journal and keeper cross-check

Base `0ae077f`: repository checks passed, four native network/recovery jobs passed, build/test/vet and AI checks still running at review. Three scoped improvements: (1) `NativeClaimCycleID` domain-separates observed opening occurrences from stable claim keys, binds checkpoint/previous journal pin and sequence, rejects stale settlement of a reopened identical claim inside a pinned segment; Citizen's legitimate re-lock remains possible. Initial active claims are re-anchored at each independently pinned segment; global historical occurrence identity across segments is NOT established. (2) Extend the existing `NativeInvariantEntry` with an optional claim change; exact single funding/settlement transfer and observed balances, prior claim, partial/full settlement, old transfer-only JSON and pin unchanged, existing Save/Open and reconciliation reused. `TestNativeClaimJournalCycles` and `TestNativeInvariantLegacyEntryPin` exercise reopen, stale-cycle replay with a recomputed head, wrong direction and legacy pins. This is diagnostic JSON journal, not the compact SDK send journal, production write completeness, consensus persistence, fees/Mint/Burn or an authorization path. (3) `ReviewEconomicCustodyWithRarity` combines existing Citizen roster validation and exact Rarity owning-keeper claim comparison at the same host-selected committed context; tagged funded migration/snapshot test checks restored root and rejects a separately pinned fabricated covered Rarity claim. Actual Rarity is empty in this fixture; Creator/Vault/Liquidity are empty fixture reports, not proven production sources. Tests authored, exact CI pending. No new economic rules, rights, production activation or DEC-022 change; scores 70/25/35 and all unproven gates unchanged. Next: verify CI, bind cycle IDs to authenticated owning-module history across rotation, extend positive actual Rarity and remaining three source adapters, integrate dynamic claims with compact SDK send journal and complete authorized-write observation.


### 2026-12-25 — Verified Citizen cycle provenance and compact SDK journal bridge

Base `eaefaf6`: repository checks passed 4/4; Go and smart-contract workflows still pending at inspection. Three scoped changes: (1) `lock.NativeClaimCycleProvenance` hashes the validated exact opening prefix with chain/genesis/owner, retaining historical identity through append-only release/relock without relying on a segment pin; `VerifyPrincipalCycleWindow` returns active IDs only after existing bank, escrow membership and pinned transition checks. Signed H25–H32 proof window checks stable opening, released states, distinct relock and repeat after DB recovery. (2) Existing proof-backed Creator/Citizen compact-send source comparison additionally enforces strict transaction/message order and sequence; actual Creator funding records remain settled payments, not liabilities. Three Creator payments and three Citizen movements stay source-matched. No new Vault, Liquidity or Creator liability adapter or production completeness assertion. (3) Bridge the three later committed compact Citizen sends from independently captured H24 bank/claim checkpoint to H32, reuse dynamic diagnostic journal Save/Open/replay and reject truncated but internally consistent histories at full endpoint reconciliation; exercise before and after snapshot recovery. Earlier ordinary transfers remain outside that scoped bridge; no compact encoding change, fee path, universal write capture or production authorization. Segment-cycle and keeper-derived provenance remain separate identifiers pending authenticated cross-segment linking. Isolated local Go 1.23.2 provenance test and vet passed with reconstructed relevant existing lock/history functions; full repository and pinned SDK toolchain unavailable locally, exact commit CI pending. No new gate closure or score promotion (70/25/35); no change to economic policy or DEC-022. Next: verify current CI, prove positive actual Rarity and other real liability sources, connect authenticated occurrence IDs across rotated journal segments and cover all authorized writes including fees and mint/burn.


### 2026-12-25 — P0 validator restart CI repair (feature work paused)

At predecessor `eaefaf6`, Go job [160288829320](https://github.com/Xpective/inpinity-pyramid/actions/runs/51846399314/job/160288829320) failed in `native_validator_drill.py:170` during the loopback restart wait. All four fresh observations reported H40 with common H38 AppHash, block hashes and archive pin; the old timeout output did not include requested height, actual authenticated peer lists or the second sampled snapshot. Thus the exact cause of the missing full-mesh gate is not proven. The signed SDK test passed its recorded Citizen/funding stages before the drill. CometBFT v0.40.1 [switch.go](https://github.com/cometbft/cometbft/blob/v0.40.1/p2p/switch.go) documents initial asynchronous dialing and retry behavior including handshake failure and duplicate dial exit; an incomplete peer edge is a plausible liveness risk.

Three repair-only changes: (1) local/private review validator periodically retries absent pinned peer endpoints (five-second cadence, deterministic smaller NodeID owns each edge, existing Comet transport/filters retained); no new endpoints, public RPC, signer exception or production config. `TestMissingValidatorRepairPeers` covers missing/connected/duplicate/unknown/wrong-IP endpoints and ownership. (2) Strict drill gate compares the same accepted monitor/snapshot point including archive pin and all three authenticated enrolled peer links per node, verifies the exact accepted proof snapshots, rejects inconsistent/advanced samples; timeout includes reason, minimum height and peer sample rather than relaxing the 80-second bound or proof requirements. (3) Add negative gate regressions to existing `test_native_local_tools.py` CI discovery. Tests authored; exact revision Go build, private/loopback drill and CI pending. No new Custody feature or audit gate closed. Scores remain 70/25/35. Resume positive Rarity, cross-segment claim provenance and economic liability classification only after green required CI. No mainnet or economic-policy changes.


### 2026-12-25 — Positive Rarity, explicit liability evidence and carried claim cycles

Base `aad4744`: repository checks, Go tests/vet and the previously failing four-slot validator installation/restart step passed; predecessor `bc63c3e` all three workflows successful. New scope: (1) extract `VerifyRarityCustodyAt` from existing combined Citizen/Rarity gate; tagged real signed Rarity service test now compares independent expected positive claims with actual store and proven bank inventory at registration H112, restart, first/full payout and rejected repeat; reject separately pinned omission and altered amount. Existing expiry backlog test checks held roster through failed batch and each processed expiry. No test yet combines positive Rarity and positive Citizen in the same committed root. Rarity reservation/expiry is a change in entitlement, not an owner transfer; do not model it as Citizen funding/refund. (2) reuse the same canonical invariant archive encoding and entry pins; explicit `WithCycles` replay/save/open/recover accepts an independently retained opening-cycle roster and carries active IDs across adjacent pinned segments, including empty segments, partial/full settlements and relock. Legacy fixed-claim rotation rejects dynamic rows instead of silently re-anchoring. Synthetic regression checks stale local re-anchor rejection even with a valid standalone archive and independently pinned endpoint. Existing proof-backed signed Citizen H25–H32 test now seeds seven segment files with the verified keeper opening, reconciles every endpoint, and rejects substituted seed before and after DB recovery. New openings still use a journal-derived ID; global keeper-to-journal identity binding across all versions and source owners remains open. Seed authenticity and full write completeness remain upstream responsibilities. (3) `ReviewKnownEconomicCustody` labels the two actual owning readers separately from the three unavailable sources, rejects unverified positive Creator/Vault/Liquidity claims even with bank coverage and pin, and never treats an empty unsupported report as a proved absence. Existing generic diagnostic API retained. Creator settled funding, Vault earmarks and LP units are not new native liabilities. Real additional source adapters remain open. No policy, consensus registration, signer rights or DEC-022 changes; no new gate closure or score promotion. Tests authored, exact commit CI pending; no full local build.


### 2026-12-25 — Combined positive custody, occurrence links and Rarity entitlement transitions

The previous P0 validator recovery fix `aad4744` passed repository-checks and all six Go jobs; `5149f65` was advanced to main without force. This successor is prepared against that exact commit; do not advance main until its required CI is green. Three narrowly scoped improvements: (1) tagged `TestRegularNativeRarityService/combined-citizen-rarity` uses a separately disposable SDK DB with the existing Citizen store and actual Monetary keeper, a direct isolated Citizen deposit committed at H109, signed Rarity registration and payouts, independently reconstructed expected positive rosters, proven bank balances and common local AppHash before/after restart; omit either source under a recomputed pin and reject. The original pinned Rarity-only identity controls remain. No production service activation, no signed Citizen Msg claim in this combined test. (2) `ReviewNativeClaimOpeningLink` / `VerifyNativeClaimOpeningLink` bind exact adjacent checkpoints, entry pin, full claim and keeper/journal occurrence IDs; replay the real opening and reconcile full endpoint. Existing proof-backed Citizen relock test supplies authenticated keeper history and rejects a substituted prior ID and altered link. The caller retains independent link pins; no durable global registry or universal source authorization. (3) `ApplyRarityReservation` / `ApplyRarityExpiry` and journal reserve/expire operations change existing reserve obligations with exact untouched bank balance, not fictional owner transfers; full payout still uses settle, rejects overbooking, wrong observations, duplicate and stale operations. Old transfer-only archive encoding/pins unchanged. No general mint/burn/fee journal or historical Rarity slot admission proof in the diagnostic index; keeper remains authority. Tests authored, exact CI pending; no full local execution. No new gate closure, production rights or tokenomics changes. Prior qualitative 70/25/35 unchanged.


### 2026-12-25 — Supply transition review, durable active provenance and backed vault classification

Successor prepared against `b621f6d` (which itself requires the preceding `5149f65` CI gate). Three bounded diagnostic improvements: (1) optional `SupplyChange` in the same canonical invariant entry; nil preserves old encoding/hash. Exact independent mint/burn amount, supply and touched-account observations, no underfunded custody burn, no combined transfer/claim mutation, duplicate evidence rejected within segments and bounded recovery range. Existing transfers cover explicit fee sends. Gross mint and combined regular/external burn totals reconciled separately against the existing Monetary membership proof verifier by `VerifyNativeSupplyJournalSettlement` (adjacent roots, explicit schema versions and independent active cycle seed); net-zero unauthorized offsetting rows cannot satisfy unchanged counters. The proof wrapper itself has not yet been exercised in a full live SDK fixture; source-pin authorization, individual passport matching and global replay protection remain open. (2) `NativeEconomicRegistryReview` records only active opening links, not a second balance or claim ledger. Reuse immutable private file IO, externally held checkpoint/registry pins and separately verified occurrence maps; require exact active roster, bounded opening amount, unchanged links across a separately pinned same-height no-economic-change migration. Existing Citizen proof-backed relock test writes and opens the registry; synthetic test rejects overwritten file, stale keeper DNA and altered migration link even with recomputed registry pin. Closed history, independent source proof retention and full-version migration are not completed. (3) `ReviewNativeVaultCustody` derives four distinct configured native account balances from the complete pinned bank inventory, reuses exact 70/20/10 funding/cap recovery, rejects aliases to LP custody/protected reserve claims/unrelated Hybrid claims and subtracts verified Hybrid obligations from the funded credit ceiling. This is a conservative accounting bound, not a payout authorization, LP lock proof, real owning-source adapter or new policy. Test fixtures cover double-commitment, wrong ordinal and fabricated funding. No actual Vault/Liquidity/Creator owning readers added, no new gates closed. All new code/tests authored; exact revision CI and full build pending. Prior audit 70/25/35 unchanged; no production tokenomics, permissions, consensus registration or DEC-022 changes.


### 2026-12-26 — Actual SDK economic rehearsal, closed claim receipts and source observations

Predecessor `5149f65` passed repository-checks, all six Go jobs and SC reference workflow; `b621f6d` advanced to main without force. This successor builds on prepared `4d5e0bd`, not yet published. Three bounded improvements: (1) `reviewNativeSupplySDKCache` extends the existing regular native release lifecycle with actual SDK Monetary emission, six ordered bucket allocations, regular burn, fee-collector send and voluntary burn with stored passport, exact independently planned movements and whole bank observations after each economic phase, gross/burn counter reconciliation, immutable journal reopening, duplicate burn rejection and parent-cache rollback. Existing keeper checks intermediate emission/burn operations; journal intermediate values are expectations, not independently captured writes. Direct privileged test calls only; no signed fee/EVM route in this rehearsal, no committed H+1 proof for the new sequence. (2) `ReviewNativeClaimClosure` requires adjacent checkpoint pins, verified active registry, original occurrence, full settlement/expiry and exact replay; archive receipt pins preserve opening and closing identities; save/open reuse immutable protected IO. Regression extends the synthetic no-economic-change migration fixture through close, restart, wrong pin, stale ID, partial close rejection and distinct relock. No global historical archive completeness or spent-ID store; external pin retention and source authentication required. (3) `ReviewNativeReserveInventory` checks the existing six owning Monetary reserve balances and Rarity held roster against proven bank inventory in the real Rarity service test; validator funds are not evidence of actual planned Vault funding. `ReviewNativeFundingPayments` derives completed Creator payment totals/IDs directly from the validated owning store and checks them against existing committed proof-backed signed transfer records; rejects wrong Genesis. Historical payments are not liabilities. Real Vault and Liquidity owning entitlement adapters remain absent; Creator payment evidence is not complete liability coverage. No new mint permissions, policy or consensus registration; no gate or score promotion. All new tests authored, full local build and exact revision CI pending. Keep the two prepared predecessors separate and only fast-forward main once each preceding required CI is green.


### 2026-12-26 — Committed supply proof, replay archive and scoped vault lifecycle

Prepared against `7ddb1a5`; main remains gated on `b621f6d` and each intervening predecessor. (1) Existing regular native lifecycle now captures local committed H3/H4 bank membership inventories plus Monetary V1 ledger/supply/Rarity proofs and independently plans scheduled mint, six allocations and regular burn for H4; `VerifyNativeSupplyJournalSettlement` is exercised with rejected stale proof, incorrect schema and omitted operations. Fresh DB replay also checks H4. No signed Comet header, external burn passport or signed EVM fee in this specific committed transition; prior discarded-cache rehearsal remains separate. (2) Bounded cumulative `NativeEconomicReplayReview` keeps sorted source-domain IDs (burn operation, creator funding allocation, keeper and journal closure) with evidence pins; immutable IO, independently retained prior pin, adjacent checkpoint continuity and existing same-height no-economic-change migration review. Duplicates are rejected even with changed evidence digest; no pruning at 4096 records. Source authentication and complete historical admission remain external; not a production spent-ID store or universal interception. Synthetic tests include closed-claim dual keys, restart and migration. (3) `ReviewNativeVaultFundingTransition` and `ReviewNativeHybridDebit` reuse current policy, existing exact funding/recovery budget, complete bank conservation and unchanged claim roster. Reject overcommitment, unrelated debit, unauthorized claim release and incomplete LP supply coverage. Transfer-only fixture, no general swap execution, no proof of actual LP lock or risk admission, no actual owning Vault/Liquidity stores. Existing reward policy unchanged. All new tests authored, exact CI pending. No new gate closure, production authority, tokenomics or score change. Keep main fast-forward sequence; avoid treating a prepared commit as published or a successful fixture as universal evidence.


### 2026-12-26 — Required CI repair: committed supply transition inventory

Main `443a86a` exposed a failing `TestRegularNativeReleaseBlockLifecycle`: run 51863814169, job 160344698439, Go tests, `native_supply_committed_test.go:80`, "incremental reconciliation inventory". The preceding actual SDK discarded-cache emission/fee/burn rehearsal passed. The old H3/H4 fixture assumed emission was the only native movement; exact account divergence was not logged, so the precise cause remains unconfirmed. Cosmos SDK v0.55.2 distribution AllocateTokens explicitly sweeps the previous fee collector balance after Monetary BeginBlock. The correction plans that transfer from the independently proven start state, explicitly tests H2/H3 with the signed fee and H3/H4, checks every positive transfer event against the separately planned sequence, permits only the known empty collector/distribution sweep when starting fee balance is zero, and prints the full expected vs actual bank map on mismatch. The same strict journal, gross/burn counters, independent membership verification and deterministic H4 replay remain required. No arbitrary end-delta repair, no skipped assertion, no production permission/policy changes. Exact fix not yet CI-confirmed; if still red inspect the actual bank map and events rather than claiming success. No formal gates or audit scores changed.


### 2026-12-26 — Exact committed validator distribution regression repair

Required Go CI on main `2ac2af1` failed at `native_supply_committed_test.go:119` for H2/H3 (run 51865258868, job 160349371889). The new diagnostics establish the missing leg: the expected validator reserve 45 INPI was absent in the actual inventory, and the SDK distribution balance was 90.01 rather than 45.01 INPI. The exact ordered transfer events show 45 INPI from monetary_validators to distribution after the six issuance allocations, then the 0.01 INPI fee collector sweep. This matches `keeper/native_profile.go:SettleNativeBlock` -> `AllocateDecidedCommit` -> `AllocateValidatorReward` in `keeper/distribution.go`; SDK distribution subsequently sweeps the previous fee collector. The earlier discarded-cache emission/fee/burn rehearsal passed; it did not include decided-commit allocation. Correct the independent expected plan (not the runtime) to include the scheduled validator transfer, authenticate `validator-reward/v1/%020d` against each actual committed root using the existing membership verifier, compare the value to the scheduled allocation, and reject old/altered allocation proofs and missing transfer events. Both H2/H3 and H3/H4 still require full bank reconciliation, actual transfer events, gross/burn proof verification and deterministic database replay. No assertion weakened, no tokenomics/consensus wiring changes, no productive payout authority or formal gate closure. Exact fix CI pending. The 16-file compact replay core and funded entitlement successor remain separate until this repair is green.


### 2026-12-26 — Compact persistent replay core, entitlement budget isolation and SDK recovery candidate

Prepared as the single successor to CI repair `2ac2af1`; publish only after its required checks succeed. The previously local pure-Go replay core is now transferred into `chain/x/monetary/replay/` with all 16 source SHA-256 digests verified against the tested bytes (including updated compact recovery files). This is private review code, not a registered module. (1) `StageCompactInsert` authenticates the previous sparse root, externally expected count, absence proof and affected compact forks before writes. Canonical 2N-1 fork/leaf nodes plus head, same root as previous sparse implementation; dedicated-store exact visitor checks every key including head, rejects hidden foreign/orphan keys and missing/altered nodes. Local Go 1.23.2 standard-library tests: 19 main tests passed, Go vet passed; 1,024 identities: 2,048 compact keys (including head), 253,023 expanded nodes, 336,803 raw key+value bytes, 10.89 avg / 16 max writes per insertion. Optional 10,000 test: 20,000 compact keys, 2,438,322 expanded nodes, 3,289,907 raw bytes, 14.17 avg / 19 max writes, build 3.632s, full audit 0.407s; timing before final exact-head visitor tightening, not SDK DB disk space or TPS. Prior independent million-record archive test remains separate. Four independent OS process workers, 128 then 256 identities each, permuted insertion order, restart from local file snapshots, identical roots and exact canonical contents. Not Comet validators. Actual IAVL/LevelDB multistore cache and reopen test authored in `compact_sdk_test.go`, including discarded companion marker; SDK execution pending, companion is not BankKeeper. The earlier uncompiled SDK source-admission/bridge and five-source fixture package is deliberately not yet included; stage only tested core plus narrow SDK acceptance test. (2) `ReviewNativeHybridEntitlementTransition` uses existing policy/funding state and exact full checkpoints for reserve (no funds move), release (no funds move), partial and full settle (exact custody-to-owner transfer and existing budget Spend). New reservation must fit aggregate burst/day/year capacity AFTER prior obligations, plus per-transaction limit; prevent unrelated debit, wrong recipient, stale prior claim, wrong LP coverage and missing evidence pin. Existing HybridCreditCeiling now subtracts obligations from aggregate remaining budget as well as physical balance, with zero floor. This is intentionally conservative, not a payout authorization or guaranteed reservation through rollover. Actual owning writer, authorization, LP lock, risk and replay admission still missing; source pins alone authenticate nothing. New monetary tests authored, actual CI pending. (3) SDK recovery acceptance and independent process model as above. Actual four-validator economic state sync not yet proven. No new permissions, emissions, registered modules, policy change, production gates or score promotion. Both READMEs and planning/audit docs updated here.


### 2026-12-26 — Rebased compact replay acceptance and authenticated Creator source

Rebase the single prepared compact successor onto `0b35a92`, preserving all locally tested core bytes and the latest committed-validator-distribution repair. Add `VerifyCreatorFundingRecord` using the existing projects-store membership verifier, independently selected checkpoint, host-selected exact owning record, canonical allocation/amount/origin, chain/genesis/destination and later-height checks. This read-only adapter does not authorize any bank call or launch. Extend the existing signed SDK Creator funding fixture AFTER exact committed send-roster reconciliation: three actual historical payment records derive stable replay IDs, reject altered proof, wrong root/genesis and changed record, stage the identities in four independent actual SDK IAVL/LevelDB stores, discard a staged third insert, commit/reopen the two-record prefix, reject a duplicate with changed evidence, append the third, verify all memberships and exact node roster, compare final Merkle roots and multistore CommitIDs. Existing actual source fixture is repeated after snapshot; this adds no live app storage or transaction route. SDK tests authored, not executed. Four IAVL stores are NOT four CometBFT validator processes. Burn/closure authenticated admission and actual network consensus drill remain open. Local standard-library replay core independently rerun (Go 1.23.2, 6.245s; go vet succeeded; optional scale and worker entrypoint skipped as designed, four-process recovery test passed). No production mint, transfer authority, tokenomics, or gate/score promotion. Do not fast-forward until repair's exact required checks are green.


### 2026-12-26 — Authenticated burn memory, full Citizen closure and committed replay migration

Predecessor `0b35a92`: exact required Go CI 51866251899 (6/6) and repository checks 51866251865 succeeded. Compact core / Creator admission `7dadc6e` was fast-forwarded directly to main; new Go CI 51912059460, smart-contract CI 51912059431 and repository checks 51912059459 apply to that exact revision. New successor must wait for these triggered required workflows. At preparation, repository checks, signed Creator regression, Go tests/build, four independent network/recovery jobs and upstream EVM reference job passed; remaining jobs still running. No gate/score promotion.

1. `VerifyBurnPassportMembership` and `VerifyBurnSource` reuse the existing SDK proof runtime and historical scheduled gross/regular burn counters. The trusted host explicitly chooses the mounted store, operation ID and committed root; the ordinary proof API remains fixed to the native module. Reject noncanonical, legacy/zero, wrong-version, wrong-key, altered and historically inconsistent positive burn passports. This is per-record membership, not complete interval audit or upstream authorization. Extend actual signed governance cancellation fixture (H4/H5, one native INPI burned) to query the real passport and ledger/bank membership proofs, compare amount/kind, reject tampering and stale proofs, and reject re-import under a later root using the same stable identity. SDK execution pending.
2. `VerifyClosureSource` reconstructs a full disposition from the existing checkpoint/registry/journal review and admits only Citizen or Rarity. `RegisterCompactClosure` requires two consistent closure records in a single child cache and discards both if either ID is occupied. No new claim or payout. Local pure-Go core: 20 main tests passed, 5 optional scale/worker tests skipped, 5.716s, Go vet passed (Go 1.23.2, isolated exact core plus new pair and semantically equivalent head decoder refactor). New pair test demonstrates rollback when the second ID is occupied, mixed evidence/stale root/replay rejection and stable IDs at successor root. The signed Citizen H24-H32 fixture now reconstructs the original H25 opening with a distinct real journal ID from independently retained checkpoints and proven keeper history, carries it through the rejected refund at H28, admits only the full H29 refund, rejects a partial settlement and future relock cycle, then registers both IDs in an actual separate SDK cache. This actual SDK test is written, not executed. Rarity has the generic closure adapter but the corresponding authenticated actual Rarity occurrence fixture remains open.
3. `VerifyCompactRootMembership` checks the exact dedicated head key, count and sparse root against a host-authenticated committed AppHash using existing IAVL membership. Extend the real two-binary scheduled SDK V1/V2 migration fixture (H4/H5/H6) with a dedicated compact store, four synthetic historical identities, complete roster/individual memberships and real head proofs at each committed root. Reject wrong root/count/store and changed-evidence replay; compare root/count through upgrade and restart. Synthetic records are not actual burn/claim provenance. This is SDK migration test preparation, not CometBFT network integration. Actual four-validator compact-store wiring, authenticated live header sequence and state sync/cold restore remain required.

All new SDK and tagged migration tests require repository Go 1.26.11 and are not yet executed. No module registration, production spend/mint rights, actual tokenomics, or consensus parameters changed. Complete five-source custody remains 2/5; Creator historical payment proof is not a liability roster. Both READMEs and planning/audit docs kept in sync.


### 2026-12-26 — Private EVM replay consensus, Rarity disposition provenance and owning-source boundary

Predecessor `7dadc6e` passed all three triggered workflows (repository 51912059459, Go 51912059460 6/6, SC 51912059431 including archive replay; historical replay skipped). `bce56b3` fast-forwarded to main with 19 files. Its own repository checks 51916514144, Go 51916514179 and SC 51916514145 must pass before publishing this successor. At preparation the ordinary Go tests/vet/build, signed Creator regression, four independent network/recovery jobs and native EVM candidate job passed; remaining required jobs still running.

- **Authenticated consensus root bridge / signed EVM boundary:** append private `evm-receipt` kind to the existing replay codec; previous four kind indexes and paths unchanged; no new capability grant. Old readers do not understand the new kind, so the two disposable binaries are built from the same source revision with the existing distinct successor flag. `EVMReceiptRecord` binds signed tx hash, chain and app-state genesis pin to stable ID and canonical receipt bytes to evidence. Actual private `registerNativeEVMReview` optionally mounts a dedicated replay fixture; after successful existing signed delivery and bank/keeper checks, stage receipt memory in the SAME message cache. Later SDK message failure discards receipt, memory, and bank writes together; ante fee/sequence semantics unchanged. Existing two-application signed regression now checks exactly eight expected receipts and the complete compact roster (including VM-reverted receipts; failed SDK messages must not add records), along with previous supply/claim/gas/nonce checks. The four actual CometBFT network workers mount this dedicated store only in native private test mode. Coordinator reconstructs exact submitted receipt prefix from IAVL memberships at signed H/H+1, verifies head/root/count and sparse membership via `VerifyNativeEVMReplayProof` using the existing fixed genesis quorum and envelope verifier. Compare identical roots from all four nodes and after restarts, including V1/V2 scheduled binary migration boundary; wrong count, tampered head and sparse proof rejected. This is authored, not executed. No daemon registration, public RPC, additional payout, mint, or mainnet authorization. Full cross-source economic atomic gateway and dynamic validator trust still open.
- **Rarity provenance:** `VerifyRarityDisposition` verifies two adjacent committed fund memberships, immutable original fund/ordered owner amounts, one exact claimed-flag change and remaining delta for settlement, or expiry with no paid flag. Stable keeper cycle includes genesis, immutable fund and selected owner. Extend signed H112-H115 Rarity fixture to prove each payout and reject changed proof, misclassified expiry, reused prior proof and duplicate payout. Existing actual fee-adjusted owner balance and roster checks retained. This proves selected fund disposition, not all bank movements during emission/fee blocks, and does NOT yet derive authenticated journal cycle/dual closure for Rarity. Actual expiry proof case also still pending.
- **Five-source boundary:** `ReviewAllNativeOwningCustody` requires trusted actual Creator/Vault/Liquidity readers and exact independent claim roster matches in addition to existing Citizen/Rarity owners. Combined fixture explicitly rejects missing readers. No fake empty owner report, reserve earmark or settled Creator payment treated as liability. Actual productive owning writers/readers for those three sources remain open; current complete owning sources 2/5.

Local isolated standard-library replay regression: reconstructed 16 previously transferred digest-checked files, applied exact kind/codec updates and existing head-decoder refactor; new kind test passed, 20 main tests passed, five optional scale/worker tests skipped, 6.887s, Go vet passed (Go 1.23.2). This local run did not include new SDK adapters or the previous SDK-linked claim tests; no full repository checkout (GitHub DNS unavailable), repository requires Go 1.26.11. All new SDK/CometBFT/expiry cases need actual CI. No formal gate or audit-score promotion. Both READMEs and planning/audit docs kept in sync.


### 2026-12-26 — Sequential validator trust, persistent hybrid owner book, and compact work guard

Predecessor `bce56b3` passed all three triggered workflows (repository 51916514144, Go 51916514179 6/6, SC 51916514145 including archive replay; historical replay skipped). `16ae14e` was fast-forwarded to main with 17 changed files. Its own repository 51919269267, Go 51919269388 and SC 51919269300 checks are required before publishing this successor. At preparation repository checks, Go tests/vet/build, signed Creator regression, memo-network, P2P state sync and SDK snapshot jobs passed; other jobs remain running.

1. **Dynamic validator trust (bounded review):** `VerifyDynamicHeaderWindow` reuses CometBFT v0.40.1 `light.VerifyAdjacent` rather than implementing a new signature algorithm. Require externally retained chain/genesis/header anchor, independently chosen clock, trust period strictly shorter than unbonding period, maximum one-minute clock drift, minimum accepted state height, exact target and 2–256 consecutive headers, at most 100 unique positive-power validators per step. Validate current/next validator commitments and explicit last-block/commit linkage; authenticate state H using following signed H+1. Authored signed test rotates an entire four-member set into a weighted five-member set (synthetic mock keys), rejects rogue self-signed set, stale/future headers, wrong anchor, wrong roster, gaps, and rollback height. Deliberately strict historical canonical commit linkage; no skipped headers, witness/fork detection, persistent trust-anchor advancement, dynamic live validator proof, or live IBC mutation. Upstream reference: https://github.com/cometbft/cometbft/blob/v0.40.1/light/verifier.go. SDK execution pending.
2. **Hybrid owner architecture:** `HybridOwnerBook` stores original fixed claim, origin operation, remaining, paid, released, status, sorted retained IDs and operation tombstones. Refactor existing native hybrid reservation check to share the same aggregate budget predicate. No reopening a closed claim, no reusing operation IDs, stale amount or overbooking credit/day/year/per-tx; exact amount conservation and actual balance/budget reconciliation. Explicit current review bounds 4,096 historical rows and 8,192 operations (fail closed; no pruning or indefinite growth promise). New pure test authored. Extend existing actual SDK BankKeeper synthetic-denomination test: reserve, late rollback of bank debit, partial/full payout in a discarded child branch, then release on retained path, commit and restore closed tombstone, reject reopening. No active book left during the existing trade test. No production uinpi writer, signer/admission, LP lock, risk, actual owner source installation or new monetary authority. Actual Vault/Liquidity/Creator owner sources still missing; complete production custody remains 2/5. SDK execution pending.
3. **Compact work guardian:** `StageCompactInsertBounded` counts logical Get/Set and key+value bytes; buffers writes until all limits and insertion checks pass, then publishes in existing order inside caller's atomic cache. Structural private ceiling 260 reads, 258 writes, 1 MiB read and write bytes each; not gas parameters or a production throughput guarantee. Integrate into existing private EVM receipt staging. Local reconstructed standard-library replay core (Go 1.23.2) with exact new source/test text: 21 main tests passed, 5 optional scale/worker tests skipped, 5.843s, go vet passed. New 128-record regression compares exact store/roots with original insert after each record; measured maxima 13 reads, 2,150 read bytes, 12 writes, 2,216 write bytes (separate maxima); all four deliberately restrictive budgets and replay reject without store writes. New actual SDK finite-gas-meter 128-record IAVL test authored to log total/mean/max SDK KV gas and verify budget rejection. CPU hashing, IAVL disk amplification, EVM gas, whole block performance and actual out-of-gas rollback still need their own measurements; no fake gas numbers.

No formal gate or audit-score promotion, no new branches, no daemon registration, no change to issuance, monetary percentages, or payout permissions. Repository Go 1.26.11 required; local full SDK build unavailable. Both READMEs and planning/audit docs kept in sync.


### 2026-12-26 — Persistent trust cursor, authorized hybrid settlement review, aggregate execution budget

At preparation main `16ae14e` passed repository checks 51919269267, SC reference/native candidate/archive workflow 51919269300 (historical replay skipped), and 5/6 Go jobs in 51919269388, including complete main Go build/test/vet and migration. AI multi-epoch remains running. Predecessor candidate `a74ee45` is separate and must receive its own required green CI before this successor may be fast-forwarded. No formal audit gate promotion.

1. **Trust history and fork guardian:** `AdvanceDynamicTrustCursor` verifies two complete consecutive paths using the previous upstream adjacent verifier and retained cursor pin. Match the retained anchor AppHash; require increasing state height and nondecreasing host clock. If both paths authenticate but disagree, freeze at the first differing signed header, keep the old state and store sorted conflicting header hashes; return a successful frozen result for persistence. Invalid peer evidence does not freeze or advance. `NativeTrustCursor` uses existing immutable private archive IO with canonical bytes and independently retained latest pin; no overwrite, no automatic unfreeze, no automatic witness selection, no live IBC mutation or fork-report transaction. Signed synthetic rotation/fork/reopen and stale pin tests authored, not executed. The coordinator must persist the result and retain its newest pin externally; the file alone is not anti-rollback.
2. **Authorized hybrid owner settlement:** `ReviewAuthorizedHybridOwnerTransition` binds detached Ed25519 intent to exact chain/genesis/policy/before checkpoint, externally authenticated source pin, ordinal, nonce, role, owner/claim and amount. Host must bind the independently registered admission key to reserve and owner key to settle/release. Reuse original full native checkpoint and LP-coverage verifier plus existing owner-book planner; exact before/after hybrid liability rosters and equal budget deltas required. Return candidate book, funding state and next nonce only together. Extend existing synthetic complete uinpi bank-inventory tests for two reservations, release, partial/full settlement, wrong key/source/checkpoint, altered amount and replay. No new SDK Msg, actual native BankKeeper transfer, signer registry, verified LP withdrawal lock or risk admission. The intent's source pin is NOT a substitute for validating that evidence. Actual atomic native writer and authenticated live sources remain open; complete productive custody sources still 2/5.
3. **Aggregate execution guard:** `RegisterCompactBatchBounded` caps a private batch at 64 records, adapting each record's logical allowance to remaining cumulative budget and structural ceiling, preserving all-or-nothing publication using existing child-cache boundary. Late replay or any exhausted allowance discards the entire batch. Local isolated replay core: 22 main tests passed, 5 optional tests skipped, 5.688s, Go vet passed (Go 1.23.2). 32-record test measured 219 reads, 30,396 read bytes, 188 writes, 32,104 write bytes; exact budget reproducible, decreasing any one dimension by one rejects the entire batch. Both new batch source/test Git blob hashes match locally tested bytes exactly. Added SDK finite gas exhaustion case in discarded cache, not executed. Logical KV work excludes marker/SDK overhead, CPU hashes, disk amplification, EVM gas and block throughput. Limits are private test choices, not final production parameters.

Repository requires Go 1.26.11; local checkout unavailable because GitHub DNS fails. New SDK/CometBFT and offchain owner/authorization tests have not run. No new production privileges, monetary policy, daemon registration, branches or Mainnet activation. Both READMEs and planning/audit docs kept synchronized.


### 2026-12-26 — Sequential acceptance, native uinpi writer rehearsal and retained owner identity archive

Main `16ae14e` passed all three triggered workflows (repository 51919269267, SC 51919269300 including archive replay; historical replay skipped, Go 51919269388 6/6). Fast-forwarded `a74ee45` (17 files) directly to main. Its own path-filtered runs are repository 51921879601 and Go 51921879633; at preparation repository checks, regular Go tests/build, signed Creator regression, memo, SDK snapshot and P2P state sync passed. Other jobs still running. Consolidate the previously prepared `1bdd6d8` trust/intent/batch successor into this single replacement with the SAME parent `a74ee45`. No additional queued commit depth, no force push; wait for predecessor's exact triggered CI.

- Native writer: extract `VerifyHybridOwnerIntentPreflight` from the existing authorized checkpoint reviewer; check only independently retained prior state, registered key, evidence pin, role and nonce BEFORE execution. Do not invent a future AppHash. New `TestNativeHybridUINPIAtomicWriter` uses an actual disposable ordinary SDK BankKeeper with genuine uinpi-denominated test genesis balances, not native Monetary emission. Simulate existing 5%/70-20-10 split using fixture transfers; reserve 7 base units, settle 4 and 3. Bank transfer, owner book, budget and nonce share one child cache, with late failure after writes discarded. Invalid signature, replay nonce and mismatched owning state rejected. After each commit independently collect complete bank memberships and exact owning state membership, then reconcile using existing full before/after verifier. Export historical identities after closure; open claim cannot be exported as closed. SDK test authored, not executed. Funding source, registered detached keys, LP and risk inputs are fixture selections, not authenticated production validator funding, LP withdrawal lock or risk admission. No real payment/mint authority.
- Long-term owner memory: append new private codec kinds hybrid-owner-close and hybrid-owner-operation without changing prior five indexes or capability grants. Stable identity scope = chain, genesis and custody; not policy hash. `ExportHybridOwnerHistory` checks complete retained book, actual balance/budget and exports only closed rows (canonical digest) plus all operation identities. `VerifyOwnerHistoryAbsence` rejects reuse of either identity at externally authenticated root. Local exact-source tests: 4,096 closure + 8,192 operation = 12,288 synthetic identities in 12 actual archive pages, recover, extend to 12,290 / 13 pages; reject prior claim ID, prior operation ID, old manifest and rewritten evidence. Targeted test 2.854s; entire isolated standard-library replay suite 10.259s and Go vet passed (Go 1.23.2). Exact Git blob hashes for both new local core files and both existing kind/codec files verified against local tested bytes. This is digest/identity retention, not recoverable full closed-row payload storage or activated pruning. Custody migration needs independent continuity; no automatic deletion, no policy or grant change, no native owning-reader installed. The full row must be retained separately; current book limits remain unchanged.
- Production acceptance: no new scores or gates closed. Current complete production custody remains 2/5, new SDK writer and adapter not executed. Local full SDK compilation unavailable due to GitHub DNS and Go 1.26.11 requirement. Both READMEs and planning/audit docs kept in sync.


### 2026-12-26 — Full closed-owner payload recovery, authenticated validator allocation ceiling, explicit economic acceptance

Main remains `a74ee45` at preparation. Repository checks 51921879601 succeeded; Go 51921879633 has four completed successful independent jobs and regular Go tests/build passed; main and AI jobs still running. Consolidate the unpublished `f1d0bb3` into one replacement with the same parent; no additional queued commit depth and no forced branch update. Keep the existing sequential publication gate. No CI success for the successor asserted.

1. **Recoverable full historical payloads:** `SaveOwnerPayloads` / `OpenOwnerPayloads` reuse immutable private archive file publication and verify one complete row payload per closed identity, exact sorted roster and SHA-256 digest against the separately authenticated dedicated archive root; validate scoped operation records as well. Limit 4,096 closed payloads, 4 KiB each, 24 MiB serialized bundle. Reject missing/duplicate/changed rows, wrong root, noncanonical file and overwrite. Local isolated replay core, Go 1.23.2: 4,096 synthetic row payloads recovered byte-identically (516,097-byte file), focused test 0.386s, entire isolated suite 9.445s, Go vet passed. New core source/test Git blob SHA-1 matches exact tested bytes. `ExportHybridOwnerPayloads` / `RestoreClosedHybridOwnerHistory` use the actual monetary row type and original accounting verifier; recover all closed rows and operation tombstones, not open claims. Native writer fixture now includes actual typed row recovery at its final checkpoint; authored, not run. These bounds are not indefinite archival capacity. No deletion, pruning, active owner-store migration or automatic archive authorization. Historical operation digests are retained, not full signed intent payloads.
2. **Authenticated Validator-to-Vault boundary:** `VerifyNativeValidatorVaultAllocation` verifies adjacent existing native monetary membership proofs and exact current-ordinal `validator-reward/v1/%020d` marker. Compare to actual proven gross issuance delta and existing split; derive stable source identity scoped by chain/genesis/ordinal; calculate existing 5% / 70-20-10 plan via `ReviewLiquiditySeed` (seed disabled), subject to host-selected remaining capacity. Important: `AllocateValidatorReward` presently distributes the entire validator share to SDK distribution. The marker proves completed distribution, NOT available reserve or a vault transfer. Result always `FundingAuthorized=false`. Actual funding requires an explicitly authorized route with bank debits, budget cursor and no duplicate credit, not a second payment from the same reward. Extend existing committed SDK supply regression to check prior marker/root substitution, zero capacity and stable source ID. Test authored, not executed. No tokenomics or validator compensation changes.
3. **Unified execution acceptance:** existing full uncached Go test run now emits JSON events. New `scripts/economic_acceptance.py` requires run/pass and package pass for eight named untagged economic regression tests (writer, native supply/allocation, signed Creator, owner lifecycle, dynamic trust, SDK gas, aggregate budget and full payload recovery), rejects skipped/missing/duplicate/cached/failed results. Preserve original go test nonzero failure, vet, build and all tagged EVM/network/AI/IBC jobs; additionally print actual SDK compact KV gas line. Local Python unit regression with seven rejection cases passed and script/test blob hashes verified. No actual new workflow execution yet; tagged EVM and other network tests remain separate.

Complete productive custody sources still 2/5; no formal gate or audit score promotion, no new branch, permission, live module registration, monetary policy, or Mainnet activation. Local full SDK compilation remains unavailable (Go 1.23.2 versus repository Go 1.26.11; GitHub DNS failure). Both READMEs and planning/audit docs kept in sync.


### 2026-12-26 — Economic acceptance repair: private trust archive fixture

`a74ee45` passed both triggered workflows (repository 51921879601; Go 51921879633, 6/6). Fast-forwarded `920bb47` directly to main (27 files). Its repository checks 51924468564 succeeded. Go job 160539158365 in run 51924468474 failed in the full uncached Go test step. The raw JSON events prove 7/8 named economic top-level tests passed: native uinpi writer, native monetary lifecycle/validator allocation, signed Creator, hybrid entitlement, SDK gas, aggregate budget and full payload recovery. Only observed failing test in that job: TestDynamicHeaderRotationReview line 77, `private invariant directory required`. The earlier signed rotation/fork checks reached the archive write. The fixture used t.TempDir without explicitly imposing the protected directory profile. Fix test setup by chmod 0755, assert rejection, then chmod 0700 and continue exact save/reopen/frozen/rollback assertions. Production filesystem check and signature verification unchanged. New repair CI required; other original jobs still in progress at preparation.

Actual SDK gas test passed (128 inserts, total 9,156,733 SDK KV gas, integer mean 71,536, maximum 109,930). This is observed SDK KV meter consumption in the disposable IAVL cache, not EVM gas, fee, block limit or throughput. Actual native writer is an ordinary private SDK test with genesis-funded uinpi, not real native validator reward funding or a public route. No production authorization or score/gate promotion. No further feature changes in the repair commit.


### 2026-12-26 — Atomic validator routing rehearsal and sealed owner archive generations

Sequential gate: `a74ee45` CI 51921879633 (6/6) and repository checks 51921879601 green. Published 27-file `920bb47`. Its uncached economic acceptance failed on the private-directory fixture only, while seven other named economic regressions passed, including actual uinpi writer and measured SDK KV gas (128 inserts; 9,156,733 total; integer mean 71,536; max 109,930). Published targeted repair `7b23c24` directly to main; new repository 51925396256 / Go 51925396179 must both pass before this successor may publish. At preparation two independent recovery jobs passed; remaining jobs running. Never weaken the private archive check, skip the trust test or promote gates from partial results.

1. **Atomic validator funding rehearsal:** `ReconcileValidatorVaultRouting` takes the exact before-issuance-distribution boundary (after issuance, before any payout) and after snapshots of validator, LongTerm, Hybrid, Matching, SDK Distribution and supply. Reuse existing ReviewLiquiditySeed (seed disabled), ReconcileLiquidityFunding and ordinal budget cursor; require full validator debit, net distribution credit, exact vault deltas, fixed supply and aggregate balances <= supply. New test-only route wraps existing fixtureCredit in one parent SDK cache, adds net reward transfer and reconciles the complete plan. Private nonnumeric legacy-marker sentinel blocks the old full-share writer and fails legacy allocation-reader authentication; not a new production marker format. Reopen, replay, late rollback, wrong distribution/supply, cap-tail 11 base units and zero-capacity tests authored. This uses the existing fake bank backed by SDK KV cache, NOT actual BankKeeper + F1 distribution integration. No actual validator payout, no daemon registration, no compensation or monetary policy change. A future production decision must establish the approved authority, actual pre-distribution path, versioned full/net/vault receipt, and atomic F1 allocation plus real bank proofs.
2. **Sealed owner archive generation manager:** `PublishOwnerGeneration` / `OpenOwnerGeneration` bind scope, exact previous seal/manifest, cumulative root/count, complete closed payloads and all original signed operation envelopes. Verify SHA-256 operation identity and Ed25519 signature, reject missing/duplicate/changed envelope including valid replacement signer, retain previous identity/evidence, publish seal LAST after re-reading page manifest and payload. Resume matching interrupted components, no overwrite or auto repair. Local isolated exact-source replay test passed two synthetic generations (2 -> 4 identities), interrupted publication recovery, tampered seal, incorrect root/scope, missing operations and signer replacement rejection; focused test 0.018s, whole isolated suite 8.613s, Go vet passed using Go 1.23.2. Two new file Git blob hashes match locally tested bytes exactly. Extend previously passed ordinary native uinpi writer fixture: retain actual accepted signed intent bytes after committed proof reconciliation, seal first generation with one operation while claim is open, final generation with three operations and one closed row; recover typed closed book and identical envelopes. SDK extension authored, not executed. Signature alone does not establish historical authorization or registered key: host must independently verify these, retain latest seal and supply original envelopes. Existing digest-only histories cannot be fabricated or retroactively converted. Cumulative bounds remain 4,096 closed payloads, 8,192 operations, 4 KiB per intent, 64 MiB generation seal. No automatic pruning, live writer, unlimited history or latest-pointer discovery.
3. **Unified acceptance:** extend the strict uncached Go JSON event gate from 8 to 10 named tests by requiring the new router fixture and generation recovery test. Retain all other Go, vet, build, EVM, AI, IBC and network coverage. New combined gate has not executed; repair must first pass.

No formal score/gate change. Complete production custody remains 2/5. Local full SDK compilation remains unavailable (Go 1.23.2 vs repository Go 1.26.11; GitHub DNS failure). Both READMEs and planning/audit docs kept in sync. One prepared successor on the repaired main, no new branch or force update.


### 2026-12-26 — Native F1 rehearsal, measured SDK batch guard and complete archive migration review

Main `7b23c24` remains unchanged at preparation. Its repository checks 51925396256 passed, Go 51925396179 has 4/6 completed successful jobs (both native networks, SDK snapshot and P2P state sync); the main job's full uncached eight-test economic acceptance, Go vet, all-package build, separate SDK migration binaries, regular two-binary scheduled migration and capability/evidence collection all passed. Remaining validator outage/catch-up and AI multi-epoch checks are running. Consolidate the unpublished `2af5f8f` candidate into one replacement with the same parent `7b23c24`; no additional queued commit depth, no force push, no waiver of required predecessor CI.

1. **Native F1 integration rehearsal:** extend the already accepted regular native lifecycle test with `reviewNativeF1VaultRoute` in a discarded next-height SDK cache. Invoke actual Monetary EmitBlock, actual BankKeeper transfer from the current validator reserve, existing SplitCommitRewards on one synthetic vote for the fixture's real bonded validator, actual StakingKeeper lookup and F1 AllocateTokensToValidator. Verify all native bank balances, full validator debit, net Distribution credit, 70/20/10 credits, unchanged supply, F1 outstanding reward plus commission and shared current rewards. Reuse ReconcileValidatorVaultRouting and zero-credit earlier-ordinal cursor initialization; test late rollback, receipt recovery in cache, double allocation rejection and original committed settlement unchanged. Receipt includes ordinal, plan, funding and outstanding values. Legacy marker sentinel remains private test-only, not a production migration schema. Three vault recipients are ordinary test addresses, not protected vault module accounts; no actual consensus vote input, committed routed block, live funding, real compensations, LP lock, spend authority, daemon hook or tokenomics change. The previously accepted mainnet-like native profile continues full distribution unchanged. New test authored, not executed.
2. **SDK batch gas review:** `TestCompactSDKBatchGasReview` establishes a committed 256-record baseline and measures actual SDK meter usage for batches of 1, 8, 32, 64. Use existing aggregate logical allowance and economic cache; compare independently reconstructed archive root, replay with exactly measured gas limit, one-unit lower gas must panic and retain complete prior store keyspace and no transaction marker. Logs measured per-record gas and logical reads/writes. This is a finite test of chosen inputs, not a worst-case bound, real block scheduler, EVM gas, production TPS or final limits. Authored, not executed. Prior verified gas baseline from main 920bb47 remains 128 single inserts / 9,156,733 total SDK KV gas / 71,536 integer mean / 109,930 maximum.
3. **Archive migration guardian:** `RecoverOwnerGenerationChain` requires independently retained first and latest anchors, complete ordered 1–16 generations beginning at zero predecessor, exact parent linkage, retained identities/evidence and unchanged signed envelopes. Local exact-source standard-library test passed three synthetic generations (2 -> 4 -> 6 identities), rejects gap, rollback, duplicate and physically missing middle seal even when the final generation alone still opens. Focused test 0.027s; full isolated replay suite 8.312s; Go vet passed (Go 1.23.2). Both new core file Git blob hashes match exact local tested bytes. `ReviewOwnerArchiveMigration` adds externally pinned checkpoint-to-archive bindings and reuses existing no-economic-change same-height NativeUpgrade verifier; compares complete copies, same roots/anchors/payloads/envelopes. Extend actual SDK writer fixture to reconstruct both archive generations in another private directory and compare against a deliberately SYNTHETIC successor checkpoint/capability commitment; reject stale seal and omitted first generation. This does not execute a real app migration, prove consensus membership of archive metadata, verify historical signer authorization, enable custody-address migration or allow pruning. Host retains independently authenticated bindings and latest anchors. New typed SDK-linked migration test not executed.

Unified acceptance increases from ten to twelve required named top-level Go tests (new complete generation chain and actual SDK batch gas tests); existing regular native lifecycle now includes the F1 helper. No weakening of existing Go/SC/network/AI/IBC coverage. No formal audit gate or score promotion. Productive custody still 2/5; actual protected Vault/Liquidity/Creator owner sources not installed. Full local SDK build unavailable (Go 1.23.2 vs repository Go 1.26.11, GitHub DNS failure). Both READMEs and planning/audit docs kept in sync.


### 2026-12-26 — SDK batch recovery iterator repair

Both triggered workflows of `7b23c24` passed (repository 51925396256 and Go 51925396179, 6/6). Published `636a521` (18 files) directly to main. Its uncached Go test job 160550793642 in run 51928146473 reported eleven of twelve required economic test passes, including native F1, actual uinpi writer, ValidatorVaultAtomicRouteFixture, OwnerGenerationRecovery and OwnerGenerationChainRecovery. Actual discarded native F1 route observed gross 100 INPI, validator 45, net 42.75 and vault 2.25. Only observed failing test: TestCompactSDKBatchGasReview line 59, invalid cacheMergeIterator during full post-exhaustion keyspace review. Upstream SDK v0.55.2 store/cachekv/internal/mergeiterator.go explicitly returns that error whenever Valid() is false, including normal exhaustion. Repair the fixture visitor to check Error while valid, propagate Close errors and keep the independent exact complete expected keyspace check, including missing/extra keys. No change to gas accounting, rollback, security expectations or production code. New CI must confirm all twelve tests and remaining jobs. No audit score or gate promotion.


### 2026-12-26 — Protected vault identities, shared block-budget review and signed archive commitment

Predecessor `7b23c24` passed both triggered workflows (repository 51925396256 and Go 51925396179, 6/6). Published `636a521` (18 files). Its Go job 160550793642 in run 51928146473 passed 11 of 12 named economic regressions, including actual discarded native BankKeeper/F1 settlement (100 INPI gross, 45 validator, 42.75 net, 2.25 vault), actual uinpi writer, typed archive migration and generation recovery. Batch-gas fixture failed only at final iterator exhaustion. Published targeted repair `6d252a9` (7 files) directly to main. Its repository 51928790115 and full uncached Go test stage including 12 required tests, vet and all-package build in 51928790228 passed at preparation. Remaining required network/AI/integration jobs still running. No waiver of sequential publication gate.

1. **Protected native vault identities:** add non-wired canonical module names for LongTerm, Hybrid and Matching and `VerifyProtectedVaultAccount` requiring exact SDK-derived module address, name, no public key, no permissions and blocked recipient. Only the serial regular native lifecycle test opts into these accounts; ordinary PermissionPlan, daemon and inspection profiles unchanged. Replace previous ordinary fixture recipients with protected accounts in the discarded actual F1 route. Fixed source and exact calculated three credits through SDK module-to-module transfer, no withdrawal method. Test wrong name, unexpected minter, unblocked recipient and actual module-to-user transfer to blocked recipient. Existing full bank/F1 accounting and late rollback retained. Upstream SDK v0.55.2 bank keeper confirms the recipient-block rule. New test not executed. No general raw BankKeeper firewall, committed routed block, protected live accounts, release authorization, new mint/burn or compensation rights.
2. **Economic block capacity:** `PlanCompactBlockBatch` deterministically computes admissible count and estimated allowance from limit, consumed gas, reserved capacity, overhead and per-record estimate. Subtraction and multiplication bounded; no reservation or production scheduler implied. Local targeted standard-library regression passed (7 valid cases, 6 invalid inputs, uint64 overflow boundary; 0.001s package run), isolated reconstructed replay core suite passed 5.933s and Go vet passed using Go 1.23.2. Both new source/test Git blob hashes match exact local tested bytes. Example fixture 10,000,000 gas / 3,000,000 reserve / 20,000 overhead / 120,000 per record: 58 at empty meter, 24 at 4,000,000 consumed, 1 at 6,860,000, zero at 6,860,001. These are estimates, not measured worst-case limits. Additional SDK serial shared-meter test uses existing atomic batch writer and a deliberately larger private allowance (500,000 per record), charges actual KV gas once per accepted batch, prevents new admission when only safety reserve remains, compares final root. Authored, not executed. No BaseApp concurrent transaction or consensus block gas integration.
3. **Consensus-bound owner archive:** canonical commitment includes prior independently pinned source state, scope, first/latest generation anchors and binding pin. Persist in following SDK state (not its unknown future AppHash). Verify exact fixture store key/value membership and adjacent source/target chain/genesis/height; compose existing dynamic signed-header verifier with actual IAVL proof. Extend existing native writer fixture to commit commitment at next height and verify proof against actual local roots; construct a two-header synthetic four-validator signed window over those roots, reject a properly signed foreign root and altered/stale commitment. New test authored, not executed. This is not a real CometBFT network, independent witness, signed two-binary archive migration, production writer or archive availability proof. Existing archive recovery remains separately required, no pruning.

Acceptance grows from 12 to 14 named top-level Go tests (pure planner and SDK shared meter). All prior mandatory tests remain. No formal score/gate change. Actual productive custody sources remain 2/5. Full SDK build locally unavailable (Go 1.23.2 vs repository Go 1.26.11; no full checkout). Both READMEs and planning/audit docs kept in sync. One prepared successor on repaired main, no new branch or force update.


### 2026-12-26 — Scoped vault send firewall, clustered congestion review and real two-binary archive continuity

Sequential publication: `6d252a9` completed repository checks 51928790115 and Go CI 51928790228 (6/6), including all twelve required economic test passes, build/vet, native networks, validator outage/restart, snapshot/state sync, two-binary migration and AI. Fast-forwarded `f40edfd` (16 files) to main and verified branch head. Its own fourteen-test acceptance and remaining CI are separate. Do not waive the exact predecessor gate for this new successor.

1. **Scoped vault transfer firewall:** test-only `reviewVaultSendRestriction` protects the three candidate module accounts against both ingress and egress via the SDK send restriction. One-use permit binds fixed Monetary validator source, canonical recipient, exact positive uinpi amount, chain, height, time, tx digest/index and Finalize mode; no withdrawal permit. Extend the discarded native BankKeeper/F1 rehearsal to reject raw send, module-to-module, account-to-module, input/output and actual registered IBC escrow/unescrow helper attempts; reject wrong height, wrong amount, wrong target and consumed permit; allow only fixed authorized route and verify unchanged parent inventory on rejected test operations. SDK v0.55.2 send.go calls sendRestriction for SendCoins and each InputOutputCoins output; this is not proof of all transfer paths. All new SDK tests authored, not executed. No general EVM/IBC packet/privileged raw balance mutation coverage, no committed validator funding block, no production hook, no mint/burn/withdrawal authorization. The pre-existing passed F1 route remains a discarded cache; committed routed execution is still required.
2. **Economic congestion review:** `TestCompactClusteredCongestion` deterministically finds 64 identities sharing an eight-bit path prefix and processes four 16-row batches; eight conflicting candidates (stale head or late duplicate) rejected with byte-identical KV state; compare complete expected keyspace and reverse-order insertion to identical final root. Actual local standard-library regression passed: 0.078s package run, maximum observed 16-row logical work 150 reads / 23,318 read bytes / 134 writes / 23,972 write bytes. Full isolated replay-core test suite 6.546s and Go vet passed (Go 1.23.2); new test blob matches exact local tested bytes. Extend proposed SDK shared-meter fixture with a late duplicate charged real consumed gas despite state rollback, root/count/marker preserved; test authored, not executed. These are selected clustered prefixes and serial candidate conflicts, not worst-case proof, real competing signed transaction delivery, real block gas policy or TPS. Keep all existing tests; explicit economic gate increases from fourteen to fifteen.
3. **Consensus-bound upgrade rehearsal:** extend existing tagged actual single-validator CometBFT two-binary scheduled migration (source/successor/reopen) with dedicated test-only IAVL store and immutable genesis-scoped owner archive commitment installed by private InitChain fixture hook. Two complete synthetic archive generations (2 -> 4 identity records) preserve original signed operation bytes and closed payloads. Independently recover the chain against retained source anchors, reject prior claim and operation reuse, verify exact IAVL membership under each actual signed daemonPoint AppHash, reverify prior historical proof after binary switch, reject altered bytes and foreign root. Python orchestrator requires identical archive anchors across all three process reports and proof-height parity. This tests synthetic owner history, not real funded ownership; no changes to Monetary store key allowlist, actual production migration schema, live registration, or automatic pruning. The modified tagged integration has not executed. Actual four-validator two-binary archive upgrade and production owning-state provenance remain open; the existing single-validator migration on 6d252a9 is already green but does not contain this extension.

No formal score/gate change. Complete production custody still 2/5. Full SDK build locally unavailable (Go 1.23.2 versus repository toolchain 1.26.11; no full checkout). Both READMEs and planning/audit docs kept in sync. No new branches, force update, compensation or tokenomics change.


### 2026-12-26 — Persistent native vault settlement, owner proof reconstruction and four-validator scheduled upgrade

Sequential publication: `f40edfd` passed repository 51931409342 and Go 51931409279 (6/6), including all fourteen required tests and the prior network and AI checks. Fast-forwarded `1c1c2ca` (14 files) to main and verified head. Its repository checks 51934139335 and complete uncached Go test stage in run 51934139345 (15 required passes) passed. Four independent jobs completed successfully; main integration and AI jobs still running at preparation. Do not waive the predecessor gate.

1. **Committed native vault settlement:** add test-only `committedVaultModule` wrapping the already registered isolated Monetary AppModule at the same BeginBlock order; normal profile and production code remain unchanged. Actual SDK monetary emission, protected module-to-module bank transfers with scoped one-use permits, actual vote-info splitter and F1 outstanding reward deltas, exact funding-budget reconciliation and expiry processing run in one cache. Dedicated mounted receipt store retains canonical per-ordinal full prior/after balances, plan, reward rows and prior receipt digest. Test late failure after emission and transfers (no commit), then actual ABCI H2 commit, close/reopen persistent database, reverify exact receipt and complete bank membership at the same AppHash, actual H3 commit chained to H2. Verify legacy full-allocation reader rejects private nonnumeric route marker. No production marker schema or authorization; votes are supplied synthetic ABCI fixture inputs, not remote signed CometBFT commits. No withdrawal or extra issuance; ordinary app continues full validator distribution. New test authored, not executed. Explicit required subtest TestRegularNativeReleaseBlockLifecycle/committed-vault-route increases the gate from 15 to 16 named executions (15 top-level and one subtest).
2. **Economic owning-state reconstruction:** `VerifyNativeHybridOwnerMembership` uses independently selected checkpoint, complete positive uinpi bank memberships and exact fixed private owning-state key, canonical typed owner book/budget/nonce bytes, policy and independently expected ordinal. Derive every open liquidity obligation, validate actual vault balances and budget; reject wrong row, ordinal or custody. Extend actual SDK writer fixture to compare derived full roster and checkpoint against existing keeper observations on funding, reservation, partial settlement and full close. `ReviewNativeFundingPaymentRows` reconstructs existing canonical Creator evidence/projects/derived claim-index and positive funding marker from separately verified memberships; reuse original registry and payment validation, compare exact settled-payment IDs and amount in existing signed Creator regression, reject noncanonical row and missing marker. Creator historical paid funding remains NOT native debt. This is a private liquidity owning-row proof and narrower Creator payment evidence, not proof of unknown liabilities, production registered sources, authorized vault withdrawals, LP locks or risk admission. The additional owning readers are not installed; productive custody remains 2/5. New SDK-linked tests authored, not executed.
3. **Four-validator economic upgrade:** extend existing tagged four-process network drill with an explicit optional source/successor mode, fresh local testnet, upgrade H30 (fixture decision), immutable two-generation synthetic owner archive at genesis in dedicated mounted store, actual source/successor binary SHA-256, source phase stops before upgrade. Reuse existing private scheduled migration handler and its early replacement wrapper for pre-boundary replay; constrain newly permitted testnet scope to the exact private plan. Successor phase crosses H30, tests all four historical signed app roots and exact owner archive membership, verifies SDK version 2 and done-height; preserve existing three-validator progress, two-validator halt and catch-up/reopen phase. All processes recover full signed synthetic archive envelopes and reject old IDs; no user keys or public network, no actual funded owner histories or production upgrade. Existing ordinary and single-validator tests remain; new Python orchestrator builds separate tagged binaries and verifies per-process binary/anchor/version/height reports. Separate required CI step retains JSON evidence as an artifact. This is newly authored, not yet compiled/executed; four-validator scheduled upgrade must be accepted before claiming it works.

No local full SDK test was run this turn; rely only on exact prior CI evidence. No score/gate change, new branch, force update, new rights, production activation or monetary policy change. Both READMEs and planning/audit docs kept in sync. One prepared successor on current main.

### 2026-12-26 — Production Testnet Master Audit

> **Production Testnet Master Audit 26.12.2026:** [Bewertung, Prioritäten, 66 Verbesserungen, Vergleiche und automatisierter Release-Pfad](PRODUCTION_HARMONIZATION.md#26122026--production-testnet-master-audit-und-automatisierter-release-pfad). Basis `5aeaafb`, 12/12 EVM-Kandidatentests, 16 Economic-Ausführungen und neuer H30-Upgrade-Schritt PASS; Custody 2/5, Testnet-Index 47.84 (heuristisch), keine formale Freigabe. Vollständigen Head-CI-Status gesondert prüfen.
P0 zuerst: exact CI, Scope/DEC, 5/5 owning sources, native Monetary, complete writes, reguläre VM. Kein Gate oder Runtime durch diesen Audit aktiviert.

[Release-Umfang und Protocol DNA](PRODUCTION_HARMONIZATION.md#release-umfang-und-protocol-dna) · Der Explorer prüft drei CI-Meldungen. Das Testnet-Profil verbindet Genesis, Supply, Binary, Modulversionen und den H2.1-Nachweis. DEC-022 bleibt für 1.0 deaktiviert. Alle Freigaben bleiben gesperrt.

[Custody-Nachweis f9f8b89](PRODUCTION_HARMONIZATION.md#gemeinsame-prüfung-mit-dem-privaten-liquiditätsbuch) · 3/5 Quellen im gemeinsamen privaten SDK-Test bei H112–115 einschließlich Neustart. Citizen, Rarity und Liquidity sind dort geprüft. Creator, Vault und der reguläre Betrieb bleiben offen.

### 2026-12-26 — Abend-Audit

> **Abend-Audit 26.12.2026:** [Fünf Custody-Quelltypen, Scores, 45 Korrekturen und native/EVM-Release-Lanes](PRODUCTION_HARMONIZATION.md#26122026--abend-audit-fünf-custody-quelltypen-und-regulärer-release-pfad). Basis 7b3053f; letzter bei Erstprüfung vollständig grüner Stand 1c29e8a, 5/5 private Quelltypen und 17 Bewegungen, keine produktive Freigabe. Testnet-Planungsindex 51.64 (heuristisch); DEC-022 EVM für 1.0 deaktiviert, SC-CI bleibt Pflicht. Head-CI gesondert prüfen.
5/5 private Quelltypen sind kein vollständiger produktiver Custody-Kern. P0: reguläres natives Wiring, authentifizierte vollständige Multi-Owner-Quellen, bounded Proof-Collector, Write- und Fee-Coverage. Keine Runtime-/Gate-/DEC-Aktivierung.


### 2026-12-26 — Bounded native denomination inventory and streaming bank-proof pages

Verified actual main `f930848` before editing, not the older audit revision. All triggered workflows succeeded: repository 51993781195, SC 51993781241, Go 51993781245 (6/6 jobs, main job 160757845005). Eleven commits since audit `9da52be` already implement private multi-owner custody, signed header binding, app-owned store wiring, proven native bank movement reconciliation and restart-safe flow archive publication. Do not duplicate those paths. Continue masterplan package 5.

1. **Denomination-specific collection.** `chain/app/native_denom_inventory.go` selects positive uinpi candidate addresses using the existing SDK DenomOwners denomination reverse-index query (Cosmos SDK v0.55.2 x/bank/keeper/grpc_query.go and types/query/collections_pagination.go reviewed). Requests fixed 128-row pages, no total-count or offset scan, bounded cursor, distinct canonical 20/32-byte account identities, rejects wrong denomination, repeated cursor, duplicates, cancellation and overflow. No fallback to a full all-denomination scan. The existing five-source collector uses this selection; membership and independently proven supply remain authoritative, not the index.
2. **Paged bank proof verification.** `chain/x/monetary/keeper/native_custody_bank.go` introduces a callback-driven verifier with exact same checkpoint, globally increasing account order, continuous offset, explicit final page, positive canonical balances and independently verified supply. Existing map-based API delegates to this verifier, preserving the previous aggregate 4096 positive accounts and 16 MiB proof-data limits. No partial balance inventory returned on error. Page row cap 128, at most 32 full pages at the current account bound; shorter pages are allowed. The complete balance inventory still occupies memory; the legacy five-source collector still retains its full proof map. No claim of authenticated pagination from index keys alone, consensus finality, 100000-account capacity, or process memory guarantee.
3. **Streaming committed-bank rehearsal and regressions.** `chain/app/native_bank_pages.go` offers a separate read-only diagnostic collecting and verifying at most one proof page at a time under a caller-authenticated, pinned idle app context. Existing joint custody fixture compares this result with the independently verified five-source bank inventory and rejects foreign AppHash. Actual SDK membership fixture adds one-row pages plus early final, wrong offset/height, repeated address, empty/oversize page and missing final regressions. `TestNativeDenomInventoryBounds` uses simulated index pages at 1, 128, 129, 4096, 4097 and 100000 accounts; above-limit cases must fail after 32 requests without returning partial results. Additional wrong-denom, malformed cursor, duplicate and cancelled query cases. This is a bounded rejection test, NOT 100000 actual account memberships or stress throughput evidence. Add named required regression to existing 16-test acceptance (now 17). All new SDK tests authored, not executed locally; require exact new commit CI including tagged joint custody.

No new runtime permissions, schema change, public RPC, mint/burn path or release authority. DEC-022 unchanged; EVM remains disabled in native launch scope and SC CI remains mandatory. Previous 5/5 private source coverage, 0/94 formal F/H gates, historical production scores 70/25/35 and audit planning index 51.64 retained pending systematic reassessment. Further priorities: measured proof budgets and incremental reconciliation beyond 4096; compact Creator/Vault lifecycle archives; full write/fee coverage; regular production composition and independent witness infrastructure. Both READMEs and planning/audit docs synchronized.

### 2026-12-26 — Nacht-Audit

> **Nacht-Audit 26.12.2026:** [Native Flow, Proof-Skalierung und 45 Korrekturen](PRODUCTION_HARMONIZATION.md#26122026--nacht-audit-native-flow-integrität-proof-skalierung-und-produktionskomposition). Basis 9eb84d3, f930848 alle drei Workflows grün, 22 gemeinsame private Bewegungen, 147 sends in elf Performance-Übergängen, median −46.04% ns/op; Testnet-Planungsindex 54.36 (heuristisch). Private Runtime, 256-Flow-Window und 4096-Konten-Cap bleiben Blocker. Head-CI gesondert prüfen.
Keine Runtime-, Parameter-, Scope- oder Gate-Aktivierung.
