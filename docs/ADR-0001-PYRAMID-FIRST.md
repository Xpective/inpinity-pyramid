# ADR-0001: PYRAMID-FIRST — die Pyramide als Fundament der Chain

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** Accepted — Architekturentscheidung durch den Projektinhaber bestätigt
- **Datum:** 2026-12-16
- **Geltungsbereich:** Gesamtarchitektur von INPinity Pyramid Chain
- **Implementierungsstatus (Abgleich 2026-12-17):** `x/pyramid` ist inzwischen als Cosmos-SDK-Modul in `chain/` versioniert und in die App integriert. Diese ADR friert die Pyramid-first-Architektur ein, nicht offene Wire-Formate oder Implementierungsdetails.

## 1. Kontext

INPinity Pyramid verwendet eine Pi-/Phi-basierte Pyramide mit 1.000.000 Genesis-Slots in den Reihen 1 bis 1.000. Die Pyramide ist nicht nur eine Visualisierung, ein NFT-Verzeichnis oder ein optionales Anwendungsmodul. Sie definiert die kanonische Identität und den grundlegenden Zustandsraum, auf den spätere Chain-Funktionen Bezug nehmen.

Historischer Kontext zum Entscheidungsdatum: Zu diesem Zeitpunkt existierte zunächst eine Geometriebibliothek im lokalen Scaffold. **Dieser Absatz beschreibt nicht den aktuellen Repository-Stand.** Der Cosmos-SDK-Anwendungsquellbaum liegt inzwischen versioniert unter `chain/`; `x/pyramid` ist in die App integriert. Das generische `x/chain`-Beispielmodul besteht weiterhin und wird erst nach abgeschlossener Abhängigkeitsprüfung abgelöst.

## 2. Entscheidung

INPinity Pyramid folgt verbindlich der **Pyramid-first-Architektur**:

1. Die Pyramide ist das kanonische Identitäts- und Zustandsfundament der Blockchain.
2. **x/pyramid** wird das erste und grundlegende Custom-Modul. Es wird vor Tokenökonomie, Creator-Funktionen und Recovery-Erweiterungen implementiert.
3. Das Genesis Creation Manifest definiert die ursprüngliche Pyramide. Der kanonische **genesis_slot_root** ist unveränderlich und muss im initialisierten Pyramid-State gespeichert sein, damit er durch den App-State-Commitment-Mechanismus und damit den AppHash gebunden wird.
4. Alle späteren Domänenobjekte — etwa Creator-Zuordnungen, Proof-of-Origin-Datensätze, Achsen-Anker, Reputation und Recovery-Referenzen — müssen auf eine kanonische Slot-Identität verweisen.
5. Die vier wirtschaftlichen Entscheidungen zu Vesting und Achsenrechten gehören nicht in x/pyramid. Sie bleiben OPEN und werden später in einer getrennten Creator-/Claim-Spezifikation und gegebenenfalls in **x/creator** behandelt.
6. Es wird keine Tokenökonomie implementiert, bevor x/pyramid als Cosmos-SDK-Modul integriert, getestet und lokal in einer Chain ausgeführt wurde.
7. Das generische **x/chain**-Beispielmodul wird als Zielarchitektur durch x/pyramid ersetzt. Es wird jedoch nicht gelöscht, bevor x/pyramid integriert ist, die App kompiliert, Genesis-/Export-/Import-Tests bestehen und alle Abhängigkeiten des Beispielmoduls geprüft wurden.

## 3. Unveränderliche Genesis-Identität

Die v1.0-Genesis umfasst exakt 1.000.000 Slots in 1.000 vollständigen Reihen:

- Reihe n enthält 2n−1 Positionen.
- Die Summe der Positionen bis einschließlich Reihe n ist n².
- Reihe 1 enthält (1,1) mit Pi=3 und Phi=1.
- Reihen 2 bis 1.000 verwenden die festgelegten Pi-/Phi-Dezimalfolgen.
- Der globale, nullbasierte Merkle-Leaf-Index lautet:

  **leaf_index = (row − 1)² + (position − 1)**

- Der nullbasierte Dezimalziffernindex für Reihen ab 2 lautet:

  **digit_index = (row − 1)² + position − 2**

Der globale Leaf-Index und der Dezimalziffernindex sind unterschiedliche Indizes und dürfen nicht verwechselt werden.

Die kanonische Leaf-Kodierung, Domain-Separation, Padding-Regeln und Baumstruktur sind in **docs/RECOVERY_PROTOCOL.md** beschrieben. Diese Recovery-Spezifikation bleibt Draft — NOT FROZEN. Die Architekturentscheidung übernimmt keine offenen Kodierungsdetails stillschweigend in einen Produktionsstandard.

## 4. AppHash-Bindung und Datenverfügbarkeit

Der initialisierte Pyramid-State MUSS den kanonischen Genesis-Root und die dafür erforderlichen versionierten Manifest-Parameter enthalten. Ein Root, der nur in einer Datei, einem Explorer oder einem externen Indexer liegt, ist nicht ausreichend.

Die Datenhaltungsentscheidung wurde nach dieser ADR durch **ADR-0002 — Kanonische Genesis-Datenhaltung für x/pyramid** geschlossen (Status: Accepted, 2026-12-16):

- Genesis transportiert gzip-komprimierte Pi-/Phi-Ziffernfolgen samt Längen, SHA-256-Werten und erwartetem Genesis-Root.
- Nach begrenzter Dekompression und vollständiger Validierung speichert der initiale x/pyramid-State die kanonischen, unkomprimierten Ziffernbytes, den unveränderlichen `genesis_slot_root` und die erforderlichen Metadaten.
- Gzip-Transportbytes sind nicht Teil der kanonischen Slot-Identität.
- Export/Import und Snapshot/Restore müssen die Genesis-Identität erhalten.
- Die Implementierung und ihre verbleibenden Abnahmeprüfungen sind im Projektstatus dokumentiert.

Bei Konflikten zur Datenhaltung ist ADR-0002 die spätere und maßgebliche Entscheidung. Die übrigen offenen Protokollregeln dieser ADR bleiben davon unberührt.

Die Initialisierung muss fehlschlagen, wenn ein Artefakt, Manifest-Hash, Ziffernwert, Parameter oder Root nicht übereinstimmt. Ein Validator darf keinen abweichenden Root stillschweigend akzeptieren.

## 5. Block- und Slot-Beziehung

Die Architekturentscheidung legt fest, dass spätere Domänenfunktionen auf die kanonische Pyramiden-Identität referenzieren können. Die sieben Leitlinien 385–391 (siehe [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md)) trennen dabei unveränderliche Genesis-Slot-ID, mögliche Blockreferenz und mutable Slot-State. Eine Blockreferenz bedeutet weder Verbrauch noch Aktivierung oder Claim. Der genaue Mechanismus ist weiterhin gemäß DEC-002 offen.

Insbesondere sind vor einer Implementierung zu klären:

- ob jeder Block genau einen Slot, eine Slot-Gruppe oder einen deterministischen Bereich referenziert;
- wie mehrere Transaktionen in einem Block abgebildet werden;
- wie ungültige, abgewiesene oder wiederholte Transaktionen behandelt werden;
- wie die Zuordnung unabhängig von lokalen Zeitquellen, Zufall und externen Diensten deterministisch bleibt;
- ob und wie eine Blockreferenz entsteht, ohne Slot-Aktivierung oder Claim implizit auszulösen;
- welches spätere Modul mutable Slot-State besitzt und wie dieser versioniert wird.

Bis diese Regeln spezifiziert und getestet sind, darf keine Hash-Modulo-, Zufalls- oder Linear-Probing-Zuordnung als Konsensregel implementiert werden.

## 6. Modulgrenzen

### v1.0 — zuerst

**x/pyramid** besitzt die kanonischen Slot-Identitäten, Genesis-Parameter, unveränderliche Genesis-Commitments, Geometrie-Regeln und die dafür notwendigen Queries und Proof-Verifikation.

Cosmos-SDK-Basismodule wie auth, bank, staking, consensus, gov und distribution bleiben Infrastrukturmodule. Ihre Existenz macht die Pyramide nicht zu einem optionalen Modul.

### Später

- **x/creator:** Claims, Creator-Identität, Projektzuordnung und später bestätigte Creator-Rechte.
- **x/emission:** INPI-Emission, Supply-Cap, Halving und Reward-Verteilung nach gesonderter ökonomischer Spezifikation.
- **Recovery/Witness-Komponenten:** Checkpoints und externe Witnesses gemäß Recovery-Spezifikation; sie dürfen die ursprüngliche Genesis-Identität nicht ersetzen.
- Indexer, Explorer und UI bleiben nicht-konsensrelevante Projektionen des autoritativen Chain-States.

Es gibt in dieser Entscheidung keine Freigabe, Tokenökonomie, Vesting, Achsenauktionen, Guardian-Kontrolle oder Claim-Übertragungen zu implementieren.

## 7. Unveränderlichkeit und Recovery-Grenze

Ein Recovery-Verfahren darf den ursprünglichen genesis_slot_root nicht durch einen neu berechneten oder wiederhergestellten State-Hash ersetzen. Der Genesis-Root identifiziert die ursprüngliche Pyramide.

Falls eine Katastrophe eine neue Chain erforderlich macht, ist diese mit einer neuen Chain-ID und einer expliziten Recovery-/Migrationserklärung zu starten. Die ursprüngliche Genesis-Identität bleibt als historische Referenz erhalten. Eine neue Chain ist nicht dieselbe Chain und darf nicht als solche ausgegeben werden.

## 8. Konsequenzen

### Positiv

- Alle späteren Funktionen erhalten eine gemeinsame, überprüfbare Slot-Identität.
- Genesis, Claims, Creator-Daten und Recovery können auf dieselbe kanonische Pyramide verweisen.
- Das Protokoll kann mit einem kleinen, prüfbaren Kern beginnen.
- Die Tokenökonomie bleibt vom mathematischen Genesis-Fundament getrennt.

### Kosten und Risiken

- Das Genesis-Datenformat und die Datenverfügbarkeit müssen vor dem Modulbau präzise entschieden werden.
- Ein Block-zu-Slot-Modell benötigt eine eigene Konsensspezifikation.
- Die Ablösung von x/chain erfordert eine sorgfältige App-Wiring- und Genesis-Migration.
- Der Genesis-Root und alle Hash-Preimages brauchen unabhängige Python-/Go-Testvektoren.

## 9. Verbindliche Implementierungs-Gates

x/pyramid darf erst als implementiert oder aktiviert bezeichnet werden, wenn mindestens folgende Gates bestanden sind:

1. Protobuf- und Go-Typen werden mit der festgelegten SDK-/Buf-Toolchain reproduzierbar generiert.
2. Genesis-Artefakte werden begrenzt dekomprimiert, validiert und gegen das Manifest geprüft.
3. Python und Go erzeugen identische Sample-Leaf-Hashes und denselben vollständigen Genesis-Root.
4. Grenzwerte, ungültige Koordinaten, Ziffernwerte, Padding und Integer-Überläufe sind getestet.
5. Der Genesis-Root wird im initialisierten Pyramid-State gespeichert und ist durch den AppHash gebunden.
6. Query-Proofs leiten den Leaf-Index aus (row, position) ab; ein vom Client frei gelieferter Index wird nicht vertraut.
7. Zwei unabhängige Nodes erzeugen bei identischer Genesis und identischen Blöcken denselben AppHash.
8. Export, Import, Snapshot und Restore bewahren Genesis-Root und Slot-Identitäten.
9. Ein lokaler Node produziert Blöcke mit registriertem x/pyramid.
10. Erst danach wird die nächste Protokollschicht freigegeben.

## 10. Explizit OPEN

Diese ADR entscheidet NICHT:

- weitere Detail- und Abnahmefragen zur Umsetzung von ADR-0002;
- das Block-zu-Slot-Zuordnungsmodell;
- die endgültigen Protobuf-Wire-Formate und Go-Paketpfade;
- Raritätsalgorithmen, Scores oder Flags;
- Claim-Gebühren und Citizen-Regeln;
- Vesting-Betrag, Vesting-Asset oder Vesting-Zeitplan;
- Achsen-Nutzungsdauer, Auktion und Proof-of-Origin-NFT;
- INPI-Emission, Rewards oder Tokenfactory-Integration.

Diese Punkte benötigen eigene Spezifikationen und ausdrückliche Freigabe.

---

**Ende ADR-0001.**
