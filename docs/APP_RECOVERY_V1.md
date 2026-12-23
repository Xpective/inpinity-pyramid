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
| 408 | [x] Zwei ABCI-Instanzen verglichen | TestPyramidRecoveryAndIndependentReplay | P2P-Test siehe 412 |
| 409 | [x] Abweichungsdiagnose getestet | chain/scripts/test_state_compare.py | Keine Signaturprüfung |
| 410 | [x] Beschädigungen abgefangen | TestPyramidRecoveryImageRejectsDamage | Prüfsumme lokal |
| 411 | [x] Zehn weitere Commits verglichen | TestPyramidRecoveryAndIndependentReplay | Leere Blöcke |
| 412 | [x] RPC-Vergleich implementiert und synthetisch geprüft | chain/scripts/state_compare.py | Validator und separater Full Node geprüft |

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
die Wiederholung auf macOS ist unten dokumentiert.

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
- [x] Mac-Wiederholung im Parallelbetrieb auf 94ad084. Am laufenden Profil keine Ports
  freigeben, keine Schlüssel kopieren und keinen Prozess beenden.

### Betreiberlauf auf 94ad084 am 20.12.2026

Auf dem Mac belegte der laufende Validator 127.0.0.1:6060. Die getrennte
Testchain `inpinity-drill-36cd6903d2d3` startete bei abgeschaltetem
Profiler. Die 100 Datensätze von 2 bis 101 stimmten nach der Kaltsicherung
überein. Signierhöhe vor dem Stopp 103, Prüfung nach Neustart bis 113.
Prüfsumme der Historie
`f792398c198e5624e7d8eaa33c10e738830a1a3c2ef407132e7acb5dc55e19c1`.

Der Betreiber-Node blieb bei gleicher PID synchronisiert und ging während
des Restore-Tests von Höhe 13.526 auf 13.541 weiter. Der spätere
Vergleich 13.453–13.552 war eine Wiederholung auf diesem einen Node.
Er belegt keine Synchronisation zweier Nodes.

### Getrennte Datenbanken für 390 und 412

Der erweiterte Test startet zusätzlich einen temporären Full Node mit
eigenen Node- und Validator-Schlüsseln und ohne Stimmgewicht. Nur die
Genesis-Datei wird vom Validator übernommen. Die Blöcke kommen über eine
lokale P2P-Verbindung. Der Test vergleicht zwei verschiedene Node-IDs,
die Rollen und die gleichen 100 historischen Headerdatensätze einschließlich
der AppHashes. Bei einer Abweichung meldet state_compare das erste
abweichende Feld und die betroffene Höhe.

Zusätzlich liefert abci_info den zuletzt ausgeführten Zustand H des Full
Nodes. Der Test wartet auf einen historischen Header H+1 beim Validator
und vergleicht dessen AppHash mit dem lokalen Ergebnis des Full Nodes.
Die Ausgabe peer_comparison enthält diese einzelne ABCI-Prüfung getrennt
vom Vergleich der 100 gespeicherten Header. Beide Prozesse verwenden dasselbe
Binary auf demselben Rechner. Der Test umfasst einen stimmberechtigten
Validator. Mehrere Validatoren und unabhängige Rechner bleiben offen.

Der anschließende [CLI-Export und Neuimport](GENESIS_PRODUCTION_IMPORT.md)
arbeitet mit einem weiteren temporären Home. Das Betreiberprofil wird
in keiner Phase verwendet.

### CI-Nachweis auf 091c495 am 20.12.2026

- [x] [GitHub Actions](https://github.com/Xpective/inpinity-pyramid/actions/runs/50663640956/job/156331753854)
  verglich Header 3–102 (Zustände 2–101) auf zwei synchronisierten Nodes.
  Der lokale ABCI-Hash für Höhe 103 stimmte mit Header 104 überein
  (`bfa17351a6c26d7376b965361c8eda9dc7c443746b15e25c4f3e84f387b4bb63`).
  Der Restore verglich zusätzlich 2–101 und setzte die Produktion
  ab Signierstand 135 bis zur geprüften Höhe 145 fort.
- [x] Mac-Lauf auf 47de6f5 am 20.12.2026 mit inpinity-drill-353ed2b6b8f8.
  Validator und Full Node stimmten für Header 2–101 überein. Der lokale
  AppHash auf Höhe 102 stimmte mit Header 103 überein
  (`0e663750a1afc7efdd75cfa64ba024ee593f5fa3bbf953c92ccc716c9fb066c0`).
  Die Kaltsicherung bei Signierhöhe 123 lieferte 100 übereinstimmende
  Datensätze und eine Fortsetzung bis 133. Das separate Betreiberprofil
  blieb bei derselben PID synchronisiert. Die anschließende Live-Abfrage
  13.687–13.786 war eine Wiederholung auf einem Node.

  Fenster und Höhen
  können pro Lauf variieren. Das Vergleichsfenster beginnt frühestens
  bei 2, da der erste Block keinen Vorgängerhash besitzt.

## Creator-Upgrade in Kopien der ABCI-Datenbank

`chain/app/creator_upgrade_test.go` erweitert den Test
`TestPyramidRecoveryAndIndependentReplay`. Die Originalstrecke bis Höhe
110 bleibt ohne Creator-Store. Die folgenden Höhen gelten nur im Test.

| Höhe | Vorgang | Prüfkriterium |
|---|---|---|
| Block 100 | Geprüftes Abbild der App in eine eigene Datenbank laden | Creator fehlt im Standard-Genesis |
| Block 101 | Direkt über UpgradeKeeper geplanten Wechsel für 102 mitcommitten | Beide Kopien übernehmen denselben Commit und dieselbe Vorgeschichte |
| Block 102 | StoreUpgrades.Added öffnet den neuen IAVL-Store. Der SDK-PreBlocker ruft den Handler auf | Leerer Creator-Export entspricht dem Modulstandard |
| Block 103–104 | Eine Kopie läuft weiter, die andere lädt das Abbild von 102 mit regulärem Loader und weiterhin registriertem Handler | Gleiche AppHashes beider Upgrade-Pfade für 102–104, eine Ausführung je Pfad, Abschluss auf 102 |

Der Test prüft die Bankbilanz nach jedem Schritt. Zum Schluss vergleicht
er die Pyramid-Daten mit den Produktionsartefakten und die Modulversionen
mit der alten Tabelle plus creator_fixture. Die AppHashes werden zwischen
den zwei aktualisierten Instanzen verglichen. Die unveränderte App führt
einen anderen Zustand.

- [x] 202 und 369 als Test einer geplanten Store-Erweiterung mit dem
  SDK-UpgradeKeeper und anschließendem Neustart.
- [x] 391 als Teiltest der Aktivierungsgrenze. Ein Wechsel der
  Block-zu-Slot-Regel ist weiterhin offen.
- [ ] Governance-Abstimmung, Cosmovisor, Binärwechsel eines Validatornetzes
  und tatsächliche Slot-Regeländerung separat prüfen.

Der Test legt den Plan direkt in der kopierten App an. Er verwendet
keinen Node-Home-Ordner des Betreibers. Die Testdatenbank darf nur mit
dem Test-Loader und Handler fortgesetzt werden. Für chaind gibt es
keinen freigegebenen Upgrade-Plan.

Aus dem Verzeichnis chain

```bash
GOMAXPROCS=2 go test ./app -run '^TestPyramidRecoveryAndIndependentReplay$' -count=1 -v
```

- [x] [GitHub-CI auf 93974e7](https://github.com/Xpective/inpinity-pyramid/actions/runs/50667566881/job/156344041468) mit App-Test, Vet, Build und separater Node-Wiederherstellung bestanden.

## Archivwechsel und signierter Wiederherstellungsbericht (327–334)

Der Drill erweitert den Validator/Follower-Test um eine zweite
Wiederherstellungsstrecke. Die Kaltsicherung der gestoppten Testnode
bleibt privat im temporären Verzeichnis. Das zusätzliche Archiv enthält
ausschließlich den CLI-Export der Testchain und dessen Manifest. Es
enthält weder das Node-Home noch Dateien aus dem Schlüsselverzeichnis.
Der Drill veröffentlicht keine Daten und akzeptiert kein produktives Home.

### Ablauf und Prüfgrenzen

- [x] **329, 270** Validator und Follower liefern für denselben Punkt
  Blockhash H und AppHash aus dem Folgeheader H+1. Der Vergleich prüft
  auch Netzwerk, Höhe, Root und unterschiedliche Node-IDs. Bei Widerspruch
  stoppt er mit Höhe, Quelle und abweichenden Feldern. Die bestehenden
  100 Header und der separate ABCI-Abgleich bleiben erhalten. Dies ist
  ein lokaler Beobachtungsvergleich gemäß dem [Recovery-Entwurf](RECOVERY_PROTOCOL.md).
  Er ersetzt weder die Commit-Prüfung eines Light Clients noch einen
  extern verankerten Checkpoint.
- [x] **327, 257, 258** Das Testformat `inpinity.recovery.v1` verpackt
  `manifest.json` und `export.json` in ein tar.gz mit festen Dateinamen,
  Modus und Zeitwerten. Das äußere Manifest bindet die geordnete Liste
  der Teile von höchstens 256 KiB mit Länge und SHA-256, das komprimierte
  Archiv und die Herkunft des Exports. Der erwartete Manifestwert stammt
  aus der Erstellung und wird getrennt von den Kopien übergeben.
  Als Vergleich über Kompressionsversionen hinweg dient der SHA-256-Wert
  der unveränderten Exportbytes. Grenze im Test sind 32 MiB Exportdaten.
- [x] **328, 331** Beide lokalen Verzeichnisse werden vollständig gelesen.
  Im ersten wird testweise ein Teil entfernt. Die Prüfung erwartet
  `[[true,true],[false,true]]` und einen bytegleichen Export aus der
  zweiten Kopie. Nur diese Daten werden in die neue Chain übernommen.
  Fehlen beide Kopien, schlägt der Test fehl. Die Prüfung läuft in
  der GitHub-CI. Zwei unabhängige Betreiber und getrennte Ausfallbereiche
  bleiben offen. Es handelt sich um einen CLI-Export, kein State-Sync-Abbild.
- [x] **333, 334, 254, 213** Beim Neustart aus der Kaltsicherung bleibt
  die ursprüngliche Chain-ID bestehen. Der gesonderte Import verlangt
  eine andere ID. Der Bericht hält die ursprüngliche ID, Exporthöhe,
  Exporthash, Root, Ziel-ID und den Hash der neuen Genesis unter
  `cli_roundtrip.lineage` fest. Die Prüfung vergleicht den Root mit der
  bekannten Pyramid-Identität und die kanonischen Pyramid-Daten vor
  und nach dem Import. Ein gleicher Gesamt-AppHash zwischen verschiedenen
  Netzwerken ist keine Voraussetzung. Die Herkunftsreferenz liegt im
  Bericht außerhalb des Genesis-Schemas.
- [x] **330, 256** Die separate Funktion `recovery_witness.label`
  klassifiziert vorgegebene Testbeobachtungen pro Netzwerk. Vor Aufnahme
  gilt `submitted`, nach Aufnahme `included`. Bitcoin erreicht mit sechs
  Bestätigungen `confirmed`. Ethereum erreicht `finalized` nur mit einem
  vorgegebenen positiven Beacon-Prüfergebnis. Die Funktion lehnt eine
  Bestätigungszahl als Ethereum-Nachweis ab. Sie führt keine Beacon-Prüfung
  durch und sendet nichts an externe Netzwerke.
- [x] **332** Nach erfolgreichem Drill signiert `chain/cmd/recoverylog`
  fünf geordnete Einträge mit einem temporären Ed25519-Schlüssel. Die
  Einträge binden Peer-Vergleich, Historie, Archivmanifest, Herkunft und
  den gesamten Abschlussbericht ohne Signaturteil. Jeder Eintrag enthält
  den vorherigen Hash. Die Domäne lautet `inpinity.recoverylog.v1`.
  Der private Schlüssel verlässt den Signaturprozess nicht. Die CI prüft
  die gespeicherte Datei erneut und erwartet bei einer veränderten Endhöhe
  einen Fehler. Die Signaturen entstehen nach dem Lauf. Ein laufendes
  externes Journal für abgebrochene Versuche und eine dauerhafte
  Betreiberidentität fehlen noch.

### Reproduktion aus dem Repository-Stamm

```bash
python3 -B -m unittest discover -s chain/scripts -p 'test_recovery_witness.py' -v
(cd chain && go test -count=1 ./cmd/recoverylog)
REPORT_DIR="$(mktemp -d)"
python3 -B chain/scripts/node_restore.py --report "$REPORT_DIR/report.json"
```

Der Berichtspfad muss neu sein. Bei der Erstellung die Werte
`incident.public` und `incident.head` über einen vertrauenswürdigen
separaten Weg sichern. Für die spätere Prüfung mit diesen Werten als
Umgebungsvariablen genügt der folgende Befehl. Er startet keine Node.

```bash
python3 -B chain/scripts/node_restore.py --verify "$REPORT_DIR/report.json" "$PUBLIC" "$HEAD_HASH"
```

Wer Schlüssel und Abschlusswert erst aus einer fremden Datei liest,
kann einen vollständig ersetzten Bericht nicht erkennen. Die Prüfung
bestätigt die Integrität des Testprotokolls und keine Betreiberidentität.

## ISBP mit zwei signierten Testtransaktionen · 260, 345 und 390

- [x] Eine temporäre Testchain erstellt einen separaten Sender mit 10 stake. Er sendet 1 stake und versucht danach 100 stake zu senden. Beide Nachrichten müssen CheckTx passieren und in dieser Reihenfolge in den Blöcken 2–101 erscheinen. Die Ausführung muss die Codes 0 und 5 liefern.
- [x] Der Lauf auf [bce366d](https://github.com/Xpective/inpinity-pyramid/actions/runs/50792783740) erfasste die Transaktionen bei Höhe 5 und 6. Validator, Follower und wiederhergestellte Node lieferten dieselbe Folge von 100 ISBP-Roots. Höhen und Hashes hängen vom Lauf ab.
- [x] Der Index enthält alle Blockkontexte, die belegten Gruppen sowie TX-IDs und Codes. Zwei getrennte SQLite-Datenbanken müssen in sortierter Reihenfolge dieselben Inhalte liefern. Der Hash gilt den logischen Tabelleninhalten.
- [ ] Unabhängig betriebene Archive, mehrere stimmberechtigte Validatoren und State Sync bleiben offen.

### Reproduzierbarer lokaler Test

Im Repository-Stamm mit Git, Python 3.11+ und passender Go-Toolchain ausführen. Die folgenden Befehle verwenden ausschließlich die temporäre Testchain. Die Option `--study-dir` hält Archiv und beide abgeleiteten Datenbanken außerhalb des temporären Node-Verzeichnisses vor. Der Zielordner muss neu sein.

```bash
set -e
out="$(mktemp -d)"
INPINITY_RELEASE_CHECK=1 python3 -B chain/scripts/node_restore.py \
  --report "$out/report.json" --study-dir "$out/study"
printf '%s\n' "$out"
```

Der [Explorer](EXPLORER_LIVE_V1.md) liest nur den Bericht. Für einen späteren Wiederaufbau den bei der Erfassung separat gesicherten Wert aus `subbatch.archive_sha256` als `ARCHIVE_SHA256` verwenden. Der Hash aus einem gemeinsam mit dem Archiv ausgetauschten Bericht allein bietet keinen Herkunftsnachweis.

```bash
python3 -B chain/scripts/subbatch_archive.py --archive "$out/study/isbp.json" \
  --expect "${ARCHIVE_SHA256:?independently retained SHA-256 required}" \
  --database "$out/rebuilt.sqlite"
```

Nur das verfügbare Archiv enthält die Transaktionsbytes. Der Bericht allein reicht zum Wiederaufbau nicht aus. Das Werkzeug akzeptiert bis zu 64 MiB und 1.000 Blöcke. Es veröffentlicht eine vollständig geschriebene Datenbank per Hardlink im selben Dateisystem und überschreibt keine vorhandene Datei. Ohne Hardlink-Unterstützung schlägt die Veröffentlichung fehl. Der Testordner enthält keine Node-Schlüssel. Das Archiv enthält öffentliche Testtransaktionen.

## Schutz der Exportgrenze nach einem Restore

Der CI-Lauf 50853074449 meldete trotz erfolgreicher Historien- und ISBP-Prüfung
`Export height did not advance`. Die zuletzt signierte Höhe kann beim Stoppen
bereits dem nächsten, noch nicht committed Block entsprechen. Der Test darf
keine Schlüsselzustände zurücksetzen oder dieselbe Höhe im Nachfolgenetz
wiederverwenden. Bei gleicher Export- und Signierhöhe wird deshalb ausschließlich
die temporäre Quellchain mit unverändertem Schlüsselzustand erneut gestartet,
die bisherige Historie geprüft und der Export erneut versucht (maximal vier
Versuche). Eine rückständige Exporthöhe oder geänderte Identität/Historie führt
weiterhin zum Abbruch. Der Bericht hält die Signierhöhe und Versuchszahl fest.
Regressionstest: `test_successor_export_signing_boundary`. Live-CI-Abnahme offen.

### 085–099: signierter Checkpoint im bestehenden Restore-Drill

Betreiberabnahme 476be4f: 14 Creator-Policy-, 6 Migrations-, 10 Explorer-
Tests, Go/Vet/Build/Mod Verify und beide CI bestanden. Node 16044,
Git 0/0; SDK 16023: 100032046 stake Supply, 100000000 bonded, Power 100,
100/100 Commit-Beteiligung, ein Validator. Genesis-Projektion ist kein
Live-State. Native INPI-Migration bleibt separat gesperrt.
Der bestehende signed-TX-Drill bindet nun H=101/H+1 mit verifizierten
CometBFT-Signaturen und repliziertem ISBP-Archiv. Prüft auch eine
absichtlich beschädigte echte Signatur; Bericht wird durch vorhandenen
Recoverylog-Transcript gebunden. CI-Abnahme noch offen. Kein SDK-
Upgrade-Handler oder echtes Upgrade-Replay behauptet.

Nachtrag: der neue Checkpoint prüft auch deterministische
Execution-Result-Commitments aller Archivblöcke; eine manipulierte
Ergebnis-Code-Fixture muss scheitern. Checkpoint-Pin und neu erfasste
Evidenz werden nach Cold Restore erneut verglichen. Kein Upgrade-Handler.

### Betreiberabnahme f39808d / Guardian-Anbindung

Lokaler Checkpoint H=16000, Header 16001, Fenster 15901–16000,
100 leere Blöcke, Power 100/100, Pin
0ebdc204a02dece672b52b0415b571364d4a014af887b025cdecc534cabc0523,
Offline-Verifikation identisch. 10 Recovery-, 10 Sub-Batch-, 2 Go-Checkpoint-
Tests, alle Go-Tests/Vet/Build/Mod Verify bestanden; Node 16167, Git 0/0.
Repository-CI 50878193937 grün, vollständige Go-CI zum Abruf noch laufend.
Guardian-Demo ist optionaler separater CLI-Verbraucher des Checkpoint-
Archivs, nicht Teil des Restore-Pfads oder der Blockproduktion.

Nachtrag: beide CI-Läufe für f39808d (50878193937/50878194078)
vollständig erfolgreich, einschließlich signed-TX-Cold-Restore-Drill.

### Betreiberabnahme a7e4b25

Guardian 4 Tests inkl. 4096 Signermengen, Adapter, alle Go-Tests/Vet/
Build/Mod Verify und beide CI 50879662124/50879662083 bestanden.
Lokaler Checkpoint H16000: 3/3/0 Stimmen, zwei Gruppen, 6 Signaturen,
NO_QUORUM bei 0/0/0; keine Konsensautorität, keine echte Qualifikation.
Node 16628 synchronisiert, Git 0/0, 248/248 Markdown, Matrix 106/125/160.
Externe Witness-Studie 109–116 nutzt denselben Checkpoint, kein Zugriff
auf Node-State oder Wallet, kein Mainnet-Anker.

### Betreiberabnahme 1e228f6 / 117–120

6 Witness-, 10 Recovery-Tests und alle Go/Vet/Build/Mod Verify bestanden.
Checkpoint H16000 als OP_RETURN-Payload vorbereitet, kein Broadcast;
synthetisches Retry-/Reorg-/Batch-Replay bestanden. 248/248 Markdown,
Matrix 106/133/152; Node 16736, Git 0/0. Repository-CI 50887085476 grün,
Go-CI beim Abruf noch laufend. Event-Index importiert das bestehende
geprüfte Checkpoint-Archiv separat von lokalen RPC-Beobachtungen.

Nachtrag: beide CI für 1e228f6 (50887085476/50887085751) erfolgreich.
117–120 erweitert den signed-TX-Checkpoint-Drill um persistenten
Event-Index-Replay mit unabhängigem SQLite-Neuaufbau; neue CI offen.

### Betreiberabnahme e3b8d1c

4 Event-Index-, 10 Recovery-, 11 Explorer- und 1 AI-Bridge-Test sowie
Go/Vet/Build/Mod Verify bestanden. RPC 16725–16824 (428 KiB), Checkpoint
15901–16000 (96 KiB), getrennte Provenienz. RPC-Head
98aae771c9ef62132da514a1c51f696c30021aedfda4db85a98b51a1de81c89e;
Checkpoint-Journal-Head c33f3ecebc4b761e2542828430290dd9c3e59415b06304277b93c2e3fefbcce8.
Node 16843, Git 0/0, 248/248 Markdown; Matrix 106/137/148.
Repository-CI 50888923264 erfolgreich, Go-CI beim Abruf noch aktiv.

Nachtrag: beide CI für e3b8d1c (50888923264/50888923431) erfolgreich,
einschließlich signed event journal restart/rebuild im Cold-Restore-Drill.

### Betreiberabnahme c034056

27 Economy-, 12 Explorer-, 2 AI-Tests, Go/Vet/Build/Mod Verify und beide
CI 50890491799/50890491629 bestanden. Origin-Proofs 0/999999 geprüft;
Rarity >190: 376 bei 195, je einer bei 200 und 220. Journal-Head gepinnt,
Node 16964, Git 0/0, Matrix 106/151/134, 248/248 Markdown.

### Betreiberabnahme 3d1c6e4

3 Governance-, 27 Economy-, 13 Explorer-Tests, Validator/Citizen/Guardian/
Creator-Tests sowie Go/Vet/Build/Mod Verify bestanden. Bounty 100/200,
Lending-Stress 15 Fehlbetrag, Node 17102, Git 0/0, Matrix 106/157/128.
Beide CI 50892569245/50892569374 erfolgreich. 248/248 Markdown.

### Betreiberabnahme 6afb1cc

5 Evolution-, 13 Contribution-, 10 Recovery-, 1 AI-Test, Go/Vet/Build/Mod
Verify und beide CI 50894743411/50894743434 bestanden. Evolution H17000:
276/1000 Blockbeobachtungen, 724 fehlend; Rarity >190 378→403 im Kandidaten,
0 Tierwechsel, keine Aktivierung. Report-Pin
772941db20751b9329b83740609f3cc17492aac153b665c003e95bd6c0e985b5;
Journal-Head e27d996b8472e81b66e9a50f3e91c1ffedf0a0d6e79c512054c85b29c597377e.
Node 17240, Git 0/0, Matrix 106/165/120, 248/248 Markdown.

Betreiberabnahme 87b45f7: 23 registrierte Module, 13 Store-Probes,
223 getrackte Go/Proto-Dateien, saubere Revision bestätigt. Native
Projektionen bleiben blockiert. Node 17390, Git 0/0. Remote Go-CI
50897116650: beide signierten Validator-Drills PASS, Cold-Restore scheiterte
an Default-Genesis/Export-Modulliste; Korrektur mit Regressionstest.

Lokale Abnahme 09b7a35: alle Go-/Python-Prüfungen, 6 Leaves/66 Helper im
Cross-Check, 64 Nachbarslots/21 Helper, historische Proofs, Journalpin,
Node 17628, Git 0/0. Remote Go-CI 50901165234 und Repository-CI
50901165233 SUCCESS.

200–205: upgrade_manifest_lab.py prüft gepinnte Manifestbytes in kanonischer
JSON-Digest-Form, Vorgängerrevision, zukünftige Höhe und lokale Binary-
Prüfsumme, liefert nur einen relativen Cosmovisor-Pfadkandidaten. Kein
Ausführen, keine Governance-Freigabe. storage_oracle_lab.py prüft lokale
Chunk-/Archivbytes und berechnet einen Median frischer Quellen-Behauptungen
mit Quorum; keine Remote-Storage-, Oracle-, RWA- oder Identitätsbeweise.

Gemeinsame Integration-Abnahme: integration_labs.py erzeugt einen neuen
gepinnten JSON-Bericht, prüft den tatsächlichen Genesis-Root und lokale
Pi-Archivbytes, kombiniert synthetische Pool/Route/Upgrade/Oracle-Modelle.
Upgrade prüft optional die echten mitgelieferten Spec-Bytes gegen den
Manifest-Digest, keine semantische Prüfung und keine Ausführung.

Betreiberabnahme 12dcd83: 32 Python- und 10 Tokenfactory-Tests, Go/Vet/Build/
Mod Verify bestanden; Integration-Pin
80e6ec80a7aed5e7b5ada690f541963e1af9d200ce78f5af5df9ec5edefaba5f,
Node 17734, Git 0/0, Matrix 106/208/77. Beide CI 50902991739/50902991853
SUCCESS. 248/248 Markdown ohne Audit-Probleme.

206–225: kombinierter read-only Sicherheitsbericht mit separatem Pin,
Genesis-Artefaktprüfung, historischem Regel-/Supply-Abgleich, signierten
Headern und gepinntem Event-Journal. Claim-Prüfung bleibt isolierter SDK-Test;
Report behauptet keine Live-Claim-Aktivierung oder vollständige Sicherheit.

206–225 Folgecommit: optional re-verifizierter Checkpoint, identischer
Genesis-Fingerprint über Journal und neues Blockfenster; externe Pins
obligatorisch. Keine durchgehende AppHash-Replay-Kette behauptet.

Betreiberabnahme d33c2e9: 15 Python-Security/Rule/Supply-Tests, isolierte
Claim- und Go-Regressionsprüfungen, Vet/Build/Mod Verify bestanden; beide
CI 50904925308/50904925314 SUCCESS. Secret-Scan 1076 Blobs, 0 Treffer,
Fenster 17600–17699: 100035200 + 198 - 0 = 100035398 stake, Signaturpower
100/100, früherer Checkpoint H16000 erneut geprüft. Security-Pin
496d899662ab1d019208813ecef3605f435b0e5e9f921544ff226e896a893b18.
Node 17888, Git 0/0, Matrix 106/220/65. Kein unabhängiger Bank-State-Proof.

Betreiberabnahme 97b66d2: Operations 4, Security 4, Treasury 8, Keypolicy 2,
Go/Vet/Build/Mod Verify bestanden; beide CI 50907484193/50907484449 SUCCESS.
HEAD und Staging 1082 Blobs, keine Treffer/Skips. Infrastructure-Pin
afe7c2f3a6849eee0f03442a7420a078496ab37d25c3e69d55b6e2c62f539170.
Node 18091, Git 0/0, Matrix 106/243/42. Event-Journal H16725–17000 unverändert.
249–265: actual disposable SDK export fragment adapter added to cold restore;
separate fixture tests complement it with mutually incomplete local copies.
PostgreSQL CI service exercises actual database transaction; new CI pending.

Betreiberabnahme a35fe89: 19 Python-Tests bestanden, PostgreSQL lokal
absichtlich übersprungen; Remote PostgreSQL-Fixture und beide CI
50910864975/50910865154 SUCCESS. Go/Vet/Build/Mod Verify bestanden.
Portable Journal 276 Blöcke H16725–17000, Pin
b3dfe9ba7eb5b6da055b86d6b56707d5ed12e890ef51063fd0ccd8a3a07650c0.
Recovery H16000 erneut geprüft, 17 Grenzen fehlen im gelieferten Inventar.
Node 18289, Git 0/0, Matrix 106/254/31, 248 Markdown ohne Audit-Probleme.
266–280: Master-Review auf tatsächlichem isoliertem SDK-Export in CI
ergänzt; aktuelle neue CI ausstehend.

Local 290006d: 37 Python tests and staging scan passed; master capture
failed because it omitted rpc_genesis_sha256 from the journal fingerprint.
Both CI workflows passed but did not exercise local binding. Fixed by
re-observing loopback RPC Genesis, matching local identity and reproducing
existing fingerprint; regression tests include wrong checkpoint. No journal
or Genesis rewrite. Local full acceptance remains pending.

Betreiberabnahme 9b83bd1: Go/Python/SDK Golden Tests 3/3, korrigierter
Master-Fingerprint und Report-Pin
f8994a67676e86612728035b9b3479f18ffaf2a37720b2c175c52d92462a06d6;
Go/Vet/Build/Mod Verify und beide CI bestanden. Node H18724, Git 0/0.
Neu: isolierter Native-Bank-Fixture-Store mit App-DB-Restore und Replay
über eine Kandidaten-Halving-Grenze; neue CI noch nicht abgenommen.

### P6 — economic recovery fixture

The existing isolated monetary fixture now covers all three vault buckets, exact original capacity and ordinal, same-cache rollback, disk reopen, replay rejection and V1-to-V2 monetary migration while preserving the fixture record and balances. The fixture uses fake bank balances in real SDK cache stores; not a real BankKeeper vault or production export/import. Monetary module HasGenesis/import is still open. CA02 typed recovery review is arithmetic only; no credit store or actual settlement. Go CI pending.
