# INPinity Pyramid — Architektur und technische Leitlinien

## 1. Verbindliche Architekturentscheidung

**Pyramid-first ist durch den Projektinhaber bestätigt.** Die Pyramide ist das Identitäts- und Zustandsfundament der gesamten INPinity-Blockchain. Sie ist kein optionales Anwendungsmodul und keine reine Explorer-Visualisierung.

Die verbindliche Entscheidung steht in [ADR-0001: PYRAMID-FIRST](ADR-0001-PYRAMID-FIRST.md).

Konsequenzen:

- x/pyramid ist das erste grundlegende Custom-Modul.
- Genesis definiert die ursprüngliche Pyramidenidentität.
- Der kanonische genesis_slot_root wird im initialisierten Pyramid-State gespeichert und dadurch an den AppHash gebunden.
- Alle späteren Domänenobjekte referenzieren kanonische Slot-Identitäten.
- Tokenökonomie, Claims, Creator-Rechte und Recovery-Erweiterungen werden erst nach einem funktionsfähigen und getesteten x/pyramid aufgebaut.
- x/chain ist ein generisches Scaffold-Modul und wird als Zielarchitektur durch x/pyramid ersetzt. Es wird erst entfernt, wenn die Ablösung vollständig integriert und getestet ist.

Diese Entscheidung friert die Architektur ein, nicht die noch offenen Protobuf-, Datenhaltungs- oder Block-zu-Slot-Formate.

## 2. Aktueller technischer Stand — 16.12.2026

### Versionierter GitHub-Branch

Der Branch enthält die isolierte Go-Geometriebibliothek unter **chain/x/pyramid/geometry** und deren Tests. Sie ist noch kein registriertes Cosmos-SDK-Modul.

### Lokales, noch nicht versioniertes Scaffold

Der lokale Checkout enthält zusätzlich ein Cosmos-SDK-Scaffold, das zum Datum der Bestandsaufnahme nicht in Git versioniert ist:

- Cosmos SDK v0.55.2
- CometBFT v0.40.1
- IBC-Go v11.2.0
- Go-Direktive in go.mod: 1.26.11
- lokales Go: go1.27.4 darwin/amd64
- generisches x/chain-Modul
- CLI chaind

Laut den im Projektverlauf gezeigten Terminalausgaben:

- go test -count=1 -mod=readonly ./... war erfolgreich;
- go build -mod=readonly -o /tmp/inpinity-chaind-check ./cmd/chaind war erfolgreich;
- das Binary ist Mach-O x86_64;
- eine isolierte lokale Genesis mit Chain-ID inpinity-local-1 wurde unter /tmp initialisiert.

Noch NICHT nachgewiesen:

- ein Node-Start;
- Blockproduktion;
- ein registriertes x/pyramid-Cosmos-Modul;
- eine Pyramid-Genesis im App-State;
- ein durch den AppHash gebundener Genesis-Root;
- reproduzierbare Protobuf-Generierung;
- Clean-Checkout-Build und CI für den vollständigen Scaffold.

Die lokalen Terminalergebnisse sind kein CI- oder unabhängiger Reproduzierbarkeitsnachweis. Der Scaffold muss vor gemeinsamer Weiterentwicklung ausdrücklich geprüft und versioniert werden.

## 3. Schichten

| Schicht | Verantwortung | Konsensrelevant |
|---|---|---|
| CometBFT | Blockreihenfolge, Validator-Konsens und Finalität | Ja |
| Cosmos-SDK-Basismodule | Konten, Bank, Staking, Governance, Gebühren und Upgrades | Ja |
| **x/pyramid** | Kanonische Slot-Identität, Genesis-Commitment, Geometrie, Slot-State und Proof-Abfragen | Ja |
| **x/creator** (später) | Claims, Creator-Identität und Projektzuordnung | Ja, nach eigener Spezifikation |
| **x/emission** (später) | INPI-Emission, Supply-Cap, Halving und Reward-Buchungen | Ja, nach ökonomischer Freigabe |
| Recovery/Witness (später) | Checkpoints und externe Witnesses | Nur gemäß separater Recovery-Spezifikation |
| Indexer/API/UI | Suche, Darstellung, Analytics und Benachrichtigungen | Nein |
| Explorer | Projektion des Genesis- und Chain-States | Nein |

Die Pyramide ist das grundlegende Domain-Modell. Cosmos-SDK-Basismodule bleiben die technische Infrastruktur.

## 4. Kanonische Pyramidenidentität

- Reihe n enthält 2n−1 Positionen.
- Die Anzahl der Slots bis einschließlich Reihe n ist n².
- Genesis umfasst die vollständigen Reihen 1 bis 1.000, also 1.000.000 Slots.
- Slot (1,1) verwendet Pi=3 und Phi=1.
- Für Reihen ab 2 lautet der nullbasierte Dezimalziffernindex (row−1)² + position−2.
- Der globale nullbasierte Genesis-Leaf-Index lautet (row−1)² + position−1.
- Spiegelposition: 2×row−position.
- Spiegelung ist eine mathematische Relation und erzeugt keinen zweiten Slot und keinen zweiten Merkle-Baum.

Der globale Leaf-Index ist nicht identisch mit dem Dezimalziffernindex. Die beiden Formeln müssen in Code, Dokumentation und Testvektoren getrennt bleiben.

Die kanonische Hash-Kodierung und Merkle-Baumform stehen in [RECOVERY_PROTOCOL.md](RECOVERY_PROTOCOL.md). Sie bleiben bis zum Abschluss der dort definierten Freeze-Kriterien Draft.

## 5. Genesis-Daten und AppHash

Der Genesis-Root muss Teil des initialisierten Pyramid-State sein. Ein Root, der nur in einem lokalen Manifest, Explorer oder Indexer liegt, ist keine Konsensverankerung.

Die Pi-/Phi-Datensätze sind große, unveränderliche Genesis-Eingaben. Vor der Implementierung muss entschieden werden, ob die komprimierten Daten selbst im App-State gehalten oder als separat ausgelieferte, kryptografisch gebundene Genesis-Artefakte bereitgestellt werden. In beiden Fällen müssen alle Validatoren dieselben Daten prüfen können. Die Entscheidung muss Query-Fähigkeit, Datenverfügbarkeit, AppHash-Eindeutigkeit, Speicherbedarf und Upgrades berücksichtigen.

Genesis-Initialisierung muss bei falscher Länge, ungültigen Ziffern, abweichenden Manifest-Hashes oder abweichendem Merkle-Root fehlschlagen. Dekompression ist größenbegrenzt auszuführen.

## 6. Block-zu-Slot-Zuordnung

Die bestätigte Architektur verlangt, dass Blockzustandsübergänge in der Pyramidenidentität verankert werden. Die genaue Zuordnung von Block, Transaktion oder Zustandsänderung zu einem Slot oder Slot-Bereich ist noch OPEN.

Vor einer Konsensimplementierung müssen Blockreihenfolge, mehrere Transaktionen pro Block, abgewiesene Transaktionen, Replay-Schutz, Kollisionen und die Zustandsfortschreibung präzise spezifiziert werden. Es darf keine zufällige oder clientseitige Slotzuweisung geben.

## 7. Determinismus

Jeder Validator muss aus denselben geordneten Transaktionen denselben Zustand erzeugen. Daher:

- keine HTTP-/RPC-Aufrufe während konsensrelevanter Ausführung;
- keine Systemzeit, Zufallsquelle oder Float-Arithmetik in Konsenspfaden;
- feste Hash-Domain und kanonische Bytes;
- explizite Sortierung zustandsrelevanter Iterationen;
- begrenzte Eingabegrößen und sichere Integer-Arithmetik;
- identische Fehlerregeln auf allen Nodes;
- keine Abhängigkeit von lokaler Dateisystemreihenfolge;
- keine stillschweigende Änderung der Genesis-Identität durch Governance oder Recovery.

## 8. Modulreihenfolge

1. **x/pyramid:** Genesis, Identität, Geometrie, Root, Proof-Verifikation, Queries und minimale Slot-State-Regeln.
2. **x/creator:** erst später Claims, Creator-Zuordnung und Projektregeln.
3. **x/emission:** erst nach eigener ökonomischer Spezifikation und expliziter Freigabe.
4. Recovery/Witness-Komponenten gemäß RECOVERY_PROTOCOL.md.
5. Weitere Funktionen nur mit eigener Spezifikation, deterministischen Tests und Sicherheitsreview.

Die vier offenen Entscheidungen zu Vesting und Achsenrechten bleiben außerhalb von x/pyramid und werden nicht implementiert.

## 9. x/chain-Ablösung

Das lokale x/chain ist ein generisches Params-Beispielmodul, nicht das Pyramid-Protokoll. Es ist nicht die Zielarchitektur.

Es darf erst entfernt werden, wenn:

1. x/pyramid vollständig registriert und initialisierbar ist;
2. App-Wiring, Genesis, Export/Import und Modulversionen getestet sind;
3. keine CLI-, Query-, Test- oder App-Abhängigkeiten mehr auf x/chain verweisen;
4. ein sauberer Build und die vollständige Test-Suite erfolgreich sind.

Bis dahin bleibt der lokale Bestand unangetastet.

## 10. Implementierungs-Gates

x/pyramid gilt erst als integriert, wenn:

- Protobuf- und Go-Code reproduzierbar generiert werden;
- Geometrie- und Indexinvarianten getestet sind;
- Python und Go dieselben Sample-Leaf-Hashes und denselben vollständigen Genesis-Root berechnen;
- Genesis-Artefakte validiert werden;
- der Genesis-Root im App-State liegt und durch AppHash gebunden ist;
- Query-Proofs den Leaf-Index aus den Koordinaten ableiten;
- zwei unabhängige Nodes denselben AppHash berechnen;
- Export/Import und Restore den Genesis-Root bewahren;
- ein lokaler Node mit x/pyramid Blöcke produziert.

Ein erfolgreicher Go-Build allein erfüllt diese Gates nicht.

## 11. Betrieb und Sicherheit

- Reproduzierbare Builds und gesperrte Dependency-Versionen.
- CI mit Unit-, Integration-, Race- und deterministischen Replay-Tests.
- Unabhängige Nodes müssen denselben AppHash bei identischen Blöcken erzeugen.
- Snapshot-Restore und State-Export/-Import regelmäßig testen.
- Release-Artefakte, Genesis-Hash, Chain-ID und Source-Commit veröffentlichen.
- RPC/REST getrennt vom Validator-Signer betreiben; Zugriff begrenzen und überwachen.
- Keine privaten Schlüssel, Mnemonics, API-Tokens oder echten Secrets committen.
- Bereits öffentlich gewordene Secrets gelten als kompromittiert und dürfen nicht wiederverwendet werden.
