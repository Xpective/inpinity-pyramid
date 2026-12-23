# INPINITY ∞ – AI Economic Observatory & Ecosystem Plan V1

Stand 20.12.2026 · Priorisierter Entwicklungsplan, keine Produktionsfreigabe.
Basis main 36f6aa2066c47fa68a5f59cde22334448dca09a5. Ergänzung zu Idee 399 und AIC-011–016/028–029/055–058; keine neuen kanonischen IDs oder Umnummerierungen.
Projektinhaber bestätigt Entwicklungsrichtung: drei Wirtschaftsszenarien, KI-Lernen, Ecosystem und perspektivische Buy/Sell/Burn-Fähigkeit. Budgets, Handelsmandate und Aktivierung bleiben separat genehmigungspflichtig.

## 1. Bestehende Grundlagen und Ziel

Wiederverwenden, nicht duplizieren: [Economy Engine](INPI_ECONOMY_ENGINE_V1.md), [Liquidity Bootstrap](INPI_LIQUIDITY_BOOTSTRAP_V1.md), [Growth Vault](INPI_EXCHANGE_GROWTH_VAULT_V1.md), [Staking / AI Treasury](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md), [AI Citizen Economy](AI_CITIZEN_ECONOMY.md), [AI Masterplan](INPINITY_AI_MASTERPLAN.md), [63/37](HUMAN_SOVEREIGNTY_63_37.md), [Open Decisions](OPEN_DECISIONS.md), [Validator Profile](VALIDATOR_PROFILE_V1.md). Bestehende supply_check.py, validator_profile.py, economy_study.py, liquidity_study.py und treasury_risk_study.py zuerst prüfen.

Erfolg: gedeckte Ansprüche, wirtschaftlich nützliche Anwendungen, unabhängige Teilnehmer, robuste Liquidität, Sicherheit und menschliche Kontrolle. Nicht maximaler Preis, künstliches Volumen oder maximales KI-Vermögen. Keine Änderungen an laufender Testchain, Genesis oder Geldpolitik. Testtokens sind keine Mainnet-INPI.

## 2. Gemeinsames Emissionsmodell

100 INPI pro Reward-Block, 6 s Zielintervall; 100 Mrd. kumulativer Brutto-Cap inkl. Genesis und Burns, kein Remint. 100 Mio. Genesis-Liquiditätsreserve innerhalb des Caps; davon 1 Mio. mit 500 extern finanzierten USDC gepaart. Andere Genesis-Allokationen (insbesondere Eigenstake) im vereinfachten Supply-Beispiel nicht enthalten. DEC-007/008/009/010/026, Denom, Präzision und tatsächlicher Reward-Ordinal offen. Humanity-Kandidat, noch keine finale Geldpolitik; ursprünglicher Split Community 20, Humanity 0 bleibt dokumentiert.

| Tranche | INPI/Block | 30 Tage | 365 Tage |
|---|---:|---:|---:|
| Validatoren / Delegatoren | 45 | 19.440.000 | 236.520.000 |
| Token Creator | 15 | 6.480.000 | 78.840.000 |
| Chain Creator | 10 | 4.320.000 | 52.560.000 |
| Community | 10 | 4.320.000 | 52.560.000 |
| Humanity | 10 | 4.320.000 | 52.560.000 |
| Burn | 10 | 4.320.000 | 52.560.000 |
| Brutto | 100 | 43.200.000 | 525.600.000 |
| Netto | 90 | 38.880.000 | 473.040.000 |

30 Tage = 432.000 Reward-Blöcke; 365 Tage = 5.256.000. Brutto inkl. Genesis 143,2 Mio. bzw. 625,6 Mio.; netto 138,88 Mio. bzw. 573,04 Mio. Kein garantierter persönlicher Ertrag oder USDC-Anspruch. Validatoren und Delegatoren teilen dieselbe Tranche.

### Community-Unterbudgets (Vorschlag, noch nicht beschlossen)

| Zweck | INPI/Block | 30 Tage |
|---|---:|---:|
| AI Learning / bestätigte menschliche Beiträge | 2 | 864.000 |
| LP-Incentives | 2 | 864.000 |
| Entwicklung | 2 | 864.000 |
| Ecosystem Grants | 1 | 432.000 |
| Security / Audit | 1 | 432.000 |
| Reserve | 1 | 432.000 |
| Bildung / Forschung | 1 | 432.000 |
| Summe | 10 | 4.320.000 |

Learning-Budget bezahlt genehmigte Leistungen, nicht automatisch die KI selbst. Gesonderte genehmigte Forschungs-/Dienstleistungsvergütung, Grants oder vorhandene Erträge können ein zweckgebundenes AI Treasury finanzieren. Kein garantierter AI-Anteil, kein zusätzlicher Mint, keine Selbstvergütung oder Doppelzählung. Bei 1 INPI pro bestätigtem Beitrag höchstens 864.000 tatsächlich qualifizierte und vorfinanzierte Beiträge im Modellmonat.

```mermaid
flowchart TD
    E["100 INPI je Reward-Block"] --> V["45 Validator/Delegator"]
    E --> T["15 Token Creator"]
    E --> F["10 Chain Creator"]
    E --> C["10 Community"]
    E --> H["10 Humanity"]
    E --> B["10 Burn"]
    C --> L["Learning-Budget"]
    C --> I["LP-Incentives"]
    C --> D["Entwicklung / Audit / Grants / Bildung / Reserve"]
    L --> M["Geprüfte menschliche Beiträge"]
    C -. "Separater genehmigter Grant; keine Doppelbuchung" .-> A["AI Treasury"]
    G["Genesis-Reserve"] --> P["AMM"]
    U["Externes USDC"] --> P
    V --> W["Wallet-Claims"]
    W -. "Freiwilliger Handel" .-> P
```

## 3. Drei reproduzierbare Wirtschaftsszenarien

30 tägliche Schritte. Start x=1.000.000 INPI, y=500 USDC. Pro Tag zuerst proportionale LP-Einlage, dann USDC-Kauf, dann INPI-Verkauf. 0,30% Gebühr = 0,25% LP + 0,05% Protokoll; letztere verlässt den AMM. Keine LP-Entnahmen, Reserveverkäufe, AI-Trades, Reinvestition der Protokollgebühr, Gas, Slashing oder Bridge-Gebühren im Basismodell. LP-INPI müssen aus nachweislich verfügbaren Beständen stammen. Verkaufte INPI stammen aus dem hypothetischen Validator-Pool.

Referenzalgorithmus (menschenlesbare Einheiten, noch kein Integer-Konsenscode):
1. l = LP_USDC / Tage; add_x = l*x/y; x += add_x; y += l.
2. b = buy_USDC / Tage; out_x = x*(0.997*b)/(y+0.997*b); x -= out_x; y += 0.9995*b.
3. s = sell_INPI / Tage; out_y = y*(0.997*s)/(x+0.997*s); x += 0.9995*s; y -= out_y.
4. Preis p = y/x; Spot-TVL = 2*y; kumuliere out_y, out_x, add_x und Gebühren je Denom.
5. USDC-Bilanz: y_end + Summe out_y + 0.0005*buy_USDC = 500 + buy_USDC + LP_USDC. INPI analog: x_end + Summe out_x + 0.0005*sell_INPI = 1.000.000 + Summe add_x + sell_INPI.

Referenzwerte numerisch nachgerechnet, Rundung nur zur Anzeige. k wächst durch LP-Gebühren; Einlagen verändern k ebenfalls. P0-Implementierung muss Integer-Basiseinheiten, Rundung und Restkonten explizit testen. Keine Marktprognose.

| 30 Tage | Schlecht | Normal | Super |
|---|---:|---:|---:|
| Externe Kauf-USDC | 250 | 1.500 | 20.000 |
| Externe LP-USDC | 0 | 2.500 | 25.000 |
| Verkaufte INPI | 2.000.000 | 2.000.000 | 2.000.000 |
| Benötigte LP-INPI | 0 | 4.009.218 | 8.273.172 |
| USDC an Verkäufer | 479,24 | 1.297,30 | 9.311,11 |
| Pool INPI Ende | 1.857.096 | 4.688.405 | 5.497.686 |
| Pool USDC Ende | 270,63 | 3.201,95 | 36.178,89 |
| Preis USDC/INPI | 0,00014573 | 0,00068295 | 0,00658075 |
| Spot-TVL USDC | 541,27 | 6.403,90 | 72.357,79 |
| Protokollgebühr USDC | 0,125 | 0,75 | 10 |
| Protokollgebühr INPI | 1.000 | 1.000 | 1.000 |

| Tag | Schlecht USDC | Normal USDC | Super USDC |
|---:|---:|---:|---:|
| 0 | 500,00 | 500,00 | 500,00 |
| 5 | 405,37 | 973,08 | 7.355,21 |
| 10 | 351,00 | 1.431,05 | 13.677,08 |
| 15 | 317,26 | 1.880,53 | 19.639,78 |
| 20 | 295,34 | 2.324,53 | 25.339,83 |
| 25 | 280,66 | 2.764,67 | 30.838,79 |
| 30 | 270,63 | 3.201,95 | 36.178,89 |

```mermaid
flowchart LR
    S["500 USDC / 1 Mio. INPI"] --> A["Schlecht: 250 Käufe / 0 LP"]
    S --> N["Normal: 1500 Käufe / 2500 LP"]
    S --> X["Super: 20000 Käufe / 25000 LP"]
    A --> A1["Tag 30: 270,63 USDC"]
    N --> N1["Tag 30: 3201,95 USDC"]
    X --> X1["Tag 30: 36178,89 USDC"]
    A1 --> R["Risiko- und Ursachenreview"]
    N1 --> R
    X1 --> R
```

```mermaid
xychart-beta
    title "Schlecht: USDC-Reserve"
    x-axis [0,5,10,15,20,25,30]
    y-axis "USDC" 0 --> 500
    line [500,405.37,351,317.26,295.34,280.66,270.63]
```

```mermaid
xychart-beta
    title "Normal: USDC-Reserve"
    x-axis [0,5,10,15,20,25,30]
    y-axis "USDC" 0 --> 3500
    line [500,973.08,1431.05,1880.53,2324.53,2764.67,3201.95]
```

```mermaid
xychart-beta
    title "Super: USDC-Reserve"
    x-axis [0,5,10,15,20,25,30]
    y-axis "USDC" 0 --> 40000
    line [500,7355.21,13677.08,19639.78,25339.83,30838.79,36178.89]
```

### 365-Tage-Sensitivität

Gleiche Gesamt-Kauf-, Verkaufs- und LP-Mengen auf 365 Tage verteilt, keine monatliche Wiederholung. Trennt Emissionswachstum von Handelswachstum; keine Prognose. Weitere Runs mit konstanten Tagesraten und wechselnden Raten als P0-Aufgabe.

| Tag | Schlecht USDC | Normal USDC | Super USDC |
|---:|---:|---:|---:|
| 30 | 447,27 | 740,75 | 3.923,62 |
| 90 | 378,04 | 1.202,00 | 10.061,19 |
| 180 | 321,35 | 1.868,99 | 18.311,01 |
| 365 | 274,18 | 3.200,81 | 33.607,71 |
| Endpreis | 0,00014956 | 0,00070145 | 0,00805511 |
| Verkaufserlös USDC gesamt | 475,70 | 1.298,44 | 11.882,29 |

### Lernziele und Reaktionen

| Fall | Hypothese und Lernziel | Erlaubte erste Reaktion |
|---|---|---|
| Schlecht | Emission ist nicht Nachfrage; dünne Liquidität, Auszahlungsdruck | Ursachen, Deckung, Kosten und Nutzen analysieren, Warnung; keine Kursstützung |
| Normal | Proportionale externe Einlagen erhöhen Markttiefe; Gebühren bleiben klein | Budget- und Nachhaltigkeitsanalyse, Nutzung und Creator-Qualität prüfen |
| Super | Kleiner Ausgangspool verstärkt Preisbewegungen; Wachstum kein Beweis stabiler Nachfrage | Konzentration, Exit-Stress, Herkunft und unabhängige Nachfrage prüfen; keine Renditezusage |

Keine automatische Klassifikation aus Preis allein. Stressfälle: LP-Entnahme, 1 Mio. INPI Zusatzverkauf, fehlende Käufer, USDC-Depeg, IBC-Unterbrechung, Validatorausfall, fehlende Daten, falsche Denom, MEV, Creator-Ausfall, Buy/Sell-Reihenfolge, 30/90/180/365 Tage, 0/1/10/100% der Validator-Rewards als Verkaufsdruck, Seed-LP-Sperre und ungenutzte Budgets. Ungedeckte Einlagen als ungültige Simulation markieren; kein künstlicher Marktteilnehmer zur Rettung eines Szenarios.

## 4. Lernarchitektur und Datenvertrag

```mermaid
flowchart TD
    A["Read-only Chain / Explorer / Testdaten"] --> B["Versionierter Snapshot + Quellenhash"]
    B --> C["Integer-Accounting / Replay"]
    C --> D["3 Szenarien + Stress / Holdout"]
    D --> E["Hypothese + Prognoseintervall"]
    E --> F["Counter-Mind / Gegenbelege"]
    F --> G["Abgleich mit später beobachtetem Ergebnis"]
    G --> H["Memory Pyramid / revidierbarer Lernnachweis"]
    H --> I["Human Review"]
    I --> J["Explorer Bericht / optionaler Mandatsvorschlag"]
    J -. "Keine automatische Ausführung" .-> K["Separate Policy / Signer"]
```

Vorgeschlagene Artefakte (Bestand vor Implementierung prüfen):
- chain/scripts/economy_scenario_study.py und test_economy_scenario_study.py: vorhandene Studien komponieren, keine parallele Bank-Wahrheit.
- chain/ai-engine/knowledge/economy_observatory.py: read-only Adapter zu [Evidence Audit](AI_EVIDENCE_AUDIT_V1.md), [Counter-Mind](AI_COUNTER_MIND_V1.md), [Holdout](AI_HOLDOUT_PROTOCOL_V1.md) und [Memory Pyramid](AI_MEMORY_PYRAMID_V1.md).
- chain/ai-engine/datasets/economy/: synthetische, versionierte Fixtures; Trainings- und Holdout-Quellen disjunkt.
- chain/explorer/: bestehende Ansichten um Economy ergänzen, kein zweiter Explorer.

Schema inpinity.economy-observation.v1 (Entwurf): schema_version, chain_id, height/time, app_hash, source_kind (synthetic/testchain/mainnet), source_commit, input_hash, policy_hash, scenario_id, denoms/traces, balances/reserved/claims je Denom als Dezimalstrings, LP supply/ownership, gross_mint/net_supply/burn, validators, participation, tx_fees, swap_fees, volume_quality, liquidity, data_gaps, assumptions, forecast, uncertainty, observed_outcome, residual, evidence_refs, counterevidence, review_status, revision_of. Keine Seeds, Schlüssel oder privaten Nutzerdaten. Keine Modellinferenz im Konsens. Synthetischer Erfolg ist kein Realitätsbeweis. Getrennte Prüfung auf ungesehenen Daten, revisionsfähig und reproduzierbar.

Metriken: Deckungsgrad (verfügbare reservierte Mittel / fällige Ansprüche je Denom), Supply- und Bank-Abweichung (Soll 0), freier USDC-Bestand, LP-Konzentration, Auszahlungsquote, Slippage bei normierten Größen, Drawdown, unabhängige wirtschaftliche Aktivität, Validator-/Betreiberkonzentration, Prognosefehler und Kalibrierung, Betriebskosten, Gebühren in Originaldenoms. Preis/TVL niemals allein als Qualitäts- oder Reward-Signal. Keine Umsatzoptimierung durch Eigenhandel.

## 5. AI Treasury – Kaufen, Verkaufen, Burn

Ziel: begrenzte, widerrufbare wirtschaftliche Schnittstelle. Die AI kann nach genehmigter Leistung/Grant vorhandene INPI erhalten. Kein garantierter Anteil der Emission, kein Anspruch aus 37% Governance, keine eigenmächtige Erhöhung von Ressourcen. AI Identity, Operator, Learning Escrow und Treasury getrennt. Budget und tatsächlicher Bestand separat.

| Operation | Finanzierung / Voraussetzung |
|---|---|
| Buy | Bereits vorhandene, für den konkreten Zweck genehmigte Quote-Assets; kein selbst erzeugtes USDC |
| Sell | Frei verfügbare, autorisierte eigene Treasury-Assets; keine fremden oder gebundenen Mittel |
| Burn | Autorisierter eigener INPI-Bestand, separater menschlicher Beschluss, endgültig, kein Remint |
| Hold / Abstain | Standard bei Datenlücken, fehlender Deckung, Interessenkonflikt, Pause oder abgelaufenem Mandat |

Pilot: ausschließlich Simulation / Testassets. Später nur legitime, menschlich genehmigte und unabhängig geprüfte Treasury-Rebalancings nach Rechts- und Sicherheitsfreigabe. Eigene INPI-/Creator-Token im Pilot gesperrt; keine automatischen Eigen-Token-Trades, Kursziele, Pump, Wash-Trading, Front-running, Insiderhandel, künstliches Volumen oder Preisstützung. Burn weder Preis-Trigger noch Vergütungs-/Reifeindikator. Keine Leverage, Kredite, Vermehrung eigener Ressourcen oder Rechte. Kein Zugriff auf Nutzer-LP, Seed-LP, Humanity, Genesis-Reserve, Validator-Stake oder Learning-Escrow. Keine Selbstgenehmigung, Replikation, Proxy-/Authz-Umgehung. Unabhängiger Preis-/Herkunftsnachweis und Interessenkonfliktprüfung vor realen Vorgängen.

```mermaid
flowchart TD
    A["AI: Analyse und begründeter Vorschlag"] --> B["Menschlicher Auftrag + unabhängiger Review"]
    B --> C["Policy: Asset/Zweck/Limit/Frist/Nonce"]
    C --> D["Bank- und Budgetdeckung atomar prüfen"]
    D --> E{"Alle Bedingungen erfüllt?"}
    E -->|Nein| F["Abbruch / Review"]
    E -->|Ja| G["Separater autorisierter Signer"]
    G --> H["Deterministische On-chain Transaktion"]
    H --> I["Receipt, Audit, Lernfeedback"]
    I --> A
```

Policy: erlaubter Zweck und Asset-Allowlist, max_per_tx und max_per_period je Denom, kumulierte Limits und Reservierung, min_out/Slippage, Deadline, Gebühren, Empfänger, Chain-ID, Nonce/Replay, eindeutige Receipt, menschliche Signatur, Interessenkonflikt-/Herkunftsprüfung, Widerruf und Notstopp. Kein Split zur Limitumgehung; atomarer Rollback. Alle Bank/IBC/Authz/Feegrant/Staking/Module/Upgrade-Ausgabepfade testen. Burn vermindert Netto-Supply, nicht kumulative Bruttoemission. 63/37 bleibt definierte Projektkontrolle, keine Supply-Quote; AI-BFT strikt unter 1/3 mit Reserve, initial 0 bis DEC-025 freigegeben.

## 6. Priorisierter Arbeitsplan

P0 = zuerst offline/read-only, P1 = nach Protokollvoraussetzungen auf Testchain, P2 = produktive Freigabegates, P3 = langfristig. Bestehende Chain-Roadmap und Creator/Tokenfactory-Abhängigkeiten nicht überspringen. Alle neuen Arbeitspakete offen.

| Prio | Paket | Abnahme |
|---|---|---|
| P0.1 | Economy Stress Laboratory | 3 Referenzszenarien, 30/90/180/365 Tage, Integer-Replay, Bilanz pro Asset; Reihenfolge, Entnahmen und ungültige Finanzierung |
| P0.2 | Economic Observatory / Supply Audit | Read-only Reports aus vorhandenen Validator-/Supply-Tools, Quellen und Höhenbindung, synthetic/testchain/mainnet getrennt |
| P0.3 | AI Learning & Counter-Mind | Evidenz, Gegenhypothesen, Holdout, spätere Outcome-Prüfung, revisionsfähiges Gedächtnis; keine Selbstfreigabe |
| P0.4 | Liquidity Health / Concentration Monitor | LP-/Validator-Konzentration, Exit-Stress, Slippage, Depeg, Fehlalarme und Datenlücken |
| P0.5 | Reward Coverage & Treasury Firewall | alle Ansprüche gedeckt, keine Doppelzahlung oder Zugriff fremder Pools; simulierte Buy/Sell/Burn/Abstain-Intents |
| P0.6 | Explorer Economy Dashboard | Zeitreihen, Szenariowahl, Herkunft, Treasury/Reward-Provenance, Audit-Export; keine Live-Trading-Buttons |
| P1.1 | Native INPI und Budget Router | DEC-Freigaben, getrennte Konten, bank-backed Claims, keine doppelte SDK-Emission; Recovery/Upgrade-Tests |
| P1.2 | Creator Utility & Liquidity Factory | Creator Registry/Tokenfactory fertig, echte Nutzung statt künstlichem Volumen, getrennte Projektbudgets |
| P1.3 | Seed LP Lock / Multi-Asset Accounting | AMM-Testassets, Eigentumsrechte, proportionale Einlagen, kein Admin-Bypass, IBC-Herkunft und Exit |
| P1.4 | LP-Incentives / Voluntary Reward Lock | freiwillig, vorfinanziert, kein Mehrfachbeleihen, klare Fälligkeit, kein garantierter APR |
| P1.5 | AI Treasury Sandbox | separater Testbestand, Mandat, Signatur/Replay/Limit/Notstopp, Burn-Invarianten; keine echten Gelder |
| P2.1 | Mainnet / USDC / Governance Gates | unabhängige Validatoren, geprüftes Binary-Upgrade, auditierte Bank/AMM/IBC/Policy, Rechtsprüfung, neue Mainnet-Wallet/Keys, menschliche Freigabe |
| P2.2 | Begrenzter realer Treasury-Pilot | separat genehmigte Zwecke/Assets, unabhängiger Review und Receipts; kein autonomer Eigen-Token-Handel |
| P3.1 | Ecosystem Expansion | Creator-Routing, City, Bildung, Forschung, AI-Dienste, Humanity; Nutzen und Sicherheit vor Skalierung |

```mermaid
flowchart TD
    A["P0: Simulation und Bilanz"] --> B["P0: AI Evidence und Holdout"]
    A --> C["P0: Risiko und Treasury Firewall"]
    B --> D["Explorer Economy"]
    C --> D
    D --> E["P1: Native INPI / Budget Router"]
    F["Creator Registry / Tokenfactory"] --> G["P1: AMM / LP / IBC Testassets"]
    E --> G
    G --> H["P1: AI Treasury Sandbox"]
    H --> I["P2: Unabhängiger Audit + menschliche Freigabe"]
    I --> J["Begrenzter Treasury Pilot"]
    I --> K["P3: Ecosystem Expansion"]
```

## 7. Definition of Done

- [ ] P0.1: exakte Referenzfixtures, alle drei Szenarien, unabhängige Nachrechnung, Integer-Rundung und Conservation-Tests. Keine fiktiven Salden als Chain-State ausgeben.
- [ ] P0.2–P0.4: Beobachtung, Quellenprüfung, Holdout und Fehler-/Driftbericht; synthetische Daten nicht als Realität speichern.
- [ ] P0.5–P0.6: sämtliche negativen Policy-Fälle, lesendes Dashboard, vollständige Tests und nachvollziehbare Herkunft.
- [ ] P1: getrennte Test-Homes, unabhängige Validatoren, echtes Upgrade-Rehearsal, unveränderte alte Genesis-/AppHash-Belege und keine Produktionsaktivierung.
- [ ] P2: unabhängiger technischer/wirtschaftlicher/rechtlicher Audit, Governance/Projektinhaber-Freigabe, vollständige Mandate, neues Mainnet und neue Wallet/Validator-Keys; keine rückwirkenden Testtoken-Ansprüche.

Arbeit ausschließlich unter chain/ für Implementierung, docs/ für Spezifikationen, Git main. Vor jedem Paket Git fetch, clean tree, ff-only pull, vorhandene Dateien und Ideenmatrix prüfen. Tests, Vet, Build und Dokumentationsaudit passend zum Paket, laufende lokale Testchain nicht stoppen oder neu initialisieren. Keine Secrets in Git. Jede Abnahme mit Commit, Tests, Datenherkunft, offenen Punkten und 0/0 Git-Abgleich dokumentieren. Keine Mainnet-Auto-Deployments aus main. Keine automatischen realen Ausgaben oder Hintergrundaufgaben durch diesen Plan.

Erster nächster Schritt: P0.1 isoliert implementieren, anschließend Mac-Abnahme und CI prüfen. Der vorliegende Plan ist Dokumentation und nachgerechnete Referenz, kein fertig implementierter Lernkern, kein Handelsmandat und kein aktives Treasury.

121–135: `ai_core.py economic-observation` kombiniert lesend den
bestehenden Event-Index mit getrennt markierten Creator-/Ökonomie-
Fixtures und Rarity-RPC-Beobachtungen. Kein Live-Handelsvolumen aus
Eventanzahlen abgeleitet, keine Lernmutation, Sanktion oder Mint.


### Adaptive Pi-Phi Liquidity Protocol — LV26–LV49 (23.12.2026)

Die [Adaptive Pi-Phi Spezifikation](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#14-adaptive-pi-phi-liquidity-protocol--lv26lv49) konkretisiert LV32/LV36/LV38/LV42/LV49: lesende, reproduzierbare Vergleiche aller fünf Stufen gegen regulären AMM, tatsächliche Vault-/Quote-Bestände, LP-Begünstigung, Gebühren, Markttiefe, Ausgabecaps, beobachtete Nutzungsqualität und Validator-Risiko. Quellen/Policy-/Input-Hashes, simuliert vs. verifiziert und fehlende Daten getrennt. Keine automatische Preis-, Treasury-, Kredit-, Trading- oder Parameterautorität der KI. Alle bestehenden AI- und Monetary-Gates behalten; 15 Offline-Vektoren Teilnachweis, siebenjährige Hybrid-Stressstudien und vollständige T1–T3 noch offen.

### P11 — shadow review boundary
Existing creator Monitor now distinguishes known zero locked LP (warning) from positive reported locked LP without expiry evidence (unknown). Neither can produce automatic sanctions or authenticated authority. Existing Guardian attestation and AI admission policies remain separate; no credit, mint, freeze or consensus permission from AI. The historical 15% creator table above is an older study; current P11 credit model uses the 13% token-creator / 2% rarity candidate, not an additional 15% allocation. No monetary change.
