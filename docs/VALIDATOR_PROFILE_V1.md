# Validatorprofil · SDK und CometBFT

Die drei Ergänzungen verbinden das [Validatorfenster](VALIDATOR_WINDOW_V1.md)
mit den vorhandenen SDK-Modulen x/staking, x/bank und x/distribution.
Das Skript liest nur Loopback-RPC und REST. Es benötigt keine Schlüssel.

### 425. Stake und Konsensgewicht abgleichen

Für die letzte beobachtete Commit-Höhe C liest das Werkzeug den SDK-Zustand
bei C−2. Das berücksichtigt die verzögerte Anwendung von Validator-Updates
in CometBFT. Jede REST-Antwort muss die angeforderte Höhe bestätigen.
Der Vergleich gilt für das Testprofil mit Ed25519, inpi/inpivaloper,
20-Byte-Adressen und SDK-PowerReduction 1.000.000. Bei abweichenden
Parametern zuerst die Konfiguration überprüfen. Eine Power von 100 allein
ergibt keinen exakten Tokenbestand.

Das Skript ordnet den öffentlichen Konsensschlüssel seiner Comet-Adresse zu
und prüft ganzzahlig abgerundete Power, Validatorensatz, Summe der gebundenen
Token und Deckung der Staking-Pools durch den gemeldeten Supply. Pro Validator
gleicht es die Delegationsanteile ab. Die Payloads von Betreiber- und
Delegatoradresse dienen der Zuordnung des Eigenanteils. Die Adressprüfsumme
wird dabei nicht unabhängig geprüft. Rundungsreste der gekürzten Einzelbeträge
werden ausgewiesen. Obergrenzen sind 1.000 Validatoren und 1.000 Delegationen
je Validator. Das Ergebnis ist ein lokaler Konsistenzcheck ohne State-Proof.

### 426. Rewards und Restbeträge abstimmen

Die Live-Abfrage liest je gebundenem Validator und Denomination ausstehende
Rewards und darin enthaltene Provision. Die Differenz bleibt als Rest sichtbar.
Dezimalwerte werden mit 18 Nachkommastellen als Ganzzahlen verarbeitet.
Die gemeldeten Beträge sind Bestandswerte. Sie liefern keine vollständige
Einzahlungs- und Auszahlungshistorie oder Aussage zum persönlichen Ertrag.

Die separate Simulation in validator_budget.py prüft Anfangsbestand plus
Zugang gegen Auszahlungen plus Schlussbestand. Jede Zahlung ist durch die
Zuweisung der jeweiligen Gruppe und Empfängerklasse begrenzt. Offene
Zuweisungen der aktuellen Periode bleiben im Schlussbestand. Frühere
Guthaben werden im Modell vorgetragen. Die Simulation führt keine
Überweisungen aus und setzt SDK-Basiseinheiten nicht mit INPI gleich.

### 427. Gemeinsames Profil für Explorer und Auswertung

Das JSON-Format inpinity.validator-profile.v1 kombiniert das Fenster aus
422/424, die SDK-Höhe und die aktuelle Verteilung. Beträge bleiben Strings.
Die Ansicht im Explorer öffnet die Datei lokal über „Open profile JSON“.
Sie lädt die Datei nicht hoch und aktualisiert sie nicht automatisch.
Die Anzeige kann die Herkunft einer importierten Datei nicht bestätigen.
Eine KI-Auswertung kann später dieselben Felder lesen. Es gibt keine
automatische Sanktion oder Änderung von Validatorrechten.

## Lokaler Ablauf ab Repository-Stamm

```bash
python3 -B chain/scripts/validator_budget.py
node chain/explorer/test_validator_profile.js
REPORT="$HOME/validator-profile-$(date +%Y%m%d-%H%M%S).json"
python3 -B chain/scripts/validator_profile.py \
  --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json" \
  --output "$REPORT"
```

Der lokale Node muss RPC 26657 und REST 1317 bereitstellen. Bereits vorhandene
Dateien bleiben unverändert. Ohne --output erscheint der Bericht nur im
Terminal. Mit --start lässt sich die erste der 100 Höhen auswählen, wenn
die zugehörigen historischen Zustände noch verfügbar sind.

| ID | Status | Prüfpfad | Grenze |
|---|---|---|---|
| 425 | [x] SDK-Abgleich mit Testdaten | chain/scripts/test_validator_profile.py | SDK-Abgleich lokal bestanden |
| 426 | [x] Restbeträge und Provision geprüft | chain/scripts/validator_budget.py | Live-Bestände lokal gelesen |
| 427 | [x] Dateiimport im Node.js-Test | chain/explorer/test_validator_profile.js | Sichtprüfung offen |

## Betreiberlauf auf `63652de`

SDK 12.957 und CometBFT 12.959 bestätigten 100.025.914 stake Gesamtmenge,
100.000.000 gebunden, vollständig als Eigenanteil, und 0 im nicht gebundenen
Staking-Pool. Die offenen 25.395,720 stake enthalten 2.539,572 Provision.
Die Differenz von 25.914 zwischen Supply und gebundenem Bestand ist über
alle übrigen Bankkonten aufzulösen. Rewards sind Ansprüche auf bereits
gebuchte Mittel. Der Importtest bestand, die Sichtprüfung bleibt offen.
