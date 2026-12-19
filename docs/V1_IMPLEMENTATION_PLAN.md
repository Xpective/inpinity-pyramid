# INPinity Pyramid Chain — v1.0 Implementierungsplan

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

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
cd ~/Desktop/inpinity-pyramid-main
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

## Phase 3 — Block-/Slot-Semantik und State-Grenzen spezifizieren

Die sieben Architektur-Leitlinien 385–391 wurden vom Projektinhaber angenommen und sind in [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md) dokumentiert. Sie trennen strikt: (1) unveränderliche Genesis-Slot-Identität, (2) mögliche Block-Slot-Referenz und (3) spätere Slot-Aktivierung, Claims und Creator-State.

DEC-002 bleibt OPEN. Zu beantworten sind weiterhin:

- Modell A, B, C oder D aus ADR-0003 – oder keine automatische Blockreferenz;
- reine Referenz oder tatsächlicher Slot-State-Übergang;
- erste slot-tragende committed Höhe unter Berücksichtigung von CometBFT initial_height;
- Verhalten leerer Blöcke und von Blöcken ohne Pyramid-Nachricht;
- Reihenfolge mehrerer Transaktionen und Nachrichten;
- Fehler, Ante-Ablehnung, atomare Rollbacks, Replay und Idempotenz;
- Verhalten nach Slot 1.000.000 ohne Wrap-around oder Stopp der Chain;
- State-Owner und benötigte SDK-Lifecycle-Phase.

Die Geometrie-Inversabbildung für einen bereits festgelegten globalen 1-basierten Slotindex s lautet row = floor(sqrt(s - 1)) + 1, position = s - (row - 1)^2. Sie ist keine Festlegung Blockhöhe = Slotindex; eine mögliche lineare Referenz bräuchte zuerst einen beschlossenen Startwert H0.

Hash-Modulo, Linear Probing und zufällige Achsen-Anker sind für v1.0 nicht angenommen. Kein Cursor, EndBlock-Hook, Claim- oder Ownership-Code vor ausdrücklicher DEC-002-Freigabe.

**Gate 3:** Normative Spezifikation, SDK-versionierte Testvektoren, Replay-/Restart-/Multi-Validator-Nachweise und ausdrückliche Entscheidung des Projektinhabers liegen vor.

## Phase 4 — x/pyramid-Modul: vorhandene Basis und offene Erweiterungen

Bereits implementiert und in der App registriert sind:

- kanonischer Genesis-State und Genesis-Root im Keeper-State;
- Geometrie- und Genesis-Validierung;
- Pi-/Phi-Datenhaltung und Export-/Import-Validierung;
- read-only `GenesisInfo` und `Digits` einschließlich REST-Gateway und lokaler Stichprobe am Millionenprofil;
- Unit-Tests für Keeper-Queries und Merkle-Berechnung.

Noch nicht als abgeschlossen gelten der Node-/CLI-Round-Trip, vollständige Restore-/AppHash-Prüfung, direkte gRPC-Client-Verifikation, Proof-Queries, Slot-Queries und Block-zu-Slot-Semantik. Diese Punkte werden einzeln spezifiziert und getestet.

Das generische `x/chain`-Modul bleibt bestehen, bis eine vollständige Abhängigkeitsprüfung und eine gesonderte Ablösungsentscheidung vorliegen.

**Gate 4:** Die vorhandene Modulbasis ist integriert; die genannten Produktions- und Protokoll-Gates bleiben separat offen.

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

## Phase 6 — Lokale Chain und Produktions-Genesis-Abnahme

Ein lokaler Ein-Validator-Start ist bereits dokumentiert: eine kleine Testchain mit 4 Slots sowie ein separater Produktions-Genesis-Kandidat mit 1.000.000 Slots. Diese Nachweise dürfen nicht mit einem öffentlichen Testnet oder einer unabhängigen Mehrknoten-Prüfung gleichgesetzt werden.

Noch auszuführen sind:

- vollständiger Produktions-Genesis-Export-/Import-Round-Trip;
- mindestens 100 aufeinanderfolgende Blöcke;
- kontrollierter Neustart und Restore;
- unabhängiger Vergleich von Genesis-Root und AppHash;
- Wiederholbarkeit auf einer zweiten unabhängigen Node-Umgebung.

Vorhandene Node-Homes bleiben isoliert. Kein bestehendes Home darf durch Init-, Reset- oder Setup-Befehle überschrieben werden.

**Gate 6:** Produktions-Genesis und Chain-State sind über Export/Import, Blockproduktion, Neustart/Restore und unabhängige AppHash-Prüfung reproduzierbar nachgewiesen.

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
- Änderungen erfolgen ausschließlich auf `main`, wenn sie ausdrücklich freigegeben und vollständig geprüft sind. Keine neuen Branches anlegen.
