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
