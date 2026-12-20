# Citizen-Lock und Validator-Eigenstake · 416–421

Stand 20.12.2026. Diese Studie verbindet Idee 140, die
[Claim-Spezifikation](SLOT_CLAIM_SPEC.md) und die
[Creator Registry](CREATOR_REGISTRY_MODEL_V1.md). Die drei zusätzlichen
Validator-Berechnungen beziehen sich auf Idee 136, den
[Poolentwurf 399](INPI_ECONOMY_ENGINE_V1.md) und die
[Staking-Planung](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md).
Die Testchain verwendet in chain/app/config.go standardmäßig stake.
Keine Bankbuchung, App-Registrierung, Belohnung oder Änderung der BFT-Stimmkraft.

### 416. Lückenlose Bindungszeit

Replay liest eine synthetische, vollständige Ereignisfolge eines Kontos
mit festem Anfangsbudget in ganzen INPI. Die 365 Tage beginnen beim ersten
Erreichen von 1.000 gebundenen Citizen-INPI. Aufstocken verlängert oder
verkürzt die Frist nicht. Unter 1.000 beginnt sie beim Wiedererreichen neu.
Gleiche Zeitstempel behalten ihre Eingabereihenfolge. Auch eine kurzzeitige
Unterschreitung innerhalb derselben Sekunde zählt als Unterbrechung.

### 417. Getrennte Belegung

Freie Mittel, Citizen-Bindung und Validator-Bindung ergeben zusammen das
Anfangsbudget. Eine Buchung kann nur aus verfügbaren Einheiten erfolgen.
Wer insgesamt 6.000 INPI hat, kann im Modell beispielsweise 1.000 für
Citizen und 5.000 für den Validator binden. Es gibt keine feste Obergrenze
von 1.000 für Validatoren und in dieser Studie kein Validator-Mindestgebot.
Eine Freigabe wird vereinfacht sofort verfügbar. Reales Unbonding, Slashing,
Verwahrung, Einheitenumrechnung und die Berechtigung zur Freigabe sind offen.
Das Modell schützt innerhalb einer Historie. Unabhängig erfundene Budgets
oder unvollständige Historien kann nur eine autoritative Quelle ausschließen.

### 418. Berechtigung bei Projektanträgen

OpenWithLocks prüft zum Antragszeitpunkt Kontozuordnung und Bindungsverlauf.
Ein mitgeliefertes Berechtigungsflag genügt nicht. Die bestehenden Prüfungen
für Claim, 30-Tage-Frist und ein reserviertes Projekt je Wallet bleiben aktiv.
Der Claim selbst bleibt eine vorausgesetzte Beobachtung. Die neue Funktion
gilt im isolierten Modell und ersetzt keine Signatur- oder Keeper-Prüfung.

### 419. Anteil an einem festen Validator-Pool

Vorschlag für eine Abrechnungsperiode mit vollständig qualifizierten
Teilnehmern. E ist Eigenstake, D die Delegation an diesen Validator,
A der Stake aller anderen Validatoren einschließlich deren Delegationen.
Bei Pool P erhält die Gruppe rechnerisch P × (E+D) / (E+D+A).
Für den Eigenanteil entfallen P × E / (E+D+A). Alle Brüche bleiben exakt.

| Eigenstake | Andere | Delegiert | Pool | Eigenanteil in INPI |
|---:|---:|---:|---:|---:|
| 1.000 | 99.000 | 0 | 450 | 4,50 |
| 5.000 | 99.000 | 0 | 450 | 21,63 |
| 10.000 | 99.000 | 0 | 450 | 41,28 |

Die Tabelle rundet nur zur Anzeige. 450 ist eine Beispielannahme.
Bei einem einzigen Validator ohne Delegationen bleibt sein Anteil am
festen Pool bei 100 Prozent, egal wie viel Eigenstake er hinzufügt.
Es gibt keine garantierte Rendite oder zusätzliche Emission.

### 420. Eigenanteil und Delegationsprovision

Der Betreiber erhält im Modell den Eigenanteil plus die Provision aus dem
delegierten Anteil. Bei E=1.000, D=2.000, A=6.000 und P=450 entfallen
50 auf eigenen Stake, 10 auf eine beispielhafte Provision von 10 Prozent
und 90 auf Delegierende. Die Quote des Eigenstakes in der Gruppe ist 1/3.
Betriebskosten, reale Gebühren, Verfügbarkeit und Strafen sind ausgeklammert.

### 421. Konzentration sichtbar machen

AtLeastThird markiert einen rechnerischen Gruppenanteil ab einem Drittel.
Die Anzeige dient der Beobachtung. Sie misst weder die tatsächliche
CometBFT-Stimmkraft noch zusammengehörige Betreiber oder AI-Kontrolle.
Für DEC-025 gelten weiterhin die separaten strengeren Grenzen.
Keine zusätzlichen Citizen-Stimmen, Projektplätze oder Sonderrechte
durch höheren Stake. Der PoC-Multiplikator aus Idee 148 bleibt offen.

| ID | Status | Prüfpfad | Grenze |
|---|---|---|---|
| 416 | [x] Bindungszeit modelliert | chain/x/citizen/lock/lock_test.go | Vollständige Testhistorie |
| 417 | [x] Belegung getrennt | TestAllocationIsolation | Kein Bank-Lock |
| 418 | [x] Registry angebunden | chain/x/creator/registry/locks_test.go | Kein Claim-Keeper |
| 419 | [x] Fester Pool modelliert | chain/x/validator/study/share_test.go | Keine Auszahlung |
| 420 | [x] Provision aufgeschlüsselt | TestCommission | Beispielwerte |
| 421 | [x] Anteil markiert | TestPoolAndConcentration | Keine BFT-Regel |

```bash
cd chain
GOMAXPROCS=2 go test ./x/citizen/... ./x/creator/... ./x/validator/... -count=1 -v
```

[GitHub Actions auf e57cb3d](https://github.com/Xpective/inpinity-pyramid/actions/runs/50633941057/job/156238822892)
bestätigte Go-Tests, Modulprüfung, Vet und Build.

Betreiberlauf auf `4ed7cbd` am 20.12.2026 bestanden. Alle Tests der
Ideen 416–421 sowie 92 Python-Tests, Go-Suite, Vet, Build und Modulprüfung
waren erfolgreich. Der Einzelnode-Vergleich umfasste Header 12.631–12.730.
Letzte gemeldete Höhe 12.731. Fortsetzung in [422–424](VALIDATOR_WINDOW_V1.md).
