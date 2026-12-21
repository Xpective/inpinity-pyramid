# Interoperabilität im Offline-Test

Gate 9 prüft eine synthetische Verbindung von `inpinity-pyramid-1` nach
`fixture-1` über `channel-0`. Die Rolle des Testbetreibers umfasst Konfiguration,
Pause und Wiederanlauf. Die Zuordnung produktiver Verantwortlicher bleibt offen.
Es gibt keinen Netzwerkzugriff, keine Transaktion und keine Freigabe für eine Bridge.

## Wiederholen

Im Repository-Stamm mit Python 3.11 und den Genesis-Artefakten aus Git ausführen.

```bash
python3 -B -m unittest discover -s chain/scripts -p test_interop_review.py -v
python3 -B chain/scripts/interop_review.py
```

Der zweite Lauf berechnet den Baum aus einer Million Slots. Die drei lokalen
Belege betreffen (1,1), (500,500) und (1000,1999). Erwartet werden drei
Einträge in einer temporären Datenbank. Die Unit-Tests nutzen einen kleinen
Baum mit Padding und für den Neustart eine separate SQLite-Datei.

## Was die Tests abdecken

- [x] **335** Die Referenz enthält Chain-ID, Genesis-Root, Proof-Version 1 und Koordinaten. Der Merkle-Pfad bindet die Ziffern an die Position. Chain-ID und Version stammen aus lokaler Konfiguration. Das Leaf-Format bleibt Entwurf.
- [x] **336** Pro Quelle, Denom und Ziel ist genau eine Abbildung zulässig. Jede Zielrepräsentation hat einen eindeutigen Ursprung. Beide Präzisionen sowie Rollen für Mint und Burn sind Pflichtangaben. Rechteprüfung bleibt offen.
- [x] **337** Für bis zu 10.000 Proben zählen Timeouts als Fehler und als unerreichbar. Die mittlere Antwortzeit schließt erreichbare Fehler ein. Die Werte erlauben keine Aussage über Finalität.
- [x] **338** Eine Route umfasst Quelle, Ziel und Kanal. Paketnummer und Slot-Aktion sind je Route separat eindeutig. Ein fehlgeschlagener Eintrag verbraucht keine Nummer. Für diesen Test ist nur eine Beobachtung je Referenz vorgesehen. Ein revisionsübergreifender Neustart behält die Sperre in derselben Datei.
- [x] **339** Die Simulation akzeptiert nur die nächste freigegebene Revision innerhalb der Vertrauensfrist. Am Ablaufzeitpunkt ist der Client bereits inaktiv. Die Freigabe ist eine Testeingabe. Ein echter IBC-Upgrade-Proof bleibt offen.
- [x] **340** Das folgende Risikomodell beschreibt die Testverbindung.
- [x] **341** Bis zu 256 erfolgreiche Mitgliedschaftsprüfungen bleiben im Arbeitsspeicher. Pause und Ablauf werden vor jeder Erfassung geprüft.
- [x] **342** Der Stundenvergleich setzt synchronisierte Momentaufnahmen und eine einzelne vollständig gedeckte Route ohne laufende Transfers voraus. Der Bericht weist ausgegebene Repräsentationen abzüglich gesperrter Originale als exakten Bruch aus. Jedes von null verschiedene Ergebnis löst einen Hinweis aus.
- [x] **83** Bei mehr als 50 Prozent Änderung der gesamten Ursprungsmenge in beide Richtungen erscheint eine Warnung. Genau 50 Prozent reichen nicht aus. Ein Anstieg von null erhält eine eigene Meldung. Zeitlücken brechen die Auswertung ab.

## Risiken und Wiederanlauf

| Risiko | Kontrolle im Test | Offene Prüfung vor Betrieb |
| --- | --- | --- |
| Falscher Ursprung oder kompromittierte Schlüssel | Der Betreiber gibt die Genesis-Identität vor. Bei Verdacht setzt er den Client auf Pause. | Unabhängige Vertrauensanker, Schlüsselrotation und authentisierte Freigaben |
| Veraltete Client-Daten | Pause oder Ablauf blockiert auch gespeicherte Proofs. | Persistenter Client-Zustand gegen Rücksetzen, Validatorwechsel und echte Headerprüfung |
| Doppelzustellung oder Dateiverlust | Eindeutige Einträge bleiben nach Wiederöffnung erhalten. | Atomare Kopplung an Chain-Zustand und Schutz gegen alte Backups |
| Verzögerung oder falsche Supply-Daten | Getrennte Berichte über Erreichbarkeit und Deckung | Unabhängige Quellen, offene Transfers und Einsprüche vor Maßnahmen |

Bei Verdacht die Auswertung pausieren, Datenbank sichern und die Historie mit
unabhängigen Quellen abgleichen. Nach Verlust des Journals keine leere Datei
als Fortsetzung verwenden. Erst nach geprüfter Wiederherstellung und erneuter
Freigabe fortsetzen. Diese Schritte sind Betreiberanweisungen. Der Testcode
erkennt weder einen Austausch der Datei noch einen manipulierten Zeitgeber.
Die Warnungen lösen keine Sanktionen aus.

195–199: asset_route_lab.py ergänzt die bestehende Coverage-Engine um
kanonische synthetische Single-Hop-Routen, ICS20-artige Denom-Traces,
Ziel-Voucher-Eindeutigkeit, Paketnummern und Error-Ack-Rückabwicklung.
Keine echte ICS20-, IBC-v2- oder Eureka-Client-Verifikation; kein Multi-Hop.

Der Route-Journal-Start bindet zusätzlich die ursprüngliche Supply.
Sequenznummern werden im Modell konservativ für beide Richtungen je Route
nur einmal vergeben; echte richtungsspezifische IBC-Paketidentität ist
noch nicht implementiert.
