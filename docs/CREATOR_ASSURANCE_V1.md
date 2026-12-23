# Idee 401 — Creator Lifecycle & Continuous Project Assurance

20.12.2026 · Projektinhaber bestätigt die bisherige Claim-Richtung,
ein Projekt je Wallet, zusätzliche Wartezeit von einem Monat,
einjähriges LP-Lock-/Projekt-Audit, Score bis 100 und optionalen
vorgezogenen externen Audit. Creator-Sonderrechte gewünscht.
Keine Aktivierung oder finale Konsensfreigabe. DEC-002 und konkrete
Lock-/Fee-/SDK-/Axis-/Vesting-Verträge bleiben offen.

### 401. Living Creator Assurance Passport

Projektbezogener, versionierter Nachweis statt allgemeiner
Personenbewertung. Bewahrt Ideen 61–84 (insbesondere 72–76),
303–318, 398–400 und DEC-018/019. Der erste reguläre Score
wird nach einem vollständigen Jahr ermittelt; spätere Bewertungen
dürfen steigen oder fallen. Historische Scores bleiben nachvollziehbar.
Ungeprüft ist nicht 0 Punkte und kein Betrugsurteil.

## Lifecycle

Vorschlag zur präzisen Zeitdefinition: 30*86400 Sekunden nach
bestätigtem Claim, zusätzlich zur bisherigen Citizen-Lock-Richtung
(1000 INPI / 31536000 s, konkrete Owner-/Denom-/Fee-Regeln offen).
Erneute Citizen-Eligibility bei Erstellung. Mehrere Slots möglich,
aber pending, active, paused und disputed belegen denselben
einzigen Projektplatz. Nach ordnungsgemäßer Archivierung erneut
30 Tage, keine automatische Freigabe durch Burn, Pause, Score
oder neues Claim. Archivierung darf LP-Locks, Token-Holder-Rechte
und offene Pflichten nicht umgehen; konkrete Bedingungen offen.
Ein Wallet-Limit löst keine Sybil-Angriffe; keine automatische
Gleichsetzung verschiedener Wallets oder Personen.

## Beobachtung, Lock und Audit

365*86400 Sekunden kontinuierliche Beobachtung des Projekts
mit nachgewiesenen, qualifizierenden, projektgebundenen LP-Rechten
im Lock. Beginn nicht vor Projektlaunch und tatsächlichem
qualifizierendem Lock. Lock-Mindestanteil, Denom, echte Reservequalität,
Lock-Owner und zulässige Migration ausdrücklich spezifizieren.
Nicht alle fremden Public-LP-Anteile sperren; insbesondere Creator-LP
von freien Nutzer-LP trennen. Ein nomineller LP-Lock beweist weder
Wert noch Sicherheit. Bei Unterbrechung neu qualifizieren.
Quartalsnachweise für Tage 90, 180, 270, 365 als Zeitkandidat,
mit realen Coverage-/Revision-/Herkunftsbelegen; keine bloßen Flags
im produktiven State. Ablaufende Locks müssen aktuell kenntlich
gemacht werden. Die isolierte Studie verlangt einen noch aktiven
Lock bei der Bewertung; am exakten Ablauf ist der aktuelle
Review-Status nicht mehr gültig. Historische Nachweise bleiben.

KI sammelt und analysiert nachvollziehbare Projektbelege off-chain:
Supply und Admin-Rechte, LP-Lock und Reserveherkunft, Releases,
Tests, Dokumentation, Entwicklungsnachweise und offene Risiken.
KI-Berichte mit Chain-ID, Projekt-ID, Denom, Code-/Policy-Version,
Beobachtungszeitraum, Beleg-Hash, Prüfmethodik, Unsicherheiten und
Änderungsverlauf. On-chain später nur authentifizierte, versionierte
Attestationsreferenzen; kein nondeterministischer KI-Aufruf im Konsens.
Fehlende Belege sind unbekannt, keine automatische Sanktion.
Unabhängige menschliche Review-Freigabe, Korrektur, Einspruch,
Interessenkonflikte, Datenminimierung. Keine automatische Sperre,
Beschlagnahmung, Mint-Befugnis oder BFT-Stimmkraft aus KI-Score.

Optionaler kostenpflichtiger externer unabhängiger Audit kann
einen früheren, klar gekennzeichneten Score ermöglichen. Zahlung
kauft weder Punkte noch Freigabe. Gleiche Rubrik, unabhängige
Prüfung und aktueller Lock; kein Umgehen der Claim-/Ein-Projekt-,
Supply- oder Lock-Regeln. Früher Score ist keine einjährige Historie
und keine Garantie. KI-Beobachtung kann Kosten reduzieren, ersetzt
keinen erforderlichen unabhängigen Sicherheits-/Rechtsaudit.

## Score-Kandidat (Projekt, nicht Citizen)

| Bereich | Maximal |
|---|---:|
| Supply-Integrität und Admin-Rechte | 25 |
| Liquiditäts-Lock und nachvollziehbare Reserven | 25 |
| Projektfortschritt und überprüfbare Nachweise | 20 |
| Sicherheit, Tests und Fehlerbehandlung | 20 |
| Transparenz, Offenlegung und Dokumentation | 10 |
| Summe | 100 |

Keine Bewertung der Person, Religion, Vermögen, Social Credits oder
bloßer Tokenpreis. Keine Punkte durch bezahltes Volumen, Eigentrades,
Wallet-Aufteilung oder unbestätigte KI-Aussagen. Konkrete objektive
Teilpunkte, unabhängige Attestierer, Gültigkeit und Revisionen offen.
Materiale Änderungen erfordern neue Prüfung; alte Scores nicht als
aktuell anzeigen. Ideen 77/78 (Score <30 / Bonus ab70) bleiben
Entwürfe; kein Score darf ein zweites aktives Projekt oder
zusätzliches Minting freischalten. Keine Anlageempfehlung oder
Sicherheitsgarantie; Nutzer sehen Belege und offene Risiken.

## Creator-Rechte vs Validatoren

Creator: Projekt-Namespace, eigener Token nach genehmigter Policy,
Projekt-Metadaten/Updates, eigene Pools und freiwillige Incentives,
perspektivisch genehmigter Creator-Pool und Governance-Teilnahme.
Keine automatische Validator-Stimmkraft oder Validator-Rewards.
Creator kann zusätzlich einen echten Validator betreiben oder
delegieren, nach normalen SDK-Staking-/Set-/Slashing-Regeln.
Ein Projekt betreiben ist wirtschaftliche Beteiligung, nicht
Blockvalidierung. Projekt-Score ist nicht BFT-Voting-Power;
63/37-Projektgovernance bleibt getrennt.

## Isolierter Go-Kandidat

chain/x/creator/policy prüft synthetische CreationView- und
ReviewView-Snapshots. Keine tatsächlichen Claims, Bank-Locks,
Signaturen, Prüfer, KI, persistenten Projektindizes oder Score-Rechte.
Die Revision ist ein synthetischer Hashstring; Gleichheit ist kein
authentifizierter Beleg. Die vier Quartalsflags und Rubrikpunkte sind
bereits vorgegebene Testdaten, keine echte KI-Analyse oder
Attestationsvalidierung. Ein früher Score und ein Jahres-Score
bleiben unterscheidbar. Keine automatische Sanktion.
Vor Keeper-Integration DEC-002, genaue Claim-/Lock-/Fee-/Lifecycle-
Regeln, atomare Creator- und Tokenfactory-Buchung, authentifizierte
Review-Historie, Fristen, Revisionen, unabhängiger Audit und Replay.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 401 | Isolierter Lifecycle-/Review-Kandidat | chain/x/creator/policy; 7 Go-Tests | echte State-/Claim-/Lock-/Audit-Integration und Freigabe |

Vorheriger Stand 92e159c lokal: 77/77 Skripttests, 8/8 Tokenfactory-
Tests, gesamte Go-Suite, Vet, Build und mod verify bestanden;
236/236 Markdown, 400 Chain-IDs, 70 GOV-IDs, Node 10445, Git 0/0.

Lokale Abnahme bei `1e06275`: 7/7 Creator- und 8/8 Tokenfactory-Tests,
77/77 Skripttests, gesamte Go-Suite, Vet, Build und mod verify bestanden.
Audit 237/237, Node 10558 synchronisiert. Keine tatsächliche Claim-,
Lock-, Score- oder Bank-Aktivierung.

## Beobachtungen zu Ideen 80 bis 83

Die Offline-Funktion `creator_signals` in `chain/scripts/interop_review.py`
prüft drei Vorschläge pro Projekt, Quelle und Zeitstempel. Sie verwendet
Sekunden, INPI-Basiseinheiten mit expliziter Dezimalzahl und ganzzahlige
Bestände mit derselben Einheit wie die Projekt-Supply. Die Schwellen sind
streng unter 48 Stunden, unter 100 INPI und über 90 Prozent Creator-Anteil.
Fehlende Werte bleiben unbekannt. Bei Supply null ist der Anteil undefiniert.
Idee 83 bleibt im stündlichen Vergleich `reconcile` getrennt.

Die Quelle ist eine Eingabe. Liquidität, Eigentümerzuordnung, Aktualität
und Vollständigkeit sind extern zu belegen. Die Beobachtungen lösen keine
automatischen Sperren, Score-Änderungen oder Auszahlungen aus.

## Ideen 071–079 — versionierter Creator Passport (21.12.2026)

Vorhandene Assess-Rubrik und 365-Tage-Lock unverändert, keine zweite
Reputation. `policy/passport.go` bindet Quartalsnachweise an exakte
90/180/270/365-Tage-Grenzen, Revisionen, Zeit und eindeutige Beleg-Hashes.
Jeder Review, Einspruch und unabhängige Entscheid geht in geordneten
Hash-Verlauf ein. Fixe synthetische Prüferliste, Owner darf nicht selbst
bewerten, ursprünglicher Prüfer darf Einspruch nicht entscheiden.
Materiale Revision/abgelaufener Lock veraltet Score. Offener Einspruch
unterdrückt aktuellen Score und alle Kandidaten; Withdraw erlaubt neue
Review-Historie. Fehlende Evidenz bleibt unbekannt. Score <30 ist nur
Prüfhinweis für ein späteres Projekt; ab70 nur 5%-Bonus-Kandidat aus
finanziertem Budget, keine Zahlung; frühe externe Reviews keine Vorteile.
Funding-Beobachtung ab nachgewiesenem Transfer maximal 30 Tage, nur
explizit vorqualifizierte historische Restriktionshinweise, keine
Kontaktschuld, keine automatische Kontosperre. Tx-Hash einmalig.
Keine echte Attestierer-/Quellen-/Signaturprüfung, kein persistierter
Passport, kein SDK-Wiring, keine neuen Rechte. Tests noch abzunehmen.

## Betreiberabnahme 00d8693 und Ideen 080–084

12 Creator-Policy-Tests, 4 Migrations-Tests, alle Go-Tests/Vet/Build/Mod
Verify bestanden; Node 15910, Git 0/0, 248/248 Markdown, Matrix 106/100/185.
Go-CI 50873480975 und Repository-CI 50873481008 erfolgreich.

`chain/x/creator/policy/monitor.go` verbindet die vorhandene Passport-
Bewertung mit vorqualifizierten synthetischen Marktbeobachtungen.
Schwellen aus 80–83 unverändert; ältere Python-Interop-Prüfung bleibt
als unabhängige Offline-Referenz bestehen. Exakte Integer/uint256,
fehlende Werte null, bei >3600 s Alter alle wirtschaftlichen Signale
unbekannt. Stundenvergleich nur gleicher Projekt-/Revision-/Quellen-/
Präzisionskontext, eindeutige Evidence-Referenzen. Supply-Flows werden
arithmetisch abgeglichen; kein Beweis tatsächlicher Mint-/Burn-Events.
Native beobachtete Reserve separat von nominaler Reserve; Teil-LP-Lock
nur Review-Signal, keine Forderung fremde LP einzufrieren. Keine
Preis-/Quellen-/Signer-Authentifizierung und keine automatische Sanktion.
`go run ./cmd/creatorreview` erzeugt synthetische Reportdaten, Go-Test
vergleicht eingechecktes Explorer-Fixture; GET /api/v1/creator/security/demo
und /explorer/creator-security.html zeigen ausschließlich dieses Fixture.
Keine echten Projekte oder personenbezogenen Daten. Browser-Abnahme offen.
Sicherheitsregeln bleiben in x/creator/policy, kein Guardian-Gatekeeper.

121–135: `pyramid_origin.py` verwendet den unabhängigen bestehenden
Genesis-Merkle-Verifier; Origin-ID bindet Netzwerk, Root, 1-basierte
Slot-ID, 0-basierten Index, Pi und Phi. Nicht übertragbarer Descriptor,
kein NFT, kein Besitznachweis und keine Creator- oder Passport-Rechte.
Reputation und Liquiditäts-/Scam-Prüfsignale bleiben im vorhandenen
Passport/Monitor. Echte Claim-/Ownership-/Reputationsbindung und NFT-
Standard, Revocation und Live-Issuance bleiben offen. Merkle-Recovery
nutzt vorhandene Proof-/Archive-Verifier; kein neuer State-Recovery-Pfad.

### P7 — reviewed lock commitment
ReplayPassport no longer returns a current score or bonus candidate when the currently reported LP lock end is shorter than the end committed to in the reviewed record, even if it is still in the future. Same or extended end remains eligible subject to the existing checks. This is a conservative review-only rule; a new independently verified review is required for a shortened commitment. Tests authored for same, extended and shortened end. No asset restriction or automatic reward.
