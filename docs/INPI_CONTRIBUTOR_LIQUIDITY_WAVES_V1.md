# INPINITY ∞ — Contributor Liquidity Waves & Seven-Year Economy V1

23.12.2026 · Erweiterung zu Idee 399 · DRAFT / Pflicht zur Berücksichtigung, keine Aktivierung.
Projektinhaber wünscht 20.000 USDC externe Start-Gegenreserve, gleichwertige INPI, 1.000–4.000 Contributors, 7 % des bestehenden Chain-Creator-Vaults für Klasse 3, sieben Jahre Genesis-Liquiditätsaufbau und spätere eigene Multi-Asset-Pools. Kein eigenes USDC-Startkapital. Dieses Dokument harmonisiert die 20 Vorschläge aus dem vorherigen Review mit diesen Zielvorgaben. Beträge sind Modellziele, keine bereits verfügbaren Guthaben oder Finanzierungszusagen.

> [!IMPORTANT]
> Rechts-, Sicherheits-, Finanzierungs- und Mainnet-Freigabe sind getrennte Pflichtgates. Keine öffentlichen Einzahlungen, Tokenverkäufe, Claims, Bridge-Transfers oder Live-Migration aufgrund dieser Spezifikation. Keine Rendite-, Preis-, Rückzahlungs- oder Liquiditätsgarantie. Keine Zahlung an alte Contributors aus neuen Einlagen. Keine künstliche Marktpreisbegrenzung oder Kursstützung.

## 1. Bestehende Architektur und Einheiten

Wiederverwenden: [Liquidity Bootstrap](INPI_LIQUIDITY_BOOTSTRAP_V1.md), [Growth Vault](INPI_EXCHANGE_GROWTH_VAULT_V1.md), [Economy Engine](INPI_ECONOMY_ENGINE_V1.md), [Economic Observatory](AI_ECONOMIC_OBSERVATORY_V1.md), [Critical Masterplan](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). Bestandsprüfung ab Commit 880392cf. Bestehende Sale-/Matching-Tranchen bleiben getrennt; dieses Modell ist **kein Reserveverkauf**. Community Treasury, AMM und Creator Reward Vault sind unterschiedliche State-/Budgetbereiche.

- 100 Mio. Genesis-INPI innerhalb des kumulativen Brutto-Caps von 100 Mrd.; keine zusätzlichen Genesis-Token durch Beiträge oder LP-Anteile, kein Remint nach Burns.
- 18 Dezimalstellen uinpi; modellierte externe Quote USDC mit 6 Stellen. Authentifizierter Asset-Origin, Denom-Trace, Bridge-/IBC-Sicherheit vor Annahme. 1 USDC wird nur für die Szenarien ungefähr als 1 USD behandelt; EUR separat bewerten.
- Reward-MacroBlock 100 INPI in Epoche 1, 6 s Ziel, 365 Tage = 5.256.000 Reward-Blöcke/Jahr. Keine Kalender-/Verfügbarkeitsgarantie, keine zweite Sub-Batch-Emission.
- Split 45 Validator/Delegator, 13 Token Creator, 2 Rarity, 10 Chain Creator, 10 Community, 10 Humanity, 10 Burn. Humanity 90/10 erst bei genehmigter Endabrechnung. Weitere Burns/Genesis-Allokationen im Modell nicht berücksichtigt.
- 7 % **innerhalb** der 10 % Chain-Creator-Allokation, nicht 7 Prozentpunkte aller Rewards und nicht der 13%-Token-Creator-Pool. Zielparameter nach finaler Rechts-/Governance-Freigabe: 0,7 INPI/Block Contributors, 9,3 INPI Chain Creator. Gesamt-Split und Cap unverändert. Spätere Halbierung/Teilreward exakt auf tatsächlichen Creator-Anteil anwenden, Rest deterministisch verbuchen.
- Keine automatische Zugriffserlaubnis für Contributor, KI, Creator-Projekt oder weitere Pools auf andere Reserven.

## 2. Drei Klassen, getrennte Eigentums- und Vertragsrechte

| Klasse | Beitrag | Rechte |
|---|---|---|
| 1 Supporter | freiwillige Unterstützung ohne finanzielle Gegenleistung | optional symbolischer nicht-finanzieller Nachweis; kein Claim, LP oder Rückzahlungsanspruch nach endgültiger Spende |
| 2 Public LP | beide Pool-Assets in passendem Verhältnis | eigene anteilige LP-Rechte, Gebühren und Einlösung entsprechend Poolregeln; Verlust-/Depeg-/Bridge-Risiko |
| 3 Genesis Contributor | USDC für genehmigte Protokoll-Liquidität, gegebenenfalls bedingter Escrow vor Start | separat vereinbarte gedeckte INPI-Ansprüche aus Contributor-Budget, kein automatisches LP-Eigentum, keine USDC-Rückzahlung nach Aktivierung, kein garantierter Gegenwert |

Klasse 3 ist keine reine Spende. Wenn LP-Rechte zusätzlich eingeräumt werden sollen, muss dies vorab gesondert geregelt und rechtlich geprüft werden; im aktuellen Modell gehört die gepaarte Seed-LP-Position dem Protokoll und ist gesperrt. Keine Doppelnutzung eines USDC-Beitrags, kein privates Gründerwallet als Verwahrstelle. Vor Aktivierung: bedingter Escrow mit Ziel, Deadline, Rückerstattung und getrennten Beständen nur nach Verwahrungs-/Rechtsprüfung. Bei Zielverfehlung kein Start, Rückabwicklung gemäß genehmigter Bedingungen. Klassen 1/2 dürfen nicht verdeckt Klasse-3-Rechte erwerben. Finanzierung von Betrieb, Server, Audit und Recht separat; 20.000 USDC netto in AMM bedeutet kein Betriebsbudget aus diesen 20.000.

## 3. Jahr 1: Matching statt Verkauf

Bisheriger Modellpreis 0,0005 USDC/INPI als Rechenannahme beibehalten, nicht garantiert oder unabhängig ermittelt. 20.000 USDC netto benötigen 40.000.000 INPI aus Genesis-Reserve. 40.000 USDC Spot-TVL; 60 Mio. INPI bleiben ungebunden. Ein separater direkter Verkauf von 40 Mio. INPI zu diesem Preis plus 40 Mio. Matching würde 80 Mio. verbrauchen; ausdrücklich nicht unser gewähltes Modell. Bestehender 1 Mio./500-Seed ist eine ältere Alternative, keine zusätzliche Einlage. Einseitig INPI einzahlen schafft keine USDC.

| Klasse-3-Teilnehmer (gleich hohe Beiträge, alle 20.000 USDC aus Klasse 3) | Durchschnitt USDC | Anteil | INPI je Modelljahr | bloßer Spotwert bei 0,0005 |
|---:|---:|---:|---:|---:|
| 1.000 | 20 | 0,1 % | 3.679,2 | 1,8396 USDC |
| 2.000 | 10 | 0,05 % | 1.839,6 | 0,9198 USDC |
| 4.000 | 5 | 0,025 % | 919,8 | 0,4599 USDC |

Annahme: volle jährliche 7%-Tranche und keine weitere Klasse-3-Wave in demselben Reward-Fenster. Bei ungleichen Beiträgen: Gewicht = bestätigte Nettoeinlage / Gesamteinlagen der geschlossenen Kohorte. Bei 100 USDC von 20.000: 0,5 %, 18.396 INPI im Modelljahr. Kleine Einlagen können durch Transfer-/Claim-Gebühren wirtschaftlich unattraktiv sein; Sammelclaims, klare Kosten und kein künstliches Referral-System. Teilnehmerziele sind keine Nachfrageprognose.

Jährlicher Chain Creator 52.560.000 INPI, davon Klasse 3 maximal 3.679.200 und verbleibend Chain Creator 48.880.800. 7 % des Creator-Vaults entsprechen 0,7 % der gesamten Emission. Im Modell 10.080 INPI/Tag, 3.679.200/Jahr. Bewertung der gesamten Jahreszuteilung zum anfänglichen Spot: 1.839,60 USDC oder 9,198 % der 20.000 USDC — **kein APR/USDC-Ertrag**, kein Anspruch auf diesen Wert, kein garantierter Verkauf. Bei Verkauf aller Jahres-Rewards in den unveränderten Startpool sinkt die Reserve; Erlös liegt schon vor weiteren Verkäufen unter dem Spotwert.

### Reward-Laufzeit und Claims

Empfehlung (noch nicht endgültig genehmigt): eine geschlossene Kohorte mit höchstens 12 Monaten ab genehmigtem Reward-Start; siebenjähriger Rahmen mit jährlicher erneuter Budgetfreigabe. Kein lebenslanger Anspruch auf 7 % und keine sieben gleichzeitig laufenden 7%-Programme. Gesamtheit aller aktiven Kohorten darf höchstens 7 % der tatsächlichen Chain-Creator-Allokation verbuchen. Falls Überlappung später gewünscht, im Voraus feste Aufteilung innerhalb dieses Caps, keine rückwirkende Verwässerung. Ohne genehmigte aktive Kohorte keine neue Contributor-Verbindlichkeit. Über sieben volle Modelljahre maximal 25.754.400 INPI, nicht automatisch für Wave 1. Ein siebenjähriger Anspruch allein für Wave 1 würde zum anfänglichen Spot rund 12.877,20 USDC nominell entsprechen, erhöhte Verkaufs-/Verpflichtungsrisiken und ist nicht empfohlen.

Nur bereits zugeteilte, tatsächlich im segregierten Reward Vault vorhandene INPI jederzeit während offengelegter Claim-Regel abrufen; kein Vorschuss, keine neue Mint-Operation, keine Auszahlung in USDC. Anspruch, Rundung, Ablauf/Verjährung (Rechtsprüfung), empfangene Beträge und genehmigte Restverwendung dokumentieren. Unbeanspruchte Ansprüche dürfen nicht durch neue Teilnehmer finanziert oder stillschweigend entzogen werden. Ganzzahlige kumulative Indizes; per Wave Summe Claims + offene Ansprüche <= finanzierte Zuweisung. Atomare Reserve, Replay-/Nonce-Schutz, deterministische Rundungsreste, Migration aller Verbindlichkeiten.

## 4. Siebenjährige Waves: Budgetobergrenzen

| Jahr | INPI-Tranchenobergrenze | USDC Ziel bei konstantem Spot | Kumulierte USDC-Einlage | Verbleibende Genesis-INPI bei vollständiger Paarung |
|---:|---:|---:|---:|---:|
| 1 | 40.000.000 | 20.000 | 20.000 | 60.000.000 |
| 2 | 10.000.000 | 5.000 | 25.000 | 50.000.000 |
| 3 | 10.000.000 | 5.000 | 30.000 | 40.000.000 |
| 4 | 10.000.000 | 5.000 | 35.000 | 30.000.000 |
| 5 | 10.000.000 | 5.000 | 40.000 | 20.000.000 |
| 6 | 10.000.000 | 5.000 | 45.000 | 10.000.000 |
| 7 | 10.000.000 | 5.000 | 50.000 | 0 |

Ohne Handel, Gebühren, Entnahmen oder Preisänderung: Jahr 7 = 100 Mio. INPI + 50.000 USDC, 100.000 USDC Spot-TVL. Das ist **ein Budgetpfad, kein garantierter Endbestand**. Jährliche Welle nur bei tatsächlichem externem Kapital, Rechts-/Sicherheitsfreigabe, unverfälschter Bewertungsreferenz, bestätigtem aktuellen Verhältnis und erlaubter maximaler Abweichung. Spot allein ist manipulierbar; TWAP/Marktvergleich nur wenn ausreichend liquide, sonst keine automatische Matching-Freigabe. Bei niedrigerem Spot reicht weniger USDC zum Ausschöpfen eines INPI-Caps, bei höherem Spot bleiben bei fixer USDC-Einlage mehr INPI ungenutzt. Rest bleibt im Vault; keine erzwungene Ausschüttung zum siebten Jahrestag. Überschuss-USDC zurückgeben oder nach vorher genehmigter alternativer Zweckbindung getrennt halten; niemals ungepaart in AMM verschenken. Keine verpflichtende neue Wave, kein Reset des Rechtslimits, kein Preisziel.

## 5. Siebenjährige Emission und Contributor-Verbindlichkeiten

| Jahr | Netto-Supply inkl. 100 Mio. Genesis (Mio.) | Chain Creator kumuliert (Mio.) | Max. Klasse 3 kumuliert (Mio.) |
|---:|---:|---:|---:|
| 1 | 573,04 | 52,56 | 3,6792 |
| 2 | 1.046,08 | 105,12 | 7,3584 |
| 3 | 1.519,12 | 157,68 | 11,0376 |
| 4 | 1.992,16 | 210,24 | 14,7168 |
| 5 | 2.465,20 | 262,80 | 18,3960 |
| 6 | 2.938,24 | 315,36 | 22,0752 |
| 7 | 3.411,28 | 367,92 | 25,7544 |

Jahr 7 Brutto 3.779,2 Mio. inkl. Genesis, regulär verbrannt 367,92 Mio., verbleibender Chain Creator nach maximaler Contributor-Zuweisung 342,1656 Mio. Keine zusätzliche Emission; tatsächliche circulating supply niedriger/anders wegen Locks und weiterer Burns. Bei 0,0005 wäre gesamter Netto-Supply Jahr 1 rechnerisch 286.520 USD, Jahr 7 1.705.640 USD; keine Market-Cap-Prognose. 100-Mrd.-Cap-FDV bei diesem Spot 50 Mio. USD. Diese Größen sind nicht die MiCA-Angebotsgegenleistung.

## 6. Tatsächlich gerechnete Phase-1-Szenarien (synthetisch)

Modell: Start vollständig bei Jahr-1-Beginn (Beiträge vorher abgeschlossen, kein laufendes Fundraising in diesem Jahr), constant product, 18/6 Integer, 30 bps Swapgebühr vollständig im Pool wie bestehendes liquidity_study.py; abweichend vom älteren Growth-Vault-Kandidaten mit 25/5 bps Aufteilung. Keine LP-Entnahmen, keine Reinvestitionen, keine FX-/Bridge-/Gas-/Betriebskosten. Jede Folge-Wave vor Jahres-Trades, maximal 10 Mio. INPI und 5.000 USDC; Quote auf passenden Cap begrenzt, Matching-INPI ceil(quote*x/y) in kleinster Einheit; LP-Share-Rundungsregel noch abzunehmen. Handel in 365 gleichen täglichen Teilbeträgen, Kauf vor Verkauf. Alle Käufer- und Verkäuferbudgets sind externe, hypothetische Nutzerbestände, keine Projekt-Bots. Andere jährliche Nettoemission = 469.360.800 INPI (nach Abzug maximaler Klasse-3-Zuteilung). Kaufseite ist Szenarioannahme, nicht durch Contributors finanziert. Modell lässt die jährliche Matching-Freigabe als gegeben gelten; real kann Manipulations-/Rechtsprüfung sie stoppen.

| Szenario | neue USDC/Wave ab Jahr 2 | externer Kaufbetrag/Jahr | INPI-Verkauf/Jahr |
|---|---:|---:|---:|
| Referenz ohne Handel | 5.000 | 0 | 0 |
| Stress: keine weiteren Contributors | 0 | 0 | 8.372.808 (100 % Klasse 3 + 1 % übrige Nettoemission) |
| Mittel | 5.000 | 10.000 | 5.613.408 (25 % Klasse 3 + 1 % übrige) |
| Wachstum | 5.000 | 40.000 | 11.226.816 (50 % Klasse 3 + 2 % übrige) |

Tatsächlich offline mit Integer-Arithmetik berechnet; bei jedem Swap konstantes Produkt nicht fallend und USDC-Bilanz geprüft. Keine Prognose, keine Wahrscheinlichkeit, keine Netzwerktests.

| Jahr | Stress USDC | Mittel USDC | Wachstum USDC | Referenz USDC |
|---:|---:|---:|---:|---:|
| 1 | 16.547,65 | 26.191,29 | 43.574,59 | 20.000 |
| 2 | 14.112,80 | 35.643,98 | 56.617,52 | 25.000 |
| 3 | 12.303,28 | 43.861,91 | 64.117,11 | 30.000 |
| 4 | 10.905,53 | 51.220,68 | 69.981,49 | 35.000 |
| 5 | 9.793,32 | 57.979,78 | 75.352,52 | 40.000 |
| 6 | 8.887,22 | 64.315,21 | 80.564,55 | 45.000 |
| 7 | 8.134,78 | 70.346,69 | 85.721,61 | 50.000 |

| Jahr-7-Ergebnis | Stress | Mittel | Wachstum | Referenz |
|---|---:|---:|---:|---:|
| USDC externer Einlagen gesamt | 20.000 | 50.000 | 50.000 | 50.000 |
| USDC Kaufvolumen kumuliert | 0 | 70.000 | 280.000 | 0 |
| USDC Verkaufsauszahlungen kumuliert | 11.865,22 | 49.653,31 | 244.278,39 | 0 |
| Pool-INPI (gerundet) | 98.609.656 | 43.318.581 | 24.103.827 | 100.000.000 |
| verbleibende Genesis-INPI (gerundet) | 60.000.000 | 35.850.026 | 50.629.444 | 0 |
| Spot USDC/INPI | 0,000082495 | 0,001623938 | 0,003556349 | 0,000500000 |
| Spot-TVL USDC | 16.269,57 | 140.693,39 | 171.443,22 | 100.000 |

Wichtig: Pool-INPI != kumulativ verwendete Genesis-INPI. Tokens bewegen sich durch Handel. Stress zeigt 59,33 % Rückgang der USDC-Reserve, trotz LP-Lock und unveränderter Emission; keine neuen Einlagen notwendig zum Bezahlen bereits finanzierter INPI-Claims. Wachstum erfordert echte unabhängige Käufer, keine künstliche Kursstützung. Unverbrauchte INPI bleiben geschützt.

### Transfer-/Handelstiefe

Startpool: Verkauf im ursprünglichen Spot-Gegenwert 100/1.000/10.000 USDC ergibt bei 30 bps Gebühr ca. 99,21/949,66/6.653,32 USDC (durchschnittlicher Gesamtabschlag 0,79/5,03/33,47 %). Große native INPI-Transfers sind technisch von Liquidität unabhängig; große Swaps benötigen entsprechend mehr Gegenreserve. Für 10.000 USDC Spot-Notional und maximal 1 % durchschnittlichen Abschlag inkl. 30 bps sind rund 1,41 Mio. USDC Gegenreserve nötig (idealisiertes AMM, keine weiteren Trades). Sieben Jahre sind ein Planungszeitraum, kein Beweis großer Markttiefe.

### Reproduktion (Python, bestehende Pool-Swap-Funktion)

Aus Repository-Root ausführen; kein Netzwerk, keine Wallets, keine echten Assets. Die gerundete proportionale Einlage ist nur ein Studienadapter: bestehendes Pool.add verlangt exakte Ratio und kann nach Handel wegen Integer-Rundung zu restriktiv sein. Keine produktive LP-Share-Policy daraus ableiten.

```python
import sys
sys.path.insert(0, "chain/scripts")
from liquidity_study import Pool, INPI_UNIT as I, QUOTE_UNIT as Q
R = 5_256_000 * 7 * I // 10
O = 5_256_000 * 90 * I - R
cases = {
    "reference": (5000, 0, 0),
    "stress": (0, 0, R + O//100),
    "middle": (5000, 10000, R//4 + O//100),
    "growth": (5000, 40000, R//2 + O//50),
}
for name, (wave, buys, sells) in cases.items():
    p = Pool.bootstrap(40_000_000*I, 20_000*Q)
    used, deposits, bought, paid = p.x, p.y, 0, 0
    received, sold = 0, 0
    for year in range(1, 8):
        if year > 1:
            cap = min(10_000_000*I, 100_000_000*I-used)
            dy = min(wave*Q, cap*p.y//p.x)
            dx = (dy*p.x+p.y-1)//p.y
            assert 0 <= dx <= cap
            if dy:
                # Model only: floor proportional shares; rounding excess < 1 unit.
                issued = min(dx*p.shares//p.x, dy*p.shares//p.y)
                assert issued > 0
                assert 0 <= dx*p.y-dy*p.x < p.y
                p = Pool(p.x+dx,p.y+dy,p.shares+issued,p.locked+issued)
                used += dx
                deposits += dy
        for d in range(365):
            q = buys*Q*(d+1)//365-buys*Q*d//365
            s = sells*(d+1)//365-sells*d//365
            if q:
                p, out = p.swap("buy_inpi",q,1)
                bought += q
                received += out
            if s:
                p, out = p.swap("sell_inpi",s,1)
                sold += s
                paid += out
        assert p.y == deposits+bought-paid
        assert p.x == used+sold-received
        assert used <= 100_000_000*I
        print(name, year, p.y/Q, float(p.spot), (100_000_000*I-used)/I)
```

## 7. Alle 20 harmonisierten Verbesserungsideen

Lokale Referenzen L01–L20, keine neuen kanonischen Ideen-IDs. Abnahme vor jeweiliger Aktivierung; vorhandene Komponenten erweitern statt duplizieren.

| ID | Verbesserung | Ziel |
|---|---|---|
| L01 | Genesis Matching Vault | 100 Mio. innerhalb Cap, separate jährliche Caps und autorisierte Paarung |
| L02 | Minimum Liquidity Activation | 20.000 USDC Ziel; Mindesttiefe aus Stresstest, keine automatische Handelsfreigabe |
| L03 | Conditional Bootstrap Escrow | getrennte Verwahrung, Deadline, Refund, keine Seed-/Wallet-Offenlegung |
| L04 | Three Contribution Paths | Klasse 1/2/3 Rechte getrennt, explizite Zustimmung |
| L05 | Permanent Seed Protection | langfristig gesperrte Protokoll-LP, Public LP separat einlösbar |
| L06 | Chain Creator Contributor Reserve | maximal 7 % der 10%-Allokation; 0,7/100 am Anfang |
| L07 | Claim Anytime Ledger | nur verdiente und gedeckte Ansprüche, keine USDC-Garantie |
| L08 | Contributor Reward Accumulator | exakte anteilige Indizes, Caps, atomare Claims, Rundung/Replay |
| L09 | Genesis Contributor Passport | Wave-ID, Nettoeinlage, Rechte, Herkunft; keine privaten Identitätsdaten on-chain |
| L10 | Finite Reward Seasons | 12-Monats-Kandidat, siebenjähriger Rahmen, keine Altansprüche aus Neueinlagen |
| L11 | Infinite Contributor Waves | Jahr 1–7 und später separat genehmigte Kohorten |
| L12 | Dynamic Liquidity Matching | aktuelles Verhältnis plus unabhängige Freigabe, keine erzwungene Paarung |
| L13 | Liquidity Reserve Budget | 40/10/10/10/10/10/10 Mio. Obergrenzen, Rest geschützt |
| L14 | Real Fee Reinvestment | nur tatsächliche Netto-Protokollgebühren, genehmigte Buchung, kein Preisziel |
| L15 | Creator Utility Network | reale Anwendungen, City, Assets, AI; eigene Projektliquidität |
| L16 | AI Liquidity Observatory | Quellen, Reserve, Preiswirkung, Exit, Konzentration, Simulation; rein lesend |
| L17 | Regulatory Limit Monitor | EUR-Gegenleistung, Angebotszeit, Rechtsfreigabe und getrennte Metriken |
| L18 | Anti-Whale & Anti-Manipulation | Konzentration, Bots, Wash Trading, manipuliertes Matching, keine Sybil-Garantie |
| L19 | Contributor Transparency Center | belegte Einlagen, Rechte, Claims, LP-Locks, Waves, Risiken und Export |
| L20 | Generational Liquidity Migration | versionierte Vault/LP/Reward-State-Verträge, vollständige Verbindlichkeiten |

## 8. Integration und Jahr 8+

```mermaid
flowchart TD
    G["100 Mio. Genesis Reserve"] --> V["Growth Vault / Wave Registry"]
    U["Extern verifizierte USDC"] --> E["Genehmigter Escrow / netto"]
    E --> V
    V --> P["Ein INPI/USDC AMM"]
    P --> L["Gesperrte Protokoll-LP"]
    C["Public LP: beide Assets"] --> P
    M["Monetary Keeper"] --> CC["10% Chain Creator"]
    CC --> R["Max 7% Contributor Vault"]
    R --> CL["Individuelle gedeckte Claims"]
    P --> F["Reale Gebühren"]
    F -.-> V
    P --> AI["AI / Explorer Evidence"]
    CL --> AI
    P -.-> N["Spätere unabhängige Multi-Asset-Pools"]
```

Ab Jahr 8 keine automatische neue Genesis-Finanzierung. Nicht verbrauchte Genesis-Reserve bleibt zweckgebunden. Neue protokolleigene LP nur aus ausdrücklich genehmigten, tatsächlich vorhandenen Block-Reward-Beständen (z. B. verbliebene Chain Creator/Community-Budgets, nicht automatisch) UND extern beschafftem Quote-Asset oder echten genehmigten Gebühren-/Serviceeinnahmen. Keine Inanspruchnahme von Rarity, Humanity, Validator- oder offenen Contributor-Ansprüchen. Einseitige Blockemission finanziert nur INPI, nicht die Gegenwährung. Bereits vor Jahr 8 können Public LPs im geprüften AMM eigene Positionen mit beiden Assets eröffnen; später permissionless Pools nach Tokenfactory-/DEX-/Regelabnahme. INPI/USDC als primärer Router; INPI/BTC und INPI/ETH erst bei ausreichender Markttiefe, authentifizierten externen Repräsentationen, geprüfter Bridge/IBC-Custody, Finalität, Replay/Timeout/Rücktransfer und Notfallgrenzen. Native BTC/ETH werden nicht durch Inpinity gemintet. Vermeide Liquiditätsfragmentierung. Keine automatische hohe Transfer-/Swap-Kapazität aus bloßem Alter der Chain.

## 9. Drei verbindliche Testphasen

### T1 — Offline Economy & Conservation (P0 vor Implementierung)

- [ ] Exakte uinpi/USDC-Integer, Reward-Splits (7 % von 10 %), Halving, Cap-Teilreward und Rundungsrest vektorisieren.
- [ ] Sieben Jahreswellen, 1.000/2.000/4.000 gleiche und ungleiche Einlagen; jederzeitige Teilclaims, fehlende/neue Kohorten, Reward-Budget/Reserve-Erschöpfung, keine Verwässerung.
- [ ] Stress ohne neue Beiträge, kein Handel, mittlere/starke Nachfrage, Depeg, 0/1/10/100 % Verkaufsdruck, Reihenfolge, LP-Exit, Rückabwicklung und Gebühren-/Betriebsbudget. Keine garantierte Preisentwicklung.
- [ ] Bestehendes Pool- und Growth-Vault-Modell wiederverwenden; proportionale Integer-Einlagen und LP-Share-Rundung normieren; keine Spende an Alt-LP durch Rundungsfehler. Jahresbericht und unabhängige Gegenrechnung.

Teilnachweis 23.12.: obige vier siebenjährige Szenarien mit exakten Integer-Swaps in JavaScript BigInt berechnet und zusätzlich durch eine separate lokale Python-Integer-Gegenrechnung bestätigt. Alle 28 Jahresergebnisse stimmen in den ausgewiesenen Rundungen überein; Produkt-, Quote- und INPI-Invarianten täglich geprüft, Cap und Einlagenrundung ebenfalls geprüft. Der obige Repository-Pool-Adapter ist zur Reproduktion angegeben, wurde hier nicht als Repository-Testlauf ausgeführt. Vollständige Testmatrix, unabhängiger menschlicher Review und Freigabe bleiben offen.

### T2 — Native Testasset Integration (P0 vor wirtschaftlicher Aktivierung)

- [ ] Separates natives SDK-Testprofil: Bank/Monetary/Growth Vault/LP-Lock/Claims, keine zweite native Mint-Authority, vollständig finanzierte individuelle Ansprüche, keine privilegierte Entnahme.
- [ ] Simulierte 1.000–4.000 Teilnehmer, Mehrfach-/Parallelclaims, Refund nach verfehltem Ziel, Claim nach Restart, Replay, Halving, verspätete Einzahlung, falsche Denom und Preismanipulation; Blocklast/Gas und bounded-state messen.
- [ ] IBC echter bilateraler Testasset-Packet-Lifecycle, Ack/Timeout/Rücktransfer, Bridge-/Asset-Herkunft; Vault- und AMM-Bestände unabhängig gegen Bank prüfen.
- [ ] SDK-Export/Import und echter Versionswechsel mit LP-/Reward-/Refund-Verbindlichkeiten, Explorer für Klassen/Waves/Claims und read-only AI Observatory; Testnachweise in bestehende F/H-Gates integrieren.

### T3 — Independent Release & Legal Acceptance (P0 vor echtem Geld)

- [ ] F1–F6, H1–H6/H8/H9 und relevante H10-Gates abschließen, vier unabhängige Betreiber, Recovery, unabhängiges Security Review der AMM-/Escrow-/Bridge-/Entitlement-Pfade, Last-/Exit-Test.
- [ ] Rechtsgutachten für Sitz/Angebotsstaaten, Klassifikation Klasse 3, MiCA/MiFID/ggf. weitere Regeln, Verwahrung, AML/Steuern, erforderliche Rechtsperson/Whitepaper/Registrierung, Marketing und Verbraucherschutz; externe Kosten tatsächlich finanzieren.
- [ ] Testnet-Übung mit 20.000 Test-USDC und 40 Mio. Test-INPI, reale unabhängige Lastprofile, keine echten Einlagen; prüfen ob Mindesttiefe/Slippage für vorgesehenen Einsatz genügt.
- [ ] Separat genehmigte Wave-1-Regeln, Risikohinweise, öffentliches Beitrags-/LP-/Reward-Dashboard, unabhängiges Reserve-/Liability-Zertifikat und Freigabe durch berechtigte Menschen; Jahresabschluss und erneute Freigabe vor jeder Folge-Wave.

## 10. Regulierung und Transparenz

MiCA Art. 4(2)(b): bestimmte Whitepaper-Pflichten bei höchstens 1 Mio. EUR Gegenleistung eines öffentlichen Angebots innerhalb zwölf Monaten können entfallen. Kein allgemeines Privileg für alle Dienste oder Finanzinstrumente; Art. 4(4) Handelszulassungsabsicht und Art. 4(7) Folgeangebote sowie Art. 5 gesondert prüfen. 1.000–4.000 Teilnehmer sind keine verlässliche Grundlage für die <150 Personen je Mitgliedstaat-Ausnahme. Ein neuer Kalenderjahresbeginn ist keine automatische Freigabe. Klasse 3 hat wirtschaftliche Gegenleistung, keine bloße Spende. ESMA prüft tatsächliche Rechte, nicht Marketingbegriffe; variable Token-Rewards ohne Garantie schließen Finanzinstrumente nicht automatisch aus. USD, USDC, EUR, Angebotsgegenleistung, TVL, zirkulierende Market Cap und FDV getrennt ausweisen. Keine Manipulation der Marktpreise zur Einhaltung von Schwellenwerten. Vor Einzahlungen qualifizierte Beratung für tatsächliche Rechtsform und Vertriebsstaaten.

Quellen: [MiCA Art. 4/5](https://eur-lex.europa.eu/eli/reg/2023/1114/oj/eng), [ESMA Leitlinien zur Qualifikation von Kryptoassets als Finanzinstrumente](https://www.esma.europa.eu/sites/default/files/2025-03/ESMA75453128700-1323_Guidelines_on_the_conditions_and_criteria_for_the_qualification_of_CAs_as_FIs.pdf), [Osmosis Initial Liquidity](https://docs.osmosis.zone/integrate/list-asset/liquidity/), [Osmosis Pool Setup](https://docs.osmosis.zone/integrate/list-asset/pool-setup/). Referenzen sind Designinspiration, keine Produkt-/Rechtsfreigabe. Aktuelle Rechtsprüfung vor jedem Angebot erforderlich.

## 11. Bewertung und weitere Entscheidungen

Konzept: Finanzierung ohne eigenes USDC grundsätzlich möglich, nicht ohne externe Zahlungsbereitschaft und Betriebsmittel. 20.000 USDC deutlich tiefere Gegenreserve als 500, dennoch kleine Markttiefe. 1.000–4.000 Menschen sind ein ambitioniertes Community-Ziel; Gebühren können bei 5–20 USDC kleinsten Beiträgen unverhältnismäßig sein. 7%-Creator-Teilbudget ist rechnerisch gedeckt, aber economic consideration und Verkaufsdruck bleiben kritisch. Keine Belege für künftigen Marktpreis, große Handelsvolumina oder rechtliche Freigabe. Erst T1, dann T2, dann T3; keine echten Finanzierungsmaßnahmen vor Freigabe. Offene Entscheidungen: genaue Klasse-3-Vertragsrechte, Laufzeit/Claim-Regel, LP-Lock, tatsächlicher Startpreis/Minimum, Betriebskosten, rechtlicher Status, Quote-Asset und AMM-Fee-Split. Jährliche INPI-Tranchen sind Obergrenzen, nicht erzwungener Reserveverbrauch. Kein Live-Upgrade, keine Konsensparameteränderung, keine Vermögensbewegung.
