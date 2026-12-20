# Idee 399 — INPI Economy Engine: Integer Emission Study

Stand 20.12.2026 · DRAFT / OFFLINE · keine aktive Geldpolitik.
[ECONOMICS_DRAFT](ECONOMICS_DRAFT.md), [Humanity Fund](HUMANITY_SOLIDARITY_FUND_V1.md),
[AI Economy](AI_CITIZEN_ECONOMY.md), [DEC-007–010/026](OPEN_DECISIONS.md).
Der vorhandene SDK-Mint-/Distribution-State bleibt unverändert.

### 399. Gross-to-Net Monetary Conservation Ledger

Ein ganzzahliges Referenzmodell vergleicht den bisherigen Reward-Split
mit der vorgeschlagenen 10-%-Humanity-Tranche. Es trennt ausdrücklich
Genesis-Allokation, kumulierte Bruttoemission, Burn, Netto-Supply,
verfügbare Emissionskapazität und Pool-Zuweisungen. Rechnet pro Epoche
statt Milliarden Einzelblöcke zu iterieren; die Pool-Buchungen sind
äquivalent zu derselben ganzzahligen Aufteilung jedes einzelnen Blocks.

## Explizite Modellannahmen (nicht beschlossen)

- 100 Mrd. INPI Obergrenze, 100 INPI Anfangsreward, 499.320.000
  Reward-Blöcke pro Epoche. Zielblockzeit 6 s, 365 Tage/Rechenjahr.
- Sechs Dezimalstellen als Kandidat, nicht aktive Denomination.
- Reward-Ordinal 1 = erster reward-tragender Block; Verhältnis zur
  tatsächlichen CometBFT-Höhe noch offen. Reward = floor(initial_units/2^epoch).
- Bestätigte Richtung: Genesis-Allokation plus kumulierte Bruttoemission
  (inklusive Reward-Burn); Burn öffnet keine neue Emissionskapazität.
  Freiwilliger eigener Burn vorgesehen, siehe Ergänzung unten.
- Letzter Reward wird am Cap begrenzt; nach ausgeschöpfter Kapazität
  keine weitere Emission. Auch nach Ende der ganzzahligen Rewards
  kann die Chain weiterlaufen.
- Genesis-Allokation ist explizite hypothetische Eingabe; keine
  Annahme über reale Testnet-/Mainnet-Allokationen.
- Split pro Block: Ganzzahlquotienten und größte Reste; feste
  Reihenfolge validators, community, chain_creator, token_creator,
  burn, humanity bei Gleichstand. Dadurch können sehr kleine Rewards
  systematisch einzelne Empfänger bevorzugen. Alternative Restakkumulation
  und Fairness über Epochen vor Freeze vergleichen.
- Kein Transfer-, Fee-, externer Burn-, Delegations-, Creator-Volumen-,
  Treasury- oder AI-Ausgabesimulator. Pool-Zuweisung ist nicht Auszahlung.
  Kein zusätzliches Minting für Humanity/AI, keine Garantie der Kaufkraft.

| Pool | Original | Humanity-Kandidat |
|---|---:|---:|
| Validatoren | 45 % | 45 % |
| Community | 20 % | 10 % |
| Chain Creator | 10 % | 10 % |
| Token Creator | 15 % | 15 % |
| Burn | 10 % | 10 % |
| Humanity | 0 % | 10 % |
| Summe | 100 % | 100 % |

Bei 100 INPI Reward: 10 INPI im Humanity-Kandidaten, 10 INPI Burn
und 90 INPI netto. Der bestehende Entwurf bleibt gültiger
Diskussionsstand, bis die Einnahmebasis und neue Aufteilung freigegeben
sind. Bei Rundung auf kleinste Einheiten können nominelle Prozentsätze
abweichen. Kein pauschales Abziehen bereits verbrannter Mittel.

```mermaid
flowchart TD
    G["Genesis-Allokation"] --> C["Brutto-Cap-Kontrolle"]
    E["Reward-Ordinal und Halving"] --> C
    C --> R["Ganzzahliger begrenzter Reward"]
    R --> S["Deterministischer Pool-Split"]
    S --> B["Burn"]
    S --> H["Humanity / andere Pools"]
    G --> N["Netto-Supply"]
    H --> N
    B -. "nicht spendbar" .-> N
```

## Abnahme und Verwendung

```bash
python3 -B -m unittest discover -s chain/scripts -p test_economy_study.py -v
python3 -B chain/scripts/economy_study.py --blocks 5256000000 --genesis-units 0 --policy compare
```

Tests: Halving-Grenzen, Nullwerte, Integer-Split, 1000-Jahre-Modell,
Cap-Teilreward, kein Remint nach Burn, Einzelblock-Äquivalenz,
extreme Blockzahl und deterministische Ergebnisse. Reale SDK-Integration,
Mint-Cap und Supply-State bleiben offene Gate-7-Arbeiten. Vor Integration
DEC-007/008/009/010/026, Denomination, Cap-Bedeutung, Fee-Split,
Humanity-Bemessungsgrundlage, Rundungsfairness, Genesis-Allokation,
Staking-/Distribution-Schnittstellen und unabhängiges Review klären.
Keine neue Wallet, keine Bankbuchung, kein x/emission-Modul.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 399 | Offline-Kandidat | chain/scripts/economy_study.py und Tests | ökonomische Freigaben, SDK-Mint/Bank/Distribution, unabhängige Prüfung |

## Ergänzung 20.12.2026

[Liquidity Bootstrap](INPI_LIQUIDITY_BOOTSTRAP_V1.md) dokumentiert
bestätigten Brutto-Cap/no-remint, 100 Mio. Genesis-Reserve und den
18-Dezimal-Vergleich. Der 6-Dezimal-Modellpfad bleibt reproduzierbar.
CI für ursprünglichen Kandidaten `19cdfd2`: go-ci und repository-checks
bestanden. Keine lokale Abnahme gemeldet. Keine Änderung der Live-Chain.

Lokale Abnahme bei `c354418`: 12/12 Economy-Tests und 64/64
Skripttests bestanden, Brutto inklusive 100 Mio. Reserve
99.892.140.625 INPI im 1000-Jahre-Modell. [Growth Vault](INPI_EXCHANGE_GROWTH_VAULT_V1.md)
als ergänzender Finanzierungskandidat, keine Geldpolitik-Freigabe.
