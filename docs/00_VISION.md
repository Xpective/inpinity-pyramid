# Vision

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

Die Pi-/Phi-Pyramide ist der deterministische Zustandsraum der Inpinity Chain.
Die Mittelspalte bildet die Symmetrieachse. Die Pyramide soll nach Bedarf
erweiterbar sein: On-chain werden nur aktivierte Slots gespeichert; weitere
Ziffern werden spaeter mit kryptografisch pruefbaren Daten-Proofs erschlossen.

## Drei Rollen

1. **Navigation:** Die Mittelspalte dient als roter Faden durch den Zustandsraum.
2. **Raritaet:**
   - Intra-Konstanten-Symmetrie: Pi-Reihe 2 = [1,4,1] ist gespiegelt.
     Phi-Reihe 2 = [6,1,8] ist nicht gespiegelt.
   - Inter-Konstanten-Match: Pi- und Phi-Ziffer am selben Slot sind gleich.
     In Reihe 2 gibt es keinen solchen Match.
3. **Recovery:** Jeder Slot besitzt eine berechenbare Spiegelposition
   `2n-p`. Dieser Spiegelindex kann Navigation und Recovery-Proofs
   unterstuetzen; er bedeutet nicht, dass derselbe State physisch doppelt
   gespeichert wird.

## Geometrie und Ziffern

Reihe `n` hat `2n-1` Positionen; die Mittelposition ist `p=n`.
Reihe 1 verwendet die Ganzzahlziffern Pi=3 und Phi=1. Fuer `n>=2` werden
die Dezimalziffern gemaess der 1-basierten Formel in
[docs/02_SPEC_PYRAMID.md](02_SPEC_PYRAMID.md) zugeordnet.

## Unendlichkeit

Die vorhandenen Genesis-Artefakte enthalten je eine endliche Ziffernfolge
(N=1.000.000 Dezimalstellen). Jenseits dieses Bereichs duerfen keine
unbelegten Ziffern behauptet werden: Eine spaetere Erweiterung muss die
Quelle, Berechnung und Proof-Verifikation eindeutig definieren.
