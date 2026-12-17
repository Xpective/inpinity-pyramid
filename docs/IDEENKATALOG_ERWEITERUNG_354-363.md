# INPinity Pyramid Chain — Architekturideen 354–363

- **Status:** ASSISTENTENVORSCHLÄGE — neu ergänzt am 17.12.2026
- **Geltung:** Ergänzt den bestehenden Ideenkatalog. Keine Idee ist damit vom Projektinhaber beschlossen, implementiert oder Teil des v1.0-Konsenses.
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

## Umsetzungsstand auf `main` (17.12.2026)

- **354 — TEILWEISE / APP-TEST BESTANDEN:** Der App-Integrationstest für Produktionsartefakte ist implementiert. Einzeltest und vollständiger Go-Testlauf wurden lokal bestanden; GitHub Actions für den korrigierten `main`-Commit `8743df45` waren erfolgreich. Dies ist kein Nachweis für Node-Level-Export/Import, 100 Blöcke, Neustart/Restore oder unabhängige AppHash-Gleichheit.
- **355 — TEILWEISE IMPLEMENTIERT:** Die Genesis-Validierung begrenzt komprimierte Eingaben und unkomprimierte Ziffernfolgen und dekomprimiert mit einer erwartungsgebundenen Obergrenze. Zusätzliche Grenzfalltests werden ergänzt; gemessene Betriebsbudgets und vollständige Ressourcenprofilierung bleiben offen.
- **357 — TEILWEISE ABGEDECKT:** Tests prüfen unter anderem ungültige Eingaben vor Keeper-Initialisierung, beschädigte/abgeschnittene gzip-Daten und partielle gespeicherte Genesis-Zustände. Gezielte Fehler-Injektion in Store-Schreibvorgänge und ein nachgewiesener SDK-Transaktions-/Rollback-Vertrag sind nicht implementiert.
- **356 — TEILWEISE / TEST UND MATRIX ANGELEGT:** `chain/app/module_genesis_compatibility_test.go` prüft Registrierung, DefaultGenesis-Übereinstimmung, ValidateGenesis und die Übereinstimmung von ConsensusVersion mit der App-Version-Map für `x/chain` und `x/pyramid`. `docs/GENESIS_COMPATIBILITY_MATRIX.md` dokumentiert die aktuell belegten Versionen und ausdrücklich nicht belegte Kompatibilitäten. Betreiber-Binärversionen und echte Upgrade-Migrationspfade bleiben offen.
- **361 — TEILWEISE / ERSTER APP-VERTRAG:** Der neue Test sichert die gemeinsame Default-/Validate-/Versionsoberfläche beider registrierter Module. Vollständiger Init/Export/Re-Init-Vertrag für jedes Modul, Fehler-Injektion und Snapshot-Restore bleiben offen.
- **358–360, 362–363 — OFFEN:** Keine Implementierungsfreigabe aus der Aufnahme in diesen Katalog ableiten.

## Vorgeschlagene Reihenfolge

1. **355/357:** adversariale Genesis-Validierungs- und Ressourcenbudgettests vervollständigen; keine unbelegte Rollback-Garantie behaupten.
2. **356/361:** Kompatibilitätsmatrix und Modul-Genesis-Lifecycle-Vertrag aus den tatsächlich verwendeten SDK-Schnittstellen ableiten und testen.
3. **354/358/359:** Node-Level-Produktions-Genesis, unabhängige AppHash-Reproduzierbarkeit und Snapshot-Restore getrennt nachweisen.
4. **360/362/363:** Cross-Platform-Fixtures, Provenienzbericht und Diagnosegrenze als Release-/Architekturarbeit fortführen.
5. **352:** Batch-Proofs erst nach unabhängigem Merkle-Review und formellem Freeze angehen.

Alle Nummern 354–363 sind neue Assistentenvorschläge. Sie sind weder vom Projektinhaber bestätigt noch automatisch in den v1.0-Umfang aufgenommen.
