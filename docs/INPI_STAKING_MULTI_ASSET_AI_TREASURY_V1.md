# INPI Staking, Multi-Asset Liquidity & AI Treasury — V1 research

20.12.2026 · Ergänzung zu Idee 399 und AIC-011–016/028–029/055–058.
Projektinhaber bestätigt die Entwicklungsrichtung: native Exchange,
Validator- und LP-Staking, Creator/INPI-Pools, weitere Quote-Assets,
kontrollierte Inflation und künftig begrenztes AI-Handelsmandat.
Die frühere Growth-Vault-Kombination und Gebührenidee werden als
Entwicklungsbasis angenommen, nicht als produktive Aktivierung.
DEC-008/009/021/025/026/028/031 bleiben in ihren offenen Teilen offen.
Keine reale Zahlung, keine Handelsfreigabe, kein AI-Signer.

## 1. Getrennte Staking-Domänen

| Domäne | State-Owner / Richtung | Finanzierung |
|---|---|---|
| Validator-/Delegator-Staking | vorhandenes SDK x/staking, x/distribution, x/slashing | genehmigte Rewards/Gebühren; Unbonding und Slashing |
| LP-Staking | künftiges AMM-/Incentive-Escrow; LP-Ownership beim AMM/bank | tatsächliche LP-Gebühren plus vorfinanzierte Incentives |
| Creator-Staking | Projekt-spezifische erlaubte Escrows, keine doppelte Bank-Wahrheit | vorhandene Creator-Bestände oder genehmigte Einnahmen |

LP-Lock, LP-Staking und Validator-Bond sind getrennt. Kein LP-Staking
als BFT-Stimmrecht, kein Mehrfachbeleihen oder gleichzeitiges Einlösen
gesperrter LP-Anteile. Permanent Seed LP nicht privat withdrawbar und
keine private Incentive-Entnahme daraus. Zusatzreward-Budget wird vor
einer Runde reserviert; bei Erschöpfung stoppt die Auszahlung, kein
Mint. LP-Gebühren verbleiben gemäß Pool-Policy im Pool und werden nicht
zugleich als frei verfügbares Incentive-Budget gezählt. Je Denom eigene
Buchhaltung, keine Umrechnung im Konsens ohne genehmigten Preisvertrag.
Kein garantierter APR. Protokoll- und Creator-Reward-Supply getrennt;
auch Creator-Token benötigen expliziten Cap/Mint-/Admin-Vertrag.

## 2. Kettenvariation: Liquiditätsnetz und Treasury-Korb

V1: INPI/USDC und danach einzelne Creator/INPI-Paare. Creator kann
später eigene Creator/USDC-, /BTC- oder /ETH-Pools bereitstellen, falls
echte Liquidität und überprüfte Asset-Herkunft vorliegen. INPI/USDC
bleibt ein mögliches Routing-Hub, kein garantierter Konvertierungswert.
Jeder Pool hat eigene Reserven. Multihop atomar, min-out, Deadline,
Route-Limit, Gebühr und Replay testen. Kein Anspruch auf andere
Creator-Pools oder Genesis-Reserve.

V2 Forschung: mehr als zwei Assets in einem gewichteten AMM, z.B.
Creator/INPI/USDC, oder getrennte Pools plus Treasury-Korb.
Gewichtete AMMs haben eine andere Invariante als x*y=k; vor Auswahl
Integer-/Rundungsbeweis, Stress- und Arbitrage-Tests. BTC/ETH können
gleichzeitig fallen; USDC kann depegging/Issuer-Risiko haben. Ein
Reservekorb diversifiziert Risiken, garantiert aber keinen Mindestpreis
und ist keine Token-Besicherung oder Einlösungszusage. Drittassets
nicht doppelt als Poolreserve und Treasury-Vermögen zählen.
Keine frühe Fragmentierung kleiner Pools, kein automatisches
Nachschießen aus fremden Projektbeständen.

Illustrativer Stressfall für einen *separaten* Treasury-Korb mit
2.500 hypothetischen Quote-Werteinheiten: 1.750 USDC, 500 BTC-
Gegenwert, 250 ETH-Gegenwert. Schocks -5%, -50%, -60%:
1.662,50 + 250 + 100 = 2.012,50, Verlust 487,50 (19,5%).
Die Offline-Demo rechnet mit ganzen illustrativen Einheiten und
rundet auf 2.012 ab. Keine tatsächlichen Kursdaten oder Portfolio-
Empfehlung. AMM-Impermanent-Loss ist nicht Bestandteil dieses Tests.

```mermaid
flowchart TD
    T["x/tokenfactory"] --> C["Creator / INPI"]
    C --> R["Router"]
    P["INPI / USDC"] --> R
    Q["Spätere Quote-Pools BTC / ETH"] --> R
    R --> F["Gebühren nach genehmigter Policy"]
    F --> L["LP-Anteil"]
    F --> G["Growth / Betrieb / Humanity getrennt"]
    L --> S["Optionales LP-Incentive-Escrow"]
    A["AI Treasury · eigenes Budget"] -. "keine Verfügungsrechte über Poolprincipal" .-> R
```

## 3. AI Treasury: Analyse off-chain, deterministische Autorisierung on-chain

Der Projektinhaber wünscht künftig Buy/Sell- und Burn-Fähigkeit.
Dies erweitert den bisherigen Forschungsauftrag, hebt aber nicht
die Grenzen von DEC-026 oder HUMAN_SOVEREIGNTY_63_37 auf.
KI darf keine eigenen Rechte, Budgets, Rewards oder Mint-Befugnisse
vergrößern. Modellinferenz bleibt außerhalb des Konsenspfads.
Spätere on-chain-Ausführung ausschließlich als standardisierte,
signierte, autorisierte Transaktion über deterministische Checks.
Die KI kann Risiko, Liquidität, tatsächlich verfügbares Kapital,
Ausgabenbedarf und Reservekonzentration analysieren; kein Anspruch
auf autonomes spekulatives Handeln oder Kurskontrolle.

Erster Pilot: fiktive Daten, keine echte Trade-Ausführung. Danach
menschlich freigegebene, begrenzte legitime Treasury-Rebalancings
und unabhängige Prüfung, keine automatischen Trades im eigenen
INPI-/Creator-Token, solange Interessenkonflikte, unabhängige
Preisbildung, Marktmissbrauchs-/Rechtsprüfung und Budget nicht
nachgewiesen sind. Kein Preisziel, Floor, Pump, Wash-Trading,
künstliches Volumen, Insiderhandel oder Ausnutzen von Nutzerorders.
MiCA Art. 91 untersagt Marktmanipulation, darunter unter den
gesetzlichen Voraussetzungen irreführende Signale und künstliche
Preisniveaus. Jede spätere Marktpflege benötigt legitimen,
offengelegten Zweck und fachliche Prüfung, keine Preisgarantie.

Burn ausschließlich aus autorisiertem eigenem, verfügbarem INPI-
Bestand nach separater menschlicher Freigabe und Supply-Prüfung.
Endgültig, kein Remint; kein Preis-Trigger oder Privileg.
Inflation wird über deterministischen Brutto-Cap und genehmigte
Emission kontrolliert, nicht durch AI-Preisprognosen oder
handelsvolumenabhängige selbsttätige Mint-Erhöhung.
Kein Zugriff auf Humanity, Nutzer-LP, Seed-LP, fremde Creator,
Genesis-Reserve oder Validator-Stake. Keine Vermischung von
Treasury- und Kundenvermögen, keine Hebel oder Kredite im Pilot.

Mandat-Vorschlag: Asset-Allowlist, erlaubter Zweck, pro-Asset-
Betragslimit je Transaktion und Periode, Gültigkeitsfenster,
menschliche Genehmigung, unabhängiges Review, Interessenkonflikt-
prüfung, atomare Bank- und Budgetprüfung, Nonce/Replay-Schutz,
prüfbare Receipt-ID, Notstopp und widerrufbare Berechtigung.
Jede Ausführung muss Slippage, Deadline, Gebühren und reale
verfügbare Bestände einschließen. Keine Transaktion bei
fehlenden Daten, nicht unabhängig messbaren Preisen oder
unbekanntem Risiko. 63/37 ist keine Ausgabenquote oder
Tokenbesitzberechtigung. AI darf keine eigene Genehmigung erteilen.

```mermaid
flowchart LR
    A["AI Analyse / Vorschlag"] --> H["Menschliches Mandat / Review"]
    H --> P["Deterministischer Policy-Check"]
    P -->|Nicht erfüllt| X["Keine Ausführung"]
    P -->|Erfüllt| S["Begrenzte signierte Transaktion · Zukunft"]
    S --> R["Receipt / Budget / Audit"]
    R --> H
```

## 4. Neue Super-Idee innerhalb 399: Funded Reward & Treasury Firewall

chain/scripts/treasury_risk_study.py: drei isolierte Rechenpfade:
vorfinanzierte Reward-Runde (Integer, größte Reste, kein Mint),
hypothetischer Stress auf separat bewerteten Beständen und
fail-closed Checkliste für fiktive Trade-/Burn-Intents. Der
Check prüft keine echten Signaturen, Identitäten, Marktpreise,
Berechtigungen, Asset-Bestände oder kumulierten Ausgaben.
Pro-Asset-Limits sind übergebene Testwerte, keine sichere
Budgetreservierung. Ergebnis selbst bei Erfolg ausschließlich
ELIGIBLE_FOR_FURTHER_REVIEW_ONLY. Keine Ausführungsmöglichkeit.
Eigene INPI-Trades und Preisstützungszwecke im Testkandidaten gesperrt.
Keine Handelsstrategie, kein Trade-Bot, kein on-chain Keeper.
Reward- und Stress-Rechnung ohne Float; Fixture-Index als
Tie-Breaker, später kanonische Position-ID definieren.

```bash
python3 -B -m unittest discover -s chain/scripts -p test_treasury_risk_study.py -v
python3 -B chain/scripts/treasury_risk_study.py
```

## 5. Entwicklung und offene Abnahmen

Creator Registry/Tokenfactory zuerst (400 bleibt reserviert).
Danach AMM + LP-Lock, Incentive-Escrow, Routing/IBC,
dann getrennte Treasury-Policy und authentifizierte Mandate.
Vor realer Aktivierung: SDK-Bank-/Mint-Invarianten, atomare
Budgetreservierung über alle Ausgabepfade, Custody, Replay,
Oracles, MEV, Preismanipulation, Bridge-/Issuer-Risiken,
unabhängiger Audit, Rechtsprüfung und menschliche Freigabe.
Die bereits genehmigte Entwicklungsrichtung bedeutet keine
automatische Finanzierungs-, Gebühren- oder Handelsfreigabe.
Keine Änderung an Genesis, Konsens oder laufendem State.

Referenzen: [AI Economy](AI_CITIZEN_ECONOMY.md),
[63/37](HUMAN_SOVEREIGNTY_63_37.md),
[Exchange Growth Vault](INPI_EXCHANGE_GROWTH_VAULT_V1.md),
[Economy](INPI_ECONOMY_ENGINE_V1.md),
[Humanity](HUMANITY_SOLIDARITY_FUND_V1.md),
[Balancer Weighted Pools](https://docs.balancer.fi/concepts/explore-available-balancer-pools/weighted-pool/weighted-pool.html),
[MiCA Art. 91](https://eur-lex.europa.eu/eli/reg/2023/1114/oj/eng).

Lokale Abnahme des vorherigen Stands 82b8bff: 69/69 Skripttests,
234/234 Markdown, 399 Chain-IDs, 70 GOV-IDs, Node 10293,
Git 0/0. Growth-Rechnung 5 Mio. INPI + 2500 USDC bei
konstantem Modellpreis, 91 Mio. Reserve unverbraucht.

Lokale Abnahme bei `382c3b4`: 8/8 neue Tests, 77/77 Skripttests,
Audit 235/235, Node 10360 synchronisiert, Git 0/0. Nur synthetische
Berechnung, keine Handels- oder Staking-Freigabe. Nächster
[Tokenfactory-Kandidat 400](NATIVE_TOKENFACTORY_V1.md).
