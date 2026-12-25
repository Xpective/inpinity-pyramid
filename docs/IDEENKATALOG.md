# INPinity Pyramid Chain — konsolidierter Ideen- und Anforderungskatalog

> **Abend-Audit 25.12.2026:** [Aktuelle Evidenz, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--abend-audit-und-priorisierte-mainnet-konsolidierung). [`de5dc6a`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51817481173/job/160196456332) bestand alle 12 nativen Kandidatentests einschließlich der Vier-Prozess-Migration bei H=90. [Der getrennte Replay von `79c9df8`](https://github.com/Xpective/inpinity-pyramid/actions/runs/51818868252/job/160200878207) bestätigte das Originalarchiv und lehnte alle vier Negativfälle ab. [Batch 01 und Journal](PRODUCTION_HARMONIZATION.md#custody-und-journal-am-25122026) · [Banknachweise und Zahlungsjournal](PRODUCTION_HARMONIZATION.md#banknachweise-und-zahlungsjournal-am-25122026) · [SDK-Journal und wechselnde Citizen-Ansprüche](PRODUCTION_HARMONIZATION.md#sdk-journal-und-wechselnde-citizen-ansprüche) · Im SDK-Test stimmen bei H32 drei Creator-Zahlungen und drei Citizen-Bewegungen mit dem gespeicherten Journal überein. Die Hybrid-Liquidität nutzt getrennte Testwerte. Der gemeinsame Nachweis aller fünf produktiven Quellen bleibt offen. Originalmatrix 106 Teilziele / 267 Teilstände / 18 ohne Abnahme. Scores 70/25/35 bleiben qualitative Produktionsbasis; keine Gate-Schließung.



> **Aktueller Produktionsaudit 25.12.2026:** [Arbeitsfolge, Risiko- und Evidenzmatrix](PRODUCTION_HARMONIZATION.md#25122026--aktueller-produktionsaudit-und-verbindliche-arbeitsfolge). Basis `3be342b`; vorheriger Referenzlauf grün, native EVM bleibt offen. Technisch 70/100, produktive SC 25/100, Mainnet 35/100 (qualitativ). Keine neue Freigabe oder Gate-Schließung. Historische Angaben unten behalten ihren jeweiligen Prüfstand.


> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen) — [Einzelstatus aller 391 Nummern](IDEA_TRACEABILITY_MATRIX.md) mit 36 belegten Teilzielen und 34 ausgewiesenen Teilständen. Eine Architekturentscheidung oder eine Gruppennummer allein erhält keinen Haken.

- **Stand:** Dezember 2026
- **Quellenbestand:** ursprüngliche Projektinhaber-Ideen 1–353; ergänzende Assistentenvorschläge 354–384; vom Projektinhaber angenommene Architektur-Leitlinien 385–391
- **Status:** Konsolidierter Katalog, keine pauschale Implementierungsfreigabe
- **Leitentscheidung:** [ADR-0001 — PYRAMID-FIRST](ADR-0001-PYRAMID-FIRST.md)
- **Einzelverfolgung:** [IDEA_TRACEABILITY_MATRIX.md](IDEA_TRACEABILITY_MATRIX.md) (erste Einzelzuordnung aller Nummern 1–391; kein abgeschlossenes Voll-Audit)
- **Erweiterungen:** [Ideen 295–350](IDEENKATALOG_ERWEITERUNG_295-350.md), [Ideen 351–353](IDEENKATALOG_ERWEITERUNG_351-353.md), [Assistentenvorschläge 354–371](IDEENKATALOG_ERWEITERUNG_354-371.md), [Moduloptimierung 372–384](PYRAMID_MODULE_OPTIMIZATION_372-384.md), [angenommene Leitlinien 385–391](IDEENKATALOG_ERWEITERUNG_385-391.md)

> Die Nummern bilden den konsolidierten Projektkatalog ab. Herkunft und Status der ursprünglichen Projektinhaber-Ideen, der Assistentenvorschläge und der angenommenen Architekturprinzipien werden getrennt ausgewiesen. „Vorgeschlagen“ bedeutet nicht beschlossen. Alles Weitere benötigt Spezifikation, Sicherheitsprüfung und Freigabe.

## Vollständigkeit und Pflege des Ideenbestands

Der nummerierte Bestand ist auf sechs Dokumente verteilt: 1–294 (dieser Katalog), 295–350, 351–353, 354–371, 372–384 und 385–391. Die ursprünglichen Projektinhaber-Ideen 1–353 bleiben vollständig erhalten. Die Nummern 354–384 sind separat als Assistentenvorschläge gekennzeichnet. Die sieben Leitlinien 385–391 wurden vom Projektinhaber als Architekturprinzipien angenommen; sie ersetzen keine Originalidee und erteilen keine Implementierungs- oder Konsensfreigabe. Bestehende Ideen dürfen nicht stillschweigend entfernt, umnummeriert, zusammengelegt oder durch neue Vorschläge ersetzt werden. Status, Abhängigkeiten und Abnahmekriterien sind vor jeder Umsetzung gegen den jeweiligen Quelltext zu prüfen.

## Status-Legende

- **BESTÄTIGT:** Architekturentscheidung ausdrücklich bestätigt.
- **V1-KERN:** für den ersten funktionsfähigen Chain-Kern erforderlich.
- **SPÄTER:** mögliche spätere Protokollfunktion, eigene ADR/Spezifikation erforderlich.
- **OFFEN:** wichtige Parameter oder Semantik ungeklärt.
- **AUS V1.0 AUSGESCHLOSSEN:** ausdrücklich nicht Teil von v1.0.
- **VERWORFEN/ERSATZ NÖTIG:** in der vorliegenden Form widersprüchlich oder technisch nicht belastbar.

## 1. Pyramidenstruktur und Genesis (Ideen 1–33)

### 1.1 Geometrie — V1-KERN

1. Mathematisch unendliche Pyramide als abstrakter Zustandsraum.

   - [x] Virtuelle Integer-Geometrie, inverse Indexzuordnung, Genesis-Abgrenzung, lesender Node-HTTP-Adapter und Testquellen eingebunden.
   - [x] Lokal auf 507a6fb: 1.535.284 Fuzz-Ausführungen und fokussierte Geometrie-/Merkle-/Keeper-Tests bestanden.
   - [x] CI und lokale Live-Abnahme auf 22d53cc der korrigierten Transport-Integration. Kein State außerhalb der Genesis; keine Konsensänderung. Siehe [Spezifikation](02_SPEC_PYRAMID.md#idee-001--virtuelle-geometrie-und-lesender-node-zugriff).
2. Reihe n enthält 2n−1 Slots.
3. Reihe 1 enthält genau einen Slot.
4. Jede Reihe wächst um zwei Slots.
5. Position p liegt im Bereich 1 bis 2n−1.

   - [x] 002–005: vorhandene Geometrie durch gemeinsamen Reihenvertrag, inklusive Indexgrenzen und Origin-Kennzeichnung in der Node-API ergänzt.
   - [x] CI und lokale Live-Abnahme 22d53cc; vorhandene Teilzielnachweise bleiben gültig.
6. Mittelachse ist p=n.

   - [x] Kanonisches Achsenprädikat, signierter Abstand, Spiegelindex, vertikale Navigation und lesende Node-API implementiert.
   - [x] CI und lokale Live-Abnahme 22d53cc der Achsenrelationen. Keine Sonderrechte; Rarity-Konflikt 24/387 in lesender V1 aufgelöst.
7. Die mathematische Geometrie ist nach unten unbegrenzt.
8. Das v1.0-Genesis-Commitment umfasst genau 1.000.000 Slots in Reihen 1–1000.

### 1.2 Pi-/Phi-Ziffern — V1-KERN

9. Genesis-Ganzzahlziffer Pi=3.
10. Genesis-Ganzzahlziffer Phi=1.
11. Für row≥2: `digit_index=(row−1)^2+position−2` (nullbasiert).
12. Jeder Slot enthält Pi- und Phi-Ziffer als je ein Byte (Werte 0–9).
13. Ziffernzuordnung ist deterministisch und durch Genesis-Artefakte/Commitment prüfbar.

   - [x] 007–013: kanonischer Slot-Snapshot, Produktionsroot-Pin, Slot- und Proof-HTTP-Adapter mit begrenztem RAM-Baum und Ablehnung virtueller Ziffern implementiert.
   - [x] Unabhängiger Python-Client-Verifier mit verpflichtendem Root/Count/Index und Mutationstestquellen.
   - [x] CI, lokale Live-Abnahme und unabhängige Proof-Verifikation auf 22d53cc; kein Encoding-Freeze oder Erweiterungsrecht.

### 1.3 Spiegelung — V1-KERN als Relation, spätere Nutzung

14. Mittelachse dient als visuelle Navigationsreferenz.
15. Spiegelpaare können später für Raritätsanalyse verwendet werden.
16. Spiegelung ist eine Verifikationsrelation, keine zweite Speicherung und kein zweiter Merkle-Baum.

### 1.4 Symmetrie- und Konstantenvergleiche — SPÄTER

17. Intra-Pi-Spiegelgleichheit, etwa Reihe 2 [1,4,1].
18. Pi-/Phi-Gleichheit am selben Slot als eigener Vergleich.
19. Reihen-/Beispielbehauptungen müssen aus den kanonischen Zifferndaten berechnet und getestet werden; keine handgepflegten Musterlisten als Konsenswahrheit.

   - [x] 014–019: Row- und Census-Analyse, Fingerprints, Node-HTTP, lokaler Explorer und lesender KI-Artefaktvergleich implementiert.
   - [x] CI, tatsächliche Produktionszählung und lokale API-/KI-Abnahme auf 22d53cc; keine Konsensaktivierung.
   - [ ] Visuelle Browser-Abnahme der neuen Symmetrie-Ansicht.

### 1.5 Raritäts-Score — OFFEN / SPÄTER

20. PI_MIRROR mit vorgeschlagenen +30.
21. PHI_MIRROR mit vorgeschlagenen +30.
22. PI_PHI_MATCH mit vorgeschlagenen +100.
23. KNOWN_PATTERN mit vorgeschlagenen +25.
24. AXIS_ANCHOR mit vorgeschlagenen +10.
25. Schwellen ultra-rare/rare/notable/normal wie vorgeschlagen.

   - [x] 020–025: Rarity v1 mit neutraler Achse, Einzelbeiträgen, Census, begrenzter Suche und lokalem Explorer implementiert. Historischer Draft bleibt unverändert.
   - [x] CI, Produktionszählung und lokale API-Abnahme auf 22d53cc; kein wirtschaftliches oder Konsensrecht.
   - [ ] Visuelle Browser-Abnahme der Rarity-Suche.

**Sicherheitsregel:** Gewichtungen, Musterdefinitionen, Scorebreite, Versionswechsel und Überlaufverhalten sind nicht eingefroren. Rarität darf niemals Genesis-Leaf-Preimages oder `genesis_slot_root` verändern. Zuerst als deterministische Off-chain-Referenz implementieren und gegen Testvektoren prüfen; On-chain erst nach eigener ADR.

**Implementierungsabgleich (Draft, nicht Freeze):** Die getrennte Off-chain-Referenz liegt unter `chain/x/pyramid/rarity/`; ihre maßgebliche Arbeitsdefinition ist `docs/rarity/v0.1.md`. Die allgemeine mathematische Analyse bleibt unter `chain/x/pyramid/analysis/`. Die vier Muster `314`, `141`, `618` und `161` sind nur als vollständige Tripletts innerhalb einer einzigen Reihe gültig. Zeilen-Flags und Slot-Scores bleiben getrennt. Diese Umsetzung hebt den offenen Status der Ideen 20–25 nicht auf und ist keine Freigabe für Konsens- oder Wirtschaftsverwendung.

### 1.6 Slot-Zuweisung — OFFEN für Produktivstate; isolierte Studie erlaubt

26. Kleinste Reihe mit freiem Slot als Vorschlag.
27. Hash-basierte Position als Vorschlag.
28. Linear Probing als Vorschlag.
29. Achsen-Anker-Wahrscheinlichkeit als Vorschlag.

Diese vier Punkte sind keine einheitliche Blockreferenz-Regel: Idee 26 bleibt eine alternative Claim-/Allocator-Strategie; Hash-Modulo (27), Linear Probing (28) und zufällige Achsen-Anker (29) sind für v1.0 nicht angenommen. Keine davon darf ohne DEC-002 und eine separate Claim-Spezifikation produktiv aktiviert werden. Die isolierte Vergleichsstudie ist genehmigt.

### 1.7 Unendlichkeit und Datenhaltung — V1-KERN / OFFEN

30. Genesis-Ziffernfolgen und gzip-Artefakte.
31. SHA-256-Hashes der unkomprimierten Ziffernfolgen.
32. Keine On-Demand-Aktivierung jenseits N=1.000.000 in v1.0.
33. Nur tatsächlich aktivierte Slots sollen später Zustand erhalten; die genaue Abgrenzung zwischen Genesis-Identität und mutablem Slot-State muss spezifiziert werden.

   - [x] 026–033: isolierte synthetische Vergleichsstudie, sparse Lifecycle-Records, atomare Overlay-Prüfung, Replay-/Kapazitätstests und getrennte Blockreferenzen implementiert.
   - [x] Lokale Abnahme 50828a3: sechs Lifecycle-Tests, zwei Allocator-Szenarien, Kapazitätserschöpfung und Blockreferenz-Studie bestanden.
   - [ ] Produktive Zuweisung und State-Owner bleiben DEC-002/Claim-Entscheidungen.

## 2. Tokenomics (Ideen 34–60) — SPÄTER

34. INPI-Cap 100.000.000.000 als vorgeschlagene harte Obergrenze.
35. Ziel-Blockintervall 6 Sekunden.
36–46. Halving-Epochen von jeweils 95 Jahren, Startreward 100 INPI/Block und anschließende Halbierung.
47. Zielaussage von ungefähr 99,7 Milliarden INPI nach 1.000 Jahren.
48. Erster Halving-Trigger: korrigiert auf 499.320.000 Blöcke bei 5.256.000 Blöcken/Jahr und 95 Jahren/Epoche; der ursprüngliche Wert 499.400.000 ist inkonsistent.

   - [x] 034–048: vorhandene Integer-Economy um Langzeitprojektionen, exakte Zeit-/Cap-Grenzen, isolierten Emissions-Replay-Guard und Tokenomics-Explorer ergänzt.
   - [ ] CI, lokale Modell- und UI-Abnahme; DEC-007/008 und produktive Emission bleiben offen.
49–53. Vorgeschlagene Blockreward-Aufteilung: 45% Validatoren, 20% Community, 10% Chain-Creator-Pool, 15% Token-Creator-Pool, 10% Burn.
54–55. Vorgeschlagene Token-Erstellungsgebühr von 1.000 INPI, hälftig Burn und Community.
56–57. Creator-Vesting für erste 100 Creator; Betrag und Asset bleiben ausdrücklich offen.
58–60. Beispiel einer volumenbasierten Zuteilung an Token-Creator-Pool; Volumenmessung, Manipulationsschutz und Auszahlungslogik offen.

Alle Werte sind ein ökonomischer Entwurf, keine implementierte oder freigegebene Geldpolitik. Sie benötigen eine präzise Integer-Arithmetik, Rundungsregeln, Supply-Invarianten, Simulationen und Governance-/Upgrade-Regeln.

## 3. Anti-Scam und Creator-Schutz (Ideen 61–84) — SPÄTER

61. Ein aktives Token-Projekt pro Creator.
62. Keine Neuanlage, solange ein Projekt aktiv ist.
63. Mehrere Slots pro Creator möglich; Projektlimit ist nicht Slotlimit.

- [x] 61–63 im [isolierten Registry-Modell](CREATOR_REGISTRY_MODEL_V1.md) mit Claim-Replay und Tokenfactory geprüft.
- [x] Speicherung der Projektbegrenzung über den Neustart einer isolierten SDK-Datenbank für 310 geprüft.
- [ ] Persistente Durchsetzung in der laufenden App und Authentifizierung für 132.

64. Ein Projekt: normaler Status.
65. Zwei Projekte innerhalb 24 Stunden: Warnungsvorschlag.
66. Drei bis vier Projekte: vorgeschlagene Sperre für einen Monat.
67. Fünf bis neun Projekte: vorgeschlagene Sperre für sechs Monate.
68. Zehn oder mehr Projekte: vorgeschlagene Sperre für zwölf Monate plus Reputationsprüfung.
69. 90% Preisverlust in einer Stunde: vorgeschlagenes Flag und zeitweilige Pool-Schutzmaßnahme.
70. Drei geflaggte Token: vorgeschlagene dauerhafte Creator-Sperre.
71. Funding von gesperrter Wallet: 30 Tage Beobachtung als Vorschlag.
72–75. Erstprojekt-Analyse in vier Quartalen.
76. Reputationsscore 0–100.
77. Score unter 30: kein zweites Projekt als Vorschlag.
78. Score ab 70: 5%-Bonusvorschlag.
79. Creator-Reputation prüfen.
80. Tokenalter unter 48 Stunden als Beobachtungsindikator.
81. Liquidität unter 100 INPI als Flag-Vorschlag.
82. Mehr als 90% Halterkonzentration beim Creator als Flag-Vorschlag.
83. Supply-Änderung über 50% in einer Stunde als Flag-Vorschlag.
   - [x] [Stündliche Supply-Warnung](INTEROPERABILITY_V1.md) im Offline-Test.
84. Zuständigkeit für Creator- und Scam-Regeln in x/creator; nicht in einem Guardian-Gatekeeper.

**Voraussetzungen:** belastbare Oracle-Quellen, manipulationsresistente Preis-/Liquiditätsdaten, Berufungsprozess, False-Positive-Behandlung und klare Unterscheidung zwischen Warnung, Schutzmaßnahme und Sanktion. Keine automatische dauerhafte Sperre nur auf Basis eines einzelnen externen Signals.

## 4. Recovery und Witnesses (Ideen 85–120) — SPÄTER

85–92. Recovery-Anchor-Event mit Genesis-Root, optional aktiviertem Root, Höhe, Zeit, Chain-ID und Protokollversion; kein AppHash des gerade ausgeführten Blocks behaupten.
93. Anchor-Event als Block-Ende-Indexsignal; genaue SDK-Hook-Semantik versionsgebunden testen.
94–98. Checkpoint für Höhe H wird in H+1 gespeichert; AppHash-after-H aus Header H+1; Commit- und Validator-Set-Commitments; optionale Guardian-Referenz.
99. Checkpoint-Hash über später festzulegende kanonische Bytes.
100. Zwölf Guardians in drei Gruppen zu vier.
101. Drei-von-vier-Signaturen je Gruppe als vorgeschlagene Off-chain-Regel.
102. Zwei-von-drei Gruppen für Attestation als Vorschlag.
103. Rotation alle vier Jahre als Vorschlag.
104. Fünf Jahre Chain-Bürgerschaft und kein Slashing als vorgeschlagene Qualifikation.
105. Guardians bleiben Off-chain und ändern in v1.0 keinen Chain-State.
106. Kein MsgGuardianAttestation in v1.0.
107. Guardian-Signaturen optional als externe Referenz.
108. Chain-Betrieb darf nicht von Guardians abhängen.
109. Externe Verankerung eines Merkle-Roots alle 1.000 Blöcke als Vorschlag.
110. Bitcoin OP_RETURN Legacy als v1.0-Witness-Vorschlag; keine Taproot-Verankerung in v1.0.
111. Ethereum-Witness benötigt einen echten, spezifizierten Finality-/Light-Client-Nachweis; keine bloße 32-Block-Heuristik.
112. Bitcoin- und Ethereum-Status getrennt führen.
113. Statuswerte pending, confirmed/finalized, delayed, failed als Entwurf.
114. Aggregierter Status double-anchored, single-anchored-btc, single-anchored-eth, pending, failed.
115. Timeouts dürfen Chain-Historie nicht verändern.
116. Retry alle sechs Stunden bis zu fünf Versuche als Betriebsentwurf.
117. Off-chain Event-Reader liest CometBFT-RPC-Events.
118. PostgreSQL als vorgeschlagener Event-Store.
119. REST-Endpunkt für Visualisierung.
120. Raritätsabfragen in Echtzeit über Indexer, nicht als Autorität über Chain-State.

Recovery-Drafts bleiben nicht eingefroren. Die ursprüngliche Genesis-Identität wird durch Recovery niemals ersetzt.

## 5. Ökonomie-Erweiterungen (Ideen 121–133) — SPÄTER / OFFEN

121. Zwölf zusätzliche Ökonomieideen als Sammelbereich.
122. Dynamische Inflation nach Volumen.
123. Creator-Scale-Reputation mit Liquiditätskomponente.
124. Merkle-Proof-Recovery.
125. IBC-Eureka / Multichain-Pools.
126. Burn-Gebühren mit Rückkaufmechanismus.
127. Genesis-Hash-NFT als Proof of Origin.
128. Block-Cap pro Epoche.
129. Creator-Pool-Verteilung alle 100 Blöcke.
130. First-Creator-Bonus mit Vesting.
131. Token-Gebühr in INPI mit Burn-Anteil.
132. Pyramiden-Slot als Creator-Identität.
   - [x] [SDK-Claim mit geprüftem Bankbestand und Commit](SLOT_CLAIM_SPEC.md).
133. Automatisierte Scam-Erkennung.

Diese Mechanismen sind nicht automatisch miteinander kompatibel. Insbesondere dynamische Inflation, feste Emission, Cap und Rückkauf müssen in einem gemeinsamen Supply-Modell simuliert werden.

## 6. Community-Ideen (134–140) — SPÄTER

134. Quadratisches Funding mit Sybil-Schutz.
135. Nicht-transferierbare Pyramid-Reputation-NFTs.
136. Dezentrale Botschafter-Validatoren mit vorgeschlagenem Stake-Modell.
137. Regionale Sub-DAOs und Sub-Token.
138. On-chain Bounty mit Escrow und Reviewern.
139. Reputation-basiertes Lending.
140. Chain-Bürger-Programm mit 1.000 INPI Lock über zwölf Monate.
   - [x] [SDK-Test mit stake](CITIZEN_VALIDATOR_STUDY_V1.md) einschließlich Rückzahlung, Neubindung und Neustart. Produktive INPI-Verwahrung offen.

## 7. Chain-Master / Guardian-Idee (141–143)

141. Zwölf Guardians, drei Gruppen, 3-of-4 je Gruppe, 2-of-3 Gruppen, vierjährige Rotation.
142. Attestation-Layer, kein Konsens-Layer.
143. Langfristige Rotation als Governance-/Betriebsziel.

Die Off-chain-Rolle ist mit der bestätigten Architektur vereinbar; konkrete Schwellen, Identitäten und Verfahren sind noch nicht beschlossen.

## 8. Ultra-Ideen (144–156) — SPÄTER / FORSCHUNG

144. x/evolution analysiert in Intervallen von 1.000 Blöcken.
145. Analyse von Rarität, Creator-Slots und Pool-Wachstum.
146. Anpassung von Raritätsgewichten mit vorgeschlagener Grenze ±5% pro Epoche.
147. Genesis-Slot-Daten bleiben unveränderlich.
148. Validator-Power = Stake × (1 + PoC-Score) als Forschungsidee, nicht als freigegebene Konsensregel.
149. GitHub-Commits als möglicher PoC-Datenpunkt.
   - [x] [Commit-Referenzen mit Einmalzählung über Forks](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
150. Moderation/Reputation als möglicher PoC-Datenpunkt.
   - [x] [Moderationsbeiträge mit getrenntem Zähler](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
151. Bounty-Erfüllung als möglicher PoC-Datenpunkt.
   - [x] [Abgenommene Etappen als Beitragsnachweis](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
152. Relayer-Aktivität als möglicher PoC-Datenpunkt.
   - [x] [Relayer-Belege mit eigenem Bereich](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
153. Ziel: Beiträge jenseits Kapital messbar machen.
   - [x] [Beiträge ohne Kapitaleinsatz auswerten](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
154. Externe Verankerung bei Osmosis, Injective und Ethereum.
155. Rekonstruktion aus externen Ankern als Recovery-Forschungsziel.
156. Multi-Chain-Witness-Recovery als langfristige Forschungsrichtung.

**Sicherheitsgrenze:** PoC darf Validator-Stimmgewicht nicht verändern, bevor Sybil-Resistenz, Messbarkeit, Manipulationsschutz und Auswirkungen auf BFT-Sicherheitsannahmen formal bewiesen und unabhängig geprüft sind.

## 9. Technische Architektur (157–213)

### 9.1 Konsens und Chain

157. CometBFT als BFT-Konsens-Engine.
158. Byzantine fault tolerance mit den tatsächlichen CometBFT-Annahmen und mehr als zwei Dritteln Voting Power für Commit; keine vereinfachte Sicherheitsgarantie.
159. Cosmos SDK v0.53.0 als ursprünglicher Vorschlag; nicht verbindlich und mit dem lokal vorhandenen v0.55.2-Scaffold abzugleichen.
160. Vorgeschlagene Chain-ID inpinity-pyramid-1.
161. Vorgeschlagener Address-Prefix inpi.
162. Ziel-Blockintervall sechs Sekunden, nicht garantierte Echtzeit.
163. 5.256.000 Blöcke/Jahr bei 365 Tagen als Rechenkonvention.

### 9.2 Module

164. x/pyramid — Priorität 1, V1-KERN.
165. x/recovery — später.
166. x/guardian — Off-chain-Attestation ist nicht zwingend ein on-chain Modul.
167. x/evolution — späteres Analyse-/Governance-System.
168. x/poc — Forschungsmodul, nicht v1.0.
169. x/creator — später.
170. x/tokenfactory — später, nach Creator-Regeln.
171. x/mint bzw. emissionslogik — später.
172. x/distribution — Reward-Verteilung später.
173. x/ibc und transfer — später.
174. x/evm — optional und nicht Teil des v1.0-Kerns.
175. Ignite-Default x/chain wird erst nach sicherer Ablösung entfernt.

### 9.3 PrepareProposal

176. CometBFT behält lineare Blockreihenfolge.
177. Transaktionssortierung nach (row, position) als möglicher Proposer-Policy-Vorschlag.
178. Pyramidale Ordnung darf keine abweichende Konsensregel erzeugen, die Validatoren zu unterschiedlichen Blockentscheidungen führt.

PrepareProposal/ProcessProposal muss mit der tatsächlich gepinnten SDK-Version geprüft werden. Keine clientseitige Slot-Zuweisung.

### 9.4 Genesis und Merkle

179–182. Manifest, Ziffernfolgen, Hashes und Genesis-Slot.
183. Domain-Separation-Strings für Slot, Padding, Internal, Checkpoint und Witness.

184. 1.000.000 reale Leaves plus 48.576 Padding-Leaves.
185. Vollständiger Baum mit 2^20 Leaves und 20 Hashing-Ebenen.
186. Ein Genesis-Root.
187. Row-major Leaf-Reihenfolge.
188. Padding-Hash aus `inpinity.padding.v1`.
189. Internal-Hash aus `inpinity.internal.v1 || left || right`.
190. Leaf-Hash aus Domain, uint64-BE-Koordinaten und Ziffernbytes.

Die exakten Preimages und Byte-Längen bleiben bis zu unabhängigen Cross-Tests und Freeze-Kriterien Draft.

### 9.5 Tokenfactory, IBC, Governance, DePIN

191–193. Tokenfactory-Denom-Format, Creator-Admin und Namespace-Regeln als späterer Entwurf.
194. DEX-Pools als Pyramiden-Slots: Konzept, nicht festgelegt.
195–199. IBC v2/Eureka, Assets, Transfers und Pools: spätere Interoperabilität; jede Verbindung braucht konkrete Protokoll- und Sicherheitsanalyse.
200–202. Governance-Upgrades, Cosmovisor und Upgrade-Slots als spätere Betriebs-/Governance-Ideen.
   - [x] 202 [Upgrade-Höhe im SDK-Test](APP_RECOVERY_V1.md) geprüft. Governance und Cosmovisor offen.
203–205. DePIN, Proof-of-Storage, RWA und Oracles als langfristige Erweiterungen.

### 9.6 Versionierung und Invarianten

206. Konsensparameter versionieren.
207. leaf_encoding_version, manifest_version und protocol_version.
208. Block muss unter eindeutig identifizierbaren Regeln erzeugt worden sein.
209. Slot darf nicht zwei Eigentümer haben (falls Claims später eingeführt werden).
210. Ungültige Position darf nicht beansprucht werden.
211. Claim darf nicht doppelt ausführbar sein.
   - [x] 209 und 211 mit Replay und erneut signiertem Claim im [SDK-Test](SLOT_CLAIM_SPEC.md) geprüft.
212. Supply und Kontensalden müssen konsistent sein.
   - [x] [Kontensummen vor und nach Test-Einzahlung](CITIZEN_VALIDATOR_STUDY_V1.md) und Rollback geprüft.
213. Genesis-Merkle-Root darf nicht unbemerkt verändert werden.

## 10. Sicherheit (214–237)

214–225. Historische Deployer-, Contract-, Treasury-, Token-, API- und sonstige Schlüssel/Secrets sind als kompromittiert oder verbrannt zu behandeln, sofern ihre sichere Kontrolle nicht unabhängig nachgewiesen wurde. **Keine privaten Schlüssel, API-Schlüssel, Mnemonics oder vollständigen Secret-Werte werden in diesem Katalog wiederholt.** Frühere veröffentlichte Werte dürfen niemals wiederverwendet werden.
226. Secrets aus dem Repo fernhalten.
227. 2-of-3 Multisig mit Hardware-Wallets als Ziel.
228. BIP-39-Passphrase als zusätzliche Schutzmaßnahme.
229. Neue Wallet-Hierarchie.
230. GitHub-2FA und neue SSH-Schlüssel.
231. Pre-Commit-Secret-Scan; der vorgeschlagene grep-Ausdruck ist nur ein Zusatz und kein verlässlicher Secret-Scanner.
232. contracts-legacy bleibt Referenz, nicht aktive Produktionsbasis.
233–236. Neue Wallets, Asset-Migration, Alt-Key-Sperre/Markierung und .env.example mit Platzhaltern.
237. UUPS-Proxy-Idee aus EVM-Kontext; für Cosmos-SDK-Module nicht direkt anwendbar und nicht v1.0.

## 11. Infrastruktur und Betrieb (238–265)

238–242. Minimalvorschlag: 4–6 CPU-Kerne, 16–32 GB RAM, 250–500 GB NVMe, 10+ Mbit/s, Ubuntu 22.04; tatsächliche Anforderungen durch Lasttests bestimmen.
243–248. Hetzner, Netcup, Contabo, OVHcloud, Scaleway und IONOS als zu evaluierende Anbieter, keine Empfehlung oder Verfügbarkeitsgarantie.
249. golang:1.25-bookworm als ursprünglicher Docker-Vorschlag; mit tatsächlich gewählter Go-/SDK-Version abgleichen.
250. Natives Cosmos SDK ohne Ignite als bevorzugter Weg.
251. Ignite mit manuellem Go-Upgrade als Alternative.
252. EVM-kompatible Chain als alternative Architektur, nicht parallel zum schlanken v1.0-Kern.
253. State-Sync-Snapshots.
254. Pyramidenzustand in jedem gültigen Snapshot erhalten.
   - [x] [Pyramid-Daten im CLI-Export erhalten](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
255. PostgreSQL-Event-Store off-chain.
256. Multi-Chain-Witnesses off-chain.
   - [x] [Getrennte Bitcoin- und Ethereum-Teststatus](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
257. tar.gz-Snapshot mit manifest.json als Formatvorschlag.
   - [x] [tar.gz mit internem Manifest](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
258. Snapshot-Hash und on-chain Commitment als spätere Funktion.
   - [x] [Archiv- und Manifesthash außerhalb der Chain](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
259. Restore-Tests alle 10.000 Blöcke als Betriebsziel.
260. Kein automatisches Löschen bei Recovery-Bedarf.
   - [x] [ISBP-Wiederaufbau](APP_RECOVERY_V1.md) erstellt eine neue Datenbank und erhält bestehende Dateien. Die Abnahme gilt für das Offline-Werkzeug.
261–265. Freiwillige Archivbetreiber, getrennte Storage-Provider, IPFS-Pinner, Aufbewahrung, Reputation und Bounty; kein on-chain Slashing in v1.0.

## 12. Roadmap (266–276)

266. Phase 0 — Repository und Architektur: Scaffold und Kernmodul sind versioniert; Dokumentationsabgleich und reproduzierbare Clean-Checkout-Prüfung bleiben offen.
267. Phase 1 — Genesis-Generator: vorhanden; Genesis-Artefaktprüfung 15/15 bestanden.
268. Phase 2 — lokale Testchain: Ein-Validator-Chain gestartet; Block 1 und 2 committed, spätere Statusabfrage zeigte Höhe 30; 100 Blöcke, Neustart und [isolierter Node-Restore](APP_RECOVERY_V1.md) belegt.
269. Phase 3 — x/pyramid: SDK-Modul integriert; Genesis-Validierung, Keeper und Export/Import vorhanden; Produktions-Genesis und Proof-Queries offen.
270. Phase 4 — Recovery-Anchor/Checkpoint.
   - [x] [Checkpoint zwischen Validator und Follower vergleichen](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
271. Phase 5 — Tokenomics und Emission.
272. Phase 6 — Tokenfactory und Creator.
273. Phase 7 — IBC.
274. Phase 8 — PoC, Evolution und Multi-Chain-Witness.
275. Phase 9 — öffentliches Testnet und Guardian-Pilot.
276. Phase 10 — Mainnet nach Audits und Governance-Freigabe.

## 13. Bestätigte Architekturentscheidungen (277–283)

277. **PYRAMID-FIRST**.
278. CometBFT ist die Konsens-Engine.
279. Guardians sind Off-chain-Attestation, kein Konsens-Gatekeeper.
280. Ein kanonischer Genesis-Merkle-Baum.
281. Keine On-Demand-Aktivierung in v1.0.
282. Keine Wallet-Migration in v1.0.
283. Kein Freeze vor Python-/Go-Cross-Verification.

## 14. Explizit aus v1.0 ausgeschlossen (284–290)

284. On-Demand-Aktivierung jenseits N=1.000.000.
285. Wallet-Migration von Claims.
286. Quadratische Bürgerabstimmung ohne gelösten Sybil-Schutz.
287. Enforceable Archive-Slashing; Archive bleiben freiwillig.
288. Bitcoin Taproot-Verankerung; OP_RETURN ist der frühere v1.0-Vorschlag.
289. Emergency Chain Replacement als separater Prozess, nicht automatische Recovery.
290. MsgGuardianAttestation; Guardians bleiben Off-chain.

## 15. Offene Entscheidungen (291–294)

291. Vesting-Betrag: 25% wovon?
292. Vesting-Asset: INPI oder Creator-Token?
293. Achsen-Auktion: zwölfmonatiges Nutzungsrecht oder dauerhaft?
294. Achsen-Claim: Proof-of-Origin-NFT ja oder nein?

Die Vorschläge 250 INPI sofort plus 750 INPI über zwölf Monate, INPI als Asset, zwölfmonatiges Nutzungsrecht mit Neuauktion und kein NFT sind **nicht bestätigt**. Kein Code darf diese Empfehlungen voraussetzen.

---

## Verbindliche Priorität

Die nächste Priorität ist nicht Tokenomics, sondern der vollständige Genesis-Nachweis im bereits integrierten Modul:

1. Produktions-Genesis mit 1.000.000 Slots in einem neuen, isolierten Node-Home erzeugen und validieren.
2. Lokalen Start, ExportGenesis und erneute InitGenesis mit den vollständigen Daten prüfen.
3. 100 aufeinanderfolgende Blöcke, kontrollierten Neustart und Restore nachweisen.
4. Clean-Checkout-Build, reproduzierbare Protobuf-Generierung und CI abschließen.
5. Merkle-Encoding nach Review und vollständigen Testvektoren formell einfrieren.
6. Proof-Queries und Block-zu-Slot-Semantik separat spezifizieren.
7. Erst danach Recovery, Emission, Creator und weitere Funktionen angehen.

**Dieser Katalog ist ein Ideenregister. Er ist keine Implementierung, kein Mainnet-Versprechen und keine Freigabe sämtlicher Vorschläge.**


## 16. Architektur-Erweiterung 295–350

Die ergänzenden Ideen zu den sieben Architekturpfeilern sind in [IDEENKATALOG_ERWEITERUNG_295-350.md](IDEENKATALOG_ERWEITERUNG_295-350.md) dokumentiert. Sie erweitern diesen Katalog um Genesis-Integrität, Slot-/Creator-Registry, Proof-of-Origin, Contribution, Recovery/Witness, Interoperabilität und Explorer/Data Intelligence. Alle Einträge bleiben Vorschläge, bis sie einzeln spezifiziert und freigegeben sind.


## 17. Neue Vorschläge 351–353

Drei zusätzliche Ideen sind in [IDEENKATALOG_ERWEITERUNG_351-353.md](IDEENKATALOG_ERWEITERUNG_351-353.md) dokumentiert: reproduzierbarer Genesis-Provenienz-Nachweis, Batch-Merkle-Proofs und Validator-Genesis-Kompatibilitätsprüfung. Alle bleiben Vorschläge und erweitern nicht automatisch v1.0.
---

## 18. Technischer Umsetzungsnachweis — abgehakte Repository-Belege

**Wichtig:** Diese Häkchen beziehen sich ausschließlich auf nachweisbare Repository-Artefakte, Tests oder ausdrücklich dokumentierte Architekturentscheidungen. Ein Häkchen bei „Entscheidung dokumentiert“ bedeutet nicht automatisch, dass eine Funktion vollständig implementiert oder produktionsreif ist. Nicht aufgeführte Ideen sind noch nicht einzeln gegen Code und Abnahmekriterien geprüft; sie gelten nicht automatisch als erledigt.

### 18.1 Geometrie und Genesis — Ideen 1–33

- [x] **2–6 — Reihenbreite, gültige Position, Mittelachse:** chain/x/pyramid/geometry/geometry.go; Tests in geometry_test.go.
- [x] **9–13 — Pi-/Phi-Integerteile und deterministische Ziffernzuordnung:** Genesis-Validierung und merkle.GenesisRoot; Go-/Python-Produktions-Root-Test vorhanden. Merkle-Encoding bleibt DRAFT.
- [~] **14–16 — Spiegelrelation:** MirrorPosition und Involution-Test vorhanden. Explorer-/Raritätsnutzung ist nicht implementiert.
- [x] **8 — v1.0-Genesisumfang:** Produktionsartefakte und Integrationstest prüfen 1.000 Reihen und 1.000.000 Slots.
- [x] **30–31 — Genesis-Artefakte und SHA-256:** komprimierte Pi-/Phi-Artefakte, Manifest und Hash-Prüfungen vorhanden.
- [~] **32 — keine On-Demand-Aktivierung in v1.0:** als Architekturgrenze dokumentiert; kein Aktivierungsmechanismus implementiert.
- [ ] **1 und 7 — mathematisch unbegrenzter Zustandsraum:** die aktuelle Go-Geometrie arbeitet mit uint64; eine unbegrenzte mathematische Domäne ist damit nicht vollständig repräsentiert.
- [~] **33 — Trennung von unveränderlicher Genesis-Identität und mutablem Slot-State:** Im isolierten SDK-Test sind die Speicher getrennt. Die Aktivierungsregeln und die endgültige Zuständigkeit bleiben offen.

### 18.2 Genesis- und Merkle-Protokoll — Ideen 179–190

- [~] **179–190 — Merkle-Tree, Leaf-Encoding, Padding und Root:** Go-Implementierung, Produktions-Testvektor und Python-/Go-Abgleich vorhanden. Das Encoding ist ausdrücklich DRAFT und NOT FROZEN; deshalb kein vollständiges Erledigt-Häkchen.

### 18.3 Versionierung und Invarianten — Ideen 206–213

- [~] **206–207 — Versionierungsgrundlagen:** Genesis-Schema-Version und Modul-ConsensusVersion sind vorhanden; eigenständige, vollständige Protokoll-/Leaf-Encoding-Versionierung und App-Binary-Versionierung sind noch offen.
- [~] **208 — eindeutige Regelversion pro Block:** [Regelsegmente 206–208](BLOCK_EVIDENCE_V1.md) in zwei Live-Fenstern geprüft. Protokoll- und Upgrade-Zuordnung offen.
- [x] **209–211 — isolierter [Claim-Replay](SLOT_CLAIM_SPEC.md)** prüft eindeutige Kontozuordnung, gültige Positionen und Doppelbelegung.
- [ ] Durchsetzung im SDK und persistenter Claim-State nach Freigabe.
- [x] **212 — Supply und Salden** im SDK-Replay, beim App-Restore und für stake im Live-Fenster geprüft. [Betreiberlauf](INPI_ECONOMY_ENGINE_V1.md)
- [~] **213 — Genesis-Root-Schutz:** es gibt keinen normalen Msg-Pfad zur Änderung des Genesis-Roots und InitGenesis lehnt eine zweite Initialisierung ab. Ein vollständiger Invariant-/Restore-Nachweis steht noch aus.

### 18.4 Bestätigte Architekturentscheidungen — Ideen 277–283

- [x] **277 — PYRAMID-FIRST:** ADR-0001 dokumentiert.
- [x] **278 — CometBFT als Konsens-Engine:** im Chain-Stack und in der Architektur dokumentiert.
- [x] **279 — Guardians bleiben Off-chain:** als Architekturgrenze dokumentiert.
- [x] **280 — ein kanonischer Genesis-Merkle-Baum:** als Architekturentscheidung dokumentiert; Format-Freeze bleibt offen.
- [x] **281–282 — keine On-Demand-Aktivierung und keine Wallet-Migration in v1.0:** als Ausschlüsse dokumentiert.
- [x] **283 — kein Freeze vor Python-/Go-Cross-Verification:** als Sicherheits-/Release-Regel dokumentiert; der Cross-Check liegt vor, ein unabhängiges Review und formeller Freeze nicht.

### 18.5 Technische Ergänzungen — Ideen 354–384

Die Einträge 354–384 sind Assistentenvorschläge. Die nachstehenden lokalen Testangaben beziehen sich auf die am 17.12.2026 nach Synchronisierung auf `main` ausgeführten Python- und Go-Prüfungen; sie ersetzen weder CI-Nachweise noch offene Produktions-/Upgrade-Gates.

- [x] **354 — App-Level Production Genesis Round-Trip:** Integrationstest für Produktionsartefakte vorhanden und im lokalen vollständigen Go-Testlauf bestanden. [CLI-Export und Neuimport](GENESIS_PRODUCTION_IMPORT.md) in CI bestanden.
- [~] **355 — Import Resource Budget:** Größen- und Dekompressionsgrenzen sowie negative Tests vorhanden; Betriebsprofiling und vollständige Failure-Injection offen.
- [~] **356 — AppState Compatibility Matrix:** Matrix und App-Kompatibilitätstest vorhanden; Upgrade-Migrationspfade und Binary-Kompatibilität offen.
- [~] **357 — Failure Injection:** Validierungs- und beschädigte Genesis-Fälle getestet; gezielte Store-Schreibfehler-/Rollback-Injektion offen.
- [ ] **358–360 — unabhängige AppHash-Reproduzierbarkeit, Snapshot-Restore, Cross-Platform-Fixtures:** offen.
- [x] **361 — Module Genesis Lifecycle Contract:** Default/Validate/Init/Export/Re-Import im App-Module-Manager für chain und pyramid getestet; fokussierter Test und vollständige Suite lokal bestanden.
- [ ] **362–363 — Provenienzbericht und Consensus-Safe Diagnostics:** offen.
- [~] **364 — Module State Invariant Registry:** zehn fehlende-/beschädigte-State-Feld-Tests lokal bestanden; vollständige Go-Suite, `go vet` und Build lokal bestanden. Modulübergreifender Harness bleibt offen.
- [~] **365 — Block-to-Slot Consensus ADR:** `docs/ADR-0003-BLOCK-TO-SLOT.md` als Draft erstellt; Modellentscheidung und Transition-Tests bleiben offen.
- [~] **366 — Versioned Merkle Commitment:** Draft-Audit und gemeinsame Go-/Python-Vektoren vorhanden; die aktuellen Python- und Go-Regressionsprüfungen bestanden. Unabhängiges Review und formeller Merkle-Freeze bleiben offen.
- [~] **367 — Authority-/Parameter-Policy:** defensive Authority-Kopie und Negativ-/Isolationstests vorhanden; vollständige Go-Suite, `go vet` und Build lokal bestanden. Fachliche Params sind aktuell leer; Idee bleibt teilweise offen.
- [ ] **368–371 — Supply-Invarianten, Migration Harness, Proof Contract, Validator Preflight:** offen.
- [x] **372 — Minimaler Modul-Lifecycle:** lokale Go-Tests und vollständige Go-Suite bestanden; kein Begin-/End-Blocker-Hook ohne Lifecycle-Vertrag.
- [x] **373 — Versionierter Genesis-Fingerprint:** Python- und Go-Identitätstests lokal bestanden; Fingerprint bleibt ein Konsistenznachweis, keine Authentizitätsgarantie.
- [x] **374 — Eigenständiger Genesis-Integritätsaudit:** vollständige Go-Test-Suite lokal bestanden; Audit bleibt read-only und Merkle DRAFT.
- [x] **375 — Begrenzte Ziffern-Range-Queries:** vollständige Go-Test-Suite einschließlich gRPC-/REST-Gateway-Tests lokal bestanden; Query bleibt read-only und auf 1.024 Ziffern begrenzt.
- [ ] **376 — Getrennte Proof-Query-Schnittstelle:** BLOCKED bis Merkle-Freeze, unabhängiges Review, Proof-Vertrag und erforderliche ADR-Freigabe.
- [x] **377 — Kanonischer Genesis-Exportvergleich:** vollständige Go-Test-Suite einschließlich App-Produktions-Genesis-Fixture lokal bestanden; Beide CLI-Exporte gegen die kanonischen Pyramid-Daten geprüft.
- [~] **378 — Manifest-Provenienzprüfung:** Python-Artefakt- und Mutationstests lokal bestanden; zusätzliche Manifestfelder bleiben ohne Schemaentscheidung ausgeschlossen.
- [x] **379 — Query-Kompatibilitätsvertrag:** Dokumentation sowie Go-Tests für Query-/Gateway-Verhalten in der vollständigen Suite lokal bestanden.
- [ ] **380 — Pyramid-State-Migrationsprüfer:** BLOCKED bis eine reale Vorgänger-State-Version und ein Migrationsvertrag existieren.
- [x] **381 — Offline-Genesis-Preflight:** positive Prüfung und Python-Negativtests lokal bestanden; der aktuelle Produktionsartefakt-Preflight meldete PASS.
- [x] **382 — Pyramid Identity Certificate:** Python-/Go-Identitätsprüfungen lokal bestanden; PIC bleibt unsigned und ist kein eigenständiger Authentizitätsbeweis.
- [x] **383 — Deterministische Genesis-Regeneration:** Python-/Go-Root-Regressionsprüfungen lokal bestanden; Merkle bleibt DRAFT_NOT_FROZEN.
- [x] **384 — Genesis-Provenance-Trail:** Python-Determinismus-, Schema- und Tamper-Tests lokal bestanden; Provenienz-Trail bleibt unsigned.

### 18.6 Noch ausstehende vollständige Einzelprüfung

- [~] Für alle Nummern **1–391** existiert eine Einzelzeile in IDEA_TRACEABILITY_MATRIX.md; die Zuordnung ist angelegt, aber das vollständige Audit gegen Originaltext, Code, Tests, Proto und App-Wiring steht noch aus.
- [ ] Gruppierte Quellideen wie 36–46 oder 179–190 weiter gegen den unveränderten Originaltext prüfen, bevor einzelne Nummern als vollständig erledigt markiert werden.
- [x] Originalideen 1–353 und ihre Nummerierung bleiben erhalten; Assistentenvorschläge 354–384 sind separat gekennzeichnet; 385–391 wurden vom Projektinhaber angenommen und bleiben bis zur jeweiligen technischen Abnahme von der Implementierung getrennt.


## 19. Angenommene Architektur-Erweiterung 385–391

Der Projektinhaber hat die sieben Leitlinien 385–391 angenommen. Sie präzisieren die Trennung von Genesis-Slot-Identität, Blockreferenz, Aktivierung und Claim sowie die Kapazitäts-, Determinismus- und Versionierungsgrenzen. Sie entscheiden ausdrücklich **nicht** das Block-zu-Slot-Modell A–D. Die vollständige Spezifikation und der Abgleich mit den Ideen 26–33, 85–99, 122–133, 157–178, 179–190, 206–213, 281–294, 303–318 und 351–384 stehen in [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md). DEC-002 bleibt OPEN; keine Konsensimplementierung ist freigegeben.

## Separater AI-Erweiterungskatalog (18.12.2026)

[AIC-001–072](AI_CITIZEN_IDEAS_001-072.md) enthält Bürger-, Evolution-, Föderations- und Souveränitätsideen. Die ursprünglichen 391 IDs bleiben bestehen; keine Vermischung oder Aussage einer Fertigstellungsquote. [AI Citizen Masterplan](AI_CITIZEN_MASTERPLAN.md) und [Roadmap](AI_CITIZEN_PRODUCTION_ROADMAP.md).

### Entwicklungsnachtrag 049–060 (21.12.2026)

- [x] Isolierte Distribution, Fee/Burn, erste 100 vorfinanzierte Vesting-Grants, Volumenfilter und Treasury-Ledger; neuer Rarity-Pool 2% aus Token-Creator (13%), Score >190; Humanity-Settlement-Burn aus gesonderter Reserve.
- [ ] Neue CI, lokale Abnahme, authentifizierte Evidenz und produktive Geldpolitik-/Denom-Migration. Historische ID-Zählung unverändert.

### Entwicklungsnachtrag 061–070

- [x] Vorhandenes Creator-Registry-Modell 061–063 weiterverwendet; isolierte Risikobeobachtung 064–070, Rarity-Evidenz-Studie und Denom-Inventur ergänzt; Root-Neuberechnung und echter isolierter SDK-Export als Test vorgesehen.
- [ ] Produktionsfreigabe, vollständige SDK-State-Migration und authentifizierte Datenquellen; neue CI offen.

### Entwicklungsnachtrag 071–079

- [x] Vorhandene Creator-Rubrik um versionierte Quartalsbelege, Funding-Hinweise, Einspruch und Score-Kandidaten ergänzt.
- [ ] Neue CI/Betreiberabnahme, authentifizierte Quellen, produktive Rollen und finanzierter Bonus offen.

### Entwicklungsnachtrag 080–084

- [x] Creator Monitor, native/nominale Reservebeobachtung, Supply-/Flow-/Holder-Signale, Passport-Verknüpfung und synthetischer Explorer integriert; Modulprojektion für native Migration vorbereitet.
- [ ] Neue CI/Betreiberabnahme, Browser, echte Evidenz und SDK-Upgrade offen.

### Entwicklungsnachtrag 085–099

- [x] Off-chain-Recovery-Checkpoint H/H+1, CometBFT-Verifier, ISBP-Archivbindung und Erweiterung des bestehenden Restore-Drills integriert.
- [ ] Neue CI/Betreiberabnahme, unabhängige Trust-Anker, Abnahme der deterministischen Result-Authentifizierung, Wire-Freeze, On-chain-Anchor/Checkpoint und SDK-Upgrade-Replay offen.

### Entwicklungsnachtrag 100–108

- [x] Optionaler Guardian-Verifier mit 12 Identitäten, Threshold, Epoch-Historie, Checkpoint-Bindung und Ausfall-/Konflikt-Tests integriert.
- [ ] Neue CI/Betreiberabnahme, authentifizierte Qualifikationen, Registry-Trust, Widerruf/Emergency-Rotation und Wire-Freeze offen.

### Entwicklungsnachtrag 109–116

- [x] Off-chain Anchor-Payload, Bitcoin-Inclusion-Kandidat relativ zu gepinntem Tip, fail-closed Ethereum-Adapter, Retry-/Reorg-Studie und Langzeitsimulation integriert.
- [ ] Neue CI/Betreiberabnahme, unabhängige Bitcoin-Header-/Fork-Choice-Prüfung, echte Beacon-/Receipt-Finalität, persistenter Operator-Scheduler, Batch-Wire-Freeze, Wallet-/Fee-Freigabe und reale Anchors offen.

### Entwicklungsnachtrag 117–120

- [x] Persistenter SQLite-Event-Index, RPC-Fenster, Checkpoint-Import, Replay-Guard, read-only Explorer-/AI-Anbindung integriert.
- [ ] Neue CI/Betreiberabnahme, PostgreSQL-Ausführungsadapter, dauerhafter Scheduler, authentifizierte Eventattribute, gemeinsame Guardian/Witness-Provenienz-Datenbank offen.

### Entwicklungsnachtrag 121–135

- [x] Gefensterte Creator-Abrechnung, Epoch-Budget, finanziertes QF-/Buyback-Burn-Modell, Cross-chain-Deckungsmodell, Genesis-Origin-Descriptor und read-only Economic AI Bridge integriert.
- [ ] Neue CI/Betreiberabnahme, echte Handels-/Identitätsnachweise, IBC-Eureka/Pool-Execution, NFT-/Reputation-Issuance, Native-Migration und produktive Ökonomie offen.

### Entwicklungsnachtrag 136–143

- [x] Regionale Operator-Konzentration, Governance-/Bounty-Budgetstudie, besicherte Lending-Analyse und Guardian-Citizen-Qualifikationsmodell integriert.
- [ ] Neue CI/Betreiberabnahme, echte Mitglieder-/Lock-/Slash-Proofs, direkte SDK-Escrow-Ausführung (direkter Reservierungsübergang im Offline-Modell vorhanden), Subtoken, Oracle, Lending und Guardian-Ernennung offen.

### Entwicklungsnachtrag 144–156

- [x] Gepinnter Evolution-Bericht, Rarity-Labor, vorhandenes Contribution-Replay, Multi-Chain-Kandidaten, Export-Recovery-Adapter, Langzeitvergleich und lesende KI-Brücke integriert.
- [ ] Neue CI/Betreiberabnahme, vollständige Fenster, echte Creator-/Pool-State-Proofs, externe Light Clients, dauerhafter Scheduler und Policy-Entscheidungen offen. PoC-Power bleibt gesperrt.

### Entwicklungsnachtrag 157–175

- [x] Kompiliertes Modulprofil, Versions-/Store-/Permission-Probes, Abhängigkeits-Review und native Projektionen integriert; bestehender Vier-Validatoren-Drill um kryptografische Commit-Prüfung ergänzt.
- [ ] Neue CI/Betreiberabnahme, verbindliche native Unit-Entscheidung, echte Store-Migrationen, produktive Creator/Tokenfactory/INPI-Ausführung, externe IBC-Verbindungen und sichere x/chain-Ablösung offen.

### Entwicklungsnachtrag 176–190

- [x] Compact Multiproof, Genesis-Integritätsbericht und read-only Transaktionsordnungsstudie integriert.
- [ ] Neue CI/Betreiberabnahme, formale Encoding-Freigabe, unabhängige Archive und zukünftige Proposer-Policy bleiben offen.

### Entwicklungsnachtrag 191–205

- [x] Isolierte Tokenfactory-Lifecycle-, Pool-, Route-, Upgrade- und Storage/Oracle-Studien integriert.
- [ ] CI/Betreiberabnahme, echte Bank-/IBC-/Governance-Integration und unabhängige Beweise offen.

### Entwicklungsnachtrag 206–225

- [x] Kombinierter Sicherheitsbericht, historische Regelbindung, zusätzliche Claim-Receipt-Negativtests und redigierter Git-Snapshot-Scan integriert.
- [ ] Neue CI/Betreiberabnahme, autoritative State-Proofs, historischer Binary-Nachweis, vollständiger Secret-/Key-Audit und tatsächliche Schlüsselrotation offen.

### Entwicklungsnachtrag 226–248

- [x] Öffentliche Key-Lifecycle- und Multisig-Studie, Staging-Scan, Legacy-Migrationsmodell und Kapazitätsplanung integriert.
- [ ] Neue CI/Betreiberabnahme, echte Hardware-Multisig, Schlüsselrotation, Asset-Migration und gemessene Infrastrukturkapazität offen.

### Entwicklungsnachtrag 249–265

- [x] Deployment-Profil, portables Event-Journal, PostgreSQL-Fixture, Fragment-Recovery und read-only Recovery-Terminprüfung integriert.
- [ ] Neue CI/Betreiberabnahme, Container-Build, tatsächlicher State-Sync, externe Archivbetreiber und Witness-/IPFS-Verankerung offen.

### Entwicklungsnachtrag 266–280

- [x] Master-Integrationsprüfung, Modulstatus, kanonische Genesis- und Regelreferenzen sowie getrennte Testnet/Mainnet-Review-Gates integriert.
- [ ] Neue CI/Betreiberabnahme, unabhängige Betreiber, State-Sync, native INPI-Migration und formale Freigaben offen.
