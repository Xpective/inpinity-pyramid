# INPINITY Exchange & Liquidity Growth Vault — V1 research

20.12.2026 · Ergänzung zu Idee 399 · DRAFT / keine Aktivierung.
Projektinhaber wünscht als Szenario 1.000.000 INPI / 500 USDC,
schrittweisen Aufbau in Richtung 5.000 EUR Poolwert, anteilige
Einnahmen und später eigene Chain-Liquidität für Creator-Projekte.
Dies ist keine Freigabe eines öffentlichen Verkaufs oder einer
Gebühren-/DEX-Regel. Kein Konto, keine Zahlung, keine Token-Ausgabe.

## 1. Drei Finanzierungswege, nicht vermischen

- Swap: Käufer erhält bestehende Pool-INPI; USDC hinein, INPI hinaus.
  Kein garantierter Poolzuwachs. Der Gegenwert ist volatil.
- Begrenzter Reserveverkauf: Käufer erhält INPI aus genehmigter
  Verkaufstranche; Nettoerlös wird zweckgebunden für proportionalen
  Liquiditätsaufbau reserviert. Verkauf und Matching nutzen **verschiedene**
  INPI aus der 100-Mio.-Genesis-Reserve, keine zweite Emission.
  Verkaufspreis, Tranche, Teilnehmerrechte, Fristen, Kosten, Rückabwicklung
  und Rechtsprüfung vorab. Kein dauerhafter Fixpreis gegen Marktpreis.
- Public LP: Teilnehmer zahlen beide Assets im aktuellen Verhältnis
  ein und erhalten anteilige einlösbare LP-Rechte. Kein Tokenverkauf,
  keine zugesicherte Rendite. Seed-LP bleibt separat gesperrt.

## 2. Zahlenbeispiel (USDC, keine EUR-Umrechnung)

Start: 1 Mio. INPI und 500 USDC, Spot 0,0005 USDC/INPI,
rechnerischer Gesamtwert zum eigenen Spot 1.000 USDC.
Ziel: 2.500 USDC Gegenreserve / 5.000 USDC Spot-Poolwert.
Bei konstantem Preis, vollständiger Nachfrage und ohne Kosten:
4 Mio. INPI verkaufen für 2.000 USDC, dazu weitere 4 Mio. INPI
aus separater Reserve zur Poolpaarung. Ergebnis 5 Mio. INPI /
2.500 USDC, 4 Mio. INPI bei Käufern, 91 Mio. ungenutzte Reserve.
100 Mio. = 5 Mio. + 4 Mio. + 91 Mio. Kein Minting.
Das echte EUR-Ziel setzt einen externen Wechselkurs voraus.
Eigenes Spot-TVL ist keine unabhängige Bewertung oder auszahlbarer
Betrag. Swaps, Spread, Gebühren, Nachfrage und Preise verändern das
Ergebnis. Bei Kosten zählt der tatsächlich verfügbare Nettoerlös,
nicht die Bruttozahlung. Alternative: 4 Mio. INPI und 2.000 USDC
von Public LPs, ohne Reserveverkauf; LPs besitzen ihre Einlageanteile.

## 3. Zielarchitektur

```mermaid
flowchart TD
    U["Käufer: USDC / BTC / ETH"] --> G["Geprüfter Gateway / externe Abwicklung"]
    G --> S["Autorisierte Reserve-Verkaufstranche"]
    S --> T["INPI an Käufer"]
    S --> V["Gebundener Nettoerlös"]
    R["Separater INPI-Matching-Bestand"] --> P["INPI / USDC AMM"]
    V --> P
    P --> L["Gesperrte Seed-LP-Rechte"]
    LP["Public LP: beide Assets"] --> P
    P --> F["Einlösbare Public LP-Rechte"]
    C["x/creator + x/tokenfactory"] --> D["Weitere Creator-Pools"]
    D --> P2["Optionaler Multi-Hop Router"]
    P --> P2
```

Eigene DEX-Schicht als Architektur-Kandidat, z.B. x/liquidity bzw.
x/amm erst nach Prüfung vorhandener SDK-kompatibler Module.
x/tokenfactory erzeugt/verwaltet Creator-Denoms, SDK bank hält
Balances, AMM besitzt Pool-State, LP-Supply und Lock-Vertrag.
Keine doppelten State-Owner, kein leerer Scaffold.
Zunächst ein Paar mit Testassets; erst später permissionless
Creator/INPI und nach Freigabe weitere Quote-Assets. Jeder Pool
separat bilanziert. Kein Anspruch auf Genesis-Reserve für Creator.
Routing Creator A -> INPI -> USDC erst nach Slippage-/Mehrhop-Tests.

Externes BTC/ETH kann nicht als nativer Assetbestand auf Inpinity
erscheinen. Bevorzugt V1: ein rechtlich und technisch geeigneter
externer Dienst wandelt auf Nutzerauftrag in USDC um; anschließend
unterstützter, auditierter IBC-/Bridge-Pfad. Keine fremden Gelder im
privaten Wallet, keine fingierten BTC/ETH-IOUs. Origin, Denom-Trace,
Finalität, Replay und Rückzahlung bei Fehlern vor Integration.
Circle CCTP unterstützt ausgewählte Domains; daraus folgt keine
direkte Unterstützung von Inpinity. BTC-/ETH-Quote-Pools erst nach
eigenem Threat Model und Genehmigung. Liquidität nicht zu früh auf
kleine fragmentierte Pools aufteilen.

## 4. Gründervergütung und transparente Reinvestition (Entwurf)

LP-Erträge proportional zu tatsächlich eingebrachtem Kapital und
LP-Rechten; Gebühren gesperrter Seed-LP verbleiben im Pool.
Separat ausgewiesene Betriebsvergütung aus genehmigten
Protokollgebühren ist möglich, kein privater Zugriff auf Poolprincipal
oder zweckgebundene Verkaufserlöse. Kein garantierter Ertrag.

Beispiel 0,30% Swapgebühr: 0,25% LP, 0,05% Protokoll.
Von letzterer illustrativ 70% Growth Vault, 20% Betrieb/Entwicklung
(inkl. genehmigter Gründervergütung), 10% Humanity Fund.
Bei 10.000 USDC äquivalentem Volumen: 30 Gebühren, 25 LP,
5 Protokoll, davon 3,50 Growth / 1 Betrieb / 0,50 Humanity.
Kein automatisches Anrecht des Gründers auf Betriebsbudget, keine
doppelte Gebührenbuchung. Charity-Basis gesondert entscheiden;
der 10%-Reward-Kandidat bleibt unverändert. Gebühren je tatsächlichem
Asset, kein erfundener USDC-Bestand. Ohne Volumen kein Fee-Ertrag.
Growth Vault paart nur verfügbare Assets zum aktuellen zulässigen
Verhältnis; keine Preisstützungsgarantie, kein automatisches Minting.

## 5. Gates und Risiken

1. Offline-Modell und Reservebuchhaltung; keine Live-Ausführung.
2. Creator-/Tokenfactory-State-Vertrag und SDK-Bank-Invarianten.
3. Isolierter AMM-Keeper oder geprüfte Integration, Testassets,
   LP-Ownership, slippage/min-out, deadlines, atomic rollback, Lock,
   Bank-Supply, Rundung, Manipulation/MEV und unabhängiges Audit.
4. Rechtsprüfung (u.a. EU MiCA, öffentliche Angebote und ggf.
   Krypto-Dienstleistungen, Steuern, AML und Verbraucherschutz).
   Kleine Beträge sind keine pauschale Ausnahme. Vor öffentlichem
   Fundraising tatsächliche Zulässigkeit und Offenlegung klären.
5. Bridge-/IBC-Sicherheit, Liquiditäts- und Exit-Stresstest.
6. Erst bei ausdrücklicher Freigabe und unabhängiger Prüfung realer Pilot.
   Kein Rendite-, Preis-, TVL- oder Kapitalrückzahlungsversprechen.

Referenzen: [Bootstrap](INPI_LIQUIDITY_BOOTSTRAP_V1.md),
[Economy](INPI_ECONOMY_ENGINE_V1.md),
[Creator](CREATOR_REGISTRY_V1.md),
[Module Architecture](MODULE_ARCHITECTURE.md),
[Uniswap Pool Mechanics](https://developers.uniswap.org/docs/protocols/v2/concepts/pools),
[Circle Supported Domains](https://developers.circle.com/crosschain-transfers/supported-blockchains),
[MiCA](https://eur-lex.europa.eu/eli/reg/2023/1114/oj/eng).

## 6. Offline-Abnahme

```bash
python3 -B -m unittest discover -s chain/scripts -p test_liquidity_growth_study.py -v
python3 -B chain/scripts/liquidity_growth_study.py --target-quote-units 2500000000
```

Nur idealisierte, konstante Preisrechnung mit 18/6 Dezimalstellen,
keine Verkaufsausführung, AMM-Transaktion oder Gebührensimulation.
Einheiten als Dezimalstrings; getrennte Sale-/Matching-Budgets.
Die bestehende Liquidity Study bleibt der Swap-/LP-Kandidat.
Keine neue nummerierte Chain-Idee, 400 bleibt Tokenfactory.

## Bestätigte Entwicklungsrichtung 20.12.2026

Lokale Abnahme `82b8bff`: 69/69 Skripttests, Audit 234/234, Node 10293.
Projektinhaber nimmt die Kombination als Entwicklungsbasis an und
wünscht Validator-/LP-Staking, Creator-Pools, zusätzliche Quote-Assets
und kontrollierte AI-Treasury. [Erweiterung](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md).
Keine produktive Gebühr, Verkaufstranche oder Handelsfreigabe.


### 23.12.2026 — Contributor Waves / sieben Jahre

[Contributor Liquidity Waves V1](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md) konkretisiert das neue Startziel
20.000 USDC netto, 40 Mio. Genesis-INPI bei bisherigem Modellspot, 1.000–4.000
Contributors und maximal 7 % des 10%-Chain-Creator-Vaults. Sieben jährliche
Matching-Obergrenzen, 20 harmonisierte Anforderungen, vier Offline-Szenarien
und drei Pflicht-Testphasen. Kein zusätzlicher Reserveverkauf, keine Änderung
von Cap oder Emission; bisherige kleinere Seed-/Sale-Szenarien bleiben
historische Alternativen. Keine wirtschaftliche Aktivierung ohne Rechts-,
Sicherheits- und Mainnet-Freigabe.


### Permanent Liquidity Growth Vault — Variante A (23.12.2026)

Die zentrale [Liquiditäts-MD](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#12-permanent-liquidity-growth-vault--bestätigte-variante-a) enthält jetzt die bestätigte Entwicklungsrichtung: 5 % innerhalb der bisherigen 45%-Validator-Emissionsallokation (42,75 F1 / 2,25 Permanent Vault bei 100 INPI Reward), 15 Mrd. absolute Zielobergrenze, getrennte Genesis-/Permanent-/Contributor-Bestände, atomare proportionale Paarung mit tatsächlich freier Quote. L01–L20 und LV01–LV22 gemeinsam berücksichtigen. Keine automatische Zuführung, keine Doppelzählung der AMM-Quote, kein Preisziel. 20k Genesis-Pilot und 50k/100-Nutzer-Deployment-Kandidaten unterscheiden; Akkumulationsbeginn und Cap-Buchungsregeln separat freigeben. Alle drei T-Phasen erweitert, keine produktive Aktivierung. Die älteren Seed-/Sale-Szenarien sind historische Alternativen.


### LV23–LV25 — produktfinanzierte Liquidität und Sicherheitsreserve (23.12.2026)

Die [zentrale Liquiditäts-MD](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#13-produktfinanzierte-liquidität-validator-sicherheit-und-auktionen--lv23lv25) umfasst jetzt 45 lokale Anforderungen (L01–L20, LV01–LV25). LV23 trennt INPI/USDC-Matching von Creator-X/INPI und echte Nettoerlöse von LP-Beständen. LV24 spezifiziert einen getrennt finanzierten Validator-Sicherheitsfonds, keine Darlehen aus dem Permanent Vault. LV25 bleibt optionales, separat freizugebendes Auktionslabor mit Testassets; kein automatischer Tokenverkauf. Mathematisches Depth-Gate ergänzt die 50k-Zwischenschwelle. Variante A, Genesis-Waves und Contributor-Budget unverändert. T1–T3 erweitert; keine Aktivierung.


### Adaptive Pi-Phi Liquidity Protocol — LV26–LV49 (23.12.2026)

Die [zentrale Liquiditäts-MD](INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md#14-adaptive-pi-phi-liquidity-protocol--lv26lv49) umfasst nun 69 lokale Anforderungen (L01–L20, LV01–LV49). 24 neue Hybrid-/Adaptive-Sicherheitsanforderungen: fünf Faktoren 0/0,3141/1/1,618/3,141 %, 70/20/10-Bucket-Kandidat, Zero-Bonus-Referenzoutput, exakt finanzierte Ausgabecaps, Gebührenparität, LP-Benefit-Firewall, signierte Nutzerbedingungen, getrennte Asset-/State-Owner und versionierte Governance. Default OFF; nur separat genehmigte Ausnahme von rein proportionalem Matching, keine Preisstützung, keine doppelte Quote-Buchung und kein zusätzliches Minting. 15 isolierte Integer-/Rückverkaufsvektoren als Teilnachweis; vollständige T1–T3 offen. Variante A und Contributor-Budget unverändert.

### P9 — ordinary swaps, proportional LP and funded seed (24.12.2026)

Existing Python constant-product/fee-split model and Go hybrid-buy pricing are reused in Go liquidity_pool_review.go: normal buy/sell full-input 30 bps pricing, floor 5 bps protocol fee in input asset, no vault draw. LP add must match exact reserve ratio, positive min shares; withdrawal uses supplied holder spendable public shares, respects aggregate lock and positive minima. Snapshot and actual LP supply/custody must agree; VerifyLiquidityLPDelta is a narrow pool-delta review, not holder authorization. ReviewLiquidityLPCoverage now rejects public LP for hybrid with an error, matching its existing regression and fail-closed intent; public LP remains allowed in normal AMM reviews. No new state owner, pool registry, SDK execution or permissions.

Funded micro-seed review uses the existing exact-cap recovery validation and actual validator funding delta, full protocol LP custody, approved flag, exact proportional quote and existing hybrid Spend. 10 ppm intent never adds capacity or credits. Post-review verifies actual LP reserve/supply/custody and hybrid bank balance; host must additionally authenticate reward and policy, obtain real quote source/ownership and reconcile all bank debits atomically. No actual LP lock enforcement, public order auth, cross-pool persisted budget, creator denom routing or bridge integration yet. CI pending.

P9 follow-up: VerifySeedDepositDelta now also compares exact funded hybrid debit, actual quote source debit, pool reserve credits, unchanged base and quote supply, unchanged other vault/validator balances, and aggregate account balances against both asset supplies. Host still binds distinct accounts, independently authenticates quote/reward provenance and recomputes the plan, enforces locks, and commits globally shared state atomically. Authored negative cases cover missing/incorrect quote debit, quote-supply mutation and native-supply/validator mutation. Separate actual local Python integer arithmetic check: 3024 scenarios PASS (2000 buy/sell product and rational-output comparisons, 1000 proportional LP mint/withdraw, 24 seed/cap cases). This was independent arithmetic, not execution of Go source or SDK integration; full CI pending.

### P10 — public exit versus protocol protection
New review functions separate public LP redemption from protected subsidy pause, verify holder LP debit and underlying credits against an independently recomputed proportional plan, preserve locked shares and underlying supplies, and prepare explicit 180/365-day term-release checks. Protocol permanent custody cannot be released through this term review; actual lock provenance, account binding, signer and persistence remain future host obligations. No automatic freeze of third-party balances and no price guarantee.

### K1 follow-up — actual AMM, liquidity and risk source tests (24.12.2026)
Base 6efbeddd64df85bfba69067da6e60b6351e29dcf. Repository-checks 51466875723 completed success; 51467317328 in progress at initial observation; Go 51467317308 queued. Local Go 1.23.2 standalone source reconstruction (temporary module, no SDK or external dependencies): exact Git blobs verified for the 20 monetary source/test files and 3 geometry dependencies used. Initial expanded 12-test run reproduced TestLiquidityLPCoverage failure: P9 had incorrectly changed the return convention for a consistent public LP snapshot. Restore false,nil for valid but not fully locked LP; malformed/mismatched state still returns error, all protected callers check both error and eligibility. This corrects the earlier P9 claim that the test required an error for public LP. Added explicit protected-order public-LP normal fallback/strict refusal and funded seed refusal tests. No policy or monetary change.
Actual final local run: `GOTOOLCHAIN=local GOMAXPROCS=2 go test -count=1 -v .` 18/18 test functions PASS, including funding recovery, exact cap tail, budget periods, ordinary and hybrid swaps, Ed25519 observation/order signatures, cursor replay, proportional LP, funded seed, circuit latch, public exit/term lock and malformed risk recovery. `go vet ./...` and `go test -race -count=1 .` PASS in the same standalone module. Corrected local tested blobs: liquidity_backing.go 5a361c654553bc7a17f7bf406294fec1130e92fd; liquidity_order_test.go 4a8d7bff00b9022c6b9e4dad672accc8ddf0fcdf; liquidity_pool_review_test.go 1d8f436fa11ef0a9115d7d6970784ff802d12f19. No full Go 1.26.11/SDK run or live financial operation. Inspection of 13 named adjacent liquidity SDK/proof Go files found no direct ReviewLiquidityLPCoverage invocation; not an exhaustive whole-repo call graph. K1 remains open pending full Go CI; no formal gate closure, migration or activation.

### Owner decision 24.12.2026 — exact fresh Genesis total and revenue-funded liquidity

The project owner explicitly selects the K2.2B exact Genesis threshold and gradual funding as USDC or other receipts arrive. New planned **total** Genesis = **133,029,919.700542365143803014 INPI** = 133029919700542365143803014 uinpi. This is not an extra mint on top of existing Genesis, not a balance in a live wallet, and not approval of individual accounts. Existing Halving schedule = 99866970080299457634856196986 uinpi; combined theoretical lifetime gross = 100000000000000000000000000000 uinpi (100B INPI). Burn never restores issuance capacity. No change of row boundaries or block allocation percentages.

Conservative implementation decision pending exact allocation approval: reserve the ENTIRE planned Genesis total against the cumulative 15B protocol liquidity principal ceiling, including any Genesis stake needed, until bonded and custody allocations are separately reconciled. Maximum additional counted principal = **14,866,970,080.299457634856196986 INPI** (14866970080299457634856196986 uinpi). Reservation is not actual liquidity, funding or approval. Keep former 100M matching ceiling and 40/10/10/10/10/10/10M tranche ceilings as provisional ceilings, not mandatory disbursements. Remaining 33,029,919.700542365143803014 INPI above that ceiling is not automatically spendable; final validator stake, other authorized allocation and segregated reserve must sum EXACTLY to Genesis target. Do not promise all Genesis coins are in the LP while validator stakes also exist. Existing 100M Genesis and 14.9B remaining-cap scenarios, historic projections and v1 review manifests remain reproducible historical examples, not current planned release parameters. New v2 review pins exact revised capacity, native uinpi and all existing policy constants. Future release must explicitly use v2; legacy reviewers remain laboratory only and do not by themselves enforce the new release plan.

Funding sequence: keep unpaired INPI in segregated approved custody; record genuinely received, finalized, authorized net quote receipts in a separate account, with unique receipt ID, denomination/issuer, source, chain/transaction and amount. USDC must be authentic and spendable; BTC/ETH or other approved revenue must be separately authenticated and either converted to approved quote net of costs or used in a separately approved backed pair. No fabricated quote, credit for unconfirmed receipts, double-count of swap proceeds already belonging to AMM/LP, trapped operational budgets or existing contributor claims. Actual positive proportional deposit only when both asset balances, applicable tranche/cumulative capacity, risk and price checks, LP lock, authorization and atomic bank settlement are verified. Preserve previous 20k USDC pilot and 50k Permanent-Vault review gates and default-off activation. Pause if funding, price evidence or approvals fail. No forced launch date, fixed exchange price, guaranteed return, automatic release or live migration. Existing LP/funding reconciliation is reused; actual Genesis custody and net-revenue receipt registry/pairing implementation belongs to K2.4 and remains open, not claimed complete.

Technical implementation: new Go PlannedGenesisFunding, exact supply check, v2 BuildPlannedLiquidityPolicyManifest and initial funding-state helper reuse existing projection and budget. Legacy v1 stays valid for fixture reproduction; no new state keys. Python fresh candidate includes independently derived plan and actual-supply match flag; optional --require-planned-supply refuses a mismatch, while historical/disposable fixture manifests are still inspectable, never authorized. Existing app native Genesis guard only allows a narrow direct-bonded profile (no initial monetary reserve balances). Designing and testing the final segregated Genesis allocation account/lock and permissions is a separate release blocker; do not bypass current guard to force this target. No real Genesis file or existing chain state changed.

Base c3eb298164fda2971750ba11ccf2b7e29d3d1c81: K2.2B ordinary SDK Go tests, vet, build and all 4 repository jobs passed; extended CI still running. Actual local Go 1.23.2 isolated monetary suite: 20/20 test functions (18 existing liquidity tests and 2 new plan/policy tests), go vet passed; new tested blob IDs 5479bd3442042f8ea61249f7684cfc71b484485d, 7c120ee597f335adbe54bedd3837330249712d14, updated policy 0af6f659f0a082dc097fe4b7aa85de6419ac01cf. Python regression authored; new CI and full SDK/Genesis verification pending. No formal gate closure. K2.3 burn conservation continues next; K2.4 must reconcile actual receipt funding and all global capacity paths. Mainnet authorization unchanged.
