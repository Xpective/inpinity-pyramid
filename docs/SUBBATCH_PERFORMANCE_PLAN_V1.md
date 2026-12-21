# INPINITY ∞ — ISBP Performance, 4/20/250-Year Simulation & Implementation Plan

21.12.2026 · Modellrechnung und priorisierter Entwicklungsplan · keine Benchmarks oder Produktionsfreigabe.
Siehe [Sub-Batch Architecture](SUBBATCH_ARCHITECTURE_V1.md), [Economic Observatory](AI_ECONOMIC_OBSERVATORY_V1.md), [Recovery](APP_RECOVERY_V1.md), [Protocol Roadmap](PROTOCOL_ROADMAP.md), [Economy Engine](INPI_ECONOMY_ENGINE_V1.md).

## 1. Rechenmodell

Konstante hypothetische Last ab Jahr 0, 365 Tage je Modelljahr, 6 s pro MacroBlock, jeder Block reward-tragend. Keine Ausfälle, kein Wachstumspfad, keine Kompression. N=5.256.000*y; logische Positionen=N*8192. 300 B je serialisierter TX, 1024 B modellierter Block-Overhead, 32 B Root. Sparse-Index 34 B je belegtem Leaf (2 B Index, 32 B Hash); dichte Alternative 8192*32 B im vollständig belegten Fall bzw. bei rekonstruierbaren leeren Leaves, Root jeweils zusätzlich. Modell min(34*occupied,8192*32), ohne zusätzliche Format-/Belegungsmetadaten. Keine Speicherung innerer Merkle-Knoten; bei Proof-Anfrage aus Originaldaten berechnen. Index optional und nicht Teil der Block-Rohdaten. Dezimale GB/TB/PB. Block-/TX-Größen sind Annahmen, keine gemessenen DB-Größen.

| Profil | TX/Block | TPS rechnerisch | Belegung bei 1 TX/Batch | TX/Jahr |
|---|---:|---:|---:|---:|
| Gering | 10 | 1,6667 | 0,1221% | 52.560.000 |
| Normal | 500 | 83,3333 | 6,1035% | 2.628.000.000 |
| Super | 8192 | 1365,3333 | 100% | 43.057.152.000 |

TPS sind angenommene Last, keine Kapazitätsmessung. TX-Anzahl ist nicht Zahl erfolgreicher Transfers. Unabhängige Validatoren, Block-MaxBytes/MaxGas, Signaturprüfung, DB, Netzwerk, State-Wachstum und Konflikte müssen vermessen werden.

| Jahre | MacroBlocks | Virtuelle Positionen | Root-only GB | Voller Leaf-Index TB |
|---:|---:|---:|---:|---:|
| 4 | 21.024.000 | 172.228.608.000 | 0,672768 | 5,511988 |
| 20 | 105.120.000 | 861.143.040.000 | 3,36384 | 27,559941 |
| 250 | 1.314.000.000 | 10.764.288.000.000 | 42,048 | 344,499264 |

## 2. Alle neun Szenarien — 1 TX je MicroBatch

TX-Rohdaten = N*t*300; Index = N*(32+min(34*t,8192*32)); Archiv = Rohdaten + N*1024 + Index. Beispielgebühr 0,01 INPI je TX, hypothetisch vollständig bezahlt, keine Gebührenverteilungsentscheidung.

| Jahre | Last | MacroBlocks | TX gesamt | TX-Rohdaten TB | Index TB | Modellarchiv TB | Gebühren INPI |
|---:|---|---:|---:|---:|---:|---:|---:|
| 4 | Gering | 21.024.000 | 210.240.000 | 0,063072 | 0,007821 | 0,092422 | 2.102.400 |
| 4 | Normal | 21.024.000 | 10.512.000.000 | 3,1536 | 0,358081 | 3,533209 | 105.120.000 |
| 4 | Super | 21.024.000 | 172.228.608.000 | 51,668582 | 5,511988 | 57,202099 | 1.722.286.080 |
| 20 | Gering | 105.120.000 | 1.051.200.000 | 0,31536 | 0,039105 | 0,462108 | 10.512.000 |
| 20 | Normal | 105.120.000 | 52.560.000.000 | 15,768 | 1,790404 | 17,666047 | 525.600.000 |
| 20 | Super | 105.120.000 | 861.143.040.000 | 258,342912 | 27,559941 | 286,010496 | 8.611.430.400 |
| 250 | Gering | 1.314.000.000 | 13.140.000.000 | 3,942 | 0,488808 | 5,776344 | 131.400.000 |
| 250 | Normal | 1.314.000.000 | 657.000.000.000 | 197,1 | 22,380048 | 220,825584 | 6.570.000.000 |
| 250 | Super | 1.314.000.000 | 10.764.288.000.000 | 3.229,2864 | 344,499264 | 3.575,1312 | 107.642.880.000 |

```mermaid
flowchart TD
    A["Gemeinsame 6-s-Blockstruktur"] --> B["Gering: 10 TX / Block"]
    A --> C["Normal: 500 TX / Block"]
    A --> D["Super: 8192 TX / Block"]
    B --> E["250 Jahre: 5,776 TB Modellarchiv"]
    C --> F["250 Jahre: 220,826 TB Modellarchiv"]
    D --> G["250 Jahre: 3575,131 TB Modellarchiv"]
    E --> H["Archive / Proof / AI"]
    F --> H
    G --> H
```

```mermaid
xychart-beta
    title "Geringe Last: Archiv TB"
    x-axis [4,20,250]
    y-axis "TB" 0 --> 6
    bar [0.092421504,0.46210752,5.776344]
```
```mermaid
xychart-beta
    title "Normale Last: Archiv TB"
    x-axis [4,20,250]
    y-axis "TB" 0 --> 230
    bar [3.533209344,17.66604672,220.825584]
```
```mermaid
xychart-beta
    title "Super-Last: Archiv TB"
    x-axis [4,20,250]
    y-axis "TB" 0 --> 3600
    bar [57.2020992,286.010496,3575.1312]
```

Geringe Last ist technisch günstig, aber keine wirtschaftliche Erfolgsgarantie. Normal erfordert professionelle Archive, unabhängige Betreiber und tatsächlichen Nutzen. Super entspricht 117.964.800 TX/Tag und benötigt erheblichen Durchsatz; kein Nachweis, dass CometBFT/SDK diese Last im gewählten Profil erreichen. Hohe TX-Zahl allein bedeutet weder Nachfrage noch Profitabilität.

## 3. Gruppierung 16 TX pro MicroBatch (V0-Vergleich)

occupied=ceil(t/16), Index=N*(32+34*occupied); Rohdaten bleiben unverändert. Andere Gruppierungsprofile verändern die kanonische MicroRoot-Semantik; sparse/dense/root-only dürfen dagegen bei gleicher Gruppierung denselben Root ergeben.

| Jahre | Profil | belegte Positionen/Block | Index TB | Modellarchiv TB |
|---:|---|---:|---:|---:|
| 4 | Gering | 1 | 0,001388 | 0,085988 |
| 4 | Normal | 32 | 0,023547 | 3,198675 |
| 4 | Super | 512 | 0,366659 | 52,05677 |
| 20 | Gering | 1 | 0,006938 | 0,429941 |
| 20 | Normal | 32 | 0,117734 | 15,993377 |
| 20 | Super | 512 | 1,833293 | 260,283848 |
| 250 | Gering | 1 | 0,086724 | 5,37426 |
| 250 | Normal | 32 | 1,47168 | 199,917216 |
| 250 | Super | 512 | 22,91616 | 3.253,548096 |

| TX je Batch | Positionen bei 8192 TX | Index nach 250 Jahren TB |
|---:|---:|---:|
| 1 | 8192 | 344,499264 |
| 4 | 2048 | 91,538496 |
| 8 | 1024 | 45,790272 |
| 16 | 512 | 22,91616 |
| 32 | 256 | 11,479104 |
| Root-only | — | 0,042048 |

```mermaid
xychart-beta
    title "Super-Profil: Nachweisindex nach 250 Jahren"
    x-axis ["1","4","8","16","32","Root"]
    y-axis "TB" 0 --> 350
    bar [344.499264,91.538496,45.790272,22.91616,11.479104,0.042048]
```

Bei 16 TX/Batch spart das Super-Profil ca. 93,35% des vollen Leaf-Index, nicht des gesamten Archivs. Gesamtarchiv ca. 3253,55 TB statt 3575,13 TB, rund 9% kleiner. Root-only spart rund 99,9878% des Leaf-Index, setzt aber Verfügbarkeit der ursprünglichen Blockdaten voraus. Kein Verlust belegter TX durch Weglassen leerer Leaves. Proof-Pfade: 416 B äußere Hashes, bei 16 TX/Batch plus 128 B innere Hashes. Kein Proof von nicht dokumentierten Empfangsvorgängen.

## 4. Wirtschaftliche Langzeitrechnung (alle Lastprofile identisch)

Referenz: 499.320.000 Reward-Blöcke pro Halving-Epoche (=95 Modelljahre bei 6 s). Anfang 100 INPI, dann 50, 25. Gross-Cap 100 Mrd. inklusive Genesis und Burn. 100 Mio. Genesis-Liquiditätsreserve; keine weiteren Genesis-Allokationen im Modell. DEC-007/008/009/010/026 und native Aktivierung offen, tatsächliche Intervalle können abweichen. Keine zusätzliche Sub-Batch-Emission.

| Pool / Mrd. INPI | 4 Jahre | 20 Jahre | 250 Jahre |
|---|---:|---:|---:|
| Validatoren 45% | 0,94608 | 4,7304 | 37,2519 |
| Token Creator 15% | 0,31536 | 1,5768 | 12,4173 |
| Chain Creator 10% | 0,21024 | 1,0512 | 8,2782 |
| Community 10% | 0,21024 | 1,0512 | 8,2782 |
| Humanity 10% | 0,21024 | 1,0512 | 8,2782 |
| Reward-Burn 10% | 0,21024 | 1,0512 | 8,2782 |
| Blockemission brutto | 2,1024 | 10,512 | 82,782 |
| Brutto inkl. Genesis | 2,2024 | 10,612 | 82,882 |
| Netto inkl. Genesis | 1,99216 | 9,5608 | 74,6038 |
| Verbleibende Cap-Kapazität | 97,7976 | 89,388 | 17,118 |

Humanity-Kandidat, ursprünglicher Community-20%-Split bleibt offen. Kumulierte Zuweisungen, keine individuellen Claims oder Wallet-Salden. Burns öffnen keinen Mint-Spielraum. Für 250 Jahre: 95*5.256.000*100 + 95*5.256.000*50 + 60*5.256.000*25 = 82.782.000.000 INPI. Kein zusätzlicher freiwilliger Burn berücksichtigt.

```mermaid
flowchart LR
    A["100 INPI / Reward-Block"] -->|499320000 Rewards| B["50 INPI"]
    B -->|499320000 Rewards| C["25 INPI"]
    C --> D["250 Jahre: 82,782 Mrd. Blockemission"]
    G["0,1 Mrd. Genesis"] --> E["82,882 Mrd. brutto"]
    D --> E
    E --> F["74,6038 Mrd. netto"]
    E --> H["8,2782 Mrd. Burn"]
```

Gebühr bei 0,01 INPI/TX: pro Block 0,1 / 5 / 81,92 INPI. Kumuliert nach 250 Jahren 131,4 Mio. / 6,57 Mrd. / 107,64288 Mrd. INPI. Gebühren können kumulativ den Supply-Cap überschreiten, da vorhandene Token mehrfach zirkulieren. Kein garantierter Ertrag, keine USDC-Bewertung; tatsächliche Gebühren und Verteilung gesondert entscheiden.

## 5. AI-Lernpfad und langfristiger Betrieb

```mermaid
flowchart TD
    A["3 Lastprofile x 3 Horizonte"] --> B["Versionierte Daten und Modellparameter"]
    B --> C["Performance Observatory"]
    B --> D["Economic Observatory"]
    C --> E["Counter-Mind / Holdout"]
    D --> E
    E --> F["Memory Pyramid / revidierbare Evidenz"]
    F --> G["Menschliche Prüfung"]
    G --> H["Kontrollierte Weiterentwicklung"]
```

KI lernt: virtuelle vs physische Struktur, Speicher-/Proof-Tradeoff, Ausführungs- vs Empfangslatenz, Gebühren vs Mint, Nachfrage vs TX-Zahl, State-Wachstum, Verfügbarkeit, Konzentration und kryptografische Migration. Keine künstliche TX-Last als wirtschaftliche Aktivität ausgeben. Keine autonomen Konsens-, Rechte-, Treasury- oder Emissionsänderungen. Quelle, Chain-ID, Höhe, AppHash, Commit, Hardware, Lastprofil, Messmethode, Version und Unsicherheit pro Report speichern; synthetische Daten strikt von Testnet/Mainnet trennen. Prognosen an späteren Beobachtungen prüfen.

4 Jahre: Aufbau, Wallet/DEX/Creator/AI als Ziele nach Produktionsgates. 20 Jahre: dezentrale Betreiber, Archivierung, tragfähige Gebührenwirtschaft als Ziele. 250 Jahre: generationenübergreifende Recovery, Krypto- und Formatmigration, unabhängige Archivfinanzierung. Keine Adoption-, Hardwarepreis- oder Sicherheitsprognosen.

Realer Speicherbedarf enthält zusätzlich State-DB, Versionen, Validator-Signaturen, Indizes, Events, Snapshots, WAL, Backup, Replikation, Kompression und Betriebsreserve. Separat messen; kein Anspruch, Validatoren könnten mit den Modellzahlen dimensioniert werden. Root-only/Pruning nur mit unabhängigen Datenarchiven und geprüftem Restore.

## 6. Entwicklungsprioritäten und Abnahme

| Prio | Paket | Abnahme / Grenze |
|---|---|---|
| P0.1 | Datenvertrag und Offline-Studie | normative Test-Encoding, Canonical TX-Order, leerer Root, 9 Szenarien und Gruppierung; kein App-State |
| P0.2 | Sparse/Dense/Root-only Index | Go/Python Golden Vectors, gleiche Roots, 0/1/8191/8192/overflow und Mehrfach-TX; tamper proofs |
| P0.3 | Global Address / Dual Clock / Digital Root | initial_height, 1 Mio. Grenze, Überlauf, ganzzahlige Offsets, keine lokale Uhr im State |
| P0.4 | Block Replay & Archive | committed Daten, Fehler-TX, Restart, getrennte DB, Rebuild aus Archiv, Standard TX-Proof-Vergleich |
| P0.5 | Explorer Navigator | virtuelle Positionen, Pending vs Commit, keine falsche Finalität; lesend |
| P0.6 | AI Performance Observatory | vorhandene Evidence/Counter-Mind/Holdout und Economic Observatory wiederverwenden |
| P1.1 | TX Status Streaming | p50/p95/p99 Empfang, CheckTx, Commit; Drops/Reconnect/RPC-Fehler |
| P1.2 | Fast Receipt | separater Dienstschlüssel, Expiry, Replay, Datenschutz, Spam-Limit, kein Auszahlungsgarant |
| P1.3 | Conflict Engine | SDK Sequence/Balance, Double-Spend-Konflikte, spekulativer Rollback; keine zweite Bank |
| P1.4 | Proof Passport | TX-Daten, authentifizierte Wurzel, Ausführungserfolg separat, Pruning/Archive |
| P2.1 | On-chain MicroRoot | nur nach ADR und unabhängiger Prüfung, koordiniertes Upgrade, AppHash-Replay, keine Header-Änderung |
| P2.2 | Vote Extensions | eigene Aktivierungshöhe, H/H+1-Semantik, fehlende/fehlerhafte Extensions, keine Latenzzusage |
| P2.3 | Adaptive / Parallel Execution | SDK-Optionen, Konfliktlast, deterministische State-Ergebnisse, Gas-/CPU-Budget |
| P3.1 | Fair Batch Exchange | Audit, Preis-/Order-Regeln, MEV, atomare Abrechnung; keine Fairnessgarantie |
| P3.2 | Progressive Settlement | Wallet/City/Gaming/NFT/IoT/IBC mit verbindlichen Zustandsgrenzen |
| P3.3 | Optionaler Sequencer | separat entscheiden, Trust/Rotation/Zensur/Recovery; keine neue Konsens-Engine |
| P3.4 | Generation Archives / Crypto Evolution | unabhängige Replikation, Manifest, Formatmigration und Recovery-Drills |

```mermaid
flowchart TD
    A["P0: Offline Data Contract"] --> B["Sparse Proof / Replay"]
    B --> C["Explorer / AI"]
    C --> D["P1: Receipts / Konflikte"]
    D --> E["P2: optionales SDK-Upgrade"]
    F["Multi-Validator / Recovery / Audit"] --> E
    E --> G["P3: Ecosystem und Archive"]
```

Benchmark-Matrix: leere Blöcke, 10/500/8192 TX als angebotene Last, 1/4/8/16/32 Gruppengrößen, echte Bytes/Gas, Bank-Send/DEX-artige Konflikte/Mehrfachnachrichten/Fehler, 1 lokaler Node dann mindestens vier unabhängige gleichgewichtete Validatoren, Netzwerklatenz/Jitter und Ausfall, Restart, Snapshot/Restore, unabhängige AppHash-Gleichheit. Vergleich Baseline ohne ISBP / off-chain Index / Receipt / späterer Keeper. Metriken: p50/p95/p99 und Max-Latenz je Stufe, erfolgreiche TPS und offered TPS getrennt, Mempool-Rückstau, CPU/RAM, IO/Netzwerk, DB-Wachstum, Proof-Größe und Prüfzeit, Recovery-Zeit, Gebühren je Denom, Kosten. Keine aktive Last gegen Betreiber-Node. SLOs erst nach Messung festlegen; kein 1-ms-Marketingversprechen.

Ursprünglicher Dateiplan: chain/scripts/subbatch_study.py, test_subbatch_study.py, subbatch_benchmark.py; später Go Proof-Kandidat unter chain/x/subbatch/merkle/ ohne App-Wiring; chain/ai-engine/knowledge/performance_observatory.py; vorhandener chain/explorer/ ergänzen. Keeper/Proto/EndBlock erst nach Freigabe. Keine leeren Scaffolds oder doppelten State-Owner.

## 7. Verbindliche Arbeitsgrenzen

- [x] Genesis-Root und bisherige Block-/AppHash-Belege unverändert; keine DEC-002-Vorentscheidung.
- [x] Keine neue INPI-Emission, keine zusätzlichen Konsensrunden.
- [ ] Go/Python-Replay und Proof-Manipulations-/Empty-/Overflow-/Failure-Tests.
- [x] Keine lokale Uhrzeit im verbindlichen State, keine TX-Abschneidung.
- [ ] Receipt != Commit; kein Double-Spend durch Pending-Anzeige.
- [ ] Unabhängige Validatoren, Recovery, Benchmarks und Sicherheitsprüfung vor On-chain-Upgrade.
- [ ] CI, Dokumentationsindex und lokaler 0/0 Git-Abgleich protokolliert.
- [x] Keine automatischen produktiven Deployments oder AI-Rechteausweitung.

Git main, Implementierung ausschließlich unter chain/, Spezifikationen unter docs/. Vor jedem Paket Git fetch, clean tree, ff-only pull, Katalog/Bestandsabgleich. Keine Secrets in Git. Aktuelle Testchain nicht stoppen, resetten oder neu initialisieren. Vorliegende Tabellen sind nachgerechnete Modellreferenzen, keine Ausführungstests. Erster Schritt P0.1 als isoliertes Studienpaket, parallel zur bestehenden Roadmap, ohne Konsensänderung.


## 8. Umsetzungsstand der Offline-Studie

- [x] P0.1 – [Testformat](SUBBATCH_ARCHITECTURE_V1.md), leere und belegte Gruppen, 45 Modellvarianten aus drei Lasten, drei Zeiträumen und fünf Gruppengrößen.
- [x] P0.2 – Neun gemeinsame Go-/Python-Vektoren für dichten und sparsamen Baum. Tests prüfen manipulierte Geschwister, Reihenfolge, Wiederholungen und Profilüberlauf.
- [x] P0.2 – SQLite-Index mit belegten Gruppen, Wiederaufbau in einer zweiten Datenbank und Schutz vorhandener Dateien.
- [ ] P0.2 – Wiederaufbau bei reiner Root-Speicherung aus Archiven unabhängiger Betreiber.
- [x] P0.3 – Globale Nummer, verschobene Starthöhe, virtuelle Nanosekunden und digitale Wurzel mit uint64-Grenztests.
- [x] P0.4 – RPC-Vergleich für Höhe 2 bis 101 auf temporärem Validator, Follower und nach Kaltstart mit `INPINITY_RELEASE_CHECK=1`. Die Probe verwendet nur temporäre Testschlüssel. Der erweiterte Test erwartet 20 nacheinander signierte Bank-TX mit abwechselnden Codes 0 und 5.
- [x] P0.4 – [DataHash und Standardbeweise](BLOCK_EVIDENCE_V1.md) für die archivierten Transaktionen geprüft. Die Go-Probe verwirft veränderte Bytes.
- [ ] P0.4 – Unabhängige Header-Verifikation, authentisierte Ergebniscodes und externes Archiv.
- [x] P0.5 – [Explorer-Navigator](EXPLORER_LIVE_V1.md) für lokale Berichte einschließlich leerer Positionen und fehlgeschlagener Ausführung. Mobiltest mit Gruppenwechsel.
- [x] P0.5 – Lokale RPC-Stichproben trennen Pending, enthaltene TX und fehlgeschlagene Ausführung. Lücken werden ausgewiesen. Bei widersprüchlichen Folgeblöcken pausiert die Anzeige bis zum manuellen Neustart.
- [x] P0.5 – Bis zu acht Zwischenhöhen pro Abruf nachladen, Verknüpfungen prüfen und nachgeladene TX und Fehler separat zählen.
- [ ] P0.5 – Dauerhafte Fortsetzung nach einem Browser-Neustart und Ersatzquelle für gelöschte RPC-Historie.

Aus dem Repository-Stamm führt `python3 -B chain/scripts/subbatch_study.py` die Speicherrechnung in ganzen Bytes aus. Der Test `test_storage` vergleicht die Archivgrößen der Profile 1 und 16 für alle neun Szenarien. Die Zahlen beschreiben den optionalen Modellindex. Der vorhandene CometBFT-Block wird dadurch nicht kleiner.

## Messung und Wiederanlauf

`python3 -B chain/scripts/subbatch_benchmark.py --rounds 5` misst 20 synthetische
Kombinationen. Mit `--archive DATEI --expect SHA256` misst das Werkzeug zusätzlich
den Median des direkten Wiederaufbaus und den Wechsel von einer gekürzten
Kopie zu einer vollständigen Kopie in einem getrennten lokalen Ordner.
`fallback_ns` enthält beide Leseversuche, Neuaufbau und Ergebnisvergleich.
`archive_plus_index_bytes` summiert die logischen Dateigrößen einer Kopie
und eines Index. `rebuild_blocks_per_second` beschreibt den lokalen
SQLite-Wiederaufbau. Konsensdurchsatz und entfernte Speicher sind ungemessen.

Der signierte Lauf wartet nach jeder Überweisung auf die Aufnahme in einen
Block. Er prüft Reihenfolge und Ergebnis, liefert keine Messung der maximalen
Last. Bei getrennten Dateisystemen kopiert der Test das öffentliche
Follower-Archiv zusätzlich in ein temporäres Verzeichnis unter `/dev/shm`.
Nach einer gekürzten Testkopie muss die zweite Quelle denselben Index
ergeben. Fehlt das zweite Dateisystem, protokolliert der Lauf SKIP.
Das RAM-Dateisystem simuliert weder dauerhafte Sicherung noch einen
unabhängigen Betreiber.

## Mehrkonten-Test und Archivpfade

- [x] Der [gewichtete Test](VALIDATOR_WINDOW_V1.md) prüft 40 einzelne
  Sendekonten mit vier parallelen CLI-Aufrufen sowie alle TX-Beweise
  der belegten Gruppen. Die Messung schließt den Quorumverlust ein.
- [x] Die [Explorer-Seiten](EXPLORER_LIVE_V1.md) erlauben das Nachladen
  über mehrere Abrufe. Historische Daten müssen am RPC vorhanden sein.
- [x] Für Idee 331 prüft `subbatch_archive.py --audit-replicas` mit
  `--archive DATEI --fallback ZWEITE_DATEI --expect SHA256` bis zu 16
  Pfade einschließlich der ersten Datei. Die Prüfsumme muss unabhängig
  vorliegen. Für jede passende eigenständige Datei entsteht ein temporärer
  Index. Derselbe Inode auf demselben Gerät zählt einmal. Exitcode 0
  verlangt mindestens zwei Dateisysteme mit übereinstimmenden Indizes.
- [ ] Unabhängige Organisationen, dauerhafte externe Speicherung und
  Dauerlast bei normaler Blockproduktion prüfen.

### Messpunkt vom 21.12.2026

[GitHub Actions für 7b01f0b](https://github.com/Xpective/inpinity-pyramid/actions/runs/50849725348/job/156943237855)
beobachtete 40 wartende TX bei Höhe 15. Nach dem Wiederanlauf lagen alle
40 in einem Block mit drei abgeleiteten Gruppen (16, 16, 8). Alle 40
ISBP-Pfade wurden geprüft. 20 Überweisungen gelangen, 20 scheiterten
erwartungsgemäß. Gesamtgas 2.148.600. Der Median bis zur CheckTx-Antwort
betrug einschließlich CLI 174,69 ms, p95 197,44 ms. Vom Prozessstart bis
zur Beobachtung aller 40 TX vergingen 1,670 Sekunden. Das ist eine einzelne
Messung mit vorgefülltem Mempool auf einem Runner.
