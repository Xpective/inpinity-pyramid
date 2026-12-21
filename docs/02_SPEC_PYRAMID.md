# Pyramiden-Spezifikation — Genesis und kanonische Identität

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Architektur:** PYRAMID-FIRST, siehe [ADR-0001](ADR-0001-PYRAMID-FIRST.md).
- **Status:** Geometrie, Genesis-Artefakte und x/pyramid-Integration sind implementiert; das Merkle-Encoding bleibt DRAFT und ist nicht eingefroren.
- **Technischer Stand:** `x/pyramid` ist unter `chain/x/pyramid` integriert und in der App registriert. Ein separater lokaler Ein-Validator-Kandidat mit 1.000.000 Genesis-Slots wurde unter Chain-ID `inpinity-pyramid-1` gestartet; letzte dokumentierte Prüfung: Höhe 61, `catching_up=false`. Export-/Import-Round-Trip, 100-Blöcke-/Neustart-/Restore-Gate und unabhängige AppHash-Prüfung bleiben offen. Kein öffentliches Testnet oder Mainnet.

## 1. Rolle der Pyramide

Die Pyramide ist das kanonische Identitäts- und Zustandsfundament der INPinity-Chain. Sie ist keine optionale Anwendung und keine bloße Visualisierung. Alle späteren Domänenobjekte müssen auf eine eindeutige Slot-Identität verweisen.

Die Genesis definiert die ursprüngliche Pyramide. Ihre Slot-Identitäten und der kanonische Genesis-Root dürfen nicht durch Claims, Rarität, Creator-Metadaten oder Recovery verändert werden.

## 2. Geometrie

Reihe n enthält genau 2n−1 Positionen. Gültige Positionen liegen zwischen 1 und 2n−1. Die Mittelposition ist p=n.

| Reihe | Positionen | Mittelposition |
|---:|---:|---:|
| 1 | 1 | 1 |
| 2 | 3 | 2 |
| 3 | 5 | 3 |
| n | 2n−1 | n |

Die Anzahl aller Slots bis einschließlich Reihe n ist: slots_through_row(n) = n².

Die Genesis umfasst vollständige Reihen 1 bis 1.000: 1 + 3 + 5 + … + 1999 = 1.000.000 Slots.

Die mathematische Geometrie ist nach unten unbegrenzt. Die v1.0-Genesis umfasst jedoch exakt 1.000.000 Slots. Eine On-Demand-Aktivierung weiterer Slots ist ausdrücklich nicht Bestandteil von v1.0.

## 3. Pi-/Phi-Ziffernzuordnung

Der erste Slot ist ein Sonderfall:

- Reihe 1, Position 1: Pi=3, Phi=1.
- Reihe 1 besitzt keine fraktionale Dezimalziffernposition.

Für jede Reihe n ab 2 lautet der nullbasierte Index in den fraktionalen Dezimaldaten: digit_index = (n−1)² + p − 2.

Beispiele:

| Reihe | Position | Dezimalindex | Pi | Phi |
|---:|---:|---:|---:|---:|
| 1 | 1 | Sonderfall | 3 | 1 |
| 2 | 1 | 0 | 1 | 6 |
| 2 | 2 | 1 | 4 | 1 |
| 2 | 3 | 2 | 1 | 8 |
| 3 | 1 | 3 | 5 | 0 |

Jeder Slot trägt genau ein Pi- und ein Phi-Ziffernbyte. Beide Werte müssen ASCII-Dezimalziffern beziehungsweise numerisch 0–9 entsprechen.

Die versionierten Genesis-Artefakte enthalten derzeit je 1.000.000 fraktionale Dezimalziffern. Für 1.000.000 Genesis-Slots werden je 999.999 Nachkommastellen benötigt, da Slot (1,1) die Ganzzahlziffer verwendet. Die zusätzliche letzte Nachkommastelle bleibt ungenutzt und darf keinem Genesis-Slot zugeordnet werden.

**Implementierungsdetail:** Der aktuelle Go-Validator akzeptiert aus Kompatibilitätsgründen sowohl die kanonische Länge N−1 als auch N. Bei Länge N prüft er Hash und Root über die vollständige Eingabe und trimmt danach die letzte ungenutzte Ziffer. Diese Kompatibilitätsregel ist dokumentiert, aber vor einem Protokoll-Freeze nochmals zu prüfen.

## 4. Globaler Genesis-Slot- und Leaf-Index

Der nullbasierte globale Index eines Slots in der vollständigen row-major Genesis-Reihenfolge ist: leaf_index = (row−1)² + (position−1).

Beispiele:

| Reihe | Position | Globaler Index |
|---:|---:|---:|
| 1 | 1 | 0 |
| 2 | 1 | 1 |
| 2 | 2 | 2 |
| 2 | 3 | 3 |
| 3 | 1 | 4 |
| 3 | 5 | 8 |
| 1.000 | 1.999 | 999.999 |

Der globale Leaf-Index darf nicht mit dem Dezimalziffernindex verwechselt werden. Für Reihen ab 2 gilt: digit_index = leaf_index − 1.

Der Index ist aus den Koordinaten abzuleiten. Ein Query-Client darf keinen beliebigen Leaf-Index vorgeben, dem der Node vertraut.

## 5. Spiegelung und Symmetrie

Die Spiegelposition innerhalb derselben Reihe lautet: mirror(row, position) = 2 × row − position.

Für jede gültige Position muss gelten:

- Die Spiegelposition liegt ebenfalls zwischen 1 und 2n−1.
- Spiegelung zweimal angewendet ergibt wieder die Ausgangsposition.
- Formal gilt: `mirror(n, mirror(n,p)) = p`.
- Die Mittelposition p=n spiegelt auf sich selbst.

Spiegelung hat drei mögliche Rollen, die strikt zu trennen sind:

1. **Navigation:** Die Mittelachse dient dem Explorer als visuelle Orientierung.
2. **Analyse:** Spiegelpaare können später für Raritäts- und Musteranalysen ausgewertet werden.
3. **Verifikation:** Spiegelrelationen können Daten unabhängig prüfen.

Spiegelung erzeugt weder einen zweiten Slot noch eine zweite Speicherung oder einen zweiten Merkle-Baum. Intra-Pi-Symmetrie, Intra-Phi-Symmetrie und Pi/Phi-Gleichheit sind unterschiedliche Vergleiche. Sie sind keine Genesis-Leaf-Felder.

## 6. Genesis-Merkle-Commitment

Die kanonische Hash-Kodierung, Domain-Separation, Padding-Blätter, interne Knoten und Proof-Tiefe sind in [RECOVERY_PROTOCOL.md](RECOVERY_PROTOCOL.md) beschrieben.

**Hash-Domain (Draft, nicht eingefroren):**

| Verwendung | Domain-String |
|---|---|
| Slot-Leaf | `inpinity.slot.v1` |
| Padding-Leaf | `inpinity.padding.v1` |
| Interner Merkle-Knoten | `inpinity.internal.v1` |

Alle drei Hash-Domains werden gemäß dem Recovery-Protokoll
als ASCII-Bytes ohne abschließendes NUL-Byte verwendet.
Die Hashfunktion ist SHA-256. Die endgültige Kodierung
bleibt bis zum formalen Protokoll-Freeze ein Draft.


Aktuell geprüfte Draft-Parameter:

- 1.000.000 reale Slots in row-major Reihenfolge.
- 48.576 Padding-Blätter.
- 1.048.576 Blätter insgesamt (2²⁰).
- 20 Hashing-Ebenen.
- Genau ein kanonischer Genesis-Root.
- Domain-Separation-Namen für Slot, Padding und interne Knoten gemäß Recovery-Draft.

Die Python-Referenz und die Go-Implementierung haben für die vorhandenen 1.000.000 Genesis-Slots denselben Root berechnet. Das belegt den aktuellen Cross-Check, friert aber weder die Byte-Kodierung noch das Protokoll ein.

Mutable Daten wie Eigentümer, Claims, Creator-Status, Rarität, Score, Flags und Reputation dürfen nicht in den Genesis-Leaf-Hash einfließen. Diese Daten gehören in einen getrennten, später spezifizierten dynamischen Zustand.

## 7. Implementierter Genesis-Transport und App-State

Das Modul x/pyramid ist in der Cosmos-SDK-App integriert. Die aktuelle Transportstruktur enthält:

- Schema-Version;
- Pi- und Phi-Ganzzahlteile;
- vollständige Reihenanzahl und Slot-Anzahl;
- gzip-komprimierte Pi-/Phi-Ziffernfolgen;
- erwartete unkomprimierte Längen;
- SHA-256-Prüfsummen der unkomprimierten Eingaben;
- erwarteten Genesis-Slot-Merkle-Root.

Die aktuelle Implementierung:

1. prüft Schema-Version, Ganzzahlteile, Geometrie und zulässige Datenlängen;
2. begrenzt komprimierte Eingaben und Dekompression;
3. entpackt die Ziffernfolgen;
4. prüft exakte Länge, SHA-256 und ASCII-Ziffern;
5. berechnet den Merkle-Root erneut und vergleicht ihn mit dem gelieferten Root;
6. speichert nach erfolgreicher Validierung die kanonischen unkomprimierten Ziffernbytes, Root, Reihen und Slot-Anzahl im Keeper;
7. rekonstruiert beim Export die Transportform und validiert sie erneut.

DefaultGenesis() enthält absichtlich nur zwei Reihen und vier Slots für SDK-Tests und Simulationen. Sie ist nicht die Produktions-Genesis.

Die vollständigen Produktionsartefakte bestehen aus:

- artifacts/genesis/manifest.json;
- artifacts/genesis/pi_dec.bin.gz;
- artifacts/genesis/phi_dec.bin.gz;
- artifacts/genesis/pi_int.txt;
- artifacts/genesis/phi_int.txt.

Die Python-Integritätsprüfung hat 15 von 15 Prüfungen bestanden. Ein separater lokaler Produktions-Genesis-Kandidat wurde initialisiert und gestartet. Der Export/Import-Round-Trip, das 100-Blöcke-/Neustart-/Restore-Gate und die unabhängige AppHash-Prüfung sind noch offene Abnahme-Gates.

## 8. Slot-State und Blockbindung

Die Genesis-Identität ist unveränderlich. Spätere Zustände eines Slots — beispielsweise eine Creator-Zuordnung oder ein Claim — müssen getrennt von den Genesis-Ziffern und dem Genesis-Leaf-Hash gespeichert werden.

Die sieben Architektur-Leitlinien 385–391 sind angenommen und in [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md) dokumentiert. Sie trennen unveränderliche Genesis-Slot-Identität, mögliche Blockreferenz und mutable Slot-State (Aktivierung/Claim/Creator-Zuordnung). Eine Referenz verbraucht oder aktiviert keinen Slot automatisch.

Die konkrete Zuordnung bleibt gemäß DEC-002 OPEN. Modell A–D, erste slot-tragende CometBFT-Höhe, leere Blöcke, Transaktions-/Nachrichtenreihenfolge, Fehler-/Rollback-/Replay-Verhalten und Kapazitätsende müssen normativ spezifiziert werden. Keine Transition, kein Cursor und kein EndBlock-Hook in x/pyramid vor ausdrücklicher ADR-Freigabe und SDK-versionierten Tests. Die Geometrie-Inversabbildung row = floor(sqrt(s - 1)) + 1, position = s - (row - 1)^2 gilt nur für einen bereits festgelegten globalen 1-basierten Slotindex s; sie definiert keine Abbildung von Blockhöhe auf Slotindex.

Die Ideen Hash-basierte Position, Linear Probing und zufällige Achsen-Anker sind keine implementierte Regel und bleiben deaktiviert, bis eine formale Konsensspezifikation und unabhängige Testvektoren vorliegen.

## 9. Rarität und zusätzliche Metadaten

Vorgeschlagene Scores für Spiegelgleichheit, Pi/Phi-Match, bekannte Muster und Achsenanker gehören in eine spätere, separat versionierte Analyseschicht. Vor einer Implementierung müssen Musterliste, Mehrfachtreffer, Scorebreite, Überlaufverhalten und Versionswechsel definiert sein.

Rarität darf niemals Genesis-Leaf-Preimages oder genesis_slot_root verändern. Eine Off-chain-Referenzimplementierung mit Testvektoren ist dem ersten On-chain-Einsatz vorzuziehen. Rarität ist keine Preis- oder Renditegarantie.

## 10. Testinvarianten und Abnahme

Vor einer Freigabe müssen automatisierte Tests mindestens Folgendes prüfen:

1. Reihenlängen 1, 3, 5, 7 und kumulative Anzahl n².
2. Bijektive Zuordnung zwischen (row, position) und globalem Leaf-Index.
3. Dezimalindex für alle Reihen ab 2, einschließlich der Reihengrenzen.
4. Sonderfall Reihe 1 mit Pi=3 und Phi=1.
5. Spiegel-Involution für alle Positionen einer Testreihe.
6. Ungültige Koordinaten und Integer-Überläufe.
7. Ziffernvalidierung und Manifest-Hash der Genesis-Artefakte.
8. Sample-Leaf-Hashes und vollständiger Genesis-Root identisch in Python und Go.
9. Padding-Anzahl, Baumtiefe und Proof-Verifikation.
10. Identische AppHashes auf unabhängigen Nodes mit identischer Genesis und Blockfolge.
11. Produktions-Genesis-Init und Export/Import-Round-Trip.
12. Neustart und Restore mit unverändertem Genesis-Root.

## 11. Nicht Bestandteil von v1.0

Diese Spezifikation aktiviert keine Tokenökonomie, Claims, Vesting, Achsenauktionen, Creator-Rechte, NFTs, Guardians, Recovery-Autorisierung, Proof-of-Contribution, Evolution, DEX oder EVM. Diese Funktionen benötigen eigene Spezifikationen, Sicherheitsprüfungen und Freigaben.

Die vier offenen Entscheidungen zu Vesting und Achsenrechten bleiben OPEN und berühren die Genesis-Pyramide nicht.

## Idee 001 — Virtuelle Geometrie und lesender Node-Zugriff

Die virtuelle Geometrie berechnet Koordinaten ohne neue State-Einträge.
`geometry.FromGlobalIndex` invertiert den nullbasierten Index durch begrenzte
Integer-Binärsuche. Die uint64-Indexgrenze ist 2^64−1 (Reihe 2^32,
Position 2^33−1). Mathematische Unendlichkeit bedeutet keinen unendlichen
Runtime-State. `WithinGenesis` trennt den mathematischen Bereich vom
endlichen Commitment; es erteilt keine Claim-, Block- oder Mint-Rechte.

Die Node registriert einen lesenden HTTP-Adapter unter
`/inpinity/pyramid/v1/geometry?index=1000000` oder alternativ
`?row=1001&position=1`. Er verwendet die native GenesisInfo-Abfrage,
validiert die zurückgegebenen Genesis-Grenzen und liefert die Geometrie
inklusive Spiegelposition, Achse, Root und Bereich. Alle uint64-Felder
sind JSON-Strings. `virtual_coordinate` hat keine bestätigte Genesis-Ziffer,
`genesis_coordinate` bezeichnet nur Bereichsmitgliedschaft, keinen Merkle-Beweis.
Der Adapter ist kein neuer Protobuf-RPC und verwendet keine neuen Stores.

Abnahme: `go test ./x/pyramid/geometry ./x/pyramid/merkle ./x/pyramid/keeper`;
Fuzz-Test `FuzzVirtualGeometry`; opt-in am aktuellen lokalen Node:
`INPINITY_LIVE_GEOMETRY=1 go test ./app -run TestLivePyramidGeometryProduction -v`.
CI und Live-Abnahme für diese Integration sind noch offen. Der bestehende
Genesis-Root und das Merkle-Encoding werden nicht geändert.

## Ideen 002–005 — Reihenvertrag

`geometry.DescribeRow` liefert die Breite und inklusive nullbasierte
Indexgrenzen einer vollständigen mathematischen Reihe. Die erste Reihe
enthält genau den Ursprung mit Index 0. Jede weitere Reihe wächst um zwei
Positionen; die nächste Reihe beginnt direkt nach dem letzten Index der
vorherigen. Es gibt keine Lücken oder Überschneidungen. Der letzte
indexierbare Slot (2^64−1) ist zulässig, ein weiterer Index nicht.
Die bestehende Geometry-HTTP-Antwort ergänzt `row_first_index`,
`row_last_index` (Strings) und `origin` (bool). Ungültige Positionen
liefern HTTP 400. Der HTTP-Adapter liegt in `chain/x/pyramid/transport`,
außerhalb der Keeper-Diagnostikgrenze; der Keeper bleibt ohne Netzwerkimporte.
Die Testquellen prüfen alle 1.000 Reihen und 1.000.000 Positionen sowie die
Grenzen am tatsächlichen Node-Endpunkt. Keine Konsens-/Genesis-Änderung.
Neue CI und lokale Live-Abnahme stehen aus.

## Idee 006 — Kanonische Achsenrelationen

`geometry.IsAxis` und `geometry.DescribeAxis` verwenden dieselbe Geometrie
wie die Node-API. Für gültige indexierbare Koordinaten ist der signierte
Abstand p−n; links negativ, rechts positiv, Achse null. Der Achsenindex
ist n(n−1), der Spiegelindex gehört zu (n,2n−p). Vorherige/nächste
Achsenindizes sind mathematische Navigation; am Ursprung bzw. am letzten
indexierbaren Row ist das jeweilige Ziel null (JSON null). Ein Ziel muss
separat gegen Genesis geprüft werden, bevor es als Genesis-Koordinate gilt.
Die bestehende HTTP-Antwort ergänzt `axis_distance`, `side`, `axis_index`,
`mirror_index`, `previous_axis_index`, `next_axis_index`. Zahlen sind Strings,
fehlende Ziele null. Die API ist lesend; keine zusätzlichen Rechte,
Rarity-Boni, State-Einträge oder Blockreferenzen. Der historische isolierte
Rarity-Draft v0.1 behält seine Bewertung bis zur gesonderten Entscheidung
zu 24/387; nur sein Achsenprädikat wird gemeinsam verwendet. Explorer/KI
können die API konsumieren; ihre UI-/Lernintegration ist ein separater Schritt.
Testquellen prüfen alle Genesis-Slots und die Indexgrenze; CI/Live offen.

## Ideen 007–013 — kanonische Slot-Identität und Proof-Transport

`GET /inpinity/pyramid/v1/slot?index=0` liefert die numerischen Bytes
Pi=3 und Phi=1 sowie `decimal_index: null`. Ab Index 1 gilt der vorhandene
DecimalIndex; die Werte stammen aus einem gemeinsamen committed SDK-Snapshot.
Alternativ sind `row` und `position` zulässig. Die API enthält den bestehenden
Leaf-Hash, Root, beide kanonischen Präfix-SHA-256 und die Genesis-Grenzen.
`GET /inpinity/pyramid/v1/slot/proof?index=999999` ergänzt Versionen und
hexadezimale Geschwister von unten nach oben. Virtuelle Koordinaten und
Padding erhalten HTTP 404; die mathematische Geometry-API bleibt verfügbar.
Die bestehende Merkle-Engine baut maximal einen flüchtigen Baum mit höchstens
einer Million Leaves. Die Produktion wird gegen den bisherigen Root gepinnt;
kleinere SDK-Testprofile bleiben zulässig. Ein abweichender Descriptor nach
dem ersten Aufbau oder eine fehlerhafte Wurzel führt zu HTTP 503; kein
Reparaturversuch. Eine gleichzeitige Anfrage wird mit 503 abgewiesen.
Kein neuer Store, keine Genesis-/Konsensänderung, kein Protobuf-Upgrade.
Proofs beweisen nur Mitgliedschaft gegen einen unabhängig vertrauten Root
und Count, nicht Besitz, Chain-ID, AppHash oder Finalität. Encoding bleibt
DRAFT_NOT_FROZEN. Bei einer künftigen genehmigten Erweiterung ist eine neue
Profil-/Migrationsentscheidung und ein Neustart erforderlich. CI/Live offen.

Unabhängige Client-Verifikation (Root, Count und gewünschter Index müssen
vorher vertrauenswürdig bekannt sein):

```bash
curl -fsS 'http://127.0.0.1:1317/inpinity/pyramid/v1/slot/proof?index=999999' | \
  python3 -B chain/scripts/verify_slot_proof.py --root ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356 --count 1000000 --index 999999
```

Das Python-Werkzeug implementiert die Draft-Hashdomänen unabhängig von Go
und akzeptiert maximal 16 KiB JSON. Es prüft die angeforderte Koordinate,
Ziffern, Leaf, Tiefe, Versionen und den Pfad; die Präfix-SHA-256 können nicht
mit einem einzelnen Slot-Proof authentifiziert werden. Keine Chain-Finalität.

### Lokaler API-Start — Fehler 501

Die Betreiberprotokolle auf 09dad4f und 4041cd7 zeigen vollständige
Go-Tests/Vet/Build, aber HTTP 501 am Geometry-/Slot-Endpunkt. Der lokale
Starthelfer hatte bei vorhandenem ausführbarem Binary jeden Neubau
übersprungen. `go build ./...` installiert dieses Binary nicht. Der
Starthelfer baut jetzt bei jedem Start einer gestoppten Node atomar aus
aktuellem Quellcode; Go nutzt seinen eigenen Build-Cache. Laufende Nodes
werden nicht automatisch ersetzt, und fehlerhafte Builds erhalten das
vorherige Binary. Erneute Live-Abnahme steht aus. Kein Reset.

## Ideen 014–019 — Symmetrie und Musterbeobachtung

`/inpinity/pyramid/v1/symmetry?row=2` liefert die kanonischen ASCII-Ziffern,
linke Positionen gleicher Pi- bzw. Phi-Spiegelpaare, Pi/Phi-Gleichheiten
und einen versionierten SHA-256-Fingerabdruck (UTF-8/ASCII: Domain
`inpinity.symmetry.row.v1`, LF, dezimale Reihe, LF, Pi, LF, Phi).
`/symmetry/census` zählt alle realen Reihen, Spiegelpaare einmal, Achsen
nie als Spiegelpaar und Singleton nicht als Palindrom. Census-Fingerprint:
Domain `inpinity.symmetry.census.v1` plus LF, dann die hexadezimalen
Row-Fingerprints aufsteigend, jeweils mit LF. Der Adapter nutzt denselben
verifizierten flüchtigen Proof-Baum und Request-Gate wie die Slot-API.
Keine zweite Merkle-Struktur, keine Konsensänderung, kein Rarity-Score.
Der lokale Explorer zeigt die Achse, beide Ziffernfolgen und Match-Flags
unter `/explorer/symmetry.html`. Die KI liest über
`python3 -B chain/ai-engine/ai_core.py pyramid-symmetry --row 2` und
vergleicht das Node-Ergebnis unabhängig mit lokalem manifestgeprüftem
Artefakt; dies ist keine unabhängige Row-Merkle-Proof-Verifikation.
Hypothesen bleiben unbewertet, keine Lern-/Reward-Mutation. Neue Tests und
Live-Abnahme stehen aus. Die historische Rarity-Policy bleibt unverändert.

## Ideen 020–025 — Rarity V1 (lesend)

Genehmigte Auflösung 024/387: `v1.0-axis-neutral` verwendet dieselben
Slot-Features, Schwellen und Nicht-Achsen-Gewichte wie der historische Draft
v0.1, aber AXIS_ANCHOR liefert 0 statt 10. Das Flag bleibt rein geometrisch.
Zusätzliche historische Gewichte bleiben EDGE_SLOT=5, CONSECUTIVE_MATCH=15,
CROSS_CONSTANT_RUN=20; Reihenboni bleiben strikt separat. Jeder Beitrag
wird einmal gezählt, maximal 225 Punkte (ob alle Flags zugleich realisierbar
sind, ist damit nicht behauptet). Slot-DNA enthält Einzelbeiträge, aktuelle
und historische Scores/Tiers. Census zählt alle realen Slots; Kombinations-
Masken verwenden die Feature-Reihenfolge AXIS, PI_MIRROR, PHI_MIRROR,
PI_PHI_MATCH, KNOWN_PATTERN, EDGE, CONSECUTIVE, CROSS_CONSTANT_RUN.
HTTP: /rarity?index=0, /rarity/census, /rarity/search?start=0&tier=rare&feature=all&min=0&max=225.
Search maximal 10.000 Kandidaten und 100 Ergebnisse pro Seite, Cursor null
am Ende. Lokaler Explorer /explorer/rarity.html bietet Tier-/Slot-/Feature-/Score-Suche und Census. Kein neuer
State, keine Rewards, keine Änderung an Block-/Slot-Zuweisung.
HTTP-503-Nachtrag: Geometry benutzt nun den lokalen Keeper-Queryserver
mit explizitem committed Height statt des beim Registrieren kopierten
API-Client-Kontexts; Slot-Service nutzt ebenfalls expliziten Height.
Registrierte App-Routen werden im Produktions-Replay-Test geprüft.
Die tatsächliche Ursache des gemeldeten 503 ist ohne Response-Body/Log
nicht abschließend bewiesen; neue Live-Abnahme offen.

Zusätzlich wird im isolierten Release-/Restore-Drill eine echte disposable
Node mit vier temporären Loopback-Ports gestartet. Der HTTP-Smoke-Test
prüft Geometry, unabhängige Proofs (Ursprung/letzter Slot), Symmetry,
Rarity V1 und Census. Begrenztes Retry nur bei Startup-503/Verbindungsfehler;
andere Statuscodes und fehlerhafte Proofs brechen den Drill ab. Keine
Änderung an der lokalen Benutzer-Node. CI-Ausführung noch offen.

## Abnahme 001–025 — Betreiberprotokoll 22d53cc, 21.12.2026

Go-CI 50862750354 und Repository-CI 50862750537 erfolgreich. Lokale
Tests/Vet/Build/Mod Verify und Live Geometry (inkl. uint64-Max), gRPC
(7 Genesis-Felder, 10 gültige/11 abgelehnte Digit-Requests), Slot-Proofs
(5 Positionen, je 20 Geschwister), unabhängiger Python-Proof am letzten
Slot sowie KI-Artefaktvergleich bestanden. Höhe 15247, Git 0/0.
Native REST GenesisInfo lieferte unmittelbar nach Neustart HTTP 500,
SDK invalid height (15244); spätere gRPC-Abfragen bestanden. Eine
explizite Höhenabfrage und Startup-Bereitschaft bleiben zu prüfen.
Census auf derselben Root: Pi-Spiegel 49885, Phi-Spiegel 49924 von
499500 Paaren; Pi/Phi 99850 von 1000000; Palindrome 1/0.
Fingerprint 9a4341625b7793fc27ce22bf017e587dcef31faa9047bc4aef44486bb9ae6fcb.
Rarity V1 normal 652398, notable 181826, rare 65876, ultra-rare 99900;
legacy 651984/182236/65880/99900; 1000 Score- und 418 Tier-Änderungen.
Ein Slot hat 220 Punkte (höchster beobachteter Score). Keine Rechte.

## Ideen 026–033 — isolierte Allocator-/Lifecycle-Studie

`chain/scripts/slot_lifecycle_study.py` vergleicht first_free und
hash_probe in der kleinsten freien Reihe, ohne produktive Claim-Regel.
Reservierungen sind separate sparse Simulationsdaten; erst Aktivierung
legt einen mutable Slot-Datensatz an, Nutzung markiert ihn used und
verbraucht die Identität nicht erneut. Alle Zustände nur im RAM.
Geordnete synthetische Transaktionen (height, tx, message); Overlay
wird erst nach kompletter Prüfung veröffentlicht. Fehlgeschlagene
Fixtures verändern nur Audit-Reihenfolge/Head, nicht Slot-Zustand.
Keine Freigabe/Wiederverwendung, keine Achsen-Lotterie, keine Transfers,
keine Gebühren, keine Ownership. Hash-Probing ist grindbar, keine
Fairness-Garantie. Ein zyklisches Suchen innerhalb derselben Reihe
ist nicht das verbotene Wiederverwenden erschöpfter Genesis-Slots.
1-basierte Slot-ID = 0-basierter API-Index + 1. Kapazität rows², maximal
1000000; Erschöpfung stoppt nur das Studienmodell. Bestehende reine
Blockreferenz-Modelle A/B werden separat ausgegeben; DEC-002 bleibt OPEN.
Genesis-Kompression/Hashes unverändert gemäß DEC-001; keine neue
SDK-Registrierung, kein Store, kein Konsens-Hook. Testquellen und CI-Gate
vorhanden; Abnahme der neuen Studie offen.
