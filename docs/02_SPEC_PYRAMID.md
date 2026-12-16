# Pyramiden-Spezifikation

## Geometrie

Reihe n hat 2n-1 Bloecke. Position p liegt in [1, 2n-1]. Die Mittelspalte ist p=n.

| n | Bloecke | Mitte |
|---|---:|---:|
| 1 | 1 | 1 |
| 2 | 3 | 2 |
| 3 | 5 | 3 |
| n | 2n-1 | n |

## Ziffern-Zuordnung

- Reihe 1 verwendet die Ganzzahl-Ziffern: Pi=3, Phi=1.
- Fuer n>=2 ist die 1-basierte Position in der jeweiligen Dezimalfolge:
  `index_1_based = (n-1)^2 + p - 1`.
- Bei 0-basierter Programmiersprachen-Indizierung wird davon 1 abgezogen.
- Beispiel Reihe 2: Positionen 1, 2, 3 entsprechen Dezimalziffern 1, 2, 3.

Pi-Reihe 2  = [1, 4, 1]  -> spiegelt
Phi-Reihe 2 = [6, 1, 8]  -> spiegelt nicht

## Spiegelung

Die gespiegelte Position ist `mirror(p) = 2n - p`. Die Mittelposition p=n ist ihr eigener Spiegel. Spiegelung ist eine Zuordnung innerhalb derselben Reihe; sie ist kein zweiter physischer State-Slot.

## Slot-Zuweisung (Hybrid) — Spezifikationsentwurf

1. n = kleinste Reihe mit freiem Slot
2. p = 1 + (hash(tx) mod (2n-1))
3. Falls belegt: Linear Probing
4. Reihe voll: n = n+1
5. hash(tx) mod 100 == 0 -> Achsen-Slot (p = n)

**Vor einer Consensus-Implementierung zu präzisieren:** kanonische Transaktionsbytes und Hashfunktion, Reihenfolge der Transaktionen, Kollisions-/Probing-Reihenfolge, Achsenpriorität bei bereits belegter Mitte sowie ob die Slotvergabe vom vorherigen State abhängt. Alle Validatoren muessen dieselben Regeln ausfuehren.

## Raritaets-Score — Konzept

- PI_MIRROR +30: Pi-Ziffer an p entspricht der Spiegelposition 2n-p (p != n)
- PHI_MIRROR +30: Phi-Ziffer an p entspricht der Spiegelposition 2n-p (p != n)
- PI_PHI_MATCH +100: Pi- und Phi-Ziffer am selben Slot sind gleich
- KNOWN_PATTERN +25: Treffer einer versionierten, expliziten Mustertabelle
- AXIS_ANCHOR +10: p == n

Die Musterliste und die Frage, ob Spiegelpunkte paarweise oder je Slot bewertet werden, muessen vor der On-chain-Implementierung festgelegt werden.
