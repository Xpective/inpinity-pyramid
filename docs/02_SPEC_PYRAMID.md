# Pyramiden-Spezifikation

## 1. Geometrie

Reihe n hat 2n-1 Positionen. Position p liegt im Bereich 1 bis 2n-1. Die Mittelspalte ist p=n.

| n | Positionen | Mitte |
|---|---:|---:|
| 1 | 1 | 1 |
| 2 | 3 | 2 |
| 3 | 5 | 3 |
| n | 2n-1 | n |

Die Anzahl aller Positionen bis einschließlich Reihe n ist n². Diese Identität ermöglicht eine direkte Umrechnung zwischen Reihenindex und globalem Slotindex, sofern die Indexbasis verbindlich festgelegt ist.

## 2. Ziffern-Zuordnung

- Reihe 1 verwendet die Ganzzahlziffern: Pi=3, Phi=1.
- Für n>=2 ist die 1-basierte Position in der Dezimalfolge: `index_1_based = (n-1)^2 + p - 1`.
- Bei 0-basierter Programmiersprachen-Indizierung wird davon 1 abgezogen.
- Beispiel Reihe 2: Positionen 1, 2, 3 entsprechen Dezimalziffern 1, 2, 3.

Pi Reihe 2 = [1, 4, 1] — gespiegelt.
Phi Reihe 2 = [6, 1, 8] — nicht gespiegelt.

## 3. Spiegelung

Die gespiegelte Position ist `mirror(n,p) = 2n-p`. Die Mittelposition p=n ist ihr eigener Spiegel. Spiegelung ist eine Relation innerhalb derselben Reihe, kein zweiter physischer State-Slot.

Spiegelinvariante: `mirror(n, mirror(n,p)) = p`. Für jeden gültigen Slot muss gelten: `1 <= mirror(n,p) <= 2n-1`.

## 4. Slot-Zuweisung — Entwurf, nicht konsensfähig

Bisheriger Entwurf:

1. n = kleinste Reihe mit freiem Slot.
2. p = 1 + (hash(tx) mod (2n-1)).
3. Falls belegt: Linear Probing.
4. Reihe voll: n = n+1.
5. hash(tx) mod 100 == 0 -> Achsen-Slot (p=n).

Dieser Entwurf ist **noch nicht implementierungsreif**. Insbesondere könnte eine nachträgliche Achsenpriorität bereits belegte Slots unterschiedlich behandeln.

Vor einer Konsens-Implementierung müssen folgende Regeln versioniert festgelegt werden:

- Kanonische Transaktionsbytes (Protobuf deterministisch, definierte Signatur-/Feldbehandlung).
- Hashfunktion und Domain-Separation, z.B. `INPI/PYRAMID/SLOT/V1`.
- Eindeutige Transaktionsidentität und Schutz gegen Replay über Chain-ID und Account-Sequence.
- Exakte Reihenfolge der Transaktionen innerhalb eines Blocks.
- Ob Slotwahl vom Zustand vor oder nach vorherigen Transaktionen abhängt.
- Kollisionsbehandlung und Probing-Richtung.
- Achsen-Slot-Reservierung ohne Verdrängung existierender Einträge.
- Überlauf- und Maximalreihen-Regel.
- Verhalten bei identischen Hashes und ungültigen Transaktionen.

Empfohlener sicherer Ansatz: Slotzuweisung ausschließlich in der deterministischen Deliver-/Finalize-Transaktionsausführung aus dem kanonischen Blockkontext ableiten. Kein Client, Indexer oder Webserver darf einen Slot verbindlich zuteilen.

## 5. Raritäts-Score — Konzept

Vorgeschlagene additive Gewichte:

- PI_MIRROR +30: Pi-Ziffer an p entspricht der Spiegelposition 2n-p (p != n).
- PHI_MIRROR +30: Phi-Ziffer an p entspricht der Spiegelposition 2n-p (p != n).
- PI_PHI_MATCH +100: Pi- und Phi-Ziffer am selben Slot sind gleich.
- KNOWN_PATTERN +25: Treffer einer versionierten, expliziten Mustertabelle.
- AXIS_ANCHOR +10: p == n.

Vor Aktivierung festlegen: Musterliste, Versionierung, Mehrfachtreffer, Score-Obergrenze, Gleichstände und ob Spiegelpaare einmal oder je Slot bewertet werden. Der Score darf keine versteckte finanzielle Zusage oder Validator-Power erzeugen.

## 6. Proofs und Datenmodell — Vorschlag

- Jeder aktive Slot erhält eine stabile Kennung aus Schema-Version, Reihe und Position.
- Der gespeicherte Zustand enthält nur die für Konsens und Abfragen notwendigen Felder.
- Große Pi/Phi-Datensätze bleiben unveränderliche, hash-geprüfte Genesis-Artefakte; nicht jede Ziffer wird als einzelner KV-Eintrag gespeichert.
- Ein Merkle-Root kann Datensatzversion und Datenintegrität verankern. Der Proof-Standard muss Blattkodierung, Baumform, Hash-Domain und Indexbindung definieren.
- Ein Off-chain Indexer kann Suchindizes und Visualisierungen bereitstellen; jede kritische Antwort muss auf einen Block, State-Proof oder versioniertes Genesis-Artefakt zurückführbar sein.

## 7. Testvektoren und Invarianten

Vor On-chain-Aktivierung automatisiert testen:

1. Reihenlängen 1, 3, 5, 7 und kumulative Anzahl n².
2. Bijektive Zuordnung zwischen (n,p) und globalem Index.
3. Spiegel-Involution für alle Positionen einer Testreihe.
4. Pi/Phi-Referenzziffern an bekannten Grenzindizes.
5. Hash-Domain-Separation und deterministische Slot-Auswahl.
6. Kollisionen, volle Reihen, Achsen-Slot und Grenzwerte.
7. Gleiche Blockeingaben ergeben identische App-Hashes auf unabhängigen Nodes.
8. Upgrade und Export/Import bewahren Slot-Identitäten und Proof-Wurzeln.

## 8. Sicherheitsgrenzen

- Kein Float, keine Wall-Clock-Zeit und keine externe Netzwerkanfrage im Konsenspfad.
- Keine Abhängigkeit von Map-Iteration oder lokaler Dateisystemreihenfolge.
- Hashes benötigen feste Domain-Separation und versionierte Serialisierung.
- Ein Raritätswert ist zunächst Metadatum, kein Preisversprechen.
- Spiegelung oder Recovery-Proofs dürfen keine zweite, konkurrierende Wahrheit erzeugen.
