# Creator Registry im Speicher · 413–415

Das Go-Paket `chain/x/creator/registry` verbindet die
[Projektzuordnung 398](CREATOR_REGISTRY_V1.md), die
[Tokenregeln 400](NATIVE_TOKENFACTORY_V1.md) und die
[Wartefrist 401](CREATOR_ASSURANCE_V1.md). Es dient als Testmodell.
Die laufende Chain liest und schreibt diese Daten nicht.

### 413. Projektanträge gemeinsam prüfen

`OpenBatch` prüft den Ausgangszustand und verarbeitet Anträge in der
angegebenen Reihenfolge auf einer Kopie. Nur ein vollständig erfolgreicher
Durchlauf liefert neue Reservierungen. Scheitert beispielsweise der zweite
Antrag an einem reservierten Namen, bleibt auch der erste ohne Wirkung.

Ein Testkontext liefert Slotinhaber, Claim-Zeit, aktuelle Berechtigung,
letzte Archivierung und gesperrte Denoms. Ein leerer Archivindex bedeutet
keine vorherige Archivierung. Die Wartefrist startet am späteren der beiden
Zeitpunkte Claim und Archivierung. Eine ältere Archivierung verschiebt die
Frist eines neueren Claims nicht. Ab exakt 30 × 86.400 Sekunden ist die
Zeitbedingung erfüllt. Aktuelle Berechtigung bleibt erforderlich.

Der Antrag erzeugt den Status pending und ein unverändertes Abbild der
ursprünglichen Tokenbedingungen mit Bruttoausgabe null. Der spätere
Bankbestand gehört nicht in dieses Abbild. Es gibt keinen Mint-Aufruf.

### 414. Projektzuordnung und Tokenbedingungen abgleichen

`Check` rekonstruiert aus den Projekten die Zuordnungen Wallet zu Denom
und Denom zu Slot. Pending, active, paused und disputed belegen denselben
Projektplatz je Wallet, auch bei mehreren Slots. Die Prüfung erkennt unter
anderem verwaiste Einträge, widersprüchliche Inhaber, ungültige Wartezeiten
und unzulässige Anfangswerte. Ein späterer Verlust der Citizen-Berechtigung
löscht keine bestehende Reservierung. Die Prüfung kann eine konsistent
umgeschriebene Historie ohne unabhängigen Nachweis nicht erkennen.

### 415. Versionswechsel im Modell

`Migrate` akzeptiert ausschließlich eine synthetische V1-Liste ohne
Indizes. Sie erzeugt eine V2-Kopie mit beiden Indizes und gleicher
Projektfolge. Doppelte Projekte, unbekannte Zustände und erneute
Migration einer V2-Eingabe führen zum Abbruch. Diese Versionen betreffen
nur das Modell. Es existiert kein Upgrade-Handler für produktive Daten.

## Prüfweg

```bash
cd chain
GOMAXPROCS=2 go test ./x/creator/... ./x/tokenfactory/... -count=1 -v
```

| ID | Status | Nachweis in registry_test.go | Offen |
|---|---|---|---|
| 413 | [x] Anträge gemeinsam geprüft | TestAtomicOpen, TestLateFailureRollsBack, TestLifecycle | SDK-Transaktionen |
| 414 | [x] Abgleich implementiert | TestReservedStatesAndAudit | Persistenter Index und Bankabgleich |
| 415 | [x] Modellmigration implementiert | TestMigration | Reale Store-Migration |

## Grenzen

Die Testdaten sind vorausgesetzte Beobachtungen. Es gibt keine Prüfung
von Signaturen, echten Citizen-Locks, Gebühren oder Besitzbeweisen. Der
Kontext muss externe und stillgelegte Denoms von den im Modell reservierten
Denoms trennen. Die vollständige Rekonstruktion ist für Offline-Tests
gedacht. Vor einem Einsatz im SDK sind begrenzte Zugriffe, eine verbindliche
Zeitquelle und die offenen Entscheidungen einschließlich DEC-002 nötig.

[GitHub Actions auf c69d5c9](https://github.com/Xpective/inpinity-pyramid/actions/runs/50632863082/job/156235444899)
bestätigte die Go-Tests, Modulprüfung, Vet und Build.

Am 20.12.2026 bestätigte der Betreiber auf `67162f9` alle fünf
Registry-Tests sowie die sieben Creator- und acht Tokenfactory-Policy-Tests.
Der Live-Vergleich auf einem Node umfasste Header 12.531–12.630.
Die neue [Lock-Studie](CITIZEN_VALIDATOR_STUDY_V1.md) leitet die
Berechtigung für neue Projektanträge aus einer Testhistorie ab.

## Ideen 61–63 und 132 · Projektantrag aus der Claim-Historie

[OpenFromHistory](../chain/x/creator/registry/history.go) verbindet die
bestehenden Modelle für Citizen-Lock, Claim, Registry und Tokenfactory.
Der Einstieg akzeptiert weder eine fertige Slot-Zuordnung noch ein
Berechtigungsflag. Die bisherigen Einzeltests können weiterhin direkt
die tieferliegenden Funktionen mit vorbereiteten Daten aufrufen.

1. Pro Konto liegt eine vollständige synthetische Lock-Historie vor.
   Der Prüfer validiert sie bis zum Beobachtungszeitpunkt und wertet
   für jeden erfolgreichen Claim nur die Ereignisse bis zur Claim-Zeit
   aus. Bei gleicher Sekunde gehen im Modell alle Lock-Ereignisse vor.
   Das ist eine Testkonvention. Eine SDK-Integration braucht die genaue
   Ausführungsreihenfolge innerhalb des Blocks.
2. Der Claim-Replay prüft Position, Reservierungen und Doppelbelegung.
   Er bestimmt Konto und Slot-ID. Die Blockhöhe liefert über die geprüfte
   Historie die Claim-Zeit. Ein fehlgeschlagener Claim gibt kein Recht.
   Früher angelegte Projekte werden auch zum Eröffnungszeitpunkt geprüft.
   Ein späterer Lock-Verlust löscht ein solches Projekt nicht.
3. Die Registry prüft die aktuelle Berechtigung und die Wartezeit von
   30 Tagen ab Claim oder späterer Archivierung. Das Konto darf mehrere
   Slots haben. Ein Projekt im Zustand pending, active, paused oder
   disputed blockiert einen zweiten Antrag über jeden weiteren Slot.
   Die Tokenfactory erzeugt die Satzung mit GrossMinted gleich null.
   Scheitert ein Antrag, bleiben Projekte und beide Indizes im Ausgangszustand.

[Tests](../chain/x/creator/registry/history_test.go) ab Verzeichnis chain

```bash
GOMAXPROCS=2 go test ./x/creator/registry -run '^TestHistory' -count=1 -v
```

Der Slot ist hier eine überprüfte Herkunftsreferenz. Das Limit gilt
pro Konto. Kontenübergreifende Identität, Signaturprüfung, SDK-Speicher,
Gebühren, Bankbuchungen und echtes Minting bleiben offen. Die Eingaben
einschließlich Historie, Archivierung und Belegung stammen aus Testdaten.
Vollständige Wiederholungen sind für die Offline-Prüfung gedacht.

- [x] [Go-Gesamttest auf 0df27b3](https://github.com/Xpective/inpinity-pyramid/actions/runs/50664680520/job/156335036563)
  einschließlich TestHistoryMultipleSlotsOneProject, TestHistoryBatchRollback,
  TestHistoryClaimProvenance und TestHistoryLockAtEachBoundary bestanden.
- [ ] Lokale Wiederholung der neuen Registry-Tests auf macOS.
