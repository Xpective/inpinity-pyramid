# Pyramiden-Spezifikation

## Geometrie

Reihe n hat 2n-1 Bloecke. Position p in [1, 2n-1]. Mittelspalte p=n.

| n | Bloecke | Mitte |
|---|---------|-------|
| 1 | 1 | 1 |
| 2 | 3 | 2 |
| 3 | 5 | 3 |
| n | 2n-1 | n |

## Ziffern-Zuordnung

n=1: Ganzzahl-Ziffer (Pi=3, Phi=1).
n>=2: Dezimalstelle (n-1)^2 + p - 1.

Pi-Reihe 2  = [1, 4, 1]  -> spiegelt
Phi-Reihe 2 = [6, 1, 8]  -> spiegelt nicht

## Slot-Zuweisung (Hybrid)

1. n = kleinste Reihe mit freiem Slot
2. p = 1 + (hash(tx) mod (2n-1))
3. Falls belegt: Linear Probing
4. Reihe voll: n = n+1
5. hash(tx) mod 100 == 0 -> Achsen-Slot (p = n)

## Raritaets-Score

PI_MIRROR      +30  (piRow[p] == piRow[2n-p], p != n)
PHI_MIRROR     +30  (phiRow[p] == phiRow[2n-p], p != n)
PI_PHI_MATCH  +100  (piRow[p] == phiRow[p])  ULTRA-RARE
KNOWN_PATTERN  +25  (1,4,1 / 3,1,4 / 6,1,8 etc)
AXIS_ANCHOR    +10  (p == n)
