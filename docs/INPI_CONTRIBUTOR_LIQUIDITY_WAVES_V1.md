# INPINITY ∞ — Contributor Liquidity Waves & Seven-Year Economy V1

23.12.2026 · Erweiterung zu Idee 399 · DRAFT / Pflicht zur Berücksichtigung, keine Aktivierung.
Projektinhaber wünscht 20.000 USDC externe Start-Gegenreserve, gleichwertige INPI, 1.000–4.000 Contributors, 7 % des bestehenden Chain-Creator-Vaults für Klasse 3, sieben Jahre Genesis-Liquiditätsaufbau und spätere eigene Multi-Asset-Pools. Kein eigenes USDC-Startkapital. Dieses Dokument harmonisiert die 20 Vorschläge aus dem vorherigen Review mit diesen Zielvorgaben. Beträge sind Modellziele, keine bereits verfügbaren Guthaben oder Finanzierungszusagen.

> [!IMPORTANT]
> Rechts-, Sicherheits-, Finanzierungs- und Mainnet-Freigabe sind getrennte Pflichtgates. Keine öffentlichen Einzahlungen, Tokenverkäufe, Claims, Bridge-Transfers oder Live-Migration aufgrund dieser Spezifikation. Keine Rendite-, Preis-, Rückzahlungs- oder Liquiditätsgarantie. Keine Zahlung an alte Contributors aus neuen Einlagen. Keine künstliche Marktpreisbegrenzung oder Kursstützung.

> **Aktualisierung 23.12.2026:** [Permanent Liquidity Growth Vault — bestätigte Variante A](#12-permanent-liquidity-growth-vault--bestätigte-variante-a) ergänzt L01–L20 um LV01–LV22. 5 % innerhalb der 45%-Validator-Allokation; 42 Anforderungen insgesamt. Historische Szenarien bleiben als Basis erhalten. Keine Aktivierung.

> **Erweiterung 23.12.2026:** Abschnitt 13 ergänzt LV23–LV25 (Creator-Liquidität, getrennte Validator-Sicherheitsreserve, optionales Auktionslabor). Aktuell 45 Anforderungen; frühere 42er-Angaben sind historischer Stand. Keine Live-Freigabe.

> **Aktualisierung Adaptive Pi-Phi (23.12.2026):** Abschnitt 14 ergänzt LV26–LV49. Aktuell 69 lokale Anforderungen insgesamt; die früheren 42/45 sind historische Entwicklungsstände. Alle fünf Faktoren und 70/20/10 als Testkandidaten, Default OFF, kein Käuferbonus und keine Preisgarantie.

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


## 12. Permanent Liquidity Growth Vault — bestätigte Variante A

> [!IMPORTANT]
> **VERBINDLICHE ENTWICKLUNGSRICHTUNG / PFLICHT VOR WIRTSCHAFTLICHER AKTIVIERUNG.**
> Projektinhaber bestätigt am 23.12.2026 Variante A: 5 % innerhalb der bisherigen 45%-Validator-/Delegator-Allokation. L01–L20 bleiben erhalten; LV01–LV22 ergänzen sie. Insgesamt 42 lokale Anforderungsreferenzen, teilweise überlappend, keine neuen kanonischen Ideen-IDs. Keine Live-Aktivierung, kein neuer Mint-Pfad, keine Änderung der laufenden Testchains. Die ursprünglichen Abschnitte 1–11 und ihre vier Szenarien bleiben historische Basis ohne Permanent-Vault-Abzweigung; bei Zielkonflikten gilt für den neuen Entwicklungskandidaten dieser Nachtrag. Alle weiteren Schwellen, Aktivierungsdetails und Cap-Semantik unten sind ausdrücklich zu prüfende Policy-Kandidaten, nicht genehmigte Produktionsparameter.

Bestandsabgleich: c1474ac2932d698aa70ccc6cde623fcefadff113. Wiederverwenden: Growth Vault, Monetary Keeper, F1 Distribution, Supply-Guard, bestehende Pool-/Waves-Studien, IBC und Recovery. Keine konkurrierenden Treasury- oder Geldpolitikmodule.

### 12.1 Normativer Entwicklungskandidat für Variante A

| Zweck | INPI/Reward-MacroBlock Epoche 1 |
|---|---:|
| Validatoren/Delegatoren | 42,75 |
| Permanent Liquidity Growth Vault | 2,25 |
| Token Creator | 13 |
| Rarity | 2 |
| Chain Creator | 9,3 |
| Klasse-3-Contributors | 0,7 |
| Community | 10 |
| Humanity | 10 |
| Regulärer Burn | 10 |
| Gesamt | 100 |

5 % der tatsächlich gebuchten **Validator-Emissionsallokation**, nicht fünf Prozentpunkte der Gesamtemission. Gebühren, bestehende F1-Ansprüche, Stake und Slashing-Beträge nicht antasten. Bei aktivierter Policy gilt in uinpi: V = tatsächliche Validator-Reward-Zuweisung aus dem bestehenden Integer-Split, L = floor(V*5/100), F1 = V-L. Rest bleibt bei Validatoren. Dieselbe Regel gilt bei Halving, Cap-Teilreward und kleinsten Beträgen. Keine zusätzliche Sub-Batch-Emission. 7 % des 10%-Chain-Creator-Vaults separat nach genehmigter Contributor-Kohorte; kein Eingriff in Creator-/Humanity-/Rarity- oder private LP-Bestände. Beide neuen wirtschaftlichen Policies benötigen eigene Freigaben; bei deaktivierter Policy bleibt jeweilige ursprüngliche Zuweisung unverändert.

Variante B (40/5) und C (gemeinschaftliche Finanzierung) nur als Vergleichsstudien, nicht als automatische Eskalation. Jede spätere Änderung bedarf neuer Sicherheits-/Wirtschaftsprüfung, Beteiligung betroffener Betreiber und genehmigtem Upgrade/Policy-Verfahren. 5 % weniger Validator-Emissionsbudget bedeutet nicht automatisch 5 % weniger Sicherheit; reale Kosten, F1-Nettoerträge, Stake und Konzentration messen.

### 12.2 Reserve, AMM und Quote-Capital konsequent trennen

Der Permanent Vault ist ein INPI-Bestand, kein USDC-Guthaben, kein garantierter Marktwert, kein Rückzahlungsversprechen. Der Genesis-Vault (100 Mio., 40/10/10/10/10/10/10 Mio. Obergrenzen), der Permanent Vault und Contributor-Verbindlichkeiten sind getrennte Konten bzw. gebundene State-Buckets. Protokoll-LP-Eigentum und einlösbare Public LP sind getrennt. Reale USDC stammen aus extern finanzierten Einlagen oder tatsächlich verfügbaren genehmigten Netto-Einnahmen. Ein Swap-Kauf ist **keine** neue freie USDC-Einlage: die Quote gehört anschließend dem AMM und ist durch LP-Rechte gebunden. Sie darf nicht ein zweites Mal für Matching gebucht werden. Gebührenanteile, die im AMM verbleiben, ebenfalls nicht nochmals als Treasury-Einnahme zählen. Separates Betriebsbudget, keine zweckwidrige Verwendung von Pool-Assets.

**Harte Matching-Invariante:** ein genehmigtes Settlement verbucht beide Assets und die korrekten LP-Anteile atomar, am vorab geprüften Poolverhältnis. Kein Timer, kein unautorisierter Transfer in die Reserve, keine einseitige INPI-Zuführung, kein Auslösen allein wegen eines Kauf-Swaps oder einer Kursbewegung. Externes IBC-Asset muss bereits final verfügbar sein; asynchronen Cross-Chain-Transfer nicht als atomaren lokalen Swap behandeln. Bei fehlender Quote, ungültiger Denom, abgelaufenem Preisfenster, unerlaubter Abweichung oder fehlender Freigabe keine Zuweisung. Kein Price Support, keine Wash Trades, kein künstliches Handelsvolumen, keine Pflicht, nur bei hohen Preisen zu deployen. Verhältnismäßiges Matching ist bei idealer Ausführung preisneutral, nicht preissteigernd. Eigenes LP-Eigentum, Refund, Slippage und Gebühren vorab normieren.

Korrektur der externen Review-Rechnung: 40 Mio. INPI/20.000 USDC = 0,0005 USDC. A erzeugt in einem Modelljahr 11.826.000 INPI; passende Quote 5.913 USDC (nicht 11.800). B erzeugt 26.280.000 INPI; passende Quote 13.140 USDC (nicht 26.300). A ohne Matching ergäbe rechnerisch 0,000385907... (−22,82 %), B 0,000301750... (−39,65 %). A mit 5.913 USDC ergibt unverändert 0,0005; 11.800 wäre eine nichtproportionale Überzahlung. Diese Einseitigkeitsrechnungen sind hypothetische Reserveänderungen, keine zulässigen AMM-Operationen.

### 12.3 Absolute 15%-Obergrenze und Buchungsmodell

Ziel: höchstens 15 % des unveränderlichen 100-Mrd.-Brutto-Caps = 15 Mrd. INPI als Obergrenze für genehmigte protokolleigene Liquiditätsallokationen. Kein 15%-Emissionsanspruch und kein Ziel, dieses Budget unbedingt auszuschöpfen. Private LP, deren frei eingezahlte INPI und normale Market-Making-Positionen sind nicht Teil dieses staatlichen/Protokoll-Budgets. Empfohlene konservative Cap-Semantik (noch final freigeben): kumulative einmalige öffentliche INPI-Prinzipal-Zuweisungen inklusive 100 Mio. Genesis, laufenden Reward-Transfers und gesondert genehmigten zusätzlichen Protokollbeständen zählen; interne Transfers, LP-Paarung desselben Prinzips, Migration und Rücknahme desselben Prinzips zählen nicht erneut. Rückflüsse/Burns setzen diesen kumulativen Zähler nicht zurück. Parallel separate aktuelle Vault-/LP-Exposition und aktuelle AMM-Reserve ausweisen; AMM-INPI aus Nutzer-Swaps sind keine neue Budgetallokation. Keine Cap-Umgehung durch Subvaults oder weitere Paare. Finalen Umgang mit INPI-Gebühren und privaten Geschenken normieren; neue genehmigte Prinzipal-Zuweisungen zählen, bereits erfasste interne Bestände nicht doppelt. Bei Cap-Grenze L auf verbleibende Kapazität begrenzen, nicht zugewiesenen Rest an F1, keine Verbrennung oder Remint.

Mathematische Obergrenze aus den Blockrewards: A = 0,0225*(100 Mrd. − 100 Mio.) + 100 Mio. = 2,34775 Mrd.; B = 0,05*(100 Mrd. − 100 Mio.) + 100 Mio. = 5,095 Mrd. Andere Genesis-Allokationen und Integer-Rundungen können diese Werte reduzieren. 15 Mrd. sind aus A allein unerreichbar; zusätzliche zulässige Quellen nicht als Garantie planen. Cap-Test einschließlich Grenzteilbetrag, Nullrest, Replay, Refund, Burn, Mehrfachpools und Migration.

### 12.4 Zwei getrennte Aktivierungsstufen und messbare Nutzung

Genesis-Pool-Ziel 20.000 USDC bleibt als Pilot-Kandidat erhalten. **50.000 USDC sind ein zusätzlicher, konservativer Kandidat für die Permanent-Vault-Freigabe**, kein Ersatz des Genesis-Ziels und keine automatische Marktfreigabe. Nicht das historische kumulative Fundraising oder der TVL, sondern tatsächlich verfügbare, unabhängige und rechtlich freigegebene Quote im aktiven Hauptpool plus separat gedeckte neue Matching-Einlage prüfen. Keine doppelte Verwertung vorhandener AMM-Quote. 100+ aktive echte Nutzer als zusätzlicher Kandidat; Definition vorab: rollierendes 30-Tage-Fenster, eindeutig definierte aktive Konten mit realer Nicht-Selbsthandel-Nutzung, Bot-/Sybil-/Wash-Trading-Screening, keine Behauptung 100 verifizierter Menschen allein aus Walletzahlen. Gemessene Markttiefe, unabhängige Betreiber, finanziertes Betriebsbudget, Rechtsprüfung und relevante F/H/T-Gates zusätzlich zwingend. Alle Grenzwerte empirisch testen, keine Behauptung ihrer Hinlänglichkeit.

Stufe 0: nur Code und Testassets, keine produktive Reward-Abzweigung. Empfehlung: auch produktive Akkumulation erst nach ausdrücklich genehmigtem Validator-/Sicherheitsbudget; bis dahin unveränderte 45 INPI an Validator/Delegator. Stufe 1: genehmigte 5%-Abzweigung in gesperrten Vault; noch kein automatisches Matching. Stufe 2: separater genehmigter Matching-Pilot (max. 1–2 Mio. INPI als Kandidat, zusätzlich aktuelle Quote-/Risk-Caps); bei 0,0005 wären 500–1.000 USDC frisches Matching nötig. Jede weitere Tranche über autorisierte Governance, Prüfung und atomaren Settlement-Pfad. Keine ungeprüfte automatische A→B-Erhöhung. Pause neuer Abzweigungen/Einlagen nur prospektiv gemäß genehmigtem Sicherheitsverfahren, keine Beschlagnahmung alter Rewards/LP/Claims. Entscheidung ob Akkumulation schon vor 50k-Matching-Gate erlaubt sein soll bleibt vor Produktionsfreigabe explizit zu klären. Die nachfolgenden Zahlen nehmen rein hypothetisch aktive Akkumulation ab erstem Reward an.

### 12.5 Langzeitsimulation (exakte Integer-Rechnung)

365 Tage und 6 s Zielintervall; 5.256.000 Reward-Blöcke/Jahr. 100 INPI Anfangsreward, 100 Mio. Genesis. Bestehender Reihenabschluss-Kandidat B_k=ceil_sqrt(k*499320000)^2, Abschlussblock alter Reward, Folgeblock halbierter Integer-Reward, Brutto-Cap-Guard, keine weitere Genesis-Allokation, regulärer 10%-Burn; tatsächliche DEC-Freigabe und Zeitpunkt offen. Aufteilung V=floor(45% Reward), L=floor(5% V). Keine Gebühren oder weiteren Burns, keine zusätzliche Ausgabe aus Vault. Variante B als Vergleich = floor(5% Reward). Per Epoche mit ganzzahligen Basisbeträgen gerechnet, ohne Milliarden Einzelblöcke; Zahlen auf Mio. INPI gerundet, kein getesteter SDK-Settlement.

| Modelljahre | Brutto inkl. Genesis (Mio.) | Netto (Mio.) | A neue Vault-Zuweisung (Mio.) | A inkl. Genesis (Mio.) | B neue Zuweisung (Mio.) |
|---:|---:|---:|---:|---:|---:|
| 7 | 3.779,200 | 3.411,280 | 82,782 | 182,782 | 183,960 |
| 20 | 10.612,000 | 9.560,800 | 236,520 | 336,520 | 525,600 |
| 95 | 50.032,000 | 45.038,800 | 1.123,470 | 1.223,470 | 2.496,600 |
| 250 | 82.884,346 | 74.605,911 | 1.862,648 | 1.962,648 | 4.139,217 |
| 1.000 | 99.895,106 | 89.915,595 | 2.245,390 | 2.345,390 | 4.989,755 |
| 10.000 | 99.966,970 | 89.980,273 | 2.247,007 | 2.347,007 | 4.993,349 |

Berechnung 23.12.2026 mit JavaScript BigInt, nicht als Repository-Testlauf ausgeführt. Der tatsächliche native Keeper kann bei Pool-Rundungsrestregeln abweichen; unabhängige Go-/Python-Vektoren in T1 erforderlich. Die 95-Jahres-Zeile liegt kurz vor erster reihenbasierter Halving-Grenze. A pro aktivem Modelljahr vor Halving: 11,826 Mio.; 7 Jahre: 82,782 Mio.; F1-Emissionsanteil sinkt jährlich von 236,52 auf 224,694 Mio., nach sieben Jahren um 82,782 Mio. Keine zusätzliche Supply-Inflation; gesperrte Reserve verschiebt mögliche Verkäufe zeitlich, garantiert keinen geringeren zirkulierenden Supply oder höheren Preis. Preis, Validator-Verhalten, Einnahmen und Liquidität sind getrennte Szenariovariablen.

Vollständig gepaart zu konstantem 0,0005: Genesis + A nach 7 Jahren 182,782 Mio. INPI brauchen 91.391 USDC Gesamtgegenreserve (41.391 zusätzlich zum bisherigen 50.000-Referenzpfad), Spot-TVL 182.782 USDC. Bei fehlender Quote bleibt der Vault gesperrt. Kein Versprechen dieses Preises.

| Tatsächliche Quote im idealisierten Pool (USDC) | INPI bei 0,0005 | Erlös bei 10.000 USDC Spot-Notional, 30 bps | Gesamtabschlag |
|---:|---:|---:|---:|
| 0 | 0 | kein Handel | nicht definiert |
| 20.000 | 40 Mio. | 6.653,32 | 33,47 % |
| 50.000 | 100 Mio. | 8.312,49 | 16,88 % |
| 100.000 | 200 Mio. | 9.066,11 | 9,34 % |
| 250.000 | 500 Mio. | 9.587,64 | 4,12 % |

Formel out=q*0.997*n/(q+0.997*n), bei q>0. 50k reichen nicht automatisch für hohe Tradegrößen; 10k mit max. 1 % Gesamtabschlag brauchen ca. 1,41 Mio. USDC Gegenreserve. Pools bei 100k/250k benötigen zusätzliche INPI oder anderen Spot/Pooltyp; keine Behauptung sofort verfügbaren Genesis-Matchings. Die vier alten siebenjährigen Szenarien bleiben als Baseline ohne A gültig; neue Handelsläufe mit Validator-Verkaufsanteilen, verzögerter Freigabe, unterschiedlichen Quote-Zuflüssen und LP-Entnahmen sind Pflicht, nicht durch diese Budgetrechnung erledigt.

### 12.6 Die 15 ursprünglichen Permanent-Vault-Anforderungen

- [ ] **LV01 — Permanent Liquidity Vault:** getrennte gedeckte Zuweisung aus Variante A, bestehender Monetary Keeper.
- [ ] **LV02 — 15 Percent Hard Cap:** 15 Mrd. Obergrenze mit einzigartigem Prinzipal-Zähler, keine Doppelzählung.
- [ ] **LV03 — Validator Security Floor:** tatsächliche F1-/Betreiberkosten und Voting-Power-Konzentration abnehmen; unter Sicherheitsgrenze neue Abzweigung pausieren nach genehmigter Regel, nie alte Guthaben antasten.
- [ ] **LV04 — Genesis First Strategy:** getrennte Genesis- und Permanent-Budgets; bestehende Waves unverändert als Obergrenzen; Priorität je Tranche vorab festlegen.
- [ ] **LV05 — Proportional Matching Engine:** beide Assets und LP-Rechte atomar, exakte Integer-Rundung und keine einseitige Reserveänderung.
- [ ] **LV06 — Liquidity Reserve Lock:** kein unautorisierter Zugriff, gesicherte Rollen und auditierbare Entnahme.
- [ ] **LV07 — Annual Liquidity Waves:** wiederkehrende, jeweils genehmigte Budgets; keine automatische jährliche Freigabe.
- [ ] **LV08 — Protocol-Owned Liquidity:** klarer LP-Eigentümer, genehmigte Lock-/Notfall-/Migrationsregeln; kein Schutzversprechen gegen Verkäufe.
- [ ] **LV09 — Public LP Independence:** private LP-Rechte, Gebühren und Einlösung separat; keine Zwangszuweisung zum Protokoll.
- [ ] **LV10 — Real Revenue Recycling:** nur tatsächlich freie Netto-Protokolleinnahmen nach Kosten, keine doppelte Verbuchung von Poolgebühren.
- [ ] **LV11 — Multi-Asset Vault:** getrennte USDC/BTC/ETH- und Creator-Pools mit authentifizierten externen Assets; keine Fragmentierung ohne Nachfrage.
- [ ] **LV12 — Halving Compatibility:** tatsächlichen Reward-Ordinal/Teilreward, Rundung und Cap-Ende nutzen, nicht lokale Uhr.
- [ ] **LV13 — AI Liquidity Risk Engine:** lesende Quellen-/Markttiefe-/Verkaufsdruck-/Konzentrationsanalyse, kein automatisches Trading.
- [ ] **LV14 — Supply Conservation Proof:** native Bank-, Emissions-, Burn-, Liability- und LP-Bilanzen, kein zusätzlicher Mint.
- [ ] **LV15 — Generational Liquidity Migration:** identische Rechte, historische Prinzipal-Provenance, Locks und offene Ansprüche erhalten.

### 12.7 Sieben zusätzliche Super-Ideen (LV16–LV22)

- [ ] **LV16 — Dual Activation & Tranche Firewall.** Separates Accumulation-/Deployment-Gate, Default OFF, 20k Genesis-Pilot unabhängig von 50k/100-Nutzer-Kandidat; erste 1–2 Mio. INPI separat begrenzen. Governance-Freigabe bindet Pool, Asset-Origin, Betrag, Ablauf, erwartetes Verhältnis und Mindest-LP-Anteile; Replay und veraltete Freigabe ablehnen. Abnahme: 0/20k/50k/100k/250k, fehlende Gegenreserve und deaktivierte Profile; weder alte Rewards noch Chain-Liveness beeinflussen.
- [ ] **LV17 — Real Quote Capital Engine.** Einnahmen aus tatsächlich bereitgestellten Creator-/AI-/City-Diensten, freiwilligen genehmigten Quote-Einlagen und real vereinnahmten Protokollgebühren in separatem Quote-Ledger abbilden. Brutto, Kosten, Steuern, Rückstellungen und frei verfügbare Nettoquote unterscheiden. Kein Zugriff auf LP-Reserven oder Kundengelder; kein künstlicher Umsatz oder Verkauf aus Zwang. Abnahme: Nullumsatz-/Null-Contributor-Szenario, Rückerstattung, Gebühren im AMM vs. Treasury, Ausfall der Einnahmen; keine alten Verpflichtungen aus neuen Einlagen.
- [ ] **LV18 — Utility Before Capital Observatory.** Community und Produktnutzung zuerst: kostenlose Testnet-Funktionen, nachvollziehbare Pyramiden-/Rarity-/Creator-/KI-Workflows, echte Nutzungsfälle, öffentliche Issues und freiwillige technische Beiträge. Kennzahlen: wiederkehrende aktive Konten, abgeschlossene nützliche Vorgänge, Wiederkehrquote, nichtsubventionierte Nutzung, qualitative Rückmeldungen; keine künstliche Aktivität zur Gate-Erfüllung. Abnahme: Quellen und Zeitfenster reproduzierbar, Bots/Wash Trades als Verdacht statt automatischer Identitätsbeweis, 100-Nutzer-Kandidat nicht allein aus Walletzahl ableiten. Kein öffentlicher Finanzierungsaufruf vor Rechtsfreigabe.
- [ ] **LV19 — Independent Matching Price Guard.** Vor Tranche manipulierbare Spot-/TWAP-Daten, geringe Tiefe, Depeg, veraltete Oracles und Interessenkonflikte prüfen. Wenn keine ausreichend unabhängige Bewertungsgrundlage, fail-closed für Protokoll-Matching; normale genehmigte Nutzerswaps und Konsens nicht willkürlich stoppen. Mindest-LP-Anteile, maximale Quote und Ratio-Abweichung binden; Gebühren und Integer-Reste explizit. Abnahme: Front-/Back-Run, Sandwich, künstliche Spotänderung, dünner Pool und stale price. Keine Auswahl nach gewünschtem hohen INPI-Preis, keine Kursstützung.
- [ ] **LV20 — Liquidity Depth & Exit Budget.** Jährliche Risikobudgets nach gemessener Slippage, Gegenreserve, Nettoverkaufsdruck und LP-Exit statt bloßer TVL-/INPI-Menge. 100/1.000/10.000/100.000 USDC Notional mit realistischen Gebühren, Depeg, stark korrelierten Verkäufen, Validator-Reward-Verkäufen, Bridge-Ausfall und null neuen Contributors testen. Neue Protokoll-Tranchen nur nach bestandenem Limit; keine Rückzahlungsgarantie, kein erzwungener Exit anderer LPs. Abnahme: schlechte, mittlere, Wachstums- und Nullhandel-Szenarien über sieben Jahre plus 20/95/250/1000 Jahre Budgetmodell.
- [ ] **LV21 — Protocol Liquidity Proof Passport.** Einheitlicher authentifizierter Nachweis für Genesis-Prinzipal, Permanent-Zuweisungen, Quote-Herkunft, LP-Anteile, Locks, freie Gebühren, offene Contributor-/Refund-Liabilities und Cap. Unabhängig gepinnter Trust Anchor, Bank-/AMM-State-Proof und periodische Reconciliation. Explorer unterscheidet reserviert, verfügbar, gepaart, privat, beobachtet, verifiziert und simuliert. Abnahme: Doppelbuchung, falsche Denom/Proof, manipulierter LP-Anteil, Migration und unabhängiger Wiederaufbau. Kein On-chain-Veröffentlichungszwang für private Teilnehmerdaten.
- [ ] **LV22 — Validator Sustainability & Governance Review.** Tatsächliche wirtschaftliche Wirkung auf unabhängige Betreiber und Delegatoren testen: vor/nach A, unterschiedliche Tokenpreise, Stake-Konzentration, Gebühren, Infrastrukturkosten, Ausfall/Halving und geringe Nutzung. V1 keine automatische Rate-Erhöhung, keine Vergütung aus Kundeneinlagen. Periodische menschliche Neubewertung mit transparenten Interessenkonflikten, dokumentierter Security-Floor-Policy und prospektivem Pause-/Wiederaufnahmeverfahren; keine Änderung alter Ansprüche. Abnahme: vier unabhängige Betreiber, gewichtete Quorum-Matrix, simulierte Austritte und genehmigte Policy/Upgrade, keine behauptete feste Korrelation Reward-Kürzung zu Sicherheit.

### 12.8 Gemeinsame Systemarchitektur

```mermaid
flowchart TD
    M["Monetary Keeper / tatsächlicher Reward"] --> V["45% Validator-Budget"]
    V --> F["F1: 95% des Validator-Budgets"]
    V --> A["5% davon, nur nach Akkumulationsfreigabe"]
    A --> L["Permanent Vault / 15-Mrd.-Cap"]
    G["100 Mio. Genesis / Waves"] --> P["Genehmigte Matching-Tranche"]
    L --> P
    U["Reale externe Quote / freie Netto-Einnahmen"] --> Q["Separater Quote Vault"]
    Q --> P
    S["Security / Recht / Nutzung / Preis / Markttiefe"] --> P
    P --> X["Atomare INPI + Quote + LP-Zuweisung"]
    X --> AMM["INPI/USDC AMM"]
    PL["Unabhängige Public LP"] --> AMM
    M --> CC["10% Chain Creator"]
    CC --> CR["Separates genehmigtes 7%-Contributor-Budget"]
    CR --> CL["Gedeckte individuelle Claims"]
    AMM --> E["Proof Passport / Control Center"]
    L --> E
    CL --> E
    E --> AI["AI Observatory: nur lesend"]
    AI --> H["Menschliche Prüfung"]
```

### 12.9 Drei Testphasen erweitert (keine vierte konkurrierende Roadmap)

T1 Offline: bestehende L01–L20-Tests plus alle LV01–LV22 mit Integer-Golden-Vectors, vollständigen Halving-/Cap-Übergängen, 7/20/95/250/1000/10000-Jahre-Kandidaten, vier neuen siebenjährigen Stresspfaden, 0/20k/50k/100k/250k Quote und Security-Floor-/Nullumsatz-Fällen. Diese Budget- und Depth-Rechnung ist Teilnachweis, keine abgeschlossene T1. Unabhängige Go/Python-Gegenprüfung erforderlich. Historische Baselines nicht umschreiben.

T2 Native Testassets: tatsächliche SDK-Monetary-Zuweisung vor F1, 18/6-Einheiten, Gebührenpfade unverändert, atomare LP-Mint-/Matching-Transaktion, Mehrfachpools, Cap/Replay/Rounding, falsche IBC-Denom, fehlende Quote, Pause, gleichzeitig alle finanzierten Contributor-Claims, Restart, Snapshots und Same-Chain-Binary-Wechsel mit allen Verbindlichkeiten. Keine neue Ausgabe durch LP. 1.000–4.000 simulierte Teilnehmer und gemessene Gas-/Lastgrenzen. Kein produktiver Schalter.

T3 Independent Acceptance: F1–F6 und relevante H-Gates bleiben zwingend, separate Rechts-/Verwahrungs-/Marktfreigabe und finanzierter Betrieb, tatsächliche unabhängige Validatoren, externes Security Review, unabhängige Quote-/LP-/Liability-Zertifizierung, beobachtete Nutzungs- und Markttiefekriterien, genehmigte 1–2-Mio.-Pilottranche. Keine reale Annahme von Klasse-3-Beiträgen vor qualifizierter Rechtsprüfung. 7%-Anspruch ist wirtschaftliche Gegenleistung; Einstufung als Finanzinstrument nicht pauschal behaupten oder ausschließen. Keine feste Rendite, kein Kapitalwert, keine Preis-/TVL-Garantie. Nicht aus dem Spotwert des Vaults persönliche Ausgaben finanzieren. Externe Kostenschätzungen und Community-Prognosen sind keine verifizierten Angebote oder Zusagen.

**Abnahme und Reihenfolge:** Variante A als Entwicklungsrichtung bestätigt. 20k Bootstrap, 50k/100-Nutzer-Zusatzgate, 1–2 Mio. Pilot, Cap-Zählvertrag und genauer Akkumulationsbeginn sind zu normierende Kandidaten. Alle 42 L/LV-Anforderungen mit bestehenden Idee-399-/H-/F-Referenzen und Testevidenz verbinden. Kein Abhaken aufgrund dieser MD. Mainnet Foundation nicht von späterer DEX-Aktivierung abhängig machen. Produkt, Community, unabhängig finanzierter Betrieb und Rechtsfreigabe vor echtem Kapital. Kein automatischer Preishebel, keine erzwungene Reserveausschöpfung, keine Änderungen der bestehenden Geldpolitik durch diesen Nachtrag.


## 13. Produktfinanzierte Liquidität, Validator-Sicherheit und Auktionen — LV23–LV25

> [!IMPORTANT]
> Bestätigte Erweiterung der Entwicklungsplanung am 23.12.2026. **45 lokale Anforderungen: L01–L20 und LV01–LV25** (teilweise überlappend). Variante A bleibt unverändert: 5 % innerhalb der 45%-Validator-Emissionsallokation, 2,25 INPI Permanent Vault und 42,75 INPI F1 bei 100 INPI Reward. Die 7%-Contributor-Zuweisung innerhalb des Chain-Creator-Vaults bleibt separat. Keine produktive Aktivierung. Diese drei Anforderungen sind verbindlich zu berücksichtigen; Kredite und öffentliche Token-Auktionen bleiben optionale, separat freizugebende spätere Funktionen. Kein Anspruch auf deren Aktivierung. Die bisherigen 42 Anforderungen und T1–T3 bleiben erhalten.

### 13.1 LV23 — Creator-Funded Liquidity / Dual Creator Liquidity

- [ ] **LV23 — Creator-Funded Liquidity:** Produktnutzung mit realer externer Liquidität verbinden, ohne Creator-Token-Erstellung von einer verpflichtenden Investition abhängig zu machen.

Creator-Registry, Citizen-/Origin-Nachweis, Tokenfactory (Idee 400), Growth Vault und vorhandene AMM-Studien wiederverwenden. Erst die tatsächlichen SDK-Schnittstellen prüfen; keine Annahme eines bereits registrierten x/gamm oder einer produktiven Tokenfactory. Kein neues Mint-Recht für native INPI.

Zwei getrennte Poolpfade:
1. INPI/USDC-Hauptpool: Creator bringt echte, final verfügbare USDC ein; Protokoll stellt genehmigtes INPI-Matching aus vorhandener Reserve. Bei 200 USDC und hypothetischem Spot 0,0005 sind dies 400.000 INPI. Beide Assets und LP-Zuweisungen atomar, gleiche geprüfte Wertanteile können je 50 % der **neu erzeugten** LP-Anteile begründen; kein Anspruch auf 50 % des gesamten bestehenden Pools. Eigentum, Lock, Gebühren, Ausstieg, Rundung und Risiken vorher vereinbaren.
2. Creator-X/INPI-Pool: benötigt tatsächlich vorhandene Creator-X-Token und separat finanzierte INPI. Die 400.000 INPI aus Pfad 1 dürfen nicht nochmals verwendet werden. Router kann später beide Pools verbinden; keine automatische Wertgleichheit oder USDC-Deckung von X. Creator-X/USDC wäre ein weiteres separat finanziertes Paar.

100 Creator mit je 200 USDC ergäben hypothetisch 20.000 USDC externe Einlage und 40 Mio. INPI Matching bei unverändertem Modellspot. Variante A benötigt für diese INPI allein etwa 3,38 aktive Modelljahre, ohne andere Zuweisungen; Genesis-Matching nur innerhalb der bestehenden Caps. LP-Quote ist kein Umsatz und keine frei verfügbare Treasury-Quote. Nur tatsächlich vereinnahmte, dem Protokoll zustehende freie Netto-Gebühren dürfen nach Abzug von Kosten und Verpflichtungen reinvestiert werden.

Reine Token-/Projekt-Erstellung ohne geförderten Handel bleibt möglich, vorbehaltlich der allgemeinen Creator-Regeln. Mindestkapital 50–500 USDC ist lediglich ein zu prüfender Pilotkandidat für geförderte Pools, keine beschlossene Zugangshürde. Begrenztes Matching pro Creator und Zeitraum, Prüfung verbundener Konten und Eigenhandel, keine automatische Förderung künstlicher Projekte, keine Verpflichtung zu neuen Contributor-Einlagen.

LV17 wird dadurch konkretisiert: Creator-Launchpad (optionale Serviceleistung), Creator-Analytics, InpImage, Inpinity City und API-/Hosting-Dienste als mögliche getrennt kalkulierte Einnahmequellen. Je Dienst vor Freigabe Zahler, konkrete Leistung, Preis, tatsächliche Zahlungswährung, Kosten, Rückerstattungen, Steuern, Nettoquote und Nutzungskennzahl erfassen. INPI-Zahlungen sind keine USDC-Einnahmen; ein späterer Tausch wäre eine eigene Markttransaktion mit Kosten und Risiken. Beispiel nur zur Kalkulation: 100 bezahlte Services à 10 USDC = 1.000 USDC Bruttoumsatz; bei 600 USDC Gesamtkosten bleiben maximal 400 USDC vor weiteren Verpflichtungen, nicht 1.000 USDC für Liquidität. Nachfrage und Kosten sind unbewiesen. Nullumsatz ist Pflicht-Stressfall.

Abnahme: getrennte Asset-/LP-Bilanzen, kein doppeltes Matching, falsche Denom/Ratio/Authority, Eigenhandel, unzureichende Reserve, Claim/Exit/Refund, Recovery, 1/100/1.000 Creator-Profile, Gebühren-Nettoquote und echte Nutzungsnachweise. Creator-Sicherheits- und Rechtsfreigaben vor realem Angebot.

### 13.2 LV24 — Validator Sustainability Backstop

- [ ] **LV24 — Validator Security Reserve:** eigenständigen, tatsächlich gedeckten Sicherheitsfonds spezifizieren und wirtschaftliche Auswirkungen der Variante A nachweisen; Darlehen nur als späterer optionaler Kandidat.

Der Permanent Liquidity Vault bleibt zweckgebundene Liquiditätsreserve, keine Kredit- oder Versicherungsdeckung. Getrennte Konten für verfügbare Quote, genehmigte Infrastrukturunterstützung, offene Verpflichtungen und mögliche spätere Darlehen. Finanzierung nur aus ausdrücklich genehmigten freien Einnahmen oder gesonderten gedeckten Budgets; keine automatische Umlenkung der anderen Rewards, keine Kundengelder, keine LP-Quote, keine neue native Emission. Kein garantierter Zuschuss oder Versicherungsschutz.

Reihenfolge: (1) Sicherheits-Floor und prospektive Pause der 5%-Abzweigung gemäß genehmigter Policy, (2) finanzierte, begrenzte Infrastrukturzuschüsse mit offengelegten Kriterien und Interessenkonflikten, (3) optionale Darlehensstudie erst nach eigener Rechts-/Sicherheits-/Governance-Freigabe. Kein Eingriff in bereits entstandene F1-Rewards oder fremde Delegatoransprüche. Eine mögliche Rückzahlung darf nur rechtlich und technisch autorisierte eigene zukünftige Betreiberansprüche betreffen; kein vorausgesetztes x/streaming-Modul, kein automatisches Darlehen aus der Liquiditätsreserve. Uptime, unabhängige Betreiber, tatsächlicher Bedarf, Slashing-Risiko, Kostenbelege, Höchstbudget und Befristung normieren; keine willkürliche automatische Sperrung einzelner Validatoren.

Modell: 42,75 INPI × 14.400 Reward-Blöcke/Tag = 615.600 INPI für das gesamte Validator-/Delegator-Set. 30 Tage, 100 gleichgewichtete Validator-Pools, Spot 0,0005: 92,34 USD je Pool, bei 10 % Kommission und ohne Eigenstake ca. 9,234 USD Betreiberkommission; bei Spot 0,0001 nur 1,8468 USD. Tatsächlicher Betreiberertrag hängt zusätzlich von Eigenstake, Gebühren, Voting Power, Teilnahme und real erzielbaren Preisen ab. Weder Kostenannahmen noch Spotwerte sind nachgewiesene Einnahmen. Bei 50 USD Modellkosten entsteht im ersten Beispiel eine Lücke von 40,766 USD; keine automatische Deckung. Die 5%-Kürzung ist keine messbare 5%-Sicherheitsreduktion. Eine Auszahlung in INPI garantiert keine Kostendeckung in Fiat.

Abnahme: 4/20/100 Betreiber, ungleiche Voting Power, Kommission/Eigenstake, Gebühren, Preissturz, Halving, Nullumsatz, gleichzeitige Unterstützungsanträge, Budgeterschöpfung, Interessenkonflikte, Ausfälle, Pause und Recovery. Keine unfinanzierte Verbindlichkeit. Darlehenssimulation separat mit Ausfall, freiwillig autorisierter Rückzahlung und Verlustgrenzen, ohne Produktionsanspruch. LV03/LV22 bleiben maßgeblich.

### 13.3 LV25 — Time-Locked Liquidity Auction (optionales P2-Labor)

- [ ] **LV25 — Sealed Batch Auction:** spätere rechtlich geprüfte Token-Verkaufsstudie mit begrenzter Tranche, gedeckten Geboten, einheitlicher nachvollziehbarer Abrechnung und Rückerstattungen; zunächst ausschließlich Testassets. Keine Verpflichtung zum späteren Verkauf.

Eine Auktion ist ein gesonderter Verkauf vorhandener INPI, keine Spende, kein normales LP-Matching und keine garantierte Kursentdeckung. Abweichung vom bisherigen reinen Matching-Modell nur nach ausdrücklicher zusätzlicher Freigabe. Verkaufsbestand und Matching-Bestand vorab trennen; dieselben INPI dürfen nicht zugleich verkauft und als Matching reserviert werden. Erlös erst nach finaler Abrechnung, Refunds, Kosten und sonstigen Verpflichtungen als freie Quote ausweisen. Keine Verwendung zum Bezahlen alter Contributor-Verbindlichkeiten aus neuen Käufergeldern. Keine zusätzliche Mint-Operation, keine Umgehung des kumulativen 15-Mrd.-Prinzipal-Caps.

Korrektur des externen Beispiels: 500.000 INPI und vollständig angenommene Gebote von 5.000/3.000/2.500 USDC ergeben 10.500 USDC / 500.000 = **0,021 USDC je INPI**, nicht 0,0021. Illustrative reine Budget-Pro-rata-Zuteilung: 238.095,238... / 142.857,142... / 119.047,619... INPI. Exakte Integer-Zuteilung in uinpi mit deterministischem Rundungsrest muss Summe 500.000 exakt einhalten. Das ist nur ein Rechenbeispiel einer vollständig angenommenen Budgetrunde, kein validierter Clearing-Algorithmus und keine Prognose. Der Beispielpreis ist 42-mal der bisherige Modellspot. Eine echte einheitliche Preisauktion braucht Mengen-/Limitpreisgebote, deterministische Clearing-/Tie-Break-/Refund-Regeln sowie Mindestbedingungen und Umgang mit Unterzeichnung. Nicht vorgeben, dass alle Gebote vollständig angenommen werden. 90-Tage-Abstand und 7-Tage-Fenster sind Testkandidaten, keine automatische Freigabe.

Preisfindung nicht mit garantierter Preisstabilität gleichsetzen; Käufer können später verkaufen, Arbitrage und indirekter AMM-Druck bleiben möglich. Ausschluss von Eigengeboten/Wash Trading, Schutz vor Front-Running, verbindliche Bieter-/Tranche-/Budgetgrenzen, abgelaufenen Geboten, Replay, falscher Quote und fehlender Deckung. Ein Auktionspreis ersetzt keinen unabhängig geprüften Matching-Preis (LV19). Kein künstlicher Preisfloor im AMM, kein Renditeversprechen und keine Nutzung als Kursstützung. Mindestannahmepreis einer später genehmigten Auktion getrennt von Marktpreisregeln. Vor jedem öffentlichen Angebot gesonderte Rechtsprüfung, insbesondere tatsächliche Rechte, MiCA/MiFID-Einordnung, Verwahrung, Handelszulassung und Angebotsvolumen; keine automatische Ausnahme durch neue Waves.

Abnahme: Nullgebote, Unter-/Überzeichnung, gleiche Grenzgebote, Rundung, Refunds, fehlende Reveal-/Settlement-Nachweise, Sybil-/Eigengebotsrisiken, niedrige Markttiefe, anschließender Verkaufsdruck, Restart und Migration. Keine echte Auktion ohne gesonderte Entscheidung.

### 13.4 Mathematisches Depth-Gate statt unbewiesener Kapitalgrenze

Für einen Constant-Product-AMM mit Gebührenfaktor a=0,997, Spot-Notional N und Quote-Reserve Q gilt out=Q*a*N/(Q+a*N). Für maximalen durchschnittlichen Gesamtabschlag d (inkl. Gebühren) folgt Q >= (1-d)*a*N/(a-(1-d)), sofern d>1-a. Bei d<=0,003 gibt es für N>0 keine endliche ausreichende Reserve. Immer auf nächste USDC-Basiseinheit aufrunden. Nur ideales Modell ohne weitere Trades, Depeg, Gas oder Routing-Kosten.

| Notional 10.000 USDC | Max. Abschlag | Mindestreserve, auf volle USDC aufgerundet |
|---|---:|---:|
| 10.000 | 10 % | 92.506 |
| 10.000 | 5 % | 201.522 |
| 10.000 | 2 % | 574.742 |
| 10.000 | 1 % | 1.410.043 |

50.000 USDC bleiben ein Zwischenziel-Kandidat, kein hinreichender Sicherheitsbeweis; bei 10.000 USDC Notional beträgt der modellierte Abschlag ca. 16,88 %, nicht 7 %. Tradegrößen und Risikolimits vor Freigabe aus realen Anforderungen ableiten. Kein willkürlicher Stopp genehmigter Benutzertransaktionen aufgrund des Protokoll-Matching-Gates.

Worst-Case Variante A: 82.782.000 INPI kumulierte Siebenjahres-Zuweisung ergäbe, falls vollständig ungebraucht gehalten, bei 0,0005 / 0,0001 / 0,00001 USDC nur 41.391 / 8.278,20 / 827,82 USDC rechnerischen Spotwert. Kein tatsächlicher USDC-Bestand, keine garantierte Veräußerbarkeit. Reines Halten ist keine gehebelte Position, sofern keine Kredit-/Derivateverbindlichkeiten bestehen. Quote-Reserve, Kosten und Verpflichtungen unabhängig davon bilanzieren.

### 13.5 Umsetzungsreihenfolge und drei bestehende Testphasen

| Reihenfolge | Aufgabe | Priorität / Abhängigkeit |
|---:|---|---|
| 1 | Foundation: F1–F6, relevante H-Gates, Protocol Freeze, native Supply-/Upgrade-/Recovery-Abnahme | P0 Mainnet |
| 2 | Variante A, getrennte Vaults, Cap- und Liability-Buchung | P0 vor jeweiliger Aktivierung |
| 3 | Atomare Matching Engine, Price/Depth Guard, Proof Passport | P0 vor Protokoll-Liquidität |
| 4 | LV23 Creator-Liquidity mit tatsächlichen Creator-/Tokenfactory-Schnittstellen | P1 nach deren Abnahme |
| 5 | LV17 echte Serviceeinnahmen / Quote Reserve | P1; off-chain Produktversuche parallel möglich |
| 6 | LV24 gedeckter Security Reserve Fund; Security-Floor bereits in 2 | P1 nach Budget-/Governance-Abnahme |
| 7 | LV25 Auktionslabor | P2, optional, zusätzliche Freigabe |
| 8 | Optionale Darlehensstudien und weitere Multi-Asset-Pools | P2, getrennte Sicherheits-/Rechtsprüfung |

T1: exakte 18/6-Integer-Modelle, getrennte LP-/Sale-/Revenue-Budgets, Depth-Golden-Vectors, siebenjährige Stresspfade inkl. Nullumsatz/Preisverfall, Validator-Kosten-/Kommission-/Eigenstake-Modell, Auktions-Clearing-/Refund-Kandidaten. Die obigen Rechenbeispiele sind Offline-Teilnachweise, keine vollständigen Tests.
T2: nur native Testassets; SDK-Schnittstellen, autorisierte Settlement-/Refund-Pfade, Supply-/Quote-/LP-/Liability-Invarianten, Recovery und tatsächlicher Upgrade-Drill. Alle bestehenden T2-Pflichten bleiben.
T3: unabhängige Betreiber- und Sicherheitsabnahme, nachgewiesene tatsächliche Einnahmen/Nutzung und gedeckte Budgets, Rechtsprüfung vor echtem Kapital, getrennte Freigabe jeder optionalen Funktion. Kein Mainnet-Foundation-Blocker allein aufgrund nicht aktivierter optionaler Auktionen/Darlehen/Creator-Pools.

KI liest Evidence, Gebühren, tatsächliche Nutzung, Validator-Kosten, Deckung, Risiken und Versionen; keine selbständige Preis-, Kredit-, Treasury-, Handels- oder Mint-Autorität. Control Center zeigt getrennt LP-Eigentum, freie Quote, gebundene Mittel, offene Verpflichtungen, Test-/Live-Profile und Proof-Vertrauensstufen. Historische Ansprüche bei jeder Migration erhalten.

**Status:** Entwicklungsplanung bestätigt, 45 Anforderungen dokumentiert, keine neue Implementierung oder wirtschaftliche Freigabe. Keine feste Rendite, keine vorhergesagte Nachfrage und keine Zusage künftiger USDC-Einnahmen. Variante A, Genesis-Waves und Contributor-Budget bleiben unverändert als genehmigungsabhängige Entwicklungskandidaten.


## 14. Adaptive Pi-Phi Liquidity Protocol — LV26–LV49

> [!IMPORTANT]
> Bestätigte Erweiterung der Entwicklungsplanung, 23.12.2026. **69 lokale Anforderungen insgesamt: L01–L20 und LV01–LV49.** 24 neue Anforderungen (LV26–LV42 aus dem letzten Review plus LV43–LV49 als zusätzliche Absicherungen), teilweise überlappend mit vorhandenen Anforderungen. Keine neuen kanonischen Ideen-IDs. Abschnitt 14 ergänzt, ersetzt aber nicht die historischen Szenarien und T1–T3. Variante A, Genesis-Waves und Contributor-Budget bleiben unverändert. Hybrid-Modus ist eine neu zu prüfende Ausnahme von der reinen proportionalen Matching-Strategie aus Abschnitt 12: keine allgemeine Freigabe zur Vault-Veräußerung, keine produktive Aktivierung. Default OFF. Keine Kursziele, kein Renditeversprechen, keine künstliche Kursstützung, keine Pflicht zur Ausgabe des Budgets.

Bestandsbasis: 3dc166335a7af1dd4cd40410a221d33425c7203e. Wiederverwenden: Monetary Keeper, vorhandene AMM-Integer-Studien, Growth Vault, Supply Guard, Proof Passports, Creator-/Security-Reserve-Plan und Economic Observatory. Keine konkurrierende AMM-/Treasury- oder AI-Konsenslogik. Vor Realisierung tatsächliche SDK- und Gebührenpfade prüfen. F1–F6 und relevante H-Gates bleiben unverändert; eine nicht aktivierte optionale Hybrid-Funktion blockiert nicht allein die sichere Mainnet-Foundation.

### 14.1 Ziel und bestätigte Modellrichtung

Alle fünf Faktoren als deterministische **Obergrenzen** vorbereiten, nicht als zugesicherte Käufervergünstigung oder automatische Preissteuerung. Protokollsubvention bestehender LP-Reserven nur nach gesonderter Rechts-/Governance-/Security-Freigabe. Kursniveau allein wählt keinen Faktor. Bei fehlender unabhängiger Bewertungsgrundlage (insbesondere neuem/dünnem Markt) bleibt Hybrid OFF.

| Modus | Faktor | Exakter ppm-Wert | Auswahlkandidat |
|---|---:|---:|---|
| Security | 0 % | 0 | Kein Hybrid oder Sicherheits-/Budgetgate nicht erfüllt |
| Pi Low | 0,3141 % | 3141 | Kleine genehmigte Pilotstufe, alle Gates erfüllt |
| Standard | 1 % | 10000 | Regulärer genehmigter Betrieb mit Budget und Markttiefe |
| Phi Growth | 1,618 % | 16180 | Nachhaltige echte Aktivität und höhere nachgewiesene Deckung |
| Pi Maximum | 3,141 % | 31410 | Nur separat genehmigte Maximalstufe bei bestandenen Stress-/LP-Gates |

Bei geringer oder hoher Bewertung, Preisverfall, Kaufboom, Depeg, Volatilität oder Verkaufsdruck zählen objektive Risikogrenzen statt gewünschtem INPI-Kurs. Die Stufen dürfen wegen tatsächlichem Budget auf eine kleinere zulässige Stufe oder 0 zurückfallen. Kein automatischer Verkauf, Buyback oder Sell-Support. Höhere Faktoren dämpfen in der Modellformel den unmittelbaren Kaufpreisimpuls geringfügig, garantieren jedoch weder ein Kursniveau noch eine positive Rendite. Sie bringen gegenüber dem normalen Kauf kein zusätzliches externes Kapital in den Pool; es werden vorhandene INPI aus dem Vault verbraucht. Freigabeentscheidung anhand Markttiefe, Deckung, Kosten und überprüfbarer Nutzung, nicht anhand eines gewünschten Preises.

### 14.2 Zero-Bonus-Settlement und Fee Accounting

Für eine vor der Transaktion fixierte Poolreserve X (uinpi) und Y (Quote-Basiseinheiten), Kaufbetrag N>0 und Faktor r in ppm: q=floor(N*r/1_000_000). Illustratives Modell mit 0,30 % Gebühr vollständig im AMM (wie bestehende liquidity_study.py):
F(n)=floor(X*n*9970/(Y*10000+n*9970)).
Normaler Referenzoutput B=F(N), AMM-Anteil A=F(N-q), Vault-Anteil V=B-A. Käufer erhält B exakt; nicht A+q/Spot. Neuer Pool X'=X-A, Y'=Y+N, Hybrid-Bucket'=Hybrid-Bucket-V. Kein zusätzliches LP-Minting im Hybrid selbst, kein Mint nativer INPI. V ist ökonomisch ein Protokolltransfer zugunsten bestehender LPs. Die zugehörigen q Quote-Basiseinheiten verbleiben im Pool, keine zweite Gutschrift an Treasury. Käuferbonus = 0. Normale Sells bleiben unverändert. X/Y beziehen sich auf dieselbe vorab geprüfte Reserve, nicht auf einen nach dem Teilswap geänderten Spot.

Reale Gebührenpolicy (z. B. 25/5 bps) separat normieren: identische vom Nutzer zu zahlende Gesamtgebühren und denselben regulären Referenzoutput als Vergleich verwenden, tatsächlich ausgezahlte Protokollgebühr aus Pool-Quote herausrechnen, keine doppelte Fee-Buchung und kein versteckter Gebührennachlass. Obige Formel ist ausdrücklich nur das 30-bps-all-in-pool-Testfixture, keine allgemeine produktive Fee-Regel. Bei unzureichendem V-Budget nur kleinere zugelassene Stufe oder regulärer AMM gemäß signiertem minOut/deadline; kein Teilsettlement.

Konservation: A+V=B; X+V=X'+B; Y'=Y+N im genannten Fixture; X'*Y'>=X*Y; sämtliche Nutzer-, Vault-, Fee- und Pool-Bankbestände müssen zur tatsächlichen Buchung passen. Aggregate native Supply und gross cap unverändert. Überflows, Nulloutput, unzulässige Denoms, fehlerhafte Pool-Invarianten und unautorisierte Auszahlungen fail-closed. Nullmodus darf nur zur normalen, ohnehin gültigen AMM-Transaktion führen, nicht Fehler der normalen Ausführung ignorieren.

Altes Bonusmodell A+q/Spot ausdrücklich verwerfen. Es ergab bei 40 Mio. INPI/20k USDC, 3,141 %, 10.000 USDC Kauf und sofortigem Verkauf im Modell +61,30 USDC (ohne Gas). Das neue B-Modell eliminiert diesen zusätzlichen Käuferbonus, beweist aber keine allgemeine Arbitrage-/MEV-Sicherheit; insbesondere LP-Eigentümer, die am Transfer profitieren, können einen wirtschaftlichen Anreiz zu künstlichen Umsätzen haben.

### 14.3 Triple Reserve Protection — 70/20/10-Kandidat

Von der tatsächlich gebuchten Permanent-Vault-Zuweisung L (2,25 INPI pro Anfangsreward) max. 20 % Hybrid-Bucket H=floor(L*20/100), 10 % separat geschütztes Matching-Budget M=floor(L*10/100), Rest R=L-H-M langfristige Reserve. Ganzzahlige Rundungsreste schützen, nie als Zusatzbudget ausgeben. Diese Aufteilung ist Entwicklungs-/Testkandidat, noch keine produktive Parameterfreigabe. Keine Rückübertragung aus R/M, Genesis-Reserve, Contributor-Claims, Validator- oder Humanity-Beständen in automatischen Hybrid. Kein Zugriff auf zukünftige Emission. Nicht verbrauchte H-Bestände dürfen ohne neue explizite Policy nicht automatisch den periodischen Ausgabecap erhöhen. Rückflüsse/Migration nicht als neue Emission oder neues Budget zählen.

| Budget | pro Anfangsblock INPI | pro Modelljahr INPI |
|---|---:|---:|
| Langfristig 70 % | 1,575 | 8.278.200 |
| Hybrid maximal 20 % | 0,45 | 2.365.200 |
| Matching 10 % | 0,225 | 1.182.600 |
| Gesamt | 2,25 | 11.826.000 |

Bei 6 s Zielintervall: Hybrid-Zuweisung 270 INPI/Stunde, 6.480/Tag, 194.400/30 Tage. Tatsächlich finanzierte Zuweisung und separat genehmigter Ausgabecap entscheiden, nicht eine Uhr-/Jahresprognose. Keine Garantie täglicher Emission oder automatischer Ausschöpfung. Halving und Cap-Teilreward über tatsächlichen L-Wert berücksichtigen. Konservatives Kaufvolumen bei 0,0005 USDC konstantem Spot und vollem 20%-Jahresbudget, mit V<=q/Spot als grober Obergrenze im Modell: Pi Low ca. 376.504, Standard 118.260, Phi Growth 73.090, Pi Maximum 37.650 USDC/Jahr. Bei Preisrückgang um 90 % sind diese Grenzen ein Zehntel. Kein garantiertes Handelsvolumen, kein erzwungener Umsatzzielwert. Ohne ausreichend finanzierte und genehmigte H-Entnahme kann normaler Handel weiterlaufen.

### 14.4 Rechen-Teilnachweis aller fünf Stufen

23.12.2026, 18/6-Basiseinheiten, JavaScript BigInt, Ausgang X=40.000.000 INPI, Y=20.000 USDC. Exakt 15 Beispielkäufe (100 / 1.000 / 10.000 USDC × 5 Faktoren) plus jeweiliger unmittelbarer normaler Rückverkauf der erhaltenen INPI. Für alle 15 wurden A+V=B, INPI-Konservation, nicht fallendes Produkt und Rückverkaufserlös <= Kaufbetrag geprüft. Keine echten Trades, kein Repository-Testlauf, keine Aussage über zusammengesetzte oder adversariale Strategien. 100-USDC-Ausgabe, auf zwei Dezimalstellen gerundet:

| Faktor | AMM-INPI | Vault-INPI | Käufer-INPI | Rückverkauf USDC |
|---:|---:|---:|---:|---:|
| 0 % | 198.410,92 | 0 | 198.410,92 | 99,403862 |
| 0,3141 % | 197.790,79 | 620,13 | 198.410,92 | 99,402321 |
| 1 % | 196.436,56 | 1.974,37 | 198.410,92 | 99,398956 |
| 1,618 % | 195.216,30 | 3.194,62 | 198.410,92 | 99,395924 |
| 3,141 % | 192.208,78 | 6.202,14 | 198.410,92 | 99,388452 |

Bei 10.000 USDC Kauf: B=13.306.639,9733 INPI für alle Stufen; V bei 3,141 % = 281.865,1813 INPI, Rückverkauf 9.890,217757 USDC. Diese großen Modelltrades sind **keine** zulässigen Pilottransaktionen: per-TX-/Perioden-/Depth-Caps und echte Deckung wurden für die isolierte Formel nicht angewandt. Abgeleitete Integer-Reproduktion (aus dieser Spezifikation, unabhängig in Go/Python als Test zu implementieren):

```python
I,Q=10**18,10**6
X,Y=40_000_000*I,20_000*Q
def out(x,y,n):
    return x*n*9970//(y*10000+n*9970)
for n in (100,1000,10000):
    N=n*Q
    for r in (0,3141,10000,16180,31410):
        q=N*r//1_000_000
        B,A=out(X,Y,N),out(X,Y,N-q)
        V=B-A
        xx,yy=X-A,Y+N
        back=out(yy,xx,B)
        assert A+V==B and X+V==xx+B
        assert xx*yy>=X*Y and 0<=back<=N
        print(n,r,A,V,B,back)
```

Die 15 Vektoren sind Teilnachweis für diese isolierte Formel, keine native Settlement- oder vollständige T1-Abnahme.

### 14.5 Die 24 neuen Anforderungen mit Abnahmekriterien

#### Hybrid-Grundarchitektur LV26–LV32

- [ ] **LV26 — Hybrid Buy Router:** nur autorisierter INPI-Kauf, B/A/V nach 14.2 aus identischer Vorzustandsreferenz; Quote komplett gemäß Fee-Regel buchen; 0-Modus entspricht normalem Swap. Abnahme: 15 Integer-Golden-Vectors, Null-/Grenzbeträge, falscher Denom, MinOut, nicht freigegebene Pools.
- [ ] **LV27 — Dynamic Reserve Protection:** Vault-Bucket und periodenbezogenes Restbudget vor Ausführung prüfen; deterministisch kleinere Stufe oder 0 bei fehlender Deckung. Abnahme: leerer Vault, Rest von 1 uinpi, Halving, parallel angefragte Entnahmen; nie fremde Buckets belasten.
- [ ] **LV28 — Buy-Only Injection:** keine spiegelbildliche Sell-Subvention, kein automatisch finanzierter Buyback und kein Kursziel. Abnahme: Sell/Transfer/Multihop können keine Hybrid-Auszahlung über falschen Pfad auslösen; reguläre gültige Sells bleiben möglich.
- [ ] **LV29 — Anti-Arbitrage Guard:** alte Bonusformel sperren; Angriffsmodell umfasst wiederholte Schleifen, MEV, koordinierte LP-/Trader-Positionen, künstlichen Umsatz und Sybil. Abnahme: sequenzielle und adversariale Tests, nicht nur einzelner Rückswap; keine identitätsbasierte Sicherheit behaupten.
- [ ] **LV30 — Atomic Settlement:** normale Referenz, reduzierte AMM-Auszahlung, V, Quote, Gebühren, LP-State und Budgetverbrauch in genau einer atomaren SDK-Transaktion; Fehler rollt alles zurück. Abnahme: Fehler nach jedem Schreibschritt, Replay und Restart.
- [ ] **LV31 — Annual Deployment Budget:** globaler genehmigter Hybrid-Cap in uinpi zusätzlich zu tatsächlicher Bucket-Deckung; periodenübergreifende Restregeln, kein automatisches Wiederauffüllen durch Rückkäufe. Abnahme: Cap exakt, Überschreitung um 1, Jahreswechsel, Halving, keine neu eingezahlten Teilnehmergelder zur Deckung alter Ansprüche.
- [ ] **LV32 — Hybrid Liquidity Observatory:** lesende Messung von V, LP-Begünstigung, Preiswirkung, Quote, Verbindlichkeiten, realen Kosten und Nettoaktivität; Gegenfaktual normaler AMM, keine Handelsautorität. Abnahme: identische Inputs reproduzierbare Reports, fehlende Daten als unverifiziert.

#### Adaptive Sicherheitsarchitektur LV33–LV42

- [ ] **LV33 — Adaptive Pi-Phi Controller:** genau 0/3141/10000/16180/31410 ppm als genehmigte Obergrenzen, transparente deterministische Risikoregel und Default OFF. Abnahme: gesamte Zustandsmatrix, unbekannter Modus, Tie-Break, keine Preisziel- oder AI-Entscheidung im Konsens.
- [ ] **LV34 — Triple Reserve Protection:** 70/20/10-Integer-Aufteilung tatsächlicher L-Zuweisung mit geschütztem Rundungsrest. Abnahme: Summe=L, alle Bucket-Zugriffe rollenspezifisch, keine Reserveumgehung, Migration und Genesis getrennt.
- [ ] **LV35 — Block-Funded Deployment Limit:** nur verbuchte H-Zuflüsse, keine Kreditaufnahme gegen zukünftige Blöcke; separat genehmigtes Rolling-/Tageslimit in Reward-Ordinalen, Kalendergrenzen ausdrücklich normieren. Abnahme: fehlende Blöcke, Restart, Rücksprung, Rundung, noch nicht gebuchte Rewards.
- [ ] **LV36 — Independent Price Reference:** authentifizierte, ausreichend unabhängige und zeitlich passende Referenz, Risiko-/Depeg-/Stale-Checks. Preisreferenz ist Gate und keine Vault-Auszahlungsformel. Abnahme: manipuliertes Spot-/TWAP, fehlende unabhängige Daten, widersprüchliche Quellen; Hybrid 0 statt künstlichem Preis.
- [ ] **LV37 — Zero Bonus Arbitrage Protection:** B exakt, kein A+q/Spot, Gebührenparität, beliebige Betragsgrenzen; die Einzeltransaktion allein beweist keine Sicherheit. Abnahme: alte positive Rundtrip-Fälle regressieren, Sequenz-/LP-/Split-/MEV-Tests.
- [ ] **LV38 — Dynamic Market Depth Guard:** Depth aus realen Reserve-/Fee-/Routing-Daten und definiertem Trade-Notional, Abschnitt 13.4; 50k nur Zwischenziel. Abnahme: 0/20k/50k/100k/250k/500k/1,5M Quote, unzulässige Poolgröße und Slippage; keine Sperre normaler Nutzer-Swaps durch Hybrid-Gate.
- [ ] **LV39 — Adaptive Cooldown & Hysteresis:** Stufenerhöhung nur nach mehreren vorher festgelegten abgeschlossenen Beobachtungsfenstern und autorisierter Policy; sichere Absenkung sofort. Abnahme: Schwellenflattern, Einzeltrade-Manipulation, Replay, Restart; keine automatische Erhöhung aus bloßem Preisboom.
- [ ] **LV40 — Liquidity Ownership Protection:** V-Begünstigte, vorhandene LP-Positionen, wirtschaftliche Zuwendung und Lock-Rechte prüfen und offenlegen. Abnahme: private/protokolleigene LP-Anteile, kurzfristiger LP-Ein-/Ausstieg, gemeinsamer Trader/LP, Umverteilung ohne Zustimmung ausgeschlossen; Pilot nur bei genehmigter Eigentümerstruktur.
- [ ] **LV41 — Real Revenue Liquidity Growth:** LV17/LV23 echte freie Nettoquote über getrenntes LP-Matching, keine doppelte Zählung des Hybrid-Quote-Zuflusses oder AMM-Gebühren. Abnahme: Nullumsatz, Kosten/Refund/Steuern, tatsächliche Quote-Denom und unabhängige Bank-Reconciliation.
- [ ] **LV42 — Continuous Economic Stress Laboratory:** siebenjährige Baseline und fünf Faktoren plus adaptive Policy unter identischen Annahmen; Preisverfall 50/90/99 %, keine weiteren Contributors, Kauf-/Verkaufswellen, LP-Exit, Depeg, Halving, Validator-Ausfall. AI off-chain, keine automatische Transaktion. Abnahme: Vergleich zu 0-Modus, gebundene INPI, tatsächliche Quote und Risiken getrennt, kein Score aus bloßer Tokenbewertung.

#### Sieben zusätzliche Verbesserungen LV43–LV49

- [ ] **LV43 — Exact Fee & Rounding Parity:** versionierter Integer-Vertrag für uinpi/Quote, ppm, Referenzoutput, Floor/Ceil, 30-bps-Studie und separat mögliche LP-/Protokoll-Fee-Aufteilung; keine Gebührenumgehung durch Hybrid oder Teilung. Abnahme: Cross-language Go/Python-Vektoren inklusive Dust, uint-Grenzen, minOut und jeder Fee-Policy; Bank-/Pool-Fee-Bilanz exakt.
- [ ] **LV44 — Global Block & Route Budget:** gemeinsamer Budget-State-Owner über alle Pools, TXs, Router und autorisierten Caller; per-TX/per-Block/rolling Cap zusätzlich zum Bucket- und Jahrescap. Transaktionssplitting darf aggregierten Cap nicht umgehen. Abnahme: viele kleine Trades, mehrere Routen/Denoms, konkurrierende Transaktionen, Restart, Grenzwerte; keine Annahme identischer AMM-Preise bei unterschiedlicher Trade-Sequenz.
- [ ] **LV45 — Signed Quote & User Protection:** signierte Nutzerbedingungen minOut, deadline, Pool/Denom, Fee-Version und erlaubte Fallback-Semantik; Vorschau kennzeichnet mögliche Stufe, Vault-Anteil und unveränderten Referenzoutput. Keine Zusage einer bestimmten Stufe oder Preisgarantie. Abnahme: Front-Run, stale quote, Parameterwechsel, ungültiger Fallback; atomar ablehnen wenn Nutzerbedingungen nicht mehr erfüllt.
- [ ] **LV46 — LP Benefit Firewall / Pilot Isolation:** V ist Zuwendung an vorhandene LPs ohne neue LP-Anteile; kein unkontrolliertes Geschenk an private oder kurzfristig eingestiegene LPs. Bevorzugter Testkandidat zunächst eigener explizit genehmigter Pool mit ausschließlich gesperrter Protokoll-LP-Position; wenn Eigentumsmodell geändert oder private LP zugelassen werden, vor Hybrid-Aktivierung separaten Benefit-/JIT-/Interessenkonflikt-Test und ausdrückliche Freigabe verlangen. Normalen Pool und legitime LP-Entnahmen nicht willkürlich blockieren. Abnahme: Käufer besitzt LP, Einlage direkt vor Trade, Auszahlung direkt danach, verbundene Konten, Gebühren und LP-Ansprüche; Hybrid OFF bei nicht beherrschbarem Anreiz.
- [ ] **LV47 — Authenticated Asset & Route Boundary:** ausschließlich explizit genehmigte INPI/Quote-Denoms und Pool-IDs, finaler externer IBC-Quote-Bestand, kein Hybrid für unvollständige Cross-Chain-Transfers, unautorisierte Creator-Pools oder Mehrfach-Hop-Reentrancy. Native Bank ist Guthabenwahrheit, AMM besitzt Reserve-/LP-State, Monetary besitzt Ausgabe, Hybrid besitzt ausschließlich autorisiertes Bucket-Budget. Abnahme: gefälschter USDC-Denom, IBC-Timeout/Refund, Routing-Schleife, doppelte Belastung, Reentrancy und Quote-/Supply-Reconciliation.
- [ ] **LV48 — Versioned Governance & Emergency Policy:** kanonischer Parameterhash, Freigabehöhe, Gültigkeitsfenster, getrennte Aktivierungs-/Pause-Rechte; neue Stufe/Cap erst nach unabhängiger Abnahme und genehmigtem Upgrade/Policy-Verfahren. Notfallrecht kann nur neue Hybrid-Ausgaben stoppen, keine Preise erzwingen, Guthaben konfiszieren oder alte Ansprüche löschen. Abnahme: falscher Autoritätspin, alte Policy, Replay, zeitversetzte Aktivierung, Pause mit laufenden normal gültigen Swaps, Wiederherstellung.
- [ ] **LV49 — Independent Economic Evidence & Release Gates:** reproduzierbare Golden-Vectors, Szenario-Manifeste mit Input-/Code-/Policy-Hash, adversariale Sequenzen, gemessene Cap- und Konservations-Invarianten, Vor-/Nach-State-Proofs und externe Reviewer. Jede Abnahme pro LV-ID mit Commit/Test/CI/Reviewer; keine gemittelten Scores als Ersatz für Pflichtgates. Abnahme: unabhängige Go-/Python-Rechnung, tatsächlicher SDK-Test mit Restart/Upgrade, vollständige negative Testmatrix, unabhängiger Audit und Rechtsprüfung. Fehlgeschlagene oder unbewiesene Sicherheit hält Hybrid deaktiviert.

### 14.6 Testreihenfolge und Bewertungskriterien

| Paket | Reihenfolge | Mindestnachweis |
|---|---|---|
| T1.1 | LV26/LV34/LV37/LV43: Formeln, Gebühren, Buckets | Byte-exakte unabhängige Go/Python-Vektoren, Rundung, Cap, Halving |
| T1.2 | LV27–LV29/LV31/LV33/LV35–LV42/LV44–LV46 | Sieben Jahre und Langzeitbudgets, Angriffsmatrix, Nullumsatz, alle fünf Stufen vs. 0 |
| T2 | LV30/LV44–LV48: native isolierte Integration | Testassets, Atomizität, normaler AMM-Fallback, Supply-/Quote-/LP-Belege, Recovery, echter Binary-Upgrade |
| T3 | LV49 und alle relevanten L/LV-/F/H-Gates | Unabhängige technische, wirtschaftliche und rechtliche Abnahme, finanzierter Betrieb, gesonderter kleiner Pilot |

T1–T3 aus den Abschnitten 9, 12 und 13 bleiben gültig. Diese Spezifikation fügt keine vierte Roadmap hinzu. Konzeptionelle Zielwerte nach bestandener Abnahme: begrenzter 1%-Modus 88, begrenzter 3,141%-Modus 82, adaptiver Controller 95, geschütztes Budget 97, gemessene Widerstandsfähigkeit gegen definierte Stressfälle 85 (je 0–100; subjektive Planungswerte, keine erreichte Sicherheit). Eine tatsächliche Preisgarantie bleibt ausdrücklich ausgeschlossen und wird nicht auf 80+ umetikettiert. Stress-Widerstandsfähigkeit ist eine andere, messbare Kategorie: Vorab Schwellen für Reserveerhalt, Ausführungsqualität, Verlust-/Ausgabenbudget und robuste Fallbacks definieren; bei Nichterfüllung keine Aktivierung. Keine Bewertung einer Investitionsrendite. Keine künstliche Marktstabilisierung; Marktintegrität, rechtliche Prüfung (einschließlich MiCA soweit anwendbar) und transparente Offenlegung der LP-Zuwendung sind Pflicht.

**Status:** 69 Anforderungen dokumentiert, 15 isolierte Integer-/Rückverkaufsvektoren als Offline-Teilnachweis. Alle LV26–LV49 formal offen. Keine vollständige siebenjährige Hybrid-Simulation, keine unabhängigen Go/Python-Tests, keine produktive Implementierung, keine tatsächlichen Assets. Variante A bleibt bestätigte Entwicklungsrichtung; 70/20/10, konkrete Freigabeschwellen und LP-Benefit-Regeln sind zu validierende Kandidaten. Keine Live-Migration, kein Minting, kein öffentliches Angebot und keine Veränderung der laufenden Chain.


### T1.1/T1.2 — bounded hybrid study and independent annual fixtures (23.12.2026)

Development package after base 2bcae462, prior adaptive-planning CI 51358743821/51358743819 successful. Added only offline candidate files, no native keeper, SDK registration, live state or monetary parameter changes:
- `chain/scripts/hybrid_liquidity_study.py` reuses existing Pool.swap; actual validator allocation/cap split, 70/20/10 remainder, exact normal output, bounded lower-rate ladder, immutable budget, default-OFF fixture gates, minOut and public-LP exclusion.
- `chain/scripts/test_hybrid_liquidity_study.py`: allocation/rounding, missing gate, insufficient budget/window/TX limit, repeated use, public LP and invalid/slippage tests, all 20 seven-year cases. `chain/scripts/fixtures/hybrid_liquidity_vectors_v1.json` pins 15 independent JS BigInt results; `chain/offchain/monetary/hybrid_vectors_test.go` independently recomputes them.
- `chain/scripts/fixtures/hybrid_liquidity_seven_year_v1.json`: all 140 annual accounting rows, independently calculated via JS BigInt across 51,100 model-day reconciliations, cross-check Python tests added. 30 bps entirely in pool; unchanged four old demand/sell paths, 0/3141/10000/16180/31410 ppm ceilings, 6,480 INPI funded/day and daily/TX ceiling, no hybrid draws on long-term or matching reserve, Genesis waves as previous model. All model risk gates assumed true and isolated protocol LP. Not an authenticated risk controller or production policy. Annual rows report the effective rates, not just requested rates.

| Seven-year scenario | 0% quote USDC | 0.3141% | 1% | 1.618% | 3.141% |
|---|---:|---:|---:|---:|---:|
| Reference, no trades | 50,000.00 | 50,000.00 | 50,000.00 | 50,000.00 | 50,000.00 |
| Stress, no buyers | 8,134.78 | 8,134.78 | 8,134.78 | 8,134.78 | 8,134.78 |
| Middle | 70,346.69 | 70,435.47 | 70,629.02 | 70,803.04 | 71,230.41 |
| Growth | 85,721.61 | 86,174.61 | 87,164.12 | 88,056.02 | 90,240.98 |

Seven-year hybrid funded 16,556,400 INPI; deployed in middle 1% ca. 603,706, 3.141% ca. 1,915,944; growth 1% ca. 1,041,915, 3.141% ca. 3,292,141. Maximum ceiling in growth uses 1.618% six days instead due to daily limit. No hybrid spends in reference/no-buy stress. No additional exogenous quote compared with baseline; higher residual USDC reflects changed trade execution and reserve path, not free income. No price guarantee, no proof of broad arbitrage/MEV safety. The isolated pilot excludes public LP but does not prove malicious real-world LP/controller behavior. Model assumes active A from day 1, full daily issuance, no further costs, no independent quote/price gates. Not a forecast. Full adaptive hysteresis, depeg, low-price/MEV/sequential adversarial cases, split fee policy, globally shared persistent budgets, independent operators and T2/T3 remain open. No formal L/LV/F/H gate closure. CI for new files to be checked.

Reproduce from repository root:
```bash
python3 -B -m unittest discover -s chain/scripts -p 'test_hybrid_liquidity_study.py' -v
python3 -B chain/scripts/hybrid_liquidity_study.py
(cd chain && GOMAXPROCS=2 go test -mod=readonly ./offchain/monetary -run '^TestHybridLiquidityReferenceVectors$' -count=1)
```


### T1.3–T1.5 — bounded risk windows and adversarial regression candidate (23.12.2026)

Base f4346cd. Previous package 3a847f2 repository-checks 51393694940 and go-ci 51393694829 completed successfully. Important coverage correction: the previous Python CI used explicit test filenames and did **not** invoke test_hybrid_liquidity_study.py; Go monetary package ran successfully. Existing .github/workflows/ci.yml now explicitly discovers test_hybrid_liquidity*.py; new run must confirm both Python suites including all 140 year fixtures.

Three related offline improvements (no SDK wiring):
1. `chain/scripts/hybrid_liquidity_policy.py` adds deterministic candidate policy: 100 reward-ordinal observation windows; one upward rung per 3 contiguous qualifying windows, immediate downgrade on lower ceiling, 0 on gaps, stale windows, unverified data, depeg or missing activity/ownership flags. Replay rejected. Illustrative quote floors 20k/50k/100k/250k USDC; max deviation/volatility 100/75/50/25 bps respectively, max depeg 50 bps; exact idealized depth test <=10% execution discount including 30 bps fee at explicit notional. Current route quote/depth checked again before settlement. Thresholds not approved; fixture booleans/measurements not authenticated. No target-price control, autonomous trading or price guarantee.
2. GlobalBudget candidate carries shared balance, block/window/TX ceilings across sequential calls and returns debited immutable state. No budget charge when normal fallback. Actual allocation uses existing reward split helper, half reward and cap-tail cases. This is a caller-carried in-memory state, not persistent atomic multi-route consensus, authenticated accrual or proof against replay of copied budget state. Next native design must bind policy, observation, route identity, ordinal and budget owner and reject stale/duplicate state; no arbitrary caller reset.
3. `chain/scripts/test_hybrid_liquidity_policy.py` tests all five tiers, expiry/replay/gap, depeg, depth and stale quote, safety downshift and recovery, shared budget, 64 split buys, public LP entry/exit, 50/90/99% modeled price decline at fixed initial INPI reserve, halving/cap tail, and 640 repeated round trips (5 ceilings x 4 amounts x 32, each amount path independently starts with 100k INPI budget and per-trade cap 6480 INPI). A separate JS BigInt calculation executed these 640 round trips and reconciled all balances; none individually profitable. Nevertheless repeated trades still spend subsidy, so absence of round-trip profit is **not** protection against griefing. Aggregate across four independent paths per ceiling: 0% 0 INPI deployed; 0.3141% ~116,562; 1% ~160,359; 1.618% ~197,283; 3.141% ~198,475. At 3.141% aggregate round-trip quote cost ~1498.13 USDC; not a single pool/account trajectory or gain prediction. No inference of attacker identity or guaranteed safety. Real MEV, external markets, public LP economics, authenticated risk observations and signed user conditions still open.

Previous 20 seven-year cases remain unchanged; they are ceiling comparisons under assumed true gates, not this new controller's seven-year simulation. Next: verify current CI, independent adversarial fixture expansion, integrate controller into dynamic multi-year scenarios with explicit risk inputs and actual reward ordinals, fee-split parity and persistent owner/epoch budget review. No formal L/LV/F/H closure, no live changes or financial authorization. All 69 requirements retained.


### T1.6–T1.8 — adaptive scenarios, fee parity and pinned local journal (23.12.2026)

Base 4914d41; parallel main updates preserved (including 2f51d8e). All 69 requirements retained. Prior T1.3–T1.5 CI runs 51421204661/51421204656 still queued at inspection; no new Python test result claimed.

1. Existing `hybrid_liquidity_study.py` accepts an optional deterministic offline scenario selector, leaving all 140 fixed-ceiling fixtures unchanged. `hybrid_liquidity_adaptive.py` uses existing Controller with 100-reward-ordinal windows, three confirmations per upward rung, current depth and 20k/50k/100k/250k quote floors, and compares clean synthetic fixture, repeated 30-day 100-bps depeg shocks and entirely unverified evidence. 12 seven-year paths, 84 annual rows, 30,660 daily balance reconciliations independently computed in JS BigInt; Python regression pins terminal quote, subsidy and tier counts for middle/growth. **Important limitation:** daily pre-trade boundary snapshot (including any scheduled wave), absolute daily spot-change proxy and repeated synthetic observations over 144 windows are intentionally optimistic simplifications, not independently measured intraday data or proof of time-accurate hysteresis. Activity flag assumes modeled buys, not Sybil-resistant usage. No claim of actual oracle evidence. Daily funding remains 6480 INPI, full initial emission assumed, no halving inside seven years. Earlier 20 paths are still fixed-ceiling studies.

| Scenario | Unverified / normal quote USDC | Clean adaptive quote USDC | Depeg-shock adaptive quote USDC | Clean / shock hybrid deployed INPI |
|---|---:|---:|---:|---:|
| Reference | 50,000.00 | 50,000.00 | 50,000.00 | 0 / 0 |
| Stress, no buys | 8,134.78 | 8,134.78 | 8,134.78 | 0 / 0 |
| Middle | 70,346.69 | 70,483.73 | 70,479.28 | 350,462.36 / 340,075.32 |
| Growth | 85,721.61 | 86,892.56 | 86,855.09 | 802,882.13 / 779,727.56 |

Middle clean counts 1/1253/1301/0/0 and growth clean 1/404/2150/0/0 for 0/3141/10000/16180/31410 ppm; shocks 91/1193/1271/0/0 and 91/374/2090/0/0. Higher rungs not reached under model conditions. No extra external capital from hybrid; differences depend on price path and existing sales assumptions. Unverified mode equals normal model. Not a forecast, price guarantee or approved real parameter.

2. `hybrid_liquidity_fees.py`: independent 30-bps fee fixture with protocol share 0/5/30 bps for boundary tests; candidate 25 LP + 5 protocol bps. Protocol fee=floor(full input*protocol bps/10000), pricing uses 30 bps unchanged, LP retains remaining fees and dust; normal and hybrid buyer output equal, fees charged once on full input; quote protocol fee on buy, INPI fee on sell, separate from free revenue. Exact reserve and native/quote accounting, no sell subsidy, no public-LP hybrid, minOut validation. Fee model is separate from previous scenario and journal (30 bps all-in-pool), not a silent replacement. New regression tests cover fee modes, rounding/dust, parity with old zero-protocol-fee fixture, round trips, LP and invalid inputs. Independent actual fee path in SDK, route/MEV and revenue allocation not yet implemented.

3. `hybrid_liquidity_ledger.py`: bounded SQLite rehearsal for up to 4 fixture pools, 256 commands, one fixed ordinal and policy, a single shared budget; versioned genesis includes exact policy constants, route states and caps. Fresh-only init, BEGIN IMMEDIATE, expected previous head, duplicate operation rejection, canonical receipt chain, replay of every settlement, external genesis/head pins and read-only recovery. Failed operation does not append. Regression includes two routes, stale/duplicate head, failed slippage, unknown route, fresh-file reuse, rollback of older database, modified receipt and wrong genesis pin. No funding/rollover API, no signatures, no actual custody, no real consensus, no durable native state owner; external pins must actually be retained independently. A crash after commit but before external pin retention is not solved by this fixture. Journal uses existing all-in-pool settlement, not the new split-fee study. No unauthenticated live inputs.

`test_hybrid_liquidity_integration.py` is discovered by existing CI wildcard. New code and independent JS model saved; Python tests, actual SQLite regressions and full CI not yet confirmed. T1.6–T1.8 partial implementation, not formal acceptance; next verify/fix CI, integrate split-fee + dynamic scenario + journal under one versioned test profile, exact reward/period rollover and externally pinned observation/route evidence, independent MEV/LP economics and SDK boundary. No live migration, monetary change, new mint or F/H/L/LV closure.

Reproduce:
```bash
python3 -B -m unittest discover -s chain/scripts -p 'test_hybrid_liquidity*.py' -v
python3 -B chain/scripts/hybrid_liquidity_adaptive.py
```


### T1.9–T1.11 — unified profile, reward ordinals and pinned observation evidence (23.12.2026)

Base 20ba1df, concurrent main updates preserved. All 69 requirements retained. Prior CI 51422607493/51422607555 still queued at inspection; no test-run success asserted for this package.

1. `chain/scripts/hybrid_liquidity_rewards.py` projects the actual existing row-boundary candidate using native_row_economy and economy_distribution.split. Variant A is taken from each actual validator split (including upstream rounding) before aggregation, with capped cumulative protocol principal and protected 70/20/10 remainder. The 100M genesis principal is counted against the proposed 15B ceiling; a configurable smaller allocation-cap remainder is an offline stress input only. Grouped epoch calculation includes partial gross-cap reward, zero reward and allocation-cap tail. No additional emission. `delta(first,last)` derives inclusive ordinal-range funding, not proof of actual chain issuance. Independent Python arithmetic executed outside repository confirms the following rounded model quantities and five small allocation-cap conservation cases.

| Model years | Gross supply INPI incl. genesis | Permanent A allocations INPI excl. genesis | Hybrid 20% allocations INPI |
|---:|---:|---:|---:|
| 7 | 3,779,200,000 | 82,782,000 | 16,556,400 |
| 20 | 10,612,000,000 | 236,520,000 | 47,304,000 |
| 95 | 50,032,000,000 | 1,123,470,000 | 224,694,000 |
| 250 | 82,884,345,900 | 1,862,647,782.75 | 372,529,556.55 |
| 1,000 | 99,895,105,518.65 | 2,245,389,874.17 | 449,077,974.83 |
| 10,000 | 99,966,970,080.30 | 2,247,006,826.81 | 449,401,365.36 |

These are cumulative allocations, not current balances or reachable liquidity. At first boundary ordinal 499343716 the hybrid accrual remains 0.45 INPI; next ordinal 499343717 accrues 0.225 INPI. Exact amounts are retained in base units by the candidate, not rounded display values.

2. `hybrid_liquidity_profile.py` defines a unified v2 test profile reusing existing Controller, fee-split settlement, reward projection and existing SQLite journal. Genesis config pins policy version, parameters, initial pools (aggregate INPI within 100M fixture cap), route-specific observation manifests and the exact reserve/LP snapshots. Observation must match completed ordinal and route state, controller remains route-specific; stale/replay/unknown evidence cannot raise subsidy. Current reserve depth and public-LP exclusion are checked. Observation pin is hash integrity/explicit selection, not an authenticated independent oracle or cryptographic proof of economic measurements. It is the externally pinned fixture manifest, not an arbitrary untrusted price claim. Real signatures, source trust, chain proofs and contemporaneous price deviation checks remain open.

3. Existing `hybrid_liquidity_ledger.py` supports both V1 and V2 without replacing V1 format. V2 advances monotonically over projected reward ordinals, resets block, day (14,400 ordinals) and model-year (5,256,000 ordinals) spent counters only on forward boundaries, carries the funded balance but cannot spend beyond the actual current block/day/year allocation or per-TX cap. The current-block ceiling of 0.45 INPI initially, 0.225 after first halving, is a deliberately conservative new test candidate (not a production-approved limit); unlike earlier daily-batch studies it may force ordinary AMM execution even with a large accumulated balance. Projected post-reward availability is a fixture convention; actual SDK transaction/reward ordering must be separately reviewed. The shared budget and separate cumulative INPI/quote fees replay with all route states. This bounded local simulation has no actual wallet funding, real signing or SDK mint. Protocol quote fee candidate 5 bps on full input; same 30-bps normal reference, no buyer bonus, no sell subsidy. No automatic fee reinvestment. No epoch reset of cumulative allocation principal.

`test_hybrid_liquidity_profile.py` adds regressions for exact halving and cap-tail rewards, cumulative conservation against existing native projection at six horizons, profile observation pin and snapshot mismatch, two routes, small hybrid buy, normal fallback, protocol fee assets, replay rejection, day/year rollover and recovery across halving. Existing CI wildcard picks up the suite. Repository test execution and actual SQLite recovery acceptance not yet confirmed; independent arithmetic above is a separate partial check. Current V2 uses preapproved fixture evidence and ordinal projection, not real bank reward receipts or authenticated markets. Earlier 12 adaptive paths remain a distinct daily synthetic study; no new seven-year V2 settlement result claimed. Next verify CI and reconcile any errors, then connect a versioned per-block/period budget to actual reward receipt/SDK boundaries in isolated testassets, signed evidence admission and independent price-reference review, before any T2 production-readiness claim. No formal L/LV/F/H closure, no live changes or financial authorization.


### T1.12 / T2.1–T2.2 — CI evidence, read-only SDK reward review and signed observations (23.12.2026)

Base 26d26c3; existing 69 L/LV requirements preserved. CI coverage verified: repository-checks run 51421204661 success at b900065, job 158889990491 explicitly executed all 16 hybrid Python tests (including 140 annual fixtures and risk policy regressions). This does not certify later unified profile or journal code. Go run 51421204656 was in progress at initial inspection; newer runs 51422607493/51422607555 and 51423997333/51423997357 were queued. No claim of full T1 closure.

**Read-only native boundary (T2.1 candidate):** `chain/x/monetary/keeper/liquidity_reward_review.go` reuses VerifyBlockSettlement, current SDK monetary state and prior row projection to derive issued units and the actual scheduled validator allocation for the completed ordinal. Hypothetical A and 70/20/10 split uses the explicit remaining allocation-cap input (0..14.9B INPI, excluding original 100M principal). This input is not authenticated state. Returned CandidateHybrid is NOT funded vault assets. Existing issuance/burn/bank checks, validator account permissions, mint path and app registration remain unchanged. No writes or new Msg. Fixture-bank SDK regressions added for full and partial gross-cap reward, zero reward, allocation-cap tail, foreign chain, wrong height, invalid capacity, altered supply and unchanged balances/state. These new keeper tests await CI; no actual native liquidity settlement or real bank transfer was attempted.

**Signed evidence (T2.2 candidate):** `chain/offchain/monetary/liquidity_observation.go` verifies domain-separated Ed25519 signatures on a typed observation. Sorted unique 3–8-key roster, minimum ceil(2N/3) quorum as a review candidate, independent roster hash and expected chain/genesis/policy/pool/denom/window/snapshot context, explicit signed roster hash, evidence hash, reserve/notional integer strings and risk fields. Verification rejects duplicate/unknown signatures, weak quorum, altered body, wrong pin or context. Signer independence, price truth, reserve membership, actual oracle data, persistent admission cursor and rotation are not established by signatures alone. No automatic spend authority. Local Go 1.23.2 executed the exact two Git blobs b5c55d748447b6b03f71721c22be07f870e0fe87 and 7c9deabbd92f5e84200f0f2b87b4f0f03e462bb8 (hash-object equality); TestLiquidityObservationSignatures PASS, including 14 changed-body cases and six additional negative checks. Synthetic deterministic test keys only. Full repository uses its own pinned toolchain and remains independently subject to CI.

**Independent arithmetic recheck and usability blocker:** local Python exact arithmetic executed for all six horizons (7/20/95/250/1000/10000 years), first halving and five small allocation-cap cases. Confirms prior cumulative 10000-year A=2247006826806737786590621914 uinpi, hybrid=449401365361347546932283428 uinpi; first ordinal and 499343716 each 0.45 INPI, 499343717 0.225 INPI. Under unified V2 current-block ceiling, start pool 40M INPI / 20k quote, exhaustive micro-USDC scan from 1 through first over-limit for each rate yields first failing inputs (quote base units) 71952 / 22600 / 13968 / 7196 for 0.3141/1/1.618/3.141%. Last contiguous input before first violation approximately 0.071951 / 0.022599 / 0.013967 / 0.007195 USDC; minimum redirected quote and integer rounding also matter. Not a global maximum at arbitrary large trade sizes or proof of policy eligibility. Higher tiers currently fail start-pool depth policy anyway. This demonstrates that current-block-only accrual is useful as a strict regression fixture, but too restrictive for typical trades. Keep existing V2 profile unchanged. Next investigate a separately capped accrued-budget token-bucket candidate with strictly funded balance, deterministic refill from actual reward receipts, explicit maximum burst, day/year aggregate caps, no borrowing or cap reset, and tests for 100/1000 USDC buys, period rollover, repeated orders and fee/LP economics. No unapproved parameter change.

**Next dependencies:** complete current CI and fix actual failures; native isolated persistent receipt/state-owner with actual bank-backed funding (not projection credit), canonical observation byte vectors/strict decoder and independent signed state/price proof verification with persistent route/window admission and replay rejection; evaluate practical burst caps and preserve 0-mode and normal minOut. All L/LV/F/H gates remain open where unproven, no live migration, monetary change, additional issuance or economic activation.


### T2.3–T2.5 — funded burst candidate and isolated SDK recovery fixtures (23.12.2026)

Base 1d915f1. Last confirmed repository-checks 51421204661 (16 hybrid Python tests); newer CI for unified profile/journal, native reward review and signature code still pending at inspection. All 69 requirements retained; no formal gate closure.

1. `chain/offchain/monetary/liquidity_budget.go` adds a pure integer accumulated-credit candidate, separate from the existing strict V2 block limit. Funding requires exactly the next reward ordinal, even for zero reward. The caller must supply actual backed funding; this pure function does not verify bank receipts. Balance = funded minus spent, credit = min(maxBurst, prior credit + new funding); excess credit stays in reserve but does not automatically replenish future credit. Spend limited by balance, credit, per-TX maximum, actual current-day and current-year accrual less prior spends. All routes need one persistent owner. Day/year reset only on ordinal boundaries (14,400/5,256,000), no new credit from reset, no future borrowing. 3,141 INPI burst is a candidate, not an approved production policy. Local Go 1.23.2: both budget tests PASS, including 7,000 exact centi-INPI refill transitions, burst exhaustion, stale/repeated/gap ordinal, zero refill, period rollover and corrupt state. The local budget source Git blob matches ba8b941bc5697c07645b3e46b4f533af714e7faf; test blob returned by connector differs from local hash, so full repository test verification remains necessary.

2. Exact Python integer calculation using start pool 40M INPI / 20k quote and full 30-bps normal reference, no buyer bonus. For 100 USDC the 0.3141% / 1% / 1.618% / 3.141% rates consume 620.127081 / 1974.365426 / 3194.621194 / 6202.140500 INPI, needing at least 1379 / 4388 / 7100 / 13783 initial reward blocks of 0.45 INPI each. For 1000 USDC: 5683.336394 / 18099.930770 / 29294.288325 / 56909.765096 INPI. The low tier needs 12630 blocks (21.05 model hours). With 3141 burst, only the first two 100-USDC arithmetic cases fit; 6480 burst can cover the 1000-USDC low-tier arithmetic case after sufficient current-period accrual. Higher tiers still fail start-pool reserve thresholds, and all other gates apply; this is not an entitlement to a trade or claim about market liquidity. A 3141 burst fills after 6980 full reward blocks (11h38m at 6s); 6480 after 14400 (24h). Existing V2 strict fixture retained, no automatic policy change. A new day limits spending to that day's actual accrual even if old balance/credit remains.

3. `chain/x/monetary/keeper/liquidity_budget_review_test.go` adds a test-only adapter using the existing monetary keeper and SDK CacheContext plus fixture bank. It derives funding from ReviewLiquidityReward, moves only candidate Hybrid from the isolated validator fixture bucket to a fixture vault, validates actual fixture deltas and supply unchanged, writes budget/cap/policy together, and tests rollback on injected failure, replay and persistent IAVL/LevelDB reopen. Capacity advances by the hypothetical full A allocation; long-term and matching transfers are NOT implemented. This is explicitly a synthetic bank, not actual BankKeeper settlement, not a production account/permission plan, not a real reward diversion. Tests await CI.

4. `chain/offchain/monetary/liquidity_observation_cursor.go` adds a pure contiguous admission cursor for the existing Ed25519 verifier; fresh route begins at ordinal 100, stable chain/genesis/policy/roster/pool/denom identity, exact next +100 window, new snapshot binding, gap/replay rejected. No rotation/resync procedure. `liquidity_observation_cursor_test.go` adds positive and negative regression cases. `chain/x/monetary/keeper/liquidity_observation_review_test.go` adds a test-only SDK store owner and persistent reopen replay cases using synthetic keys, fixed externally selected fixture context. It does not independently prove actual chain height or market values, nor update a native risk controller. Full cursor tests and SDK fixture regressions await CI. Real state membership, authentic market evidence, native policy/route ownership, actual BankKeeper funding and spend, and independent acceptance remain open.

Next: finish CI, integrate actual isolated BankKeeper transfers without new mint authority, bind reward receipt and global budget to actual native order of operations, then verify signed observation admission against authenticated current state and controller transitions. No live migration, monetary change, new mint or economic activation.


### T2.6–T2.8 — actual SDK bank rehearsal candidate, integer buy core and signed risk ladder (23.12.2026)

Base 995cddf; concurrent main work preserved. All 69 requirements retained, no formal L/LV/F/H gate closure.

**CI evidence and outstanding blocker:** b900065 repository-checks 51421204661 passed (16 hybrid Python tests). Go run 51421204656 completed with failure only in job 158889991196, step "Persistent four-slot local validator installation and restart": `open artifacts/genesis/manifest.json: no such file or directory`. The ordinary Go test suite (including app, offchain/monetary, monetary/keeper), go mod verify, vet, build and earlier native/IBC steps passed; five separate network/recovery/AI jobs passed. The old nativegenesisbuild used `filepath.Join("artifacts","genesis")`; current main already corrects this to `filepath.Join("..","artifacts","genesis")` for its chain-directory invocation. No duplicate fix or claim of successful rerun. Later complete CI is still outstanding.

**T2.6 / T2.7 — real BankKeeper test candidate:** `chain/app/native_liquidity_review_test.go` reuses the established nativeFixtureLedger in an isolated ordinary SDK app with synthetic nativefixture and liquidityquote balances, 18/6 units. Its test-only grouped emission is 14,000 hypothetical reward ordinals (not 14,000 actual finalized blocks), with the existing monetary projection and validator balance cross-check. It transfers all three variant-A buckets from the fixture validator allocation; hybrid balance 6,300 INPI after 14,000 x 0.45. No new mint permissions, no real uinpi diversion, no new Msg, no persistent/live account wiring. Real BankKeeper SendCoins calls within one SDK CacheContext settle the normal or hybrid quote payment, separate protocol fee, pool and vault output, and budget state. Checks actual input/output/account balances and both asset supplies. Tests missing user funds, minOut and injected failure after the pool transfer; original state must remain unchanged. Identical normal/low-tier buyer output, fee and funded vault debit checked. **This SDK test is authored, not yet executed/accepted** (container lacks repository SDK dependencies/network access). Post-init writes are disposable cache changes, not signed or consensus-committed swaps, and the test uses a fixed authorized fixture rate. LP shares, actual native reward-hook timing, authenticated quote denom and real user authorization remain open.

`chain/offchain/monetary/liquidity_buy.go` / `liquidity_buy_test.go` implement exact 18/6 integer buy calculation, full 30 bps reference, 5 bps protocol fee on full input, lower-tier budget fallback, no extra buyer output and nondecreasing reserve product. With 6,300 accrued INPI and 6,480 burst/per-TX ceiling, independent Python exact integer calculations pin the following low-tier cases at initial 40M INPI / 20k quote:

| Buy quote | Normal and hybrid output INPI | Hybrid vault INPI | Protocol fee quote |
|---:|---:|---:|---:|
| 100 | 198410.921556043125021766 | 620.127080987329105389 | 0.05 |
| 1000 | 1899318.950326237081487831 | 5683.336394010047066735 | 0.50 |

All five arithmetic tier candidates checked in Python at both amounts, nondecreasing product including fee extraction. At 1,000 quote, only low tier fits the 6,300 funded ceiling. Higher tiers at this initial reserve are not eligible under market-depth policy even if they fit arithmetic budget. These are isolated independent test branches, not sequential funded purchases.

**T2.8 — risk ladder candidate:** `liquidity_risk.go` / `liquidity_risk_test.go` bind the existing signed observation/cursor to a domain-separated exact reserve/LP snapshot hash. Requires the independently selected observation context and matching snapshot, validates 100-ordinal sequential windows, three confirmations per upward rung, immediate downward ceiling and zero on depeg/missing activity/unlocked LP. Effective checks window expiry, current depth and locked LP ownership. Quote floors/risk thresholds mirror Python fixture; signed observations are synthetic. Snapshot hash is NOT an authenticated Merkle/AppHash state proof, current price truth or evidence of signer independence. Caller must independently bind route identity, verify committed state, actual denom/decimals and current external gates. This is separate from the SDK buy fixture; no integrated native risk admission or signed state-proof acceptance yet.

**Executed local evidence:** local Go test run PASS for TestLiquidityBuyReview and TestLiquidityRiskReview, in a standalone standard-library package using seven byte-identical files fetched/reconstructed from current Git blobs; independently checked Git hash-object equality: liquidity_budget.go ba8b941bc5697c07645b3e46b4f533af714e7faf; liquidity_buy.go 9623f0b0b912570bdc56f29443408d33f1710dd7; liquidity_buy_test.go 9685c27570bfa53ed01418f50a881078ca33cdeb; liquidity_observation.go b5c55d748447b6b03f71721c22be07f870e0fe87; liquidity_observation_cursor.go 9d19aa147f0cb6e24fae4ebdb2966076968c3c68; liquidity_risk.go 017ca602581ed69b0396e8137436b07761f83fcd; liquidity_risk_test.go 60b611c7e24c0d249a9fe003c146603caf534483. Buy test includes 14,000 sequential budget refills and two independent purchase sizes across all five ceilings; risk test includes 12 signed windows, all rungs, stale/deep/shallow/LP/replay/snapshot/depeg cases. This is not a full repository Go or SDK test result.

Next: complete CI and investigate failures, bind actual committed bank/LP membership proofs to trusted signed successor headers, integrate signed risk admission and shared budget with isolated actual bank settlement, persist/reopen exact balances/receipt and test authorization, repeated orders and fee/LP behavior. Preserve all prior fixtures and existing single emission path. No live migration, monetary change, new mint or economic activation.


### T2.9–T2.11 — committed fixture memberships, risk-bound settlement and recovery (23.12.2026)

Base e84f655. All 69 L/LV requirements preserved. **Verified CI:** repository-checks run 51422607555, python-checks job 158894768831 executed 20 hybrid Python tests in 9.376 s, all passed, including adaptive scenarios, fee parity and V1 SQLite recovery. This is the 20ba1df revision, not the later unified V2 or SDK fixture. Its Go run 51422607493 was in progress at inspection. Newer runs including fc365bc and e84f655 remain pending. Earlier four-slot relative Genesis path fix retained; rerun not confirmed.

**T2.9:** `chain/x/monetary/liquidityproof/proof.go` provides a bounded exact three-membership verifier against a separately selected SDK AppHash: fixed fixture pool address, positive nativefixture/ liquidityquote bank balances and canonical LP metadata at native_liquidity_review/liquidity/lp/v1. Reuses SDK IAVL + simple Merkle proof runtime, exact store/key/denom, typed record identity (chain, genesis pin, policy pin, state height, reward ordinal), canonical JSON and existing LiquiditySnapshotPin. Neither arbitrary store nor arbitrary address accepted. LP metadata is a fixture record, not actual LP-token ownership or supply. Zero-balance nonmembership, real uinpi/IBC quote identity and actual LP accounting not supported. `checkpointverify --liquidity-state SUCCESSOR NETWORK HEIGHT GENESIS_HASH POLICY_HASH ORDINAL` verifies the existing signed CometBFT successor H+1 against an independently supplied block hash, then verifies three memberships under its AppHash. Strict top-level JSON, bounded inputs, invalid-argument tests. No independent anchor acquisition, live tip, price authenticity or trading authority. New CLI positive signed-header integration and SDK proof tests not yet executed.

**T2.10:** extended existing `chain/app/native_liquidity_review_test.go`, no production app registration. The synthetic reward model retains 14,000 grouped reward ordinals, 6,300 INPI Hybrid balance and transfers all three A buckets. The test generates 139 contiguous signed fixture observations from ordinal 100 through 13900, using unchanged pre-trade pool snapshot and synthetic 2-of-3 committee. These are NOT 139 actually committed historical state proofs or independent market observations. Risk controller state is stored in the same fixture store, matches configured route/chain/asset/pin, rechecks actual current BankKeeper reserve/depth and fixture locked LP metadata; buy rate derived from controller rather than hardcoded. Explicit approval remains fixture-only. Atomic actual BankKeeper transfer candidate persists one order ID and receipt with budget and bank changes; duplicate ID rejected, failed operations do not consume ID. No signed user orders, nonce authorization, external current market gate or real production permissions. Fixture genesis pin is a hash of the synthetic InitChain app-state bytes; policy pin hashes the budget policy, not the full production constitution.

**T2.11:** existing test now commits the isolated fixture via next FinalizeBlock/Commit, queries three actual SDK memberships at height 2 (root from local LastCommitID, NOT a signed consensus successor in this test), rejects swapped bank proof, altered LP value, changed root and wrong ordinal. Reuses recoveryImage/restoreImage to open a separate DB with matching commit hash, verify receipt and proofs, reject duplicate order and execute a second independent order on restored state. Second order is a local restored-state change, not separately finalized or signed. This is an authored regression candidate, not an executed SDK recovery proof. A separate local Python integer calculation was actually executed in this session using 18/6 units and sequential fee-adjusted reserves; exact second-order values pinned in the SDK test.

| Sequential buy | Buyer INPI | Vault INPI | Protocol fee quote | Remaining Hybrid INPI |
|---|---:|---:|---:|---:|
| 1000 quote | 1899318.950326237081487831 | 5683.336394010047066735 | 0.50 | 616.663605989952933265 |
| 100 quote | 180063.913764074323418338 | 562.916570631781816590 | 0.05 | 53.747035358171116675 |

Second reserve state: 37926863388874330423977156 base units / 21099450000 quote units. Both at pi-low 3141 ppm, 30-bps normal reference and 5-bps protocol fee. Python asserted product nondecrease, exact output and quote conservation, and combined subsidy plus remaining budget equals 6,300 INPI. No additional exogenous quote attributable to subsidy; no actual trades.

**Blockers/next:** complete all CI, resolve failures before new native admission scope. Local container has Go 1.23.2 but no Cosmos SDK module cache; new proof/SDK/CLI regressions not executed locally. Connect actual signed successor proof collection to observation admission at the exact completed reward ordinal, not merely post-trade proof review; verify actual LP state ownership, authenticated quote denom and independent market inputs; add signed order authorization and persistent global budget receipt owner with exact reward timing, committed second-order and independent replay. All 69 requirements remain; no formal L/LV/F/H closure, no additional mint authority or economic activation or live migration.


### T2.12–T2.14 — verified V2 CI, signed order constraints and proof-bound observation admission (23.12.2026)

Base 293fed9. Existing 69 local requirements retained, no formal L/LV/F/H closure.

**T2.12 — CI evidence:** repository-checks at fc365bc run 51423997357, python-checks job 158899513338, all 24 hybrid Python tests passed in 9.206 s, including the four unified V2 profile regressions (exact row/cap tail, long-range conservation, unified fees/replay/periods and pinned observation snapshot). Earlier Go run 51422607493 completed with the same old four-slot Genesis relative-path failure in job 158894768065; other jobs passed. The existing main correction is retained. At inspection, fc365bc Go run 51423997333 still in progress (ordinary Go build/test/vet job already at separate-process IBC stage); later SDK/proof CI queued. No claim of full green CI.

**T2.13 — detached signed order candidate:** `chain/offchain/monetary/liquidity_order.go` / `liquidity_order_test.go` bind the typed, domain-separated Ed25519 order to independently selected owner/key mapping, chain/genesis/policy/pool/denoms, exact input, minOut, maximum ppm tier, positive sequential nonce, inclusive reward-ordinal validity range (max difference 100), and explicit permission for normal AMM fallback. MaxRate=0 is an intentional normal order; positive maximum allows smaller positive tiers, zero only if fallback permitted. Receipt ID is SHA256 of canonical domain-separated order bytes. Invalid signature, wrong identity/nonce, expiry, minOut, risk context or forbidden fallback leaves next nonce unchanged. Authorization review reuses existing budget, risk and integer buy core. It does NOT implement a Cosmos account signature, a public Msg, fee-version upgrade authorization or custody. Owner/key registry and actual ordinal must be independently controlled. Fixture policy hash currently commits budget policy only, not a complete future fee/constitution version. No key enrollment/rotation API.

Extended `chain/app/native_liquidity_review_test.go`: pin test owner/key and nonce before first fixture commit, sign second 100-quote order on restored DB; outer SDK cache compares authorized calculation to actual fixture bank settlement and atomically writes nonce, order body, existing hashed receipt, bank and budget updates. Regression covers changed order input, injected late transfer failure (nonce remains 1), success (nonce 2) and replay rejection. Existing first buy remains unsigned fixture baseline. Second signed order is a discarded/local restored-state operation, not a consensus-finalized Cosmos transaction. No real wallet signatures. New SDK test authored, not executed locally.

**T2.14 — proof-bound observation admission:** `chain/x/monetary/liquidityproof/admission.go` reuses exact three-membership verifier and computes expected signed context from the independently selected state identity and proven snapshot, then calls existing risk admission (roster quorum and contiguous ordinal). On failure returns prior state. SDK regression uses restored height-2 fixture AppHash and proofs after first buy, prior synthetic ordinal 13900 cursor, exact ordinal 14000, verifies successful new observation and rejects changed root, signed wrong snapshot, wrong ordinal and repeated observation after saving cursor in a separate discarded cache. No conflation with actual historical market data: 139 preceding windows remain synthetic. The test uses retained local commit hash, NOT an actual signed successor; the existing checkpointverify command verifies the latter separately. Full end-to-end admission directly from a pinned, independently acquired signed consensus successor and real authenticated LP/quote/current market state remains open. Proof verifies committed assertion, not truth of signed market metrics or actual LP-token ownership.

**Executed independent evidence:** local Go 1.23.2 `GO111MODULE=off go test -run '^TestLiquidityOrderReview$' -count=1 -v` PASS (0.162 s package), seven exact Git blobs verified by hash-object: liquidity_order.go 974346e52afc4cc14e00975ba2b61a4c3e2a52e1, liquidity_order_test.go 139bfc2a2c6e5b097820fa23c38d949b88fa3c2e, liquidity_budget.go ba8b941bc5697c07645b3e46b4f533af714e7faf, liquidity_buy.go 9623f0b0b912570bdc56f29443408d33f1710dd7, liquidity_observation.go b5c55d748447b6b03f71721c22be07f870e0fe87, liquidity_observation_cursor.go 9d19aa147f0cb6e24fae4ebdb2966076968c3c68, liquidity_risk.go 017ca602581ed69b0396e8137436b07761f83fcd. Test exercised 13 signed-field mutations plus wrong key, replay, two expiry bounds, strict fallback, minOut and foreign risk identity; 14,000 exact funded refills and successful normal/hybrid parity. Separate local Python 18/6 integer calculation rerun and confirmed both sequential buys, nondecreasing product, base/quote conservation, final remaining budget 53747035358171116675 uinpi. This is a standalone standard-library Go test and arithmetic check, not full SDK execution; container cannot resolve github.com and has no Cosmos module cache.

**Next dependencies:** T2.15 finish pending CI, fix actual failures before enlarging native scope; T2.16 actual signed successor-to-admission integration with trusted anchor, real height/ordinal and committed state, no synthetic backfill; T2.17 consensus-committed signed SDK order, persisted nonce/receipt and restart, full policy/fee identity, explicit authorization and market/LP gates. No additional emission, live migration, active monetary change, new public trading Msg or economic activation.


### T2.15–T2.17 — relay fixture identity correction, signed-anchor admission and committed order review (23.12.2026)

Base b1de525. All 69 L/LV requirements retained. **T2.15 CI evidence:** fc365bc repository-checks 51423997357 passed all 24 hybrid Python tests. Go run 51423997333 completed with five successful independent jobs and one failure in job 158899514279, step "Verify exported relay proofs offline against fixture validator anchors": AssertionError: anchor identity. The relay verifier still hardcoded source inpinity-pyramid-1, but actual fixture producer uses nativeReleaseNetwork=inpinity-native-release-review. Corrected fixed source identity in chain/cmd/relayverify/main.go; also corrected hardcoded timeout revision 1 to clienttypes.ParseChainID(dst), matching the existing producer in native_ibc_process_transfer_test.go for both directions (destination suffix -1 versus source with no numeric suffix, revision 0). No weakening of signature, exact key/value, independent pin or proof checks. Added identity_test.go regressions for current fixed identities, rejection of obsolete source and opposite timeout revisions. Independent local Python computed distinct packet commitments for revisions 1/0 using the exact 24-byte timeout prefix and SHA256 data; not a Go/IBC test execution. New full CI rerun pending; older Genesis-path fix is retained but that later drill was not reached on this failed run.

**T2.16:** checkpointverify --liquidity-admission SUCCESSOR NETWORK HEIGHT GENESIS_HASH POLICY_HASH ORDINAL ROSTER_HASH PRIOR_RISK_HASH connects the existing canonical signed successor verifier, separately supplied block hash, exact H+1 height, three committed fixture memberships and signed risk admission. Prior risk state pin and roster pin are explicit external inputs. Domain-separated signed evidence hash additionally binds identity, successor, AppHash, previous risk hash and opaque external market evidence hash. The resulting risk state and next pin are returned read-only, not persisted or used as spend authority. Reject malformed arguments, prior-state substitution and unknown/trailing JSON; added negative CLI tests. No actual independently acquired signed consensus successor with liquidity evidence has been executed end-to-end yet. Actual historical market observations, actual LP-token ownership and authenticated quote denomination remain open. No automatic live data acquisition or signer enrollment.

**T2.17:** extended existing isolated SDK fixture to persist detached signature alongside order and receipt; after the second purchase, author test to FinalizeBlock/Commit at height 3, reopen a separate restored DB, compare new root, nonce 2, order, signature, receipt, vault balance and both pool reserve memberships. New chain/x/monetary/liquidityproof/order.go checks four exact fixture-store memberships under the supplied committed root: order, signature, receipt and latest next nonce; checks canonical JSON, expected registered key and signed identity, nonce, ordinal validity, order ID, max tier, fallback, minOut, output split and protocol fee. Latest-order scope only; does not prove historical execution, bank causality, transaction inclusion or Cosmos wallet authorization. Test rejects previous root, wrong expected nonce and changed nonce bytes, and replay after reopening. No native Msg registered. This is a detached fixture signature and direct SDK state commit regression, NOT a signed SDK transaction delivered through actual CometBFT consensus. No claim T2.17 is fully accepted. All new SDK/Go tests authored, not executed locally due to missing Cosmos dependencies; current revision CI pending.

**Executed independent arithmetic:** local Python exact 18/6 integer calculation repeated sequential low-tier 1000 and 100 quote buys, checked nondecreasing product and final funded balance, base reserve 37926863388874330423977156, quote reserve 21099450000, remaining 53747035358171116675 uinpi. This is not actual bank settlement. No additional emission or live change.

**Next dependencies:** finish CI and fix actual regressions before adding scope; collect real signed successor plus liquidity membership evidence at exact height/ordinal and test positive admission, bind full policy/fee version and trusted anchor; execute signed Cosmos SDK user transaction through isolated consensus and verify inclusion, actual bank debits, nonce/receipt membership and restart. Real LP, independent oracle/market inputs, real receipt-funded budget and external production acceptance remain open. No formal L/LV/F/H closure, no additional mint authority, no live migration or economic activation.

## 15. Creator Attractiveness / Proof of Contribution und Creator Credit (23.12.2026)

[INPI Creator Attractiveness V1](INPI_CREATOR_ATTRACTIVENESS_V1.md) ergänzt CA01–CA22 (15 optimierte Ideen plus sieben Ergänzungen). L01–L20 und LV01–LV49 bleiben vollständig erhalten: 69 bisherige lokale Anforderungen plus 22 CA = 91 gruppierte Referenzen, teilweise überlappend; keine neuen kanonischen Ideen-IDs.

Kredit frühestens nach 365 Tagen aktiver authentifizierter Projektregistrierung, separat finanziertes und genehmigtes Kreditbudget, Default OFF. Der Projektinhaber präzisiert: 7 der 13 Prozentpunkte des Blockrewards, nicht 7% von 13. Bei vollständiger Creator-Allokation und 100 INPI Reward: 6 INPI Creator, 6 INPI Tilgung, 1 INPI Liquiditätsbeitrag; bei mehreren Creatorn nur anteilig aus dem individuell gebuchten Reward C des Kreditnehmers: R=min(Restschuld,floor(6*C/13)), L=min(floor(C/13),floor(R/6)), CreatorNet=C-R-L. Andere Creator unverändert. Abzug endet bei Volltilgung, keine neue Emission, keine ungefinanzierte Vorauszahlung, keine fremden LP-/Contributor-/Validator-Bestände. L zunächst separat gedeckt verbuchen, nur mit passender Gegenreserve genehmigt in LP einsetzen; R zurück an Kredit-Principal-Bucket. 1:6 Kostenanteil entspricht bei voller Rate rund 16,67% des Principal über die Gesamtlaufzeit, kein APR; separate Rechts-/Budget-/Governance-/Sicherheitsfreigabe.

Variante A und 7% innerhalb des Chain-Creator-Vaults bleiben unverändert und getrennt. 5–10–15, PoC-Milestones, 180/365-Tage-Locks, 90-Tage-Maintenance, geschützte Portfolio-/Verlustbudgets, atomarer AMM Risk Hook, AI Shadow Mode, Emergency-Exit und Rechte Dritter siehe CA-Spezifikation §§3–5. 90/10 Creator-Risk-Kandidat überschreibt LV34 70/20/10 nicht; Budgethierarchie vor Freeze klären. Pitrone Vertical Slice zuerst. Keine wirtschaftliche Aktivierung.


### T2.18–T2.20 — isolated signed SDK consensus rehearsal and executable admission gate (23.12.2026)

Base e4dfa66. All 69 L/LV requirements preserved. **T2.18:** verified existing 24/24 hybrid Python results at fc365bc (51423997357). Newer go-ci/repository-checks including e4dfa66 runs 51438198696/51438198509 remain queued at inspection; no fresh CI success or verified IBC rerun claimed. The previous relay identity and destination-revision fixes remain intact. Do not mark the complete T1/T2 or F/H acceptance gates closed.

**T2.19–T2.20 candidate:** new build-tagged `chain/app/native_liquidity_consensus_test.go` defines a disposable ordinary SDK application with the existing isolated synthetic nativefixture/liquidityquote assets, private test store, temporary CometBFT validator/node keys, local RPC, and SDK BankKeeper. The strict native uinpi-only Genesis profile and actual monetary keeper are deliberately unchanged. No new public Msg, production app option, monetary policy, native mint authority, or live home. The test uses an ordinary SDK fixture mint for grouped synthetic rewards (14,000 model ordinals, not 14,000 consensus blocks), all three A buckets, 6,300 INPI-equivalent funded Hybrid budget, and the previous synthetic risk warmup. This does not authenticate historical risk or funding from actual native rewards.

The tagged test prepares a genuine SDK secp256k1-signed MsgSend of 1,000 synthetic quote units (1,000,000,000 six-decimal base units) to a deterministic disposable escrow address derived from the domain-separated detached order ID. A private test-only post handler, active only on successful Finalize execution, checks the exact single sender, recipient, amount and signer, reverses the temporary escrow movement inside the same SDK transaction cache and executes the existing authorized bank settlement. It persists order body, detached signature, receipt, next order nonce and a fixture transaction hash/height/index linkage. This is a fixed, preconfigured test bridge, not a general exchange handler; no arbitrary user orders, production escrow, fee governance, full policy constitution or actual LP-token implementation. The actual SDK fee is in the ordinary fixture bond denomination and distinct from the 5-bps quote protocol fee. A failed replay may still consume SDK fees/sequence, but must not consume the detached order nonce or modify quote, pool and Hybrid balances. Test includes a replay using a newly signed SDK sequence.

The candidate obtains H/H+1 commits from an actual temporary single-validator Comet node, waits through H+2 for canonical historical commits, checks the fixed validator set, header linkage, exact single transaction DataHash and result commitment, and checks the existing three pool plus four order-state memberships against the signed successor AppHash. The transaction-link record is also read from committed fixture state (not separately proven by a membership in the new offline CLI). The next signed observation binds that actual successor and the prior-risk/roster pins, market commitment and exact pool snapshot; prior 139 observations are synthetic, and the ordinal remains a model ordinal. Admission is read-only and separate from the preceding trade. A separately reopened application DB must retain the order nonce, receipt and historical pool proofs. No independent operators, independent trust root, real market oracle or actual LP-token ownership.

Existing `.github/workflows/go-ci.yml` now explicitly runs the tagged test, exports synthetic consensus evidence, invokes `checkpointverify --liquidity-admission` with expected successor/roster/prior-risk pins and `--single-tx` with expected successor, rejects modified external pins, and retains test artifacts. This is a new executable CI gate, NOT an assertion that it has passed. Its results are pending. Local Go 1.23.2 has no Cosmos module cache and no repository network access, so the tagged SDK/Comet test and offline CLI were not executed locally. New test assembly (including unsealed ordinary SDK initialization, private post-handler rollback, real RPC, proof/export and DB reopen) requires actual CI confirmation and correction of any failures before further native scope.

**Executed independent Python arithmetic:** 40M INPI / 20k quote, input 1000 quote, rate 3141 ppm, 30-bps normal output, 5-bps protocol fee: output 1899318950326237081487831, vault 5683336394010047066735, quote fee 500000, final base 38106364386067772965578904, final quote 20999500000, remaining 616663605989952933265, all exact base units. Asserted both asset conservation equations, nondecreasing reserve product and funded balance. Distinct test order hash inputs also produced distinct deterministic 20-byte fixture escrow addresses. This calculation was executed separately, not a real trade or proof of the SDK bridge.

**Next dependencies:** first obtain and fix actual pending CI results; do not extend an unaccepted consensus bridge. Verify genuine native reward-funded backing and actual LP accounting, full policy/fee identity, independently anchored state/price evidence, user authorization, exact fee/nonce semantics and adversarial rollback; separately approve production architecture and external operators/security acceptance. No live migration, monetary change, new public trading Msg, additional INPI issuance or economic activation.

**T2.18 CI configuration correction:** new workflow initially failed before launching jobs (run 51442071070, no jobs). A literal Go test regex ending in dollar-sign/apostrophe was accidentally interpreted as a replacement-string suffix while inserting the YAML, duplicating old content. Repaired in 77a2bcd by rebuilding from the exact previous 553-line workflow and inserting the intended 37 lines without replacement interpolation. Read-back proves removing the new step restores the original workflow byte-for-byte; all previous gates preserved. Corrected go-ci run 51442237800 and repository-checks 51442237827 queued at inspection. No SDK execution result yet.


### T2.21–T2.23 — budget compilation repair, funded delta review and LP/policy identity (23.12.2026)

Base b1273dd, concurrent AI work preserved. All 69 L/LV requirements retained. **T2.21 CI evidence:** repository-checks 51427202452 at 939c11f completed success; job 158910513705 explicitly passed all 24 hybrid Python tests in 13.945s. Go run 51427202529 job 158910515549 failed during regular Go test compilation: liquidity_budget_test.go:23:126 too few values in LiquidityBudgetState literal. The same run reported app, checkpointverify and x/monetary/keeper tests passing, and snapshot recovery, P2P state sync and memo-fixture jobs passed at inspection; other jobs were still in progress. This revision predates the later actual BankKeeper/consensus fixture, so does not accept them. Fixed in 0a668ac using named fields including DayFunded and DaySpent, preserving the intended rollover case. No production code change for the compiler fix. The corrected consensus CI 51442237800 and subsequent runs are still queued; IBC relay rerun and new consensus gate remain unaccepted.

**T2.22 — funded delta review candidate:** new chain/offchain/monetary/liquidity_backing.go and tests reuse the existing budget core, reconcile independently provided before/after bank balances with the completed reward's validator allocation, 5% variant A, 70/20/10 remainder, exact aggregate cap and supply conservation. Original 100M principal counted; maximum new capacity 14.9B INPI. Before is after actual reward issuance but before candidate allocation transfer; verifies validator debit equals all three credits, preexisting vault balances equal accounting records, no supply change, and monotonic ordinal including zero reward. Current narrow candidate prohibits LongTerm/Matching withdrawals. Prior persisted capacity/balances and actual authenticated receipt, correct account identities, atomic transaction and reward-hook timing MUST be supplied by a trusted future owner; function does not authenticate caller-supplied values, write chain state, mint or transfer coins. No real native validator rewards diverted. Exact examples (18 decimals): validator allocation 45 INPI -> F1 42.75, LongTerm 1.575, Hybrid 0.45, Matching 0.225. Tail of 11 base units -> LongTerm 8, Hybrid 2, Matching 1; cap exhausted. Negative cases include missing/substituted credit, supply changed by one unit, replay, gap, cap overflow and zero-reward no-credit advance.

**T2.23 — LP and policy review candidates:** ReviewLiquidityLPCoverage compares independently supplied actual LP token supply and custody balance to recorded snapshot; public shares yield false, mismatches/error yield false. Full custody alone is NOT an enforced LP lock or actual bank state proof. No LP tokens minted, ownership rights assigned or withdrawal restriction implemented. New liquidity_policy_review.go plus tests generate a canonical domain-separated policy manifest pin: chain/genesis/pool/asset/LP custody/roster/independently reviewed engine identity, budget/initial cap, 18/6 units, 30/5 bps, five ppm rates, quote floors and risk ceilings, observation windows/confirmations, aggregate periods, A/70-20-10 split, full protocol custody and enforced lock requirement. Modified fixed constants are rejected, changed permissible inputs generate a different pin. An external approved pin and actual executable semantics must be checked; old budget-only pins are preserved, no implicit upgrade. Manifest is not yet wired into native settlement or observation admission and is not a full governance constitution. No new economic parameter adopted.

**Executed local evidence:** Go 1.23.2 standalone standard-library harness, five tests passed in 0.042s package: TestLiquidityFundingReconciliation, TestLiquidityLPCoverage, TestLiquidityBudgetAccumulation (7,000 refills), TestLiquidityBudgetPeriods, TestLiquidityPolicyManifest (nine fixed-constant mutations, six input changes, asset collision). Six source/test files matched Git blob hashes exactly: liquidity_budget.go ba8b941bc5697c07645b3e46b4f533af714e7faf; liquidity_budget_test.go ea43c50afbe9c964f99e23053bedff017ceb2669; liquidity_backing.go b05a9e85f7b2ffe37bf6b95c4a01dd519838d621; liquidity_backing_test.go e59630b937db930e68d126f334a37602360db2ad; liquidity_policy_review.go c21657167d6e8a617fde2d33865c2cc2f3d37433; liquidity_policy_review_test.go 46a000664492684782d9f20791cecd9025210a67. Harness reproduced existing regex definitions, domain encoding and snapshot pin helper in a separate support.go, not the complete monetary package or SDK. The first local budget-test transcription differed by a colon in a short variable declaration; reran after copying the exact repository blob and all five tests passed. No claim of full repository Go acceptance. Latest code commit 40b5033 Go/repository runs 51444304172/51444304050 queued at inspection.

**Next dependencies:** T2.24 finish pending CI and isolate failures before expanding unaccepted consensus bridge; T2.25 connect authenticated native reward receipt, fixed bank accounts and persistent cap/funding review in a disposable actual native SDK test; T2.26 verify actual LP supply/custody membership and enforce permanent withdrawal protection, then bind explicitly approved full policy pin to orders and observation admission. The current native Genesis remains uinpi-only; no additional emission, production mint/transfer permission, live migration or economic activation. No formal L/LV/F/H gate closure.

### P5 — Micro-LP seed candidate inside LV34/LV35 (24.12.2026)

Confirmed unchanged: 5% of the actual 45% validator reward allocation; capped by remaining cumulative principal capacity; 70/20/10 buckets. User suggests 0.001% direct liquidity contribution. Working interpretation for review (not approved production parameter): 0.001% of gross block reward = 10 ppm, funded ONLY within the already allocated Hybrid bucket, not extra validator deduction, not an additional mint or cumulative principal entry. SeedIntent = min(Hybrid, floor(actual gross / 100000)), default OFF; unused amount stays in Hybrid. Initial 100 INPI: 42.75 F1, 1.575 long, 0.225 matching, 0.45 hybrid including 0.001 intent and 0.449 unreserved. At cap tail, seed is clipped by actual Hybrid. The intent does not persist or reserve funds, authorize transfers, bypass period caps, create quote assets or give away liquidity. Future settlement requires authenticated reward, same atomic bank context, unique principal accounting, protected budget, proportional real quote, risk checks and LP custody/lock. Existing policy manifest and active settlement unchanged; any enabling policy requires version/pin and approval.

At six-second uninterrupted 100-INPI rewards: 5,256,000 blocks/year × 0.001 = 5,256 INPI/year, included in 11,826,000 INPI/year Vault. With hypothetical 100M Genesis reserve and remaining gross 99.9B, ideal proportional upper bound for total Vault+Genesis is 2.34775B (15.6517% of 15B ceiling), seed within Vault at most 999,000 INPI before rounding. This cannot reach 15B from the existing allocation alone. 15B remains a ceiling/long-range aspiration, not a required mint or a guaranteed AMM reserve; separately authorized real sources and quote are necessary. No double counting credit repayments, user LP or recycling. No new L/LV IDs or gate closure.

### P6 — original capacity restoration and full vault fixture

ValidateLiquidityFundingRecovery rechecks the externally provided original principal capacity equals remaining capacity plus cumulative LongTerm, Matching and Hybrid funded (not current Hybrid balance). The expected ordinal and all three balances must match; aggregate fixture balances cannot exceed bank supply. The isolated SDK fixture now transfers the entire variant-A allocation across 70/20/10, not just Hybrid, and tests rollback, reopen, existing Monetary V1-to-V2 migration and 11-unit cap tail. The 0.001% intent is never separately counted. No live transfer, actual LP custody, or activation. CI pending.

### P9 — shared-budget micro-seed review

The optional 0.001% gross block reward candidate is only an intent inside the existing 5% validator / 70-20-10 split. ReviewFundedSeedDeposit derives the funded state from the validator transfer, checks the original allocation capacity, rejects missing approval/quote/full custody, and debits the same existing hybrid Budget.Spend. Example at 100 INPI: 0.45 hybrid funded, 0.001 consumed, 0.449 balance; total 2.25 vault allocation unchanged. Seed must use proportional quote and locked LP issuance; no automatic pairing, synthetic quote, second cap or live activation. Actual quote provenance/debits, independent reward proof and atomic global persistence remain open. No policy manifest change.

P9 follow-up: VerifySeedDepositDelta now also compares exact funded hybrid debit, actual quote source debit, pool reserve credits, unchanged base and quote supply, unchanged other vault/validator balances, and aggregate account balances against both asset supplies. Host still binds distinct accounts, independently authenticates quote/reward provenance and recomputes the plan, enforces locks, and commits globally shared state atomically. Authored negative cases cover missing/incorrect quote debit, quote-supply mutation and native-supply/validator mutation. Separate actual local Python integer arithmetic check: 3024 scenarios PASS (2000 buy/sell product and rational-output comparisons, 1000 proportional LP mint/withdraw, 24 seed/cap cases). This was independent arithmetic, not execution of Go source or SDK integration; full CI pending.

### P10 — fail-closed risk, circuit and LP rights (24.12.2026)
Observation encoding now rejects uint256 overflow before signatures/admission; risk arithmetic checks parser errors and both admission/effective share malformed-state validation. The separate review-only LiquidityCircuit latch is bound to independently expected route/policy identity; verified incident pauses protected outflows, gap or unhealthy observation resets recovery count, three complete contiguous post-trip windows and independent approval required for explicit resume. ProtectedRate additionally requires current evidence, healthy quote, approved policy, independently enforced permanent protocol LP lock, distinct account binding and actual full LP supply/custody. No production authorization from flags. This wrapper is NOT wired into old laboratory order functions; host must adopt it atomically, pin a new approved policy version and persist state. No change to existing policy manifest. Ordinary public exits remain separate from the subsidy pause.
Public exit review recomputes proportional redemption and checks actual holder LP debit, both underlying credits, unchanged asset supplies and locked shares. Separate 180/365-day term release review returns LP rights to original holder only; not permanent protocol custody, not underlying redemption. Host must authenticate committed time, lock record and actor, enforce custody and atomically mark release. No current lock or asset mutation. SDK and independent acceptance pending.

P10 follow-up: the opt-in ReviewProtectedAuthorizedLiquidityBuy wrapper binds the independently selected governance circuit to the same route as the signed trader order, retains the original signature/nonce/max rate, delegates to existing settlement, and only allows zero-subsidy fallback when the order permits it. Tightened restored circuit healthy-window lower bound and required post-trip risk evidence at least as recent as the last recovery window. Regression cases cover parity, paused fallback, strict refusal without nonce change, missing enforced-lock evidence and foreign circuit. Older fixture callers remain explicitly outside this stronger wrapper pending atomic host wiring. No production activation; CI pending.

### K1 follow-up — actual AMM, liquidity and risk source tests (24.12.2026)
Base 6efbeddd64df85bfba69067da6e60b6351e29dcf. Repository-checks 51466875723 completed success; 51467317328 in progress at initial observation; Go 51467317308 queued. Local Go 1.23.2 standalone source reconstruction (temporary module, no SDK or external dependencies): exact Git blobs verified for the 20 monetary source/test files and 3 geometry dependencies used. Initial expanded 12-test run reproduced TestLiquidityLPCoverage failure: P9 had incorrectly changed the return convention for a consistent public LP snapshot. Restore false,nil for valid but not fully locked LP; malformed/mismatched state still returns error, all protected callers check both error and eligibility. This corrects the earlier P9 claim that the test required an error for public LP. Added explicit protected-order public-LP normal fallback/strict refusal and funded seed refusal tests. No policy or monetary change.
Actual final local run: `GOTOOLCHAIN=local GOMAXPROCS=2 go test -count=1 -v .` 18/18 test functions PASS, including funding recovery, exact cap tail, budget periods, ordinary and hybrid swaps, Ed25519 observation/order signatures, cursor replay, proportional LP, funded seed, circuit latch, public exit/term lock and malformed risk recovery. `go vet ./...` and `go test -race -count=1 .` PASS in the same standalone module. Corrected local tested blobs: liquidity_backing.go 5a361c654553bc7a17f7bf406294fec1130e92fd; liquidity_order_test.go 4a8d7bff00b9022c6b9e4dad672accc8ddf0fcdf; liquidity_pool_review_test.go 1d8f436fa11ef0a9115d7d6970784ff802d12f19. No full Go 1.26.11/SDK run or live financial operation. Inspection of 13 named adjacent liquidity SDK/proof Go files found no direct ReviewLiquidityLPCoverage invocation; not an exhaustive whole-repo call graph. K1 remains open pending full Go CI; no formal gate closure, migration or activation.

K1 follow-up — actual full-SDK CI observation: Go run 51467317308 job 159047404620 on 6efbedd failed Run Go tests in TestNativeLiquidityRealBankReview at native_liquidity_review_test.go:128 (SDK Coins.safeAdd panic "Wrong argument: coins must be sorted") and TestLiquidityLPCoverage (already reproduced and fixed locally in 3fee316). Actual v0.55.2 types/coin.go confirms NewCoins sanitizes/sorts and validates; safeAdd requires both coin lists sorted. Wrap the fixture's two additional coins in sdk.NewCoins before owner.Coins.Add. No economic change, no changed amounts or production code. Tagged native liquidity consensus fixture already uses sdk.NewCoins. SDK test fix awaits CI; no claim it now passes. Same CI log reports x/creator/policy, x/creator/store, x/tokenfactory/keeper and x/monetary/keeper packages passed. At observation native SDK snapshot recovery, P2P state sync and native network memo-fixture jobs completed success; regular-msgs and isolated AI jobs in progress. Repository-checks 51467317328 completed success. The full workflow is not green and later Go test/vet/build steps remain unverified. No formal acceptance or activation.

### K1.3 — tagged consensus syntax regression (24.12.2026)
Base f45d30f9ca0aa671c194383f79f2bf5fa4b49f66. Repository-checks 51469968212 completed success. Go job 159056350923 in run 51469968100: regular `go test -mod=readonly -count=1 -timeout 30m ./...` succeeded (including app and offchain/monetary), confirming prior coin sorting and public LP fixes under the actual SDK/toolchain. Next tagged liquidity consensus step failed at app/native_liquidity_consensus_test.go:100, "expected declaration, found '('". Go inserts a semicolon after a terminal ')' on the declaration line. Move opening result-list parenthesis onto the signature line, without changing types or test assertions. New read-only early Go syntax gate parses every tracked Go file under chain (472 in base tree), including files excluded by build tags, using git ls-files and gofmt -e; no formatting rewrite or format-conformance requirement. Local Go 1.23.2 synthetic git fixture actually tested both branches: old newline defect rejected, corrected multiline declaration accepted, shell pipeline exit status verified. This is not a full repository parse or SDK rerun. Actual tagged test and later Go vet/build/cross-check stages remain pending. No changed economic rules, production module, live migration or authorization. K1 remains open pending full CI.

### K1.4 — actual signed consensus test reaches hash linkage (24.12.2026)
Base e177cbc277c617ef07fe8ca6efdc1bcfcd693d0d. Go run 51471068491 job 159060078855: all tracked Go sources parse successfully, dependency verification and ordinary Go test suite completed success. Tagged TestNativeLiquidityConsensusReview compiled and ran; signed SDK transaction CheckTx and execution codes were zero, verified both signed headers and their adjacent BlockID, then failed at line 252 because require.Equal compared CometBFT HexBytes with []byte. The logged 32 bytes are identical. Upstream CometBFT v0.40.1 types/block.go confirms Commit.Hash returns HexBytes; validator set, Txs and ABCIResults Hash return []byte. Use one test-only helper with []byte parameters and explicit 32-byte length/equality for validator-set, previous-commit, transaction-data and execution-results commitments. No bypass or altered hash; remaining proof, nonce, replay and restart assertions preserved. Actual local Go 1.23.2 standalone reproduction with the exact logged hash: named slice versus []byte reflect mismatch reproduced; normalized bytes equal; one-bit altered, truncated and empty hash checks rejected. This is a focused stdlib reproduction, not execution of the full CometBFT helper or tagged integration.
Move unchanged go vet and go build steps directly after ordinary Go tests (before the tagged consensus test) so basic build/vet results are available even if a later integration test fails. No steps removed or made optional. All later tagged/proof/IBC stages remain mandatory and unverified for this commit. No production authorization, economic change, live migration or formal gate closure. K1 remains open until full CI acceptance.

### K1.5 — signed liquidity consensus evidence checkpoint (24.12.2026)

Verified reference revision `e190036ed9742bd3dcebcb29f32e278330121ff5`, Go run [51471764928](https://github.com/Xpective/inpinity-pyramid/actions/runs/51471764928), job 159062429478; repository-checks [51471765046](https://github.com/Xpective/inpinity-pyramid/actions/runs/51471765046) completed success, all four jobs. GitHub step summaries confirm success for full tracked Go syntax gate, module verification, ordinary Go tests, go vet, go build, isolated signed SDK liquidity consensus review (including its offline checkpointverify assertions), artifact retention, draft proof Python/Go cross-check, Horizons cross-check, knowledge history cross-check, canonical range SDK store cross-check, regular CometBFT signed blocks/restart and four validator processes/full restart. These are revision-specific CI results, not a live production deployment or independent operator attestation.

The signed liquidity workflow executes a disposable SDK/Comet node with synthetic assets, verifies successful signed transaction, adjacent headers, exact bank/LP membership relative to a retained anchor, detached-order replay rejection and restored receipt/nonce. Its Python post-step independently invokes checkpointverify for liquidity admission and single-transaction inclusion/result code, rejects altered successor/roster/prior-risk pins and checks production_authorized=false. The whole step succeeded. Market truth, actual production LP token ownership and independent trust anchor authentication remain outside this fixture.

Retained artifact metadata (observed via GitHub run artifact inventory, not independently downloaded/rehashed):
- native-liquidity-consensus-review, artifact 17720239203, 7807 bytes, SHA-256 archive digest `2825e9d46ad42195182ea9b5f7535081f156be01d1ba93da7e8841e7304cb486`.
- native-range-history-review, artifact 17722085289, 12407 bytes, SHA-256 archive digest `22cb9eb8ca8ca17d3ced14077b58e168a39a7f40d4ab03948811541be77ed4a9`.
Neither reported expired at inspection. Artifact availability is finite; archive digest is not the digest of each contained evidence file.

At final pre-commit observation the six Go jobs were: native SDK snapshot recovery SUCCESS, native P2P state sync SUCCESS, memo-fixture network SUCCESS, regular-msgs network IN_PROGRESS, AI/protobuf IN_PROGRESS, main Go build/test/vet job IN_PROGRESS (bilateral native CometBFT clients). No full Go workflow success or formal production acceptance asserted. K1 remains OPEN; all F/H formal gates retain existing status. This checkpoint is documentation only, does not alter the already tested executable or workflow, and does not transfer CI approval to a new source revision.

### Owner decision 24.12.2026 — exact fresh Genesis total and revenue-funded liquidity

The project owner explicitly selects the K2.2B exact Genesis threshold and gradual funding as USDC or other receipts arrive. New planned **total** Genesis = **133,029,919.700542365143803014 INPI** = 133029919700542365143803014 uinpi. This is not an extra mint on top of existing Genesis, not a balance in a live wallet, and not approval of individual accounts. Existing Halving schedule = 99866970080299457634856196986 uinpi; combined theoretical lifetime gross = 100000000000000000000000000000 uinpi (100B INPI). Burn never restores issuance capacity. No change of row boundaries or block allocation percentages.

Conservative implementation decision pending exact allocation approval: reserve the ENTIRE planned Genesis total against the cumulative 15B protocol liquidity principal ceiling, including any Genesis stake needed, until bonded and custody allocations are separately reconciled. Maximum additional counted principal = **14,866,970,080.299457634856196986 INPI** (14866970080299457634856196986 uinpi). Reservation is not actual liquidity, funding or approval. Keep former 100M matching ceiling and 40/10/10/10/10/10/10M tranche ceilings as provisional ceilings, not mandatory disbursements. Remaining 33,029,919.700542365143803014 INPI above that ceiling is not automatically spendable; final validator stake, other authorized allocation and segregated reserve must sum EXACTLY to Genesis target. Do not promise all Genesis coins are in the LP while validator stakes also exist. Existing 100M Genesis and 14.9B remaining-cap scenarios, historic projections and v1 review manifests remain reproducible historical examples, not current planned release parameters. New v2 review pins exact revised capacity, native uinpi and all existing policy constants. Future release must explicitly use v2; legacy reviewers remain laboratory only and do not by themselves enforce the new release plan.

Funding sequence: keep unpaired INPI in segregated approved custody; record genuinely received, finalized, authorized net quote receipts in a separate account, with unique receipt ID, denomination/issuer, source, chain/transaction and amount. USDC must be authentic and spendable; BTC/ETH or other approved revenue must be separately authenticated and either converted to approved quote net of costs or used in a separately approved backed pair. No fabricated quote, credit for unconfirmed receipts, double-count of swap proceeds already belonging to AMM/LP, trapped operational budgets or existing contributor claims. Actual positive proportional deposit only when both asset balances, applicable tranche/cumulative capacity, risk and price checks, LP lock, authorization and atomic bank settlement are verified. Preserve previous 20k USDC pilot and 50k Permanent-Vault review gates and default-off activation. Pause if funding, price evidence or approvals fail. No forced launch date, fixed exchange price, guaranteed return, automatic release or live migration. Existing LP/funding reconciliation is reused; actual Genesis custody and net-revenue receipt registry/pairing implementation belongs to K2.4 and remains open, not claimed complete.

Technical implementation: new Go PlannedGenesisFunding, exact supply check, v2 BuildPlannedLiquidityPolicyManifest and initial funding-state helper reuse existing projection and budget. Legacy v1 stays valid for fixture reproduction; no new state keys. Python fresh candidate includes independently derived plan and actual-supply match flag; optional --require-planned-supply refuses a mismatch, while historical/disposable fixture manifests are still inspectable, never authorized. Existing app native Genesis guard only allows a narrow direct-bonded profile (no initial monetary reserve balances). Designing and testing the final segregated Genesis allocation account/lock and permissions is a separate release blocker; do not bypass current guard to force this target. No real Genesis file or existing chain state changed.

Base c3eb298164fda2971750ba11ccf2b7e29d3d1c81: K2.2B ordinary SDK Go tests, vet, build and all 4 repository jobs passed; extended CI still running. Actual local Go 1.23.2 isolated monetary suite: 20/20 test functions (18 existing liquidity tests and 2 new plan/policy tests), go vet passed; new tested blob IDs 5479bd3442042f8ea61249f7684cfc71b484485d, 7c120ee597f335adbe54bedd3837330249712d14, updated policy 0af6f659f0a082dc097fe4b7aa85de6419ac01cf. Python regression authored; new CI and full SDK/Genesis verification pending. No formal gate closure. K2.3 burn conservation continues next; K2.4 must reconcile actual receipt funding and all global capacity paths. Mainnet authorization unchanged.

### K2.4A.1 — exact fresh Genesis account allocation review (24.12.2026)

Base `f123cc5802bb43a25242336b420228bbbd09c982`. Actual Go-CI 51485630331 job 159108651402: regular Go tests (including K2.3B's 24 named-account settlement scenarios), vet and build succeeded; isolated SDK snapshot and P2P state sync jobs succeeded. Extended integration jobs in progress; repository-checks 51485630315 had 3/4 completed success, Python job in progress at initial observation. No full new CI or formal production acceptance asserted.

Existing app/native_genesis_accounts.go validates direct-bonded SDK account/module identities, shares and bank amounts, and app/native_release_genesis.go refuses nonempty initial Monetary reserves. Retain both guards unchanged. New offchain/monetary/genesis_allocation_review.go is a detached, deterministic account-plan reconciliation using the existing exact PlannedGenesisFunding and v2 LiquidityPolicyManifestPin. Exact total 133029919700542365143803014 uinpi. Canonical unique 20-byte lowercase hex account IDs, positive canonical integer amounts, bounded account list, single bonded and matching role, optional single restricted reserve and separately enumerated other balances. Matching is a reserve, not actual LP, and capped at the provisional 100M INPI. Bonded amount >= one whole power unit is only a minimum arithmetic condition, not a validator security or individual power assessment. All roles together must equal the exact Genesis target. No new mint or duplication. Entire Genesis total continues to reserve capacity against the 15B cap; additional maximum remains 14866970080299457634856196986 uinpi.

Domain-separated SHA-256 binds exact account roles/amounts, chain, Genesis bytes digest, denomination and v2 policy pin. Require independently accepted plan pin and complete separately obtained bank snapshot; reject any missing/extra account, duplicate, amount mismatch, balanced redistribution, foreign chain/Genesis or substituted policy. The verifier does not itself extract SDK accounts or authenticate externally supplied snapshots/pins. It returns BankAmountsMatched only, not lock, ownership, approval or production authority. No exact account amounts assigned by the developer: test amounts (100M matching, 4M bonded, 1M other and residual restricted) and raw account IDs are deliberately synthetic, not a proposed allocation or real custody. Singleton reserve role layout and positive matching reserve are conservative design decisions for review, not user-approved final account distribution. No new module registration, permissions, startup path, live Genesis or migration.

Local Go 1.23.2 actual isolated monetary test suite: 23/23 test functions passed (20 previous + 3 allocation functions), including 13 malformed manifest subtests, 8 bank snapshot subtests, substituted roles/plan and three substituted policies; go vet ./... passed. Existing local plan/policy source hashes match prior GitHub blobs 5479bd3442042f8ea61249f7684cfc71b484485d and 0af6f659f0a082dc097fe4b7aa85de6419ac01cf. New exact tested blobs a3d380b50652508dcd45137a2eab87bc7302a09f and a9809a684c9a2effba5a1da37ff9708b0f990c5e. Full pinned SDK CI pending.

Next K2.4A.2: bind plan to actual SDK module/account types and raw Genesis bank snapshot; design separately isolated no-mint custody, no unrestricted transfers, lock/authorized release and direct-bonded startup checks without weakening existing guard. Keep all allocation amounts and account addresses unapproved until owner selection and independent verification. K2.4B must bind net revenue receipts to real confirmed quote balances and replay protection, K2.4C uses existing common cap and LP settlement. No real funds accepted, no invented quote, no live activation.

### K2.4A.3a — owner proposal: controllable 30% vault growth incentives (24.12.2026)

Owner requests that 30% of the growing vault funded from 5% of the 45% validator allocation support INPI staking and LP staking (INPI/USDC, later BTC/ETH and other approved pairs), while retaining a vault route for exchange expansion. Interpret as **up to 30% of each NEW, actually reconciled validator-vault contribution**, not 30% of accumulated principal every period. Proposed sub-allocation, subject to final policy approval: existing 70/20/10 becomes economically 40 protected long-term / 30 incentive envelope / 20 hybrid / 10 matching at maximum incentive rate; the 30 percentage points come from the old LongTerm increment, not a new mint or another cap credit. Existing 70/20/10 funding ledger and v2 base manifest remain unchanged in this review stage; no current withdrawal is enabled. Per-block 100 INPI gross: validator net 42.75, vault 2.25, protected 0.9, reward intents up to 0.675, hybrid 0.45, matching 0.225. 6-second 365-day pre-halving scenario with uninterrupted approved allocation: 11,826,000 INPI vault/year; at 30% max, 3,547,800 INPI incentives, 4,730,400 protected, 2,365,200 hybrid, 1,182,600 matching. Not a forecast, guaranteed APR or actual revenue.

Control: separate pinned VaultIncentivePolicy, rates in basis points for staking and LP, sum <=3000, start ordinal >=1, exact existing planned v2 policy pin. Zero rates possible; no retrospective claim against prior vault deposits. Before start no intents. At split rounding both rewards floor individually and residual remains protected. 15%+15% of vault used ONLY as synthetic test/example, not approved recipient or asset weights. Review validates original capacity, actual before/after funding deltas via existing ReconcileLiquidityFunding, expected validator share via ReviewLiquiditySeed (host still authenticates actual block receipt), consecutive ordinal and post-state. Return same existing funding state plus per-increment intents; no second ledger, no persistent earmark/claim or payout. PayoutAuthorized and ProductionAuthorized always false. A caller could replay an unpersisted review: real replay protection requires atomic persisted state and authenticated inputs. Separate approval/policy change scheduling, pause, lock/release enforcement, recipient eligibility, epochs, and funded claim state remain to implement. Do not spend or count both the full LongTerm account and reward intents as freely available funds; existing ValidateLiquidityFundingRecovery deliberately disallows LongTerm withdrawals and must be harmonized in a separately tested successor before payout. No use of Genesis matching/restricted balances, hybrid budget, other vaults or contributor credit to fund incentives.

Staking and LP incentives: separate SDK validator/delegator security from optional INPI lock/incentive and independently owned LP positions; do not double-reward the same underlying position across incompatible claims. Global financed reward envelope across all eligible pools, never 30% per pair. Weighted time/depth/real liquidity contribution and pre-funded epochs, deterministic integer distribution, no fixed APR, no unsecured claims, no protocol-owned LP claiming private incentives, no artificial volume. USDC first; BTC/ETH only once authenticated bridge/IBC asset, distinct denom/precision, custody and liquidity/risk review available (existing USDC six-decimal review cannot simply accept BTC/ETH). Public LP cannot enable existing fully protocol-custodied hybrid bonus. All separate user funds remain theirs.

Exchange path: DEX pools may use approved matching or separately earmarked protected long-term principal; Coinbase is a centralized exchange (CEX), not a DEX. CEX admission and custody/market-making agreements require independent acceptance, legal/compliance review, real quote and operational funding, segregated wallet/account and signed transfer limits. No promise of listing, no automatic transfer, no market manipulation or guaranteed price, no using staking claim reserves as exchange collateral, no double spending protocol-owned LP or user assets. Exchange release requires a separate signed, expiring, destination-bound mandate with replay protection, amount, purpose, counterasset, risk, actual custody/bank reconciliation and global principal cap. Never restore capacity on payout, burn, withdrawal or migration. Keep entire exact Genesis reservation of 133029919700542365143803014 uinpi against 15B cap; additional maximum 14866970080299457634856196986 uinpi unchanged. Restricted Genesis stays closed. Existing 20k/50k gates and default-off activation unchanged; no new quote receipts or staking claims are actually booked.

Technical evidence: base 109ed92c6945a2818b1d90a8bac2ed33eed2820f, actual Go-CI 51487720271 job 159115556162 regular tests, vet and build succeeded, independent SDK snapshot and P2P state sync and memo fixture jobs succeeded; repository-checks 51487720421 four jobs succeeded. Extended integration ongoing. Local isolated Go 1.23.2 suite 26/26 test functions passed (23 previous + three new), go vet passed; new tests include exact split, before-start and zero reward, rate overflow, changed policy pin, corrupt cap, unbacked bank delta, replay after advanced state, 201 cap tails x five rate combinations = 1005 conservation cases. Tested blob hashes 555b7038ee4099969ba7df820a832d19543ed93a and 109a6dc5f13925cc7fda2dc1161b66367d30b143. New source is detached review only, no SDK bank write, no actual custody lock or independent reward proof. Full pinned CI pending. No new canonical idea IDs; existing L/LV/399 requirements extended, not checked off. K2.4A.3 enforceable custody/release port remains next, followed by receipt registry, global matching and funded rewards. No live migration, financial activation or production approval.

### K2.4A.3b — signed Genesis matching staging review (24.12.2026)

Base 8937f908a20b23af7ca6c5c940f5e4389b177222 (30% new vault-contribution incentive envelope). Actual Go-CI 51489125069: regular tests and vet passed, snapshot and P2P jobs passed; build and remaining jobs pending at first inspection. Repository 51489124935 three jobs passed, Python still running. No full CI acceptance.

New detached Genesis release reviewer: independently pinned allocation and v2 base policy, chain/Genesis, distinct matching/restricted/staging addresses, separate canonical release roster (minimum two-thirds; test 2/3), positive per-transfer limit, start ordinal. Domain-separated Ed25519 order commits policy, quote receipt and pool evidence hashes, amount, nonce and <=100 ordinal validity span. Exact matching debit and staging credit, unchanged restricted reserve and native supply, staged principal equals segregated staging balance, cumulative staged <= original matching allocation; cap never reopens. State nonce and cumulative amount plausibility, no replay against advanced state. Test-only deterministic signing keys, not real operator keys or approved production addresses. This is intentionally a staging reconciliation review, not a transfer port: no bank call, no actual lock, no on-chain state, no authenticated quote receipt or price proof. Caller must independently reconstruct and authenticate policy, bind actual accounts/balances, persist nonce and receipt consumption atomically with settlement. Reused receipt hash in distinct new orders is NOT prevented yet; K2.4B must add a global receipt registry. No spending staged principal before that integration. Restricted Genesis has no release path. 30% incentive envelope is separate and unchanged; no double counting or additional mint.

Local isolated Go 1.23.2 suite 29/29 test functions passed (26 previous + three new), go vet passed. New tests cover two sequential signed orders, duplicate/insufficient signatures, mutated signed fields, expired/premature authorization, substituted policy, amount and bank deltas, and final cap tail using a seeded review state, not actual historical transfers. Locally tested formatted blobs 532cc06ca21ea76396571a38bfebf839ec3cc26b and 8285855b2b95e408a195b2fc8104984d7a635cb7; verify committed content against these before claiming exact source equivalence. Full pinned SDK CI pending. No live migration, asset movement or production gate closure. Next: isolated SDK cache/state integration for guarded staging and K2.4B actual revenue receipt accounting; K2.4C LP settlement, shared incentive claims and global cap.

### K2.4A.4 — persistent signed staging in isolated SDK multistore (24.12.2026)

Base `132cdf1cf311b5cd439084d1e2359a8ea5f71f75`. Actual Go-CI 51490387024: ordinary tests, vet and build completed success, independent snapshot/P2P jobs passed; repository-checks 51490387028 completed success (4/4). Other extended jobs running at inspection. No production gate closed.

Add chain/x/monetary/keeper/genesis_staging_review_test.go, deliberately test-only and analogous to the existing SDK liquidity-budget recovery fixture. Uses the actual SDK multistore/cache and Monetary VerifyBlockSettlement, but the bank port is the existing synthetic fixture bank, NOT real SDK BankKeeper. Fixed matching/restricted/staging module identities, exact planned Genesis supply, independently constructed v2 allocation/release policy, deterministic test-only 2/3 signatures. Preflight existing ReviewGenesisStaging against expected deltas, dispatch the single fixture route, verify again against actual cached balance deltas, then atomically persist cumulative staged amount, nonce and bounded receipt journal. Reject the same quote receipt hash even with a different newly signed nonce. Canonical serialized record, reconstruct sum/nonce/order and reject duplicate receipt hashes, compare remaining reserve and held staging against bank. Journal capped at 1024 only for this fixture; not a proposed unbounded per-block consensus scan. Receipt hash binds a signed intent, not authenticated revenue or global cross-pool receipt identity; deleted/replaced coherent entire history is not independently authenticated by this diagnostic.

Regression authored: post-debit failure, missing credit, restricted mutation, insufficient signatures, successful clean staging, replay with original and new nonce, LevelDB close/reopen, corrupted journal and bank snapshot, existing Monetary V1->V2 migration preserving the separate fixture record, and next distinct receipt. SDK execution pending; no local full SDK test claimed. No runtime custody enforcement, real BankKeeper permissions, actual lock, live module registration, production payout or Genesis modification. The 30% incentive envelope remains detached and unchanged. Next K2.4B authenticated net quote receipt registry with source transaction identity, amount/custody and global no-double-counting; real isolated BankKeeper staging integration and K2.4C LP/reward settlement remain explicit gates. No live migration or actual assets.


### T2.24–T2.26 — confirmed isolated consensus gate, native reward proof parity and LP bank coverage (25.12.2026)

Base 3be342be612d43ffe6e3dea1335b4d5167183435. Preserve parallel K2.4A.3a/K2.4A.4 work, planned Genesis reservation (133029919700542365143803014 uinpi), planned-policy cap, 30% incentive proposal and all 69 L/LV requirements. No economic decision changed.

**T2.24 verified CI:** repository-checks 51756554627 completed success at base. Go run 51756554701 job 160001575590 explicitly completed ordinary Go tests, vet, build, isolated signed SDK liquidity consensus review and evidence retention, separate-process IBC/relay proof verification, and four-slot validator installation/restart successfully. Four independent jobs completed success at inspection (snapshot recovery, P2P state sync, regular-msgs and memo-fixture). Main job at scheduled native two-binary migration and AI job ongoing; no full green Go run claimed. Earlier 51444609368 failed on unsorted coins in ordinary liquidity test; the current main already corrects this via sorted sdk.NewCoins before Add, and current ordinary tests and tagged consensus gate passed. No duplicate fix. This confirms the prior synthetic consensus bridge and offline admission/inclusion checks at the base revision, not a production wallet/LP module or independent oracle.

**T2.25 read-only reward proof parity:** chain/x/monetary/keeper/liquidity_reward_review.go adds ReviewLiquidityRewardProof, sharing the existing hypothetical allocation calculation with ReviewLiquidityReward. It first verifies the actual native ledger, bank supply and Rarity reserve memberships with independently selected AppHash/config/height/monetary schema (V1/V2), then derives completed issuance from proven state. Existing 5% and 70/20/10 split unchanged. chain/app/native_daemon_review.go adds comparison against the direct historical Keeper read at the existing signed-successor checkpoints, using diagnostic remaining capacities 0, 11 base units and 3 INPI, plus foreign-root and wrong-schema rejection. Capacity is a caller assumption, not proven remaining principal; the planned Genesis cap must still be enforced separately by a trusted funding owner. No actual validator credit, vault transfer, authenticated historical funding receipt or new runtime permissions claimed. New checks authored, execution pending.

**T2.26 actual LP bank membership candidate:** chain/x/monetary/liquidityproof/lp_bank.go verifies two additional fixed synthetic bank keys (liquiditylp supply and deterministic fixture custody account) with the existing three pool memberships under the same externally authenticated AppHash. Exact full manifest pin must match external expected pin and record identity, including chain, genesis, pool, base/quote/LP denoms and custody address. Decode actual bank amounts and reconcile against recorded shares/custody. Full custody alone returns no withdrawal-lock verification or production authority. Zero custody nonmembership not implemented; fails closed. No existing risk admission or trade path silently upgraded. New chain/app/native_liquidity_lp_bank_test.go prepares disposable ordinary SDK Genesis LP balances (100000 synthetic units, no new mint permission), full custody at height 2, one-unit test transfer out of custody with stale record at height 3, corrected partial-custody record at height 4. Regression requires full/partial distinction, rejects wrong pin, swapped keys, altered balance, stale proof and stale full-custody assertion. Explicitly demonstrates that raw custody balance is not an enforced lock; no LP redemption, production transfer restriction, actual LP issuance formula or asset admission claimed. Test not executed yet. Actual signed root acquisition remains separate from this local fixture proof regression.

New code revision 1e4f6fc847394b157f20b813dc13d6832dbbee51; CI 51758073339/51758073332 queued at inspection. No local SDK execution or new independent arithmetic test claimed. The previously accepted base CI steps remain distinct from the pending new checks. Next: verify current new CI, then build/test an isolated enforceable custody withdrawal port and proof-backed actual funding deltas (including planned cap and approved policy); connect to signed order/risk review only after acceptance. Actual LP economics, quote authenticity, independent operators, legal review and production authorization remain open. No live migration, mint, monetary change, real asset movement, new public trading Msg or gate closure.
