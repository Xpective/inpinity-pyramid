# Lernkern V5 – Zahlen aus dem lokalen Wissensnetz untersuchen

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Im Verzeichnis `chain/ai-engine` ausführen.

```bash
python -B ai_core.py research
python -B ai_core.py research
```

Der zweite Lauf berechnet alle Ergebnisse neu und vergleicht den Bericht
bytegenau. Der Speicherort ist `~/.inpinity-ai/learning-core/research-v5/<sha256>.json`.
Mit `--expected HASH` vor research lässt sich der Kopf des Wissensnetzes
vorgeben. Optional grenzt `research --word Jesus` auf Treffer der V3-Suche
ein. Dieser Filter definiert eine eigene Testfamilie. Die Berichte sind
lokal und enthalten Zahlen, Versionsverweise und gegebenenfalls das Suchwort.

## Messung

Aktive, unterstützte und nach V3-Regeln unbestrittene script_form-Einträge
liefern die Summe und die direkt aneinandergereihten Buchstabenwerte.
Die Rückrichtung kehrt alle Ziffern um. Führende Nullen bleiben erhalten.
Identische Suchfolgen werden einmal geprüft. origins bewahrt alle Zuordnungen.
Die Grenze liegt bei 112 verschiedenen Folgen. Die Bestätigung einer
Wortbedeutung ist hierfür nicht erforderlich.

Wie im bisherigen Pfadexperiment werden die ersten 30 vollständigen Reihen
mit 900 Positionen ab Pi 3 und Phi 1 untersucht. Der Präfix-Hash ist fest
vorgegeben. Zeile, Vertikale und beide Diagonalen haben eigene Grenzen.
Hybrid erlaubt an jeder Position Pi oder Phi und schließt reine Treffer
ein. Überlappungen zählen. Die Stichproben zeigen bis zu drei Treffer
pro Test mit einbasierten Positionen. Null Treffer und zu kurze Pfade
werden in der Zusammenfassung unterschieden.

9 999 gemeinsame Permutationen der Pi/Phi-Paare mit Seed 1 prüfen eine
Häufung. Der einseitige Wert ist (1 + Kontrollen mit mindestens so vielen
Treffern) / 10 000. Bonferroni multipliziert ihn mit der Anzahl aller
Tests dieses Laufs und begrenzt das Ergebnis auf 1. Das Verfahren prüft
keine Seltenheit von Ausfällen. Es korrigiert weder nachträgliche Auswahl
noch weitere Läufe. Es liefert keine sprachlichen oder religiösen Schlüsse.

## Beispiel

Bei Ἰησοῦς entstehen 888, 10820070400200 und 00200407002801. Das ergibt
36 Tests. Nur 888 liefert Treffer. 27 Tests bleiben ohne Treffer und keiner
erreicht nach Korrektur die Schwelle 0,05. Diese Aussage betrifft nur
den untersuchten Präfix und das beschriebene Vergleichsmodell.
