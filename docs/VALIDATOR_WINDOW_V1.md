# Validatoren · Teilnahme, Laufzeit und Konzentration

Diese Etappe verbindet die Ideen 49–53, 136, 348, 399 und 416–421.
Die bestehenden [Lock- und Anteilsmodelle](CITIZEN_VALIDATOR_STUDY_V1.md)
bleiben isoliert. Die RPC-Beobachtung hat keinen Einfluss auf Guthaben,
Bonus, Stimmgewicht oder Sanktionen.

## Bestehende Aufgaben

- [x] Eigenstake gegen eine frei gewählte Mindestschwelle prüfen. Candidate verwendet ausschließlich die Validator-Zuweisung aus der Testhistorie.
- [x] Eine vollständige Position mit Delegation, Wechsel, Wechselsperre, Unbonding, Verlustszenario und einmaliger Auszahlung simulieren.
- [x] Den Validator-Pool aus [399](INPI_ECONOMY_ENGINE_V1.md) in ganzen Basiseinheiten auf feste Testgruppen verteilen.
- [ ] Tatsächliche Registrierung, Konten, Zeitparameter, Slash-Beweise, Haftung nach Wechsel, reale Auszahlungen und getrennte AI-/Betreiberkontrolle klären.

Die Budgetstudie simuliert zehn Reward-Blöcke mit ursprünglicher Aufteilung
und synthetischer Genesis-Allokation null. 450 INPI entfallen auf zwei
Gruppen. Gruppe A erhält 150, davon 60 für den Betreiber einschließlich
Provision und 90 für Delegierende. Gruppe B erhält 300. Die Verteilung
erfolgt einmal über das Gesamtfenster, nach größten Resten mit aufsteigender
Gruppen-ID bei Gleichstand. Der Betreiberanteil wird abgerundet, der Rest
bleibt bei den Delegierenden. Diese Rundungsregel ist ein Vorschlag.

### 422. Historische Commit-Teilnahme

Das RPC-Werkzeug übernimmt die Prüfungen aus Idee 392 für 100 historische
Blöcke. Es liest pro Höhe den damaligen Validatorensatz in Seiten von 100
(bis 1.000 Einträge) und ordnet Commit-Einträge positionsgenau zu.
Es prüft Länge, Reihenfolge vorhandener Adressen, Kodierung und gemeldete
Commit-Power über zwei Dritteln. Fehlende Stimmen und Nil-Stimmen bleiben
getrennt. Der Nenner umfasst nur aktive Höhen. Der Anteil ist kein
Verfügbarkeitsnachweis in Sekunden. RPC-Angaben und Signaturen sind nicht
kryptografisch verifiziert. Bei fehlender Historie bricht die Abfrage ab.

### 423. Vorfinanzierte Laufzeiten

Ein Modelljahr entspricht 365 Tagen. Für 1, 3, 5 und 7 Jahre gibt der
Test 100, 200, 300 und 400 Basispunkte für die gesamte Laufzeit vor.
Das sind frei gewählte Testwerte. Der Bonus wird aus dem nach Verlusten
verbleibenden Kapital berechnet, abgerundet und durch die für diese eine
Position reservierten Einheiten begrenzt. Ohne Reserve beträgt er null.
Im Test bleiben nach einer Reduktion von 1.100 auf 1.000 Einheiten bei
25 Einheiten Reserve Boni von 10, 20, 25 und 25. Kein neuer Mint.

Ein Wechsel erhält die ursprüngliche Fälligkeit. Die Wechselsperre verhindert
weitere Wechsel und den Unbonding-Start bis zu ihrem Ende. Vor Auszahlung
müssen Laufzeit und Unbonding abgelaufen sein. Eine simulierte Reduktion
ist bis unmittelbar vor dem Auszahlungstermin möglich. Das Modell verarbeitet
eine einzelne Testposition. Eine gemeinsame Mittelverwaltung über mehrere
Positionen und echte SDK-Slashing-Regeln fehlen.

### 424. Verteilung der gemeldeten Stimmkraft

Der Bericht zeigt für die letzte Höhe die größte Einzelquote, Adressen
mit mindestens einem Drittel und die minimale Zahl größter Validatoren
für mindestens ein Drittel. Über das Fenster zählt er Änderungen an
Mitgliedschaft oder Power und Höhen mit mindestens einer Einzelquote ab
einem Drittel. Beim einzigen aktiven Validator sind 100 Prozent zu erwarten.
Die RPC-Daten unterscheiden weder Eigenstake und Delegationen noch
wirtschaftlich verbundene Betreiber, Menschen und AI. DEC-025 bleibt offen.

## Lokale Prüfung ab Repository-Stamm

```bash
(cd chain && GOMAXPROCS=2 go test ./x/validator/... -count=1 -v)
python3 -B chain/scripts/validator_budget.py
python3 -B chain/scripts/validator_window.py --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json"
```

Mit `--start 12631` lässt sich das historische Fenster bis 12.730
wiederholen, sofern der Node die Daten noch vorhält. Die Prüfsumme
blocks_sha256 bindet das Blockbündel, observations_sha256 die geordneten
Höhen mit Validator-Power und Stimmenart. Kein Schreibzugriff auf den Node.

| ID | Status | Prüfpfad | Grenze |
|---|---|---|---|
| 422 | [x] Commit-Auswertung synthetisch geprüft | chain/scripts/test_validator_window.py | Lokal bestanden |
| 423 | [x] Laufzeit und Reserve modelliert | chain/x/validator/study/position_test.go | Keine Auszahlung |
| 424 | [x] Konzentration lokal geprüft | chain/scripts/validator_window.py | Betreiberzuordnung offen |

## Betreiberlauf am 20.12.2026 auf `af9a820`

Die beiden getrennten Fenster 12.631–12.730 und 12.739–12.838 meldeten
je 100 Commits, null fehlende Stimmen und null Nil-Stimmen für einen
Validator mit Power 100. Die acht Höhen dazwischen wurden hier nicht
ausgewertet. Auch die Laufzeittests, 100 Python-Tests und Go-Prüfungen
bestanden. Die letzte gemeldete Höhe war 12.857. Die Höhe der gebundenen
Token prüft das [SDK-Profil](VALIDATOR_PROFILE_V1.md) separat.

## Lokaler Quorumtest

`python3 -B chain/scripts/validator_drill.py` startet vier gleich gewichtete
Validatoren in temporären Verzeichnissen. Nach fünf Höhen mit drei Stimmen
stoppt ein zweiter Prozess. Nach zwei Sekunden Wartezeit müssen beide
verbleibenden RPCs über 13 Stichproben im Abstand von mindestens 500 ms
dieselbe Höhe und denselben Blockhash melden. Nach Rückkehr des dritten
Validators müssen vier weitere Höhen jeweils drei Stimmen aufweisen.
Alle vier Knoten müssen anschließend den Haltblock und 100 historische
Blöcke bestätigen. Dieses Zeitfenster belegt nur das beobachtete Verhalten
im lokalen Test. Unabhängige Betreiber und Netzpartitionen bleiben offen.

### Gewichteter Grenzfall für Idee 390

Der zweite Lauf verwendet 80, 80, 80 und 120 Stimmen. Alle vier Gewichte
werden per RPC mit der vorgesehenen Reihenfolge abgeglichen. Der Ausfall
des letzten Knotens lässt drei laufende Prozesse mit exakt 240 von 360
Stimmen zurück. Erwartet wird Stillstand im Messfenster, anschließend
Wiederanlauf mit unverändertem Haltblock und Vergleich über 100 Höhen.

### Transaktionen während des gewichteten Stillstands

Im isolierten zweiten Netz verfügen 40 zusätzliche Testkonten über je
50 stake. Vier parallele CLI-Aufrufe senden aus der Warteschlange jeweils
1 oder 100 stake an den ersten Validator. Alle 40 müssen vor dem Neustart
im lokalen Mempool erscheinen. Nach dem Neustart prüft der Test jede
TX-ID und den erwarteten Code unabhängig von der Reihenfolge der Einreichung.
Mindestens ein Block muss mehr als 16 Transaktionen enthalten. Alle vier
Knoten liefern ihre eigenen Blockdaten, Gaswerte und Ausführungsergebnisse
für getrennte SQLite-Indizes. Die Studie verwendet den SHA-256-Digest
der temporären Genesis-Datei als Kontext für die ISBP-Beweise.

Die Zeit bis zur Beobachtung umfasst CLI-Start, Signatur, Warteschlange,
Konsensstillstand und RPC-Abfrage. Die Ausgabe trennt CheckTx-Latenzen
und die Zeit vom Start des vierten Prozesses bis zur letzten beobachteten
Aufnahme. Die Perzentile verwenden den nächsthöheren Rang. Aus diesem
Wiederanlauf lässt sich keine maximale Transaktionsrate ableiten.

### Laufende Blockproduktion und Konzentration

Nach dem Wiederanlauf folgen 100 und 250 signierte Überweisungen bei vier
aktiven Validatoren. Je Welle werden bis zu 40 Konten mit vier parallelen
CLI-Aufrufen genutzt. Jede Welle wartet auf die Aufnahme aller TX, bevor
ein Konto wiederverwendet wird. Die Hälfte der Aufträge überschreitet
absichtlich das Testguthaben. Die gemessene Rate umfasst CLI und Wartezeit.
Die Felder mit Suffix `per_second_milli` sind Tausendstel TX pro Sekunde.
Die Beobachtung beginnt nach dem Versenden einer Welle, daher ist die
gemessene Zeit bis zur Beobachtung eine obere Schranke für die Aufnahme.
Jeder Lauf prüft die Belege und gleicht vier Indexkopien ab.

Die Konzentrationsanalyse gibt die kleinste Zahl der stärksten Validatoren
mit mehr als zwei Dritteln der Stimmen und die tolerierbare ausgefallene
Stimmkraft aus. Die effektive Anzahl ist das Quadrat der gesamten Stimmkraft
geteilt durch die Summe der quadrierten Einzelgewichte. Mehrere Schlüssel
können demselben Betreiber gehören.
