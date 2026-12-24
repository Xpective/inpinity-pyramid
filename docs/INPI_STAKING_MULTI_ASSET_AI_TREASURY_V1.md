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

### K2.4A.3a — owner proposal: controllable 30% vault growth incentives (24.12.2026)

Owner requests that 30% of the growing vault funded from 5% of the 45% validator allocation support INPI staking and LP staking (INPI/USDC, later BTC/ETH and other approved pairs), while retaining a vault route for exchange expansion. Interpret as **up to 30% of each NEW, actually reconciled validator-vault contribution**, not 30% of accumulated principal every period. Proposed sub-allocation, subject to final policy approval: existing 70/20/10 becomes economically 40 protected long-term / 30 incentive envelope / 20 hybrid / 10 matching at maximum incentive rate; the 30 percentage points come from the old LongTerm increment, not a new mint or another cap credit. Existing 70/20/10 funding ledger and v2 base manifest remain unchanged in this review stage; no current withdrawal is enabled. Per-block 100 INPI gross: validator net 42.75, vault 2.25, protected 0.9, reward intents up to 0.675, hybrid 0.45, matching 0.225. 6-second 365-day pre-halving scenario with uninterrupted approved allocation: 11,826,000 INPI vault/year; at 30% max, 3,547,800 INPI incentives, 4,730,400 protected, 2,365,200 hybrid, 1,182,600 matching. Not a forecast, guaranteed APR or actual revenue.

Control: separate pinned VaultIncentivePolicy, rates in basis points for staking and LP, sum <=3000, start ordinal >=1, exact existing planned v2 policy pin. Zero rates possible; no retrospective claim against prior vault deposits. Before start no intents. At split rounding both rewards floor individually and residual remains protected. 15%+15% of vault used ONLY as synthetic test/example, not approved recipient or asset weights. Review validates original capacity, actual before/after funding deltas via existing ReconcileLiquidityFunding, expected validator share via ReviewLiquiditySeed (host still authenticates actual block receipt), consecutive ordinal and post-state. Return same existing funding state plus per-increment intents; no second ledger, no persistent earmark/claim or payout. PayoutAuthorized and ProductionAuthorized always false. A caller could replay an unpersisted review: real replay protection requires atomic persisted state and authenticated inputs. Separate approval/policy change scheduling, pause, lock/release enforcement, recipient eligibility, epochs, and funded claim state remain to implement. Do not spend or count both the full LongTerm account and reward intents as freely available funds; existing ValidateLiquidityFundingRecovery deliberately disallows LongTerm withdrawals and must be harmonized in a separately tested successor before payout. No use of Genesis matching/restricted balances, hybrid budget, other vaults or contributor credit to fund incentives.

Staking and LP incentives: separate SDK validator/delegator security from optional INPI lock/incentive and independently owned LP positions; do not double-reward the same underlying position across incompatible claims. Global financed reward envelope across all eligible pools, never 30% per pair. Weighted time/depth/real liquidity contribution and pre-funded epochs, deterministic integer distribution, no fixed APR, no unsecured claims, no protocol-owned LP claiming private incentives, no artificial volume. USDC first; BTC/ETH only once authenticated bridge/IBC asset, distinct denom/precision, custody and liquidity/risk review available (existing USDC six-decimal review cannot simply accept BTC/ETH). Public LP cannot enable existing fully protocol-custodied hybrid bonus. All separate user funds remain theirs.

Exchange path: DEX pools may use approved matching or separately earmarked protected long-term principal; Coinbase is a centralized exchange (CEX), not a DEX. CEX admission and custody/market-making agreements require independent acceptance, legal/compliance review, real quote and operational funding, segregated wallet/account and signed transfer limits. No promise of listing, no automatic transfer, no market manipulation or guaranteed price, no using staking claim reserves as exchange collateral, no double spending protocol-owned LP or user assets. Exchange release requires a separate signed, expiring, destination-bound mandate with replay protection, amount, purpose, counterasset, risk, actual custody/bank reconciliation and global principal cap. Never restore capacity on payout, burn, withdrawal or migration. Keep entire exact Genesis reservation of 133029919700542365143803014 uinpi against 15B cap; additional maximum 14866970080299457634856196986 uinpi unchanged. Restricted Genesis stays closed. Existing 20k/50k gates and default-off activation unchanged; no new quote receipts or staking claims are actually booked.

Technical evidence: base 109ed92c6945a2818b1d90a8bac2ed33eed2820f, actual Go-CI 51487720271 job 159115556162 regular tests, vet and build succeeded, independent SDK snapshot and P2P state sync and memo fixture jobs succeeded; repository-checks 51487720421 four jobs succeeded. Extended integration ongoing. Local isolated Go 1.23.2 suite 26/26 test functions passed (23 previous + three new), go vet passed; new tests include exact split, before-start and zero reward, rate overflow, changed policy pin, corrupt cap, unbacked bank delta, replay after advanced state, 201 cap tails x five rate combinations = 1005 conservation cases. Tested blob hashes 555b7038ee4099969ba7df820a832d19543ed93a and 109a6dc5f13925cc7fda2dc1161b66367d30b143. New source is detached review only, no SDK bank write, no actual custody lock or independent reward proof. Full pinned CI pending. No new canonical idea IDs; existing L/LV/399 requirements extended, not checked off. K2.4A.3 enforceable custody/release port remains next, followed by receipt registry, global matching and funded rewards. No live migration, financial activation or production approval.

### K2.4C.2 — one funded global reward allocation controller (24.12.2026)

Base `2bff06fd000616b5fd51012908d8403e29575e0c`. Actual Go-CI 51498782620 regular tests, vet and build succeeded, independent snapshot/P2P and memo-network jobs succeeded; repository-checks 51498782768 completed success (4/4). Other extended network/AI jobs still running. No full production acceptance.

Add detached GlobalRewardPolicy and cumulative subledger of the existing LongTerm funded balance, not a second balance or mint. Bind to the exact VaultIncentivePolicy and independently accepted v2 pool policies; maximum 16 routes, distinct IDs, LP denoms and custody addresses, canonical policy-hash ordering, positive integer basis-point weights summing exactly 10000 within the ONE LP envelope. Native staking remains a single separate bucket; native plus LP rates cannot exceed 3000 bps of actual newly funded validator-vault contribution. Reuse ReviewVaultIncentiveFunding and its actual-bank-delta/cap checks once per ordinal, including zero and pre-start ordinals. Floor every program allocation; unused rounding remainder remains protected, not spendable or carried into another reward domain. Verify cumulative protected + native + LP amounts equal the original LongFunded, with cumulative per-domain and per-program upper bounds. Policy changes require separate migration; no claim/payout or arbitrary transfer method, no additional issuance, no new funding capacity. Current v2 six-decimal quote policy family only; this does not authenticate issuer or stable value or enable BTC/ETH markets. Actual pool eligibility, LP locking and funding provenance require independent enforcement. The 15/15 native/LP split and 60/40 pool weights in tests are synthetic examples, not approved production rates. Detached recovery proves arithmetic bounds only, not exact historic allocation or coherent state authenticity; persistent accepted funding history and atomic storage remain open. No withdrawals allowed by existing funding ledger.

Actual local isolated Go 1.23.2 suite 37/37 test functions passed (34 previous and 3 new); go vet passed. Test coverage includes exact 100-INPI block allocation, unchanged input state, zero reward and replay, attempted shift of protected principal, invalid weights, substituted policy, duplicate route, invalid funding delta, pre-start allocation and smallest-unit rounding. Local source set still uses pre-refactor revenue reviewer (revenuePin unchanged); no full SDK execution claimed. Tested new blobs 3431692686983ccfa2598c1a251281d62b5617ea and 5f4fbf934875434b0e7a12e9ab41789b51b9e83a (second includes comment-only correction after test). Verify committed blobs. Full pinned SDK CI pending. Exact Genesis target, 15B cap, hybrid and matching funding unchanged. Next C.3 time-weighted stake accounting and claim conservation, C.4 controlled exchange mandates, K2.5 recovery audit. No live migration, actual payout or production gate closure.

### K2.4C.3 — prospective block-weighted staking accounting (24.12.2026)

Base `b9f2620a997e6c09b9319c969583c04e90a08fb1`. Actual Go-CI 51500468643 job 159157559369 regular Go tests succeeded; independent snapshot/P2P jobs succeeded. Vet in progress, build pending at first inspection; repository-checks 51500468657 three jobs success, Python in progress. No full CI acceptance.

New detached time-weighted reference review binds one native and every approved LP program to the existing global reward policy and exact denominations with distinct staking custody addresses (not protocol LP custody). Recomputes the existing global funding transition ONCE for all programs. The prior accepted positions share each funded ordinal increment in proportion to escrowed units, with exact integer floors; the new snapshot is eligible only for later ordinals. No retroactive accrual to new deposits, no reward when eligible stake is empty, no rounding carry to later entrants. Previously accrued amounts are retained after stake exit. Check canonical unique positions, matching previous positions, exact escrow aggregate, native supply and declared LP supply minus protocol-locked shares, per-program cumulative funded = accrued + unassigned. Unassigned funds remain in the original LongTerm balance, not a new budget or freely available balance. All errors return original three review states. No payout, stake transfer, claim execution, recycling of unassigned funds, new mint or extra funding. Existing 30% ceiling and policy unchanged.

This is a bounded reference calculation, not production staking: up to 4096 retained accounts per program, scans all accounts per ordinal. Production must implement scalable indexed/reward-per-share accounting with equivalent rounding semantics and independent review, authenticated ownership and bank/escrow snapshots, full-interval lock/eligibility enforcement, exclusion of protocol-locked LP, a minimum holding rule if selected, persistent history and atomic claim/withdrawal conservation. Snapshot equality does not prove continuous custody, correct account ownership, independently authenticated state, exact historic accrual or absence of all flash-loan behavior. No actual staking account registration, individual return guarantee, payout authorization or approved production addresses. Test weights and positions synthetic only. CEX/DEX expansion remains C.4.

Actual local isolated Go 1.23.2 TestTimeWeightedProspectiveAndConservation passed, complete isolated suite (38 test functions) and go vet ./... passed. Tested original global reward blobs 3431692686983ccfa2598c1a251281d62b5617ea and 5f4fbf934875434b0e7a12e9ab41789b51b9e83a; local dependency set inherited from previous isolated tests (pre-refactor revenue reviewer, same revenuePin). New exact tested blobs 16e1f7fba0f6c1c34909f17c0f28ec9d4d3b2594 and 62e39c092cfa441447259b2bed352cae009b6089. Test exercises three positive funded ordinals with native plus two LP programs, late entrant, exiting staker, no eligible stake, zero reward, replay, and six invalid transitions (previous position substituted, duplicate owner, escrow mismatch, protocol lock coverage, funding mismatch, inconsistent accrued state). Full pinned SDK CI pending. No formal gate closure. No live migration or actual assets.

### K2.5A.1 — cross-ledger monetary checkpoint reconciliation (24.12.2026)

Base `400a6076f25f4a9f9f0a77caab232092154a468e`. Actual Go-CI 51510757718 job 159191337883 regular Go tests (including exchange reservations), vet and build passed; independent snapshot recovery and P2P sync jobs passed. Repository-checks 51510757644 completed success (4/4). Other extended Go jobs running at inspection. No production acceptance.

New detached MonetaryRecoveryPolicy binds existing global reward, time-stake and exchange policy pins, four independently designated funding accounts, and checks distinct custody/venue addresses across the included domains. Reuse ReviewExchangeReservations (which validates global reward and original no-withdrawal funding recovery), timeStakeSnapshot and ReviewLiquidityLPCoverage. Verify exact planned Genesis total, cumulative scheduled gross and regular burns at the same ordinal, external burn arithmetic, bank supply, cumulative vault funding upper bound from validator emission (5%, conservative aggregate rounding), native staking escrow plus named funding balances <= actual supply, per-program accrued + unassigned = funded, exact LP supply/locked amount consistency and position coverage. Exchange reservations remain a subset of Protected; staking entitlements are not additional bank balances. Canonical domain-separated checkpoint digest binds policy and complete supplied snapshot. This is a bounded current-state review, not historical replay, bank proof, complete account inventory, independent external burn proof or lock enforcement. Remaining native supply is unaccounted by these selected roles, not necessarily free or spendable. Genesis custody/matching/revenue and actual pool base/quote balances are not yet integrated in this checkpoint; next K2.5A.2 extends reconciliation to those domains and authenticated state/history. No mint, transfer, payout, migration, production wiring or formal gate closure.

Authored regression: exact planned Genesis + first funded ordinal, deterministic digest, 11 altered cross-ledger states (gross, regular/external burn, supply, ordinal, capacity, reward, stake, LP, exchange, combined account coverage), two cross-domain aliases and consistent external burn reducing net without reopening gross. Synthetic data only. Full pinned SDK CI pending; no local test execution claimed in this turn. Exact Genesis target, 15B cap and global 30% incentive ceiling unchanged.
