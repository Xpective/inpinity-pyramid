# AI Memory Pyramid V1 — AIC-039

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Stand 2026-12-18; erster lokaler P1-Baustein. Implementierungskandidat, keine Produktionsaktivierung. Wiederverwendung von Core, Links, Merkle und Commitment; kein weiterer Speicher. Bezug zu A22 Forgetting Curve, C01 Verifiable Learning, C03 Knowledge Graph, C04 Self Correction, AIC-032/039/042; bestehendes Study/Review und Genome V3 bleiben unverändert.

## Fünf Ebenen

1. Raw sources: deklarierte Source-/Locator-Referenzen der beiden lokalen Ledgers; nicht die vollständige Wörterbuchdatenbank.
2. Experiences: gesamte replay-validierte Lesson- und Link-Historie, inklusive Korrekturen und Rücknahmen.
3. Long-term memory: aktive explizite Lektionen und aktive Aussagen/Gegenbelege, Konflikte separat; Statuszähler enthalten auch inaktive Historie und sind keine Summe aktiver Einträge.
4. Insights: leer, bis unabhängiges Review und Promotion spezifiziert sind. Kein Wahrheitsanspruch.
5. DNA: leer, da das Modul keine Genome-Verifikation durchführt; nur Anzahl deklarierter aktiver Word-DNA-Referenzen. Vorhandenes Genome V3 nicht verändern.

Der Bericht liefert Layer-Zähler und deterministische Merkle-Roots, beide Ledger-Heads/-Versionen, Policy- und Report-Digest. Keine Rohtexte im Bericht, aber auch Hashes können sensible Informationen verraten; nur lokal verwenden. Kein automatischer Upload, kein neuer Schreibpfad, kein Training, keine neuen Rechte. Beide SQLite-Ledger werden einzeln im Read-only-Modus replay-validiert; kein atomarer Cross-DB-Snapshot. Erwartete Heads sind optional separat prüfbar, externe vertrauenswürdige Checkpoints bleiben nötig gegen vollständigen Austausch. Bestehende Ledger-Limits gelten.

## Lokale Abnahme

```bash
cd ~/Desktop/inpinity-pyramid-main
git pull --ff-only origin main
source "$HOME/.inpinity-ai/venv/bin/activate"
cd chain/ai-engine
python -B -m unittest test_memory_pyramid -v
python -B -m unittest
python -B ai_core.py memory
```

Optional: `python -B ai_core.py --expected LESSON_HEAD memory --expected-links LINK_HEAD`. Keine echten Daten an CI übergeben. Neue Tests: leeres Home, aktive Lektion ohne Wahrheitsbeförderung, Historie, Konflikte, Rücknahme, Gegenbeleg, stabile Digests/Read-only, beide Heads, beschädigter Ledger, CLI. Zehn neue synthetische Tests; vorherige 236 laut Handover, erwartete Gesamtsumme 246, tatsächlicher Mac-/CI-Nachweis noch offen. Nächster Baustein: Knowledge Immune System als getrennte, menschlich überprüfte Eingangsprüfung; bestehende Evidence/Provenance/Quarantäne zuerst auditieren.

## Local and CI acceptance — 2026-12-18

Mac terminal evidence at a0cce41: 10/10 Memory Pyramid tests, 246/246 total (5.244 s); main synchronized 0/0 and clean. Read-only report: 1 explicit lesson, 3 links, 4 active records, no recorded conflicts, no independently reviewed insights in this view. V7 personal diagnostic need_external_cases, activated=false. GitHub go-ci 50346186055 and repository-checks 50346186820 both success; no private hashes persisted. V7 demo separately still open.
