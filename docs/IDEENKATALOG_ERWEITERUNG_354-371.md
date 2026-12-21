# INPinity Pyramid Chain — Architekturideen 354–371

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

- **Status:** ASSISTENTENVORSCHLÄGE — neu ergänzt am 17.12.2026
- **Geltung:** Ergänzt den bestehenden Ideenkatalog. Die Aufnahme allein bedeutet keine Konsensfreigabe. Die erreichten Teilziele stehen unten.
- **Ausgangspunkt:** Die vorhandenen Ideen 295–302 und 351–353 sowie die aktuelle Arbeit am Produktions-Genesis-Import/Export.
- **Leitplanke:** Jede Umsetzung benötigt eine konkrete Spezifikation, einen Risiko-/Threat-Review, reproduzierbare Tests und die ausdrückliche Freigabe des Projektinhabers. Die Vorschläge ändern keine bestehenden Genesis- oder Konsensregeln.

## 24. Produktions-Genesis und Reproduzierbarkeit

### 354. Production Genesis Round-Trip Gate
Ein automatisierter App-Integrationstest lädt die versionierten Produktionsartefakte, prüft Manifest und SHA-256, initialisiert `x/pyramid`, exportiert die Modul-Genesis und importiert den Export in eine zweite frische App-Instanz. Beide Exporte müssen dieselben kanonischen Pi-/Phi-Ziffern, Reihen-/Slot-Werte und denselben Genesis-Root ergeben.

**Nutzen:** Prüft den realen SDK-App-Pfad statt nur isolierter Keeper-Funktionen oder der kleinen DefaultGenesis.

**Grenze:** Ein erfolgreicher Test beweist weder Mehrknoten-Konsens noch AppHash-Gleichheit, Produktionsreife oder einen Freeze des aktuellen Draft-Merkle-Encodings.

### 355. Genesis Import Resource Budget
Genesis-Importe erhalten explizite Grenzen für komprimierte Bytes, erwartete unkomprimierte Länge, Dekompressionsarbeit und temporären Speicher. Tests verwenden absichtlich übergroße, abgeschnittene und fehlerhafte Archive.

**Nutzen:** Schützt Validatoren vor übermäßigem Ressourcenverbrauch durch fehlerhafte oder manipulierte Genesis-Dateien.

**Grenze:** Grenzwerte müssen aus realen Produktionsartefakten und Messungen abgeleitet werden. Alle Validatoren müssen dieselben deterministischen Eingaberegeln anwenden.

### 356. Genesis AppState Compatibility Matrix
Eine versionierte Testmatrix dokumentiert, welche App-Version, Modulversion, Genesis-Schema-Version und Protokollversion miteinander kompatibel sind. Unbekannte oder nicht unterstützte Kombinationen werden vor dem Start eindeutig abgelehnt.

**Nutzen:** Verhindert, dass Betreiber eine formal lesbare, aber semantisch inkompatible Genesis mit einer falschen Binärversion starten.

**Grenze:** Die Matrix ist zunächst ein Validierungs- und Release-Artefakt. Sie darf keine implizite Upgrade- oder Migrationsfreigabe erzeugen.

### 357. Genesis Failure-Injection Suite
Gezielte Fehler werden an den Grenzen zwischen Dekodierung, Validierung, Keeper-Schreibvorgängen, Modulinitialisierung und Export ausgelöst. Die Tests prüfen, ob fehlerhafte Eingaben abgelehnt werden und kein als gültig gemeldeter Teilzustand zurückbleibt.

**Nutzen:** Macht Fehlerpfade und die tatsächlichen Atomaritätsannahmen der SDK-Initialisierung sichtbar.

**Grenze:** Keine Transaktions- oder Rollback-Garantie behaupten, bevor die konkrete SDK-Store-/Context-Semantik für die gepinnte Version nachgewiesen wurde.

## 25. Determinismus, Wiederherstellung und Betrieb

### 358. Independent AppHash Reproducibility Harness
Zwei oder mehr unabhängige App-Instanzen erhalten dieselbe Genesis und dieselbe deterministische Block-/Transaktionsfolge. Der Harness vergleicht Höhe, AppHash und relevante Modulzustände nach jedem Commit und speichert die verwendeten Eingaben als reproduzierbare Test-Fixtures.

**Nutzen:** Erkennt nichtdeterministische Keeper-Logik, abweichende Serialisierung und Unterschiede zwischen unabhängigen Builds.

**Grenze:** Erst nach Festlegung der Block-zu-Slot-Semantik und der verwendeten Test-Transaktionen aussagekräftig. Gleiche AppHashes allein ersetzen keinen BFT- oder Netzwerk-Sicherheitstest.

### 359. Snapshot-to-Genesis Restore Verification
Ein Restore-Test startet aus einem gesicherten Snapshot, exportiert den Zustand und vergleicht die rekonstruierte Pyramid-Identität mit dem ursprünglichen Genesis-Commitment. Zusätzlich werden Snapshot-Herkunft, Höhe und Softwareversion protokolliert.

**Nutzen:** Trennt die Prüfung eines Genesis-Imports von der Prüfung einer späteren Zustandswiederherstellung.

**Grenze:** Snapshot-Integrität und historische Genesis-Identität sind verschiedene Aussagen. Ein Snapshot darf keinen neuen Genesis-Root autorisieren.

### 360. Cross-Platform Genesis Fixture Corpus
Ein unveränderlicher Fixture-Satz enthält kleine Testdaten, Grenzfälle und das vollständige Produktionsmanifest. Go- und Python-Implementierungen prüfen dieselben Eingaben auf identische Checksummen, kanonische Ziffernspannen und Root-Ausgaben.

**Nutzen:** Erkennt Unterschiede durch Plattform, Toolchain, Kompression oder Implementierungsänderungen frühzeitig.

**Grenze:** Die erwarteten Werte müssen unabhängig reviewt und versioniert werden. Solange Merkle Draft ist, bleiben diese Fixtures ausdrücklich Draft-Testvektoren.

### 361. Module Genesis Lifecycle Contract
Für jedes Chain-Modul wird ein einheitlicher Vertrag getestet: DefaultGenesis, ValidateGenesis, InitGenesis, ExportGenesis und erneutes InitGenesis. Fehlende, teilweise gespeicherte oder zusätzliche unbekannte Zustandsfelder werden bewusst geprüft.

**Nutzen:** Verhindert, dass Module einzeln funktionieren, aber im gemeinsamen App-Lifecycle inkonsistente Zustände erzeugen.

**Grenze:** Der Vertrag muss die tatsächlichen Cosmos-SDK-Schnittstellen und Modulversionen berücksichtigen; keine generische Abstraktion einführen, die SDK-Semantik verdeckt.

### 362. Genesis Build Provenance Report
Der Genesis-Generator erzeugt zusätzlich einen maschinenlesbaren Bericht mit Quell-Commit, Generator-Hash, Python-/Go-/Tool-Versionen, Eingabe- und Ausgabedateigrößen sowie allen Prüfsummen.

**Nutzen:** Erleichtert unabhängige Reproduktion und die Untersuchung von Abweichungen zwischen Betreiber-Builds.

**Grenze:** Der Bericht ist Provenienz, keine Wahrheitsinstanz. Signaturen oder Commit-Referenzen ersetzen nicht die Prüfung der eigentlichen Daten.

### 363. Consensus-Safe Diagnostics Boundary
Diagnose-, Monitoring- und Indexer-Komponenten erhalten eine dokumentierte Grenze zum Konsenspfad. Externe Daten, KI-Auswertungen, Preisfeeds und Indexer-Ergebnisse dürfen nicht unbemerkt in deterministische Keeper-Entscheidungen einfließen.

**Nutzen:** Schützt die Chain vor versehentlichen Abhängigkeiten von Netzwerkdiensten oder nichtdeterministischen Analysen.

**Grenze:** Jede spätere Ausnahme benötigt eine explizite Protokollspezifikation, verifizierbare Eingaben, Threat Model und Governance-Freigabe.

## Umsetzungsstand auf `main`

[Prüfumfang und Grenzen](GENESIS_COMPATIBILITY_MATRIX.md) · [CLI-Roundtrip](GENESIS_PRODUCTION_IMPORT.md)

- [x] **354** Zwei identische JSON-Exporte und jeweils 999.999 gespeicherte Ziffern pro Konstante.
- [x] **355** Begrenztes Einlesen und Größenprüfung vor Base64-Dekodierung, Spitzenverbrauch offen.
- [x] **356** Gemeinsame Versionsmatrix im lokalen Preflight, semantische Release-Freigabe offen.
- [x] **357** Fünf Schreibfehler, leerer Elternzustand, Wiederholung und Exportfehler.
- [x] **358** AppHashes, Bank-Supply, Root und Ablehnungscodes bis Höhe 110, unabhängige Builds offen.
- [x] **359** Abbild mit Herkunft und Versionskarte, Re-Export und zehn Folgeblöcken im App-Test.
- [x] **360** Gemeinsame Go- und Python-Testdaten, unabhängiger Plattformvergleich offen.
- [x] **361** Pyramid-Modul mit ungültiger Initialisierung, Wiederholung und stabilem Re-Export.
- [x] **362** Commit, Größen und SHA-256 der geprüften Dateien sowie Binary- und Genesis-Größe. Historische Generatorumgebung offen.
- [x] **363** TestKeeperDiagnosticsBoundary prüft direkte Imports in drei Keeper-Paketen. Indirekte Datenflüsse bleiben offen.
- [x] **364** Params nach Nachricht und Re-Import sowie fünf Pyramid-Felder. Gemeinsame Registry offen.
- [x] **365** TestModelAShiftedRowEdges prüft Modell A isoliert. ADR-0003 bleibt offen.
- [x] **366** Go/Python-Vektoren und Ablehnung von Versions- und Pfadfehlern. Kein Freeze.
- [x] **367** TestAuthorityLifecycle prüft fehlenden Schlüssel nach Ablehnung und Schreiben durch konfigurierte Authority. Fachliche Params offen.
- [x] **368** Bank-Summen pro Denom vor gentx und separater Laufzeitabgleich. INPI-Präzision und Emission offen.
- [x] **369** Creator V1 und V2 nach LevelDB-Neustart mit Commit-ID und Export geprüft. Weitere Module offen.
- [x] **370** test_bound_proof_response bindet den Pfad an die erwartete Anfrage. Keine authentisierte Blockhöhe.
- [x] **371** Fingerprint umfasst Bank-Summen, Größen und kompilierte Versionen. Freigabeliste offen.
- **364 — TEILWEISE / FOKUS- UND GESAMTTESTS LOKAL BESTANDEN:** `chain/x/pyramid/keeper/genesis_test.go` prüft alle fünf erforderlichen gespeicherten Genesis-Felder jeweils auf fehlenden Eintrag und nachträgliche Beschädigung. Der Projektinhaber hat alle zehn Fälle, die vollständige Go-Suite und `go vet ./...` lokal erfolgreich ausgeführt. GitHub Actions für Commit `a090574` waren erfolgreich. Ein allgemeiner modulübergreifender Invariant-Harness sowie Runtime-Invarianten nach beliebigen Nachrichten bleiben offen.
- **367 — TEILWEISE / AUTHORITY-HÄRTUNG LOKAL BESTANDEN:** `Keeper.GetAuthority()` gibt eine defensive Kopie statt des internen Byte-Slices zurück. Die Tests für eine gültige, aber nicht autorisierte Adresse, unveränderten Params-State und Mutation der zurückgegebenen Authority-Bytes bestanden lokal; vollständige Go-Suite und `go vet ./...` ebenfalls. GitHub Actions für `a090574` waren erfolgreich. `x/chain/types.Params` ist derzeit leer; fachliche Parametergrenzen und Governance-Änderungsregeln sind daher weiterhin offen.

## Vorgeschlagene Reihenfolge

1. **364:** den Invariant-Harness auf `x/chain` und weitere eigene Module ausweiten; Runtime-Invarianten nur mit klarer SDK-Store-Semantik.
2. **367:** fachliche Params-Regeln erst definieren, wenn das Modul tatsächlich Parameter besitzt.
3. **365/366:** Drafts unabhängig prüfen und Projektentscheidung einholen; bis dahin keine konsensrelevante Transition oder Merkle-Änderung.
4. **355/357:** adversariale Genesis-Validierungs- und Ressourcenbudgettests vervollständigen; keine unbelegte Rollback-Garantie behaupten.
4. **356/361:** Kompatibilitätsmatrix und Modul-Genesis-Lifecycle-Vertrag aus den tatsächlich verwendeten SDK-Schnittstellen ableiten und testen.
5. **354/358/359:** Node-Level-Produktions-Genesis, unabhängige AppHash-Reproduzierbarkeit und Snapshot-Restore getrennt nachweisen.
6. **360/362/363:** Cross-Platform-Fixtures, Provenienzbericht und Diagnosegrenze als Release-/Architekturarbeit fortführen.
7. **352:** Batch-Proofs erst nach unabhängigem Merkle-Review und formellem Freeze angehen.

Alle Nummern 354–371 sind neue Assistentenvorschläge. Sie sind weder vom Projektinhaber bestätigt noch automatisch in den v1.0-Umfang aufgenommen.


## 26. Zusätzliche Chain-Protokollideen (neue Assistentenvorschläge)

Die folgenden Ideen sind bewusst als **ASSISTENTENVORSCHLAG / OFFEN** markiert. Sie sind keine vom Projektinhaber bestätigten Anforderungen und ändern keine bestehende Konsensregel.

### 364. Module State Invariant Registry
Jedes eigene Modul definiert eine explizite Liste seiner dauerhaften Zustandsinvarianten. Für `x/pyramid` gehören dazu unter anderem die Vollständigkeit der fünf gespeicherten Genesis-Felder, gültige Slot-/Reihen-Dimensionen und die Übereinstimmung des gespeicherten Roots mit den kanonischen Daten. Für `x/chain` werden Parametergrenzen und Authority-Regeln festgehalten. Ein gemeinsamer Test-Harness führt die Invarianten nach Genesis-Import, Nachrichten und Export aus.

**Nutzen:** Fehlerhafte Zustände werden nicht erst beim späteren Export oder durch einen externen Indexer entdeckt.

**Grenze:** Invarianten müssen deterministisch, begrenzt und auf allen Validatoren identisch sein. Teure Voll-Daten-Neuberechnungen gehören nicht ungeprüft in jeden Block.

### 365. Block-to-Slot Consensus ADR and Transition Tests
Vor jeder Implementierung wird die offene Zuordnung zwischen CometBFT-Blockhöhe und Pyramid-Slot in einer ADR entschieden. Die ADR muss Genesis-Höhe, ersten gültigen Slot, Re-Start, leere Blöcke, mehrere Transaktionen pro Block, Reorg-/Fork-Semantik und Überlauf behandeln. Erst danach folgen reine Übergangsfunktionen und Grenztests.

**Nutzen:** Verhindert, dass eine scheinbar einfache Zählerlogik später die gesamte Pyramiden-Geometrie oder AppHash-Historie verändert.

**Grenze:** Keine Zuordnung wird durch diesen Vorschlag vorweggenommen. Insbesondere ist weder 1 Block = 1 Slot noch 1 Transaktion = 1 Slot beschlossen.

### 366. Versioned Merkle Commitment and Domain Separation
Das Merkle-Format erhält vor einem Freeze eine formale Spezifikation für Leaf-Encoding, interne Knoten, Domain-Separation, Integer-Endianness, Längenpräfixe, leere Werte, Root-Version und Fehlerverhalten. Testvektoren werden unabhängig in Go und Python erzeugt und gegengeprüft.

**Nutzen:** Verhindert Mehrdeutigkeiten, Cross-Protocol-Kollisionen und spätere inkompatible Root-Interpretationen.

**Grenze:** Das aktuelle Encoding bleibt DRAFT. Diese Idee ist keine Freigabe zum Ändern oder Einfrieren des bestehenden Root-Formats.

### 367. Module Authority and Parameter Change Policy
Für jedes veränderbare Modul wird eine Authority-Matrix erstellt: welche Parameter existieren, wer Änderungen autorisieren darf, welche Wertebereiche gelten, ob Änderungen sofort oder zeitverzögert wirksam werden und welche Ereignisse protokolliert werden. Für `x/chain` wird insbesondere der vorhandene Params-/MsgUpdateParams-Pfad gegen die tatsächliche Keeper-Authority geprüft.

**Nutzen:** Verhindert unklare Admin-Rechte und spätere Governance-Überraschungen.

**Grenze:** Keine neue Governance-Macht, Parameteränderung oder Authority-Adresse wird mit dieser Idee genehmigt.

### 368. Native Denomination and Supply Invariant Gate
Bank-, Staking-, Fee-, Mint- und spätere INPI-Modulzustände erhalten gemeinsame Genesis- und Laufzeitprüfungen für Denomination, Dezimalpräzision, Gesamt-Supply, Mint-Grenzen und Rundungsreste. Vor Implementierung müssen die im Repository vorhandenen Tokenomics-Angaben auf Widersprüche geprüft und durch den Projektinhaber festgelegt werden.

**Nutzen:** Verhindert, dass einzelne Module korrekte Werte führen, während die Gesamtökonomie inkonsistent wird.

**Grenze:** Der aktuelle Scaffold verwendet laut `chain/app/config.go` noch `stake` als Bond-Denomination. Eine Umstellung auf `uinpi`, Supply-Cap oder Dezimalpräzision darf erst nach Abgleich der maßgeblichen Spezifikation erfolgen.

### 369. Module State Schema and Migration Test Harness
- [x] [Creator-Store nachträglich hinzufügen und App erneut laden](APP_RECOVERY_V1.md).

Für jedes eigene Modul werden gespeicherte State-Felder, Collections-Schlüssel, Codierung und Modul-ConsensusVersion inventarisiert. Bei jeder schema- oder konsensrelevanten Änderung muss ein Test den alten Zustand laden, die Migration ausführen, den neuen Zustand validieren und Export/Re-Import prüfen. Nicht unterstützte Versionssprünge werden explizit abgelehnt.

**Nutzen:** Macht zukünftige Upgrades reproduzierbar und reduziert das Risiko verlorener oder falsch interpretierter Validatorzustände.

**Grenze:** Der aktuelle Stand besitzt damit noch keinen freigegebenen Upgrade-Pfad. Migrationen werden erst für konkrete alte/neue Versionen implementiert.

### 370. Verifiable Query and Proof Contract
Read-only Queries werden in zwei Ebenen getrennt: komfortable Informationsabfragen und kryptografisch verifizierbare Proof-Antworten. Für jede Proof-Query werden Commitment-Version, Schlüssel-/Wert-Encoding, Höhe, Proof-Typ und Client-Verifikation spezifiziert. Fehlerhafte, veraltete oder nicht unterstützte Proof-Versionen müssen eindeutig erkennbar sein.

**Nutzen:** Ermöglicht unabhängigen Clients, Pyramid-Aussagen zu prüfen, ohne einem zentralen API-Server vertrauen zu müssen.

**Grenze:** Die vorhandene GenesisInfo-Query ist kein Proof-Service. Ein Proof-Format darf erst nach Merkle-Spezifikation und unabhängigem Review eingeführt werden.

### 371. Validator Genesis Preflight and Reproducible Release Manifest

- [x] [Lokaler Vergleich](IDEENKATALOG_ERWEITERUNG_351-353.md) von Binary, kompilierten Modulversionen und ursprünglicher SDK-Genesis. Produktionsfreigabe offen.

Ein Offline-Preflight prüft vor Node-Start die Chain-ID, App-Binärversion, Modul-Version-Map, Genesis-Schema-Versionen, Modul-Genesis-Validierung, Artefakt-Hashes und freigegebene Protokollversionen. Das Ergebnis wird als maschinenlesbarer Bericht zusammen mit dem Release-Manifest gespeichert.

**Nutzen:** Betreiber erkennen inkompatible Genesis-/Binary-Kombinationen vor dem Start und können denselben Prüfbericht reproduzieren.

**Grenze:** Der Preflight darf keine Netzwerkanfrage und keine nichtdeterministische externe Abhängigkeit benötigen. Ein grüner Preflight ersetzt keinen Node-, Snapshot- oder Konsenstest.


- **365 — DRAFT ERSTELLT:** `docs/ADR-0003-BLOCK-TO-SLOT.md` dokumentiert die vier zu prüfenden Modelle und die Pflichtfragen zu Initialhöhe, leeren Blöcken, Transaktionsfehlern, Restart, Forks, Upgrade und Überlauf. Keine Zuordnung ist beschlossen; keine Transition wurde implementiert.
- **366 — DRAFT-AUDIT ERSTELLT:** `docs/MERKLE_ENCODING_AUDIT.md` dokumentiert die aktuellen 34-/19-/84-Byte-Preimages, Domain-Versionierung, Root-Descriptor-Lücke und Freeze-Gates. Gemeinsame Go-/Python-Testvektoren für Padding, Internal-Node-Reihenfolge und Genesis-Leaf/Root wurden ergänzt; Der Go-Workflow vergleicht die Proof-Vektoren mit Python. Das bestehende Encoding und der Root bleiben unverändert und NOT FROZEN.

## Prüfgrenzen für 362–371

Die Haken gelten für die genannten Tests. Für 365 bleiben Modellwahl und Aktivierung offen. Der Offline-Test verschiebt beide Ränder aller 1.000 Reihen bis direkt vor die maximale uint64-Höhe.

| Pfad | Regel | Offene Grenze |
|---|---|---|
| Keeper von chain, pyramid und ai | Der Go-Test liest die direkten Imports aller Go-Quelldateien außer Tests und sperrt net, os, Zufall, Prometheus, OpenTelemetry und die externe AI-Engine. | Wrapper und indirekte Imports brauchen Review. Monitoring, Preise und Indexer bleiben außerhalb der Zustandsentscheidung. |
| x/chain | Die konfigurierte Authority darf Params im Nachrichtenkontext unmittelbar setzen. Im Test ist das das Governance-Modulkonto. Der Handler emittiert kein eigenes Änderungsereignis. | Params hat noch keine fachlichen Felder. Signatur und Governance-Verfahren liegen außerhalb dieses Keeper-Tests. |
| Creator | Nach dem Import von V1 oder V2 und dem Schließen der Datenbank muss der Export bytegleich bleiben. Ein zweiter Import muss scheitern. | Isolierter SDK-Store. |
| Bank | Vor den Genesis-Transaktionen zählt der Preflight positive ganzzahlige Beträge pro Denom bis 256 Bit. Er verwirft doppelte Adressen und doppelte Denoms pro Liste. | Bei fehlender oder leerer Supply kennzeichnet `bank.declared=false` die abgeleiteten Summen. Keine neue INPI-Regel. |

Der Release-Bericht ergänzt `source.files_bytes`, `binary_bytes`, `genesis_bytes` und `bank`. Diese Felder ändern den Fingerprint. Betreiber müssen den neuen Referenzwert unabhängig prüfen. Python bezeichnet die Inspektion, Go das kompilierte Binary. Die historische Umgebung des Generators bleibt unbekannt.

`chain/scripts/slot_response.py` prüft mit `verify_response(origin, height, row, position, reply)` den Entwurf `inpinity.slot-proof.draft.v1`. Der Client gibt Netzwerk, Root, Slotzahl, Höhe und Koordinaten vor. Die Antwort enthält genau `schema, network, height, root, slots, version, row, position, pi, phi, siblings`. Version 1 verwendet die bestehenden Leaf- und Knotenregeln aus [dem Encoding-Audit](MERKLE_ENCODING_AUDIT.md). Geschwister stehen als kleine Hexzeichen vom Blatt zur Wurzel. Die Links-Rechts-Reihenfolge folgt dem nullbasierten Index. Informationsantworten ohne Pfad werden abgelehnt. Der statische Root belegt die Ziffern am Slot. Eine umetikettierte Höhe kann er nicht erkennen. Ein authentisierter Header und ein Zustandsbeweis bleiben offen.

## Priorisierung der neuen Vorschläge

1. **364 — State Invariants:** als nächster sinnvoller Code-/Testblock nach Bestätigung des Lifecycle-Tests.
2. **367 — Authority/Params:** parallel als gezielte Bestandsaufnahme, bevor Governance- oder Admin-Funktionen erweitert werden.
3. **365 und 366 — Konsensentscheidungen:** Spezifikation und unabhängiges Review vor jeder Implementierung.
4. **369 — Migrationen** im [Creator-Testformat](CREATOR_REGISTRY_MODEL_V1.md) von V1 nach V2 geprüft. SDK-Upgrade im App-Test geprüft. Modulübergreifende Abdeckung und Freigabe bleiben offen.
5. **368 und 370 — Ökonomie und Proofs:** erst nach Klärung der maßgeblichen Tokenomics und des Merkle-Formats.
6. **371 — Release-Preflight:** nach Festlegung der App-Binary-Version und Kompatibilitätsmatrix.
