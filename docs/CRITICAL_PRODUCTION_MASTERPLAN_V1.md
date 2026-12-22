# INPINITY ∞ — CRITICAL PRODUCTION MASTERPLAN V1

> [!IMPORTANT]
> **P0 / RELEASE BLOCKER — HÖCHSTE ENTWICKLUNGSPRIORITÄT.**
> Projektinhaber bestätigt am 22.12.2026 die empfohlenen Lösungsrichtungen, 18 Dezimalstellen und die fortlaufende Pyramid-/Rarity-Epochenarchitektur. Dieses Dokument ist die zentrale Pflichtliste vor Freigabe der jeweils betroffenen produktiven Funktionen. Keine ungeprüfte Live-Aktivierung. Keine neuen Ideen-IDs. Kein Abhaken ohne reproduzierbaren Nachweis.

> **Zusätzliche Pflichtabnahme:** [Sechs Fundament-Gates – 24 Verbesserungen](#p0-pflichtabnahme--sechs-fundament-gates-24-verbesserungen). Alle sechs sind Mainnet-Release-Blocker; vorhandene Teilnachweise bleiben erhalten.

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
