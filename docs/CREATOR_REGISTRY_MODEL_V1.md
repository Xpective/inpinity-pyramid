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
pro Konto. Kontenübergreifende Identität, Signaturprüfung, produktiver SDK-Speicher,
Gebühren, Bankbuchungen und echtes Minting bleiben offen. Die Eingaben
einschließlich Historie, Archivierung und Belegung stammen aus Testdaten.
Vollständige Wiederholungen sind für die Offline-Prüfung gedacht.

- [x] [Go-Gesamttest auf 0df27b3](https://github.com/Xpective/inpinity-pyramid/actions/runs/50664680520/job/156335036563)
  einschließlich TestHistoryMultipleSlotsOneProject, TestHistoryBatchRollback,
  TestHistoryClaimProvenance und TestHistoryLockAtEachBoundary bestanden.
- [x] Mac-Lauf auf 5590dca am 20.12.2026 mit allen vier TestHistory-Tests bestanden. State- und Supply-Bericht teilen für die Header 13.764–13.863 dieselbe Blockprüfsumme. Die Testchain blieb bis Höhe 13.864 synchronisiert.

## Isolierter SDK-Speicher für 310, 369 und 385

Der [Store](../chain/x/creator/store/store.go) verwendet einen eigenen
IAVL-Speicher im Test. Die laufende Anwendung registriert diesen Schlüssel
nicht. Die Projektdaten bleiben synthetisch. Die drei Schlüssel gehören
zum Testformat und sind keine endgültige Speicherbelegung für ein Upgrade.

| Schlüssel | Inhalt | Prüfung |
|---|---|---|
| evidence | Zeit, Lock-Historien, Reservierungen, Claim-Transaktionen, Archiv- und Denomdaten | Replay, Zuordnung und zeitliche Reihenfolge |
| claims | Slot-ID auf Konto und Claim-Zeit | Aus der Historie neu berechnen und abgleichen |
| projects | Registry V2 mit Projektliste und zwei Indizes | Satzungen, Berechtigung bei Eröffnung, Slot und Kontolimit |

Apply übernimmt neue Claims nur nach dem letzten Beobachtungszeitpunkt.
Lock-Historien, Reservierungen und Archivdaten sind für diesen Lauf fix.
Der SDK-Cache erhält die Claim-Änderungen vor der Projektprüfung. Erst
nach erfolgreicher Prüfung des gesamten Antragsstapels schreibt der
Cache in den übergeordneten Kontext. Der Commit des Multistore bleibt
Aufgabe des Aufrufers. Fehler dürfen keinen vorgemerkten Claim übernehmen.

Der Export enthält Evidence und Registry. InitGenesis akzeptiert nur
die exakte JSON-Ausgabe des Go-Testformats und einen leeren Zielbestand.
Die synthetische Version 1 liefert Projekte ohne Indizes. Die Migration
baut die beiden Projektindizes auf. Version 2 prüft sie unmittelbar.
Beide Wege rekonstruieren den Slotindex. Die Versionsnummern gehören zum
Registry-Modell und bezeichnen keine Modul-ConsensusVersion.

Die [Speichertests](../chain/x/creator/store/store_test.go) verwenden
eine temporäre GoLevelDB für Schließen und Wiederöffnen. Zwei frische
Speicher vergleichen den ersten Commit nach direktem V2-Import und
V1-Migration. Ein beschädigter Claim-Index sperrt Export und Fortschreibung.

Grenzen des Nachweises

- Der Zeitstempel und die Konten kommen aus Testdaten. Signaturprüfung,
  Bank, Gebühren, Berechtigungsquellen und Msg-Handler bleiben offen.
- Ganze JSON-Bestände und vollständige Replays sind für kleine Tests
  vorgesehen. Produktion braucht begrenzte Zugriffe und versionierte
  Schlüssel pro Datensatz sowie einen freigegebenen Upgrade-Pfad.
- Ein SDK-Cache-Test belegt keine vollständige Ante-, Gas- oder
  Transaktionssemantik der laufenden Chain.

### Gemeinsame Datenbank

Der erste Kombinationstest auf f736ca2 scheiterte beim ersten Commit.
Bei expliziter Übergabe derselben Datenbank an beide Mounts verwendete
das SDK denselben Präfix s/_/. Seit 5f1a063 erhalten beide IAVL-Bäume
über MountStoreWithDB mit nil die vom [SDK-Multistore](https://github.com/cosmos/cosmos-sdk/blob/v0.55.2/store/rootmulti/store.go)
vergebenen Präfixe s/k:creator_fixture/ und s/k:pyramid/.
Die Testkonfiguration registriert keinen Store im laufenden chaind.

Ab Verzeichnis chain

```bash
GOMAXPROCS=2 go test ./x/creator/store ./app -run '^TestCreator' -count=1 -v
```

- [x] [CI auf 5f1a063](https://github.com/Xpective/inpinity-pyramid/actions/runs/50665811980/job/156338693883)
  mit TestCreatorDiskReopen, TestCreatorCacheRollback,
  TestCreatorMigrationAndIndexAudit und TestCreatorPyramidIsolation bestanden.
  Der parallel geprüfte Node-Export enthält den isolierten Teststore nicht.
- [x] Lokale Wiederholung der vier SDK-Tests auf macOS auf e1b73b4 bestanden.

### Leseschnittstelle im isolierten SDK-Test

Beim Mac-Lauf auf e1b73b4 blieb die Testchain von Höhe 13.985 bis
14.010 synchronisiert. Die zwei Abfragen desselben Knotens und der
Supply-Bericht verwenden die Header 13.910 bis 14.009. Die Supply stieg
über 99 Übergänge von 100.027.820 auf 100.028.018 stake.
Dieser Lauf testete den Creator-Store in einer separaten Datenbank.

- [x] 310 und 349 als begrenzter Leseversuch. Keeper.Snapshot prüft
  die Indizes und kopiert öffentliche Felder in eine eigene Ansicht.
  Der Aufbau liest die vollständige Historie. Eine Abfrage greift danach
  per Slot-ID auf genau einen Eintrag zu. Änderungen erscheinen erst
  nach erneutem Aufbau und Registrierung einer neuen Ansicht.
- [x] gRPC über bufconn im Test. Der Aufruf
  `/inpinity.creator.fixture.v1.Query/Lookup` nimmt UInt64Value und
  liefert ein Struct mit slot, owner, claimed_at, project_denom und
  project_status als Strings. Nur der Ursprungsslot enthält Projektdaten.
  Leere Projektfelder sind auch bei einem anderen Slot desselben Kontos
  möglich. InvalidArgument kennzeichnet ungültige IDs, NotFound einen
  fehlenden Claim. Daraus folgt keine Freigabe reservierter Slots.
- [ ] Öffentlicher Query-Vertrag, Bindung an eine belegbare Commit-Höhe,
  Lastgrenzen und Einbindung in chaind bleiben offen.

Die Schreibprüfung steht in der [Claim-Spezifikation](SLOT_CLAIM_SPEC.md).
Aus dem Verzeichnis chain ausführen

```bash
GOMAXPROCS=2 go test ./x/creator/store -run '^TestCreator(SignedBlock|LookupGRPC)$' -count=1 -v
```

- [x] [Go-CI auf b23419e](https://github.com/Xpective/inpinity-pyramid/actions/runs/50666716088/job/156341406074) einschließlich beider Tests, Vet, Build und separatem Node-Restore bestanden.

## SDK-Modul im Upgrade-Test

- [x] Auf f873bf6 bestanden TestCreatorSignedBlock und TestCreatorLookupGRPC
  auf macOS. Der getrennte Betreiberlauf beobachtete die Höhen 13.996 bis
  14.095 zweimal auf demselben Knoten. Die Supply stieg um 198 stake.
  Die signierten Claims liefen ausschließlich im Test.
- [x] AppModule in `chain/x/creator/store/module.go` implementiert
  module.AppModule und module.HasGenesis. TestCreatorModuleGenesis
  prüft den leeren Initialzustand, Export, erneute Initialisierung
  und die Ablehnung alter und unbekannter Formate.
- [x] TestCreatorInstallGuards prüft Höhen vor und nach dem Termin,
  leere Versionstabellen, vorhandene Einträge und Wiederholung.
  Install erstellt eine neue Versionstabelle erst nach erfolgreicher
  Speicherung. Die Eingabetabelle bleibt unverändert.

Der Store creator_fixture hat die Modulversion 1. Das enthaltene
Registry-Schema hat Version 2. Die drei Schlüssel evidence, claims und
projects enthalten kanonisches Go-JSON. Die Modulgrenze erwartet die
exakte Kodierung des Testformats. Nur der getrennte Store-Import
migriert synthetische V1-Register. Die leere Evidence beginnt bei
Testsekunde 1 und enthält keine berechtigten Konten.

Die [Upgrade-Probe](APP_RECOVERY_V1.md) montiert den Store per
BaseApp-Option ausschließlich im Test. Der Handler ruft Install direkt
auf. Die reguläre Modulverwaltung von chaind kennt den Store weiterhin
nicht. Vor MsgClaimSlot bleiben verbindliche Citizen-Daten, ein
Protobuf-Vertrag sowie Tests für Ante, Sequenz und Gas erforderlich.

## Projektverwaltung im isolierten SDK-Store (304–306)

Der Testaufbau übergibt das authentifizierte Konto an `Store.Manage`.
Die Blockzeit kommt aus dem SDK-Kontext. Es gibt keine öffentliche
Nachricht für diese Aktionen. Der Test verändert weder Bankguthaben noch
die laufende Chain.

- [x] **304** Der Inhaber bindet sein bereits reserviertes Projekt mit
  `bind` an einen Creator-Namen und einen global eindeutigen Projektnamen.
  Beide Namensräume verwenden `^[a-z][a-z0-9]{2,23}$`. Pro Konto bleibt
  ein Creator-Name erhalten. Wallet und Denom bleiben im ursprünglichen
  Vertrag. `Store.Project` liefert eine unabhängige Ansicht zum Projektnamen.
- [x] **305** Der Entwurf entspricht `pending`. Die Tabelle beschreibt
  alle zulässigen Statuswechsel. Archivierung entfernt die aktive
  Reservierung und sperrt Denom und Projektnamen dauerhaft. Ein neues
  Projekt unter demselben Creator unterliegt erneut der 30-Tage-Frist.
- [x] **306** Nur der Inhaber vergibt und entzieht Rollen. Maximal 16
  weitere Konten haben jeweils eine Rolle je Projekt. Ein Wechsel erfordert
  vorherigen Widerruf. Archivierung entfernt alle Rollen. Bei einem
  Streitfall bleibt nur der Widerruf möglich.

| Ausgang | Aktion | Berechtigung | Ergebnis |
|---|---|---|---|
| pending | activate | Inhaber | active |
| active | pause | Inhaber oder pauser | paused |
| paused | resume | Inhaber | active |
| active oder paused | dispute | reviewer | disputed |
| paused | archive | Inhaber | archived |

`Manage` veröffentlicht bis zu 32 Aktionen gemeinsam im SDK-Cache.
Ein Fehler verwirft den gesamten Stapel. Das optionale Feld `Actions`
liegt im bestehenden Schlüssel `projects` und im Genesis-Export.
Ohne Aktionen bleibt die vorherige Kodierung erhalten. Beim Laden prüft
der Store die Reihenfolge, ursprüngliche Claims und Locks, Berechtigungen
und den Abgleich mit der Registry. Die Tests setzen einen vertrauenswürdigen
Genesis-Ursprung voraus. Ein vollständig ersetztes Protokoll kann seinen
Ursprung nicht selbst beweisen.

Aus `chain/` prüft `go test -count=1 -v ./x/creator/store -run '^TestProject'`
Namenskollisionen zwischen zwei Creatorn, die genaue Wartefrist, Entzug nach Genesis-Reimport,
Streitsperre, Rollback und widersprüchliche Daten. Die Grenzwerte gelten
für den Versuch. Vor Aktivierung fehlen ein signierter Nachrichtenpfad,
eine Entscheidung über Streitfälle, Schlüsselwechsel sowie ein begrenzter
Aufwand für lange Historien.

## Einsprüche und Wechsel der Projektverwaltung (307, 309)

Im isolierten SDK-Store bleibt der ursprüngliche Creator Inhaber des
Slot-Claims. Für die Verwaltung eines gebundenen Projekts bezeichnet
„Inhaber“ in der Tabelle zu 304–306 das aktuelle Verwaltungskonto
(`Controller`). Bei der Bindung übernimmt der Creator diese Aufgabe.

### 307 · Einspruch zum Ursprungsslot

- [x] Ein außenstehendes Konto kann mit `object` für ein aktives oder
  pausiertes Projekt einen Einspruch hinterlegen. Der Store liest die
  Slot-ID aus dem Projekt und protokolliert Konto, Zeitpunkt und einen
  Belegverweis aus 64 kleinen Hexzeichen. Er prüft nur das Format.
- [x] Einreicher können ihren offenen Fall mit `withdraw` zurückziehen.
  Eine andere Person mit Prüfrolle kann ihn über `escalate` in den
  Streitstatus überführen. Das sperrt den Statuswechsel und verwirft
  eine ausstehende Nominierung. Der bisherige direkte Weg über `dispute`
  bleibt bestehen. Ein Einspruch allein sperrt das Projekt nicht.
- [x] `Store.Project` rekonstruiert die Fälle aus dem Aktionsprotokoll
  auch nach Genesis-Reimport. Archivierung kennzeichnet noch offene
  Fälle als archiviert. Sie entscheidet den Anspruch nicht.

Das Modell erlaubt einen Fall pro Konto und höchstens 64 pro Projekt
einschließlich zurückgezogener Fälle. Viele Konten könnten diese Plätze
belegen. Offene Aufgaben sind die unabhängige Schlichtung, der Schutz vor
Mehrfachidentitäten und Einsprüche zu Slots ohne gebundenes Projekt.
Ein abgewiesener Claim erzeugt wegen des Rollbacks keinen Eintrag.
Der Einspruch ist eine eigene Aktion.

### 309 · Wechsel des Verwaltungskontos

- [x] Das aktuelle Konto benennt mit `nominate` ein anderes Konto ohne
  Teamrolle oder offenen Einspruch. Es kann mit `cancel` zurückziehen.
  Nur das benannte Konto darf mit `accept` ab 24 Stunden und vor Ablauf
  von sieben Tagen übernehmen. Nach Ablauf ist vor einer neuen Nominierung
  ein Abbruch erforderlich. Die Fristen sind Testwerte in SDK-Blockzeit.
- [x] Die Annahme entfernt die bisherigen Teamrollen. Die neue Verwaltung
  kann das Projekt pausieren und archivieren. Der ursprüngliche Creator
  behält Claim, Lock, Vertragsidentität und die Wartefrist nach Archivierung.

Der Testaufbau liefert die Kontoidentität. Eine öffentliche signierte
SDK-Nachricht, Notfallwiederherstellung bei verlorenem Schlüssel und
Rotation des Wallet-Schlüssels selbst sind offen. Aus `chain/` prüfen
`go test ./x/creator/store -run 'TestClaimObjection|TestProjectKeyRotation' -count=1 -v`
die Übergänge und den Genesis-Reimport.

## Herkunft digitaler Werke im SDK-Test (311–318)

Ein aktives Projekt kann über `Store.Manage` die Aktion `publish`
einreichen. Der Testaufbau stellt das authentifizierte Konto bereit.
Zusätzlich prüft der Store die Signatur der aktuellen Projektverwaltung.
Ein Beispiel aus `TestAssetGraphAndReimport` ist die Veröffentlichung
einer Skizze, eines davon abgeleiteten Posters und einer zweiten
Posterrevision mit geändertem Lizenzhinweis. Die alte Erklärung bleibt
über ihre Revisions-ID abrufbar.

| Idee | Geprüftes Teilziel |
|---|---|
| Idee 311 | Bis zu acht sortierte, verschiedene Quellen müssen als frühere Revisionen im selben Projekt existieren. Dadurch kann keine Quelle auf eine spätere Revision zeigen. |
| Idee 312 | `Content` enthält Version 1, Algorithmus `sha256`, 64 kleine Hexzeichen, deklarierten Medientyp und Länge in Bytes. |
| Idee 313 | Jede Revision trägt einen Lizenzhinweis von höchstens 256 UTF-8-Bytes. Der Hinweis dokumentiert die Erklärung zum Einreichungszeitpunkt. |
| Idee 314 | Die Projektverwaltung signiert die Revision einschließlich der Angabe `SubmittedBy` zur einreichenden Person oder Organisation und des vollständigen Belegpakets. |
| Idee 315 | Optional beschreibt `Assistance` den menschlichen Anteil und bis zu acht Werkzeuge. Ein fehlender Eintrag lässt den KI-Einsatz offen. |
| Idee 316 | Die erste Revision hat Nummer 1 und keinen Vorgänger. Danach muss jede Nummer um eins steigen und `Previous` auf die aktuelle Revisions-ID zeigen. |
| Idee 317 | Optional signieren zwei bis acht verschiedene weitere Schlüssel jeweils die Revision und eine eigene Belegreferenz. Doppelte Schlüssel, die Projektverwaltung selbst und doppelte Belegreferenzen werden abgewiesen. |
| Idee 318 | Das Werkzeug `assetmedia` legt Dateien lokal unter ihrem SHA-256-Wert ab. Der SDK-Store enthält nur Metadaten, Verweise und Signaturen. |

### Dateien lokal prüfen

Aus `chain/` lässt sich mit einem temporären Verzeichnis das Speichern
und erneute Prüfen einer Datei ausprobieren. Ein erfolgreicher Vergleich
liefert Exit-Code 0. Das Beispiel lässt die Dateien für die Inspektion stehen.

```bash
DIR="$(mktemp -d)"
printf '%s' 'Inpinity Beispiel' > "$DIR/original.txt"
go run ./cmd/assetmedia put "$DIR" text/plain < "$DIR/original.txt" > "$DIR/content.json"
cat "$DIR/content.json"
go run ./cmd/assetmedia check "$DIR" < "$DIR/content.json"
```

Der Operator kontrolliert das Verzeichnis. Es muss Hardlinks unterstützen.
Der Prüfbefehl erwartet die unveränderte JSON-Kodierung von `put`.
Das Werkzeug akzeptiert Dateien von einem Byte bis einschließlich 1 GiB.
Bei gleichem Inhalt prüft es die vorhandene Datei. Eine beschädigte Kopie
bleibt erhalten und löst einen Fehler aus. Für eine unabhängige Prüfung
muss der erwartete Content-Datensatz aus einer vertrauenswürdigen
signierten Revision stammen. Lokale Verfügbarkeit und die Richtigkeit
des deklarierten Medientyps werden beim SDK-Replay nicht geprüft.

### Reproduktion und Grenzen

Die Revisions-ID ist SHA-256 über die Domäne
`inpinity.asset.revision.v1`, ein Nullbyte und das Go-JSON von
`Revision` in Deklarationsreihenfolge. Die signierten Angaben binden
Chain-ID, festgelegten Pyramid-Root, Projektname, Denom und Ursprungsslot.
Die Domänen für Belege und Veröffentlichung sind
`inpinity.asset.witness.v1` und `inpinity.asset.publish.v1`.
`Store.Project` rekonstruiert aus dem Aktionsprotokoll den letzten Stand
je Werk in `Heads` und alle Publikationen in `Revisions`.
Fehler verwerfen den gesamten Stapel. Das SDK prüft die Chain-ID beim
Speichern und Laden, auch beim Genesis-Import.

```bash
go test ./x/creator/store -run '^TestAsset' -count=1 -v
go test ./cmd/assetmedia -run '^TestExternalMedia$' -count=1 -v
```

Die Signaturen bestätigen Erklärungen der jeweiligen Schlüssel. Die
Identität einer Person, die Unabhängigkeit der Organisationen und die
Rechte am Werk bleiben extern zu prüfen. Keine privaten Informationen
in die dauerhaft gespeicherten Freitextfelder eintragen. Das Modell
verändert weder die Tokenmenge noch die Slot-Zuordnung. Vor einer
öffentlichen Freigabe fehlen unter anderem eine SDK-Nachricht, eine
Begrenzung der gesamten Replay-Kosten und überprüfte Archivverfügbarkeit.

## 061–070: Risikobeobachtung

Die bestehende Registry bleibt alleinige Modellquelle für Projektreservierungen.
`policy/risk.go` verarbeitet vorqualifizierte synthetische Gruppen- und
Marktdaten, zählt eindeutige historische Projekte im 24h-Fenster und
liefert Warn-/Review-Kandidaten. 90%-Preisverlust nur bei vergleichbarer
vorqualifizierter Evidenz; drei eindeutige Flags lösen Review aus, keine
Sperre. Gruppenauflösung, Preis-Orakel und unabhängiger Einspruch bleiben
offen. Keine Rechteänderung, kein Store-Upgrade.

071–079: bestehendes Assess und Registry-Projektgrenzen werden durch
isolierte Passport-Evidenz, Einspruch und Funding-Beobachtung ergänzt;
kein zweiter Registry-Store, keine produktiven Score-/Bonusrechte.
