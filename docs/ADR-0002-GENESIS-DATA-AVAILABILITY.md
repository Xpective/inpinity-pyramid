# ADR-0002: Kanonische Genesis-Datenhaltung für x/pyramid

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** Accepted — vom Projektinhaber am 2026-12-16 bestätigt
- **Geltungsbereich:** Genesis-Transport, x/pyramid-State, Export/Import und Snapshot/Restore
- **Implementierungsstatus:** Architekturentscheidung angenommen; Protobuf-Wire-Format und Code folgen als getrennte, testpflichtige Umsetzung.

## 1. Entscheidung

INPinity Pyramid verwendet komprimierte Pi-/Phi-Ziffernfolgen als Genesis-Eingabe und speichert nach erfolgreicher Validierung die kanonischen, unkomprimierten Ziffernfolgen im initialen x/pyramid-App-State.

Der State enthält mindestens:
- die unkomprimierten Pi-Dezimalziffern als Bytes;
- die unkomprimierten Phi-Dezimalziffern als Bytes;
- den unveränderlichen `genesis_slot_root`;
- `schema_version`, `genesis_complete_rows`, `genesis_slot_count` und die erforderlichen Längen-/Hash-Metadaten.

Die v1.0-Genesis umfasst 1.000.000 Slots in 1.000 vollständigen Reihen. Für die Slot-Belegung werden je Konstante 999.999 Dezimalstellen nach dem ganzzahligen Genesis-Slot verwendet; die gelieferten Artefakte dürfen weiterhin eine zusätzliche, nicht verwendete letzte Dezimalstelle enthalten, sofern das Manifest dies eindeutig beschreibt.

## 2. Eingabe und Validierung

1. Genesis liefert komprimierte Pi-/Phi-Daten und die erwarteten Metadaten, SHA-256-Hashes sowie den erwarteten Merkle-Root.
2. Die Implementierung prüft vor der Dekompression die komprimierte Eingabegröße.
3. Dekompression erfolgt mit einer festen Obergrenze und muss bei Überschreitung abbrechen.
4. Die resultierenden Bytes müssen exakt die erwartete Länge besitzen und ausschließlich ASCII-Ziffern `0` bis `9` enthalten.
5. SHA-256 wird über die unkomprimierten kanonischen Bytes berechnet und mit dem Genesis-Wert verglichen.
6. Geometrie, Slot-Anzahl, erste Ziffern, Genesis-Slot und alle weiteren manifestdefinierten Invarianten werden geprüft.
7. Der Merkle-Root wird aus der kanonischen Slot-Zuordnung berechnet und bytegenau mit `genesis_slot_root` verglichen.
8. Jede Abweichung führt zum Abbruch der Genesis-Initialisierung. Es gibt keinen Fallback auf einen anderen Root.

Gzip-Transportbytes selbst sind nicht Teil der kanonischen Slot-Identität. Unterschiedliche gültige gzip-Kompressionen derselben kanonischen Ziffernfolgen müssen nach Dekompression denselben State und denselben AppHash ergeben.

## 3. State, Export und Datenverfügbarkeit

- Der State speichert unkomprimierte Ziffernbytes, nicht die ursprünglichen gzip-Transportbytes.
- `genesis_slot_root` wird als unveränderliche Genesis-Identität gespeichert. Es darf keine gewöhnliche Msg geben, die diesen Wert ändert.
- ExportGenesis muss die Ziffern aus dem State lesen und für den Genesis-Transport deterministisch komprimieren oder ein gleichwertiges, vollständig dokumentiertes kanonisches Exportformat ausgeben.
- Import/InitGenesis validiert die exportierten Daten erneut.
- Snapshots müssen beide Ziffernfolgen, Root und Metadaten erhalten.
- Restore- und Export/Import-Tests müssen nachweisen, dass Root und resultierender AppHash bei identischer Chain-Konfiguration reproduzierbar bleiben.

Die Ziffernfolgen umfassen im aktuellen Genesis-Format ungefähr 2 MB unkomprimierte Daten. Der reale State- und Snapshot-Overhead wird gemessen und dokumentiert; die Architektur darf nicht von einer geschätzten Größe als Leistungsnachweis ausgehen.

## 4. Konsens- und Sicherheitsgrenzen

- Der Root ist unveränderlich; die Ziffernfolgen sind ebenfalls Genesis-Identität und dürfen nicht durch normale Transaktionen geändert werden.
- Es gibt keine On-Demand-Erweiterung über die 1.000.000 Genesis-Slots in v1.0.
- Die Block-zu-Slot-Zuordnung bleibt separat OPEN.
- Keine Tokenomics-, Creator-, Claim-, Rarity- oder Recovery-Regel wird durch diese ADR automatisch freigegeben.
- Keine externe Datei, kein Explorer und kein Indexer ist autoritativ gegenüber dem validierten Chain-State.

## 5. Abnahmekriterien

1. Begrenzte Dekompression weist übergroße oder abgeschnittene Eingaben zurück.
2. Ungültige Bytes, falsche Längen und SHA-256-Abweichungen werden zurückgewiesen.
3. Ein falscher Genesis-Root führt zum Init-Fehler.
4. Komprimierte Varianten derselben Ziffernfolgen erzeugen denselben initialen State.
5. ExportGenesis → InitGenesis erhält beide Ziffernfolgen, Metadaten und Root.
6. Snapshot/Restore erhält dieselbe Genesis-Identität.
7. Python- und Go-Implementierung erzeugen denselben vollständigen Genesis-Root.
8. Der Root kann nach InitGenesis über keinen normalen Nachrichtenpfad geändert werden.

## 6. Konsequenzen

Die Chain-State-Größe steigt um die kanonischen Pi-/Phi-Daten. Dafür ist die Genesis-Datenverfügbarkeit Teil des autoritativen Zustands und Export/Restore können vollständig und unabhängig von externen Archiven durchgeführt werden. Gzip bleibt ein Transportformat und beeinflusst nicht die Konsensidentität.

**Ende ADR-0002.**
