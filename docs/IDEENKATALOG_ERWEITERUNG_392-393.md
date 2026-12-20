# Chain-Ideenkatalog – Erweiterung 392–393

Die historischen Kataloge 1–391 und die separate AI-Nummerierung bleiben
erhalten. Diese Ergänzung ist kein Konsens-Freeze und keine Aktivierung
offener ökonomischer Entscheidungen.

### 392. Portable Block Witness

Versionierter RPC-Historiennachweis mit Vergleich derselben committed
Blockspanne. [Spezifikation und Codepfad](BLOCK_EVIDENCE_V1.md).
Lokale Tests 5/5 und GitHub repository-checks / go-ci bei 93bf827 bestanden;
RPC-Live-Lauf und Offline-Verifikation am 20.12.2026 bei 0956592 bestanden:
100 Blöcke 9288–9387, SHA256 d5779428a64a6c686b540fddec940d9e3840895281a653a92f44acff43938875.
Sieben Block-Evidence-Tests bestanden lokal.
Kein kryptografischer Light Client oder unabhängiger Replay.

### 393. Living Documentation & Idea Coverage Gate

Alle Git-tracked Markdown-Dateien werden eingelesen und als versionierbares
Hash-Inventar mit Pfad, Bytezahl und Überschriftenanzahl erfasst. Ein
CI-Gate prüft die Vollständigkeit des Dokumentationsindex, eindeutige
kanonische Chain-Ideen inklusive gruppierter Nummern, die historische
Einzelmatrix, die neue Ergänzung, AIC-IDs, AI-Masterplan A/B/C, M01 und
die Kontinuität der DEC-IDs. Keine automatische Statuspromotion oder
semantische Freigabe. Die [Produktionsharmonisierung](PRODUCTION_HARMONIZATION.md)
verbindet die Kataloge mit dem bestehenden Modulplan.

## Traceability (Fortsetzung der Matrix 1–391)

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 392 | Unit/CI und lokaler RPC-Live-Lauf bestanden | `chain/scripts/block_evidence.py`; 7 lokale Tests | Restart, Restore, unabhängiger Replay |
| 393 | Strukturprüfung lokal und CI bestanden | `chain/scripts/documentation_audit.py`; Unit-Tests und CI-Gate | Fachprüfung aller Texte und Einzelideen bleibt iterativ |
