# App-Wiederherstellung und Zustandsvergleich · 407–412

20.12.2026 · [Roadmap](PROTOCOL_ROADMAP.md) · [Blocknachweise](BLOCK_EVIDENCE_V1.md)

Der Go-Test arbeitet mit separaten Datenbanken und temporären Verzeichnissen.
Die Produktionsgeometrie stammt aus den Git-Artefakten. Das SDK erzeugt pro
Testlauf einen temporären Validator und ein Testkonto. Innerhalb eines Laufs
verwenden beide Apps dieselben Genesis-Bytes. Hashes verschiedener Läufe
können daher voneinander abweichen.

## Geplante Arbeiten

### 407. Anwendung sichern und wiederherstellen

Nach Commit 100 liest der Test die ruhende Cosmos-Anwendungsdatenbank in
Schlüsselreihenfolge aus. Eine temporäre Datei enthält die Bytepaare als
JSON. Der Test importiert sie in eine leere dritte Datenbank, startet eine
frische App daraus und prüft Datenbankabbild, Commit-ID, Höhe, Pi, Phi,
Geometrie und Pyramid-Root. Der Test berührt kein Validator-Home.

### 408. AppHash unabhängig berechnen

Zwei getrennte Instanzen verarbeiten dieselben 110 synthetischen leeren
ABCI-Blöcke mit festen Zeitstempeln. Beide vergleichen den Hash aus
FinalizeBlock mit dem eigenen Commit und anschließend untereinander.
Das prüft denselben Programmstand in einem Prozess. Die Prüfung umfasst
keine unabhängigen Validatoren, Netzwerkabstimmung oder Nutzertransaktionen.

### 409. Erste Zustandsabweichung lokalisieren

Der Go-Test meldet die erste abweichende Höhe. Das Python-Werkzeug
prüft zwei Bündel aus Idee 392, inklusive Genesis-Identität, Prüfsummen,
Blockverkettung und identischem Zeitfenster. Es meldet beim ersten
abweichenden Header alle geänderten Felder mit beiden Werten. Der AppHash
im Header H bezieht sich auf den Zustand H−1. Unterschiedliche lokale
Formatierung der Genesis-Datei ist zulässig.

## Drei zusätzliche Verbesserungen

### 410. Beschädigte Sicherungen vor dem Import abweisen

Der Go-Test hält die SHA-256-Prüfsumme getrennt im Speicher. Vor dem
Anlegen der Zieldatenbank prüft er Prüfsumme, nichtleere Einträge,
streng aufsteigende Schlüssel und vorhandene Werte. Negativtests decken
Kürzung, Byteänderung, leere Liste und doppelte Schlüssel ab.

### 411. Fortsetzung nach Wiederherstellung

Die wiederhergestellte App verarbeitet Höhen 101 bis 110. Bei jedem Commit
muss der Hash mit beiden weiterlaufenden Instanzen übereinstimmen.
Ein erfolgreiches Öffnen der Datenbank allein genügt damit nicht.

### 412. Gleiches historisches Fenster über zwei RPC-Zugänge

Das Werkzeug liest die letzten 100 historischen Header vor der niedrigeren
synchronisierten Spitze. Der zweite Port muss bei Nutzung von
`--peer-port` eine andere Node-ID liefern. Beide IDs müssen stabil bleiben.
Ohne zweiten Port kennzeichnet die Ausgabe zwei Abfragen desselben Nodes
als `single_node_repeat`. Unterschiedliche IDs belegen allein keine
organisatorische Unabhängigkeit. RPC-Daten sind unauthentifiziert.

## Prüfung ab Repository-Stamm

```bash
(cd chain && GOMAXPROCS=2 go test ./app -run '^TestPyramidRecovery' -count=1 -v)
python3 -B -m unittest discover -s chain/scripts -p test_state_compare.py -v
GENESIS="$HOME/inpinity-genesis-validation-1/config/genesis.json"
python3 -B chain/scripts/state_compare.py --genesis "$GENESIS"
```

Für einen bereits eingerichteten zweiten Node auf demselben Rechner
`--peer-port "$PEER_PORT"` ergänzen. Vorhandene Blockbündel lassen sich
offline mit `python3 -B chain/scripts/state_compare.py --bundles "$LEFT" "$RIGHT"`
vergleichen. Fehler liefern einen Exitcode ungleich null.

| ID | Status | Nachweis | Grenze |
|---|---|---|---|
| 407 | [x] App-Abbild wiederhergestellt | chain/app/pyramid_restore_test.go | Node-Snapshot offen |
| 408 | [x] Zwei ABCI-Instanzen verglichen | TestPyramidRecoveryAndIndependentReplay | Getrennte Nodes offen |
| 409 | [x] Abweichungsdiagnose getestet | chain/scripts/test_state_compare.py | Keine Signaturprüfung |
| 410 | [x] Beschädigungen abgefangen | TestPyramidRecoveryImageRejectsDamage | Prüfsumme lokal |
| 411 | [x] Zehn weitere Commits verglichen | TestPyramidRecoveryAndIndependentReplay | Leere Blöcke |
| 412 | [x] RPC-Vergleich implementiert und synthetisch geprüft | chain/scripts/state_compare.py | Einzelnode bestanden, Peer offen |

[Go-Tests, Vet und Build auf 2b4df3c](https://github.com/Xpective/inpinity-pyramid/actions/runs/50632021890/job/156232751545)
bestanden. 92 Python-Skripttests bestanden in der Entwicklungsumgebung.
Die CometBFT-Blockdatenbank, der Signierzustand und das SDK-Snapshotformat
gehören nicht zum Testabbild. Ein vollständiger Node-Restore bleibt offen.

## Betreiberlauf auf `fa63a1b` am 20.12.2026

Beide Abfragen von Header 12.394 bis 12.493 ergaben für dieselbe Node
den identischen Bündelhash
`4732ef57bffb39630ab3be514cb5f1f7789fbbbb042679adf9609a0c749508bf`.
Die Zustände reichen von 12.393 bis 12.492. Der Modus war
`single_node_repeat`. Auch der isolierte Restore bei Höhe 100 und
die Fortsetzung bis 110 bestanden. Die Testchain erreichte synchronisiert
Höhe 12.517. Der Nachweis eines zweiten Nodes bleibt offen.
