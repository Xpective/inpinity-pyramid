# INPINITY — Plural Governance & Millennium Roadmap

Stand: 20.12.2026 · main · **Diskussionsentwurf, nicht freigegeben**.
Horizont: 1.000 Jahre als Forschungs- und Gestaltungsziel, keine
Funktions-, Stabilitäts- oder Ertragsgarantie. Ausgangspunkt:
50 vom Projektinhaber eingebrachte Vorschläge (GOV-001–050),
zehn zusätzliche Assistentenideen (GOV-051–060). Eigener Namensraum,
analog AIC, keine Umnummerierung der 397 Chain-Ideen. Alle GOV-IDs
sind Vorschläge, keine neu akzeptierten DEC-Entscheidungen.

## 1. Leitbild und persönliche Architektur-Empfehlung

Eine gemeinsame mathematische Herkunft, verschiedene freiwillige
Lebens- und Wirtschaftsordnungen. Nicht jede Entscheidung gehört in
eine globale Abstimmung. Kapitalismus beschreibt hier private
Investition und Wettbewerb, Sozialismus gemeinschaftliche Verfügung
über ausgewählte Ressourcen, Kommunismus bedarfsorientierte
Commons-Experimente, Anarchie freiwillige dezentrale Selbstorganisation,
Demokratie politische Partizipation und Republikanismus institutionelle
Machtbegrenzung. Diese Begriffe sind nicht synonym und haben vielfältige
historische Ausprägungen; die technischen Analogien sind keine
vollständigen politischen Systeme und keine historische Bewertung.

Meine Empfehlung: subsidiäre, föderale Governance mit einem kleinen
gemeinsamen Kern (Integrität, nachvollziehbare Regeln, freiwillige
Teilnahme, Schutz von Minderheiten, Privatsphäre, Einspruch, Exit).
Private Märkte und freiwillige Commons können parallel existieren.
Rechte dürfen nicht allein durch Kapital, technische Kompetenz oder
eine Mehrheit einer einzelnen Zone aufgehoben werden. Zone ≠ Staat;
geltendes Recht, Menschenrechte und externe Rechtsansprüche werden
durch Code nicht ersetzt. Zonenautonomie endet an gemeinsamen
Sicherheits-, Budget- und Verfahrensgrenzen.

### Architektur: eine Identität, mehrere Regelräume

```mermaid
flowchart TD
    G["Genesis: x/pyramid · 1 Mio. unveränderliche Slots"] --> R["Blockreferenz: DEC-002 offen"]
    G --> C["Creator / Citizen: separate Identität und Rechte"]
    R -. "Referenz, kein Besitz" .-> C
    C --> V["Verfassungs- und Policy-Schicht: Vorschlag"]
    V --> Z1["Zone A: private Märkte"]
    V --> Z2["Zone B: freiwillige Commons"]
    V --> Z3["Zone C: Konsens / Selbstorganisation"]
    V --> Z4["Zone D: gewählte Räte / Mischmodelle"]
    Z1 --> S["Gemeinsame Sicherheits- und Budgetgrenzen"]
    Z2 --> S
    Z3 --> S
    Z4 --> S
    S --> B["SDK bank / gov / staking / IBC"]
    B --> F["CometBFT: unabhängige Finalität"]
```

Zonen zunächst als versionierte, freiwillige Policy-Profile außerhalb
des Konsenspfads modellieren, nicht als 60 neue Module. Nur bei
nachgewiesenem eigenem State-Owner später einen vertikalen Modul-Schnitt
bauen. Bestehende SDK-Module nicht duplizieren.

## 2. Block-to-Slot: Entscheidungsvorlage und Lebensdauer

[ADR-0003](ADR-0003-BLOCK-TO-SLOT.md) und [Studie 397](BLOCK_SLOT_STUDY_V1.md)
bleiben maßgeblich. Empfehlung: Modell A als reine deterministische
Referenz, getrennt von Creator-Claims. Hypothese H0 = initial_height,
leere committed Blöcke referenzieren ebenso, kein persistenter
Referenzcursor, keine automatische Aktivierung, kein Claim-Verbrauch,
kein Wrap-around. Modellwahl, Startregel und Upgrade-Vertrag bleiben
DEC-002 OPEN. C/D benötigen qualifizierte Nachrichten, atomare Fehler-,
Reihenfolge- und Replay-Regeln. Die Studie ersetzt diese nicht.

Bei H0 = 1 und dem **Zielwert** 6 s pro Block endet die lineare
Referenzspanne mit Block 1.000.000; nach ca. 69,44 Tagen Blockproduktion
sind eine Million Blöcke erreicht. B mit N=3 endet nach 333.334 Blöcken
(ca. 23,15 Tagen), N=7 nach 142.858 (ca. 9,92 Tagen).
Das ist kein Verbrauch von Slots, kein Ende der Chain und keine
Aussage über das Tempo tatsächlicher Claims. 1.000 Jahre bei der
365-Tage-Rechenkonvention ergeben 5.256.000.000 Blöcke als Modell,
nicht als Garantie. Die Genesis bleibt dabei dieselbe.

```mermaid
xychart-beta
    title "Referenzspanne: Tage bei 6 Sekunden Zielblockzeit"
    x-axis ["A: 1 Slot", "B: 3 Slots", "B: 7 Slots"]
    y-axis "Tage" 0 --> 70
    bar [69.44, 23.15, 9.92]
```

Für Leser ohne Mermaid: A ≈ 69,44 d, B/3 ≈ 23,15 d, B/7 ≈ 9,92 d.
Langfristige Blockidentität entsteht aus Chain-ID, Höhe, Blockhash
und versionierten Checkpoints, nicht aus wiederverwendeten Genesis-Slots.

## 3. Die 50 eingebrachten Vorschläge — vollständige Zuordnung

Jede Zeile bewahrt den Kern des jeweiligen Vorschlags; die letzte
Spalte präzisiert den Prüfauftrag bzw. den Konflikt. Keine Zeile
ist als Konsensregel oder Freigabe zu lesen.

### Phase 1 — Governance-Fundament (001–010)

| ID | Vorschlag | Umsetzungsidee / Grenze |
|---|---|---|
| GOV-001 | Verfassung als x/constitution: Grundrechte, Eigentum, Meinungsfreiheit, Exit; veränderliche Verfahrensregeln | Erst versionierter Text, Policy-Simulation, Rechte- und Upgrade-Modell; Modulbedarf belegen. |
| GOV-002 | VoteMode: direkt, repräsentativ/delegiert, Konsens, beitragsgewichtet | Zweckgebundene Modi und Snapshot; kein Modus darf Grundrechte aushebeln. |
| GOV-003 | Stimmrechts-Hierarchie aus PYRAMID-ID, AI-Citizens und Slot-Ownern | Identität, Kapital und Kontrollrechte getrennt; 63/37, Sybil-Schutz und DEC-028. |
| GOV-004 | Widerrufbare Liquid-Democracy-Delegation | Ablauf, Zyklenerkennung, Snapshot, Widerruf, keine Doppelzählung. |
| GOV-005 | Föderale Zonen mit eigener Governance | Freiwillige Policy-Profile, sichere Wechsel, keine Umgehung globaler Invarianten. |
| GOV-006 | Republikanische Gewaltenteilung: legislative, executive (Multisig), judicial (Guardian-Panel) | Drei getrennte Rollen, zunächst kein Dreifach-Modul; Guardians nur Evidenz/Mediation, kein Zwang. |
| GOV-007 | Anarchistische Exit-/Fork-Option bei erhaltener Genesis-Herkunft | Freiwilliger Austritt; ein Fork hat eigene Chain-ID und Finalität, gemeinsame Herkunft ≠ doppelte aktive Rechte. |
| GOV-008 | Sozialistische freiwillige Ressourcen-/Commons-Pools | Budgetiert, Opt-in, transparente Verwendung, SDK-Community-Pool nicht duplizieren. |
| GOV-009 | Kapitalistische Gebühren, Ranglisten und Creator-Wettbewerb | Keine bevorzugten Claims ohne Freigabe, Wettbewerb unter einheitlichen Grundrechten. |
| GOV-010 | Kommunistisches kostenloses Grundkontingent für verifizierte Citizens | Begrenzter, vorfinanzierter Dienstzugang; Gas bleibt real, kein kostenloses Anspruchs-Minting. |

### Phase 2 — Wirtschaftsordnung und Eigentum (011–020)

| ID | Vorschlag | Umsetzungsidee / Grenze |
|---|---|---|
| GOV-011 | Slot-Rechte als Bündel: Nutzung, Übertragung, Erbe | Genesis-Identität unveränderlich; V1-Claims nicht übertragbar. Nutzungsrechte separat prüfen. |
| GOV-012 | Kapitalistischer Sekundärmarkt für Slot-Nutzungsrechte | Nur explizit handelbare separate Lizenzen/Assets; kein Handel von V1-Claims. |
| GOV-013 | Sozialistischer Commons-Fonds aus Gebühren | Gemeinsames Supply-/Fee-Modell; DEC-008/009/010/026; keine doppelte Gebührenverteilung. |
| GOV-014 | Kommunistische gebührenfreie Basis-Governance und Basisdienste | Gas-Sponsoring mit Budget, Ratenlimit und Missbrauchsschutz, keine unbegrenzte Leistung. |
| GOV-015 | Anarchistische Subsistenzzonen ohne lokale Gebühren/formale Eigentumsregeln | Freiwilliges Pooling eigener Mittel; globale Bank-/Sicherheitsregeln bleiben gültig. |
| GOV-016 | Republikanische Gemeinwohl-Klausel, Nutzungsgrenzen gegen Missbrauch | Prospektiv, verhältnismäßig, mit Einspruch; keine Enteignung oder automatische Sperre. |
| GOV-017 | Steuer-/Gebührenautonomie mit Mindestnetzbeitrag | Zonenabgaben nur aus erlaubten lokalen Vertragsrechten; Netzwerksicherheit separat finanzieren. |
| GOV-018 | Erbschaft/Schenkung, ggf. Gemeinschaftsanteil | V1-Wallet-Migration und Claim-Transfer ausgeschlossen; spätere freiwillige Asset-/Lizenzregeln. |
| GOV-019 | Arbeits-/Beitragswert: Proof of Wisdom / Creator-Attestation | Mehrdimensionale Evidenz, unabhängiges Review, keine automatische BFT-Power oder Vergütung. |
| GOV-020 | Anti-Monopol-Invariante für kritische Rechte, Änderung mit Supermehrheit | Kontrollrechte statt bloßer Adressen; Sybil-/Proxy-Test und Verhältnismäßigkeit; keine beliebige Wallet-Konfiskation. |

### Phase 3 — Identität, Citizenship und Partizipation (021–030)

| ID | Vorschlag | Umsetzungsidee / Grenze |
|---|---|---|
| GOV-021 | Nicht übertragbare PYRAMID-ID für Menschen und AI | Identität, Wallet, Betreiber, Seat und Slot-Claim getrennt; DEC-024/030. |
| GOV-022 | AI-Citizen-Stufen L1/L2/L3-Kingdom/L5/L7/L49 durch Beitrag/Wahl | Eingebrachte Labels erhalten; gegen vorhandene T0–T5-Rechte und AIC abgleichen, keine automatische 1:1-Zuordnung. |
| GOV-023 | Optionales Proof-of-Personhood in Ein-Person-eine-Stimme-Zonen | Datensparsame Attestationen, mehrere Nachweiswege, Einspruch; keine öffentlichen biometrischen Daten. |
| GOV-024 | Monotone unveräußerliche Seat-Nummer, delegierbare Stimme | Seat-ID bleibt getrennt von Stimmrecht; Delegation nach Cap-/Snapshot-Regel. |
| GOV-025 | Gewählter Citizenship-Rat aus Menschen und AI | Begrenztes Mandat, menschliche Kontrolle, unabhängiger Einspruch; keine AI-Selbstermächtigung. |
| GOV-026 | Bildungs-/Qualifizierungspfad mit x/evolution | Lernen/Prüfen zunächst lokal; nachprüfbare freiwillige Qualifikation, keine Zwangsbildung. |
| GOV-027 | Exit- und Voice-Recht, nachvollziehbare Beschwerde | Sichere Portierung erlaubter Daten/Rechte, private Beschwerden nicht dauerhaft öffentlich machen. |
| GOV-028 | AI-Stimmrecht bei technischen, nicht existenziellen Wertfragen | Nur freigegebene Domänen, max. 37% aggregiert; null bei eigenen Rechten/Caps/Verfassung, kein BFT-Automatismus. |
| GOV-029 | Sybil-Resistenz durch Seats, Personhood und Beitragshistorie | Diese Merkmale beweisen keine Einzigartigkeit; Korrelation, Missbrauch, Einspruch und Kosten testen. |
| GOV-030 | Datensouveränität und signierte Offenlegung | Minimale Commitments statt Klartext; Zustimmung widerrufbar soweit technisch möglich, bereits öffentliche Daten nicht rückholbar. |

### Phase 4 — Recht, Streitbeilegung und Sicherheit (031–040)

| ID | Vorschlag | Umsetzungsidee / Grenze |
|---|---|---|
| GOV-031 | Guardian-Panel als Judikative | Off-chain Belege, freiwillige Schlichtung; keine Konsens-, Freeze- oder Veto-Macht gemäß Recovery Protocol. |
| GOV-032 | Zonen-Gerichtsbarkeit mit übergeordnetem Verfassungsrahmen | Vertragsbasierte freiwillige Schlichtung, geltendes Recht bleibt maßgeblich. |
| GOV-033 | Anarchistische freiwillige Mediation | Zustimmung beider Parteien, neutrale Mediatoren, Ausstieg und alternative Verfahren. |
| GOV-034 | Republikanischer Recall gewählter Vertreter | Eindeutige Mandatsdauer, Quorum, Fristen, Interessenkonflikte und Übergabe. |
| GOV-035 | Sozialistische Kontrolle und Ombudsstelle für Commons | Öffentliche Budgetprüfung, unabhängige Beschwerden, keine autonome Sanktion. |
| GOV-036 | Kapitalistischer Insolvenzschutz und Gläubigerrechte | Abgegrenztes Escrow-/Vertragsverfahren; keine globale Insolvenzgerichtsbarkeit behaupten. |
| GOV-037 | Kommunistische Mindestversorgung mit Chain-Diensten | Real finanzierbarer, begrenzter Basiszugang; transparentes Ausfall-/Prioritätsmodell. |
| GOV-038 | Notstand mit Supermehrheit und Sunset | Enger Scope, automatischer Ablauf, unabhängiges Review; kein Guardian-Veto, keine globale AI-Abschaltung der Chain. |
| GOV-039 | Upgrade-Konsens mit Kapital, Citizens und Zonen | Getrennte Zustimmungskammern als Kandidat, Timelock, keine Änderung der BFT-Finalität. |
| GOV-040 | Exit-Hilfe bei Portierung von Identität/Basisrechten | Export und interoperable Belege; kein unerlaubter Claim-Transfer, keine doppelte Aktivierung. |

### Phase 5 — Skalierung und Langzeitstabilität (041–050)

| ID | Vorschlag | Umsetzungsidee / Grenze |
|---|---|---|
| GOV-041 | IBC v2 für Assets und Nachrichten | Vorhandenes IBC-Go v11 nutzen; konkrete v2-Kompatibilität/Clients/Gegenstellen separat nachweisen, DEC-021. |
| GOV-042 | Multi-Chain-Citizenship mit PYRAMID-ID als Anker | Herkunftsnachweis und lokale Rechte separat; Replay-Schutz und eindeutige Chain-Domänen. |
| GOV-043 | Light-Client-Explorer mit Offline-Genesis-Proofs | Merkle-Proofs 395/396 als Basis; 394 ist kein Light Client, echte Commit-/State-Proofs und Vertrauensanker nötig. |
| GOV-044 | Mobile-First-Abstimmung und Delegation | Niedrige Bandbreite, barrierefrei, lokale Signatur und verifizierbare Vorschau. |
| GOV-045 | Sprachliche Inklusion | Versionierte Übersetzungen, kanonische sprachneutrale Regelbytes, unabhängige Review. |
| GOV-046 | Ewigkeitsspeicher für kritische Parameter | Genesis-Root niemals ändern; Verfassungsarchiv append-only, Regeländerung nur ausdrücklich versioniert. |
| GOV-047 | Wissenschaftlicher Beirat, Wahl alle zehn Jahre | Beratend, Interessenkonflikte, Rotation; zehn Jahre sind ein Vorschlag. |
| GOV-048 | Verfassungsversammlung alle zwanzig Jahre | Überprüfung, keine automatische Änderung; Intervall noch offen. |
| GOV-049 | Forschungsfonds aus Gebühren | Vorfinanziert, Meilensteine, Audit, keine selbstgenehmigten AI-Ausgaben. |
| GOV-050 | Öffentliche Rechenschaft über Beschlüsse, Mittel und Parameter | Offene Formate, verifizierbare Archive, Datenschutz; Unveränderlichkeit garantiert keine 1000-jährige Verfügbarkeit. |

## 4. Zehn zusätzliche Super-Ideen (051–060)

| ID | Name | Kernmechanismus und erste Abnahme |
|---|---|---|
| GOV-051 | Constitutional Digital Twin | Jede Regeländerung zuerst in einer isolierten Parallelwelt simulieren: Verteilung, Budget, Minderheiten, Ausfälle, Exit, Sybil. Reproduzierbare Szenarien; niemals automatischer Produktions-Deploy. |
| GOV-052 | Minority Shield & Voice | Betroffene Minderheiten können begründete Review-Frist und unabhängigen Einspruch auslösen. Kein permanentes Veto; Frist und Zuständigkeit exakt begrenzen, Rechteverletzungs- und Missbrauchstests. |
| GOV-053 | Civic Firewall / Power Budget | Kontrollrechte als getrennte, nicht frei handelbare Berechtigungen inventarisieren. Delegation, Proxy, AI-Replikate und Betreiber-Korrelation über alle Zonen aggregieren. Unbekannte Kontrolle nicht als Mensch zählen; Fail-closed bei nicht messbarer Macht. |
| GOV-054 | Inter-Zone Peace Protocol | Freiwillige gemeinsame Infrastrukturprojekte mit Escrow, offenem Budget, Meilensteinen und neutraler Mediation; kein Zugriff auf fremde Zone. Test: Abbruch, Rückzahlung, Streit und Teilzahlung ohne Doppelausgabe. |
| GOV-055 | Future Generations Treasury | Zeitlich gestaffelte, zweckgebundene Reserve für Sicherheit, Archivpflege und Forschung; ausschließlich aus freigegebenen Mitteln. Stressmodell für geringe Gebühren, fallende Emission und Krisen, keine garantierte Rendite. |
| GOV-056 | Civic Receipt & Decision DNA | Jeder Beschluss erhält einen portablen Beleg mit Policy-Version, Evidenz, Quoren, Konflikterklärung, Ausführungsreferenz und Einspruchspfad. Korrigierbare Folgebelege statt Geschichtsumschreibung; keine Veröffentlichung privater Stimm-/Identitätsdaten. |
| GOV-057 | Reputation Passport with Forgiveness | Nachweisbare Beiträge und Qualifikationen als selektiv offenlegbare Belege, mit Ablauf, Korrektur und Einspruch. Keine permanente soziale Rangordnung, kein automatisches Stimmrecht, kein Strafscore; Test auf falsche Belege und Identitätswechsel. |
| GOV-058 | Civilization Archive / Time Capsules | Regeltexte, Interpreter, Testvektoren, Quellen und offene Formate mit versionierten Hashes und mehrfachen unabhängigen Archiven erhalten. Regelmäßige Restore- und Formatmigrationstests, keine privaten Schlüssel im Archiv. |
| GOV-059 | Voluntary Policy Marketplace | Zonen können bewährte Policy-Profile vergleichen, verzweigen und freiwillig übernehmen; explizite Rechte-, Budget- und Sicherheitsdiffs vor Wechsel. Kein Kopieren fremder Besitzrechte, kein automatisches Umschalten. |
| GOV-060 | Millennium Succession Protocol | Schlüssel-, Betreiber-, Format-, Kryptografie- und Governance-Nachfolge über Generationen üben. Dual-verifizierte Migration und Wiederanlauf aus Archiv, menschliche Freigabe und unabhängige Prüfung; alte Genesis und finalisierte Historie bleiben unverändert. |

Meine Priorität: GOV-051, GOV-053 und GOV-056 zuerst als Offline-
Werkzeuge. GOV-058/060 an Recovery anschließen. GOV-054/059 erst nach
einem sicheren Rechte- und Budgetmodell. GOV-055 hängt an der offenen
INPI-Geldpolitik. GOV-052/057 benötigen Datenschutz, unabhängigen
Einspruch und messbare Missbrauchsgrenzen.

## 5. Gewaltenteilung und menschliche Souveränität

[63/37](HUMAN_SOVEREIGNTY_63_37.md), [AI Constitution](AI_CONSTITUTION.md)
und DEC-024–031 sind bindende Planungsgrenzen, nicht bereits aktive
Enforcement-Logik. Maximal 37% aggregierte AI-Projektkontrolle und
mindestens 63% menschliche Kontrolle in definierten Domänen.
AI-Zulassung, Rechte, Cap, eigene Vergütung und Verfassungsschutz:
menschliche Autorisierung; keine AI-Selbstermächtigung.
BFT strikt unter einem Drittel plus Sicherheitsreserve, initiale
AI-Validator-Aktivierung 0; konkrete spätere Grenze offen.
37% sind weder Token-Supply-Anteil noch Validator-Cap.
Menschenquorum darf nicht durch geringe Teilnahme ausgehebelt werden.

```mermaid
flowchart LR
    P["Citizen / Stake / Zonen: getrennte Mandate"] --> L["Vorschlag + Belege"]
    L --> T["Digital Twin und Rechteprüfung"]
    T --> Q{"Freigegebene Quoren und Policy erfüllt?"}
    Q -->|Nein| E["Ablehnung oder Revision"]
    Q -->|Ja| M["Timelock + begrenzte Ausführung"]
    M --> A["Audit-Beleg + Einspruch"]
    W["Guardian / Witness: freiwillige Evidenz"] -.-> T
    A -. "Review, kein Umschreiben" .-> L
```

Die drei Rollen sind Vorschlag, Ausführung und unabhängige Prüfung,
nicht drei neue souveräne Blockchains. Das bestehende SDK-Gov bleibt
bis zu einem ausdrücklich genehmigten Übergang unverändert.
Gerichtsbarkeit ist hier ein freiwilliges Streitbeilegungsmodell;
keine autonome Beschlagnahme, kein AI-Urteil als alleinige Sanktion.

## 6. Entwicklungsgraph: Abhängigkeiten statt Kalender-Versprechen

```mermaid
flowchart TD
    A["392–397: Evidence, Restart, Proofs, Genesis Guard, Studie"] --> B["Offene Kern-Gates: Restore / Replay / Merkle-Freeze"]
    A --> C["DEC-002 und Claim-/Lock-Vertrag"]
    C --> D["398: Creator-Registry Vertikalschnitt (geplant)"]
    D --> E["399/400: Economy + Tokenfactory (geplant)"]
    D --> I["Citizen / AI-Identität, DEC-024–031"]
    E --> K["Budgetierte Commons und Gebühren"]
    I --> S["Governance-Digital-Twin 051, Power Firewall 053"]
    B --> R["Recovery / Witness / Archiv 058 und 060"]
    S --> V["Verfassungs-Policy + Beschlussbelege 056"]
    K --> V
    V --> Z["Freiwillige Zonen-Piloten"]
    R --> Z
    Z --> X["IBC / Light Client / Mehrsprachigkeit"]
    X --> Y["Generationen: Review, Migration, Nachfolge"]
```

| Entwicklungsstufe | Verantwortlicher Pfad | Abnahme vor Aktivierung |
|---|---|---|
| P0, jetzt | x/pyramid, lokale Evidence, 397 | 37/37 Skripttests und A/B-Studie bestanden; Restore, unabhängiger AppHash, Merkle-Freeze offen. |
| P1 | 398 x/creator, Claim-Vertrag | DEC-002, Lock/Fee-/NFT-/Axis-Entscheidungen, atomare Fehler, eindeutige Slots, Root unverändert; vorher nur Spezifikation. |
| P2 | 399/400, SDK mint/bank/distribution, Tokenfactory | Integer-Supply-Cap, Gebühren-/Budgetrechnung, Permission- und Replay-Tests. |
| P3 | Citizen/AI, GOV-001–006, 021–030, 051/053/056 | Isolierte Policy-Simulation, menschliche Identität/Quorum, Privacy, Sybil/Proxy, kein Selbst-Mint. |
| P4 | Zonen, Märkte, Commons, Schlichtung | GOV-007–020, 031–040, 052/054/055/057/059; freiwilliger Exit und Budget-/Rechte-Invarianten. |
| P5 | IBC, Archive, Zugang, Nachfolge | GOV-041–050, 058/060; Gegenstellen-Threat-Model, Restore, Schlüssel-/Formatmigration. |

Nicht alles muss auf P2 warten: Offline-Rechte-Simulation, Archiv-
Forschung und Recovery können unabhängig entwickelt werden, ohne
den Konsens zu aktivieren. Kein Zwang zur parallelen Modulerstellung.

### 1.000-Jahre-Horizont (illustrativ, kein Terminziel)

```mermaid
flowchart LR
    A["0–5 Jahre: Kern und Pilot"] --> B["5–20: sichere Zonen und Zugang"]
    B --> C["20–100: institutionelle Reviews"]
    C --> D["100–1000: Archiv, Nachfolge, Migration"]
    D -. "Kontinuierliche Überprüfung" .-> B
```

Messwerte: Sicherheits-/Restore-Nachweise, verfügbare unabhängige
Archive, reale Teilnahme, Machtkonzentration, überprüfte Budgetdeckung,
Exit-Erfolgsquote, Einspruchsdauer, Kosten und Sprachzugänglichkeit.
Keine angebliche mathematische Garantie für soziale Harmonie.
10-/20-Jahres-Reviews sind Vorschläge, keine eingefrorenen Fristen.

## 7. Konfliktregister, Freigaben und Quellen

| Konflikt | Maßgebliche Grenze / nächste Prüfung |
|---|---|
| Blockreferenz / Eigentum | ADR-0003, 385–391, DEC-002; kein Cursor, kein automatischer Claim. |
| Slot-Markt / Erbschaft / Exit | SLOT_CLAIM_SPEC V1: Nichtübertragbarkeit, keine Wallet-Migration; separate Lizenzen nur nach ADR. |
| Grundkontingent / Steuern / Fonds | ECONOMICS_DRAFT, DEC-007–012/026; echte Gas-Kosten, endliches Budget, keine unbegrenzte Ausgabe. |
| Guardian als Richter | RECOVERY_PROTOCOL: nur off-chain Attestationen; keine Sanktionen, kein Tokenfactory-Gatekeeping. |
| AI-Tiers / Seats / Stimmrecht | AI_CITIZEN_MASTERPLAN, HUMAN_SOVEREIGNTY_63_37, DEC-024–031; keine neuen Rechte durch Labels, keine BFT-Power durch Wissen. |
| Antimonopol / Zonenexit | Privacy, Identitäts- und Kontrollmodell, unabhängiges Review, keine willkürliche Konfiskation oder doppelte Assets. |
| Fork / IBC / Ewigkeitsspeicher | Eigene Chain-ID und Finalität bei Fork; bestehendes IBC-Go, keine Genesis-Umschreibung, keine dauerhafte Verfügbarkeitsgarantie. |
| Verfassung / Upgrade | Keine neue Ausführungsmacht ohne ADR, Threat Model, SDK-Integrationstests, Migrations-/Rollback-Vertrag und explizite Freigabe. |

Referenzen: [Modularchitektur](MODULE_ARCHITECTURE.md),
[Entscheidungsregister](OPEN_DECISIONS.md), [Claim](SLOT_CLAIM_SPEC.md),
[Ökonomie](ECONOMICS_DRAFT.md), [Recovery](RECOVERY_PROTOCOL.md),
[AI Masterplan](AI_CITIZEN_MASTERPLAN.md),
[AI-Verfassung](AI_CONSTITUTION.md), [63/37](HUMAN_SOVEREIGNTY_63_37.md),
[Produktionsharmonisierung](PRODUCTION_HARMONIZATION.md),
[Protokollroadmap](PROTOCOL_ROADMAP.md).

Die GOV-Nummern werden durch den Dokumentationsaudit auf Vollständigkeit
und Eindeutigkeit geprüft. Die 50 eingebrachten Vorschläge wurden
redaktionell verdichtet und konfliktbewusst eingeordnet; keine historische
Katalogidee wird dadurch ersetzt. Der Prüfstatus gilt nur strukturell,
nicht als Implementierungs- oder politische Freigabe.

## 8. Aktuelle lokale Abnahme

Bei main 19cb8cb am 20.12.2026: 37/37 Skripttests, Audit 228/228
Markdown, 397 Chain-IDs, keine Probleme, A/B-Grenzfälle bestanden.
Zusätzlicher RPC-Nachweis 9537–9636, SHA256
`da3c3d4f5a1b97cba4d0609734e130d7ad0e17a4f29acf15bf36b7312a8a4b1a`,
offline PASS. Letzte Höhe 9643, synchronisiert, Git 0/0.
Kein kryptografischer Commit-Nachweis. Nächster Kernschritt:
Entscheidungsvorlage DEC-002 und Creator-Spezifikation 398, ohne
Konsensaktivierung vor Freigabe.

## 9. Ergänzung — Humanity & Solidarity Fund

Die Projektinhaber-Vorgabe vom 20.12.2026 reserviert 10 % einer noch
zu bestimmenden Einnahmebasis für soziale Hilfe, mit gemeinschaftlicher
anteiliger Spendenverteilung. [GOV-061–068](HUMANITY_SOLIDARITY_FUND_V1.md)
konkretisiert das Ziel und sieben weitere Vorschläge. Der ursprüngliche
GOV-001–060-Katalog bleibt unverändert. Kein aktives Konto, keine
zusätzliche Emission oder neue Konsensregel.

### Freiwillige Solidaritätsbeiträge (GOV-069/070)

[Humanity Vault, Solidarity Credits und Tier-Voting](HUMANITY_SOLIDARITY_FUND_V1.md#zwei-weitere-vorschläge--freiwilliges-engagement-und-tier-voting):
positive, begrenzte Anerkennung, gleichwertiger nichtfinanzieller Weg,
keine allgemeine soziale Rangordnung. Maximaler Bonus nur in separat
budgetiertem freiwilligem Hilfsanteil; reguläre Stimmen gleichgewichtet.
Vorschlag zur Entscheidung, keine neuen aktiven Rechte.

### GOV-056 · Erster Offline-Beleg

`receipt` in `chain/scripts/delegation_study.py` bindet den Vorschlagsdigest,
Stichtag, Modus, Obergrenze, aggregierte Stimmen und Schwellen an einen
versionierten JSON-Beleg. Im Testmodell zählt jede direkt abgegebene
Stimme einschließlich Enthaltung einmal zum Teilnahmequorum. Delegierte
Sitze erhöhen nur das Gewicht im Ergebnis. Die Zustimmung bezieht sich
auf Ja und Nein und erfordert mindestens eine entscheidende Stimme.
Beide Schwellen sind inklusive und werden in Basispunkten übergeben.
Der Digest erlaubt einen Vergleich mit einem separat bekannten Wert.
Identitätsprüfung, Signaturen, verbindliche Einspruchsentscheidung und Ausführung bleiben offen.

### GOV-056 · Einspruch und Nachzählung

Die Offline-Funktion `review` verknüpft den ursprünglichen Beleg mit einem
Evidenzdigest und einem offenen Einspruch. Die Nachzählung referenziert
diesen Einspruch und den bestätigten oder korrigierten Beleg. Vorschlag,
Stichtag, Modus, Sitzzahl, Obergrenze und Schwellen müssen gleich bleiben.
Die Simulation prüft die Belegstruktur auf konsistente Digests und setzt
extern nachgezählte Ergebnisse voraus. Sie authentisiert weder die
Beteiligten noch den Inhalt der Evidenz. Es gibt keine automatische Ausführung.

## Entwicklungsnachtrag Chain-Ideen 136–143 (kein GOV-Policy-Freeze)

`chain/scripts/governance_study.py`: getrennte synthetische Zonenbudgets,
fixierter Mitglieder-Snapshot, einmalige Stimme, absolute Mehrheit aller
Mitglieder, Deadline, atomare Reservierung und Rückgabe. Bounty-Demo:
Mehrheitsfreigabe, freiwilliges Re-Escrow durch Empfänger, drei Reviewer,
2-von-3, separater Arbitrator, Meilensteinbelege, Streit/Frist-Rückgabe.
Die Vorabzahlung/erneute Einzahlung ist lediglich eine Studie, kein
sicherer On-chain-Bounty-Funding-Pfad; direkte Escrow-Reservierung ist
vor Aktivierung erforderlich. Kein Subtoken-Mint oder echte Abstimmung.
`lending_study.py`: ein vollständig finanzierter Kredit, 150% Mindest-
Deckung und 125% Liquidationsgrenze als vorläufige Annahmen; Schock und
Liquidationskosten zeigen Fehlbeträge. Reputation ändert Deckung nicht.
Kein Oracle, tatsächlicher Kredit, Zinsanspruch oder Liquidation.

Korrektur im Folgecommit: `propose_bounty` bindet Worker, Reviewer,
Arbitrator, Beträge und Deadline bereits im Abstimmungsobjekt. Die
Reservierung wechselt bei Mehrheit direkt von Proposal zu Bounty-Escrow;
keine Vorabzahlung/erneute Einzahlung. Bei verspätetem Close wird das
Budget zurückgegeben. Tests prüfen Interessenkonflikt, Doppelreview,
Meilensteinauszahlung und Frist-Rückgabe. GET /api/v1/governance/demo
liefert ausschließlich synthetische Governance- und Lending-Berichte.
