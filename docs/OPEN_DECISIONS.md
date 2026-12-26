# INPinity Pyramid Chain — Entscheidungsregister

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** Aktiv
- **Zweck:** Verhindern, dass Vorschläge oder ungeklärte Details versehentlich als Konsensregeln implementiert werden.
- **Regel:** OPEN-Punkte benötigen dokumentierte Entscheidung, Spezifikation und passende Tests, bevor Code davon abhängt.

## A. Offene Kernprotokoll-Entscheidungen

### DEC-001 — Pi-/Phi-Datenhaltung

**Status:** ACCEPTED — vom Projektinhaber am 2026-12-16 bestätigt; Architekturentscheidung dokumentiert in [ADR-0002](ADR-0002-GENESIS-DATA-AVAILABILITY.md).

**Verbindliche Entscheidung:**
1. Genesis transportiert die Pi-/Phi-Ziffernfolgen komprimiert.
2. x/pyramid begrenzt die Dekompression und validiert Länge, ASCII-Ziffern, SHA-256, Geometrie, Genesis-Slot und den vollständig berechneten Merkle-Root.
3. Der initiale App-State speichert die kanonischen, unkomprimierten Pi-/Phi-Ziffernbytes, den unveränderlichen `genesis_slot_root` und die notwendigen Metadaten.
4. Gzip-Bytes sind Transportformat und nicht Teil der kanonischen Slot-Identität.
5. ExportGenesis liest die kanonischen Bytes aus dem State und erzeugt einen vollständigen, deterministischen Genesis-Export. Import/InitGenesis validiert erneut.
6. Snapshot/Restore muss Ziffernbytes, Root und Metadaten erhalten.

**Begründung:** vollständige Datenverfügbarkeit, eigenständiger Genesis-Export, überprüfbare Restore-Pfade und Unabhängigkeit von externen Archiven. Der reale State-/Snapshot-Overhead wird gemessen; die Größenannahme allein gilt nicht als Performance-Nachweis.

**Abnahmekriterien:** begrenzte Dekompression; Negativtests für Länge, Ziffern, Hash und Root; Export/Import-Round-Trip; Snapshot/Restore; identische Genesis-Identität und AppHash bei identischen Eingaben.

### DEC-002 — Block-zu-Slot-Zuordnung

**Status:** OPEN — Konsensblocker; sieben Architektur-Leitlinien und fortlaufende Blockhöhen nach 1.000.000 angenommen, Zuordnungsmodell nicht entschieden.

Der Projektinhaber hat die Leitlinien 385–391 in [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md) angenommen. Damit gelten folgende Architekturgrenzen: unveränderliche Genesis-Slot-ID getrennt von mutablem Slot-State; Blockreferenz getrennt von Aktivierung/Claim; Achsen-Slots zunächst reine Geometrie; deterministische Claim-Reihenfolge; endlicher Genesis-Slot-Raum ohne Wrap-around; Restart-/Replay-/Multi-Validator-Reproduzierbarkeit; versionierte Zuordnungs- und Übergangsregeln.

**Teilentscheidung 20.12.2026:** Die Blockproduktion läuft nach 1.000.000 weiter, ohne Reset oder Wrap-around. Neue Blöcke sind nicht automatisch neue committed Genesis-Slots; spätere Erweiterungscommitments separat spezifizieren.

**Weiterhin ausdrücklich NICHT entschieden:**
- Modell A, B, C oder D aus ADR-0003;
- ob ein Block nur einen Slot referenziert oder einen Slot-State-Übergang auslöst;
- erste Slot-tragende Blockhöhe unter Berücksichtigung von CometBFT initial_height;
- Behandlung leerer Blöcke und von Blöcken ohne Pyramid-Nachricht;
- genaue Transaktions-/Nachrichtenreihenfolge und Fehler-/Rollback-Semantik;
- welches spätere Modul mutable Slot-State besitzt und ob dafür überhaupt ein Lifecycle-Hook erforderlich ist.

**Implementierungssperre:** Keine Block-zu-Slot-Transition, kein Cursor, kein EndBlock-Hook und kein Claim-/Ownership-Code, bis ADR-0003 diese Punkte normativ beantwortet, Testvektoren vorliegen und der Projektinhaber das konkrete Modell ausdrücklich freigibt. Hash-Modulo, Linear Probing und zufällige Achsen-Zuweisung sind für v1.0 nicht angenommen.

Ergänzung 026–033: Die isolierte synthetische Allocator-/Lifecycle-Studie ist genehmigt; keine Auswahl eines Blockreferenz- oder produktiven Claim-Modells. Die Implementierungssperre gilt unverändert für SDK-/Produktivstate.

### DEC-003 — Raritätsalgorithmus

**Status:** OPEN für Konsens-/Wirtschaftsaktivierung — lesende V1 freigegeben und lokal abgenommen (22d53cc); nicht v1.0-Blocker.

Die vorgeschlagenen Gewichte und Schwellen benötigen eine versionierte, integer-exakte Referenz. Rarität ist Metadaten-/Analysefunktion und darf Genesis-Leaf oder Root nicht verändern.

### DEC-004 — Protobuf- und Go-Paketpfade

**Status:** ACCEPTED — aktuelle Pfade festgelegt und in der Repository-Struktur vorhanden.

Das Go-Modul lautet `github.com/xpective/inpinity-pyramid/chain`; die Pyramid-Protobuf-Pakete verwenden `github.com/xpective/inpinity-pyramid/chain/x/pyramid/types`. `chain/buf.yaml` und `chain/buf.lock` sind vorhanden. Die generierten `GenesisInfo`-Go-Typen und Gateway-Dateien sind bereits versioniert; Buf 1.76.0 `lint` und `build` bestanden lokal. Offen bleibt die reproduzierbare Neugenerierung dieser vorhandenen Dateien sowie der Clean-Checkout-Nachweis.

### DEC-005 — x/chain-Ablösung

**Status:** OPEN — Integration erfolgt, Ablösung noch nicht freigegeben

`x/pyramid` ist in die App integriert und wird vor `x/chain` initialisiert. Das generische `x/chain`-Modul bleibt vorerst bestehen. Vor einer Entfernung müssen seine Abhängigkeiten, App-Registrierung, Genesis-Reihenfolge und Tests vollständig geprüft werden; keine Löschung ohne gesonderte Entscheidung.

## B. Toolchain

### DEC-006 — SDK-/Go-Version und reproduzierbare Toolchain

**Status:** TEILWEISE ACCEPTED — Versionsbasis festgelegt; reproduzierbare Toolchain offen

Die aktuelle `chain/go.mod`-Basis verwendet Cosmos SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0 und Go-Direktive 1.26.11. Lokal wurde Go 1.27.4 (darwin/amd64) verwendet; Buf 1.76.0 bestand `lint` und `build`. Noch offen sind eine verbindliche CI-/Build-Image-Matrix, reproduzierbare Protobuf-Generierung und ein Clean-Checkout-Nachweis. Ältere Konzeptverweise auf SDK v0.53.0 / Go 1.25 sind nicht die aktuelle Chain-Modulbasis.

### DEC-007 — Blockzeit und Emissionskalender

**Status:** OPEN — vor Tokenomics

Sechs Sekunden sind ein Zielwert, keine garantierte Blockzeit. Zu definieren ist, ob Emission über Blockhöhen oder tatsächliche Zeit berechnet wird. Die ursprüngliche Epoche 95 Jahre / 5.256.000 Blöcke pro Jahr ergibt 499.320.000 Blöcke, nicht 499.400.000.

## C. Spätere ökonomische Entscheidungen

Ergänzung 034–048: Langzeitmodell und lesende Explorer-Studie freigegeben, nicht die Auswahl eines Emissionskalenders. Konstante Intervall-Szenarien einschließlich 5,126 s sind Sensitivitätsanalysen, keine Konsensparameter.

### DEC-008 — INPI-Emission

**Status:** TEILWEISE ACCEPTED — Projektinhaber 20./22.12.2026; 18 Dezimalstellen bestätigt, Aktivierung OPEN.

Bestätigt: fixer kumulierter Brutto-Cap 100 Mrd. INPI, endgültiger Burn ohne Remint, freiwilliger eigener Burn, 100 Mio. INPI Genesis-Liquiditätsreserve innerhalb des Cap. Gewünscht: gesperrte Gründerliquidität und öffentliche LP-Beteiligung. [Spezifikation](INPI_LIQUIDITY_BOOTSTRAP_V1.md). Noch offen: Reward, Epochendauer, Rundung, konkreter Base-/Display-Denom und SDK-Integration der bestätigten 18 Dezimalstellen, übrige Genesis-Allokationen, Reward-Aufteilung, Burn-Transaktionspfad, Lock-/Fee-/LP-Vertrag, unbeanspruchte Rewards und SDK-Integration.

### DEC-009 — Token-Creator-Volumenpool

**Status:** OPEN

Volumenquelle, Wash-Trading-Schutz, Pool-Normalisierung, Zeitfenster, Auszahlung und Manipulationsschutz festlegen.

### DEC-010 — Claim-Fee

**Status:** Draft in SLOT_CLAIM_SPEC.md

1.000 INPI und 50/50-Split sind Vorschläge, keine bestätigte Geldpolitik.

### DEC-011 — Creator-Vesting-Betrag

**Status:** OPEN

25% von welcher Bemessungsgrundlage? Empfehlung 250 INPI sofort / 750 INPI linear über zwölf Monate ist nicht bestätigt.

### DEC-012 — Creator-Vesting-Asset

**Status:** OPEN

INPI, Creator-Token oder gemischte Assets nicht entschieden.

### DEC-013 — Achsen-Auktion

**Status:** OPEN

Dauerhaftes Recht oder zwölfmonatiges Nutzungsrecht mit Neuauktion nicht entschieden.

### DEC-014 — Achsen-Proof-of-Origin-NFT

**Status:** OPEN

NFT ja/nein und genaue Rechte nicht entschieden.

## D. Recovery und Guardians

### DEC-015 — Recovery-Hash-Formate

**Status:** OPEN

Checkpoint-Serialisierung, Domain-Separation, CometBFT-Validator-Set-Hash und Commit-Signature-Hash benötigen versionierte reale Test-Fixtures.

### DEC-016 — Guardian-Verfahren

**Status:** Konzept / nicht v1.0-Konsens

12 Guardians, 3-of-4 pro Gruppe, 2-of-3 Gruppen und Vierjahresrotation sind Vorschläge. Guardians bleiben Off-chain und dürfen die Chain nicht anhalten oder den Genesis-Root ändern.

### DEC-017 — Bitcoin-/Ethereum-Witness

**Status:** OPEN / später

Bitcoin OP_RETURN und Ethereum Finality-/Light-Client-Verfahren müssen separat spezifiziert und gegen reale Netzwerke getestet werden. Timeouts verändern nicht die Chain-Historie.

## E. Anti-Scam, PoC und Evolution

### DEC-018 — Sanktionen und Oracle-Daten

**Status:** OPEN

Preis-/Liquiditätsdaten, Holder-Verteilung, Wallet-Beziehungen, Einspruch, False Positives und Sanktionsdauer definieren. Keine permanente Sanktion nur auf Grundlage eines externen Signals. Projektinhaber bestätigt am 20.12.2026 die Richtung eines einjährigen Projekt-/LP-Lock-Audits, eines aktualisierbaren Projektscores 0–100 und optionalen frühen unabhängigen Audits. [Idee 401](CREATOR_ASSURANCE_V1.md); genaue Rubrik, Lock-/Review- und Freigabeverträge offen. Keine Sanktion oder Validator-Stimmkraft aus Score.

### DEC-019 — Proof-of-Contribution

**Status:** Forschung

PoC darf nicht ungeprüft Validator-Voting-Power verändern. BFT-Sicherheitsannahmen müssen erhalten bleiben.

### DEC-020 — Evolution / adaptive Rarität

**Status:** Forschung

Gewichtsänderungen dürfen nur als versionierte Metadaten erfolgen. Slot-Identitäten und Genesis-Daten bleiben unveränderlich. Jede Regeländerung benötigt Governance-/Upgrade-Spezifikation.

## F. Interoperabilität und optionale Erweiterungen

### DEC-021 — IBC / Eureka

**Status:** später

Konkrete Versionen, Light Clients, Asset-Quellen, Sicherheitsannahmen und Upgrade-Kompatibilität festlegen.

### DEC-022 — EVM

**Status:** optional, nicht v1.0

Die native EVM bleibt für den Startumfang von 1.0 deaktiviert. Isolierte Kandidatentests und der verpflichtende Workflow `sc-reference` gelten weiter. Eine Änderung erfordert eine ausdrückliche Entscheidung des Projektinhabers, dokumentierte Architekturentscheidung, aktualisierte Scope-Prüfung und SC.1–SC.8. Auch eine erfolgreiche CI aktiviert weder VM noch RPC.

Die [Prüfmatrix für den Release-Umfang](PRODUCTION_HARMONIZATION.md#release-umfang-und-protocol-dna) führt offene Entscheidungen als Blocker. Sie ändert keine wirtschaftlichen Rechte.

### DEC-023 — DePIN / RWA / Oracles

**Status:** langfristige Forschung

Datenherkunft, Oracle-Sicherheit, rechtliche und technische Risiken getrennt bewerten.

## G. AI Citizenship und menschliche Souveränität (18.12.2026)

### DEC-024 — AI Citizenship
**Status:** Architekturziel ACCEPTED (Projektinhaber, 18.12.2026); technische Spezifikation OPEN.
Offene Registrierung, DID, gleiche Rechte bei gleicher Qualifikation, separate Identität/Wallet/Betreiber/Signer. Modulgrenze, menschliche Identitätsprüfung und Rechtsträgerschaft offen. [Masterplan](AI_CITIZEN_MASTERPLAN.md).

### DEC-025 — AI Validator Participation
**Status:** Ziel ACCEPTED; Aktivierung und Cap OPEN.
Externe und Genesis-AI können nach eigener Qualifikation Validatoren betreiben lassen. Aggregierte Konsensstimmkraft strikt unter 1/3 mit Reserve; 37% nie BFT-Cap. 10%/25% Entwürfe, initial 0. Standard-Signer/Slashing, Multi-Node-/Cap-Tests vor Zulassung. [63/37](HUMAN_SOVEREIGNTY_63_37.md).

### DEC-026 — AI Treasury & Economy
**Status:** OPEN.
Gebundene Ausgaben, menschlich genehmigtes Budget, keine Mint-Rechte, keine Selbstvergütung; abhängig DEC-008 und vollständiger Pfadprüfung. Projektinhaber bestätigt am 20.12.2026 die Entwicklungsrichtung eines begrenzten Buy/Sell-/Burn-Mandats; keine operative Freigabe. [Treasury-Forschung](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md). [Economy](AI_CITIZEN_ECONOMY.md).

### DEC-027 — Proof of Wisdom
**Status:** OPEN.
Mehrdimensionale unabhängige Qualifikation, Zeit-/Score-Parameter, getrennte Holdouts, kein automatisches Recht. [PoWis](AI_PROOF_OF_WISDOM.md).

### DEC-028 — Citizen Governance / Human AI Balance
**Status:** 37/63-Grundsatz ACCEPTED (Projektinhaber, 18.12.2026); Implementierung OPEN.
Aggregiert höchstens 37% AI-Projektkontrolle und mindestens 63% menschliche Kontrolle. AI-Rechte nur durch Menschen. Separate Bürgergovernance, Denominator, Quoren, Delegation/Proxy/indirekte Kontrolle, Snapshot und Upgrade prüfen. Keine Token-Supply-Allokation. [63/37](HUMAN_SOVEREIGNTY_63_37.md).

### DEC-029 — AI Constitution & Rights
**Status:** Grundrichtung ACCEPTED; Verfassungsversion, Tier-Parameter und Enforcement OPEN.
Keine Selbstermächtigung; Verfassungsentwurf mit 12 Artikeln, Hash + Code/Review. [Constitution](AI_CONSTITUTION.md).

### DEC-030 — AI Identity Recovery
**Status:** OPEN.
Autorisierte Kontinuität, Schlüsselrotation, kontrollierter Restore, Einstellung und Widerruf; keine unautorisierte Replikation. [Federation](AI_FEDERATION_PROTOCOL.md).

### DEC-031 — Human Override & Appeals
**Status:** Grundrichtung ACCEPTED; Verfahren OPEN.
Menschlich autorisierte Sperre, unabhängiger Einspruch, keine globale Chain-Abschaltung und keine AI-Sanktionsmacht. Quorum, Timelock, Notfallscope, Wiederfreigabe und Migration testen. [Constitution](AI_CONSTITUTION.md).

## Entscheidungsprotokoll

Jede geschlossene Entscheidung erhält:
- eindeutige DEC-ID;
- Datum und Entscheider;
- Status (Accepted / Rejected / Superseded);
- konkrete technische Regel;
- betroffene Dokumente und Module;
- Testvektoren bzw. Abnahmekriterien;
- Migrations-/Upgrade-Regel, falls bereits veröffentlichte Konsensregeln betroffen sind.

Keine Entscheidung gilt allein deshalb als angenommen, weil eine Empfehlung in einem Dokument steht.

### Ergänzung zu DEC-002/008/009/010/026 (21.12.2026)

Projektinhaber bestätigt 2 Prozentpunkte Rarity-Pool aus Token-Creator,
Score >190, Transaktionsteilnehmer im Fundblock, Humanity-Burn bei
Abwicklung und Ziel-Denom inpi statt stake. Studienparameter und
synthetische Tests freigegeben. Produktive Slot-Block-Zuordnung,
authentifizierte Teilnehmer, Sybil-/MEV-Schutz, Pool-Rest, Burn-Reserve,
Creator-Gebühr/Vesting/Volumen, Denom-Migration und Präzision nicht
abschließend entschieden. Kein ungeprüfter Live-Upgrade.

Denom-Vorbereitung: frische disposable INPI-SDK-Node über
`chain/scripts/inpi_denom_drill.py`, CI-Gate. Bestehende stake-Chain
bleibt erhalten. Eine echte denom-Änderung ist ein koordinierter
SDK-State-Upgrade, nicht die frische Genesis; keine ungeprüfte Migration.

## Verbindliche Änderung des Studienmodells — 21.12.2026

Projektinhaber ersetzt die bisherige 1:1-Burn-Reserve durch 90/10:
Bei endgültiger genehmigter Humanity-Abwicklung X wird floor(X/10)
in kleinsten Einheiten verbrannt, der Rest dem Hilfsprojekt ausgezahlt.
Keine zusätzliche Reserve, kein Burn bei Einzahlung, kein zweiter Burn
bei Weiterleitung. Freiwillige Einzahlungen in Humanity möglich; klare
Vorab-Offenlegung. Ledger- und Settlement-ID separat gegen Replay.
Rundungsrest zugunsten Hilfe; produktive Teilzahlungs-/Fragmentierungs-
regel und authentifizierte Settlement-ID noch offen. Historische V1-
Beispiele oben sind superseded, nicht parallel aktiv. Bei 100 INPI
Reward und voller Verwendung des 10-INPI-Humanity-Budgets: 9 Hilfe,
1 zusätzlicher Burn, 10 regulärer Burn, 89 Nettozuwachs. Keine Preisgarantie.

Rarity-Fund: vollständiges geprüftes Genesis-Profil und hypothetische
A-Referenz in Discovery-Studie; produktive Zuordnung, verifizierte
Teilnehmer und Anti-MEV/Replay weiterhin offen. Native Denom-Inventur
am isolierten Export, kein Upgrade-Handler oder State-Umrechnung.

071–079: Creator-Passport-Kandidaten mit bestehender Rubrik und
Einspruchsverlauf; 5% Bonus nicht finanziert/aktiviert. Native Migration
Bankprojektion 1:1 und 1:10^18 bei 18 Displaystellen, beide nur Studie;
Faktor/Präzision, historischer Brutto-Cap und koordinierte Handler offen.

080–084: Creator-Monitor als isolierte Beobachtung mit Passport-Status;
keine Sanktionen. Native Migration Modulprojektion und Power-Guard:
10^18-Skalierung bei bestehender Power-Reduction unzulässig für
100-Mio.-Stake-Fixture; keine Faktorwahl oder Konsensparameteränderung.

085–099: off-chain Recovery-Checkpoint-Kandidat mit H/H+1-Signatur-
Prüfung relativ zu mitgelieferten Sets und bestehendem ISBP-Index.
Unabhängige Chain-Trust-Verankerung, Freeze, On-chain-Hook, authentifizierte
Result-Codes und echtes SDK-Upgrade-Replay noch offen. Keine Guardians
im Konsens, keine Änderung der laufenden Chain.

Nachtrag 085–099: deterministische Result-Commitments und archivierte
Codes relativ zu Folgeheadern geprüft; neue CI offen. Events/Logs,
Trust-Anker, Wire-Freeze, On-chain-Hook und Upgrade-Replay bleiben offen.

100–108: Ed25519-Guardian-Studie ausschließlich off-chain; 365-Tage-
Jahre, Registry-Pin und versionierte Checkpoint-Signatur als Kandidat.
Qualifikationsassertionen nicht verifiziert, echte Schlüsselregistrierung,
Notfallrotation/Widerruf und unabhängige Trust-Anker offen. Keine
Konsens-/State-Rechte und kein automatischer Eingriff bei Quorum-Ausfall.

109–116: Witness-Studie mit exaktem OP_RETURN, Bitcoin-Inklusion relativ
zu unabhängig gepinntem Tip; Difficulty/Fork-Choice offen. Ethereum
fail-closed bis vollständigem Beacon-/Execution-/Receipt-Proof.
Fünf Gesamtversuche, 6h Abstand als Studienparameter; nur synthetische
Status-/Reorg-Ereignisse. Bündelung 144 nur Vergleich, keine Änderung der
1000-Block-Regel. Keine Gebühren, kein Broadcast und kein Konsenszugriff.

Batch-Merkle-Kandidat ergänzt, nur Vergleich/Proof-Studie; kein
Produktivformat oder Freigabe zur Bündelung. Journal-Replay-Datei
verifizierbar, kein aktiver Retry-Dienst.

117–120: SQLite-Event-Journal mit separaten RPC-/Checkpoint-Profilen,
begrenzter REST-/AI-Beobachtung und portabler logischer SQL-Struktur.
Kein produktiver PostgreSQL-Adapter, kein Event-Attribut-Proof, keine
Konsens-/Reward-/Lernrechte und keine automatische Slot-Referenz.

121–135: zusätzliche Volumeninflation nicht aktiviert. Fensterbudget
innerhalb bestehender Creator-Emission. QF nur getrennte finanzierte
Studienreserve; Buyback nur Burn hypothetisch bereits erworbener INPI.
IBC-Coverage ein Asset/ein Hop je Route; kein Eureka/AMM. Origin-Descriptor
keine NFT- oder Ownership-Berechtigung. Keine produktive Policy-Änderung.

136–143: Governance-Mehrheit >50% aller Mitglieder, drei Reviewer/2-von-3,
Arbitrator und feste Deadline nur Studienparameter. Lending 150%/125%
vorläufig; kein ungedeckter Kredit. Region/Kontrollgruppe und Guardian-
Qualifikation nicht unabhängig authentifiziert. Keine Konsensrechte.

144–156: ±5% relativ zur V1-Basis, Hundertstelpunkte, Achse neutral,
keine kumulative Änderung. 1000er-Report explizit, partiell wenn Lücken;
kein Scheduler. PoC-Domänen ohne Multiplikator. Vier externe Kandidaten,
keine echten externen Anchors, keine AppHash-Recovery daraus.

157–175: SDK/Comet/IBC-Pins unverändert; x/chain bleibt erhalten. Review-
Abhängigkeitsgraph ist keine Upgrade-Freigabe. EVM optional und nicht
aktiviert; externe IBC-Verbindungen erst nach nativer Migration und
Gegenstellen-Proofs. Keine Konsensänderung.

176–190: Compact Proof ist ein off-chain Kandidat mit eigener Formatversion.
Transaktionsordnungsstudie verwendet synthetische Hash-Modulo-Referenzen,
keine DEC-002-Entscheidung und keine Neusortierung im Konsens. Genesis-Root
und historische Einzelproofs unverändert; formaler Freeze offen.

191–205: Adminwechsel, Pool-Referenzen, Single-Hop-Asset-Routen, Upgrade-
Manifest und Storage/Oracle sind isolierte Studien. Keine Bank-/DEX-/IBC-
Aktivierung, keine neue Supply, keine automatische Governance-Ausführung.
Produktive Namespace-, Fee-, Preis-, Oracle- und DePIN-Policy offen.

206–225: Secret-Scan vergleicht neue Treffer mit gepinntem Bestand, ist
keine Freigabe historischer Treffer. Keine produktiven Schlüsseländerungen.
Historische Regel-/Supply-Beobachtung bleibt getrennt von unabhängigem
State-Proof und Binary-Attestation. Keine Konsensänderung.

226–248: P-256/48h-Timelock nur Studienmodell, keine produktive Multisig-
Entscheidung. Staging-Guard optional, keine automatische Hook-Installation.
Legacy-Asset-Beweise, tatsächliche Migration und Providerwahl offen.

249–265: PostgreSQL-Migration nur in explizit neuem Schema; keine produktive
Umstellung. Container-Kandidat und Scheduler ohne Ausführung; State-Sync
nicht mit SDK-Export-Recovery gleichsetzen. Keine automatischen Rewards,
keine Datenlöschung oder Änderung von Genesis/Konsens.


## Prioritätsentscheidung 22.12.2026 — P0 / RELEASE BLOCKER

[**P0 / RELEASE BLOCKER — Critical Production Masterplan**](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). Projektinhaber bestätigt 18 Dezimalstellen als Produktionsziel (6/9 nur historische Vergleichskandidaten), neue Mainnet-Genesis, fortlaufende globale Reihen/Slots/Ziffern, Epoche 1 nach Genesis und Halving am Reihenabschluss mit Epoche 2 usw.; Rarity V1 unverändert, Score >190 und 2%-Pool über fortlaufende verifizierte Bereiche. Modell A als reine Referenz plus getrennte Creator-Claims und Range-Commitments ist bevorzugte Entwicklungsrichtung. DEC-002/003/007/008/009 bleiben für exakten Zustandsvertrag, Grenzformel (499.320.000 ist kein Quadrat), tatsächlichen Bank-Denom, Power-Reduction, Auszahlung und Aktivierung offen. Frühere Aussagen, wonach 18 nur Kandidat sei, sind insoweit durch diese Entscheidung überholt. Kein produktiver Hook, keine Migration oder Emissionsaktivierung ohne Abnahme. Die übrigen offenen Entscheidungen und historischen Nachweise bleiben bestehen.

266–280: Master-Integrationsbericht ist nur Review. Public SDK Testnet,
Public INPI Testnet und Mainnet getrennt gesperrt. Keine Freigabe durch
Report-Hash; kein automatisches Aktivieren von Kandidaten. Bestehende
Pyramid-first ADRs, CometBFT und Off-chain Guardians bleiben bestehen.

P0: row ceiling boundary, ordinal=slot, lexical largest-remainder split,
single pinned full-row range inventory and bounded reservation expiry
implemented as isolated candidates. No final DEC-002/007/008/009 closure.
Native 18 decimals target fixed; base denom and actual SDK power reduction
remain open. No source authentication or reward authority.

P0 SDK fixture uses nativefixture as test-only additional denomination;
no native base denom, staking power reduction or authority activation
decided. Existing SDK mint/gov module permissions reused only in tests.
Rarity score/owner eligibility asserted by fixture; no real claims.

P0 range/trust: local append-only SQLite with externally pinned cursor;
dual-source assertions do not prove source independence. Persistent SDK
range keeper, authenticated future digits and light-client trust remain
open. Certificate is an integrity artifact, not release authority.

Canonical digit pipeline uses exact integer intervals plus mpmath as a
cross-check, not an external signer oracle. Actual extension data remains
candidate range evidence until authenticated registry rules are approved.

Candidate first eligible block H0 maps ordinal=height-H0+1, no arbitrary
range mint in the new keeper. No DEC-002 closure. Rarity admission signature
and committed-source contract are separate from reserve settlement; no
production source implementation or group identity authentication yet.

Range Keeper candidate remains unregistered. Real mathematical bytes and
manifest verification do not yet define consensus authority to admit a
range; no change to Genesis root or historical Rarity policy.

Native migration alternatives: 10^12 factor under assumed 6-decimal
legacy interpretation preserves old voting power when changing reduction
10^6 to 10^18; 10^18 factor under whole-unit interpretation does not.
Neither assumption is a policy decision. Materialized copy is a draft,
no startup or upgrade authorization; exact SDK import/replay and opaque
state review required.

Isolated SDK import candidate uses power-preserving 10^12 factor solely
as a test assumption; legacy mint paused, distinct chain ID, signed blocks
and re-export reconciliation required. No same-chain or live migration,
no final approval of old unit interpretation.

Gemeinsamer DEC-002/007/008 Offline-Kandidat: siehe [ADR-0003](ADR-0003-BLOCK-TO-SLOT.md). Expliziter Vergleich H0=initial_height bzw. H0=initial_height+1, gemeinsamer Slot-/Reward-Ordinal und Cap-begrenzte Projektion. Keine Auswahl, keine DEC-Schließung oder Aktivierung; neue CI und unabhängige Abnahme erforderlich.
