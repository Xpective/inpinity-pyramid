# Produktions-Genesis — isolierter Import- und Startnachweis

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain) — Die lokale REST-Stichprobe am Millionenprofil bestand. App-Export und erneuter Import sind getestet. Der eigenständige CLI-Export mit Wiederanlauf in einer isolierten Umgebung bleibt offen.

- **Status:** Produktions-Genesis wird durch einen automatisierten App-Level-Export-/Import-Round-Trip mit 1.000.000 Slots geprüft (`chain/app/pyramid_production_genesis_test.go`). Noch offen sind der Node-/CLI-Level-Export-/Import-Round-Trip, SDK-State-Sync und unabhängige AppHash-Reproduzierbarkeit. Für 100 Blöcke, Neustart und isolierte Kaltsicherung siehe [Idee 268](APP_RECOVERY_V1.md).
- **Priorität:** V1-KERN, vor Recovery, Tokenomics, Claims oder Creator-Funktionen.
- **Grundsatz:** PYRAMID-FIRST. Bestehende Test-Homes und Validator-Schlüssel bleiben unangetastet.

## 1. Zweck und Abnahmekriterien

Dieses Dokument beschreibt den kontrollierten Übergang von den geprüften Pi-/Phi-Artefakten zu einer lokalen Cosmos-SDK-Chain mit vollständiger Genesis-Pyramide.

Der Test ist erst bestanden, wenn alle folgenden Punkte nachweislich erfüllt sind:

1. Ein neues, separates Node-Home wird verwendet.
2. Die Chain-Genesis enthält die vollständigen 1.000.000 Pyramid-Slots.
3. Die SDK-Genesis-Validierung akzeptiert die Datei.
4. Der Node initialisiert x/pyramid ohne Panic oder Validierungsfehler.
5. Der gespeicherte Genesis-Root entspricht dem unabhängig berechneten Root.
6. Der Node produziert und committet Blöcke.
7. ExportGenesis rekonstruiert eine gültige Produktions-Genesis.
8. Ein kontrollierter Neustart erhält Root, Slot-Anzahl und Datenintegrität.

Ein erfolgreicher CLI-Genesis-Validator allein beweist weder einen erfolgreichen InitGenesis-Aufruf noch Blockproduktion oder Restore.

## 2. Nachgewiesene Ausgangslage am 17.12.2026

Auf dem Entwicklungs-Mac wurden folgende Ausgaben beobachtet:

- Go: go1.27.4 darwin/amd64; GOTOOLCHAIN=auto.
- go test ./... -count=1 im Verzeichnis chain: alle Pakete mit Tests erfolgreich; die übrigen Pakete meldeten [no test files].
- git status: main war synchron zu origin/main und ohne lokale Änderungen.
- git diff --check: keine Beanstandungen.
- scripts/verify_genesis.py: 15/15 Integritätsprüfungen bestanden.
- scripts/genesis_merkle.py: 1.000.000 Slots, 1.000 vollständige Reihen, Baumkapazität 1.048.576, Tiefe 20 und 48.576 Padding-Blätter.
- Berechneter Draft-Root: ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356.

Der Merkle-Root ist ein reproduzierter Draft-Referenzwert, kein eingefrorener Produktions-Konsensparameter.

## 3. Genesis-Artefakte

Die versionierten Dateien befinden sich im Repository unter:

- artifacts/genesis/manifest.json
- artifacts/genesis/pi_dec.bin.gz
- artifacts/genesis/phi_dec.bin.gz
- artifacts/genesis/pi_int.txt
- artifacts/genesis/phi_int.txt

Manifestwerte:

| Feld | Wert |
|---|---:|
| Schema-Version | 1 |
| Fraktionale Ziffern je Konstante | 1.000.000 |
| Vollständige Genesis-Reihen | 1.000 |
| Genesis-Slots | 1.000.000 |
| Pi-Ganzzahlteil | 3 |
| Phi-Ganzzahlteil | 1 |
| Pi gzip-Größe | 470.460 Bytes |
| Phi gzip-Größe | 470.457 Bytes |

Die SHA-256-Werte und die ersten Ziffern stehen im versionierten Manifest. Sie werden nicht manuell in einer zweiten Quelle gepflegt.

## 4. Modul-Transportformat

x/pyramid verwendet eine GenesisState-Nachricht mit Schema-Version, Pi-/Phi-Ganzzahlteilen, Reihen- und Slot-Anzahl, gzip-Payloads, unkomprimierten Längen, SHA-256-Prüfsummen und Genesis-Merkle-Root.

Die Byte-Felder werden im Cosmos-SDK-JSON-Transport als Base64 dargestellt. Feldnamen und JSON-Kodierung müssen aus dem tatsächlich erzeugten App-Genesis-Dokument beziehungsweise dem App-Codec übernommen werden; sie dürfen nicht geraten oder durch eine handgeschriebene Beispielstruktur ersetzt werden.

DefaultGenesis() enthält absichtlich nur zwei Reihen und vier Slots. Sie ist für Tests und Simulationen gedacht und muss für den Produktions-Test gezielt durch den vollständigen pyramid-Modulzustand ersetzt werden.

Der Go-Validator akzeptiert derzeit für die beiden Ziffernfolgen entweder N−1 oder N Bytes. Bei N Bytes prüft er den Hash und den Root über die vollständige Eingabe und entfernt anschließend die letzte ungenutzte Ziffer für den kanonischen Keeper-State. Diese Kompatibilitätsregel bleibt ein Prüfpunkt vor dem Merkle-/Genesis-Freeze.

## 5. Isolierung und Namensgebung

Vorgesehenes separates Node-Home für diesen Test:

`$HOME/inpinity-genesis-validation-1`

Das vorhandene Test-Home `$HOME/inpinity-localnet` darf weder überschrieben noch zurückgesetzt werden.

Die Chain-ID `inpinity-pyramid-1` wurde für den lokalen Produktions-Genesis-Kandidaten verwendet. Die bereits verwendete kleine Testchain-ID `inpinity-local-1` bleibt davon getrennt.

Die aktuelle lokale SDK-Konfiguration verwendet weiterhin `stake`. `uinpi` mit 18 Dezimalstellen ist ein Designziel, aber noch keine implementierte und freigegebene Bank-/Staking-/Fee-Konfiguration. Der Produktions-Genesis-Test darf diesen Status nicht verschleiern.

## 6. Sicherer Ausführungsablauf und noch ausstehende Prüfungen

Die Ausführung erfolgt in getrennten, einzeln überprüften Schritten:

### Schritt A — Vorprüfung

- Git-Branch und Arbeitsbaum prüfen.
- Vorhandensein und Hashes der fünf Genesis-Artefakte prüfen.
- Bestehendes Node-Home nur lesend identifizieren.
- Sicherstellen, dass das neue Node-Home noch nicht existiert oder leer ist; niemals automatisch löschen.

### Schritt B — Standard-Genesis erzeugen

- chaind init mit explizitem neuem --home ausführen.
- Moniker und Chain-ID ausdrücklich setzen.
- Keine alten Validator-Keys oder Wallet-Seeds übernehmen.
- Die erzeugte genesis.json sichern und ihre App-State-Struktur untersuchen.

### Schritt C — Pyramid-Modulzustand einsetzen

- Produktionsdaten aus den versionierten gzip-Artefakten lesen.
- Manifestwerte und SHA-256 erneut prüfen.
- Den Draft-Merkle-Root unabhängig berechnen.
- Nur den pyramid-Eintrag im app_state ersetzen.
- Vor dem Schreiben eine Sicherungskopie der neu erzeugten Genesis anlegen.
- JSON atomar in eine neue Zieldatei schreiben; keine bestehende Datei blind überschreiben.

### Schritt D — Genesis validieren

- chaind genesis validate auf die konkrete Datei und das neue Node-Home anwenden.
- Fehlerausgabe vollständig sichern.
- Bei jeder Abweichung abbrechen; keine Validierung umgehen.

### Schritt E — InitChain und Blockproduktion

- Erst nach bestandener Genesis-Validierung den lokalen Node starten.
- Genesis-Root und Slot-Anzahl über einen unabhängigen Export/State-Nachweis kontrollieren.
- Blockhöhe und Commit-Nachweis aus CometBFT-RPC/Logs dokumentieren.
- Mindestens 100 aufeinanderfolgende Blöcke, Neustart und Restore separat testen.

### Schritt F — Export/Import-Round-Trip

**Bereits automatisiert auf App-/Modul-Ebene:** `chain/app/pyramid_production_genesis_test.go` lädt die versionierten Produktionsartefakte, initialisiert eine App mit 1.000.000 Slots, exportiert den Pyramid-Modulzustand, importiert ihn in eine zweite frische App und vergleicht Pi-/Phi-Daten, Reihen, Slot-Anzahl und Genesis-Root.

**Noch offen auf Node-/CLI-Ebene:**
- `chaind export` aus dem gestarteten Produktions-Node erzeugen.
- Pi-/Phi-Hashes, Längen, Reihen, Slot-Anzahl und Root mit dem App-Level-Test vergleichen.
- Den exportierten vollständigen App-Genesis-Zustand in einem zweiten, separaten frischen Home erneut initialisieren.
- Root und AppHash-Reproduzierbarkeit unabhängig vergleichen.
- Den Node-Level-Round-Trip zusammen mit dem 100-Block-/Neustart-/Restore-Gate protokollieren.

## 7. Abbruchbedingungen

Sofort abbrechen, wenn:

- das neue Home unerwartet bereits Daten enthält;
- das bestehende Test-Home betroffen wäre;
- Chain-ID, Modulname oder JSON-Feldnamen nicht eindeutig sind;
- Manifest, SHA-256, Dekompressionslänge oder Merkle-Root abweichen;
- die CLI-Validierung fehlschlägt;
- ein Start eine unerwartete Änderung an vorhandenen Dateien erfordert;
- Validator-Schlüssel oder Secrets aus einem früheren Projekt verwendet werden müssten.

Keine Reset- oder Overwrite-Flags verwenden, um Fehler zu umgehen.

## 8. Nicht Teil dieses Tests

Dieser Produktions-Genesis-Test implementiert oder aktiviert keine Tokenomics, INPI-Emission, Creator-Claims, Anti-Scam-Sanktionen, Guardian-Autorisierung, Recovery-Checkpoints, externe Bitcoin-/Ethereum-Anker, IBC, EVM, Proof-of-Contribution oder Evolution.

Diese Funktionen bleiben gemäß [V1_IMPLEMENTATION_PLAN.md](V1_IMPLEMENTATION_PLAN.md) nachgelagerte Phasen.

## 9. Nachgewiesener lokaler Produktions-Genesis-Start

Laut dokumentiertem lokalen Terminal-/RPC-Stand wurde ein separater Ein-Validator-Kandidat verwendet:

- Node-Home: `$HOME/inpinity-genesis-validation-1` (nicht mit dem kleinen Test-Home zusammenlegen oder überschreiben).
- Chain-ID: `inpinity-pyramid-1`.
- Genesis: 1.000 vollständige Reihen und 1.000.000 Slots.
- Genesis-Validierung erfolgreich; Gentx erzeugt und gesammelt.
- CometBFT-Logs bestätigten Initialisierung und committed Blöcke.
- Frühe RPC-Prüfung: Höhe 61 und `catching_up=false`; lokale Validator-Abfrage: Voting Power 100.

Dies ist ausschließlich ein lokaler Ein-Validator-Nachweis. Es ist kein öffentliches Testnet/Mainnet und beweist weder Export-/Import-Round-Trip noch 100 aufeinanderfolgende Blöcke, Restore oder unabhängige Multi-Node-AppHash-Reproduzierbarkeit. Das separate `$HOME/inpinity-localnet` mit Chain-ID `inpinity-local-1` bleibt die kleine 4-Slot-Testchain.

## 10. Verwandte Spezifikationen

- [Pyramiden- und Genesis-Spezifikation](02_SPEC_PYRAMID.md)
- [v1.0 Implementierungsplan](V1_IMPLEMENTATION_PLAN.md)
- [Projektstatus](PROJECT_STATUS_2026-12-17.md)
- [Architektur](ARCHITECTURE.md)
- [Ideen- und Anforderungskatalog](IDEENKATALOG.md)
- [Recovery Protocol — Draft](RECOVERY_PROTOCOL.md)
