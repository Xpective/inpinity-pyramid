# Idee 397 – Block-to-Slot Reference Study

Bezug: [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md), DEC-002 und
[385–391](IDEENKATALOG_ERWEITERUNG_385-391.md). **OPEN / NICHT
FREIGEGEBEN.** Keine Implementierung einer Block-zu-Slot-Transition
in x/pyramid, kein Cursor, kein Keeper, kein Claim-Code, kein Hook.

### 397. Deterministic Reference Scenario Lab

Ein isoliertes Offline-Werkzeug unter chain/scripts vergleicht
hypothetische Höhenreferenzen A und B. Die erste Referenzhöhe,
Initialhöhe und Batchbreite sind ausdrücklich Eingaben, keine
Protokollparameter. Modell B nutzt für diese Studie am Ende einen
gekürzten Bereich. Kein Wrap-around. Die Koordinaten verwenden
die vorhandene Reihenformel; die Achse ist rein geometrisch.
Die Eingabehöhen sind hypothetisch, nicht als committed authentifiziert.
Die Studie ändert keine Genesis und reserviert, aktiviert oder
verbraucht niemals Slots. Die Testvektoren sind Vergleichsmaterial,
keine normative Transition-Spezifikation.

## Entscheidungsvorlage DEC-002

| Modell | Bedeutung | Offene Grenze |
|---|---|---|
| A | Eine reine Höhenreferenz je committed Block | Erste Referenzhöhe, leere Blöcke und ausdrückliche Freigabe |
| B | Fester Referenzbereich je Block | Batchbreite, Teilbereich, ungenutzte Referenzen und Upgrade |
| C | Erfolgreiche qualifizierte Transaktion pro Slot | Definition Qualifikation, Nachrichtenordnung, atomarer Fehler, Cursor |
| D | Blockanker plus qualifizierte Claims | Alle C-Fragen plus Bereichs-/Kapazitätsregeln |

Empfehlung zur Entscheidung, nicht beschlossen: A als reine
Referenz, erster committed Block ab initial_height; leere Blöcke
referenzieren ebenfalls, ohne einen Slot zu verbrauchen. Kein
persistenter Cursor für die Referenz. Nach der Millionengrenze
liefert die Referenz keinen Slot mehr, Blockproduktion läuft weiter.
Claims bleiben separate autorisierte Operationen im späteren
Creator-Modul, deren ökonomische und atomare Regeln noch fehlen.
Keine automatische Aktivierung, kein Eigentum, keine Belohnung.
Für eine Freigabe müssen die ADR-Pflichtfragen und SDK-Tests
abgearbeitet werden; der Betreiber muss das Modell bestätigen.

```bash
python3 -B -m unittest discover -s chain/scripts -p test_block_slot_study.py -v
python3 -B chain/scripts/block_slot_study.py --initial-height 1 \
  --first-reference-height 1 --batch-width 3 \
  --heights 1 2 3 4 5 333334 333335 1000000 1000001
```

Die Beispielparameter 1 und 3 sind nur Testwerte. Der Vergleich
implementiert C/D bewusst nicht. Wiederholte Studien sind
deterministisch, kein Nachweis eines Multi-Validator-Replays.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 397 | Offline-Studie lokal abgenommen | chain/scripts/block_slot_study.py und Tests | DEC-002, normative Transition, SDK-Integration, unabhängiger Replay |

Lokale Abnahme 20.12.2026 bei `19cb8cb`: 37/37 Skripttests, A/B-
Grenzfälle, Audit 228/228 und RPC-Blocknachweis 9537–9636 bestanden.
DEC-002 bleibt OPEN. Weitere Empfehlung und Langzeitpfade:
[Governance-Roadmap](PLURAL_GOVERNANCE_MILLENNIUM_ROADMAP.md).

## Ideen 386, 387 und 389 · Abgrenzung zum Sub-Batch-Index

- [x] Der Go-Test `TestModelAAxesAndExhaustion` prüft alle 1.000 Mittelpunkte bei drei Starthöhen. Nach der Millionengrenze liefern auch spätere Höhen keine neue Slot-ID.
- [x] `test_position` prüft unabhängig davon, dass virtuelle ISBP-Positionen über die Millionengrenze hinaus adressierbar bleiben. Ein uint64-Überlauf wird abgelehnt.
- [ ] Die Entscheidung über ein verbindliches Block-Slot-Modell bleibt in ADR-0003 offen. Beide Berechnungen laufen außerhalb der Konsenslogik.

### 026–033: zusätzliche isolierte Lifecycle-Studie

`python3 -B chain/scripts/slot_lifecycle_study.py --rows 1000 --requests 1000`
vergleicht hypothetische first_free- und hash_probe-Allocatoren mit
synthetischen Tickets; A/B bleiben reine Höhenreferenzen. Die Studie
simuliert keine authentifizierten Claims und ist nicht Teil der Node.
Keine Auswahl von ADR-0003 A–D; keine Konsenswirkung. CI offen.
