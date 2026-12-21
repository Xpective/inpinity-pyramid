# Idee 392 – Portable Block Witness / Block Evidence V1

Status: Implementierung zur lokalen Abnahme; keine Konsensänderung. Ergänzung
zum bestehenden Katalog 1–391 und Gate 5 der [Roadmap](PROTOCOL_ROADMAP.md).
Bezug: 358, 390 (Teilvorbereitung), 354/359 (unverändert offen).

Der Read-only-Prüfer liest 100–1000 historische, aufeinanderfolgende Blöcke
des lokalen Millionenprofils über CometBFT RPC. Er vergleicht den lokalen
Genesis-App-State mit dem RPC-Genesis-App-State, prüft die bekannte
Pyramid-Identität, Block-/Commit-Konsistenz, Höhe, Chain-ID und Verkettung.
Die App- und Block-Protokollversion wird pro Header festgehalten. Ein
fehlendes `version.app` wird gemäß dem Protobuf-JSON-Default als 0
interpretiert; explizit ungültige Werte werden abgelehnt. `version.block`
bleibt erforderlich. Der
Header-AppHash bei Höhe H bezeichnet den vorherigen Anwendungszustand,
nicht den nach Block H. Der Tip wird bewusst ausgeschlossen.

## Zusätzliche Idee 392

Ein portables, versioniertes und deterministisch gehashtes JSON-Evidence-Bundle
kann offline auf strukturelle Konsistenz und unveränderte Prüfsumme geprüft
und mit einem zweiten Lauf verglichen werden. Dadurch lassen sich derselbe
historische Bereich nach einem Neustart oder auf einem unabhängigen Node
vergleichbar erfassen. Der lokale Genesis-Dateihash (exakte Bytes) und der
RPC-Genesis-Hash (kanonisiertes JSON dieses Tools) sind getrennt; beim
Vergleich dürfen sich lokale Dateiformatierungen unterscheiden.

```bash
cd ~/Desktop/inpinity-pyramid-main
python3 -B -m unittest discover -s chain/scripts -p test_block_evidence.py -v
mkdir -p "$HOME/.inpinity-local/evidence"
OUT="$HOME/.inpinity-local/evidence/blocks-$(date +%Y%m%d-%H%M%S).json"
python3 -B chain/scripts/block_evidence.py capture \
  --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json" \
  --output "$OUT"
python3 -B chain/scripts/block_evidence.py verify "$OUT"
```

Für den zweiten Lauf dieselbe Start-Höhe aus der Ausgabe explizit mit
`--start` angeben, bei Bedarf einen anderen lokalen RPC-Port mit
`--rpc-port`. Die beiden Dateien mit
`python3 -B chain/scripts/block_evidence.py compare DATEI1 DATEI2`
vergleichen. Bestehende Nachweisdateien werden nicht überschrieben.

## Grenzen

- Kein Reset, keine Signatur, keine Transaktion, kein neuer State, kein
  Validator-Key-Zugriff, kein Wechsel des Node-Homes.
- Die RPC-Antworten werden nicht als kryptographisch authentifiziert
  behandelt. Keine Neuberechnung von Block-Hashes, keine Signaturprüfung,
  kein Light Client. Ein Angreifer kann eine neue Prüfsumme berechnen.
  Eine extern aufbewahrte Prüfsumme ist zur Manipulationserkennung nötig.
- Der lokale Genesis-Dateihash identifiziert die Datei, nicht die
  gesamte remote Genesis byte-genau; die RPC-Genesis wird separat
  gehasht. Der Abgleich prüft Chain-ID, initiale Höhe, Pyramid-Root und
  gesamten App-State.
- Historische Daten müssen verfügbar sein. Bei Pruning oder zu großer
  Genesis-RPC-Antwort schlägt der Prüfer geschlossen fehl.
- Kein Ersatz für CLI-Export/Restore, unabhängigen Replay, Multi-Validator-
  AppHash-Nachweis oder die Freigabe des Merkle-Formats. Gate 5 bleibt bis
  zum realen Lauf offen.

## Ideen 206–208 · Regelversionen je Höhe

Der Beobachter `chain/scripts/rule_window.py` verwendet denselben
100-Block-Nachweis wie der [Supply-Abgleich](INPI_ECONOMY_ENGINE_V1.md).
Er fragt für jeden Header die zugehörigen CometBFT-Parameter ab.
Das bestehende Evidence-Format und die bisherigen Prüfsummen bleiben erhalten.

- **206** Der Headerwert consensus_hash wird nach CometBFT v0.40.1
  aus den beiden int64-Feldern max_bytes und max_gas nachgerechnet.
  Alle weiteren Parameter fließen in einen getrennten SHA-256-Wert über
  das kanonisch serialisierte RPC-Objekt ein. Dieser zweite Wert ist eine
  lokale Beobachtung. Auch Unterschiede in der JSON-Darstellung können
  ihn verändern. Ein falscher Header-Hash oder eine falsche Höhe führt zum Abbruch.
- **207** Das lokale Testprofil bindet Schema 1 und den Datei-Hash des
  Genesis-Manifests, das Entwurfsformat inpinity.slot.v1 und die
  Pyramid-Modulversion. Go und Python verwenden die gemeinsamen Prüfvektoren
  aus chain/app/testdata/rules_v1.json. Der letzte Leaf-Test enthält
  synthetische Ziffern. Diese Referenzen stammen aus dem Checkout.
- **208** protocol_version bezeichnet die Blockprotokollversion im Header.
  Die App-Version im Header und der App-Wert der Konsensparameter bleiben
  getrennt sichtbar. Jede Änderung eröffnet ein neues Segment. Die
  Zeitreihen-Prüfsumme bindet geordnete Höhen, Blockhashes und beobachtete
  Regeldaten. Die Zuordnung zu einem autorisierten Inpinity-Release oder
  dem damals verwendeten Binary bleibt offen.

Lokale Wiederholung des bereits gemessenen Fensters auf demselben Node

```bash
python3 -B chain/scripts/rule_window.py \
  --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json" \
  --start 13051 \
  --expect-blocks 9a11ea0ab36d503265dd56d3102638deecd316a422a8dd760b979af35c636785
```

Ohne Startwert und Prüfsumme wird das aktuelle historische Fenster gewählt.
Für eine erneute Prüfung mit gleicher Starthöhe kann zusätzlich
`--expect-timeline` mit dem vorherigen timeline_sha256 gesetzt werden.
Die Blockprüfsumme umfasst auch die lokale Genesis-Datei. Geänderte
Formatierung oder fehlende Historie können die Prüfung scheitern lassen.
Das Werkzeug startet keinen Node und ändert weder Konsens noch Genesis.

### Betreiberlauf 20.12.2026 auf 948a001

- [x] 206 und 208 auf inpinity-pyramid-1 in zwei Fenstern abgefragt.
  Beide ergaben jeweils ein Segment mit Blockprotokoll 11, Header-App 0
  und Parameter-App 0. Die 15 gemeinsamen Höhen 13.136–13.150 ergeben
  zusammen mit den übrigen Höhen 185 verschiedene Blöcke.
- [x] 207 Lokale Referenz mit Manifest 1, inpinity.slot.v1 und Pyramid-Modul 1
  durch TestRuleWindowVectors und den Python-Lauf geprüft.
- [ ] Release-/Binary-Zuordnung, autorisierte Regelwechsel und unabhängige
  Gegenprüfung offen. Beide Fenster stammen vom selben Node.

| Höhen | timeline_sha256 |
|---|---|
| 13.051–13.150 | `63170c789dbca9e8223c9a9956a2b943a7ffd25b24f900d1ff44c012df7fd65a` |
| 13.136–13.235 | `f8797c0e30b66bdab1d6886584a82eb22f67c58d541c2b1b1e5bd17657bdc890` |

Die erste Blockprüfsumme entsprach dem obigen Supply-Lauf.
Für das zweite Fenster gilt `de1510f9e9c8a5b730cd3df6ceb83d6f70acd9c0d6eeca3a31b93b319245ec28`.
Beide Segmente liefern rules_sha256
`0ae6893c04e6384e68746e3faee2ce917c1815206246cdd98a272ed219dcc5a2`.

## Abgleich von Blockdaten und ISBP-Index

Der [Restore-Test](APP_RECOVERY_V1.md) verwendet für jede Höhe die Block-ID und den AppHash des Vorzustands aus dem geprüften Headerfenster. `subbatch_archive.py` berechnet den CometBFT-DataHash über die geordnete Liste der TX-Hashes. Bei leeren Blöcken gilt SHA-256 der leeren Bytefolge. Die erste Ebene verwendet 0x00 vor der TX-ID, innere Knoten 0x01 vor beiden Kindern. Ein einzelner rechter Rest steigt unverändert auf.

Die Go-Gegenprobe in `chain/x/subbatch/merkle/archive_test.go` verwendet die im Projekt gebundene CometBFT-Bibliothek. Beide TXs haben Inklusionsbeweise, auch die gescheiterte Überweisung. Der Ausführungscode stammt separat aus `block_results`. Die Wiederholung prüft Konsistenz zwischen den Prozessen. Ein vertrauenswürdig verifizierter Konsensheader und ein authentisierter Ergebnisbeweis bleiben offen.

206–213: security_audit.py binds the existing rule-window and bank audit to
an identical historical block-evidence digest and the existing signed
header verification against supplied validator sets. Segment/timeline
hashes, header version and consensus_hash are compared. Only block limits
are directly committed by ConsensusParams.Hash; full parameters and bank
snapshots are still RPC observations, not independent state proofs. Binary
provenance at historical heights remains unverified. Report digest is an
integrity pin, not a consensus or production-authorization proof.

Die Header-Versionsfelder werden im Folgecommit direkt mit dem vom
Go-Verifier geprüften Header verglichen, nicht nur mit dem RPC-Record.
Journal und optionaler früherer Checkpoint müssen exakt denselben
Genesis-Fingerprint tragen. Keine lückenlose Historie zwischen Fenstern.
