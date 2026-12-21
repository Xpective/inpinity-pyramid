# INPinity Pyramid Chain — neue Ideen 351–353

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

- **Status:** Vorschläge mit isolierten Betriebs- und Messnachweisen
- **Geltung:** Ergänzt `docs/IDEENKATALOG.md` und die Erweiterung 295–350. Keine Idee ist damit beschlossen oder Teil des v1.0-Konsens.
- **Leitplanke:** Erst nach Spezifikation, Threat Model, Testvektoren und expliziter Freigabe umsetzen.

## 23. Genesis-Provenienz, effiziente Proofs und Validator-Sicherheit

### 351. Reproducible Genesis Provenance Envelope
Ein maschinenlesbares Provenienzpaket bindet Genesis-Manifest, Schema-Version, Quell-Commit, Generator-Version, Toolchain-Versionen, Artefaktgrößen, SHA-256-Werte und Genesis-Merkle-Root zusammen. Unabhängige Betreiber können damit nachvollziehen, mit welchen Quellen und Werkzeugen ein Genesis-Bundle erzeugt wurde. Optional signieren mehrere unabhängige Maintainer das Paket.

**Nutzen:** Verringert das Risiko, dass zwei Betreiber scheinbar dieselbe Genesis verwenden, tatsächlich aber unterschiedliche Eingabedaten oder Generatorstände einsetzen.

**Grenze:** Signaturen und Build-Provenienz sind zusätzliche Prüfnachweise, keine Ersatzautorität für die Genesis-Validierung und keine Änderung des Konsens-Roots.

### 352. Batch-Merkle-Proofs für Pyramidenbereiche
Für zusammenhängende Bereiche — etwa eine komplette Reihe, einen Abschnitt oder mehrere benachbarte Slots — wird ein kompakter Multiproof erzeugt, der gemeinsame Hash-Zweige nur einmal überträgt. Der Client prüft alle enthaltenen Slots gegen denselben Genesis-Root.

**Nutzen:** Weniger Datenverkehr und weniger wiederholte Hash-Arbeit bei Explorer-Ansichten, Audits und großen Slot-Abfragen.

**Grenze:** Erst nach Freeze der Merkle-Kodierung und mit veröffentlichten Python-/Go-Testvektoren spezifizieren. Proof-Format und Version müssen eindeutig sein; der Multiproof ändert weder Slot-Identität noch Genesis-Root.

### 353. Validator Genesis Compatibility Preflight
Ein lokales CLI-Prüfwerkzeug kontrolliert vor dem Validatorstart Chain-ID, Genesis-Schema, Reihen-/Slot-Anzahl, Manifest- und Ziffern-Hashes, Merkle-Root, App-/Modulversionen sowie die relevanten Denominationen. Es erzeugt einen maschinenlesbaren Prüfbericht und einen Fingerprint, den Betreiber vor dem Beitritt vergleichen können.

**Nutzen:** Erkennt Fehlkonfigurationen, falsche Genesis-Dateien und inkompatible Softwarestände frühzeitig, bevor ein Validator am Netzwerkbetrieb teilnimmt.

**Grenze:** Der Preflight ist ein zusätzliches Betriebswerkzeug. Er darf keine externe Abhängigkeit im Konsenspfad erzeugen und ersetzt nicht die lokale Genesis-Validierung durch die Chain selbst.

## Priorität

- **351:** nach Stabilisierung des Produktions-Genesis-Builds; zunächst off-chain.
- **352:** nach formellem Freeze der Merkle-Kodierung; zunächst Referenzbibliothek und Explorer.
- **353:** sinnvoll vor einem öffentlichen Testnet; off-chain CLI und Betreiber-Runbook.

Alle drei Ideen sind Vorschläge. Keine davon erweitert automatisch den v1.0-Konsensumfang.

## Betreiberlauf für die ursprüngliche Archiv-Genesis

Der lokale Test verwendet Git, Python ab 3.11 und das zum Checkout passende
Go. Im Repository-Stamm mit der ursprünglichen Test-Genesis ausführen.
Die beiden temporären Verzeichnisse für Build und SDK-Validierung bleiben
vom Validator-Home getrennt. Das Prüfprogramm liest nur die angegebene
Genesis-Datei aus dem Home. Es startet keinen Node.

```bash
(
  set -eu
  work="$(mktemp -d)"
  trap 'rm -rf "$work"' EXIT
  (cd chain && GOMAXPROCS=2 go build -mod=readonly -o "$work/chaind" ./cmd/chaind)
  python3 -B chain/scripts/release_check.py \
    --binary "$work/chaind" --chain-id inpinity-pyramid-1 --denom stake \
    --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json"
)
```

- [x] **351** Der Bericht enthält das vorhandene Identitätszertifikat, die
  Hash-Historie, den Checkout-Commit und Dateihashes der Generatoren,
  Go-Abhängigkeiten und Eingaben. Für die Ziffern werden komprimierte und
  entpackte Größen und Hashes erfasst. Der verwendete Python-Interpreter
  steht außerhalb des Fingerprints. Die historische Erzeugungsumgebung
  lässt sich aus einem späteren Checkout nicht rekonstruieren.
- [x] **353, 371 und 381** Die Bridge zum SDK besteht aus
  `chaind release-profile` und `chaind genesis validate` in einem
  temporären Home. Die Versionskarte kommt aus einer frischen App im
  Arbeitsspeicher. Geprüft werden das Pyramid-Modul gegen die Git-Referenz,
  die Präsenz zentraler SDK-Module, Chain-ID, Schema, Geometrie, Ziffern,
  Root und das gemeinsame Denom für Staking, Mint und Governance-Einlagen.
  Die vollständige Versionskarte ist Bestandteil des Fingerprints.
- [x] **378** Manifest und beide gzip-Dateien müssen exakt dem Git-Stand
  entsprechen. Die ursprüngliche Genesis enthält je eine Million
  Dezimalziffern. Ein späterer Keeper-Export mit 999.999 Dezimalziffern
  oder eine andere gzip-Kodierung gehört zum separaten Restore-Verfahren.

### Auswertung und Vertrauensgrenzen

`OBSERVED` bedeutet erfolgreich geprüfte lokale Eingaben. Für den Vergleich
mit einer unabhängig bezogenen Vorgabe denselben Aufruf um
`--expect <fingerprint>` ergänzen. Nur ein exakter Treffer ergibt `MATCH`.
Bei `FAIL` oder einem Prozessfehler die Konfiguration vor dem Start prüfen.
Die CI wiederholt die Messung mit derselben temporären Chain. Das belegt
Reproduzierbarkeit innerhalb dieses Laufs.

Der Fingerprint bindet die vollständige Genesis-Datei, den Checkout und
das konkrete Binary einschließlich seiner Build-Informationen. Andere
Architekturen oder Builds können abweichen. Für den plattformübergreifenden
Vergleich der Pyramid-Identität dient separat `release.identity.fingerprint`.
Nur ein bereits vertrauenswürdiges lokales Binary angeben. Die Prüfung
führt es vor dem Fingerprint-Abgleich aus. Weder der Checkout noch die
Selbstauskunft des Binary belegen eine signierte Build-Herkunft.
Produktive Freigabeliste, Maintainer-Signaturen und Abgleich mit der
aktiven Upgrade-Datenbank sind offen.

### 352 · Messung gemeinsamer Zweige

- [x] `python3 -B chain/scripts/proof_cost.py` prüft die vorhandenen
  Einzelpfade der Slots 999.937 bis 1.000.000. Auf jeder Ebene zählt es
  Geschwister außerhalb des ausgewählten Teilbaums. Die 64 ausgerichteten
  Slots benötigen rechnerisch 14 externe Hashes gegenüber 1.280 Hashes
  in separaten Pfaden. Die Differenz von 40.512 Bytes betrifft ausschließlich
  Hashdaten. Sie ist keine gemessene Netzwerkersparnis.
- [ ] Gemeinsames Proof-Format, unabhängige Prüfung und produktive Abfrage
  bleiben bis zur Freigabe der Merkle-Kodierung offen.

Der [CI-Lauf zu c4ce3bd](https://github.com/Xpective/inpinity-pyramid/actions/runs/50745735931)
bestätigte die Messung, die doppelte Offline-Prüfung vor dem Start und den
anschließenden Restore. Der Fingerprint dieser zufällig erzeugten Testchain
ist kein Vergleichswert für andere Netzwerke.
