# INPI Liquidity Bootstrap & Permanent Burn — Erweiterung zu Idee 399

Stand 20.12.2026 · main · Projektinhaber-Entscheidungen und Offline-Kandidat.
Keine aktive Geldpolitik, kein Pool, kein Konto, keine Auszahlung.

## Bestätigte Ziele

- Brutto-Cap 100 Mrd. INPI; verbrannte Einheiten sind dauerhaft verloren
  und eröffnen keine neue Mint-Kapazität. Freiwilliger eigener Burn
  vorgesehen; ausschließlich autorisierte, tatsächlich verfügbare
  native INPI, keine fremden Bestände, keine Burn-to-Mint-Umgehung.
- Genesis-Liquiditätsreserve 100 Mio. INPI **innerhalb** des Cap (0,1%).
  Andere Genesis-Allokationen und tatsächliches Pool-Startvolumen offen.
  Keine Änderung der laufenden Testchain-Genesis.
- Projektinhaber wünscht gesperrte Gründerliquidität, öffentliches
  Bereitstellen von INPI/USDC-Liquidität und anteilige LP-Gebühren.
  Sperrmechanismus, Dauer, Fee-Policy, DEX/IBC und Ausführung offen.
- Blockproduktion läuft nach 1.000.000 fort: 1.000.001, 1.000.002 usw.
  Kein Wrap-around oder Reset. Genesis-Slot-Merkle-Root bleibt unverändert.
  Geometrisch liegt Index 1.000.001 bei Reihe 1001, Position 1,
  ist aber **kein committed Genesis-Slot**. Weitere mathematische
  Pyramidenabschnitte benötigen einen separaten versionierten Commitment-
  und Datenverfügbarkeitsvertrag; keine automatische Claim-Erweiterung.
  DEC-002 Modellwahl und Claim-Reihenfolge bleiben offen.

## Präzision und Supply

18 Dezimalstellen sind ein neuer Kandidat, kein Cosmos-Zwang.
Der vorhandene 6-Dezimal-Modellpfad bleibt zum Vergleich erhalten.
1 INPI = 10^18 kleinste Einheiten im 18er-Kandidaten; der Cap ist
10^29 Einheiten, daher kein uint64 für Beträge oder Zwischenprodukte.
SDK bank-Metadaten, native Denom, cosmossdk.io/math.Int, JS/JSON-
Dezimalstrings, IBC- und DEX-Kompatibilität vor Aktivierung prüfen.
USDC-Beispiel: 6 Dezimalstellen; IBC-Denom und Herkunft offen.
Bestandsmigration, Gebühren und Staking-Power brauchen eigene Tests.

Bruttoemission = Genesis-Allokation + kumulierte Mint-Beträge;
Netto-Supply = Bruttoemission - kumulierter Burn;
verbleibende Kapazität = Cap - Bruttoemission. Kein Remint.
Der Offline-Simulator akzeptiert einen hypothetischen freiwilligen
Gesamtburn am Ende der Simulation, keine chronologische Transaktion
oder Kontoberechtigung. 18er-CLI gibt Integer als Dezimalstrings aus.

## Pool-Modell (Vorschlag, nicht freigegeben)

100 Mio. INPI in einem dedizierten, transparenten Bootstrap-Reservekonto.
Keine Pflicht, die ganze Reserve sofort zu paaren. Nicht gepaarte
INPI bleiben separat gebunden; keine einseitige Reserve-Dumping-Funktion.
Der Projektinhaber nennt etwa 500 EUR als mögliche Eigenmittel;
500 USDC sind nur ein Vergleichsszenario, keine Währungsumrechnung.

| INPI Startmenge | Beispiel USDC | rechnerischer Startpreis USDC |
|---:|---:|---:|
| 100.000.000 | 500 | 0,000005 |
| 1.000.000 | 500 | 0,0005 |
| 100.000 | 500 | 0,005 |
| 10.000 | 500 | 0,05 |

Ein kleiner Pool ist stark manipulierbar, kein Preisoracle und keine
Garantie für Wert, Rendite oder dauerhafte Liquidität. Gebühren nur
bei tatsächlichem Handel; LP-Verluste und Asset-/Bridge-Risiken möglich.
Ein Swap erhöht eine Reserve und reduziert die andere. Proportionale
LP-Einzahlungen erhöhen beide Reserven, ändern theoretisch nicht den
Spotpreis. Kein garantierter Nettowachstumspfad.

### Permanent Locked Seed & Open LP

Empfehlung: dauerhaft nicht einlösbare Seed-LP-Rechte, getrennt von
frei einlösbaren Nutzer-LP-Rechten. Kein Gründer-Admin-Bypass,
keine Rescue-/Upgrade-Hintertür für die gesperrten Seed-Assets.
Lock der LP-Rechte bedeutet nicht konstanten USDC- oder INPI-Bestand:
Swaps ändern Reserven, reguläre LP können ihren Anteil entnehmen.
Gebühren des gesperrten Anteils bleiben im Pool und werden nicht
privat entnommen. Gründer kann wie andere eine **separate** freiwillige,
öffentlich nachvollziehbare freie LP-Position finanzieren; Gebühren
fallen anteilig an und können durch Wertverluste übertroffen werden.
Keine Verpflichtung, privates Geld unwiderruflich einzusetzen.
Lock-Dauer / permanente vs. überprüfbare zeitliche Sperre und
sichere Protokollmigration ohne private Entnahme explizit entscheiden.

```mermaid
flowchart TD
    G["100 Mio. INPI Reserve"] --> R["Genehmigte Seed-Tranche"]
    U["Freiwilliger USDC-Beitrag"] --> R
    R --> P["AMM INPI / USDC"]
    P --> L["Gesperrte Seed-LP-Rechte"]
    D["Öffentliche proportionale Einzahlungen"] --> P
    P --> F["Freie LP-Rechte"]
    S["Swaps / Gebühren"] --> P
    F --> W["Anteilig einlösbar"]
    L -. "keine private Einlösung" .-> P
```

Der Offline-Kandidat modelliert x*y=k, Beispielgebühr 30 bps im Pool,
exakte proportionale Deposits und ganzzahlige LP-Rechte.
Nicht exakt proportionale Einzahlungen werden abgelehnt; kleine
Rundungsreste werden nicht privat entnommen. Public LP ist hier nur
ein Aggregat ohne echte Nutzerkonten, keine Multiuser-Autorisierung.
Keine Oracle-, IBC-, DEX- oder Bank-Integration. Nicht produktionsreif.
Vor realem Pool: Testnet, authentifizierte Asset-Herkunft, Slippage,
LP-Ownership, Front-running/MEV, Gebühren, lock/upgrade/escrow,
Cap-/Bank-Invarianten und unabhängiges Audit. Ein externer DEX
ist eine Option, keine bereits verfügbare INPI-Liquidität.

## Reproduzierbare Tests

```bash
python3 -B -m unittest discover -s chain/scripts -p test_economy_study.py -v
python3 -B chain/scripts/economy_study.py --blocks 5256000000 --genesis-units 100000000000000000000000000 --decimals 18 --policy compare
python3 -B -m unittest discover -s chain/scripts -p test_liquidity_study.py -v
python3 -B chain/scripts/liquidity_study.py
```

Quellen: [Economics Draft](ECONOMICS_DRAFT.md),
[Idee 399](INPI_ECONOMY_ENGINE_V1.md),
[ADR-0003](ADR-0003-BLOCK-TO-SLOT.md),
[Uniswap v2 Pools](https://developers.uniswap.org/docs/protocols/v2/concepts/pools),
[Cosmos SDK Bank](https://pkg.go.dev/github.com/cosmos/cosmos-sdk/x/bank/types).
Diese Ergänzung bleibt bei Idee 399; Idee 400 bleibt für Tokenfactory
reserviert. Keine Aussage zu aktueller Marktliquidität.

## Lokale Abnahme und Wachstumspfad

Bei `c354418` am 20.12.2026: 64/64 Skripttests, Audit 233/233,
18-Dezimal-Modell, 6/6 LP-Tests, Node 10208 synchronisiert, Git 0/0.
CI go-ci und repository-checks bestanden. [Exchange Growth Vault](INPI_EXCHANGE_GROWTH_VAULT_V1.md)
präzisiert die neue hypothetische Seed-Größe 1 Mio. INPI / 500 USDC,
getrennte Verkaufstranche und Matching-Reserve; keine Aktivierung.

191–205: pyramid_pool_lab.py nutzt vorhandenes Pool-Modell, echte Genesis-
Membership im Demo und separaten synthetischen Wallet-/LP-Ledger. Nur
Eigentümer öffentlicher LP-Anteile können diese im Modell abziehen;
Bootstrap-Lock bleibt erhalten. Keine Slot-Verbrauchsregel, kein DEX-Deploy.
