# Pyramiden-Spezifikation — Genesis und kanonische Identität

- **Architektur:** PYRAMID-FIRST, siehe [ADR-0001](ADR-0001-PYRAMID-FIRST.md).
- **Status:** Geometrie und Genesis-Zuordnung dokumentiert; Merkle-Kodierung bleibt Draft gemäß RECOVERY_PROTOCOL.md.
- **Implementierung:** Die reine Go-Geometriebibliothek ist vorhanden; das Cosmos-SDK-Modul x/pyramid ist noch nicht integriert.

## 1. Rolle der Pyramide

Die Pyramide ist das kanonische Identitäts- und Zustandsfundament der INPinity-Chain. Sie ist keine optionale Anwendung und keine bloße Visualisierung. Alle späteren Domänenobjekte müssen auf eine eindeutige Slot-Identität verweisen.

Die Genesis definiert die ursprüngliche Pyramide. Ihre Slot-Identitäten und der kanonische Genesis-Root dürfen nicht durch Claims, Rarität, Creator-Metadaten oder Recovery verändert werden.

## 2. Geometrie

Reihe n enthält genau 2n−1 Positionen. Gültige Positionen liegen zwischen 1 und 2n−1. Die Mittelposition ist p=n.

| Reihe | Positionen | Mittelposition |
|---:|---:|---:|
| 1 | 1 | 1 |
| 2 | 3 | 2 |
| 3 | 5 | 3 |
| n | 2n−1 | n |

Die Anzahl aller Slots bis einschließlich Reihe n ist n²:

**slots_through_row(n) = n²**

Die Genesis umfasst vollständige Reihen 1 bis 1.000:

**1² + 3 + 5 + ... + 1999 = 1.000.000 Slots**

## 3. Pi-/Phi-Ziffernzuordnung

Der erste Slot ist ein Sonderfall:

- Reihe 1, Position 1: Pi=3, Phi=1.
- Reihe 1 besitzt keine fraktionale Dezimalziffernposition.

Für jede Reihe n ab 2 ist der nullbasierte Index in den fraktionalen Dezimaldaten:

**digit_index = (n−1)² + p − 2**

Beispiele:

| Reihe | Position | Dezimalindex | Pi | Phi |
|---:|---:|---:|---:|---:|
| 1 | 1 | Sonderfall | 3 | 1 |
| 2 | 1 | 0 | 1 | 6 |
| 2 | 2 | 1 | 4 | 1 |
| 2 | 3 | 2 | 1 | 8 |
| 3 | 1 | 3 | 5 | 0 |

Die Artefakte enthalten je 1.000.000 fraktionale Dezimalziffern. Für die 1.000.000 Genesis-Slots werden davon je 999.999 Ziffern benötigt, weil Slot (1,1) die Ganzzahlziffer verwendet. Die zusätzliche letzte fraktionale Ziffer bleibt in v1.0 ungenutzt und darf keinem Genesis-Slot zugeordnet werden.

## 4. Globaler Genesis-Slot- und Leaf-Index

Der nullbasierte globale Index eines Slots in der vollständigen row-major Genesis-Reihenfolge ist:

**leaf_index = (row−1)² + (position−1)**

Beispiele:

| Reihe | Position | Globaler Index |
|---:|---:|---:|
| 1 | 1 | 0 |
| 2 | 1 | 1 |
| 2 | 2 | 2 |
| 2 | 3 | 3 |
| 3 | 1 | 4 |
| 3 | 5 | 8 |
| 1.000 | 1.999 | 999.999 |

Der globale Leaf-Index darf nicht mit dem Dezimalziffernindex verwechselt werden. Für Reihen ab 2 gilt:

**digit_index = leaf_index − 1**

Der Index ist aus den Koordinaten abzuleiten. Ein Query-Client darf keinen beliebigen Leaf-Index vorgeben, dem der Node vertraut.

## 5. Spiegelung

Die Spiegelposition innerhalb derselben Reihe lautet:

**mirror(row, position) = 2×row − position**

Die Mittelposition spiegelt auf sich selbst. Für alle gültigen Koordinaten muss gelten:

- 1 ≤ mirror(row, position) ≤ 2×row−1
- mirror(row, mirror(row, position)) = position

Mit der Kurznotation n für die Reihe und p für die Position gilt dieselbe Involution: `mirror(n, mirror(n,p)) = p`.

Spiegelung ist eine mathematische Relation, kein zweiter physischer Slot und kein zweiter Merkle-Baum.

## 6. Genesis-Merkle-Commitment

Die kanonische Hash-Kodierung, Domain-Separation, Padding-Blätter, interne Knoten und Proof-Tiefe sind in [RECOVERY_PROTOCOL.md](RECOVERY_PROTOCOL.md) beschrieben.
Die dort definierten Hash-Domain-Separators sind Teil des Draft-Formats und bleiben bis zum Protokoll-Freeze normativ zu prüfen.

Draft-Parameter:

- 1.000.000 reale Slots in row-major Reihenfolge.
- 48.576 Padding-Blätter.
- 1.048.576 Blätter insgesamt (2²⁰).
- 20 Merkle-Ebenen.
- Genau ein kanonischer Genesis-Root.

Mutable Daten wie Eigentümer, Claims, Creator-Status, Rarität, Score, Flags und Reputation dürfen nicht in den Genesis-Leaf-Hash einfließen. Diese Daten gehören in einen getrennten, später spezifizierten dynamischen Zustand.

Der Genesis-Root muss im initialisierten x/pyramid-State gespeichert sein und durch den AppHash gebunden werden. Der Node muss die Genesis-Artefakte und den Root vor Annahme der Chain validieren.

## 7. Genesis-Artefakte und Datenverfügbarkeit

Die derzeitigen Dateien sind gzip-komprimierte Pi-/Phi-Dezimaldaten mit jeweils 1.000.000 ASCII-Ziffern. Das Manifest enthält die SHA-256-Hashes der dekomprimierten Datensätze sowie Größenangaben.

Vor dem Cosmos-Modulbau muss die endgültige Repräsentation festgelegt werden:

- Welche Bytes Teil des Genesis-Dokuments sind;
- ob komprimierte Daten im App-State gespeichert werden oder als separat ausgelieferte, kryptografisch gebundene Genesis-Artefakte vorliegen;
- wie die Daten für GetSlot-Queries auf jedem Node verfügbar bleiben;
- wie Dekompressionsgrenzen, Ziffernvalidierung und Manifest-Prüfung erfolgen;
- wie AppHash-Eindeutigkeit bei alternativen Kompressionsdarstellungen gewährleistet wird.

Die Initialisierung muss fehlschlagen, wenn Datenlänge, Zeichensatz, Manifest-Hash oder berechneter Genesis-Root nicht übereinstimmen.

## 8. Slot-State und Blockbindung

Die Genesis-Identität ist unveränderlich. Spätere Zustände eines Slots — beispielsweise eine Creator-Zuordnung oder ein Claim — müssen getrennt von den Genesis-Ziffern und dem Genesis-Leaf-Hash gespeichert werden.

Die bestätigte Pyramid-first-Architektur verlangt eine Verankerung der Blockzustandsübergänge in der Pyramidenidentität. Das konkrete Block-zu-Slot-Modell ist jedoch noch OPEN. Vor einer Implementierung müssen Zuordnung, Transaktionsreihenfolge, Mehrfachtransaktionen, ungültige Transaktionen, Replay-Schutz und Zustandsfortschreibung als eigene Konsensregel spezifiziert werden.

Es darf keine clientseitige, zufällige oder von lokaler Zeit abhängige Slotzuweisung geben.

## 9. Rarität und zusätzliche Metadaten

Raritäts-Score, Flags und Mustererkennung sind nicht Teil der Genesis-Identität. Sie dürfen erst implementiert werden, wenn:

- die Musterliste versioniert ist;
- Spiegelpaare eindeutig behandelt werden;
- Mehrfachtreffer und Score-Obergrenzen definiert sind;
- alle Berechnungen ganzzahlig und deterministisch sind;
- die Metadaten nicht als Preis- oder Renditegarantie dargestellt werden.

Bis dahin werden keine Rarity-Felder in den kanonischen Genesis-Leaf aufgenommen.

## 10. Testinvarianten

Vor On-chain-Aktivierung müssen automatisierte Tests mindestens Folgendes prüfen:

1. Reihenlängen 1, 3, 5, 7 und kumulative Anzahl n².
2. Bijektive Zuordnung zwischen (row, position) und globalem Leaf-Index.
3. Dezimalindex für alle Reihen ab 2, einschließlich der Grenzen der Reihen.
4. Sonderfall Reihe 1 mit Pi=3 und Phi=1.
5. Spiegel-Involution für alle Positionen einer Testreihe.
6. Ungültige Koordinaten und uint64-Überläufe.
7. Ziffernvalidierung und Manifest-Hash der Genesis-Artefakte.
8. Sample-Leaf-Hashes und vollständiger Genesis-Root identisch in Python und Go.
9. Padding-Anzahl, Baumtiefe und Proof-Verifikation.
10. Identische AppHashes auf unabhängigen Nodes mit identischer Genesis und Blockfolge.

## 11. Nicht Bestandteil dieser Spezifikation

Diese Spezifikation aktiviert keine Tokenökonomie, Claims, Vesting, Achsenauktionen, Creator-Rechte, NFTs, Guardians oder Recovery-Autorisierung. Diese Funktionen benötigen eigene Spezifikationen und Freigaben.

Die vier offenen Entscheidungen zu Vesting und Achsenrechten bleiben OPEN und berühren die Genesis-Pyramide nicht.
