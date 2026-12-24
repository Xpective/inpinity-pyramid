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

### K2.4A.3a — owner proposal: controllable 30% vault growth incentives (24.12.2026)

Owner requests that 30% of the growing vault funded from 5% of the 45% validator allocation support INPI staking and LP staking (INPI/USDC, later BTC/ETH and other approved pairs), while retaining a vault route for exchange expansion. Interpret as **up to 30% of each NEW, actually reconciled validator-vault contribution**, not 30% of accumulated principal every period. Proposed sub-allocation, subject to final policy approval: existing 70/20/10 becomes economically 40 protected long-term / 30 incentive envelope / 20 hybrid / 10 matching at maximum incentive rate; the 30 percentage points come from the old LongTerm increment, not a new mint or another cap credit. Existing 70/20/10 funding ledger and v2 base manifest remain unchanged in this review stage; no current withdrawal is enabled. Per-block 100 INPI gross: validator net 42.75, vault 2.25, protected 0.9, reward intents up to 0.675, hybrid 0.45, matching 0.225. 6-second 365-day pre-halving scenario with uninterrupted approved allocation: 11,826,000 INPI vault/year; at 30% max, 3,547,800 INPI incentives, 4,730,400 protected, 2,365,200 hybrid, 1,182,600 matching. Not a forecast, guaranteed APR or actual revenue.

Control: separate pinned VaultIncentivePolicy, rates in basis points for staking and LP, sum <=3000, start ordinal >=1, exact existing planned v2 policy pin. Zero rates possible; no retrospective claim against prior vault deposits. Before start no intents. At split rounding both rewards floor individually and residual remains protected. 15%+15% of vault used ONLY as synthetic test/example, not approved recipient or asset weights. Review validates original capacity, actual before/after funding deltas via existing ReconcileLiquidityFunding, expected validator share via ReviewLiquiditySeed (host still authenticates actual block receipt), consecutive ordinal and post-state. Return same existing funding state plus per-increment intents; no second ledger, no persistent earmark/claim or payout. PayoutAuthorized and ProductionAuthorized always false. A caller could replay an unpersisted review: real replay protection requires atomic persisted state and authenticated inputs. Separate approval/policy change scheduling, pause, lock/release enforcement, recipient eligibility, epochs, and funded claim state remain to implement. Do not spend or count both the full LongTerm account and reward intents as freely available funds; existing ValidateLiquidityFundingRecovery deliberately disallows LongTerm withdrawals and must be harmonized in a separately tested successor before payout. No use of Genesis matching/restricted balances, hybrid budget, other vaults or contributor credit to fund incentives.

Staking and LP incentives: separate SDK validator/delegator security from optional INPI lock/incentive and independently owned LP positions; do not double-reward the same underlying position across incompatible claims. Global financed reward envelope across all eligible pools, never 30% per pair. Weighted time/depth/real liquidity contribution and pre-funded epochs, deterministic integer distribution, no fixed APR, no unsecured claims, no protocol-owned LP claiming private incentives, no artificial volume. USDC first; BTC/ETH only once authenticated bridge/IBC asset, distinct denom/precision, custody and liquidity/risk review available (existing USDC six-decimal review cannot simply accept BTC/ETH). Public LP cannot enable existing fully protocol-custodied hybrid bonus. All separate user funds remain theirs.

Exchange path: DEX pools may use approved matching or separately earmarked protected long-term principal; Coinbase is a centralized exchange (CEX), not a DEX. CEX admission and custody/market-making agreements require independent acceptance, legal/compliance review, real quote and operational funding, segregated wallet/account and signed transfer limits. No promise of listing, no automatic transfer, no market manipulation or guaranteed price, no using staking claim reserves as exchange collateral, no double spending protocol-owned LP or user assets. Exchange release requires a separate signed, expiring, destination-bound mandate with replay protection, amount, purpose, counterasset, risk, actual custody/bank reconciliation and global principal cap. Never restore capacity on payout, burn, withdrawal or migration. Keep entire exact Genesis reservation of 133029919700542365143803014 uinpi against 15B cap; additional maximum 14866970080299457634856196986 uinpi unchanged. Restricted Genesis stays closed. Existing 20k/50k gates and default-off activation unchanged; no new quote receipts or staking claims are actually booked.

Technical evidence: base 109ed92c6945a2818b1d90a8bac2ed33eed2820f, actual Go-CI 51487720271 job 159115556162 regular tests, vet and build succeeded, independent SDK snapshot and P2P state sync and memo fixture jobs succeeded; repository-checks 51487720421 four jobs succeeded. Extended integration ongoing. Local isolated Go 1.23.2 suite 26/26 test functions passed (23 previous + three new), go vet passed; new tests include exact split, before-start and zero reward, rate overflow, changed policy pin, corrupt cap, unbacked bank delta, replay after advanced state, 201 cap tails x five rate combinations = 1005 conservation cases. Tested blob hashes 555b7038ee4099969ba7df820a832d19543ed93a and 109a6dc5f13925cc7fda2dc1161b66367d30b143. New source is detached review only, no SDK bank write, no actual custody lock or independent reward proof. Full pinned CI pending. No new canonical idea IDs; existing L/LV/399 requirements extended, not checked off. K2.4A.3 enforceable custody/release port remains next, followed by receipt registry, global matching and funded rewards. No live migration, financial activation or production approval.

### K2.4B.1 — signed net revenue intake and shared source-event identity (24.12.2026)

Base `3e6aa92cffecd552e1f8e367eabfa0ed709b5796`. Actual Go-CI 51491356707 job 159127728235 ordinary tests (including SDK staging fixture recovery), vet and build passed. Independent snapshot and P2P jobs passed; repository-checks 51491356701 completed success, all four jobs. Extended integration still running. No production gate closed.

New detached revenue receipt review: independently pinned policy enumerates at most 16 canonical denomination/source-network/source-asset/custody/decimal mappings, distinct custody accounts and source identities, excludes uinpi. Chain, Genesis and approved Ed25519 quorum pinned; sign exact gross, costs, positive net, canonical transaction hash and event index, evidence digest and validity interval (max 100 ordinals). Require gross = costs + net; no currency conversion. Domain-separated source-event ID uses network, tx hash and event index only, independent of pool, amount, asset, evidence and policy. One bounded journal for all approved assets detects cross-asset replay even with fresh valid signatures. Before/after entire custody inventory must exactly equal cumulative admitted amounts by denomination. Unchanged assets checked too; no spending path. Local Go 1.23.2 isolated suite and go vet ./... passed, tested new blobs 83714138d628775a037bb248bdb0723ba5b3412b and 0a6be96f659162a6efa758c0d314c9157582aad2. New test covers valid intake, unfunded, insufficient/duplicate signatures, expiry, cross-asset replay, distinct event, underfunding, custody mismatch, wrong net, unapproved asset and noncanonical hash. Full SDK CI pending.

Synthetic BTC/ETH/USDC mappings in tests are NOT actual approved contracts or bridge routes. Canonical source-network naming and chain-specific event indexing, authenticity, finality, spendability, actual receipt provenance and custody snapshots must be independently verified by future adapters. Signatures attest evidence, not external chain consensus. Policy changes must preserve global consumed event IDs; detached state is not persistent and cannot prevent rollback or replay against replaced state. Journal limit 4096 is diagnostic only; indexed SDK integration, atomic actual bank movement and global linkage to staging orders still open. No AMM conversion: existing six-decimal quote policy must not price BTC/ETH as USDC. No release, no reward payment, no live asset transfer. Existing exact Genesis target and 30% incentive envelope unchanged. Next K2.4B.2 independently verify chain-specific receipt identity and bank backing, K2.4B.3 persistent global event consumption, K2.4C matching and reward controller.

### K2.4B.2a — Bitcoin output and checkpoint inclusion review (24.12.2026)

Base `9cbac4005bc5f72d5a157012d758ac0453cb615e`. Actual Go-CI 51492286369 regular tests, vet and build passed; four of six Go jobs completed success, extended state sync and AI jobs in progress on first inspection. Repository-checks 51492286245 all four jobs success.

First detached external-chain evidence adapter, using existing RevenuePolicy, RevenueReceipt and RevenueEventID. Explicit canonical bitcoin-mainnet/native mapping with eight decimals, independently approved P2WPKH or P2WSH custody script and binding pin. Independent anchor pin commits exact header hash, reported height/tip, transaction count and chain-evidence hash. Default minimum permitted reported confirmations six; this is a conservative proposed review bound, not a guarantee of irreversible finality or approved risk policy. Recompute double SHA-256 transaction ID from bounded non-witness serialization, parse canonical CompactSize and output index, require exact net satoshis and script; reject malformed/truncated/coinbase/over-limit transactions. Recompute Merkle root with explicit position/count, odd duplication and rejection of equal siblings except required odd padding. Compare exact 80-byte header hash and root, bind full proof digest to signed receipt evidence hash. Historical Bitcoin Genesis header vector checks hash byte order only; positive revenue proof uses synthetic header/transaction, not a real deposit or valid PoW chain.

InclusionVerified is conditional on independently trusted block hash, transaction count and correctly obtained stripped transaction. The header does not authenticate transaction count; independently validated checkpoint provenance is mandatory. This does not validate header-chain/PoW, consensus transaction validity, confirmations, reorg safety, current UTXO status, ownership/spendability, gross/cost truth or external finality. Reported confirmation count is arithmetic on pinned external observations. ExternalFinalityVerified, SpendabilityVerified and ProductionAuthorized remain false. No automatic RevenueReceipt admission, bank call, quote conversion or bridge registration. Ethereum/USDC need distinct validated adapters; existing six-decimal AMM must not treat satoshis or wei as USDC.

Actual local Go 1.23.2 isolated monetary suite 33/33 top-level test functions and go vet passed; three new tests include eight mutated proof subtests, malformed paths, every strict transaction truncation, noncanonical count, coinbase rejection and historical header vector. Local prior revenue source blobs verified exact 83714138d628775a037bb248bdb0723ba5b3412b and 0a6be96f659162a6efa758c0d314c9157582aad2. New tested blobs 9cc5a1480a2953956037d1c84f971c2276c7901d and abbb2a95ca84b0101140c0acc9a956f41abb09fb; pinned SDK CI pending.

Owner approved further common reward controller, time-weighted staking and controlled exchange expansion ideas; retain these in K2.4C after externally verified receipts and persistent global event identity. Shared 30% ceiling on NEW vault funding unchanged; no repeated draw on principal. Exact Genesis total unchanged. Next K2.4B.2b authenticated Ethereum/USDC receipt evidence with explicit finality trust boundary, then K2.4B.3 persistent global event consumption. No actual funds, new mint authority, live migration, formal gate closure or listing guarantee.

### K2.4B.2b — detached Ethereum transaction and receipt inclusion (24.12.2026)

Base `9a3d80e31586d8b08ed2cdecf8742cf31bac978b`. Actual Go-CI 51495337512 regular Go tests, vet and build succeeded, memo network, SDK recovery and P2P sync completed success. Repository-checks 51495337554 completed success (4/4). Other extended jobs still running. Bitcoin adapter remains conditional checkpoint review.

Add isolated chain/offchain/revenueevm package (not imported by ordinary daemon). Reuse existing pinned go-ethereum RLP and x/crypto Keccak libraries; no new module version or go.mod/go.sum change. First adapter deliberately accepts only Ethereum mainnet EIP-1559 type-2 transaction and receipt. Independent binding pin commits exact revenue policy, asset and external destination; native ETH requires 18 decimals, first ERC-20 quote mapping requires 6 decimals and an explicitly approved nonzero contract address. No particular real USDC contract or custody address is selected. Anchor commits exact block header hash, height, externally reported finalized height and evidence digest. Recompute header Keccak, transaction hash, extract transaction/receipt roots, verify bounded canonical RLP Merkle-Patricia paths at the SAME RLP transaction index; reject wrong root, malformed path, wrong value, missing or surplus proof nodes. Check receipt status=1 and chain ID 1. Native direct empty-calldata transfer matches recipient and net wei, reserved event index uint32 max. Token receipt-local log index (not global RPC logIndex), exact pinned contract, Transfer signature, canonical indexed addresses, nonzero distinct sender/recipient and exact 32-byte net value. This does not prove token issuer authenticity, net fee provenance, external finality, current ownership, recipient actual net balance or sender economic independence. In particular a token log is not a storage/balance proof; native direct transaction value is not proof of retained balance. Other transaction types, internal ETH transfers, L2 networks, conversion and bridge mint remain out of scope. Finality, spendability and production flags remain false. Never admit revenue solely on this detached result.

Regression authored: Keccak empty digest vector, synthetic leaf, embedded child and hashed extension, malformed proof/path/value, both native and token synthetic successful receipts, failed status, wrong net, event/transaction index and substituted trie proof/hash. No local execution of pinned Go dependencies possible in this container; new code and tests require actual SDK Go-CI. No live asset, real transaction, real finalized header or actual USDC contract asserted. Canonical event indexing across adapters and policy revisions must be preserved in the future persistent global registry. User approved reward controller, time-weighted staking and controlled exchange expansion; retain K2.4C after receipt consumption and custody reconciliation. Genesis total and common 30% contribution-funded incentive envelope unchanged. No live migration, payout, additional mint or production gate closure.

### K2.4B.3 — indexed revenue intake SDK recovery fixture (24.12.2026)

Base `b95e0acd29f8448ba958ab945cffc62ae7d899f5`. Actual Go-CI 51496699537 regular tests, vet and build completed success, independent snapshot/P2P jobs succeeded; repository-checks 51496699541 all four jobs success. Extended network/AI jobs still in progress at inspection. No formal gate closure.

Extract shared VerifyRevenueReceiptAuthorization from existing detached ReviewRevenueReceipt, preserving canonical policy/roster/amount/signature checks and global source-event identity. Existing bounded detached reviewer still reconciles all balances and rejects duplicate events. New SDK multistore test-only fixture uses separate global event keys and sequential journal records, one header of cumulative per-asset custody amounts, direct event lookup rather than historical scan on admission. Verify signatures and policy before transfer, move synthetic prefunded quote units, reconcile all custody balances, persist event pointer, signed journal and totals atomically in same cache. No new mint/bridge or actual SDK BankKeeper integration. Explicit recovery audit rechecks declared journal rows, signatures, sequence, event pointers and sums, bounded to 10000 entries; no scan at each admission. Global index namespace deliberately independent of policy hash; policy change itself not supported until explicit migration preserves and verifies all events. This diagnostic cannot authenticate a coherently replaced database or detect all undeclared orphan keys, and a missing index may bypass direct replay check until audit; authenticated state and production recovery checks remain mandatory.

New regression authored: four atomic failure paths (post-debit, missing credit, other asset mutation, journal failure), insufficient signatures, valid intake, cross-asset replay with fresh signatures, actual SDK multistore LevelDB restart, missing index and balance tampering, preserve journal during existing monetary V1-to-V2 fixture migration, distinct event after restart, bounded audit. No local execution claimed; pinned SDK CI pending. No new production module, automatic external admission or payout. Actual external finality, spendability, complete global event normalization, real bank custody and release linkage remain open. Next K2.4C.1 common matching budget; subsequent shared reward controller, time-weighted staking, exchange mandates and K2.5 recovery. Exact Genesis total and common 30% incentive envelope unchanged. No live migration or real assets.

### K2.4C.1 — shared pending Genesis matching review (24.12.2026)

Base `9f4cab5f131a2767de881e5f42fd5f6e0018da44`. Actual Go-CI 51497612249 job 159148184577 regular tests (including indexed revenue recovery fixture) and vet succeeded; build in progress at initial observation, independent snapshot/P2P jobs passed. Repository-checks 51497612174 three jobs completed success, Python pending. No new full workflow acceptance or formal gate closure.

Add bounded detached shared matching review, reusing existing planned v2 policy, signed Genesis staging reviewer, revenue custody validation and proportional LP planner. Independently accepted pool policy pins, common chain/Genesis/engine and budget, distinct pool IDs, LP denoms and named custody addresses, no LP denom aliasing a revenue asset. Existing AMM manifest uses six-decimal quote and USDC-like risk thresholds: only approved six-decimal quote routes are reviewed here, not BTC/ETH risk/price policy. Even for a six-decimal token, decimals alone do not prove stable value or issuer authenticity. Actual risk/price checks and pool account identity remain separate gates. Exact signed intent binds source event, target policy, quoted amount, minimum LP shares and prior pool snapshot; order separately signs base units. Validate entire supplied pending staging batch, one order per route (max 16), replay signatures/nonces against derived intermediate balances, compare complete final stage with supplied held balances, reject reused event/receipt/route or excess quote, check full recorded LP custody and exact proportional deposit. No incremental pool budget and no additional Genesis principal, no second liquidity cap: Genesis reservation remains 133029919700542365143803014 uinpi, additional capacity ceiling remains 14866970080299457634856196986 uinpi. This step does not verify actual subsequent validator funding or enforce a global live cap across all future funding paths.

This is a non-authorizing, intake-only batch planning review. The previous staging state still requires all staged principal held and revenue custody all net receipts held; no spending is allowed in this phase. Derived historical balances, detached receipt list and pool snapshot are not actual history or independent bank proofs. Host must authenticate exact complete persisted journal, policy pins, receipt evidence, current account and pool balances, price/risk, enforce LP locks, and atomically consume both staging and receipts in a future real BankKeeper settlement. Multiple batches cannot be treated as independently spendable; repeated review gives no authority. Partial receipts are not reusable within the batch; remainder stays held, no withdrawal logic added. Existing 30% incentive envelope, other vaults, genesis total, startup guard and all production permissions unchanged.

Actual isolated Go 1.23.2 suite 34/34 test functions and go vet passed with existing local Monetary source set (pre-refactor revenue reviewer; functions used here unchanged by the latest shared authorization extraction). New tested file blobs 72ed2de3a4bf197cbdc7f1ca7c3cdb10a808bf97 and 4cca31cbcfec0508e33c520e1ef07909ed8a8b8e; verify committed files against them. New test covers two valid signed routes and empty batch, twelve negative cases: omitted/replayed mandate, reused event/pool, changed amount/signatures, staged/retained balance drift, insufficient quote custody, freshly signed overbooking, aliased LP custody and incompatible precision. All synthetic amounts; no live orders or real assets. Full pinned SDK CI pending. Next K2.4C.2 global reward controller (one 30% funded envelope, per-program and per-pool allocations), C.3 time-weighted staking, C.4 controlled exchange mandates, K2.5 recovery. Real LP settlement/consumption and external finality remain open; do not mark production gates closed.

### K2.4C.4 — bounded exchange expansion reservation review (24.12.2026)

Base `f3b251c70ceb64046ff651fac29f3b4c554050e1`. Both complete workflows confirmed success: Go-CI 51501473925 (6/6 jobs) and repository-checks 51501472334 (4/4 jobs), including regular Go tests, vet, build, disposable network, snapshot recovery, P2P sync and AI/protobuf checks. CI is not production acceptance.

New detached ExchangeMandatePolicy binds exact global reward policy, independent roster, positive protected reserve floor, cumulative ceiling, per-order limit, start ordinal and up to 16 distinct sorted DEX/CEX venue identities with separate destination, counterdenom, agreement digest and venue ceiling. Mandates commit policy hash, venue, evidence hash, positive base units, sequential nonce and <=100 ordinal validity span; verify canonical Ed25519 quorum with existing roster semantics. Complete bounded reservation journal rejects reused evidence hash, replay, unknown venue, changed signatures, per-venue and aggregate overbooking, and reduction below protected reserve floor. Uses existing validateGlobalReward and ValidateLiquidityFundingRecovery against the original LongTerm no-withdrawal bank ledger. Only Protected may be reserved; not native/LP rewards, hybrid, matching or Genesis reserves. Expired accepted mandates remain reserved; no cancellation, spend, transfer, new capacity or automatic listing. No actual venue or destination chosen; synthetic test policy values only. This is arithmetic reservation review, not proof of contract, finality, actual counterassets, legal/compliance approval, 20k/50k pilot gates, true timelock, market eligibility or custody. Existing activation gates remain separate. No per-block full journal scan proposed for production; 1024 diagnostic bound. Historical funding at admission, authenticated snapshots, indexed persistent consumption, complete account alias checks against all live roles, actual cancellation and atomic settlement must be implemented independently. No rollback/replay protection against a replaced detached state. No real assets or production release.

Authored regression covers two venue reservations, valid quorum, duplicate evidence/nonce, premature order, wrong venue, venue cap, protected floor, changed signed units, duplicate/insufficient signatures, bank coverage, destination alias, expiration not recycling capacity and zero-reward advancement. Full pinned SDK CI pending; no local test execution claimed in this turn. Exact Genesis total, 15B cap and common 30% incentive ceiling unchanged. Next K2.5A recovery and cross-ledger conservation; K2.5B evidence-based audit, then K3 only after checking current CI and documenting remaining production gates.

### K2.5A.2 — combined pending Genesis/revenue/matching checkpoint (24.12.2026)

Base `44421b3021af1336833015b151f8f3f9eaff69c5`. Actual Go-CI 51511527376 job 159193848740 ordinary tests, vet and build passed; independent snapshot recovery and P2P sync jobs passed. Repository-checks 51511527430 3/4 completed success, Python still running at inspection. No production acceptance.

Extend the previous monetary checkpoint using existing Genesis allocation, reconstructed signed staging policy and shared matching review, not a second funding ledger. Bind allocation/release/revenue/core pins and ordered pool account identities. Reject cross-domain aliases across current funding, stake, exchange destination, LP custody, revenue custody, pool and historical Genesis addresses (conservative layout restriction). Count current matching + restricted + staging exactly once, actual observed pool base reserves once, native funding and native stake from prior review. Historical bonded/other balances are not treated as current balances. For each quote denom, sum admitted custody plus all listed pool reserves against a separately supplied same-checkpoint supply. Verify actual pool bank observations against the LP snapshot; pending signed pool snapshot must still match current pool or require new authorization. Reject duplicate receipt digest and reuse existing batch replay, cap and quorum checks. Full digest commits the policy and combined supplied checkpoint. Six-decimal quote only. This is a detached, pending-unspent matching review, not real bank proof, complete inventory, historical replay, finality, bridge or LP settlement. No withdrawal or cancellation allowed; a stale pending order is rejected, not silently replaced or freed. All snapshots, policy pins and addresses require independent authentication. No production activation.

Authored combined test reuses prior exact planned Genesis monetary checkpoint, synthetic funded receipt, one signed pending staging order, two pool reserves, exact combined supply arithmetic, seven altered snapshots and cross-domain alias rejection. New SDK CI pending; no local execution claimed. Existing 30% incentive envelope, Genesis total and 15B cap unchanged. Next K2.5B evidence-based audit, including explicit remaining real BankKeeper/production gates before K3. No live migration or real assets.
