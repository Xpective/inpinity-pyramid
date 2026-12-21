# INPINITY Humanity & Solidarity Fund (IHSF)

Stand: 20.12.2026 · main · Governance-Erweiterung GOV-061–070.
**Projektinhaber-Vorgabe:** 10 % für Spenden und soziale Projekte,
zweckgebunden verwaltet und durch gemeinschaftliche Abstimmungen
anteilig verteilt. **Bemessungsgrundlage, Konten, Verfahren und
Aktivierung OPEN.** Keine aktive Gebühr, kein eingerichtetes Konto,
keine Auszahlung und keine Mint-Berechtigung durch dieses Dokument.

Ergänzung zu [GOV-001–060](PLURAL_GOVERNANCE_MILLENNIUM_ROADMAP.md),
insbesondere GOV-008/010/013/014/037/049/050/054–056. Der Humanity
Fund ist vom allgemeinen Community-Pool, Forschungsfonds, AI-Treasury
und den Creator-Pools buchhalterisch getrennt. Keine neuen Chain-IDs.

## GOV-061 — Zehn Prozent für menschliche Solidarität

Ziel: ein dauerhaft zweckgebundenes, gemeinschaftlich verwaltetes
Spendenkonto zur Hilfe in armutsbetroffenen Regionen, für Waisen,
Witwen, Alleinerziehende, Familien, Menschen mit Behinderungen,
Senioren, Nahrung, Trinkwasser, Bildung, medizinische Versorgung,
Katastrophenhilfe, soziale Einrichtungen und nachhaltige Selbsthilfe.
Empfänger benötigen kein Wallet, keine INPI und keine Citizen-ID.
Hilfe nach Bedarf, unabhängig von Herkunft, Religion, Nationalität,
politischer Zugehörigkeit oder gesellschaftlicher Stellung.
Keine Pflicht zur Werbung, politischen Unterstützung oder Konversion.

### Finanzierung: 10 % ohne zusätzliche Emission

Die 10 % sind als Ziel vom Projektinhaber vorgegeben. Nicht festgelegt
ist, ob die Quote auf Brutto-Blockrewards, Gebühren, Community-Einnahmen
oder eine andere Basis angewandt wird. Keine heimliche Zusatzsteuer
auf Wallet-Transfers, keine automatische Entnahme aus Nutzervermögen.

**Assistentenempfehlung zur Entscheidung:** 10 Prozentpunkte des
bereits genehmigten Brutto-Blockrewards aus der bisherigen 20-%-
Community-Tranche reservieren. Den vorhandenen 10-%-Burn nicht antasten;
keinen zusätzlichen Reward minten. Der bestehende Reward-Split ist
selbst noch Draft und wird hier nicht überschrieben.

| Verwendung | Bisheriger Draft | Empfohlener IHSF-Kandidat |
|---|---:|---:|
| Validatoren | 45 % | 45 % |
| Community allgemein | 20 % | 10 % |
| Chain-Creator-Pool | 10 % | 10 % |
| Token-Creator-Pool | 15 % | 15 % |
| Burn | 10 % | 10 % |
| Humanity Fund | 0 % | 10 % |
| Summe | 100 % | 100 % |

Alternative: 10 % der Community-Tranche wären nur 2 % des Brutto-
Rewards, nicht 10 %. Die beiden Modelle dürfen nicht verwechselt werden.
Freiwillige zusätzliche Spenden sind möglich; Gebührenanteile, externe
Zuwendungen und spätere finanzielle Nachhaltigkeit separat entscheiden,
jede Quelle genau einmal verbuchen. Bereits verbrannte INPI sind nicht
spendbar. Bestehende Fee-/Creator-/AI-Budgets nicht doppelt belasten.

Ganzzahlige kleinste Denomination, gemeinsamer deterministischer
Rundungsvertrag und exakt 100 % des tatsächlich genehmigten Rewards.
Bei sinkender Emission oder fehlenden Einnahmen sinkt das verfügbare
Budget. Keine Zusage einer bestimmten Kaufkraft, Fiat-Auszahlung oder
ewiger Erträge. Vor Aktivierung: DEC-007–010/026, Supply-Modell,
unabhängige Prüfung und ausdrückliche Freigabe der Einnahmebasis.

```mermaid
flowchart TD
    R["Genehmigter Reward · 100 Prozent"] --> V["Validatoren 45"]
    R --> C["Community 10"]
    R --> CC["Chain Creator 10"]
    R --> TC["Token Creator 15"]
    R --> B["Burn 10"]
    R --> H["Humanity Fund 10"]
    D["Freiwillige Spenden"] --> H
    H --> Q["Reserviertes Budget und Projektprüfung"]
    Q --> W["Gemeinschaftliches anteiliges Voting"]
    W --> E["Genehmigung, Escrow und Auszahlung"]
    E --> A["Öffentliche Abrechnung und unabhängiger Review"]
```

Diagramm: empfohlener, nicht freigegebener Reward-Kandidat.

### Gemeinschaftliche anteilige Spendenverteilung

Jeder berechtigte Citizen soll einen fest begrenzten Stimmanteil
auf mehrere zulässige Hilfsprojekte verteilen können, statt nur ein
Gewinnerprojekt zu wählen. Empfehlung für den ersten Piloten:
menschliche verifizierte Citizens, ein gleiches Stimmenbudget pro
Person, kein zusätzlicher Einfluss durch Tokenbesitz oder Spendenhöhe.
Identitätsprüfung, Quorum, Delegation, Snapshot und Einspruch sind
offen. Keine AI-Stimmen im ersten Pilot; spätere Beteiligung nur
ausdrücklich genehmigt und gemäß 63/37, ohne Renormalisierung bei
menschlicher Enthaltung. Keine AI-Vergütung aus diesem Fonds.

Beispiel für einen genehmigten Verteilungsbetrag von 10.000 INPI:

| Geprüftes Projekt (fiktiv) | Gültiger Stimmenanteil | Zuweisung |
|---|---:|---:|
| Waisen- und Kinderhilfe | 35 % | 3.500 INPI |
| Witwen- und Familienhilfe | 25 % | 2.500 INPI |
| Wasser und Nahrung | 20 % | 2.000 INPI |
| Schulen und Bildung | 10 % | 1.000 INPI |
| Medizinische Versorgung | 10 % | 1.000 INPI |

Nur tatsächlich verfügbares, vorher reserviertes Budget verteilen.
Illustratives Verfahren: pro Ballot 10.000 Gewichtspunkte, mit
expliziter Enthaltung; gültige Projektpunkte nach dem festgelegten
Snapshot aggregieren. Quorum und menschliche Mindestzustimmung zuerst
prüfen. Für einen freigegebenen Verteilungstopf B und positive
Projektgewichte w_i: a_i = floor(B * w_i / W), W = Summe gültiger
Projektgewichte. Enthaltungs- oder ungenutzte Budgetanteile nicht
implizit umverteilen; vor Normalisierung separaten freigegebenen
Verteilungsbetrag bestimmen. Restbeträge nach deterministischem
Largest-Remainder-Verfahren, Gleichstand nach kanonischer Projekt-ID.
Projektobergrenzen, Zweckbindung und fehlende Freigaben können
Auszahlung reduzieren; nicht zugewiesene Beträge bleiben im Fonds,
werden nicht stillschweigend neu verteilt. Bei W=0, fehlendem Quorum
oder ungültiger Policy keine Auszahlung. Integer-Arithmetik,
Überlauf-, Sybil-, Doppelvote-, Replay- und Rundungstests erforderlich.
Stimmen sind keine privaten Zahlungsansprüche.

### Konten, Verwaltung und Schutz

Ziel: dediziertes öffentlich nachvollziehbares Modul-/Treasury-Konto
oder eng begrenzter Multisig-Pilot, kein persönliches Gründerwallet,
keine Einzelverfügung. Noch keine Adresse festgelegt. Erst Zuständigkeit
im vorhandenen bank/distribution/gov-Stack prüfen. Eigenes Modul nur
wenn eine eigene dauerhafte State-Domäne nachgewiesen ist.

Menschliche Freigabe, getrennte Antragsteller/Prüfer/Signer, unabhängige
Kassenprüfung, Interessenkonflikte und Ablehnungs-/Einspruchspfad.
Projektprüfung vor Voting: nachvollziehbarer Träger, konkreter Bedarf,
Budget, legitime Zahlungswege, Kinderschutz und unabhängige Kontrolle.
Rechtliche, steuerliche und grenzüberschreitende Anforderungen vor
Realbetrieb fachlich prüfen; keine behauptete Gemeinnützigkeitsanerkennung.
Keine personenbezogenen Daten von Schutzbedürftigen, Gesichter, Adressen
oder Gesundheitsdaten dauerhaft auf der Chain. Öffentlich sind
Projekt-ID, aggregierte Ergebnisse, zweckgebundene Beträge,
Auszahlungsreferenzen und überprüfbare, datensparsame Belege.
On-chain-Transfer beweist nicht automatisch die tatsächliche Hilfe.

## Sieben zusätzliche Super-Ideen (Assistentenvorschläge)

| ID | Name | Kernmechanismus / Abnahme |
|---|---|---|
| GOV-061 | Humanity & Solidarity Fund | Projektinhaber-Vorgabe: 10-%-Quote, gemeinschaftlicher anteiliger Vote, soziales Zweckkonto. Bemessungsgrundlage und Aktivierung offen. |
| GOV-062 | Silent Needs Shield | Ein vorab genehmigter Teil des Fonds schützt wenig sichtbare Krisen und kleine Projekte vor einem reinen Popularitätswettbewerb. Bedarf durch unabhängige lokale Partner prüfen; keine automatische KI-Entscheidung. Reserve, Auswahl und Einspruch testen. |
| GOV-063 | Proof of Help / Impact Receipt | Datensparsame, unabhängige Belege für tatsächliche Hilfe: etwa Wasserzugang, Schulmaterial oder medizinische Versorgung, nicht bloß Token-Transfers. Nachweis der Ausgabe von Nachweis der Wirkung trennen; keine Kinder-/Patientenidentitäten veröffentlichen. |
| GOV-064 | Seeds of Independence | Freiwillige, nicht rückzahlungspflichtige Hilfe für lokale Selbstständigkeit: Saatgut, Wasseranlagen, Ausbildung, Werkstätten und Infrastruktur. Lokale Menschen gestalten das Projekt; keine Pflicht zu Tokenarbeit, keine Schuldenspirale. Fortschritt und Wartbarkeit prüfen. |
| GOV-065 | Humanity Matching Pool | Freiwillige zusätzliche Spenden werden aus einem separat vorfinanzierten Matching-Budget ergänzt. Obergrenzen pro Projekt und Zeitraum, keine zusätzliche Emission und kein Stimmrecht durch Spenden. Gegen Selbsthandel, Scheindonationen und Überbuchung testen. |
| GOV-066 | Emergency Solidarity Reserve | Eng begrenzte, vorab genehmigte Notfallreserve für akute Katastrophen. Menschliches Mehrfachmandat, maximaler Betrag, Frist, nachträgliche unabhängige Prüfung und öffentliche Abrechnung; keine globale Notstandsmacht. |
| GOV-067 | Seven Eyes Transparency | Sieben voneinander getrennte Prüffunktionen: Bedarf, Träger, Budget, Interessenkonflikte, Abstimmung, Auszahlung, Wirkung. Keine Behauptung, dass sieben Personen automatisch unabhängig sind. Audit, Rotation, Beschwerde und Betrugsprüfung. |
| GOV-068 | Humanity Bridge / Local-to-Local | Freiwillige Partnerschaften zwischen Gemeinden, Zonen und vertrauenswürdigen lokalen Trägern, gemeinsame Projekte statt dauerhafter Abhängigkeit. Auszahlungs- und gegebenenfalls Wechselkursrisiken transparent machen; keine Doppelhilfe durch dieselbe Auszahlung, keine Ausgrenzung Bedürftiger ohne Wallet. |

## Zwei weitere Vorschläge — freiwilliges Engagement und Tier-Voting

Projektinhaber-Wunsch vom 20.12.2026: selbst in den Humanity Vault
spenden, Social Credits sammeln, Engagementstufen erreichen und bei
sozialen Hilfszuweisungen ein höheres Stimmgewicht erhalten.
Die folgenden zwei Mechanismen sind eine Ausgestaltung zur Entscheidung.
Sie ergänzen den gleichgewichteten Basispiloten, ersetzen ihn nicht.
Keine aktive Reputation, Zahlung oder Voting-Berechtigung.

| ID | Name | Kernmechanismus / Abnahme |
|---|---|---|
| GOV-069 | Humanity Vault & Solidarity Credits | Freiwillige, endgültig verbuchte eigene Spenden und gleichwertige geprüfte Hilfsarbeit ergeben begrenzte, nicht handelbare Anerkennungspunkte. Keine Punkte durch Pflichtquote, Matching-Gelder, Eigenüberweisungen oder mehrfach verwendete Belege. |
| GOV-070 | Solidarity Citizen Tiers & Aid Vote | Freiwillige Engagementstufen mit kleinem, gedeckeltem Stimmbonus ausschließlich in einer separat budgetierten freiwilligen Hilfsrunde. Gleiches Basisstimmrecht für alle; keine Auswirkungen auf andere Governance, Bürgerrechte oder Konsens. |

### GOV-069: Humanity Vault & Solidarity Credits (SC)

Der Humanity Vault ist die zweckgebundene Empfangs- und Buchungsschicht
des IHSF, kein zweiter Fonds. Pflichttranche, freiwillige Spenden,
Matching-Reserve und bereits gebundene Mittel getrennt bilanzieren.
Spenden sind keine Einlagen, kein Staking, kein Rückzahlungsanspruch
und keine Renditezusage. Keine Schlüssel oder reale Adresse festgelegt.

Empfohlener Pilot: höchstens ein SC pro verifiziertem Citizen und
abgeschlossenem Monatszeitraum für eine qualifizierende freiwillige
Spende **oder** einen gleichwertig überprüften persönlichen Hilfsbeitrag.
Geldbeträge geben oberhalb einer noch zu prüfenden niedrigen
Mindestschwelle keine zusätzlichen SC. Kostenfreie Wege wie geprüfte
ehrenamtliche Arbeit, Übersetzung, Projektprüfung oder andere
nachweisbare Hilfe sind gleichberechtigt. Kriterien barrierefrei
gestalten. Kein KI-Urteil über die moralische Qualität eines Menschen.

Rollendes Fenster: die letzten zwölf abgeschlossenen Monatszeiträume,
maximal zwölf gültige SC. Kalender-/Zeitgrenze und Snapshot vor
Implementierung normativ festlegen. Jede Zahlung und jeder Nachweis
einmalig, nur nach tatsächlicher endgültiger Verbuchung bzw.
unabhängiger Prüfung; keine Credits für Rückerstattungen, simulierte
Spenden, eigene Projektzahlungen, Pflichtbeiträge, fremde Matching-
Mittel oder doppelte Identitäten. Korrektur bei erwiesenem Fehler
mit unabhängiger Prüfung und Einspruch. Kein negativer Score.
Ältere Punkte fallen aus dem Fenster; erworbene Nachweise können
freiwillig archiviert werden, ohne zusätzliche Macht zu erzeugen.
SC sind kein Token, nicht übertragbar, nicht beleihbar und nicht
käuflich. Freiwillige Anerkennung statt allgemeines Sozialranking:
Keine Nachteile bei Nichtteilnahme, keine Bewertung von Weltanschauung,
Lebensführung, Vermögen, Religion oder politischer Meinung.
Öffentliche Anzeige eines Titels nur auf Wunsch; minimale Belege
und private Identitätszuordnung, keine öffentlichen Hilfsbedürftigen-
Daten. On-chain-Spenden können öffentlich nachvollziehbar sein;
keine Anonymitätsgarantie.

### GOV-070: Solidarity Citizen Tiers

Vorgeschlagene, nicht freigegebene Staffel. Ein Mensch, eine
Basisstimme, unabhängig vom Tier und von der Spendenhöhe.

| Tier | Anerkennungstitel | Aktive SC | Stimmenbudget im freiwilligen Teilfonds |
|---|---|---:|---:|
| 0 | Citizen | 0 | 100 |
| 1 | Helper | 1–2 | 105 |
| 2 | Supporter | 3–5 | 110 |
| 3 | Solidarity Ambassador | 6–8 | 115 |
| 4 | Humanity Steward | 9–12 | 120 |

Die Titel würdigen freiwillige Hilfe, nicht den menschlichen Wert.
Alle bleiben in gleicher Weise Citizens mit denselben Grundrechten.
In der allgemeinen IHSF-Abstimmung gilt weiterhin gleiches
Stimmenbudget. Der Tierbonus ist ausschließlich für den zusätzlichen
freiwilligen Verteilungstopf nach vorheriger Zustimmung zulässig.
Vorschlag: höchstens 20 % eines genehmigten Rundenbudgets und niemals
mehr als die dafür ausdrücklich verfügbaren, ungebundenen freiwilligen
Spendengelder. Pflichttranche, Silent Needs Shield und Notfallreserve
bleiben außerhalb des Tierbonus; keine Umwidmung zweckgebundener
Spenden. Bei fehlender Freigabe gilt kein Bonus. Beispiel: 10.000 INPI
Rundenbudget, davon mindestens 8.000 mit gleichem Gewicht und maximal
2.000 mit Tiergewicht, sofern 2.000 geeignete freiwillige Mittel
vorliegen. Die Stufen verändern nur die Aufteilung auf zugelassene
Hilfsprojekte, niemals persönliche Auszahlungen. Maximalfaktor 1,20
in diesem Teilfonds. Kein Einfluss auf Verfassung, SDK-Gov, allgemeine
Citizen-Governance, Tokenrechte, BFT, persönliche Hilfeberechtigung
oder AI-Befugnisse. Pilot menschlich, keine AI-Stimmen oder AI-Proxies.

Jeder Berechtigte kann seine Punkte innerhalb des Stimmenbudgets auf
mehrere Projekte verteilen. Quorum pro Runde, Snapshot vor Abstimmung,
kein Stimmrechtskauf oder Weiterverkauf, keine Selbstbegünstigung,
Prüfung und Ausstand bei Interessenkonflikten. Berechnung ganzzahlig,
separate Budgets und deterministische Rundung wie in GOV-061.
Vor Freigabe simulieren: sehr große Einzelspende vs. viele kleine
Spenden, armutsbetroffener Citizen ohne Geld, kolludierende Spender,
mehrere Wallets, Delegation, Rückerstattung, Enthaltung, Ablauf und
Replay. Unabhängige Personhood-/Privacy-Prüfung, Budget- und
Auszahlungsschutz, Einspruch. Bei nicht nachweisbarer Einzigartigkeit,
unzulässigem Machtgewicht oder fehlender Budgetdeckung keine
Tier-Freigabe. Kein neues Minting, keine Spendenpflicht.

```mermaid
flowchart TD
    D["Freiwillige eigene Spende"] --> P["Einmalige Prüfung"]
    V["Gleichwertiger ehrenamtlicher Beitrag"] --> P
    P --> C["Solidarity Credits · maximal 1 pro Monat"]
    C --> T["Tier 0–4 · maximal 20 Prozent Bonus"]
    T --> W["Begrenzte freiwillige Hilfsrunde"]
    E["Alle Citizens · gleiches Basisstimmrecht"] --> B["Reguläre Hilfszuweisung"]
    E --> W
    W --> H["Geprüfte Hilfsprojekte"]
    B --> H
```

Konfliktauflösung: GOV-010/014/037 (Basisrechte), GOV-057
(keine permanente soziale Rangordnung), GOV-061/065 (kein
Stimmrechtskauf), DEC-028 (63/37). Die zuvor empfohlene Regel
"kein zusätzlicher Einfluss durch Spendenhöhe" bleibt bestehen:
Anerkennung entsteht durch begrenzte, wiederholte Beteiligung,
nicht durch Höhe der Zahlung. Der separate Tierpilot ist eine
neue offene Ausnahme zur bisherigen Gleichgewichtsempfehlung,
nicht automatisch freigegeben. Keine Erweiterung auf allgemeine
soziale Überwachung, Sanktionen oder Macht außerhalb des IHSF.

## Entwicklungspfad

```mermaid
flowchart LR
    A["10-Prozent-Basis und Supply-Modell entscheiden"] --> B["Offline Budget- und Vote-Simulator"]
    B --> C["Identity / Quorum / Privacy / Sybil"]
    C --> D["Testnet: reserviertes Budget, keine realen Gelder"]
    D --> E["Unabhängiger Audit und Rechtsprüfung"]
    E --> F["Genehmigter Pilot mit realen Partnern"]
    F --> G["Impact-Belege, Review und Korrektur"]
    G -. "Neue Runde" .-> B
```

Erste Tests: keine doppelte Einnahmenbuchung, kein zusätzliches Minting,
Budget niemals negativ, keine Wiederholung einer Auszahlung, korrektes
Runden, Schutz vor Quorum-Ausfall, gefälschten Projekten und
Interessenkonflikten, Wiederherstellung ohne Doppelauszahlung.
Fonds-Zweck und 10-%-Ziel als Verfassungsentwurf festhalten; konkrete
Regelversion und Änderungsverfahren gesondert beschließen. Der
Humanity Fund ist ein eigener Arbeitsstrang, kein Blocker für
die nächsten read-only Chain-Kernarbeiten. Keine Aktivierung vor
abgenommener Ökonomie, Rechts-/Sicherheitsprüfung und Freigabe.

Quellen im Projekt: [Economics Draft](ECONOMICS_DRAFT.md),
[Human Sovereignty](HUMAN_SOVEREIGNTY_63_37.md),
[Open Decisions](OPEN_DECISIONS.md), [Module Architecture](MODULE_ARCHITECTURE.md),
[Governance Roadmap](PLURAL_GOVERNANCE_MILLENNIUM_ROADMAP.md).

Lokaler Ausgangsnachweis bei 0dcb5aa: 38/38 Skripttests, Audit 229/229,
60 Governance-IDs, Node 9767 synchronisiert, Git 0/0. Diese Erweiterung
wird als GOV-061–068 separat geprüft, ohne die 397 Chain-IDs zu ändern.

Lokale Abnahme des vorherigen Stands `4d5f853`: 39/39 Skripttests,
230/230 Markdown, 397 Chain-IDs, 68 GOV-IDs, Node 9843 synchronisiert,
Git 0/0. GOV-069/070 sind neue Entwürfe; keine Aktivierung.

## Isolierter Simulationskandidat (20.12.2026)

Projektinhaber stimmt der Entwicklungsrichtung GOV-069/070 zu. Bei
`c1f96b4` bestanden 39/39 Skripttests, Audit 230/230, 70 GOV-IDs,
Node 9893, Git 0/0. `chain/scripts/solidarity_study.py` simuliert
nur fiktive Monatsindizes, bereits qualifizierte Monatsbeiträge,
Stimmenbudgets und die 80/20-Obergrenze. Kein echtes Identitätsregister,
keine Belegprüfung, kein reales Quorum, keine Bankbuchung oder Zahlung.
Quorum und Freigabe sind hypothetische Eingaben; nicht produktionsreif.
Enthaltungen bleiben im Topf; deterministische Ganzzahlrundung.
Keine echte Bewertung von Personen. Die genauen Rechts-/Identity-/
Einnahme-/Budgetregeln bleiben vor Aktivierung zu entscheiden.

```bash
python3 -B chain/scripts/solidarity_study.py
python3 -B -m unittest discover -s chain/scripts -p test_solidarity_study.py -v
```

Lokale Abnahme der synthetischen GOV-069/070-Simulation bei `8cc5389`:
7/7 neue Tests, 46/46 insgesamt, fiktive Verteilung 4909/5091 INPI.
Keine echte Zahlung oder Stimmrechtsaktivierung. [Ökonomiemodell 399](INPI_ECONOMY_ENGINE_V1.md)
vergleicht separat die vorgeschlagene 10-%-Reward-Tranche.

## Nachtrag 21.12.2026 — Humanity Settlement Burn

Projektinhaber wünscht Burn in Höhe abgewickelter Humanity-Spenden.
Studienregel: endgültige genehmigte Auszahlung X aus Humanity-Fonds
und Burn X aus separat vorfinanzierter Burn-Reserve atomar, sonst
Ablehnung. Direkte freiwillige Burn-Spende bleibt ein eigener Vorgang
und ist keine Auszahlung an Bedürftige. Keine Doppelbuchung, kein
Remint, keine Garantie von Kaufkraft oder Inflationsausgleich.
Finanzierungsquelle der Burn-Reserve und reale Settlement-Belege offen.
Token-Creator-Anteil im neuen Kandidaten 13%, Rarity 2%, Humanity 10%.

Die bestätigte 100-Mio.-Genesis-Liquiditätsreserve ist ausdrücklich
keine Finanzierungsquelle des Burn-Matching. Das Demo benutzt zusätzliche
rein synthetische Testmittel; reale Burn-Finanzierung bleibt offen.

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
