# INPinity Pyramid — Genesis- und Modul-Kompatibilitätsmatrix

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** ASSISTENTENVORSCHLAG / technische Bestandsaufnahme
- **Stand:** 17.12.2026
- **Branch:** `main`
- **Geltungsbereich:** ausschließlich der vorhandene Quellbaum unter `chain/`
- **Zugehörige Ideen:** 356 (Genesis AppState Compatibility Matrix), 361 (Module Genesis Lifecycle Contract)
- **Wichtig:** Dieses Dokument friert weder das Merkle-Format noch eine Konsensregel ein. Es ist keine Upgrade-Freigabe.

## 1. Gepinnte technische Basis

| Komponente | Im Repository deklarierter Stand | Bedeutung |
|---|---|---|
| Go | `go 1.26.11` in `chain/go.mod` | Modul-Toolchain-Anforderung |
| Cosmos SDK | `v0.55.2` | App- und Modul-Lifecycle-API |
| CometBFT | `v0.40.1` | Konsens-/ABCI-Abhängigkeit |
| IBC-Go | `v11.2.0` | Abhängigkeit; allein kein Nachweis aktiver IBC-Verbindungen |
| Collections | `v1.4.0` | Keeper-State-Schema |
| App-Name | `chain` | `app.Name` |
| App-Binary-Version | nicht als verbindliche semantische Release-Version festgelegt | muss für Releases separat festgelegt werden |

Änderungen an diesen Versionen benötigen einen eigenen Dependency-/Upgrade-Review und einen vollständigen Testlauf. Die Versionsangaben sind aus `chain/go.mod` und `chain/app/app.go` abgeleitet; sie sind keine Aussage über eine veröffentlichte Produktions-Binärdatei.

## 2. Modul-Kompatibilität

| Modul | Modulname / Store-Key | ConsensusVersion | Genesis-Schema | Status |
|---|---|---:|---|---|
| Pyramid | `pyramid` | 1 | Protobuf `GenesisState.schema_version = 1` | Genesis validiert; Produktions-App-Round-Trip lokal getestet |
| Chain | `chain` | 1 | `GenesisState.Params`; kein separates SchemaVersion-Feld | SDK-Lifecycle vorhanden; generisches Scaffold weiterhin integriert |

**Wichtige Unterscheidung:** `ConsensusVersion` ist die SDK-Modulversionsnummer für Upgrade-/Migrationsverwaltung. Sie ist nicht dasselbe wie die Pyramid-Genesis-Schema-Version und auch nicht die App-Binärversion. Eine künftige Block-/Slot-Regelversion ist eine weitere, eigenständige Protokollversion und darf nicht stillschweigend mit einer dieser drei Versionsdomänen gleichgesetzt werden (Architekturprinzip 391).

## 3. Tatsächlicher Genesis-Lifecycle-Vertrag

Für die derzeit in der App registrierten Module `chain` und `pyramid` wird folgender Vertrag geprüft:

1. Das Modul ist im App-Module-Manager registriert.
2. `DefaultGenesis` des Moduls entspricht dem Eintrag in `App.DefaultGenesis()`.
3. `ValidateGenesis` akzeptiert den jeweiligen Default-Genesis-Eintrag.
4. `ConsensusVersion` ist explizit größer als null und entspricht dem Versionseintrag des App-Module-Managers.
5. Der gemeinsame App-Module-Manager initialisiert die Projektmodule `chain` und `pyramid` aus der DefaultGenesis und exportiert beide Zustände.
6. Beide exportierten Modul-Genesis-Payloads werden in eine zweite frische App-Instanz importiert und erneut exportiert; die JSON-Zustände müssen stabil bleiben.
7. Die exportierten Payloads müssen erneut durch die jeweilige Modul-Genesis-Validierung akzeptiert werden.

Automatisierte Abdeckung: `chain/app/module_genesis_compatibility_test.go`, `chain/app/pyramid_genesis_test.go` und `chain/app/pyramid_production_genesis_test.go`.

**Abgrenzung:** Der Test deckt die beiden eigenen Module im echten App-Module-Manager ab. Er beweist weder einen Node-Neustart noch Snapshot-Restore, Fehler-Rollback bei Store-Schreibfehlern oder unabhängige AppHash-Gleichheit.

## 4. Nicht behauptete Kompatibilitäten

Folgende Punkte bleiben ausdrücklich offen:

- Es existiert noch keine freigegebene semantische App-Binärversion-/Genesis-Kompatibilitätsmatrix für Betreiber.
- Es gibt keine freigegebene Migration zwischen verschiedenen Pyramid-Genesis-Schema-Versionen.
- Das Merkle-Encoding bleibt DRAFT und ist nicht durch diese Tests eingefroren.
- Block-zu-Slot-Semantik ist nicht beschlossen (DEC-002 OPEN). Die Leitlinien 385–391 sind angenommen, aber es gibt noch keine aktive Block-/Slot-Regelversion, keinen Cursor und keine Upgrade-Aktivierungshöhe.
- App-Level-Round-Trip-Tests beweisen keinen Node-Level-Export/Import, keine Blockproduktion, keinen Snapshot-Restore und keine unabhängige AppHash-Gleichheit.
- Die aktuelle Modulversionsnummer 1 bedeutet nicht, dass eine künftige State-Migration bereits implementiert ist.

## 5. Release-Gate-Vorschlag (nicht freigegeben)

Vor einem öffentlichen Genesis-Release sollte jedes Release-Artefakt mindestens enthalten:

- Git-Commit und unveränderliche App-Binärversion;
- Go-, Cosmos-SDK-, CometBFT- und IBC-Go-Version;
- Modul-Version-Map;
- Pyramid-Genesis-Schema-Version;
- Manifest- und Artefakt-SHA-256;
- Genesis-Merkle-Root mit explizitem Status `DRAFT` oder später freigegebener Protokollversion;
- Ergebnisse der Clean-Build-, Genesis-Lifecycle-, Node-Restore- und Reproduzierbarkeitstests.

Dieser Vorschlag wird erst nach Review und ausdrücklicher Freigabe zum verbindlichen Release-Gate.

## 6. Lokales Testprofil und Fehlergrenzen für 354–361

Die gemeinsame Datei `chain/app/testdata/genesis_contract_v1.json` enthält
das Produktionsmanifest und drei kleine Draft-Vektoren. Go und Python
prüfen dieselben Root- und SHA-256-Werte. Bei vier Slots führen drei
gespeicherte oder vier transportierte Nachkommastellen zum selben Root.
Neun Slots prüfen zusätzlich eine nicht volle Baumebene.

| Comet-Blockprotokoll | App-Protokoll in der Genesis | Pyramid-Modul | Genesis-Schema |
|---:|---:|---:|---:|
| 11 | 0 | 1 | 1 |

Das Offline-Werkzeug `release_check.py` liest die Blockprotokollversion
aus dem Binary, die Pyramid-Version aus dessen Modulkarte und die
App-Protokollversion aus der Genesis. Ein fehlender App-Wert entspricht
dem SDK-Standard 0. Abweichende Kombinationen und widersprüchliche
Versionsangaben brechen die Prüfung ab. Die semantische Release-Version
und ein Upgrade benötigen weiterhin eine separate Freigabe.

Der Preflight liest maximal 64 MiB plus ein Kontrollbyte. Vor der
Base64-Dekodierung prüft er die erwartete Länge für jedes Archiv.
Die Git-Artefakte haben 470.460 bzw. 470.457 komprimierte Bytes.
Die zusätzliche Obergrenze von einer Million komprimierten Bytes pro
Archiv gilt nur für dieses Offline-Profil. Der SDK-Validator behält
seine bestehenden Grenzen. Eine Messung des Spitzenverbrauchs steht aus.

### Schreibfehler und Wiederholung

`TestGenesisFaultBoundaries` unterbricht jeden der fünf Schreibschritte
einzeln. Die Modulinitialisierung arbeitet in einem SDK-Cache und
übernimmt ihn erst nach erfolgreichem Keeper-Aufruf. Bei einem Fehler
muss der Elternzustand leer bleiben. Danach muss die Initialisierung
im selben Kontext funktionieren. Der Test prüft auch fehlerhaftes JSON,
leere Daten, einen Lesefehler beim Export und einen zweiten Init-Versuch.
Der Schutz gilt für diesen Modulpfad bis zum Übernehmen des Cache.
Ein Prozessabbruch beim Schreiben in die Datenbank, ein direkter
Keeper-Aufruf und andere Module liegen außerhalb dieser Aussage.

### Replay und Restore

Zwei Apps verwenden innerhalb eines Testlaufs dieselbe erzeugte Genesis.
Die feste Folge enthält auf Höhe 3, 99, 101 und 110 jeweils das ungültige
Transaktionsbyte `ff`. Der Test vergleicht Ablehnungscodes, AppHashes und
die Pyramid-Root und prüft nach jedem Commit die Bank-Supply.
Das Protokoll zum Datenbankabbild auf Höhe 100 enthält die Chain-ID,
Go-Version, Pyramid-Version, den Hash der Genesis-Nutzdaten, den
Abbildhash und den AppHash. Eine dritte App öffnet das Abbild, prüft die
Versionskarte, exportiert die Pyramid-Identität und folgt bis Höhe 110.
Die SDK-Testkonten können zwischen Läufen wechseln. Ein fixer AppHash
über verschiedene Builds und ein produktiver State-Sync bleiben offen.

Vom Verzeichnis `chain/` aus lassen sich die Nachweise wiederholen.

```bash
python3 -B -m unittest discover -s scripts -p test_release_check.py -v
GOMAXPROCS=2 go test ./x/pyramid/module ./app -count=1 -v \
  -run 'TestGenesisFaultBoundaries|TestGenesisContractCorpus|TestAppProductionGenesisImportExportRoundTrip|TestPyramidRecoveryAndIndependentReplay|TestAppModuleGenesisCompatibilityContract'
```

Der [Go-CI-Lauf für 23f8c41](https://github.com/Xpective/inpinity-pyramid/actions/runs/50787312381)
bestand einschließlich Versionsprüfung, Genesis-Tests und vollständigem
Restore der temporären Testchain.
