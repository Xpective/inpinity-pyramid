# INPinity Pyramid Chain — neue Ideen 351–353

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

- **Status:** Neue Vorschläge für den Ideenkatalog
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
