# Technisches Audit — Ideenkatalog 1–33

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen) — Der Nachweis zu 8–13 und 30–31 umfasst jetzt auch die REST-Stichprobe am lokalen Millionenprofil. Bei 24 bleibt die Bewertung der Achse mit Leitlinie 387 abzugleichen.

- **Repository:** `Xpective/inpinity-pyramid`
- **Branch:** `main`
- **Audit-Basis:** Commit `987ab13` als dokumentierter Ausgangspunkt; Code und Tests direkt im Repository geprüft.
- **Bereich:** Geometrie, Pi/Phi-Ziffern, Spiegelrelation, Rarität, Slot-Zuweisung und Genesis-Datenhaltung.
- **Audit-Typ:** Read-only Code-/Dokumentenreview. In diesem Audit-Schritt wurden keine Tests neu ausgeführt und keine Quellcodedateien geändert.
- **Wichtig:** Das Merkle-Encoding bleibt DRAFT / NOT FROZEN. Die Bewertung ist keine Produktionsfreigabe.

## 1. Ergebnisübersicht

| Ideen | Ergebnis | Begründung |
|---|---|---|
| 1 | Abstrakt spezifiziert | Die unendliche Pyramide ist ein mathematisches Modell. Die Go-Implementierung verwendet endliche `uint64`-Koordinaten und Indizes. |
| 2–5 | Geometrie-Code vorhanden | `geometry.PositionCount`, `Validate` und `GlobalIndex` bilden Reihenbreite, Positionsgrenzen und row-major Index ab. |
| 6 | Spezifiziert und in Analyse verwendet | Die Mittelachse ist `position == row`; ein eigener Geometrie-Helfer/Test fehlt. |
| 7 | Abstrakt spezifiziert | Keine unendliche Datenhaltung oder unbeschränkte On-chain-Geometrie. Das ist von der endlichen v1.0-Genesis zu trennen. |
| 8 | Teilweise / Release-Gate-Lücke | Produktionsmanifest und App-Test erwarten 1.000 Reihen und 1.000.000 Slots. Der generische Genesis-Validator und der Offline-Preflight erzwingen dieses Produktionsprofil nicht. |
| 9–10 | Implementiert | Genesis verlangt exakt Pi-Ganzzahlteil `3` und Phi-Ganzzahlteil `1`. |
| 11 | Implementiert, aber doppelt abgebildet | `geometry.DecimalIndex` und `merkle.GenesisRoot` implementieren äquivalente row-major Indizes unabhängig voneinander. Ein Cross-Package-Round-Trip-Test fehlt. |
| 12 | Implementiert mit zwei Byte-Repräsentationen | Artefakte und Keeper speichern ASCII-Ziffernbytes `'0'..'9'`; das Leaf-Preimage verwendet numerische Ziffernwerte `0..9`. |
| 13 | Implementiert als Draft | Python und Go berechnen denselben Produktionsroot. Das beweist Cross-Implementation-Konsistenz, friert das Merkle-Protokoll aber nicht ein. |
| 14 | Nur spezifiziert | Die Achse ist geometrisch ableitbar; eine Explorer-/UI-Navigationsansicht liegt nicht im geprüften Chain-Quellbaum. |
| 15–16 | Off-chain Analyse vorhanden; Architekturgrenze eingehalten | Spiegelpaare werden berechnet. Der Keeper speichert keinen zweiten Spiegelzustand und keinen zweiten Merkle-Baum. |
| 17–19 | Off-chain Analyse vorhanden | `analysis.AnalyzeRow` berechnet Spiegelgleichheit und Pi/Phi-Gleichheit aus den Ziffern; Tests decken Grundfälle und ungültige Eingaben ab. |
| 20–25 | Off-chain Rarity Draft | Version `v0.1`, Tests für Muster, Features und Schwellen vorhanden. DEC-003 bleibt OPEN; keine Konsens-/Ökonomie-Freigabe. Idee 24 kollidiert mit Leitlinie 387. |
| 26 | Alternative, offen | Kleinste freie Reihe ist keine entschiedene Blockreferenz- oder Claim-Regel. |
| 27–29 | Für v1.0 nicht angenommen | Hash-Modulo, Linear Probing und zufällige Achsen-Anker sind nicht implementiert und bleiben gesperrt. |
| 30–31 | Implementiert | Gzip-Transport, begrenzte Dekompression, SHA-256-Prüfung und kanonische unkomprimierte State-Daten sind vorhanden. |
| 32 | Ausschluss dokumentiert | Keine On-Demand-Erweiterung oder Aktivierungslogik ist implementiert. Die feste Produktionsgröße braucht dennoch ein explizites Preflight-Profil. |
| 33 | Architekturprinzip angenommen | Genesis-Identität und späterer mutable Slot-State sind getrennt. Mutable Aktivierungs-/Claim-State ist noch nicht implementiert. |

## 2. Geprüfte Implementierung

### Geometrie

Dateien:
- `chain/x/pyramid/geometry/geometry.go`
- `chain/x/pyramid/geometry/geometry_test.go`

Vorhandene Funktionen:
- `PositionCount(row)`: berechnet `2*row-1` mit Overflow-Schutz.
- `Validate(row, position)`: prüft einbasierte Koordinaten.
- `MirrorPosition(row, position)`: berechnet `2*row-position` in overflow-sicherer Form.
- `GlobalIndex(row, position)`: berechnet den nullbasierten row-major Leaf-Index.
- `DecimalIndex(row, position)`: bildet Reihen ab 2 auf die Nachkommastellen ab; Reihe 1 liefert ausdrücklich `ErrNoDecimalDigit`.

Die Tests decken Reihenbreiten 1, 3, 5, 7, 9, den letzten Index bis Reihe 100, Dezimalindizes der Reihen 2 und 3, Spiegel-Involution für alle Positionen bis Reihe 100 sowie ungültige Koordinaten und Overflow ab.

### Genesis- und Merkle-Zuordnung

Dateien:
- `chain/x/pyramid/types/genesis_validation.go`
- `chain/x/pyramid/merkle/merkle.go`
- `chain/x/pyramid/merkle/merkle_test.go`

Der Validator prüft Schema-Version, Ganzzahlteile, quadratische Geometrie, Obergrenzen, zulässige Ziffernlängen, komprimierte Eingabegröße, SHA-256, ASCII-Ziffern und Genesis-Root. Der Keeper speichert nur validierte, unkomprimierte Pi-/Phi-Bytes, einen Root sowie Reihen- und Slot-Anzahl.

**Mapping-Risiko:** `GenesisRoot` leitet row/position intern über `integerSqrt` und eine eigene Formel ab. Die eigenständige Geometrie-Bibliothek berechnet dagegen `GlobalIndex` und `DecimalIndex`. Beide sind mathematisch kompatibel, aber es gibt keinen expliziten Test, der die Koordinaten-/Index-Bijektion zwischen beiden Implementierungen für Reihenanfänge, Reihenenden und Achsen prüft.

### Produktionsgröße

Die Produktionsartefakte in `artifacts/genesis/manifest.json` deklarieren:
- `N = 1.000.000`
- `genesis_complete_rows = 1.000`
- `genesis_slot_count = 1.000.000`

`chain/app/pyramid_production_genesis_test.go` verlangt diese Werte ausdrücklich. Dagegen akzeptiert `ValidateGenesisState` absichtlich kleine Test-Genesis (zum Beispiel 2 Reihen / 4 Slots) und andere quadratische Größen bis `MaxGenesisDigits`. Auch `scripts/genesis_merkle.py` und der darauf aufbauende `scripts/preflight.py` prüfen ein allgemeines Größenlimit und die interne Konsistenz, aber nicht ausdrücklich das feste v1.0-Produktionsprofil.

**Folgerung:** Der generische Validator sollte kleine Test-Fixtures weiterhin akzeptieren können. Zusätzlich braucht das Produktions-Preflight ein explizites Profil, das exakt 1.000 Reihen, 1.000.000 Slots und die dazugehörigen erwarteten Artefaktlängen verlangt. Ein allgemeines `status: PASS` darf nicht mit „v1.0-Produktionsgröße bestätigt“ verwechselt werden.

## 3. Offene Konflikte und Risiken

### AUDIT-001 — Produktions-Preflight erzwingt die feste Genesisgröße nicht

- **Schwere:** Hoch für Release-/Validator-Preflight; kein nachgewiesener Fehler im generischen Test-Genesis-Validator.
- **Beleg:** `scripts/preflight.py` ruft `build_identity` auf; `load_genesis_artifacts` akzeptiert variable `N` bis zum allgemeinen Limit und berechnet die passende quadratische Slot-Anzahl. Die App-Produktions-Fixture prüft dagegen fest 1.000.000 Slots.
- **Risiko:** Ein gültiges, aber kleineres quadratisches Genesis-Artefakt kann die generische Preflight-Validierung bestehen, obwohl es nicht dem dokumentierten v1.0-Produktionsprofil entspricht.
- **Empfehlung:** Separates, explizites Production-Profil im Offline-Preflight ergänzen; Test-Genesis weiter über einen getrennten Testmodus erlauben. Vorher kein Eingriff in die generische Genesis-Validierung.

### AUDIT-002 — Achsen-Rarity kollidiert mit angenommener Leitlinie 387

- **Schwere:** Mittel; off-chain, aber fachlich widersprüchlich.
- **Beleg:** `chain/x/pyramid/rarity/rarity.go` und `docs/rarity/v0.1.md` vergeben `AXIS_ANCHOR` einen Score von +10. Leitlinie 387 sagt, dass Achsenlage in v1.0 keine Bonus- oder Raritätswirkung erzeugt.
- **Risiko:** Ein als angenommen dokumentiertes Architekturprinzip und eine ältere Off-chain-Draft-Regel beschreiben unterschiedliche Semantik.
- **Empfehlung:** Bis zur Klärung darf der Achsen-Score nicht als v1.0-Rarity, Claim-Vorteil, wirtschaftlicher Bonus oder Konsenssignal verwendet werden. Die reine geometrische Markierung `position == row` kann bestehen bleiben. Die genaue Behandlung im Draft muss ausdrücklich entschieden werden.

### AUDIT-003 — Doppelte Implementierung der row-major Abbildung

- **Schwere:** Mittel.
- **Beleg:** `geometry.GlobalIndex/DecimalIndex` und `merkle.GenesisRoot` implementieren verwandte Index-/Koordinatenregeln getrennt.
- **Risiko:** Eine spätere Änderung könnte Geometrie-Queries und Merkle-Leaf-Reihenfolge auseinanderlaufen lassen.
- **Empfehlung:** Reine Funktion für `GlobalIndex -> (row, position)` ergänzen oder einen Cross-Package-Test schreiben, der `GlobalIndex(row, position)` für Reihenanfänge, Reihenenden und Mittelachsen mit der Merkle-Leaf-Reihenfolge abgleicht. Kein Merkle-Encoding ändern.

### AUDIT-004 — Traceability-Metadaten waren veraltet

- **Schwere:** Niedrig.
- **Beleg:** Matrix-Kopf nannte vier Katalogdokumente und führte nur Assistentenvorschläge 354–371 auf; der Bestand reicht inzwischen bis 391.
- **Empfehlung:** Quellen- und Provenienzangaben auf sechs Dokumente sowie die Herkunftsgruppen 1–353, 354–384 und 385–391 aktualisieren.

## 4. Was ausdrücklich nicht geändert wurde

- Keine Datei unter `chain/` geändert.
- Keine Genesis-Artefakte, Hashes oder Manifestwerte geändert.
- Kein Merkle-Preimage, Root, Padding oder Encoding geändert.
- Keine Block-zu-Slot-Regel, kein Cursor und kein EndBlock-Hook eingeführt.
- Keine Claims, Creator-Rechte, Tokenomics oder Achsenauktion implementiert.
- DEC-002 und DEC-003 bleiben OPEN; Merkle bleibt DRAFT / NOT FROZEN.

## 5. Nächste sichere Schritte

1. Lokale fokussierte Tests für `geometry`, `analysis`, `rarity`, `merkle`, `types`, `keeper` und den App-Produktions-Genesis-Test ausführen.
2. AUDIT-003 zuerst nur durch einen zusätzlichen Cross-Package-Test absichern; die Geometrie- und Merkle-Regeln dabei nicht verändern.
3. AUDIT-001 als separates Produktionsprofil im Offline-Preflight spezifizieren und mit positiven wie negativen Fixtures testen.
4. AUDIT-002 fachlich klären, bevor `AXIS_ANCHOR` in irgendeiner v1.0-Ausgabe als Rarity dargestellt wird.
5. Danach Ideen 1–33 gegen die Originalanforderungen und die ergänzten Tests erneut abnehmen.

**Audit-Status:** Dokumente und Quellcode für Ideen 1–33 geprüft; die oben genannten Gates sind noch offen. Keine vollständige technische Freigabe erteilt.

## Nachtrag — Idee 001

Die fünf zur Umsetzung angenommenen Verbesserungen sind als Code und
Testquellen eingebunden: virtuelle Geometrie, inverse Indexabbildung,
Genesis-Bereichsprüfung, lesender Node-HTTP-Adapter und Grenzwert-/Fuzz-/
Cross-Package-Tests. Der Adapter nutzt GenesisInfo statt eines zusätzlichen
Protobuf-Vertrags. Die Testquellen vergleichen die vollständige Million
Leaf-Koordinaten mit der unabhängigen Merkle-Indexberechnung. Keine
Änderung an Leaf-Encoding, Genesis-Artefakten, State oder Blockregeln.
CI und die opt-in Live-Abnahme stehen noch aus; die Einzelmatrix behält
bis zur Abnahme den Teilstand.

## Nachtrag — Ideen 002–005

Vorhandene Geometrie-Regeln bleiben unverändert. `geometry/row.go` macht
die inklusiven Indexgrenzen einer Reihe wiederverwendbar. `row_test.go`
prüft die vollständige Million Koordinaten, Reihenwachstum, Ursprung und
ungültige Positionen. Der HTTP-Adapter wurde nach dem CI-Fehler in
`x/pyramid/transport` verschoben; der Keeper-Grenztest bleibt unverändert.
Neue CI/Live-Nachweise sind offen; historische Teilzielnachweise bleiben erhalten.

## Nachtrag — Idee 006

Alle fünf genehmigten Achsen-Erweiterungen sind im Geometrie-Code und
im bestehenden lesenden Node-Endpunkt implementiert. Die Testquellen
verlangen exakt 1.000 Achsen, 499.500 linke und 499.500 rechte Slots,
Spiegel-Involution und Navigation an beiden Indexgrenzen. Der historische
Rarity-Score bleibt isoliert; keine neue Bewertung oder Sonderrechte.
CI und Live-Abnahme offen. Betreiberprotokoll 507a6fb: 19 Restore-Unit-Tests,
fokussierte Go-Tests und 1.535.284 Fuzz-Ausführungen bestanden; der
App-Grenztest brach wegen des später korrigierten HTTP-Keeper-Imports ab.

## Nachtrag — Ideen 007–013

Der gemeinsame Entwicklungsblock integriert einen lesenden committed
Slot-Snapshot, die bestehende Merkle-Proof-Engine, einen Produktionsroot-Pin,
numerische Pi/Phi-Bytes, DecimalIndex und einen begrenzten HTTP-Transport.
Keine virtuellen Ziffern und kein Proof für Padding. Die Proof-Engine ist
nicht als Konsensregel aktiviert. Tests für manipulierte Daten, Descriptor-
Drift, RAM-Cache, Ursprung, Grenzen und Live-Produktion sind eingebunden;
CI und Live-Abnahme offen. Historische Teilzielnachweise bleiben bestehen.

Unabhängiger Python-Verifier ergänzt; Testausführung für den neuen Block
offen. CI für 09dad4f (50857826702 und 50857826447) vollständig erfolgreich,
einschließlich Go-Build/Tests/Vet und isoliertem Restore-Drill. Dies ist ein
Nachweis für die Vorgängerversion 001–006, nicht für den neuen Slot-Transport.

Betreiberprotokoll 09dad4f und 4041cd7: vollständige lokale Go-Suite,
Vet, Build und Mod Verify bestanden; auf 4041cd7 auch die zwei
Python-Proof-Tests. Live-HTTP 501 auf beiden Versionen. Ursache im
Starthelfer: vorhandenes Binary wurde ohne Neubau weiterverwendet.
Neubau-Korrektur implementiert, erneuter Live-Nachweis offen.

## Nachtrag — Ideen 014–019

Fünf genehmigte Verbesserungen implementiert: kanonische Row-Analyse,
SHA-256-Fingerprints, Census aller realen Slots, interaktiver lokaler
Explorer und KI-Vergleich gegen manifestgeprüfte Ziffernartefakte.
Keine neue Rarity-Regel, kein Besitz-/Lern-/Reward-State. Testquellen für
synthetische Million, Spiegel-/Achsen-Grenzen, Fingerprint-Änderung,
Cache-Sharing, HTTP-Whitelist und AI-Abgleich. Neue CI und Produktion offen.

Betreiberprotokoll 278017c: Binary-Neubau-Regression, Proof-Verifier,
7 Explorer-Tests, AI-Symmetrie, alle Go-Tests/Vet/Build/Mod Verify bestanden.
Neues Binary bestätigt durch vcs.revision=278017c, vcs.modified=false.
Node Höhe 15092, anschließend Geometry HTTP 503; kein Live-Nachweis.

## Nachtrag — Ideen 020–025

Genehmigte V1 entfernt den Achsenbonus und behält alle übrigen historischen
Slot-Gewichte. DNA, Census, paginierte Filter und Explorer lesend implementiert.
Testquellen prüfen alle 256 Flag-Kombinationen und tatsächliche registrierte
App-Routen im Produktions-Replay. CI/Live offen. Kein Konsens-/Ökonomiewechsel.

Zusätzlicher CI-Gate: echte Node-HTTP-Abnahme im isolierten Release-Drill
mit temporären Ports; unabhängiger Client-Proof und Rarity-Census.
Kein Live-PASS behauptet, bevor der Lauf erfolgreich abgeschlossen ist.

## Betreiberabnahme 22d53cc (001–025)

Vollständige Go-/Repository-CI erfolgreich (50862750354/50862750537),
lokale Tests/Vet/Build/Mod Verify, 8 Explorer- und 19 Restore-Tests.
Live Geometry, gRPC, Slot-Proofs, Python Proof, Symmetry/Rarity Census
und KI-Artefaktvergleich bestanden. Ergebnisse siehe 02_SPEC_PYRAMID.
Native REST Startup-500 bleibt als Befund offen; keine State-Korruption
nachgewiesen. Browser-Interaktion separat prüfen. Rarity bleibt Analyse.

## Nachtrag 026–033

Isolierte Python-Studie für alternative Allocator-Strategien, sparse
Reservation/Activation/Use, Reihenfolge, atomare Overlay-Prüfung,
Kapazität, Replay und Provenance. Bestehende A/B-Referenz separat.
Keine SDK-/Claim-/Eigentumsaktivierung. CI/Studienabnahme offen.

Zusätzlich werden die gemessenen Census-Zahlen und Fingerprints als
Regression im registrierten App-Router-Test gepinnt. Keine statische
Antwort in der Node: der Test vergleicht die weiterhin berechneten Werte.
Browser-Abnahme und Native-REST-Startup bleiben ausdrücklich offen.

## Betreiberabnahme 50828a3

6/6 Lifecycle-Tests, 1000 synthetische Anfragen (900 erfolgreich,
100 fehlgeschlagen), First Free 0 / Hash Probing 2960 Kollisionen,
je 900 mutable Records, 30 Achsen und 999100 freie Slots. Neun-Slot-
Erschöpfung ohne Wiederverwendung; A/B-Referenzgrenzen bestanden.
Go Tests/Vet/Build/Mod Verify bestanden. Native REST sowohl mit
expliziter Höhe 15355 als auch latest HTTP 200, identische Genesis-Felder;
Node-Höhe 15356, Git 0/0. Startup-Zeitfenster noch separat zu prüfen.
Keine produktive Allocator-Freigabe. Visuelle Explorer-Abnahme offen.
