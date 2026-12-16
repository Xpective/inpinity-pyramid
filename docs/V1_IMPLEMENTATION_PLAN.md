# INPinity Pyramid Chain — v1.0 Implementierungsplan

- **Status:** Arbeitsplan — kein Release- oder Mainnet-Versprechen
- **Leitentscheidung:** PYRAMID-FIRST, siehe [ADR-0001](ADR-0001-PYRAMID-FIRST.md)
- **Ideenregister:** [IDEENKATALOG.md](IDEENKATALOG.md)

## Ziel

Eine kleine, eigenständige Cosmos-SDK-/CometBFT-Anwendung, die reproduzierbar gebaut werden kann, ihre unveränderliche Genesis-Pyramide validiert, den kanonischen Root im App-State verankert und lokal mindestens einen Block produziert.

Nicht Ziel von v1.0: Tokenökonomie, Creator-Claims, Anti-Scam-Sanktionen, Guardians als Konsensinstanz, PoC, Evolution, EVM, DEX oder Mainnet.

## Phase 0 — Bestand sichern und Inventar erstellen

**Ausgangslage:** Der Cosmos-SDK-Scaffold unter `chain/` ist inzwischen versioniert und in `main` integriert. Lokale Node-Homes und Validator-Schlüssel liegen außerhalb des Repositories und bleiben dort.

Arbeitsverzeichnis auf dem Entwicklungs-Mac:

```bash
cd ~/Desktop/inpinity-pyramid/inpinity-pyramid-main
```

Zunächst nur lesende Bestandsaufnahme:

```bash
git status --short --branch
find chain -maxdepth 4 -type f -not -path '*/.git/*' | sort
sed -n '1,160p' chain/go.mod
find chain/x -maxdepth 4 -type f | sort
find chain/app chain/cmd -maxdepth 3 -type f | sort
```

Vor jedem Commit sind Secrets, Validator-Keys, lokale Datenbanken, generierte Dateien, Lizenz und Toolchain zu prüfen. Keine pauschalen `git add .`, `git clean` oder destruktiven Reset-Befehle.

**Gate 0:** Scaffold ist versioniert; vor weiteren Commits bleiben Secret-Scan, Lizenz-/Toolchain-Prüfung und Schutz lokaler Node-Daten verpflichtend.

## Phase 1 — Toolchain festlegen

Der Ideenentwurf nennt Cosmos SDK v0.53.0 und Go 1.25; das lokale Scaffold wurde zuvor als Cosmos SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0 und Go-Direktive 1.26.11 beschrieben. Diese Stände dürfen nicht vermischt werden.

Vor der Implementierung müssen festgelegt und dokumentiert werden:

- exakte Cosmos-SDK-Version;
- dazugehörige CometBFT-Version;
- dazugehörige Go-Version und Go-Direktive;
- IBC-Version (für den ersten Block nicht erforderlich, aber falls im Scaffold vorhanden: Kompatibilität prüfen);
- Buf/protoc-Version und Plugins;
- Build-Image mit Digest statt nur beweglichem Tag;
- reproduzierbare CI-Versionen.

**Empfehlung für den nächsten Schritt:** Nicht automatisch auf SDK v0.53 zurückgehen. Zuerst das vorhandene Scaffold und seine API-Flächen prüfen; dann genau eine unterstützte Kombination festlegen. Ein SDK-Downgrade ist eine bewusste Migration, kein kosmetisches Versionsupdate.

**Gate 1:** Clean-Checkout-Build und Tests mit festgelegter Toolchain sind reproduzierbar.

## Phase 2 — Genesis-Datenhaltung entscheiden

Vor Code muss die Datenverfügbarkeitsentscheidung dokumentiert werden.

Zu prüfen:

1. Werden Pi-/Phi-Ziffern selbst im App-State gespeichert oder nur der Root plus gebundene Genesis-Artefakte?
2. Können alle Validatoren die benötigten Daten beim Genesis-Start sicher beziehen?
3. Wie werden gzip-Header/Kompressionsbytes kanonisiert oder unabhängig vom Kompressionsformat geprüft?
4. Wie können Queries nach einem Neustart Daten bereitstellen?
5. Wie werden Snapshots, Export und Restore behandelt?
6. Welche Manifest-Version und Hashes werden in den State aufgenommen?

Unabhängig von der Lösung gelten:

- begrenzte Dekompression;
- exakt definierte Eingabelänge;
- nur ASCII-Ziffern 0–9;
- Prüfung der unkomprimierten SHA-256-Hashes;
- Berechnung des Genesis-Merkle-Roots aus den verifizierten Ziffern;
- InitChain bricht bei jeder Abweichung ab.

**Gate 2:** Datenhaltung ist durch ADR-0002 entschieden und im Keeper umgesetzt. Offen bleibt der vollständige Produktions-Genesis-Round-Trip in einer lokalen Chain.

## Phase 3 — Block-zu-Slot-Semantik entscheiden

Die Aussage „jeder Block schreibt in einen Slot“ braucht eine präzise Konsensregel. Zu beantworten:

- Ein Slot pro Block oder eine Slot-Gruppe?
- Ist der Slotindex direkt aus Blockhöhe ableitbar?
- Wie beginnt die Zuordnung nach Genesis?
- Was geschieht nach Erreichen der 1.000.000 Genesis-Slots?
- Können mehrere Transaktionen denselben Slot im selben Block verändern?
- Was geschieht mit abgelehnten Transaktionen?
- Sind Slot-Identität und Slot-State getrennt?
- Wie bleibt die Zuordnung unabhängig von Proposer, Zufall, lokaler Zeit und externen Diensten?

Hash-Modulo, Linear Probing und zufällige Achsen-Anker werden nicht verwendet, solange die Regel nicht formal festgelegt und von mehreren Implementierungen identisch getestet ist.

**Gate 3:** Eine deterministische Spezifikation plus Testvektoren liegt vor.

## Phase 4 — x/pyramid-Modul

Nur die notwendigen v1.0-Funktionen implementieren:

- kanonische Genesis-Parameter und Manifest-Version;
- Genesis-Root im Pyramid-State;
- Geometrie und Koordinatenvalidierung;
- Pi-/Phi-Digit-Zugriff auf verifizierte Daten;
- Leaf-Hash und Merkle-Proof-Verifikation;
- Queries für Slot und Root;
- Export-/Import-Unterstützung;
- keine veränderlichen Raritätsgewichte im Genesis-Leaf;
- keine Claims, Creator-Rechte oder Token-Ausgabe.

Das generische `x/chain`-Beispielmodul wird erst nach erfolgreicher Integration von x/pyramid und Prüfung aller Abhängigkeiten entfernt.

**Gate 4:** Modul ist registriert, Genesis wird initialisiert, Tests und App-Wiring bestehen.

## Phase 5 — Python-/Go-Cross-Verification

Python- und Go-Implementierungen müssen unabhängig voneinander dieselben Ergebnisse liefern:

- erste Slots;
- Zeilenanfänge und -enden;
- Mittelachse und Spiegelposition;
- letzte Genesis-Slots;
- Leaf-Preimages und Leaf-Hashes;
- Padding-Hash;
- interne Hashes;
- vollständiger Genesis-Root;
- Merkle-Proofs und ungültige Proofs.

Testvektoren werden versioniert. Mindestens zwei unabhängige Implementierungen dürfen nicht dieselbe fehlerhafte Hilfsfunktion teilen.

**Gate 5:** Alle Cross-Tests bestehen; keine Freeze-Erklärung allein aufgrund eines erfolgreichen lokalen Unit-Test-Laufs.

## Phase 6 — Lokale Chain und erster Block

Erst nach Gates 0–5:

- frisches, isoliertes Testnet-Verzeichnis verwenden;
- keine produktiven oder alten Validator-Keys verwenden;
- Genesis mit korrektem x/pyramid-State erzeugen;
- einen lokalen Validator starten;
- Node-Logs und CometBFT-RPC prüfen;
- ersten Block nachweisen;
- AppHash und Genesis-Root abgleichen;
- Neustart und Export/Import testen.

**Gate 6:** Ein reproduzierbarer lokaler erster Block ist dokumentiert. Erst dann gilt die lokale Testchain als gestartet.

## Phase 7 — v1.0-Härtung

- zwei unabhängige Nodes mit identischer Genesis;
- identische AppHashes über dieselben Blöcke;
- Export/Import und Snapshot-Restore;
- deterministische Fehlerfälle;
- CI auf sauberem Checkout;
- reproduzierbare Binärdatei;
- Sicherheitsreview;
- Spezifikations-Freeze nur nach ausdrücklicher Freigabe.

## Spätere Phasen

1. Recovery-Anchor und Checkpoint-Protokoll.
2. Emission und Distribution.
3. Tokenfactory und Creator.
4. Anti-Scam-Regeln mit Oracle- und Einspruchsmodell.
5. IBC und externe Witnesses.
6. PoC/Evolution nur nach Sicherheitsforschung.
7. Öffentliches Testnet, externe Audits und Governance-Freigabe.

## Arbeitsregeln

- Ein zusammenhängender Schritt pro Iteration.
- Arbeitsverzeichnis vor Befehlen nennen.
- Vollständige, kopierbare Befehle liefern.
- Vor Dateiänderungen den Ist-Inhalt prüfen und die Änderung erklären.
- Auf Terminalausgabe warten, bevor der nächste riskante Schritt folgt.
- Keine erfolgreichen Builds, Tests, Commits, CI-Läufe oder Blockproduktionen behaupten, die nicht tatsächlich beobachtet wurden.
- `main` bleibt unangetastet, solange keine ausdrückliche Freigabe erfolgt.
