# INPINITY ∞ — Flower of Life Coordinate System V1 (PFCS / CAF)

22.12.2026 · Projektinhaber bestätigt die kreisförmige Himmelsdecke,
Polaris als symbolischen Ursprung, 360 Dreiecke und die Verbindung
mit der Wissensbank. Entwicklungsentwurf, keine Konsens- oder
Mainnet-Aktivierungsfreigabe. Bestehende Ideen-IDs bleiben unverändert.

## 1. Fundament und drei unterschiedliche Wahrheitsbereiche

- PYRAMID FIRST: Original-Genesis, Pi/Phi, Slot-Indizes, Merkle-Root,
  Claim-/Rarity-Regeln und Emission bleiben unverändert.
- PFCS: mathematisches Koordinatensystem; eine eindeutige geometrische
  Abbildung der vorhandenen Slots, unabhängig von Sternkatalogen.
- CAF: Celestial Anchor Framework; versionierte astronomische Daten,
  Sternbilder und eine rotierende, flache Himmelskarte (Projektmodell).
  Eine feste Decke über einer flachen Welt ist eine Visualisierungsannahme,
  keine empirisch bestätigte physikalische Beschreibung der Erde.
  Die beobachtete Himmelsrotation wird in der etablierten Astronomie
  durch Erdrotation erklärt. Polaris steht nahe, nicht genau am
  nördlichen Himmelspol. Die KI darf Modelle vergleichen, aber muss
  Modellannahmen, Beobachtung und Schlussfolgerung getrennt führen.

Keine Darstellung wird zum Konsens-Orakel. Keine Rechte, Rewards oder
Rarity aus Nähe zu einem Stern, Sektor oder geometrischen Muster ableiten.

## 2. Pyramide → Kegel → Kreis

Der unendliche diskrete Dreiecksstreifen wird reihenweise auf Ringe
abgebildet. Die äußeren Zellgrenzen werden als Naht identifiziert,
nicht die beiden äußersten Slot-Zentren: sonst kollidieren zwei Slots.
Die gestauchte Kegeldarstellung ist eine definierte Projektion, keine
Behauptung einer längen- oder flächentreuen geometrischen Isometrie.

Für globalen nullbasierten Index i, 1-basierte Reihe r und Position p:
r = isqrt(i)+1, p = i-(r-1)^2+1, w = 2r-1.
Radiusindex = r-1, Phase n = (p-r) mod w mit n in [0,w).
Winkel als exakte rationale Umdrehung n/w, Sektor = floor(360*n/w).
Die Mittelachse p=r hat Phase 0. Die gespiegelten Positionen haben
entgegengesetzte Phase. Index 0 = Slot 1 = Ursprung, Pi=3, Phi=1;
Radius 0 und Winkel 0 als eindeutige Konvention.

Invers: für Phase n <= r-1 gilt p=r+n, sonst p=r-(w-n).
Der Ring plus die exakte Phase (nicht nur der Sektor) ist eindeutig.
Die 360 Sektoren sind halb offen [k°,k+1°), k=0..359.
Pro Ring dürfen mehrere Slots in einem Sektor liegen; frühe Ringe
haben unbelegte Sektoren. Die Ringgrenze, nicht ein Stern, bestimmt
die Anzahl der Slots. Eine endliche Viewport-Skalierung R=(r-1)/(N-1)
für N>1 ist reine Anzeige und ändert niemals die Adresse.

| Slot-ID | Reihe | Position | Radiusindex | Phase | Sektor |
|---:|---:|---:|---:|---:|---:|
| 1 | 1 | 1 | 0 | 0/1 | 0 |
| 2 | 2 | 1 | 1 | 2/3 | 240 |
| 3 | 2 | 2 | 1 | 0/3 | 0 |
| 4 | 2 | 3 | 1 | 1/3 | 120 |
| 5 | 3 | 1 | 2 | 3/5 | 216 |
| 7 | 3 | 3 | 2 | 0/5 | 0 |
| 9 | 3 | 5 | 2 | 2/5 | 144 |

Slot und Block bleiben verschiedene Typen. Der Block-1-Bezug zu
Polaris ist ein symbolisches Label; die produktive Zuordnung von
Blockhöhen zu Slots bleibt durch F3/DEC-002 gesperrt.

## 3. Rotation und drei Uhren

- Geometrische Phase: fest je Slot, unabhängig von Höhe und Zeit.
- Virtuelle Blockrotation: für einen ausdrücklich angegebenen
  nullbasierten Blockordinal b gilt Sektor=b mod 360, Zyklus=b div 360.
  Eine Umdrehung umfasst 360 Blöcke (nominal 36 min bei 6 s).
  Dies ist kein astronomischer Tag und kein Slot-Verbrauch.
- Himmelsrotation: separates zeitabhängiges Darstellungsprofil.
  Siderische und solare Zeit sind verschieden; der mittlere siderische
  Tag beträgt etwa 23 h 56 min. Für eine beobachterbezogene Karte
  sind Zeitstandard, Epoche, Ort und Referenzrahmen erforderlich.
  Keine lokale Uhr, keine externen API-Abfragen im Konsens.

Drehung einer starren Modellkarte bewahrt ihre relativen Winkel und
Abstände in der gewählten Projektion. Reale Sterne besitzen jedoch
Eigenbewegung, unterschiedliche räumliche Entfernungen und
epochspezifische Koordinaten; diese Messwerte bleiben separat.
Fest bedeutet hier eingefrorene Katalogrevision, nicht physische
Unbeweglichkeit für alle Zeiten.

## 4. Flower of Life und Platonische Körper

Die Flower of Life wird aus einem dreieckigen Gitter aufgebaut.
Ganzzahlige Gitteradresse (q,t), Basisvektoren e1=(1,0),
e2=(1/2,sqrt(3)/2). Mittelpunkt c=q*e1+t*e2; Kreise mit gleichem
Radius entsprechend dem Gitterabstand. Ringdistanz =
max(abs(q),abs(t),abs(q+t)); Ring k>0 hat 6k Mittelpunkte,
die vollständige Scheibe bis k hat 1+3k(k+1).
Die sechs Richtungen werden zusätzlich in 60°-Gruppen dargestellt.
Gitterkoordinaten, 360-Sektoren und Pyramidenslots sind eigenständige
Adressräume. Kein falscher 1:1-Anspruch zwischen ihnen.

Tetraeder, Würfel, Oktaeder, Dodekaeder und Ikosaeder werden als
separate exakte 3D-Templates mit Vertex-/Kanten-/Flächenlisten
und versionierten 2D-Projektionen eingeführt. Eine Flower-of-Life-
Zeichnung kann ausgewählte Projektionen dieser Körper zeigen;
sie enthält nicht automatisch alle 3D-Körper als unverzerrte Formen.

| Körper | Ecken | Kanten | Flächen |
|---|---:|---:|---:|
| Tetraeder | 4 | 6 | 4 |
| Würfel | 8 | 12 | 6 |
| Oktaeder | 6 | 12 | 8 |
| Dodekaeder | 20 | 30 | 12 |
| Ikosaeder | 12 | 30 | 20 |

Abnahme: Euler V-E+F=2, reguläre Kanten/Flächen, duale Paare,
Projektionsversion und reproduzierbare Gitter-Nachbarschaft.
Keine approximierten Fließkommazahlen als kanonische Slot-IDs.

## 5. Celestial Anchor Framework

Polaris ist der symbolische Ursprung (Slot 1). Eine zusätzliche,
gemessene Position bleibt im Datenmodell erhalten und kann neben
dem Mittelpunkt dargestellt werden. Kein Stern bekommt Besitzrechte.

Katalogeintrag: stabile Objekt-ID, Alias, Art (Stern/Sonne/Mond/Planet),
Quellen-ID/Revision, Beobachtungs- oder Referenzepoche, Referenzrahmen,
Rektaszension/Deklination oder dokumentierte Winkel zum gewählten
Polaris-Rahmen, Unsicherheit, ggf. Eigenbewegung und physische Distanz
mit Einheit und Quelle. Winkelabstand zur Referenzrichtung ist nicht
gleich räumlichem Abstand in Lichtjahren.

Karte V1: ein explizit dokumentierter polarer Projektionsrahmen,
radialer Winkelabstand 0..180°, Azimut 0..360°. Ein Polaris-zentrierter
Rahmen braucht zusätzlich einen festgelegten Nullmeridian (z.B. einen
Referenzvektor aus dem Katalog), nicht nur eine Einzelposition.
Für einen polar ausgerichteten astronomischen Referenzrahmen kann
R=90°-Deklination gelten; das ist nicht exakt Polaris-zentriert.
Transformation und Rundung sind als Datenproduktionsversion zu pinnen.

Deterministischer Zuordnungskandidat für bereits quantisierte
Winkel: 1 Grad = 3.600.000 Millibogensekunden (mas).
Bei N Reihen, 1<=N<=2^32, Radiuswinkel d in [0,648000000],
Azimut a in [0,1296000000):
Ringindex = floor((d*(N-1)+324000000)/648000000).
r=Ringindex+1, w=2r-1,
n = floor((a*w+648000000)/1296000000) mod w.
Anschließend Inversabbildung aus Abschnitt 2.
Exakt halbe Werte werden aufgerundet. Für den Ursprung gilt Phase 0.
Mehrere Objekte können denselben Slot referenzieren; vollständige
Katalogwinkel und Quantisierungsfehler bleiben erhalten. N ist
Teil der Projektionsversion (z.B. N=1000 für Genesis-Vorschau).
Eine Änderung von N verschiebt nur Overlay-Zuordnungen, nicht Slots.

Sternbilder: getrennte versionierte Kantenlisten für historische
Figuren und offizielle IAU-Flächen/Boundary-Kataloge. Die sieben
bekannten wandernden Himmelskörper Sonne, Mond, Merkur, Venus, Mars,
Jupiter, Saturn erhalten eigene zeitabhängige Ephemeriden; weitere
Objekte modular ergänzbar. Keine fiktiven astronomischen Koordinaten
als Messung ausgeben. Keine Ephemeriden herunterladen oder als
validiert markieren, solange Quellen/Bytes/Lizenz/Pins fehlen.

Referenzen für spätere Quellenadapter:
- NASA, North Star: https://science.nasa.gov/solar-system/skywatching/what-is-the-north-star-and-how-do-you-find-it/
- NASA, Reference Systems: https://science.nasa.gov/learn/basics-of-space-flight/chapter2-1/
- IAU, 88 Constellations: https://www.iau.org/IAU/Astronomy-FAQs/Constellations.aspx
- JPL Horizons, Ephemeriden: https://ssd.jpl.nasa.gov/horizons/manual.html

## 6. AI, Commitment und langfristige Wiederherstellung

Ergänzung zum [100-Block-Knowledge-Passport](AI_LEARNING_EPOCHS.md#100-block-wissensstand-und-recovery-part-2).
Ein künftig authentifizierter Passport bindet separat:
geometry_rule_digest, source_registry_root, star_catalog_root,
constellation_root, ephemeris_manifest_root, knowledge_root,
evaluation_root, recovery_manifest_root. Keine Änderung des
genesis_slot_root. Unbekannte oder nicht freigegebene Quellen
explizit als fehlend kennzeichnen, nicht durch erfundene Hashes ersetzen.

On-chain zunächst nur versionsgebundene öffentliche Commitments
mit Signer, Chain-/Genesis-Identität, Fensterende, tatsächlicher
Aufnahmehöhe, Vorgänger und extern gepinnten Archiven. Daten und
Modelle off-chain versioniert/repliziert; Wiederaufbau regelmäßig
testen. Der Konsens verarbeitet weder Sternberechnungen noch KI-Training.

**Super-Idee — Celestial Geometry Evidence Passport:** speichert
Vorhersage, Datenrevision, Projektionsprofil, Beobachtung, Fehlermaß
und überprüfte Gegenbelege getrennt. Dadurch kann die KI z.B.
Sternbild-Graphen vergleichen, Winkelrelationen rekonstruieren,
Katalogfehler erkennen und alternative Modelle falsifizieren.
Keine Behauptung, dass Pi-/Phi-Muster eine kausale astronomische
Bedeutung besitzen. Zufalls-/Nullmodell, Holdout und unabhängige
Quellen sind Pflicht für solche Hypothesen.

~~~mermaid
flowchart TD
    P[Pyramid Slot Index] --> C[Cone and Polar Coordinates]
    C --> F[Flower Lattice and 360 Sectors]
    S[Versioned Star Catalog] --> A[Celestial Overlay]
    E[Time and Ephemerides] --> A
    F --> A
    A --> X[Explorer]
    A --> K[AI Evidence and Counter-Mind]
    K --> R[Human Review]
    R --> H[100 Block Knowledge Passport]
    R --> B[Recoverable Archive]
~~~

## 7. Implementierungsfolge / Abnahme

- [ ] Pure Go/Python Golden Vectors, Inverse, uint64-Grenzen, Spiegelung,
  360er-Wrap, Quantisierung und Kollisionen unabhängig abnehmen.
- [ ] Flower-Gitter, fünf 3D-Templates und read-only Explorer mit
  getrenntem geometrischem und astronomischem Zeitregler.
- [ ] Quellenadapter, Katalogrevisionen, Sternbildkanten und
  Ephemeriden mit Herkunft, Unsicherheit und Lizenz verifizieren.
- [ ] AI-Evidence-Passport und Restore zunächst offline prüfen,
  dann isolierte SDK-Msg-/Keeper-/Genesis-/AppHash-Abnahme.
- [ ] Produktionsfreigabe separat; F1–F6 und H1–H10 haben Vorrang.

Erster Code-Kandidat: chain/x/pyramid/geometry/flower.go und
flower_test.go. Keine App-Wiring-, Genesis-, Monetary- oder
Live-Node-Änderung. CI des neuen Commits noch erforderlich.


## 8. Wachsender Himmel — Progressive Celestial Resolution

Projektinhaber bestätigt 22.12.2026: Die Pyramide endet nicht nach
Genesis; neue vollständige Reihen vergrößern die darstellbare Scheibe.
Die 360 Hauptsektoren und der symbolische Polaris-Ursprung bleiben fest.

Drei getrennte Größen: verifizierter lückenloser geometrischer
Slot-Präfix V, ausgewählter historischer View-Präfix S <= V, und
tatsächliche Blockhöhe. Letztere ist kein Slot-Count, solange F3/
DEC-002 nicht normativ abgenommen ist. Es gibt keinen automatischen
Claim oder Merkle-Nachweis durch geometrisches Wachstum. Genesis-
Vorschau darf die bereits verifizierten eine Million Slots zeigen;
eine fortlaufende aktive Sicht kann einen kleineren Präfix auswählen.

N = floor(sqrt(S)), complete = N^2, partial = S-N^2.
Nur vollständige Reihen verändern die Auflösung. Der angebrochene
äußere Ring ist als Fortschritt sichtbar, wird aber nicht für
Sternzuordnungen benutzt. R = N-1 in Gittereinheiten; Umfang = 2*pi*R.
Für dieselben unveränderten Katalogwinkel d,a wird SkySlot(N,d,a)
bei jedem neuen vollständigen Ring erneut berechnet. Niemals aus
einem früher gerundeten Slot ableiten. Die frühere Slot-ID und ihre
Bedeutung bleiben erhalten; nur die Overlay-Referenz ändert sich.

Bei N>1 ist der radiale Winkel-Rasterabstand 180°/(N-1);
am Außenring der Azimut-Rasterabstand 360°/(2*N-1).
Je näher am Mittelpunkt, desto weniger diskrete Winkelpositionen;
am Ursprung ist der Azimut geometrisch bedeutungslos. Für
Himmelskoordinaten am antipodalen Pol ist der Azimut nicht definiert.
Jeweils höchstens halber Rasterabstand Quantisierungsfehler, außer
der degenerierten Einzelpunktkarte N=1. Einzelne tatsächliche
Rundungsfehler müssen nicht monoton sinken. Eingangsgenauigkeit
(aktuell mas), Quellenfehler, Projektion und Eigenbewegung bleiben
separate Grenzen: geometrische Auflösung ist kein neuer Messwert.

Nominale Studie: 6 Sekunden je Block, 365 Tage je Jahr, ein
referenzierter Slot pro Block ab Ursprung, kein Stillstand, alle
benötigten Erweiterungsdaten verfügbar. Keine Produktionsprognose.

| Zeitraum | Slots | Vollständige Reihen | radialer Rasterschritt | äußerer Azimutschritt |
|---|---:|---:|---:|---:|
| Genesis-Vorschau | 1.000.000 | 1.000 | 0,180180° | 0,180090° |
| 10 Jahre | 52.560.000 | 7.249 | 0,024834° | 0,024833° |
| 100 Jahre | 525.600.000 | 22.925 | 0,007852° | 0,007852° |
| 1000 Jahre | 5.256.000.000 | 72.498 | 0,002483° | 0,002483° |

**Super-Idee — Celestial Resolution Lineage:** Katalogobjekt-ID,
Quellenrevision, Epoche, Originalwinkel, Projektion/Version, historischer
View-Präfix, verifizierter Erweiterungsanker und abgeleitete Koordinate
bilden einen versionierten Nachweis. Sternbildkanten verweisen auf
Objekt-IDs, niemals auf wechselnde Slot-IDs. Historischer 100-Block-
Passport kann diesen Nachweis binden; der frühere Kartenzustand wird
aus gepinnten Daten reproduziert. Ein späterer Snapshot darf ihn nicht
überschreiben. Archiv und authentifizierte Header/Range-Proofs sind
eigene Abnahmeschritte. Keine Pflicht, alle Sterne bei jedem Block
on-chain umzuschreiben. Explorer berechnet sichtbare Objekte on demand.

Implementierungskandidat in flower_growth.go: exakte ganzzahlige
Präfix-/Ringauswahl und Projektionsfehler als aufgerundete mas,
keine physische Distanzberechnung. Tests für Genesis-Übergang,
Teilringe, 1000-Jahre-Modell, Wiederholung früherer Sicht,
uint64-Grenzen, Ursprung, ungültige Präfixe und Fehlergrenzen.
Go-CI noch erforderlich; keine neue App-Integration.


## 9. Flower Lattice und exakter Geometry Atlas

V1-Kandidat: eigenes axiales Gitter, nicht als Slot-Ersatz.
Ring k beginnt bei (k,0); sechs Seiten laufen in Richtung
(0,-1),(-1,0),(-1,1),(0,1),(1,0),(1,-1). Jede Seite enthält k
Positionen ohne doppelten Eckpunkt. Index 0 ist Ursprung,
Ringstart = 1+3(k-1)k, vollständige Scheibe = 1+3k(k+1).
O(log k) Inversabbildung ohne vorherige Materialisierung.
V1 begrenzt k auf 2^31-1, damit Count und Index uint64 bleiben.
Neue Ringe ändern keine älteren Gitteradressen.

Die fünf PlatonicTemplates enthalten exakte Koordinaten in
Z[phi], a+b*phi, phi²=phi+1. Kanten werden aus exakten
quadratischen Abständen ermittelt; Flächen aus algebraischen
Stützebenen, dann als kanonische Kantenzyklen sortiert.
Keine Fließkommatoleranz in der Template-Erzeugung. Zyklen sind
nicht nach außen orientierte Render-Normalen. Geometrie und
Projektion bleiben getrennt. Abnahmetests: V/E/F, Euler,
gleichlange Kanten, regelmäßige Flächen, Vertex-Grad, genau zwei
Flächen pro Kante, deterministische Wiederholung.

**Super-Idee — Geometry Atlas Passport:** Ein domain-separierter
SHA-256-Pin bindet die feste Template-Reihenfolge, exakten
Koordinaten, Kanten, Flächen und Gitterprofil-ID. Er ist ein
Offline-Artefakt-Pin (kein AppHash- oder Quellenbeweis). Das
Gitterprofil ist eine Kennung, nicht ein Hash des gesamten
Algorithmus. Für spätere 100-Block-Passports müssen zusätzlich
Code-/Regelversion, Referenzvektoren, Quellen und Restore-Artefakte
gebunden werden. Damit kann KI geometrische Hypothesen und
historische Darstellungen gegen denselben Atlas prüfen.

Dateien: flower_lattice.go, platonic.go, flower_atlas_test.go
unter chain/x/pyramid/geometry. Keine Anwendungseinbindung,
keine Geometrie-basierten Rewards. Neue Go-CI erforderlich.


## 10. Celestial Registry V1 und Sommerdreieck

Erster offline-Katalog mit vier realen Sternen. Manuelle Übertragung
aus SIMBAD (CDS, Strasbourg, gespiegelt bei Harvard), 22.12.2026,
ICRS Positionen zur Epoche J2000.0, Bibcode 2007A&A...474..653V.
Nur numerische Ausgangspositionen und Quellenverweise, keine
vollständigen Quelldateien, keine neu verifizierte Messung oder
Lizenzfreigabe eines Gesamtkatalogs. RA-Zeitsekunden mal 15000,
Dec-Bogensekunden mal 1000 ergeben mas, nächster Integer, Halbwert
aufwärts (diese vier Dec-Werte sind positiv).

| Stern | ID | RA mas | Dec mas | Quelle |
|---|---|---:|---:|---|
| Deneb | hip:102098 | 1117288727 | 163009220 | [SIMBAD](https://simbad.cfa.harvard.edu/simbad/sim-id?Ident=Deneb) |
| Polaris | hip:11767 | 136636418 | 321350792 | [SIMBAD](https://simbad.harvard.edu/simbad/sim-id?Ident=Polaris) |
| Vega | hip:91262 | 1005245045 | 139621280 | [SIMBAD](https://simbad.cfa.harvard.edu/simbad/sim-id?Ident=Vega) |
| Altair | hip:97649 | 1071704978 | 31925956 | [SIMBAD](https://simbad.harvard.edu/simbad/sim-id?Ident=Altair) |

Rohwerte (h m s / d m s):
- Polaris: 2 31 49.09456 / +89 15 50.7923
- Vega: 18 36 56.33635 / +38 47 01.2802
- Deneb: 20 41 25.91514 / +45 16 49.2197
- Altair: 19 50 46.99855 / +8 52 05.9563

Sommerdreieck (Vega, Deneb, Altair) ist ein Asterismus, kein
offizielles IAU-Sternbild. [IAU-Definition und Beispiel](https://www.iau.org/IAU/Astronomy-FAQs/Constellations.aspx).
Keine offiziellen Grenzpolygone implementiert.

Go-Katalogprofil: ASCII-Text, feste Struct-Feldordnung, kompakte JSON
Bytes ohne LF, uint64/int64 als Dezimalstrings, sortierte IDs und
Kanten, Größenbudgets, eindeutige aktive Kantenendpunkte, strikte
kanonische Dekodierung. SHA-256 mit Schema + NUL als Domain-Präfix.
Nachfolger muss extern gepinnten Vorgänger und laufende Revision
referenzieren, bestehende Stern-IDs erhalten; Deaktivierung explizit.
Quelle und Bibcode pro Objekt. Noch kein eigenständiger
signierter Quellenregister- oder Raw-Artifact-Nachweis.

Projektionsprofil ICRS-Nordpol: Radius = 90° minus Dec, Azimut = RA
(im Explorer im Uhrzeigersinn zu zeichnen). Dies ist keine genaue
Polaris-zentrierte astronomische Transformation. Symbolischer
Polaris-Anker Slot 1 bleibt getrennt vom tatsächlichen Katalogpunkt.
Die Karte nutzt vollständige Ringe aus GrowingSkyExtent.
Sternbildkanten referenzieren IDs statt wechselnder Slots.

**Super-Idee — Celestial Map Passport:** ein zusätzlicher Hash bindet
den Katalogpin, das Projektionsprofil, die gespeicherte historische
Extent und die deterministisch neu berechnete Karte. Der Pin wird
aus Originaldaten erzeugt, nicht aus behaupteten Slot-Koordinaten.
Externe Chain-/Range-Anker, Quelle, Freigabe und Archive fehlen
noch als authentifizierte Integration. Die historische Extent muss
bei Wiederholung exakt erhalten bleiben. Ein Katalogpin bleibt bei
Wachstum gleich, der Kartenpin ändert sich. Keine astronomische
Messgenauigkeitssteigerung aus einem feineren Slot-Raster ableiten.

Nächste Schritte: reproduzierbare Quellenaufnahme mit Originalbytes,
Quellen-/Lizenzrevision, unabhängige Python-Referenzvektoren,
offizielle IAU-Grenzen, separate JPL-Horizons-Ephemeriden mit
Beobachter, Zeitstandard und Referenzrahmen
(https://ssd.jpl.nasa.gov/horizons/manual.html), Explorer-Integration.
Keine Zeitfortschreibung der J2000-Positionen ohne Eigenbewegungsmodell.
Neue Go-CI erforderlich. Keine Konsensintegration.


## 11. Celestial Source & Recovery Engine

Neue Offline-Schicht unter chain/x/pyramid/celestial/source.go.
Ein versioniertes Quellenmanifest bindet den Katalogheader, den
erwarteten Kataloghash und eine sortierte Liste von Artefakten:
stabile ID, URL, Revision, Lizenzvermerk, Herkunft, Adapter-ID,
Bytezahl und SHA-256 der exakten Bytes. Nur registrierte lokale
CSV-Profile (star-mas-csv-v1 und asterism-edge-csv-v1), keine
ausführbaren Plugins oder Netzwerkzugriffe. Stern- und Kanten-IDs
werden aus den Quellen rekonstruiert, nicht aus behaupteten
Slotwerten. Grenzen: 256 Artefakte, 2 MiB je Artefakt, 16 MiB
gesamt, weiterhin 10.000 Sterne und 256 Figuren / 4.096 Kanten.

Die erste Erprobung verwendet aus dem bestehenden vier-Sterne-
Katalog abgeleitete CSV-Bytes; Herkunft ausdrücklich derived-study,
Lizenzstatus unreviewed. Keine originalen Provider-Dateien,
keine bestätigte Lizenz, keine authentifizierte Messung.
Neue Quellenadapter sind durch einen neuen geprüften Profilvertrag
erweiterbar; echte SIMBAD-/Gaia-/IAU-/Horizons-Importe bleiben offen.

**Super-Idee — Celestial Recovery Passport:** bindet den Quellenpin,
Katalogpin, exakten Geometry Atlas, Kartenpin und den historischen
Slot-Präfix. RestoreMap fordert einen extern gesicherten Passport-
Pin, prüft die exakten Quellenbytes, rekonstruiert den vollständigen
Katalog und berechnet Atlas und Sternkarte erneut. Tests prüfen
bytegenauen Katalog, Genesis/1000-Jahre-Sicht, fehlende/zusätzliche/
manipulierte Dateien, geänderte Inhalte trotz neuem Artefakthash,
falsche Pins, unzulässige Adapter und historische Wiederholung.
Hashes sind keine Signaturen, keine Speicherungsgarantie und keine
AppHash-Proofs. Authentifizierte Chain-Anker, archivierte Originale,
Berechtigung, externe Replikate und 100-Block-Keeper bleiben offen.

Sternbilder weiterhin nur Asterismen, nicht die 88 IAU-Grenzregionen.
Ephemeriden (Zeitstandard, Beobachter, Referenzrahmen, Zeitfenster)
als getrenntes nächstes Paket. Kein Mainnet-Wiring oder Migration.


## 12. Wandering Stars & Temporal Geometry V1

Neue separate Ephemeriden-Schicht: Sonne (NAIF 10), Merkur (199),
Venus (299), Mond (301), Mars (499), Jupiter (599), Saturn (699).
V1 verwendet Körperzentren, nicht Planetensystem-Baryzentren.
Zeitprofil: ganze TT-Sekunden relativ JD 2451545.0 TT, geozentrisch,
astrometrische RA/Dec im ICRF; keine lokale Horizontkarte.
[JPL Horizons Manual](https://ssd.jpl.nasa.gov/horizons/manual.html)
dokumentiert TT für Observer Tables und astrometrische ICRF-Winkel.
Konvertierungen aus UTC, TDB oder Blockzeit sind nicht implizit.
Virtuelle 360-Block-Rotation bleibt reine Anzeige.

Ein Manifest bindet Profil, Datensatz-ID, Revision, Vorgänger,
Quellen-URL/-Revision, Evidenzklasse, Lizenzvermerk und exakte
CSV-Bytes. V1 verlangt pro Zeitpunkt genau sieben sortierte
Körper-IDs; strikt aufsteigende ganzzahlige Zeitstempel,
kanonische Winkel in mas, max. 2 MiB / 35.000 Zeilen.
Nur exakt vorhandene Zeitpunkte zulässig; keine Interpolation,
Extrapolation oder stillschweigende Ersetzung fehlender Daten.
Neue Datenrevisionen müssen einen extern gepinnten Vorgänger
referenzieren. Rohdatenbeschaffung/Quellenauthentizität separat.

**Super-Idee — Temporal Map Passport:** kombiniert den bereits
geprüften statischen Recovery-Passport mit einem gepinnten
Ephemeridenfenster, dem ausgewählten Zeitpunkt und der neu
berechneten beweglichen Slot-Karte. So kann KI Geometriewachstum,
Katalogrevision und zeitliche Änderung getrennt untersuchen.
TemporalMapDigest berechnet alle Positionen erneut. Ein Hash
beweist weder Beobachtung noch physikalische Wahrheit.

Erste Tests sind ausdrücklich synthetisch (example.invalid),
drei Zeiten mit je sieben künstlichen Winkelpaaren einschließlich
360°-Naht. Keine realen Planetenpositionen importiert.
Die statischen Sternwinkel bleiben auf der Katalogepoche J2000;
kein behaupteter zeitgleicher Beobachtungszustand ohne
Eigenbewegung/Referenzrahmen-Modell. Später echter Horizons-Adapter
mit archivierten Antwortbytes, Parameter-/Zeitkonversion,
Quellennachweis, unabhängigen Vektoren und separater Freigabe.
Neue Go-CI erforderlich; keine SDK- oder Live-Integration.


## 13. Horizons Source Archive V1

Offline-first Python-Adapter chain/scripts/horizons_archive.py.
JPL API v1.3: https://ssd-api.jpl.nasa.gov/doc/horizons.html .
Explizite Abfrage der sieben NAIF-Körperzentren, CENTER=500@399,
OBSERVER, TIME_TYPE=TT, TLIST_TYPE=JD, QUANTITIES=1,
REF_SYSTEM=ICRF, ANG_FORMAT=DEG, CAL_FORMAT=JD, CSV_FORMAT=YES.
V1 beschränkt TLIST auf bis zu 32 sortierte ganze J2000-Tage
(+/-36525), also exakt darstellbare TT-Sekunden. Kein UTC- oder
Kalender-Rundungsproblem, keine behauptete allgemeine Zeitabdeckung.

Capture ist ein ausdrücklicher lokaler CLI-Aufruf, keine Node-/CI-
Netzwerkabhängigkeit. Sieben sequentielle HTTPS-Anfragen, keine
Redirects, Antwortgröße begrenzt. Antwortbytes, vollständige
Request-URLs, API-Version, Zeitliste, Lizenzvermerk und SHA-256
werden archiviert. Neue Verzeichnisse, kein Überschreiben.
Der Parser akzeptiert nur die erwartete API-Signatur, Zielkörper,
geozentrisches Zentrum, Gradformat, JDTT/ICRF-Spalten, exakte
Zeitdeckung und vollständige Frames. Bei verändertem Providerformat
scheitert er geschlossen; Formatprüfung anhand echter Antworten
bleibt ein gesondertes Gate. Decimal-Rundung auf mas (Halbwerte
weg von Null, RA-Naht nach Rundung modulo 360°).

**Super-Idee — Source Replay Capsule:** ein extern zu sichernder
domain-separierter Archivpin bindet Requests und Antwortbytes.
Offline normalize rekonstruiert das vorhandene Go-EphemerisManifest
und CSV samt Pin. Die Antwortbytes werden nicht als signierte
Messung verstanden. Ein API-Fingerabdruck ist kein Ephemeriden-
Versionsbeweis; die Provider-Metadaten bleiben im Originalarchiv.
Keine automatische Aktivierung. Evidence normalized-unreviewed
bei Capture, synthetic-test bei Provider-förmigen Testvektoren.

Beispiel vom Repo-Root (neue lokale Verzeichnisse):

~~~bash
python3 -B chain/scripts/horizons_archive.py capture \
  --day 0 --day 1 --day 2 --archive "$HOME/inpinity-horizons-j2000"
python3 -B chain/scripts/horizons_archive.py normalize \
  --archive "$HOME/inpinity-horizons-j2000" \
  --expect EXTERN_GESICHERTER_ARCHIVPIN \
  --output "$HOME/inpinity-horizons-j2000-normalized"
~~~

Der direkte API-Abruf war in der Entwicklungsumgebung nicht
verfügbar. Keine echten Providerantworten aufgenommen. Neue
CI führt Offline-Python-Tests und einen Python->Go-Vektor durch,
ohne externe API. Geozentrische Astrometrie ist ein dokumentiertes
astronomisches Modell; die flache Visualisierung bleibt getrennt.
Providerintegration, echte Datenprüfung, IAU-Grenzen, Explorer,
AI-Checkpoint und On-chain-Freigabe offen. Keine Migration.


## 14. Constellation Engine – 88 Regionen und Roman-Atlas

Reale Referenzdaten aus Astropy-Commit 859c5de8489f6e115d2672aff21be24dacd377b3, Roman 1987,
CDS VI/42, DOI 10.1086/132034. 357 Regeln, 88 offizielle Kürzel,
Originalbytes und Lizenz/Quellenhinweise unter celestial/data.
Git-Blob-Identitäten werden geprüft; SHA-256 Atlas-Pin bindet
Quellenbytes, Profil, Namen und Regeln. Zwei Anzeigeschreibweisen
korrigiert (Chamaeleon, Ophiuchus), Originaldateien unverändert.

B1875-Positionen sind Pflicht. Keine direkte Klassifikation von
ICRS/J2000 ohne unabhängig getestete Transformation. Gerundete
Tabellenwerte (4 Dezimalstellen in Stunden/Grad) ohne Float in mas.
Untere RA-Grenze inklusive, obere exklusive, Dec-Schwelle inklusive,
erste passende Regel; Pol-RA auf Null gesetzt. Keine Behauptung
millibogensekundengenauer offizieller Delporte-Grenzen.
Regionen bleiben getrennt von Asterismen und historischen Figuren.

**Super-Idee — Constellation Evidence Atlas:** eigener versionierter
Regionspin für zukünftige Knowledge-Passports. Für belegten Sternbezug
Originalkoordinate, Transformationsprofil/-evidenz, B1875-Winkel,
Regionspin und Randunsicherheit binden. Keine Konsensrechte.
Unabhängige JS-Prüfung: 47200 Schwellenzellen und alle 88 Kürzel.
Go-Tests für Abdeckung, Pole, Beispiele, Grenzen und Hash-Replay.
Beispielvektoren sind aus der Tabelle abgeleitet, kein unabhängiger
astronomischer Wahrheitsnachweis. Neue CI erforderlich. ICRS-Transform,
Delporte-Polygone, historische Figuren, echte Horizons-Daten, Explorer
und On-chain-Integration offen. Keine Migration.


## 15. Celestial Explorer V1 — Offline Study

Lokale Bridge /explorer/celestial.html, Navigation Celestial, strikt
allowlisted lokale Katalog-/Namensdateien. Kein Node-/Netzwerkzugriff,
keine Schreibroute. Canvas mit 360 Sektoren, Flower-Gitter, vier
Katalogsternen, Sommerdreieck, symbolischem Polaris-Anker, Sternwahl,
Rotation, Genesis/10/100/1000-Jahre-Modell, 88 Regionsnamen mit Suche.
BigInt-Projektion nach PFCS-Formeln; Rendering-Floats nur visuell.
Browser prüft Eingaben, berechnet Katalog-Bytepin und kennzeichnet
alles unverified study. Kein authentifizierter Slot-Präfix, keine
ICRS→B1875-Klassifikation, keine realen Ephemeriden. Flower-Gitter
exemplarisch, nicht alle Ringe materialisiert. Platonic-3D-Viewer offen.

**Super-Idee — Celestial Study Export:** lokaler JSON-Export bindet
Katalog-Bytepin, Projektionsprofil, Modell-Extent, reine Anzeigerotation
und berechnete Sternslots. Kein Recovery-Passport, keine Signatur oder
On-chain-Evidenz; dient später als überprüfbarer AI-Eingang.
Neue CI erforderlich; keine Migration.


## 16. Celestial Explorer V2 — Geometry Studio

Zoom 1–8x um Ursprung oder ausgewählten Stern, einstellbares Flower-Beispielgitter (1–8 Ringe), unabhängiger orthografischer Viewer aller fünf platonischen Drahtmodelle mit zwei Rotationsachsen. Exakte Z[phi]-Koordinaten und Kanten in einem lokalen Wireframe-Artefakt, Browser-Floats nur Rendering. Flächenanzahl aus Euler für diese bekannten Körper; keine Face-Normalen. Go-Referenzabgleich und Browser-Tests erforderlich. Export V1 bleibt unverändert: Zoom/Ansicht sind keine Wissens- oder Konsensdaten. Keine Live-Migration.

**Super-Idee — Geometry View Separation:** astronomische Anzeigerotation, Kartenkamera und 3D-Körperrotation sind getrennte visuelle Zustände. Keine verändert die kanonische Slot-Adresse oder den Atlas.


## 17. Astronomical Time Navigator V1

Lokaler Browserimport des normalisierten EphemerisManifest/CSV plus separat gesicherter Manifestpin. Strikte kanonische Bytes, SHA-256, sieben Körper je Zeitpunkt, exakte TT-Sekunden, Winkel- und Größenlimits; kein Upload und keine stillschweigende Interpolation. Separates Canvas der beweglichen Körper, übernimmt Modell-Extent und visuelle Rotation, keine gleichzeitige Sternbeobachtung behauptet. Expliziter synthetischer Demo-Modus, Quellenstatus sichtbar, fehlerhafte/ersetzte Eingaben löschen vorherige Ansicht. **Super-Idee — Time Evidence Lens:** Zeitwahl und Geometriewachstum bleiben unabhängig, jedes angezeigte Frame trägt Evidenzklasse, Pin und Zeit. Keine reale Providerantwort oder On-chain-Freigabe; CI erforderlich.


## 18. AI Celestial Laboratory V1

Read-only Modul im bestehenden chain/ai-engine/knowledge, CLI celestial-lab. Benötigt extern gesicherten Katalog-Bytepin und drei explizite Stern-IDs. Kleine lokale Analyse (4–24 aktive/registrierte Sterne): alle Paarwinkel als sphärische atan2-Abstände, gerundet auf Bogensekunden; exakte Integer-Slotprojektion separat. Vorab im Policy-Profil festgelegte approximierte π-/φ-Zielwerte, längste/kürzeste Dreiecksseite, 1 % relative Toleranz, alle übrigen Dreiergruppen desselben Katalogs als Vergleich. Quantisierung/Float nur beschreibend; keine plattformübergreifende Konsensarithmetik. Keine p-Werte, keine unabhängigen Holdouts; vier ausgewählte Sterne erlauben keine statistische oder physikalische Aussage.

**Super-Idee — Hypothesis & Counterexample Receipt:** Policy-, Katalog- und Report-Commitment über vorhandene pyramid_language.commitment, explizite Gegenproben und review_required. Keine Lernmutation, Promotion, Belohnung oder Konsensintegration. Externe Quellenfreigabe, unabhängige Holdout-Daten und autorisierte Aktivierung bleiben Pflicht. CLI verwendet keine privaten Wissensdatenbanken. Browser-Integration und Knowledge Continuity folgen getrennt. Neue CI erforderlich.


## 19. AI Celestial Explorer V1

Bestehende loopback AI-Bridge, read-only POST celestial-lab, feste vier Stern-IDs, drei eindeutige IDs, vier Modell-Extents und Katalogpin. Kein benutzerdefinierter Pfad, keine privaten Ledger, keine externe Anfrage. Same-origin/Host/Header, JSON-Größe, bestehende Semaphore und CLI-Zeitgrenze. Browser zeigt Winkel, π/φ-Abweichungen, alle alternativen Dreiergruppen, Modell-Slots, Reporthash und Einschränkungen. Lokaler Katalogpin ist kein unabhängiger Quellenbeleg. Browser prüft Reportidentität und vorhandenes commitment-Format, löscht alte Ergebnisse bei Eingabeänderung, exportiert lokalen Reviewbericht. **Super-Idee — Counterexample View:** alternative Dreiecke und abgelehnte Toleranztests bleiben genauso sichtbar wie der ausgewählte Befund. Keine Lernaktivierung. Bridge- und echte Browser-Tests ergänzt, CI offen.


## 20. Symmetry Intelligence V1 — exact D6 Flower patterns

Repair section 19 browser report hash domain: existing Python language-report-v1 uses literal backslash-zero, not NUL; preserve existing report commitments. Catalogue domain unchanged. New read-only CLI flower-symmetry in existing knowledge package: 1–32 distinct bounded axial cells, six clockwise rotations and six reflected rotations, squared origin norms and pair distances in exact integer arithmetic, lexicographically minimal orbit representative, stabilizer and orbit-size product 12. Addresses remain Flower lattice indices, not Pyramid slots. **Super-Idee — Symmetry Fingerprint:** equivalent rotated/reflected shapes share a pattern pin, while input-specific report and original indices remain distinct. No translation invariance, no astronomical or learning claim. Tests and new CI required.


## 21. Knowledge Continuity study archive

Celestial hypothesis and Flower D6 reports are first adapters in the bounded offline 100-block study archive. Original catalogue bytes and study requests are retained; both reports are replayed before accepting a passport. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-continuity-engine-v1--replayable-research-archive). No automatic promotion, active AI restore, verified height or on-chain integration.


## 22. Genome V3 recovery link

Existing selected V3 artifacts can be captured locally, revalidated and restored into a separate directory. A distinct link binds the recovered genome root to an offline study passport without changing its history. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#genome-v3-recovery-adapter--selected-snapshot-only). No proof of historical chain inclusion or active AI restoration.


## 23. Infinite Knowledge Archive — content reuse

Celestial and Flower study passports can be archived in linked immutable pages with separately addressed reusable research content. Historic lookup verifies the selected full prefix. Original passport hashes remain unchanged. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#infinite-knowledge-archive-v1--paged-content-addressed-study-history). No active AI restore, chain inclusion or astronomical source validation implied.


## 24. Knowledge Verification Bridge

The existing Go commitment verifier now checks the archive page chain, original passport identities and content hashes independently from Python. Semantic replay of Celestial and Flower studies remains in Python. No live chain anchor, active AI mutation or on-chain commitment. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#independent-go-study-verification).


## 25. Knowledge Merkle Index and portable witness

A derived local index binds historical Celestial/Flower study windows, passport/content pins and containing pages into the existing ordered-v1 Merkle algorithm. Python and Go verify an individual membership proof against a separately retained index manifest pin. Original hashes unchanged. No semantic replay by the proof alone, authenticated absence, live block anchor or active learning claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-merkle-index-v1--verified-archive-membership).


## 26. Signed Knowledge Anchor V1

A separate offline association binds a portable Celestial/Flower study witness to an authenticated H/H+1 header pair relative to an external successor hash. AppHash after H is read from H+1. No proof of prior knowledge existence, genesis state, on-chain inclusion or activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#signed-knowledge-anchor-v1--historical-association-not-publication).


## 27. Native Knowledge Keeper candidate

The existing AI keeper now has an isolated private checkpoint transition binding a portable study witness and actual SDK inclusion height into an immutable historical record. The original study window remains separate; gaps do not stop block production. No message service, scheduler, active learning or production wiring. Legacy genesis export rejects populated checkpoint state until a versioned codec exists. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#native-knowledge-keeper-v1--isolated-storage-transition).


## 28. Versioned checkpoint recovery candidate

The isolated AI keeper can export a separately pinned combined state archive and stage an exact byte-for-byte roundtrip import, preserving original window and inclusion heights and legacy Genome V3 registration. The legacy AppModule genesis hook remains fail-closed for checkpoint state. Actual state-proof authentication, signed admission and production integration remain open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#versioned-knowledge-checkpoint-recovery-v1).


## 29. Authenticated knowledge message candidate

The isolated AI service now declares a signer-annotated checkpoint submission and exact-window query, with bounded proof admission, provisional gas and expected predecessor pin. DIRECT signature and router tests are prepared; actual node transaction delivery and authenticated state proofs remain open. Tagged CI test selection now includes checkpoint recovery tests. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#authenticated-knowledge-message-candidate-v1).


## 30. Signed Knowledge Transaction Drill

The isolated AI app test harness now prepares real Python window-100 evidence and a separate test-account authority overlay for signed SDK ABCI admission, rejection, atomic rollback, committed storage and cold DB recovery with matching next AppHash. Not live CometBFT broadcast or authenticated state proof. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#signed-knowledge-transaction-drill-v1).


## 31. Knowledge State Proof V1

A fixed AI-store proof binds a canonical checkpoint record and portable witness to the AppHash after its actual inclusion height, distinct from its historical 100-block window. Signed successor verification is relative to an external pin. Prepared ABCI committed-store and recovery proof tests; real-network positive proof and independent trust remain open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-state-proof-v1--exact-committed-record).


## 32. Gap-aware Knowledge Scheduler

Explicit offline planning identifies eligible 100-block study windows, captures only the latest eligible window, prioritizes existing pending archive evidence and exports a replay-checked unsigned work envelope. Observations are supplied, not authenticated. No retroactive fabricated snapshots, automatic transaction or active learning. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-scheduler-v1--explicit-offline-work-planning).


## 33. Proof-backed Knowledge Observation

The scheduler can receive an advisory plan from a verified historical signed-header sequence and a nonempty keeper head/record proven against one AppHash. Locally replayed passport/content must agree with the keeper record or reconciliation is required. No empty-head proof, global tip freshness, autonomous submission or active AI claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#proof-backed-knowledge-observation-v1--nonempty-keeper-head).


## 34. Knowledge History Center

Local Explorer now imports public research page/content objects, reconstructs historical passport integrity and verifies optional portable membership against a separate index pin. History/search/detail/export labels distinguish archive evidence from scientific replay and on-chain authentication. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-history-center-v1--local-evidence-inspection).


## 35. Authenticated Empty Keeper

Whole-prefix IAVL nonmembership and AI multistore proof establish the absence of checkpoint keys at an externally anchored historical state, rather than assuming a missing head pointer means empty. Explicit absence observation and advisory first-cycle planning are added. No automatic signing, global freshness claim or migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#authenticated-empty-keeper-v1--namespace-nonmembership).


## 36. Real Network Knowledge Cycle candidate

The disposable four-validator AI overlay drill connects authenticated empty checkpoint namespace, actual 100-block scheduler planning, public study capture and Merkle witness, signed SDK submission and successor-root transaction/state proofs with local archive reconciliation. New network CI acceptance required. No live migration or active AI claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#real-network-knowledge-cycle-v1--disposable-four-validator-drill).


## 37. Continuous Knowledge Evolution candidate

First network cycle fully CI-passed, window 100 included at 105. Multi-epoch fixture extends to 200/400/500, deliberately skips 300, verifies rolling header lineage, content reuse and predecessor pins, and rechecks every historical record on the restarted validator. New multi-epoch CI required. No active AI claim or migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#continuous-knowledge-evolution-v1--multi-epoch-network-continuity).


## 38. Persistent Observation Journal

Immutable policy-pinned paired header/state proof segments preserve the verified observation horizon across process restarts. Replay re-verifies every segment against its prior retained anchor; historical validity is explicitly distinct from current freshness. Bounded journal and new recovery tests, no automatic submission or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#persistent-observation-journal-v1--replayable-retained-horizon).


## 39. Knowledge Evidence Vault

Multi-epoch network CI passed with four admitted checkpoints, two content identities and historical proofs after validator restart. Portable bounded public evidence package binds the selected research archive and observation journal with exact successful SDK transaction evidence at each inclusion successor. Full replay and fresh-directory recovery candidate; new CI required. No active AI claim or migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-evidence-vault-v1--portable-verified-public-history).


## 40. Active Lesson Core Snapshot

The actual existing local learning ledger can be captured with independent pins, replayed and restored into a separate SQLite database, including derived contexts, review schedules and feature-index commitments. A distinct private salted association to a verified public history window is prepared; it does not prove learning existed at that window or activate or store it on chain. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-lesson-core-snapshot-v1--private-recoverable-learning).


## 41. Active Knowledge Memory Snapshot

Private evidence ledger replay preserves the existing Memory checkpoint and review history. Selected recall evaluation/curriculum objects are recovered by original pins and adaptive schedules rebuilt. Other dependencies and full active AI state remain open. No public plaintext, activation or migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-knowledge-memory-snapshot-v1--evidence-and-recall-continuity).


## 42. Private Visual Knowledge Continuity

Existing visual descriptors and review history plus explicitly exported browser Vision models (including Perspective DNA) can be separately captured and restored into a private directory. Preserve review sequence watermark and original validator semantics; no original rasters, historical review replay, atomic cross-store capture or live activation. Mobile InpImage layout correction and new CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-visual-memory-snapshot-v1--private-dual-store-recovery).


## 43. Dictionary Source Continuity

Retain exact imported source bytes, original line and language identifiers, normalized lexical entries and rejected records through existing Registry replay and three ordered table commitments. A detached manifest pin selects the local source package. Upstream corpus/source truth, model artifacts and unified active recovery remain separate; no live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-dictionary-source-recovery-v1--original-source-replay).


## 44. Model Artifact Continuity

Existing Bigram and evolved NGram models are recovered with their original report hashes and parent dependencies through deterministic replay of a separately pinned dictionary source package. Training/test and evaluation data are compared, without automatic promotion or independent benchmark claims. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-model-artifact-recovery-v1--character-model-dependency-replay).


## 45. Unified Private Genome Manifest

Five selected private recovery components and optional historical Genome V3 retain original pins and model-to-dictionary dependency under a distinct ordered Merkle manifest. Build and verify replay the original component verifiers; isolated restore and declared-component membership proofs are provided. No atomic capture or full AI state claim, encryption or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#unified-private-genome-manifest-v1--selected-recovery-composition).


## 46. Coordinated Private Genome Capture

Four existing SQLite stores are reserved against normal writers before copying, then the five-component recovery pipeline runs on isolated copies. A separate pinned local receipt records the reported barrier interval and manifest identity. Browser/external dependencies remain separately verified; no global atomic capture, independently authenticated time, active AI admission or migration. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#coordinated-private-genome-capture-v1--sqlite-writer-barrier).


## 47. Encrypted Private Knowledge Vault

Native age v1 recipient encryption transports the coordinated private Genome without altering original hashes. Bounded fixed-file inventory, detached ciphertext and original private pins, complete authenticated decryption and semantic replay precede isolated plaintext-package recovery. Separately protected recovery recipient, no threshold key sharing or live activation. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#encrypted-private-knowledge-vault-v1--native-age-transport).


## 48. Native Private Genome Commitment candidate

A private random-nonce opening binds verified encrypted recovery to network, authority, closed window and predecessor. Only the opaque hash and public chronology enter the separate candidate keeper, with bounded admission window and gap tracking. Old genesis exports fail closed; versioned recovery and authenticated SDK/network integration remain open. No live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#native-private-genome-commitment-candidate-v1--opaque-admission-core).


### 48A. Complete Private Genome Genesis Archive (Phase 49A)

Versioned isolated archive binds exact previous public checkpoint export bytes/pin, original model and receipt state, and private opaque history with original heights, gaps and predecessors. Cached import commits only after byte-identical complete re-export. No live migration or actual private SDK admission; new CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49a--complete-private-genome-genesis-archive-candidate).


### 48B. Isolated Private Genome SDK Admission (Phase 49B)

Existing tagged AI protobuf services gain opaque private commitment submission, exact record/head reads and a provisional fixed admission gas charge. Correct tagged test selection and extend signed ABCI paired-state drill. New CI required; no production registration, private state proof or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49b--isolated-private-genome-sdk-admission).


### 48C. Private Genome Cryptographic State Proofs (Phase 49C)

Prefix-8 membership, same-root head and whole-prefix absence use existing IAVL and multistore verification. Signed successor/adjacent observations require retained external anchors. Extend actual ABCI proof and cold restore regression; no private opening, semantic truth or independently authenticated genesis proof. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49c--private-genome-cryptographic-state-proof-candidate).


### 48D. Four-Validator Private Genome Network (Phase 49D)

Extend the existing disposable network with actual signed opaque private transactions, independent parallel lineage, skipped window, prefix-8 state and signed-header proof checks and validator restart recovery. Synthetic opening fixtures only; no real private archive or independent chain trust in this drill. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49d--four-validator-private-genome-continuity-drill).


### 48E. Proof-backed Private Knowledge Cycle (Phase 49E)

Explicit signed-head observations select the next eligible window and bind a private recovery opening to exclusive outbox work. Reconcile against a later linked observation, retaining the original nonce and rejecting conflicting or expired work. No unattended signing, broadcasting or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49e--proof-backed-private-knowledge-outbox-candidate).


### 48F. Encrypted-to-Network Recovery Integration (Phase 49F)

The first private network commitment is prepared from an actual encrypted synthetic coordinated Genome through the immutable outbox. After signed admission and validator restart, the recovery identity and encrypted replica must restore the five supported components and match the original authenticated opaque record. Later test windows retain random opening fixtures. New CI required; no owner data or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49f--encrypted-to-network-recovery-integration).


## 50. Knowledge Evolution Dashboard (50A)

Public and private heads observed at the same signed root are projected by a local replay tool into a bounded canonical report. Existing Knowledge History Center gains a separate import and comparison section with detached report pin, exact decimal heights and selected-record gap counts. Browser integrity does not authenticate the producer or replay headers. No private opening, complete history, active learning or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50a--knowledge-evolution-dashboard-paired-observations).


### 50B. Automatic Knowledge Evidence Acquisition

Collect shared signed headers and both namespace proofs from two selected local RPC ports at a bounded common historical height, using an externally retained anchor and matching public witness. Replay existing proof verifiers before publishing original evidence, dashboard projection and detached pins. No private opening, autonomous signing or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50b--automatic-local-knowledge-evidence-acquisition).


### 50C. Sparse Knowledge Epoch Lens

Exact paged 100-block windows, observed records versus referenced predecessors, declared gap intervals and unknown entries; detail selection and distinct observed-head bars. The view inherits the existing report integrity-only browser boundary and never fabricates full history or learning progress. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50c--exact-knowledge-evolution-timeline).


### 50D. Local Knowledge Health Center

Selected verified coordinated or encrypted backup replay yields an allowlisted aggregate report for five components, separate from blockchain observation reports. Private contents and pins excluded; counts remain potentially sensitive. Browser verifies report integrity only. No live-state, intelligence improvement, chain binding or migration claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50d--local-knowledge-health-center).


## 51. Controlled Knowledge Cycle (51A)

Explicit signed-head plan and reviewed source configuration select a local capture, age encryption, two independent recovery replays, local health projection and immutable opaque outbox. Five linked private stage receipts preserve completed work; a final pin identifies the complete cycle. No auto-resume, signing, production autonomy or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51a--explicit-private-knowledge-cycle-orchestrator).


### 51B. Immutable Recovery Frontier

Explicit private stage verification and safe continuation retain original captured state, ciphertext and prepared nonce. Replay both recovery identities and verify existing work before completion; unreceipted artifacts require review. Local cooperating writer lock, no automatic recapture or live admission. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51b--persistent-cycle-recovery).


### 51C. Sealed Continuity Replica

Preserve original ciphertext and encrypt the exact commitment opening/work and completion receipt in a separate age capsule. Both recipients verify selected components before publication; one retained recovery identity and independently retained pins restore the selected state after source loss. Different filesystem devices are not proof of independent hardware. No live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51c--independent-recovery-replicas-candidate).


### 51D. Recovery-Gated Admission Review

Original cycle and replica replay plus fresh signed observation relative to the retained plan anchor. A detached review pin binds selected evidence, opaque commitment and provisional freshness/margin policy; repeat verification before revealing the unchanged unsigned message. No signature, permission or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51d--controlled-unsigned-admission-review-candidate).


### 51E. Multi-Epoch Evolving Ledger Recovery Drill

Four private admitted windows capture actual evolving synthetic lesson state through the existing orchestrator, encrypted replica and two-step signed-evidence review. Guarded test signer only; skipped window 300, historical proof and exact opening/ledger recovery after original cycle loss. Single-host same-device fixture, no production autonomy or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51e--multi-epoch-recovery-gated-signed-knowledge-drill).


## 52. Production Admission Review (52A)

Source-specific read-only release inventory identifies regular app registration, complete application archive, historical authority and long-horizon record capacity as blockers. Fix the 51E disposable interval allowlist failure without changing live timing. No production authorization. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52a--production-readiness-and-release-blockers).


### 52B. Budget Telemetry Without Authority

Measure actual selected local knowledge stages and observed block margins in disposable integration, plus candidate Go handler gas. Measurement output is diagnostic, not consensus input or admission authority. No timing or gas policy change, no live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52b--measured-admission-and-recovery-budgets).


### 52C. Stable Knowledge Principal

The proposed admission policy separates immutable historical governance identity from a narrowly scoped, replaceable operator and revision-bound pause. Pure deterministic candidate and test-only keeper composition preserve original record bytes. No persistent policy or authenticated routing yet. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52c--stable-governance-and-restricted-operator-policy).


### 52D.1. Genesis Continuity Envelope

Versioned complete bounded archive through tagged AppModule genesis hooks, preserving original legacy registry and both checkpoint lineages. Exact same-height re-export and original query payload tests; no independently authenticated genesis or unlimited archive capacity claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d1--complete-tagged-appmodule-genesis-codec).


### 52D.2. Selective History Recovery

Segmented public/private checkpoint transport preserves original window identities, exact record bytes and predecessor cursors. Detached manifest selects bounded segments for independent local verification and exact window lookup. Not chain membership, complete genesis or unlimited archive capacity. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d2--segmented-checkpoint-archive-transport).


### 52D.3. Atomic History Rehydration

Registry-bound segmented genesis restores original checkpoint bytes and pointers into an empty candidate keeper. Exact re-export before cached publication, no live import or unlimited capacity claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d3--segmented-knowledge-recovery).


### 52D.4A. Height-Preserving Daemon Continuity

Actual selected AI daemon export, retained network/height and original record comparison, same-store restart and subsequent signed test admission. No new-genesis or segmented daemon import claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d4a--actual-ai-daemon-export-and-same-store-restart).


### 52D.4B. Cold Successor Trust Boundary

Full disposable application Genesis export with preserved historical AI record identity, bounded safe signing-height fence, fresh databases and new signed consensus anchor. Original source stopped before moving synthetic validator signing state. No continuous historical block lineage or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d4b--full-sdk-genesis-cold-successor-candidate).


### 52D.5A. Revision-Sealed Governance Ledger

Independent persistent policy receipt history with stable governance principal and scoped internal checkpoint admission. Legacy checkpoint routes fail closed once configured; existing complete archives reject policy state until a complete codec is implemented. No live initialization or delegated SDK signature claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5a--persistent-admission-policy-candidate).


### 52D.5B. Governance Continuity Envelope

Versioned complete tagged archive preserves original checkpoint identities and every bounded policy revision. Full transition replay and exact atomic restore retain pause and revocation. No authenticated signer or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5b--complete-governance-history-recovery-candidate).


### 52D.5C. Signer-Bound Scoped Admission

Typed isolated SDK messages separate stable governance administration from authenticated operator admission. Existing revision/window/pause checks preserve historical record identities. Signed ABCI test extension pending acceptance; no regular app activation or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5c--typed-sdk-scoped-admission-candidate).


### 52D.5D. Same-Root Authority Observation

Policy head and immediate predecessor can be checked against one authenticated AppHash; exact initial pause or last transition replay, separate whole-prefix absence proof. Signed-header CLI requires explicit external anchor/time/height. No complete-history or execution authorization. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5d--cryptographic-authority-observations).


### 52D.5E. Two-Peer Same-State Authority Witness

Collect and independently check raw policy and private head evidence from two disposable RPC peers at one retained state root. Same-state binding is not execution permission. Signed policy transitions and mixed-root rejection added to guarded network test. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5e--two-peer-policy-observations-and-outbox-context-binding).


### 52D.5F. Revision-Bound Outbox Seal

Manual scoped admission review joins verified governance and private state, immutable encrypted recovery work and exact delegated unsigned SDK message through a separate review digest. Existing commitment identities remain unchanged. No execution permission or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5f--revision-bound-scoped-knowledge-outbox).


### 52D.5G. End-to-End Scoped Recovery Witness

Guarded disposable network links real scoped outbox review, signed admission and restored encrypted opening. Separate synthetic source; no change to original four learning epochs. No live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5g--scoped-outbox-network-admission-rehearsal).
