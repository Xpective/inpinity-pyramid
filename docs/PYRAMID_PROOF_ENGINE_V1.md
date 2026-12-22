# Idee 395 – Pyramid Merkle Proof Engine (Draft)

Bezug: 179–190, 295–302, 352, 366, 370, 376, 383, 385–391.
[Encoding-Audit](MERKLE_ENCODING_AUDIT.md), [Recovery](RECOVERY_PROTOCOL.md)
und [Moduloptimierung](PYRAMID_MODULE_OPTIMIZATION_372-384.md) bleiben
maßgeblich. **DRAFT – NOT FROZEN.** Kein RPC, kein Keeper-Wiring, keine
Konsensaktivierung, kein neuer State, kein Claim- oder Rarity-Nachweis.

### 395. Reusable Genesis Proof Tree

Ein begrenzter Offline-Baum im vorhandenen Go-Paket
`chain/x/pyramid/merkle` berechnet die bestehende Genesis-Verpflichtung,
vergleicht sie mit einem extern vorgegebenen Root und liefert wiederholt
einzelne Pfade oder bis zu 64 unabhängige Pfade in einer Anfrage. Keine
komprimierten Multiproofs; Idee 352 bleibt teilweise offen.

Die bestehende Leaf-/Internal-/Padding-Kodierung bleibt bytegleich. Die
Proof-Struktur unterscheidet Proof-Version und Encoding-Version, enthält
Slot-Anzahl, Root, Koordinaten, Pi/Phi und Geschwister von unten nach oben.
Links/rechts wird aus dem nullbasierten Leaf-Index abgeleitet. Der
Verifier verlangt den erwarteten Root und die erwartete Slot-Anzahl
aus einer extern vertrauenswürdigen Quelle. Kein selbstbezeugter Root.
Hashalgorithmus SHA-256 und Padding-Regel sind durch die Draft-Version
festgelegt. Chain-ID-Bindung und Transportformat bleiben im späteren
Proof-Query-Vertrag; ein Slot-Proof allein authentifiziert keine Chain.

Für 1.000.000 reale Leaves: 20 Geschwister zu je 32 Bytes (640 Bytes),
zusätzlich Descriptor und Slotdaten. Der wiederverwendbare Baum belegt
ca. 64 MiB für die Heap-Hashes plus Ziffernkopien; Verifikation O(log n),
Aufbau O(n) Hashoperationen (Koordinatenberechnung separat). Maximal
1.000.000 reale Slots in diesem Kandidaten. Keine erneute Hash-Berechnung
des Baums pro Anfrage; Rückgabe kopiert die Pfade. Kein persistenter Cache.

## Prüfung

```bash
cd chain
GOMAXPROCS=2 go test ./x/pyramid/merkle -count=1 -v
GOMAXPROCS=2 go test ./... -count=1
GOMAXPROCS=2 go vet ./...
GOMAXPROCS=2 go build ./...
```

Tests: Einzelblatt, Drei-Leaf-/Padding-Vektor aus der vorhandenen Python-
Referenz, veränderte Daten/Versionen/Koordinaten/Pfade, Begrenzungen,
Input-/Output-Isolation und fünf Slotpfade des Millionenprofils
einschließlich erstem und letztem realen Leaf. Vollständiger unabhängiger
Python-Proof-Cross-Check, unabhängiges Review, Proof-Transport und Freeze
sind noch offen. Keine Änderung des laufenden Binary erforderlich.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 395 | Draft lokal abgenommen | chain/x/pyramid/merkle/proof.go; proof_test.go | unabhängige Proof-Vektoren, Proof-Query-Vertrag, Review und Freeze |

Lokale Abnahme 20.12.2026 bei `1a26f26`: alle sechs neuen Go-Testgruppen,
27 Skripttests, vollständige Go-Suite, Vet, Build und Mod Verify bestanden.
Produktionsproof-Test 0,82 s; kein Format-Freeze. Weiterer Cross-Check:
[Idee 396](GENESIS_GUARD_V1.md).

## Nachtrag 007–013 — lesender HTTP-Transport

Der frühere Offline-Status oben beschreibt den damaligen Stand. Der
Node registriert nun `/inpinity/pyramid/v1/slot/proof` sowie `/slot`.
Die Transport-Schicht hält einen flüchtigen, unveränderlichen Baum;
Keeper und Merkle-Encoding bleiben ohne neue Konsenslogik. Ein committed
SDK-Snapshot liefert die Daten; Root und Descriptor werden geprüft.
Maximal eine Anfrage gleichzeitig, maximal eine Million Leaves,
keine Aktivierung von Padding/virtuellen Slots. Für Produktion ist der
bisherige Root fest vorgegeben. Neue CI und Live-Abnahme offen;
Proof- und Encoding-Version bleiben Draft. Der Client muss Root und
Count unabhängig beziehen; kein Chain-ID-/AppHash-/Ownership-Proof.

Unabhängiger Client: `chain/scripts/verify_slot_proof.py`; verpflichtend
`--root`, `--count`, `--index`. JSON von stdin, maximal 16 KiB; keine
Netzwerkzugriffe. Mutationstests: `test_verify_slot_proof.py`. Live-Go-Test:
`INPINITY_LIVE_SLOT=1 go test ./app -run TestLivePyramidSlotProduction -v`.


## Versionierter Freeze-Kandidat und Release-Pin

Siehe [Merkle-Encoding-Audit](MERKLE_ENCODING_AUDIT.md#p0-freeze-kandidat-byte-corpus-descriptor-und-release-bindung).
Der separate Descriptor ersetzt weder Single-/Compact-Proof noch
Genesis-Root; beide Proof-Versionen bleiben Draft. Ein Release-Fingerprint
kann den Descriptor und Byte-Corpus zusätzlich binden. Keine Änderung
an bestehenden Proof-Responses oder historischen Hashes.
