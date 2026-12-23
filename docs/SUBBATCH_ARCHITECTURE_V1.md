# INPINITY ∞ — Sub-Batch Protocol (ISBP) / Architecture V1

21.12.2026 · Entwicklungsrichtung vom Projektinhaber bestätigt · Spezifikationsentwurf, keine Aktivierungsfreigabe.
Geprüfte Basis e94c22e5b729322d1dcb56a9f8318e48f4b41ca3. Ergänzung zu Ideen 397, 399, 402–412, keine neuen kanonischen IDs. Kein neuer Konsens, keine Genesis-/State-Änderung, keine zusätzliche Emission. ADR-Nummer erst nach Prüfung vergeben; dieser Text ist Entscheidungsvorlage, kein angenommener Konsens-ADR.

## 1. Fundament und Ziel

PYRAMID-FIRST: Pi/Phi und die eine Million committed Genesis-Slots bleiben unverändert. Cosmos SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0 sind die geprüfte go.mod-Basis. 6 s Zielintervall, keine Finalitätsgarantie. Native INPI noch nicht aktiviert. Die Blockhöhe läuft nach 1.000.000 weiter. [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md) / [DEC-002](OPEN_DECISIONS.md) bleiben offen: Referenz ist kein Verbrauch, Claim oder Eigentum. Off-chain ISBP kann unabhängig davon entwickelt werden; keine Integration in x/pyramid ohne dessen Entscheidung.

MacroBlock ist der einzige verbindliche CometBFT-Block. 8192 = 2^13 logische MicroBatch-Positionen dienen dem Erfassungsraster und Teilnachweisen. Nur belegte Positionen müssen gespeichert werden, leere Leaves werden rekonstruiert. Mehrere TX dürfen eine Position teilen. Keine zusätzlichen Validatoren, Konsensrunden, Rewards, Slots oder Sonderrechte. Ein 32-Byte MicroRoot ist Commitment, nicht Kompression der Originaldaten.

## 2. Zwei getrennte Erfassungswege

```mermaid
flowchart TD
    T["Signierte TX"] --> M["Mempool / CheckTx"]
    M --> R["Optionaler Fast Receipt: lokal"]
    M --> P["Block Proposal"]
    P --> C["CometBFT / SDK FinalizeBlock / Commit"]
    C --> B["Committed MacroBlock"]
    B --> G["Deterministisches Capture Grid"]
    G --> F["Belegte MicroBatches"]
    G --> E["Virtuelle Empty-Hashes"]
    F --> MR["MicroRoot"]
    E --> MR
    MR --> A["Rekonstruierbarer Proof Index"]
    R --> J["Separates Receipt Journal"]
    J -. "Optional später: Receipt-Commitment" .-> B
    A --> EX["Explorer / AI Observatory"]
```

Der kanonische Index beweist, welche TX im committed Block aufgenommen wurden, auch fehlgeschlagene inkludierte TX. Nicht aufgenommen, verworfen, abgelaufen, ersetzt oder nur lokal empfangen bleiben getrennte Beobachtungen. Ein aus Blockdaten abgeleiteter Root beweist nicht sämtliche Ereignisse zwischen zwei Blöcken. Signierte Receipts beweisen höchstens die Aussage des ausstellenden Dienstes, nicht weltweite Empfangsordnung, Verfügbarkeit, korrekte Ausführung oder Finalität. Optionales Receipt-Commitment benötigt eigenes Datenverfügbarkeits-, Datenschutz-, Spam- und Auslassungsmodell; keine Vollständigkeitsbehauptung. Unbestätigte TX sind kein bestätigtes Guthaben.

## 3. Zwölf Architekturideen

| Nr. | Idee | Vertrag / Grenze |
|---:|---|---|
| 1 | Sparse Sub-Batch Tree | 8192 virtuelle Leaves; belegte Positionen und optional Cache; standardisierte leere Teilbäume |
| 2 | Global Sub-Batch Address | Chain-ID, Genesis-Identität, Version, Höhe, Index; numerische Referenz optional, kein Eigentum |
| 3 | Dual Clock | Consensus-Zeit, lokale Beobachtungszeit und virtueller Offset getrennt |
| 4 | Transaction Confirmation Levels | SIGNED, RECEIVED, CHECKED, PROPOSED, COMMITTED_SUCCESS/FAILURE, PROOF_VERIFIED; DROPPED/EXPIRED/REPLACED separat |
| 5 | Fast Receipt Protocol | eigener Dienstschlüssel, TX-Hash, Kontext, Nonce, Frist, Signatur; keine Konsensschlüssel oder Inklusionsgarantie |
| 6 | Transaction Conflict Engine | SDK Sequence, Bank und State bleiben allein verbindlich; spekulativer State verwerfbar |
| 7 | Adaptive Execution Scheduler | Arbeitsgruppen nach Last; keine 8192 Wartezyklen; SDK-Optionen zuerst messen |
| 8 | Fair Batch Exchange | DEX-Forschung zu Batch-Auktion, Limits, MEV; keine FIFO-Fairnessgarantie |
| 9 | Proof Passport | kanonische TX-Inklusion, authentifizierter Root und separater Ausführungs-/State-Nachweis |
| 10 | AI Performance Observatory | lesende Messwerte, Counter-Mind, Holdout, menschlicher Review; keine Rechteänderung |
| 11 | Progressive Settlement | sofortiges Pending-Feedback, Eigentum/Zahlung erst nach überprüftem Erfolg |
| 12 | Infinite Continuity & Recovery | Blockhöhe unabhängig von Genesis-Kapazität; archivierte Daten, Replay, Versionierung, Überlaufgrenzen |

### Fünf Langzeiterweiterungen

| Idee | Ziel |
|---|---|
| Adaptive Storage Engine | sparse, dense, root-only als austauschbare Indexdarstellungen, gleicher Root bei gleicher kanonischer Belegung |
| Historical Epoch Archive | versionierte überprüfbare Blockbereiche, unabhängige Replikate, explizite Verfügbarkeit |
| Recursive Archive Commitment | Merkle-Commitment über archivierte Bereiche, zusätzlich zum ursprünglichen Blockbeweis |
| Cryptographic Evolution Registry | alte Beweise und neue Hash-/Signaturschemata verknüpfen, keine Überschreibung der Historie |
| AI Civilization Memory | langfristige technische, wirtschaftliche und historische Evidenz mit Herkunft und Revision |

## 4. Kanonischer Datenvertrag: P0-Entwurf

Keine echte Zeitzuordnung aus lokalen Mempool-Uhren. V0 Offline-Kandidat: TX in exakt committed Reihenfolge nach TX-Index gruppieren; Standardkandidat 16 TX je MicroBatch, Vergleichsparameter 1/4/8/16/32 ausschließlich für Studien. i=floor(tx_index/group_size), inner_index=tx_index mod group_size, 0-basierte Indizes. Bei N > 8192*group_size darf das Offline-Tool keine TX abschneiden: explizit UNSUPPORTED_PROFILE melden und anderes versioniertes Profil untersuchen. Dies darf niemals Blockproduktion stoppen. Kein Reordering. Spätere kanonische Gruppierungsänderung benötigt eigene Version; reine Speicherrepräsentation darf Root nicht ändern.

Virtueller Offset t_i=floor(i*6_000_000_000/8192) Nanosekunden; 0,732421875 ms nominelle Rasterauflösung, kein gemessener Empfangszeitpunkt oder Ausführungsintervall. Tatsächlicher Blockzeitstempel aus Header, lokale Beobachtungszeit separat mit Quelle und Clock-Unsicherheit. Digital Root = [1,2,4,8,7,5][i mod 6], 1365 volle Perioden plus 2 Positionen. Keine Sicherheits- oder Rarity-Funktion.

Adresse: chain_id : genesis_fingerprint : scheme_version : height : sub_index. Optional G=(H-H0)*8192+i mit H0=initial_height; z.B. H0=1, H=20000, i=4096 -> G=163835904. Integer/Überlauf prüfen, keine Modulo-Wiederverwendung. Keine Slot-Verknüpfung erforderlich.

### Merkle-Spezifikation zur Prüfung (kein Freeze)

SHA-256, domain-separierte und versionierte Hash-Preimages, feste big-endian Integer-/Length-Prefix-Kodierung, kanonische Bytes und separate Tags für TX-Leaf, inneren Knoten, belegtes äußeres Leaf, leeres Leaf, äußeren Knoten und Root-Hülle. TX-Leaf bindet Roh-TX-Hash und globalen TX-Index. Inneres Commitment bindet Anzahl und Reihenfolge, eindeutige Padding-Regel. Äußeres belegtes Leaf bindet Index, TX-Anzahl und inneren Root. Standardisiertes Empty-Leaf ohne individuelle Index-/Höhenfelder ermöglicht rekursive Vorberechnung der leeren Teilbäume; Pfad bindet Position. Root-Hülle bindet Chain-/Genesis-Identität, Version, Blockhöhe, committed Block-ID, Gruppierungsprofil und TX-Anzahl. Keine zirkuläre Abhängigkeit bei späterer On-chain-Verankerung: Kontext aus bereits bekannten Feldern wählen, nicht Hash eines Headers, der denselben Root direkt/indirekt enthält.

Baum: 8192 Leaves, 8191 innere Knoten, 16383 insgesamt; 13 Geschwisterhashes = 416 B. Bei 16 TX pro Batch und gepaddetem inneren Baum 4 weitere Ebenen = 544 B reine Hashdaten. Vollständiger Proof größer (TX, Indizes, Versions-/Kontextdaten, Header/Commit bzw. State-Proof). Keine neue Header-Struktur. Vor Freeze vollständige Byte-Spezifikation und Go/Python-Testvektoren, Negativtests für manipulierte Anzahl/Index/Version/Root/Padding und leere TX-Liste.

Protobuf-Kandidat: SubBatch { parent_height:uint64, sub_index:uint32, tx_count:uint32, inner_root:bytes, leaf_hash:bytes }; SubBatchRoot { scheme_version:uint32, parent_height:uint64, block_identity:bytes, group_size:uint32, tx_count:uint64, root:bytes }. Digital Root und virtueller Offset ableitbar. Keine generierten Proto-Dateien oder Keeper in P0.

## 5. Verankerung und Finalität

| Stufe | Aussage | Änderung |
|---|---|---|
| A: Off-chain-Replay | Root aus committed TX reproduzierbar; Authentizität über Block-DataHash / verifizierten Header und vollständige Ableitung | keine |
| B: ABCI-Event | Indexierungshinweis, nicht automatisch ein authentifizierter State-Proof | App-Änderung erst nach Review |
| C: App-State-Commitment | deterministischer Root im SDK-State, Proof gegen AppHash; Ergebnis H im Folgeheader H+1 beachten | koordiniertes SDK-Upgrade, gleiche Konsens-Engine |
| D: optional Receipt-Commitment | bindet explizit ausgewählte Belege, keine Vollständigkeitsgarantie | eigener Entscheidungs-/Upgradevertrag |

Proof gegen beliebigen off-chain MicroRoot reicht nicht. Standard-CometBFT TX-Proof gegen DataHash zuerst prüfen; Zusatznutzen von ISBP empirisch nachweisen. Inclusion != erfolgreiche Ausführung; Result-/State-Proof getrennt prüfen. AppHash-gebundene Erweiterungen sind konsensrelevante Anwendungsausführung, obwohl der Konsensalgorithmus unverändert bleibt.

CheckTx prüft nur vorläufig. ABCI++ ExtendVote / VerifyVoteExtension betreffen Precommit der jeweiligen Höhe; Extensions H stehen dem Proposer H+1 zur Verfügung. Kein automatischer 100-ms-TX-Preconfirm. Lokale Receipt-Signatur ist keine BFT-Stimme. Proposal- und Mempool-Beobachtungen dürfen nicht in deterministischen State eingehen. Keine garantierte 1-ms-Ausführung, 100-ms-Preconfirmation oder 6-s-Hard-Finality. Keine TPS-Zusage ohne Benchmark.

## 6. Sieben ursprüngliche technische Ansätze

| Ansatz | Einordnung |
|---|---|
| 8192 Sub-Batches | P0 Offline/Explorer, später optionaler Root |
| Off-chain Sequencer | P3 Forschung; separates Trust-, Ausfall-, Zensur- und Dezentralisierungsmodell |
| Parallel Execution | P2 Forschung nach Baseline, SDK-Funktionen zuerst; deterministische Konflikt-/Replay-Prüfung |
| ABCI++ Vote Extensions | P2 optional, kein garantierter Latenzgewinn; Höhenaktivierung und unabhängige Validatoren |
| DAG-Sub-Blöcke | nicht Bestandteil von V1, kein Konsensersatz |
| Optimistic Execution / Fraud Proofs | SDK-interne spekulative Ausführung getrennt von Rollup-Fraud-Proofs; kein Rollup in V1 |
| Native Fast Paths / Precompiles | optional nach Profiling; kein EVM-Precompile vorausgesetzt; Gas/State/Signaturregeln unverändert |

DEX zeigt Order empfangen, dann Settlement; keine garantierte Reihenfolge oder Preisfixierung bei Eingang. NFT-Mint zeigt Pending statt zugesichertem Eigentum. Zahlung zeigt unterwegs, Händler bewertet eigenes Risiko, finale Zahlung erst nach Commit-Erfolg. Game-Fi reserviert Item provisorisch, handelbar erst nach Commit. Social-Tip bleibt Pending. IoT sammelt lokal und verpflichtet Batch-Root; Sensordaten bleiben verfügbar, keine behauptete exakte Ereigniszeit ohne Quelle. IBC braucht verifizierte Gegenkettenzustände und Packet/Ack; keine 400-ms-Vier-Hop-Zusage.

## 7. Recovery über Generationen

```mermaid
flowchart TD
    V["Validatoren / Full Nodes"] --> S["Aktueller State + notwendige Historie"]
    V --> B["Committed Blocks"]
    B --> A["Unabhängige Archive"]
    A --> E["Versionierte Epoch-Manifeste"]
    E --> R["Rekonstruktion / Replay"]
    R --> P["Proof Passport"]
    P --> L["Light Client / Explorer"]
    E --> M["AI Historical Memory"]
    K["Krypto-Migrationsregister"] --> E
```

Blockarchiv enthält Original-TX, Header, Commit, Validator-Set- und Versions-/Upgrade-Evidenz sowie nötige Ergebnisse/State-Daten. Snapshots allein rekonstruieren nicht jede historische TX. Pruning nur mit dokumentierter Datenverfügbarkeit und unabhängigen Restore-Tests. Root-only ist nicht Archiv. Signaturen, historische Trust-Anker, Light-Client-Trusting-Period und alte Decoder erhalten. Vor späterer Krypto-Migration alte Evidenz unter neuem Schema authentifizieren und Zeit-/Vertrauensgrenzen offenlegen; kein rückwirkender Sicherheitsbeweis nach Schlüssel-/Hash-Kompromittierung. SHA-256 und heutige Signaturen nicht als 250 Jahre sicher garantieren. Replikation, Bitrot-Prüfung, Formatmigration, Recovery-Drills und Finanzierung separat planen.

## 8. Wirtschaft und AI

Keine INPI für MicroBatches. [Economy Engine](INPI_ECONOMY_ENGINE_V1.md) bleibt maßgeblicher Entwurf; 100 INPI je Reward-MacroBlock am Anfang, Halving und Cap nicht durch ISBP geändert. Gebühren sind Transfers, kein zusätzlicher Mint. Mehr TPS ist keine Nachfragegarantie. [AI Economic Observatory](AI_ECONOMIC_OBSERVATORY_V1.md) mit Performance Observatory verknüpfen: empirische Daten, getrennte synthetische Szenarien, Quellenbindung, Counter-Mind, Holdout, Memory Pyramid, menschliche Freigabe. Kein AI-Signer oder automatischer Konsens-/Budgetwechsel. [Human Sovereignty](HUMAN_SOVEREIGNTY_63_37.md) gilt unverändert.

Nächster Schritt: [Performance- und Langzeitplan](SUBBATCH_PERFORMANCE_PLAN_V1.md). Off-chain P0 nach Bestandsabgleich; keine Live-Aktivierung.

## 9. Offline-Testformat ISBP V0

Der Test verwendet SHA-256 über die Verkettung von ASCII `ISBP`, einem Versionsbyte 0, einem Tag-Byte und den Feldern der folgenden Tabelle. Alle Integer sind vorzeichenlos und Big Endian. Hashes belegen 32 Rohbytes. Das Format gilt ausschließlich für die Studie.

| Tag | Felder in Reihenfolge |
|---|---|
| 0 | TX-Index im Block (u32), SHA-256 der rohen TX |
| 1 | Linker und rechter innerer Hash |
| 2 | Keine Felder, inneres Padding bis zur Gruppengröße |
| 3 | Äußerer Index (u16), tatsächliche TX-Anzahl (u8), innerer Root |
| 4 | Keine Felder, unbesetzte äußere Position |
| 5 | Linker und rechter äußerer Hash |
| 6 | Länge der ASCII-Chain-ID (u16), Chain-ID, PIC-Fingerprint, Höhe (u64), Block-ID-Hash, Gruppengröße (u8), TX-Gesamtzahl (u32), äußerer Root |

Gruppen beginnen bei Index 0. Die letzte Gruppe wird rechts aufgefüllt. Unbelegte Gruppen erhalten Tag 4. Python berechnet nur den belegten Präfix und einen Leerwert je Ebene, Go bildet im Test alle 8192 Positionen. Der Pfad enthält zuerst die inneren und dann 13 äußere Geschwister, jeweils vom Blatt nach oben. Der Prüfer erhält den erwarteten Root separat. Bei 16 TX je Gruppe sind es 544 Hash-Bytes. Der leere Block hat keine Inklusionspfade.

Die neun gemeinsamen Vektoren in `chain/x/subbatch/merkle/vectors.json` verwenden `study-1`, Höhe 42, 32-mal Byte 0x11 als Test-Fingerprint und 32-mal Byte 0x22 als Block-ID. Jede Test-TX besteht aus ihrem u32-Index. Die tatsächliche Restore-Probe verwendet den Fingerprint des Pyramid-Identitätszertifikats aus dem Preflight und die Block-ID des jeweiligen Headers. Sie vergleicht SHA-256 über die 100 aufeinanderfolgenden Roots. Leere Blöcke bleiben im Vergleich.

Die Probe vergleicht RPC-Daten auf Konsistenz. Ein gemeinsamer falscher Datenlieferant lässt sich damit nicht ausschließen. [Archiv und Wiederaufbau](APP_RECOVERY_V1.md) vergleichen den DataHash mit RPC-Headern und prüfen die Standardbeweise mit CometBFT. Ausführungscodes werden separat abgeglichen. Der ISBP-Root enthält keine Ausführungscodes. Ein unabhängig authentisierter Header, Ergebnisbeweise und getrennte Archivbetreiber bleiben offen. Die Studie enthält keine Beobachtung des Mempools und belegt keine Ankunftszeit.

085–099: bestehende ISBP-Archive werden ohne Änderung des V0-Formats
an Off-chain-Checkpoints gebunden. Der Verifier rekonstruiert den Index
und vergleicht jeden Archiveintrag mit den hashverketteten Headern;
DataHash authentifiziert die Tx-Bytes relativ zu diesen Headern, nicht
die RPC-Result-Codes. Extern gepinnter Checkpoint erforderlich. Keine
Änderung an Konsens, Slot-Verbrauch oder Reward-Logik.

Nachtrag: Result-Codes werden im Checkpoint-Kandidaten relativ zu den
hashverketteten Headern durch CometBFT NewResults/LastResultsHash
geprüft; vorheriger Abschnitt beschreibt den ersten Zwischencommit.
Das Archivformat bleibt V0. Events/Logs außerhalb des deterministischen
Commitments und unabhängige Chain-Trust-Verankerung bleiben offen.


### P0 cross-domain regression: ISBP does not define the reward ordinal

The existing offline protocol window is derived solely from explicit SDK heights, start profile and Genesis gross. The Python regression in test_native_p0.py varies all five ISBP groups, three synthetic inclusion sequences and two heights at the Genesis boundary (30 distinct roots expected). The reward window is unchanged. Raw transaction bytes do not prove execution success; this is a projection separation regression, not evidence that every native mint path is protected. No replay payout or second finality is introduced. CI execution pending.
