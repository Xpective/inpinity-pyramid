# Merkle-Encoding-Audit — Genesis Commitment

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

- **Status:** DRAFT — NOT FROZEN
- **Stand:** 2026-12-17
- **Bezug:** Ideen 179–190, 206–207, 213, 295–302, 352, 360, 366; `docs/RECOVERY_PROTOCOL.md`
- **Zweck:** Byte-genaue Bestandsaufnahme und Freeze-Checkliste. Dieses Dokument ändert keine bestehenden Hash-Preimages und friert das Protokoll nicht ein.

## 1. Implementierter Draft-Stand

Die Go-Implementierung liegt in `chain/x/pyramid/merkle/merkle.go`; die unabhängige Python-Referenz liegt in `scripts/genesis_merkle.py`.

| Element | Derzeitige Draft-Regel | Byte-Länge |
|---|---|---:|
| Leaf-Domain | ASCII `inpinity.slot.v1` | 16 |
| Row | unsigned uint64, Big-Endian | 8 |
| Position | unsigned uint64, Big-Endian | 8 |
| Pi-Ziffer | ein Byte, numerischer Wert 0–9 | 1 |
| Phi-Ziffer | ein Byte, numerischer Wert 0–9 | 1 |
| Leaf-Preimage | Domain || Row || Position || Pi || Phi | 34 |
| Padding-Domain | ASCII `inpinity.padding.v1` | 19 |
| Padding-Preimage | nur Padding-Domain | 19 |
| Internal-Domain | ASCII `inpinity.internal.v1` | 20 |
| Internal-Preimage | Domain || left[32] || right[32] | 84 |
| Hash | SHA-256 | 32 |

Die Domain-Längen sind aus den konkreten ASCII-Strings abgeleitet. Es wird kein NUL-Byte angehängt. Die Slot-Ziffern sind binäre Werte 0x00–0x09, nicht ASCII-Zeichen `'0'`–`'9'`.

## 2. Baumkonstruktion

Der Draft verarbeitet echte Leaves in globaler row-major Reihenfolge. Die Baumkapazität ist die kleinste Zweierpotenz, die mindestens so viele echte Leaves enthält. Fehlende Positionen bis zu dieser Kapazität werden mit identischen Padding-Hash-Leaves aufgefüllt. Interne Knoten hashen links vor rechts.

Für das aktuelle Produktionsdataset:

- echte Leaves: 1.000.000;
- Kapazität: 1.048.576;
- Padding-Leaves: 48.576;
- interne Hash-Ebenen: 20;
- Hashfunktion: SHA-256;
- erwarteter Draft-Root: `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`.

## 3. Versions- und Commitment-Grenze

Die Domains enthalten jeweils ein Versionssuffix `.v1`. Das ist Domain-Versionierung, aber noch kein vollständiger Root-Envelope.

Der aktuelle Root ist ein roher 32-Byte-Hash. Die Anzahl echter Leaves, Baumkapazität, Manifest-Schema-Version und Leaf-Encoding-Version sind nicht Bestandteil eines zusätzlichen Root-Preimages. Sie werden an anderer Stelle im Genesis-/Modulzustand geführt. Deshalb muss jede spätere Proof-/Export-Schnittstelle den Root immer zusammen mit mindestens folgenden Interpretationsdaten transportieren:

- Commitment-/Encoding-Version;
- Hash-Algorithmus-ID;
- Anzahl echter Leaves;
- Baumkapazität oder eindeutig ableitbare Padding-Regel;
- Genesis-Root.

Ob diese Felder später als eigener kanonischer Descriptor gehasht werden sollen, ist **OFFEN**. Eine solche Änderung würde ein neues Commitment-Format bedeuten und darf den bestehenden Draft-Root nicht stillschweigend ersetzen.

## 4. Vorläufige technische Bewertung

- Feste Breiten für uint64 und Hashes machen Längenpräfixe im aktuellen Leaf- und Internal-Preimage entbehrlich; das muss in einer finalen Norm ausdrücklich bestätigt werden.
- Die Links-/Rechts-Reihenfolge ist semantisch relevant und muss durch asymmetrische Testvektoren geschützt werden.
- Die wiederholte Padding-Konstante ist eindeutig nur zusammen mit der festgelegten echten Leaf-Anzahl und Padding-Regel interpretierbar.
- Genesis-Leaf-Identität darf keine mutable Slot-Daten, Eigentümer, Claims oder Rarity-Scores aufnehmen.
- `manifest_version`, `schema_version`, `leaf_encoding_version` und Proof-Format-Version sind unterschiedliche Versionsräume und dürfen nicht synonym verwendet werden.
- Das aktuelle Go/Python-Cross-Resultat belegt Übereinstimmung der beiden Implementierungen für bekannte Fixtures, aber nicht die endgültige Protokollrichtigkeit oder unabhängige Review-Freigabe.

## 5. Bereits vorhandene Belege

- Go: `chain/x/pyramid/merkle/merkle_test.go` enthält Leaf-, Drei-Leaf-, Mapping- und Produktions-Genesis-Root-Vektoren.
- Python: `tests/test_genesis_merkle.py` enthält Leaf-, Padding-, Eingabevalidierungs- und kleine Genesis-Fixtures.
- Python und Go erzeugen für das Produktionsdataset denselben Draft-Root.
- Das Genesis-Artefakt und die Root-Prüfung sind keine Freigabe, die Bytes als unveränderlichen Produktionsstandard einzufrieren.

## 6. Noch erforderliche Freeze-Gates

- [ ] Gemeinsame veröffentlichte Fixture-Datei mit vollständigen Preimage-Bytes und Hashes.
- [ ] Gleiche Leaf-, Padding-, Internal- und Baumgrenzen-Vektoren in Go und Python.
- [ ] Asymmetrische Internal-Node-Vektoren, die Vertauschung von links/rechts nachweisbar erkennen.
- [ ] Tests für Leaf-Anzahlen 1, 2, 3, 4, 5 und Zweierpotenzgrenzen.
- [ ] Test für uint64-Grenzwerte und Koordinatenüberläufe.
- [ ] Eindeutige Festlegung, wie echte Leaf-Anzahl und Encoding-Version an Proof-Clients gebunden werden.
- [ ] Unabhängige Implementierung/Review, nicht nur gegenseitiger Vergleich zweier Projektimplementierungen.
- [ ] Explizite Freigabe durch den Projektinhaber.

## 7. Status

**Idee 366: TEILWEISE — Draft-Encoding inventarisiert und offene Versionierungs-/Proof-Grenzen dokumentiert. NOT FROZEN.** Keine Änderung an bestehenden Domain-Strings, Leaf-Preimages, Padding-Regeln oder dem Produktions-Root ist durch diesen Audit freigegeben.

## 8. Compact Multiproof und Integrity Study (176–190)

Neue getrennte Proof-Version 1, unveränderte Leaf-Encoding-Version 1.
Bis 64 reale Koordinaten; kanonische row-major Leaves und aufsteigend
sortierte binäre Heap-Helper-Indizes (Root 1). Gemeinsame Teilpfade werden
rekonstruiert, überzählige/fehlende Helper und falsche externe Anfrage
abgelehnt. Go- und Python-Kandidaten, keine neue RPC-/Konsensregel.
Genesis-Audit verwendet bestehende Referenz, Artefakthashes und temporäre
Rekonstruktion; Domain-Labels überprüft, kein formaler kryptografischer
Freeze. Byte-Messung nur 32-Byte-Hashes, ohne Indizes/Metadaten.

Folgecommit: Go-CI erzeugt Python-Compact-Vektoren aus den echten Genesis-
Artefakten, vergleicht jeden Leaf/Helper bytegenau mit Go und verifiziert
gegen den festen Root. Manifest gegen vorhandenes genesis_contract_v1.json
geprüft, Witness-Domains leaf/node/root und Checkpoint-Prefix mit realen
Hashfunktionen verglichen. Kein vollständiger Domain-Audit sämtlicher
Module. Neue CI steht aus.


## P0 Freeze-Kandidat: Byte-Corpus, Descriptor und Release-Bindung

Die gemeinsame Datei `chain/x/pyramid/merkle/testdata/freeze_candidate_v1.json` enthält
sechs Leaf-Preimages (einschließlich maximal darstellbarer Reihenbreite),
Padding-Preimage, beide asymmetrischen Internal-Preimages und fünf
Baumroots für 1–5 Leaves. Go und Python überprüfen dieselben Werte
gegen bestehende Hashfunktionen. Python lehnt nun wie Go Reihen > 2^63 ab;
gültige Preimages und der ursprüngliche Genesis-Root bleiben bytegleich.

Der neue Descriptor bindet SHA-256, Root, reale Anzahl, Kapazität,
Leaf-Encoding, getrennte Single-/Compact-Proof-Versionen, Padding und
Reihenfolge. Pin = SHA-256 über ASCII-JSON mit sortierten Schlüsseln,
ohne Whitespace: `657b30fcd1bcf7c0984663a1964253c59f70d4f4c6f5d2812b0a63854cff0a2f`.
Der Pin ist ein getrenntes Prüfobjekt, kein neuer Genesis-Root,
keine Signatur oder Chain-ID-Authentifizierung. Die Version bleibt
DRAFT_NOT_FROZEN. Keine automatische Aktivierung.

`release_check.py --proof-contract <extern geprüfter Descriptor-Pin>`
bindet optional Descriptor und Corpus-SHA-256 in den bestehenden
Release-Fingerprint; die Quellprüfung umfasst dann beide neuen Dateien.
Ohne Option bleibt das bisherige Report-Schema und Fingerprint-Verfahren
unverändert. Historische Nachweise werden nicht umgeschrieben.
Der optionale Pin muss unabhängig überprüft/verteilt werden; ein lokal
erzeugter Report ist keine externe Release-Autorisierung.

Neue CI und unabhängiges Review erforderlich. Keine Freeze-Checkbox
geschlossen, keine Claim-/Ownership-/AppHash-Aussage, keine Migration.

### P0 canonical manifest and compact proof ingress

The existing Python Genesis reference now bounds the UTF-8 manifest at 64 KiB, rejects duplicate keys (including nested keys), nonfinite JSON constants and bool/float aliases for integer fields. Existing manifest semantics and all hash preimages remain unchanged. The compact integrity verifier requires exact v1 fields, exact integer version/count/coordinates, canonical lowercase 32-byte root/helper hashes, list-shaped leaves/helpers, and bounded unique requested coordinates. Additional fields such as ownership are rejected rather than silently ignored. This is offline proof ingress hardening, not a new on-chain proof format. Existing Go typed proof path and Merkle corpus unchanged; independent freeze approval still open.
