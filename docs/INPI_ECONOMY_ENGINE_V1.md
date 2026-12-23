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
- Historisches Referenzmodell: sechs Dezimalstellen als damaliger Vergleichskandidat, nicht aktive Denomination. Seit 22.12.2026 sind 18 Dezimalstellen das bestätigte Produktionsziel.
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

## Rückprüfung der Originalideen 34–53, 171, 212 und 368

Beim ursprünglichen Ziel 47 ist die Bezugsgröße entscheidend.
Die folgenden Modellwerte verwenden 5.256.000 Blöcke je Jahr,
95 Jahre je Epoche, den ursprünglichen Reward-Split und keine
freiwilligen Burns. Die Reserve ist eine Genesis-Allokation innerhalb
des Brutto-Caps. Weitere mögliche Genesis-Zuteilungen sind hier null.

| Präzision | Genesis in INPI | Brutto nach 1.000 Jahren | Netto nach Reward-Burn |
|---|---:|---:|---:|
| 6 Stellen | 0 | 99.792.140.309,64 | 89.812.926.523,08 |
| 6 Stellen | 100.000.000 | 99.892.140.309,64 | 89.912.926.523,08 |
| 18 Stellen | 100.000.000 | 99.892.140.625 | 89.912.926.562,5 |

Die alte Zielangabe von ungefähr 99,7 Milliarden ist keine exakte
Netto-Prognose. Kein Wert dieser Tabelle beschreibt den lokalen stake-Bestand.

```bash
python3 -B chain/scripts/supply_check.py --model-only
python3 -B chain/scripts/supply_check.py --genesis "$HOME/inpinity-genesis-validation-1/config/genesis.json"
```

Der zweite Befehl liest den vorhandenen lokalen Node. Für ein festes
historisches Fenster optional `--start 12858` ergänzen. Das Fenster endet
dann auf SDK-Höhe 12.957. Pruning kann ältere Abfragen verhindern.

Die Endpunkte des Fensters sind Zustände nach Commit. 100 Header ergeben
99 Intervalle und 99 Zustandsübergänge. Gemessen werden die UTC-Zeitstempel
der Header und die Abweichung vom Sechs-Sekunden-Ziel. Das Werkzeug summiert
für den Bond-Denom alle Salden einschließlich der Modulkonten an beiden
Endpunkten, kontrolliert die Staking-Pools und vergleicht die Änderung
mit den Bankereignissen coinbase und burn aus Block- und Tx-Ergebnissen.
Das zusätzliche mint-Modulereignis wird nicht doppelt gezählt.
Ein fehlender Endpunkt, falsche Höhe, eine unvollständige Abfrage oder ein
Widerspruch führt zum Abbruch. Die lokale Prüfung unterstützt bis 1.000
Inhaber pro Momentaufnahme. Die Daten sind unauthentifizierte RPC-Angaben.
Eine passende Nettodifferenz beweist keine vollständige Einzeltransaktions-
oder Treasury-Historie. Es gibt keine automatische Sanktion.

Die Go-Prüfung in chain/app/bank_supply_test.go liest alle Denominationen
direkt aus dem BankKeeper. Sie läuft im bestehenden ABCI-Recovery-Test nach
jedem Commit und direkt nach dem Restore. Eine Verschiebung zwischen
Denominationen wird auch bei unveränderter Gesamtsumme erkannt. Die Prüfung
ist Teil der Tests und erhöht die Kosten des produktiven Blockpfads nicht.

## Betreiberlauf am 20.12.2026 · e70ffa3

Die Ideen 35, 171, 212 und der lesende Teil von 368 wurden auf
inpinity-pyramid-1 für SDK-Höhen 13.051 bis 13.150 geprüft.

| Bestand in stake | 13.051 | 13.150 | Änderung |
|---|---:|---:|---:|
| Gesamtmenge | 100.026.102 | 100.026.300 | +198 |
| Gebundener Pool | 100.000.000 | 100.000.000 | 0 |
| Distribution | 26.102 | 26.300 | +198 |
| Übrige Salden zusammen | 0 | 0 | 0 |

99 Übergänge, 198 Mint, kein beobachteter Burn. Das entspricht im
Mittel zwei stake-Basiseinheiten pro Übergang. Der Lauf belegt keine
dauerhaft konstante Rate. Der gesamte Nettozuwachs ist im Distribution-
Modulkonto sichtbar. Keine Aussage über eine Auszahlung an eine Wallet.

Die Headerzeiten überspannten 508,350846 Sekunden. Das sind 85,649154
Sekunden weniger als 594 Sekunden beim Zielwert. Das mittlere Intervall
lag bei 5,134857 Sekunden, rund 14,42 Prozent unter dem Ziel. Die Spanne
reichte von 5,100176 bis 5,228942 Sekunden. Für DEC-007 bleibt die Wahl
zwischen Höhen und Kalenderzeit relevant. Ausschließlich als Rechenbeispiel
würden 499.320.000 Intervalle bei konstant diesem Mittel etwa 81,30
Modelljahre zu 365 Tagen dauern. 99 Intervalle reichen für keine Prognose.
Die laufende Chain verwendet stake. Es wurde keine INPI-Emission aktiviert.

### Zweite Stichprobe auf 948a001

Auf den Höhen 13.162–13.261 stieg die Gesamtmenge von 100.026.324
auf 100.026.522 stake. Der Distribution-Saldo stieg von 26.324 auf
26.522, der gebundene Pool blieb bei 100.000.000. Der Lauf erfasste
198 Mint und 0 Burn über 99 Übergänge. Das mittlere Intervall betrug
rund 5,126 Sekunden. Die Gesamtdauer lag 86,531852 Sekunden unter
dem Sechs-Sekunden-Ziel. Die beiden Stichproben decken die zwölf
Übergänge zwischen 13.150 und 13.162 nicht ab.

## Ideen 034–048 — Millennium-Erweiterung (21.12.2026)

Die genehmigte isolierte Erweiterung `chain/scripts/economy_millennium.py`
nutzt ausschließlich die vorhandene Integer-Engine. 4/20/95/250/1000/10000
365-Tage-Modelljahre, konstant 4/5,126/6/8 Sekunden, beide bisherigen
Split-Kandidaten, 6 und 18 Dezimalstellen. 5,126 s ist die gerundete
zweite historische Stichprobe, keine Vorhersage. Ordinalzahl ist
floor(years*365*86400*1000/interval_ms); erste Epochendauer als exakter
Bruch. Binäre Suche ermittelt ersten Brutto-Cap-Ordinal; null falls
Rundung die Emission vor dem Cap beendet. 100 Mio. Reserve innerhalb
Cap, keine weitere Genesis-Zuteilung, Reward-Burn berücksichtigt.
Netto-Supply ist nicht frei handelbare Menge. Freiwilliger Burn kann
im isolierten Replay-Guard am Ende eines Batches modelliert werden;
kein Wallet-/Berechtigungsnachweis.

Der immutable Ledger akzeptiert nur lückenlos aufeinanderfolgende
Ordinalbereiche und exakt berechnete Bucket-Differenzen. Doppelte,
lückenhafte, manipulierte oder überhöhte Emissionsbatches werden
abgelehnt. Burn öffnet keine Kapazität. Replay-Hash ist keine Finalität.
JSON exportiert alle Integer als Dezimalstrings, auch 6 Stellen.
Explorer `/explorer/tokenomics.html` verwendet lokale reine Simulation
über `/api/v1/tokenomics`, keine Bank-/Mint-Abfragen; BigInt für Beträge.
Live-Testchain-Supply bleibt separat im vorhandenen supply_check.py.

```bash
python3 -B -m unittest discover -s chain/scripts -p test_economy_millennium.py -v
python3 -B chain/scripts/economy_millennium.py --interval-ms 6000
```

Neue Tests und UI-Abnahme offen. DEC-007/008/009/010/026 bleiben für
Produktivaktivierung offen; kein Mint, keine neue Denomination,
kein SDK-Store, keine Konsens-/Geldpolitikänderung. Originale Split-
und Rundungsregeln unverändert. Kein Vermögenswert-/Preisversprechen.

### Cap ist eine Obergrenze, kein Emissionsziel

Die ungerundete geometrische Reihe liefert höchstens
2 * 499.320.000 * 100 = 99.864.000.000 INPI Reward. Mit 100 Mio.
Reserve ergibt das höchstens 99.964.000.000 INPI Brutto. Mindestens
36 Mio. INPI bleiben unissued; Ganzzahlrundung erhöht diese Differenz.
Der Cap wird bei diesen Annahmen nie erreicht. Ein separater, ausdrücklich
hypothetischer Test mit 200 Mio. Genesis-Allokation prüft den Cap-Teilreward.
Diese Testallokation ist keine Änderung des bestätigten Reservebetrags.

## Betreiberabnahme 9d87f46 und neue Vorgabe 049–060

CI 50866727308/50866727356 und lokale 17 Economy-Tests, 9 Explorer-Tests,
Tokenomics-API (16 Szenarien) bestanden. 15355–15454: stake 100030710 ->
100030908; 198 Mint, 0 Burn, Mittel 5,108988575 s, Node 15455, Git 0/0.

Projektinhaber 21.12.2026: 2 Prozentpunkte aus Token-Creator (15 -> 13)
für Transaktionsteilnehmer beim Rarity-Fund >190. 378 Genesis-Slots
(376 mit 195, je einer mit 200/220; 190 ausgeschlossen). Neue Verteilung
45/10/10/13/2/10/10 (Validatoren/Community/Chain Creator/Token Creator/
Rarity/Burn/Humanity). Historische Modelle bleiben reproduzierbar.
`chain/scripts/economy_distribution.py` ist isolierter Kandidat auf Basis
der vorhandenen Epoch-/Cap-Berechnung. Studienannahmen: 2% akkumulieren,
einmaliger verifizierter Fund, keine Zahlung bei leerem Block, begrenzte
Ausschüttung, gleich pro vorqualifizierter erfolgreicher fee-zahlender
Gruppe; Rest bleibt reserviert. Score/Slot-Block-Zuordnung, Gruppen,
Signer, Beweis und Anti-MEV-Schutz sind nicht authentifiziert; kein
Produktiv-Claim oder Reward. Fund kann vorhersehbar sein. Keine Garantie
gegen Sybil, Proposer-Manipulation oder Wash-Trading. Volumenstudie
filtert Selbst-/Rundhandel innerhalb eines Fensters und beschränkt
Rewards auf nachgewiesene Gebühren im synthetischen Modell.

1.000-INPI-Gebühr 500 Community/500 Burn als atomare Studie;
Vesting erste 100, vorfinanziert, kein Betrag oder Zeitplan aktiviert,
Zeit oder Höhe über explizite monotone Koordinaten modelliert.
Humanity: Auszahlung an Hilfsprojekt und gleich hoher Burn erfordern
zwei getrennte gedeckte Quellen. Burn-Reserve muss separat finanziert
sein; direkte freiwillige Burn-Spende ist keine Hilfszahlung. Keine
Doppelzählung; keine Remint-Kapazität. Keine automatische Preisstabilität.
Alle Buchungen nur RAM, synthetisch, kein SDK-Mint-/Bank-Wiring.
Neue Tests offen. `python3 -B chain/scripts/economy_distribution.py`.

### INPI-Denom-Rehearsal

`python3 -B chain/scripts/inpi_denom_drill.py` erstellt eine neue,
private, temporäre Node mit eindeutiger Chain-ID und frischen
Testschlüsseln. SDK init --default-denom inpi, Staking/Mint/Gov,
100000000 inpi Basiseinheiten als synthetisches Validator-Fixture,
identische Pyramid-Root. CI prüft die tatsächliche Node-Produktion,
Pyramid-HTTP, gepinnte native REST-Supply, Salden, Staking-Pools,
Mint-Denom und stake-Supply=0. Kein Eingriff in Benutzer-Home,
keine Migration, keine Tokenomics-Aktivierung. 100000000 Basiseinheiten
sind keine Aussage zur bestätigten 100-Mio.-INPI-Liquiditätsreserve.
SDK DefaultBondDenom bleibt stake für alte Profile. Ziel-Denom inpi
für neue Testprofile; die Displaypräzision und der Umrechnungsfaktor
müssen bei der echten Migration festgelegt werden. Vor Live-Upgrade:
Bank-Supply/Salden, gebundene/ungebundene Delegationen, Staking,
Distribution (auch Dezimal-Coins), Governance-Deposits, Mint,
Fee-Collector, IBC, Vesting, Metadata, Genesis/Export und Upgrade-Replay
prüfen. Kein globaler String-Ersatz, Reset oder zweiter Mint-Pfad.
CI und Live-Migrationsprobe bleiben offen.

Zusätzliche Absicherung: 100 Mio. Genesis-Liquiditätsreserve sind im
Demo-Ledger gesperrt. Die 1100 INPI separat vorfinanzierte Beispielmittel
sind eine zusätzliche rein synthetische Genesis-Allokation innerhalb
Cap, keine neue produktive Allokation. Kein Zugriff auf die Liquiditäts-
reserve für Humanity/Vesting/Gebühren. Jede Eventbuchung legt Brutto-,
Burn- und Saldo-Deltas offen; Volumenereignisse sind über Fenster hinweg
einmalig, feste synthetische Ereignisreihenfolge. Offline-Explorer-JSON:
GET /api/v1/tokenomics/distribution, kein Mint-/Payout-Endpunkt.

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

Betreiberabnahme e117b09: 22 Economy-/9 Explorer-Tests, Go/Vet/Build/Mod
Verify bestanden; INPI-Drill Höhe 9, Supply 100000018 Basiseinheiten,
Stake-Supply 0, unveränderte Root/Census; laufende stake-Node 15674,
Git 0/0. Beide CI-Läufe 50869534155/50869533953 erfolgreich.

## 061–070: Rarity-Evidenz und native Migration

Discovery-Profil prüft alle 999999 Nachkommastellen je Konstante gegen
festgeschriebene Root und berechnet die 378 qualifizierenden Slots erneut.
Ein einzelner Slot-Proof reicht für Nachbarschaft/Spiegel-Score nicht.
Hypothetisches Modell A (Height -> Slot) wird ausdrücklich nicht aktiviert.
Geordnete Tx-Fixtures, eindeutige Hashes, erfolgreiche gebührenzahlende
Gruppen und leere/erschöpfte Blöcke geprüft. Keine echte Signer-, Commit-,
Result- oder Sybil-Verifikation durch diese Studie. Keine Payouts.
Die bestehende Sub-Batch-Beweiskette muss vor Aktivierung mit der
Teilnehmerauthentifizierung und einem persistierten Replay-Index verbunden
werden. MEV-/Bot-Risiko bleibt offen.
Native Migration: read-only `chain/scripts/native_migration_inventory.py`
für Genesis/SDK-Export, Salden-/Supply-Reconciliation, Denom-Pfade und
1:1 bzw. 10^18 Basiseinheiten-Kandidaten. Kein automatischer Konverter.
Der bestehende disposable Restore-Drill führt die Inventur am echten
SDK-Stake-Export aus. Kein koordinierter State-Upgrade implementiert;
Umrechnungsfaktor, opaque state, Indizes und Module müssen geprüft werden.

## Betreiberabnahme 5bd62a3 / 071–079

23 Economy-, 2 Inventur-, Creator-Risk-/Discovery- und alle Go-Tests,
Vet/Build/Mod Verify, 9 Explorer-Tests bestanden. Humanity V2 API
100 -> 90 Hilfe / 10 Burn. Genesis-Inventur: 100000000 stake, kein
inpi, 23 Module, acht literale Denom-Pfade; Node 15787, Git 0/0.
Genesis ist nicht aktueller Kontostand. Repository-CI 50871833064 grün.

`native_migration_plan.py` ergänzt bankseitige Pro-Konto-Projektion
mit explizitem Faktor 1 oder 10^18 und Anzeigepräzision 6/18, Kollision,
Cap- und Supply-Prüfung, Hash über Quelle und projizierte Salden.
Andere Bankdenoms unverändert; Test weist eine Umverteilung bei gleicher
Supply zurück. Der echte disposable SDK-Export erhält beide
18-stelligen Projektionsvarianten; kein Schreibzugriff auf State.
Kein Upgrade-Handler, keine produktive Wahl von Faktor/Präzision,
keine Staking-/Distribution-/IBC-Konvertierung. Ein erfolgreicher
Bankabgleich ist keine vollständige Migration und kein Finalitätsbeleg.

## 080–084: SDK-Modulprojektion und Voting-Power-Guard

`native_migration_modules.py` erweitert den Bankplan um explizite
Staking-Token, Delegationsanteile (unverändert), Unbondings,
Distribution-DecCoin-Beträge, historische Reward-Ratios (unverändert
als Kandidat bei gleicher Skalierung von Token und Rewards),
Governance-Deposits, Key-Rotation-Fee und Denom-Parameterziele.
Projizierte Felder gehasht, Pool-Abgleich mit exportierten Modulaccounts
wenn vorhanden; fehlende Exportdaten als Blocker. SDK v0.55.2
DefaultPowerReduction=10^6; CometBFT Gesamtpower-Grenze (2^63-1)/8.
Bei 100 Mio. gebundenen Basiseinheiten ergeben Faktor 1 und 10^18
hypothetisch Power 100 bzw. 10^20. Letzteres ist mit unveränderter
Reduktion nicht sicher. Power-Reduktion darf nicht stillschweigend
umgestellt werden. Projektion am echten isolierten SDK-Export im
Restore-Drill; keine Konvertierung, F1-/Slashing-Rundungen, Indizes,
opaque state und koordinierter Upgrade-Handler offen.

## Entwicklungsnachtrag 121–135 (Advanced Economy)

100er-Creator-Fenster auf **Emissionsordinalen**, nicht festgelegten Chain-
Slot-Referenzen. Lücken, Doppelabrechnung und Mischung mit der bisherigen
ungefensterten Volume-Studie werden abgelehnt. Budget maximal 13%-Anteil
des betreffenden Fensters, zusätzlich vorhandene Reserve und Gebühren-
Deckel aus bestehender volume_awards-Logik. Keine dynamische zusätzliche
Inflation, keine Änderung der 100-Mrd.-Bruttogrenze/2%-Rarity-/90:10-Humanity-
Regel. Epochengrenzen nutzen bestehenden 95-Jahre-Kandidaten, kein neuer
Konsens-Blockcap. Erster Creator-Vesting und 1000-INPI-Fee bleiben aus
Distribution V2. Quadratic-Matching-Kandidat: gruppierte Integer-Wurzeln,
separat finanzierter Matching-Reserve, globaler Gruppencap, Projektcap,
keine authentifizierten Identitäten oder Spendeneinzahlungen. Matching
ist kein Humanity-Settlement; kein Zugriff auf Humanity-Topf. Buyback-
Burn nur aus vorfinanziertem synthetischem Inventar mit Receipt-Replay-
Guard; kein tatsächlicher Kauf, keine externe Kaufpreisabrechnung.
`crosschain_coverage.py`: Ein-Asset/Simple-Hop-Modell für native Escrows,
remote Vouchers, Pending Send/Return, Ack/Timeout. Native Supply zählt
Escrow einmal; Voucher sind keine neue native Ausgabe. Keine echten
IBC-Proofs oder Relayer, keine Eureka-Verbindung oder Multichain-AMM.
Bestehendes IBC v1/v2/ICA-Wiring bleibt unverändert. Neue Tests/CI offen.

Zusatz 121–135: QF-Contribution-IDs werden auch über mehrere Runden
hinweg gegen Replay gesperrt. Der vorhandene Disposable-HTTP-Probe
verwendet den echten Genesis-Membership-Proof für Origin-Descriptor
0 und 999999, mit explizitem Drill-Netzwerklabel. Genesis-Proof allein
authentifiziert dieses Netzwerklabel nicht. Kein NFT/Creator-Claim.

157–175: compiled architecture and actual disposable SDK export are now
reviewed together by production_readiness.py. Both existing factor
projections remain read-only; state module set and denom paths reported.
Native unit choice, historical issuance, F1 claims, voting power and
coordinated migration remain blocked. No live INPI mint.


## Verbindliche Zielrichtung 22.12.2026 — P0

[**P0 / RELEASE BLOCKER — Critical Production Masterplan**](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). 18 Dezimalstellen sind bestätigt; sechsstellige historische Studien bleiben reproduzierbar, sind aber keine alternative native Produktionspräzision. Epoche 1 beginnt nach Genesis; weitere Halvings sollen am Abschluss einer fortlaufenden Reihe erfolgen, Rarity V1 und der 2%-Pool werden über verifizierte neue Bereiche fortgesetzt. Der bisherige feste 499.320.000er-Ordinal ist nicht quadratisch; reihenangepassten Emissionskalender, Gross-Cap, Rundung, Reward-Ordinal und native SDK-Power gemeinsam neu abnehmen. Historische Tabellen bleiben Referenz des alten Modells. Noch keine aktive Geldpolitik oder Denom-Migration.

P0 candidate native_row_economy.py introduces 18-decimal row-aligned epoch
arithmetic separately from historical 95-year models. Reuses distribution
split and cap; Go offchain/monetary checks independent vectors. No SDK mint
changes. Hypothetical 100M Genesis allocation used only for scenario reports.

Native SDK wide-integer fixture uses denom fixture and tests Coin JSON
strings at 18-decimal scale, plus candidate power quotient. This does not
select the final bank denom or change the actual SDK power reduction.

P0 SDK fixture: native_monetary_test.go uses the existing SDK BankKeeper
and cached state, fixture-only denomination and existing module permissions
in a disposable app. Separate gross and burned counters, late failure,
Rarity fund state and Humanity settlement are exercised; not a new live
module or native denomination selection.

SDK laboratory also tests partial final issuance of 101 base units at the
cap and no remint after burn. Open synthetic Rarity fund survives a
candidate halving and isolated DB restart. No live height/ordinal rule.

Native wide drill is a separate disposable uinpi candidate with display
inpi, exponent 18 and existing 10^6 SDK reduction. It observes actual
staking and F1 reward state without choosing the production denomination
or validating a new reduction. 10^18 reduction remains an open blocker.

Separated keeper candidate implements single-block emission only, with
own proposed module names and cached bank port. Reserve spend and other
burn operations need a separately integrated counter/authority path before
activation. The existing actual SDK laboratory remains intact.

Isolated P0 overlay uses actual SDK module-account permissions with legacy
mint disabled and actual 10^18 process-local reduction, native delegation,
F1 and slash tests. Not production wiring. Persistent eligibility admission
consumes tx/owner/index keys without payout. No claim amount or new burn
counter authority authorized.

Keeper candidate: ExternalBurned counts verified privileged staking burn
operations separately from scheduled issuance burns. Same-cache exact
supply delta, persistent operation ID and rollback; cap remains gross.
Current-height SDK slash only tested, other paths require full burn
coverage. Not a generic reconciliation API or public message.

Test-only overlay now replaces the SDK MintFn rather than manually
calling emission between blocks. Genesis/init height 1, start at 2 in
fixture, single-block emission, restart and gross/net counters checked.
This does not register the candidate in the regular daemon.

Shared external burn accounting now includes explicit privileged voluntary,
Humanity and approved governance/fee module burn methods. New Rarity
vault reserves funded signed admissions atomically, permanent slot keys,
fixed recipient and expiry. No public or live policy wiring.

A separate four-validator native monetary network rehearsal now uses
short-lived guarded overlay, actual native reduction, automatic MintFn,
historical bank reserve/supply cross-check and outage/restart. This is
not a production testnet launch or final economic policy.

Native candidate adds current-ordinal validator reserve allocation to SDK
F1 distribution through privileged atomic callback. Single-validator
actual payout test, not yet approved multivalidator allocation policy.

Native network candidate now allocates current ordinal validator share via
SDK FinalizeBlock previous decided commit votes, only commit signatures,
exact weighted allocation and deterministic remainders. Isolated overlay,
not productive wiring; final timing and eligibility policy remain review.

Isolated SDK actual Rarity payout candidate at canonical slot 108 and
consecutive ordinal mapping; signed receipt + exact balance delta and
actual bank reserve/claim. Separate native network signed paid transfer
and header receipt verification; common real-network Rarity execution
still open. No policy changes to existing signed receipt requirements.

Privileged execution recorder candidate derives receipt directly around
actual SDK ante/post transaction paths; success-only persistent proof
and historical resolver. Isolated SDK payout uses persisted receipt and
committed Pyramid score, no manual fund observation. Native network
proves stored receipt against signed AppHash alongside four balances.
Public claim/auth wiring and multi-validator funded payout still open.

Native migration rehearsal now includes a real signed F1 withdrawal in
the disposable converted SDK successor, reconciles actual payout with
historical reward/outstanding state and checks unchanged supply and
post-withdrawal re-export. This does not resolve source precision,
opaque state, all historical F1 rounding scenarios or same-chain upgrade.

Guarded native network candidate exercises actual slot 108 via
pre-signed transfer, detached receipt signature, atomic singleton
reservation and payout, failed signature/replay and signed AppHash fund
proof. Fixture-only memo carrier is not a public claim message or approved
fund selection policy. CI required, production unchanged.

Strict historical receipt census, complete signed batch reservation,
actual historical-slash adapter (supply and both staking pools),
versioned monetary state migration and shared native block settlement
adapter added as candidates. No final budget, liveness or general Msg
policy approval; no live migration. See Masterplan H1–H4/H9.

Staged SDK Rarity service candidate has actual protobuf signer descriptors,
authority-only complete fund registration and owner-only Claim message.
Amounts and recipient from Keeper entitlements. CI generates outside the
checkout and exercises two real signed transactions, omission, unauthorized
registration, both signed claims and replay in the native ABCI fixture.
No ordinary daemon route or policy activation.

Native burn passport v2 preserves exact operation identity and supply
conservation facts in the existing replay store. Bounded audit compares
all present external records with ledger counters and independently
reprojects regular emission burn. Legacy provenance stays explicitly
incomplete. No automatic universal capture, no live route.

Confirmed native singleton network settlement (65b0ce0) retained.
Additional regular protobuf Msg network variant and restricted full-block
receipt proof candidate verify all two successful native transactions,
canonical complete owner roster and two fixed 1-INPI claims. No public
policy activation or general completeness proof for other transaction
classes. See Masterplan. CI pending.

Rarity deadline processing candidate: persistent ordered expiry index,
bounded deterministic per-block release of held (not paid) reserves,
legacy explicit bounded rebuild and no payout after expiry even with
backlog. Fresh isolated native settlement calls the bounded sweep.
Supply and bank balance unchanged by release. CI pending.

Historical redelegation slash SDK regression and bounded read-only
VerifyBlockSettlement added. Source/destination slash deltas, old unbonding
exclusion and exact net/gross conservation; detects unbooked net supply
changes, but does not replace universal bank interception. CI pending.

Native Monetary AppModule candidate registered via SDK runtime in guarded
four-validator network with explicit BeginBlock/EndBlock order and
consensus version 1. Legacy mint callback no longer emits money; module
calls existing atomic settlement and verifies final supply. ModuleManager
negative test rejects unbooked burn. Version map and observations checked
on all peers. Full monetary export/import, universal burn interception
and separate release activation remain open; CI pending.

Bounded exact monetary store export/import candidate preserves canonical
KV bytes and requires independently retained archive pin, identical
height/chain/denom and existing bank backing, empty target, burn and
rarity-reserve audit and byte-identical re-export. It is not a full SDK
Genesis export or independent AppHash proof. No live migration.

SDK module V2 successor and registered 1->2 migration candidate now use
actual ModuleManager.RunMigrations under the isolated x/upgrade handler.
Exact height and source-version guard, V2 state required and other
module versions preserved. No production activation; CI pending.

Restricted BankKeeper burn gateway candidate for staking and governance
ports: positive native burns only, FinalizeBlock/current ordinal, exact
module/supply deltas, persistent accounting sequence and passports,
atomic failure, explicit mint denial. Actual SDK bank regression and
archive sequence preservation. Not yet injected into consumer keepers;
not universal interception or upstream authorization. CI pending.

Restricted SDK consumer bank ports and actual staking/gov constructor
rehearsal added: historical slash through the port compared with the
existing operation adapter, governance deposit charge/refund and empty
no-op in discarded caches. Cross-source burns rejected, mint not exposed.
Actual app dependency injection and authenticated decision paths remain
open; CI pending. No live change.

NativeBurnDI candidate registers exact staking/gov bank interfaces
before raw bank providers in guarded runtime overlay. Signed governance
submission/cancellation and real injected staking keeper regression,
ordinary daemon and four-validator integration not changed. CI pending.

Monetary archive page transport candidate adds ordered row segments with
separate manifest pin, previous-page links, exact V1 reconstruction and
existing atomic import checks. V1 aggregate limits remain; streaming
large-state export/import remains open. CI pending.

Governance burn proof candidate verifies actual signed successor,
transaction result, prior/after ledger and SDK supply, passport and
sequence at six exact KV memberships in the existing native fixture.
No universal burn coverage or independent trust. CI pending.

Supply-path review candidate: run from chain/ with go run -mod=readonly
./cmd/supplypaths. AST inventory of selected mint/burn/supply references
in pinned daemon dependencies and untagged monetary candidate, grouped
for review, source digest and explicit exclusions. Not a complete call
graph or runtime coverage proof. H2.5/H2.7 remain open; CI pending.

Guarded native IBC transfer bank port candidate separates canonical voucher
mint/burn from native supply, with actual SDK escrow/unescrow and voucher
accounting regression in temporary runtime overlay. No native mint/burn
through ICS-20 port, no gross-cap changes or voucher burn passport.
Real cross-chain packets, trace/timeout proofs and production wiring remain
open; CI pending.

Supply-path registry candidate now attaches a source-bound review ID to
every lexical reference, with related test paths and explicit outstanding
obligations. No automatic coverage claim, all entries open; CI retains
full per-revision JSON artifact. Real packet lifecycle and production
supply certification remain open. No live change.

Two independent disposable SDK app databases now have an ICS-20 callback
lifecycle regression candidate: actual transfer/receive/ack/timeout
accounting, trace, partial/full return, both native and voucher refund
branches, invariant conservation on both sides. Direct callbacks are
not relayed IBC packets or core proof/replay verification. CI pending.

IBC Core regression candidate: actual packet membership, acknowledgement
membership and receipt nonmembership from committed SDK store proofs,
07-tendermint client anchored explicitly to fixture root, real core
receive/ack/timeout and replay checks before callbacks. Fixture-installed
channels and initial client; no authenticated header update or real
relayer yet. Native supply and escrow/voucher reconciliation. CI pending.

IBC Core test candidate now advances from a prior SDK trust root via a
signed adjacent 07-tendermint header update using the disposable actual
genesis test validator, with signature/root tamper rejection. Header
metadata outside fixture root/identity/height/time/validator set is
synthetic. Full handshake, independent validator network and real relay
still required. CI pending.

Separate weighted Tendermint light-client regression candidate adds real
fixture signatures at 7/12, 8/12 and 9/12 voting power and adjacent
validator rotation. Synthetic chain/root/header metadata; not proof of
independently operated consensus. No bank mutation or release activation.
CI pending.

Bilateral connection and ICS-20 channel handshake candidate uses actual
SDK state transitions, eight committed membership proofs and adjacent
signed fixture client updates, with negative path/version/replay checks.
Explicit initial trust, synthetic header metadata and direct handlers;
not a network relayer or signed transaction admission. CI pending.

Regular native CometBFT checkpoint rehearsal also exercises actual
07-tendermint client update with consensus-produced adjacent headers and
three committed Monetary memberships (ledger, bank supply, rarity reserve),
with signature/root/path/value negative checks in discarded historical
SDK cache. Candidate CI pending; no independently operating destination
chain or live migration.

Bilateral native client candidate: two disposable real CometBFT engines
with distinct chain IDs and keys, signed client creation/update via
local RPC in both directions, committed three source Monetary proofs
and destination consensus-state membership. No packet relay or
independent operators. CI pending.

Bilateral native handshake candidate extends the committed-client test
with signed connection/channel transactions, real successor proofs and
client updates, both OPEN states and native supply conservation. Same
isolated process and fixed validator sets; no packet relay yet. CI pending.

Signed native bilateral ICS-20 round trip candidate extends the actual
OPEN channel fixture with 100 base units outbound and partial/full
returns of 30/70, actual committed packet and ack proofs, duplicate
relay no-op conservation and exact native ledger reconciliation.
Timeout proof at real network level and external relayer remain open.
CI pending; no live change.

Signed bilateral timeout candidate extends the actual round-trip
rehearsal with native escrow refund and returning voucher remint after
exact signed timeout heights and real receipt nonmembership. Early
proof and duplicate refunds checked; no change to gross issuance.
Network error acknowledgement and external relayer remain open.
CI pending, no live change.

Signed bilateral error-ack regression candidate exercises native escrow
refund and voucher remint via genuine committed error acknowledgements.
Event bytes must match the signed commitment; forged success and duplicate
refunds are checked. Actual network timeout test passed on e89fa30.
New CI pending; external relayer and independent operators remain open.

Supply certificate review candidate binds actual CI fixture summaries
(bilateral packet/refund evidence and two-binary migration) and source
inventory by exact artifact hashes, revision and CI run/attempt. All
lexical review sites remain open; no independently authenticated execution,
raw proof replay or production authorization. New CI pending.

Bilateral IBC fixture candidate now uses distinct loopback HTTP JSON-RPC
endpoints for signed transactions, header/proof transport and receipt
events. Direct SDK reads remain test assertions. Supply certificate
records that restricted transport; external relayer and independent
processes remain open. No public RPC or live change; CI pending.

Separate-process IBC client candidate runs two real disposable consensus
workers and a distinct signing controller. Signed client creation/update,
committed client/consensus-state proofs and six source Monetary proofs
cross loopback HTTP. Full packet lifecycle remains the existing same-
process HTTP regression; separate-process packet relay and standalone
relayer not yet claimed. New CI pending; no live change.

Separate-process IBC handshake candidate extends the proven committed
bilateral client regression with eight signed connection/channel
transitions, eight source memberships, sixteen client/consensus and
twelve Monetary memberships. No connected controller SDK app; actual
remote Msg execution and signed historical proofs. Full packet lifecycle
across OS processes and standalone relayer remain open; CI pending.

Separate-process native ICS-20 round-trip candidate extends the proven
signed worker handshake with three success-path packet cycles (100 base
units, return 30+70), historical bank/escrow/voucher and Monetary proofs,
absence after acknowledgement and replay conservation. Timeout and error
ack refunds remain covered by the same-process HTTP fixture. No live
change; standalone relayer and journal still open. CI pending.

Offline relay journal candidate retains pinned packet identity, claimed
send/receive/ack/timeout evidence and prepared transaction hash in a
transactional SQLite history. Conflicting observed settlement is retained
and new preparations blocked pending manual reconciliation. It never
broadcasts, authenticates proofs or automatically retries. Future relay
integration and separate-process refund scenarios remain open.

Separate-process refund candidate extends the accepted signed round trip
with native and voucher timeout and error acknowledgement refunds.
Actual receipt absence, signed height deadline, exact error ack commitment,
forged success rejection and duplicate refund conservation checked through
RPC historical proofs. New CI pending; no live changes or release approval.

Portable offline relay journal export/restore preserves the exact pinned
ordered history and unresolved intents in a fresh SQLite database.
Reject altered archives and existing targets. This does not authenticate
underlying chain claims or authorize automatic retry. CI pending.

Separate-process CI packet evidence import candidate binds 19 observed
transitions and seven terminal packets to portable offline journal rows.
Go captures actual historical proof bytes/signed successors; Python
checks report/packet/ack identity and lifecycle but does not independently
verify consensus, proof cryptography or transaction inclusion. Rebuild and
compare journal status in CI; no retry or live broadcast. CI pending.

Disposable prebroadcast relay intent candidate persists the exact signed
hash before valid receive/ack/timeout, checks it from a new journal
subprocess, and reconciles the actual verified fixture observation.
31 rows (12 preparations + 19 observations), portable replay and
observation comparison; no stored signing keys, automatic retry or
standalone production relayer. CI pending.

Disposable pre/post-broadcast interruption candidate: known pre-send
exit then explicit first submission; after committed send, discard child
receipt and recover exact tx inclusion and deterministic result via signed
headers, with no retransmission. Persisted intent binding retained.
No mid-flight or controller crash claim; CI pending, no live change.

Correct the fixture's Go/Python snake_case response decoding; absent
safety flags now fail closed. Add offline writer abrupt-exit regression
with one reviewed pending intent and fresh subprocess readback. This is
not a mid-flight network failure or production authorization. CI pending.

Supply review candidate now binds separate-process relay recovery,
including exact interruption receipt references and reconstruction of
both observed and prepared journals, to the source-bound certificate.
Historical three-input review remains supported; CI requires process
report. This does not confer production authorization or independent
proof verification. New CI pending.

Offline relayverify candidate rechecks exported packet-state ICS23 proofs
and signed successor headers against separately pinned fixed fixture
validator public keys. Scope is 19 observations (22 memberships and nine
nonmemberships); no independent chain trust or transaction inclusion
claim. Existing certificate review remains separate; CI pending.
