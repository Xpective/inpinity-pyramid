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
gehören nicht zum Testabbild. Der separate Node-Test unter Idee 268 folgt unten.

## Betreiberlauf auf `fa63a1b` am 20.12.2026

Beide Abfragen von Header 12.394 bis 12.493 ergaben für dieselbe Node
den identischen Bündelhash
`4732ef57bffb39630ab3be514cb5f1f7789fbbbb042679adf9609a0c749508bf`.
Die Zustände reichen von 12.393 bis 12.492. Der Modus war
`single_node_repeat`. Auch der isolierte Restore bei Höhe 100 und
die Fortsetzung bis 110 bestanden. Die Testchain erreichte synchronisiert
Höhe 12.517. Der Nachweis eines zweiten Nodes bleibt offen.

## Idee 268 · Kaltsicherung eines temporären Nodes

Ab Repository-Stamm mit Go und Python 3 ausführen

```bash
python3 -B -m unittest discover -s chain/scripts -p test_node_restore.py -v
python3 -B chain/scripts/node_restore.py
```

Der zweite Befehl erzeugt ein eigenes temporäres Home, eine zufällige
Chain-ID, Testschlüssel und ein chaind-Binary aus dem Checkout. Er nimmt
keine Pfade zum Betreiberprofil oder zu privaten Schlüsseln entgegen.
Der Genesis-Builder verwendet die Pi-/Phi-Artefakte für eine Million Slots.
RPC und P2P lauschen auf Loopback. Die Testkonfiguration setzt timeout_commit
auf 150 ms. Diese Blockzeiten sind für Emissionsmessungen ungeeignet.

1. Das Skript erfasst die Header 2–101 samt kanonischen Commit-Referenzen
   und prüft ihre Verkettung. Die AppHashes betreffen die Zustände 1–100.
2. Erst nach Prozessende liest es die Signierhöhe und erfasst alle regulären
   Dateien des temporären Homes einschließlich Comet-Daten, App-Datenbank
   und Testschlüsseln. Es prüft Dateipfade und SHA-256 vor und nach der
   Wiederherstellung. Es lehnt Symlinks und bestehende Restore-Ziele ab.
3. Das Skript entfernt das temporäre Ausgangsprofil und nach der geprüften
   Wiederherstellung auch die Sicherung vor dem zweiten Start. Es vergleicht
   Node- und Validator-ID, historische Blöcke und AppHashes. Die Blockkette
   muss bis mindestens zehn Höhen über den alten Signierstand reichen.

Die Sicherung bleibt innerhalb des temporären Verzeichnisses. Die Ausgabe
enthält keine Schlüssel. Das Verfahren ist nur für diese neu erzeugte
Ein-Validator-Chain bestimmt. Kein Rücksetzen eines produktiven Signierstands.
Die gespeicherte Historie wird nachgelesen. Eine unabhängige Neuberechnung
durch einen zweiten Validator, SDK-State-Sync und ein CLI-Export/Import
bleiben separate Prüfungen.

### Abnahme in GitHub Actions am 20.12.2026

- [x] [31769e8 · Go und Node-Restore](https://github.com/Xpective/inpinity-pyramid/actions/runs/50640324281/job/156258836173)
  auf der temporären Chain `inpinity-drill-ebb1189c74fd`. Signierhöhe 103,
  100 übereinstimmende Headerdatensätze von 2 bis 101, Fortsetzung bis 113.
  Der laufbezogene Hash der Vergleichsdaten lautet
  `f0438b7a2f3e178c352cf18fee89aa847a13b074128717b66d04401ce5378375`.
  Neue Testschlüssel und Zeiten ergeben pro Lauf einen eigenen Hash.

### Parallelbetrieb mit dem Betreiberprofil · Idee 268

Auf macOS bestand mit e2be1ac die synthetische Prüfung. Der erste
temporäre chaind-Prozess beendete sich vor der Sicherung. Die alte
Fehlermeldung enthielt keine Ursache. Der Linux-Nachweis bleibt gültig,
die lokale Wiederholung auf macOS ist offen.

- [x] Nur im temporären Home setzt der Test `pprof_laddr = ""`.
  [Cosmos SDK v0.55.2](https://github.com/cosmos/cosmos-sdk/blob/v0.55.2/server/util.go)
  setzt beim Anlegen der Konfiguration standardmäßig localhost:6060.
  [CometBFT v0.40.1](https://github.com/cometbft/cometbft/blob/v0.40.1/node/node.go)
  kann bei einem belegten Anschluss bereits beim Start abbrechen.
  Diese Ursache ist für den ersten Mac-Lauf eine Hypothese.
- [x] Beide Startphasen protokollieren getrennt von der Schlüsselerzeugung.
  Bei frühem Prozessende meldet der Test Phase, Exitcode und erkannte
  Fehlerkategorien aus den letzten 64 KiB. Unbekannte Ausgaben bleiben privat.
- [x] Die CI belegt 127.0.0.1:6060 während des gesamten Wiederherstellungstests.
- [ ] Mac-Wiederholung im Parallelbetrieb. Am laufenden Profil keine Ports
  freigeben, keine Schlüssel kopieren und keinen Prozess beenden.
