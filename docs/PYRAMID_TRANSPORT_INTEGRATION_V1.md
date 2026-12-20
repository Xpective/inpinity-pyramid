# Ideen 402–406 — Live Pyramid Transport & Integration Decision Gate

20.12.2026 · main · Testchain read-only. Keine Claim-/Ownership-
Implementierung oder neue Konsensregel. Bezug: Gate 6, Ideen
395–398/400–401 und ADR-0003.

### 402. Genesis Transport Boundary Witness

Ein opt-in Go-Integrationstest verwendet den bereits generierten
Pyramid-gRPC-Client direkt gegen 127.0.0.1:9090, nicht gegen REST
oder einen simulierten Keeper. Erwartungswerte stammen aus der
bereits bestehenden vollständigen Go-Genesis-Validierung der
Git-Artefakte, einschließlich des gepinnten Draft-Merkle-Roots.
Keine Abhängigkeit von einem externen Dienst und kein neuer Node.

- Alle sieben GenesisInfo-Felder vor und nach den Abfragen.
- Pi/Phi: erste Ziffer, 1024er-Präfix, mittlerer Ausschnitt,
  letzter 1024er-Ausschnitt, letzte tatsächlich gespeicherte Ziffer.
- Pi/Phi: Limit null/1025, Start außerhalb, Überhang und MaxUint64;
  zusätzlich ungültiger Sequenzname. Erwartete gRPC-Statuscodes.
- 30 s gemeinsames Request-Limit, 64 KiB Antwortlimit, Loopback
  ohne Proxy. Keine Transaktion, kein Schreibpfad, kein Schlüssel.

Es handelt sich um lokale Transport-/Inhaltskonsistenz, nicht um
einen authentifizierten Light Client, State-Proof oder Beweis eines
unabhängigen Validators. Chain-ID und Synchronisation separat
über vorhandenen RPC-Status prüfen; gRPC-Identitätsvergleich allein
beweist nicht, dass beide Ports demselben Prozess gehören.
Die Standard-CI kompiliert den Test, führt den Live-Pfad jedoch
bewusst nicht ohne den lokalen Millionen-Node aus. Lokale Abnahme am 20.12.2026 laut Betreiberprotokoll bestanden.

```bash
bash chain/scripts/status_testchain.sh
cd chain
INPINITY_LIVE_GRPC=1 GOMAXPROCS=2 go test ./app -run '^TestLivePyramidGRPCProduction$' -count=1 -v
```

## Entscheidungsvorlage DEC-002 — A als reine Referenz

Die folgende Tabelle beantwortet die zwölf ADR-Pflichtfragen als
konkreten **Vorschlag**, nicht als angenommene Konsensnorm. Bis zur
ausdrücklichen Auswahl, unabhängigen Prüfung und entsprechenden
Transition-/Replay-Abnahme bleiben DEC-002 und Claim-Code gesperrt.

| Frage | Vorgeschlagene Regel |
|---|---|
| 1 Initialhöhe | H0 = gültige initial_height der kanonischen Genesis; erster tatsächlich committed Block bei H0 |
| 2 Genesis | Genesis-Daten sind kein committed Block; kein Slot für Block 0; H0 referenziert Index 1 |
| 3 Leere Blöcke | Gleiche reine Referenz wie jeder andere committed Block; kein Verbrauch oder Cursor |
| 4 Tx-Ordnung | Blockreferenz unabhängig von Tx; spätere Claims separat in committed Tx-/Msg-Reihenfolge |
| 5 Fehler | Keine Auswirkung auf Referenz; fehlgeschlagene Claims ohne partiellen Claim-State; SDK-Ante-/Fee-Semantik getrennt testen |
| 6 Mehrere Msg | Alle teilen Blockreferenz; kein automatischer Slot je Msg; Claim-Konflikt atomar in committed Reihenfolge |
| 7 Restart | Keine lokale oder persistente Referenzzählung; H und H0 reichen |
| 8 Proposals | Nur kanonisch committed H referenziert; kein CheckTx/Mempool/Proposal-Claim |
| 9 Upgrade | Versionierte höhengebundene Regel, alte Historie unverändert interpretieren; keine rückwirkende Neuzuordnung |
| 10 Grenzen | H>=H0 und H-H0 < 1 Mio.; vor Addition prüfen; danach keine Genesis-Referenz, Chain läuft fort |
| 11 Genesis | Root, Pi/Phi und Leaf-Encoding unverändert |
| 12 Replay | Gleiche H/H0/Version ergibt gleiche Referenz; keine Mutation; echte Claim-Replay-Prüfung gesondert im SDK |

Formel innerhalb der Kapazität: s = H - H0 + 1.
Beispiel H0=1: H=1 -> (1,1); H=4 -> (2,3);
H=1.000.000 -> (1000,1999); H=1.000.001 -> keine
Genesis-Referenz. H0=100: H=99 -> keine Referenz, H=100 -> (1,1),
H=1.000.099 -> (1000,1999), H=1.000.100 -> keine.
Auch bei H0 nahe uint64-Maximum kein Überlauf und keine neue
Genesis. Vektoren für A bereits in Idee 397 als Offline-Studie;
unabhängiger Transition-/Mehrknoten-Nachweis noch offen.

Blockreferenz ist kein Besitz, kein Claim und kein Mint. Jeder
zulässige freie Genesis-Slot bleibt nach späterem Claim-Vertrag
unabhängig von Blockhöhe beanspruchbar (Vorschlag); mehrere Slots
pro Creator, ein aktives/reserviertes Projekt pro Wallet.
Erweiterungscommitments nach Reihe 1000 separat. Achsen zunächst
nur Geometrie; konkrete Claim-/Auktionsregel DEC-013 offen.

## Folgender Integrationspfad

1. Projektinhaber bestätigt A mit der hier beschriebenen reinen
   Referenz und H0; unabhängige technische Review und Vektoren.
2. Citizen-Lock-Owner, 1000-INPI-/365-Tage-Regel, Denomination,
   Claim-Fee, Achsen-/NFT-/Vesting-Entscheidungen konkret freigeben.
3. Isolierter SDK-Vertikalschnitt mit persistenten Claims,
   atomarem Fee-/Bank-/Registry-State und Reconciliation.
4. Ein-Projekt-Index und 30-Tage-Frist aus Idee 401 mit
   Tokenfactory 400 atomar verbinden; kein Guardian-Gate.
5. Export/Restore, Replay, AppHash, unabhängige Sicherheitsprüfung,
   erst dann explizite App-/Upgrade-Freigabe.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 402 | Live-Transporttest lokal bestanden | chain/app/pyramid_live_grpc_test.go; opt-in | DEC-002-Auswahl und Review, keine Claim-Aktivierung |

Vorheriger Stand 1e06275 lokal: 77/77 Skripttests, 7/7 Creator-
und 8/8 Tokenfactory-Go-Tests, gesamte Go-Suite, Vet, Build,
mod verify bestanden; 237/237 Markdown, 401 Chain-IDs,
70 GOV-IDs, Node 10558 synchronisiert, Git 0/0.


### 403. Historische Blockreferenzen für Modell A prüfen

Am Stand `743a504` meldete der Betreiber für Idee 402 sieben
übereinstimmende GenesisInfo-Felder vor und nach zehn gültigen und
elf abgewiesenen Anfragen. Die lokale Testchain blieb mit PID 10126
von Höhe 11919 bis 11941 synchronisiert. Die 77 Skripttests, Go-Tests,
Vet, Build und Modulprüfung bestanden. Der Explorer-Port war separat
durch PID 6191 belegt. Diese Beobachtung gilt nur für diesen Lauf.

`chain/scripts/block_slot_replay.py` verbindet die Nachweise aus
392 und 394 mit der Studie 397. Pro Block wird die Reihe per binärer
Suche über die 1000 Reihenenden bestimmt. Der Vergleich mit der
Ganzzahlwurzel aus Studie 397 umfasst Status, Anzahl, Index, Reihe,
Position, Spiegelposition und Achse. H0 stammt aus dem geprüften
Genesis-Nachweis einschließlich dessen Normalisierung. Der erste
Genesis-Block selbst ist in den historischen Bündeln ausgeschlossen.
Nach einer Million Referenzen bleiben die folgenden Slots leer (null).

Vom Repository-Stamm aus liest der erste Befehl 100 historische
Blöcke über den lokalen RPC-Port 26657. Der zweite verarbeitet ein
vorhandenes Blockbündel oder einen Neustartbericht vollständig offline.

```bash
python3 -B chain/scripts/block_slot_replay.py --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json"
python3 -B chain/scripts/block_slot_replay.py --input "$REPORT" --full
```

Der Neustartbericht muss die bisherigen Identitäts- und Historienprüfungen
bestehen. Alle 100 überlappenden Projektionen müssen gleich bleiben.
Der Bericht umfasst danach 102 Blöcke. Bei einem einfachen Bündel ist
`restart_overlap` null (0). Für wiederholte Vergleiche dasselbe Bündel
verwenden, weil das Live-Fenster mit der Blockhöhe wandert.
`source_sha256` bindet das kanonisch serialisierte Eingabedokument,
`rows_sha256` die vollständige Projektion samt Blockhashes.

Die Prüfung erkennt interne Widersprüche. Sie authentifiziert weder
Signaturen noch die Herkunft der Eingabe. Sie führt keine Transaktionen
erneut aus und berechnet keinen AppHash. DEC-002 und der unabhängige
Mehrknotentest bleiben offen. Keine Aktivierung im Node.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 403 | 100 historische Referenzen lokal bestanden | chain/scripts/test_block_slot_replay.py | Unabhängige Prüfung offen |

Am 20.12.2026 bestätigte der Betreiber für `9c34817` die Höhen
12.201–12.300 bei H0 = 1. Alle 100 Referenzen liegen in Reihe 111,
von Position 101 bis 200. Der Node blieb von Höhe 12.301 bis 12.324
synchronisiert. 83 Skripttests, Go-Tests, Vet, Build und Modulprüfung
bestanden. Das Live-Fenster enthielt keinen Neustart.

### 404. Isolierte Go-Referenz für Modell A

`chain/x/pyramid/reference/model.go` berechnet die Zahl vollständiger
Reihen bitweise aus H−H0. Nullhöhen sind Fehler. Vor H0 und nach Ende
der Kapazität liefern eigene Statuswerte einen leeren Slot. Nur bei
`reference` ist der Slot gültig. Die Funktion prüft vor jeder Addition
die Kapazität. Die Grenztests umfassen beide beobachteten Fensterenden
und H0 nahe dem uint64-Maximum. Keine App-Registrierung oder Freigabe
von DEC-002.

### 405. Gemeinsamer Prüfwert für alle Genesis-Positionen

Die Studie 397 berechnet mit Python alle Positionen für H0 = 1.
Go verwendet H0 = 100 und prüft zusätzlich den nullbasierten
`geometry.GlobalIndex` sowie Spiegelung und Achse. Beide Tests lesen
`chain/x/pyramid/reference/testdata/model_a.sha256`. Je Slot fließen
Index, Reihe, Position und Spiegelposition als vier vorzeichenlose
64-Bit-Ganzzahlen in Big-Endian-Reihenfolge und ein Achsenbyte
(0 oder 1) in SHA-256 ein. Insgesamt sind es 33 Millionen Bytes in
aufsteigender Indexfolge. Der Prüfwert gehört ausschließlich zum
Testvektor. Genesis-Root und AppHash bleiben unverändert.

### 406. Beobachtung 403 wiederholen

`--check-403` wählt bei Live-Abfragen die feste Startposition 12.201.
Bei `--input` prüft es das übergebene Bündel. Beide Wege verlangen
H0 = 1 und genau das beobachtete Fenster. Die erste Prüfung vergleicht
die Projektion einschließlich Blockhashes. Die zweite vergleicht den
gesamten Nachweis einschließlich lokaler Genesis-Dateiprüfsumme.
Schon eine andere Formatierung der Genesis-Datei kann den zweiten
Vergleich scheitern lassen. Fehlende historische Daten führen zum
Abbruch. Ohne Option bleibt das bisherige gleitende Fenster erhalten.

| Beobachtung auf `9c34817` | SHA-256 |
|---|---|
| Projektion | `53cffdd3f7cc6a755f124129b41027a4bba29c91c0d014bde3577a4245d59d47` |
| Quelle | `2074886149c3f106030325dc2a94ff64216ced6f58b1f2a4bd93eec5e4d0f63c` |

Prüfweg ab Repository-Stamm

```bash
python3 -B -m unittest discover -s chain/scripts -p test_block_slot_replay.py -v
(cd chain && GOMAXPROCS=2 go test ./x/pyramid/reference -count=1 -v)
python3 -B chain/scripts/block_slot_replay.py --check-403 --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json"
```

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 404 | [x] Go-Modell implementiert | chain/x/pyramid/reference/model_test.go | Go-Tests bestanden, DEC-002 offen |
| 405 | [x] Gemeinsamer Vektor erstellt, Python bestanden | TestModelAMillion und test_million_digest | Go-Vergleich bestanden |
| 406 | [x] Fester Vergleich implementiert, synthetisch geprüft | chain/scripts/block_slot_replay.py | Wiederholung auf Original-Node bestanden |

Auf [3d1e81a](https://github.com/Xpective/inpinity-pyramid/actions/runs/50631287484/job/156230439437) bestanden die Go-Tests einschließlich des Millionenvergleichs, Modulprüfung, Vet und Build. Die lokale Python-Skriptsuite bestand mit 86 Tests. Der Betreiber bestätigte auf `84298cd` für 406 beide Prüfsummen der Höhen 12.201–12.300. Das zusätzliche Fenster 12.292–12.391 überquerte die Grenze zwischen Reihe 111 und 112. Der synchronisierte Node erreichte Höhe 12.412.
