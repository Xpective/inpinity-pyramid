# INPINITY PYRAMID CHAIN — MASTER CONCEPT v1.0

**Status:** Verbindliche Spezifikation
**Ziel:** 1000-Jahre-fähige, dezentrale, multichain-fähige BFT-Chain mit Pi/Phi-Pyramiden-Struktur

---

## 1. TOKENOMICS

### 1.1 Emission mit Halving (100 Mrd. Cap / 1000 Jahre)

| Epoche | Jahre | Token/Block | Summe |
|---|---|---|---|
| 0 | 0–95 | **100** | 49,9 Mrd. |
| 1 | 95–190 | 50 | 24,9 Mrd. |
| ... | ... | ... | ... |
| 10 | 950–1045 | 0,10 | 0,05 Mrd. |
| **Total** | | | **~99,7 Mrd.** |

- **Cap:** 100.000.000.000 INPI (hart, unveränderlich)
- **Blockzeit:** 6 Sekunden (CometBFT)
- **Halving:** automatisch nach Block 499.400.000 (≈ 95 Jahre)

### 1.2 Verteilung jeder Block-Belohnung (Epoche 0: 100 Token)

| Empfänger | Anteil | Token/Block |
|---|---|---|
| Validatoren | 45% | 45 |
| Community-Pool | 20% | 20 |
| Chain-Creator-Pool | 10% | 10 |
| Token-Creator-Pool | 15% | 15 |
| Burn | 10% | 10 |

- **Token-Creator-Pool:** pro-rata nach Block-Volumen. Creator mit 100% Volumen im Block erhält alle 15 Token.
- **Token-Erstellungsgebühr:** 1000 INPI (50% Burn, 50% Community-Pool).
- **Vesting erste 100 Creator:** 25% sofort, 75% linear über 12 Monate.

---

## 2. ANTI-SCAM & CREATOR-REGELN

### 2.1 Das 1-Projekt-Prinzip
Jeder Creator hat genau **EIN** aktives Token-Projekt.

### 2.2 Wallet-Blocking (gestaffelt)

| Verhalten | Sperre |
|---|---|
| 3–4 Projekte/24h | 1 Monat |
| 5–9 Projekte/24h | 6 Monate |
| **10+ Projekte/24h** | **12 Monate + Reputationsverlust** |

- Token mit 90% Wertverlust in 1h → Flag, Pool 24h eingefroren.
- Creator mit 3 geflaggten Token → dauerhafte Sperre.
- Wallet von gesperrter Wallet funded → 30 Tage Beobachtung.

### 2.3 Erstprojekt-Analyse (12 Monate)
On-Chain-Score 0–100 basierend auf Volumen, Halter-Wachstum, Nachhaltigkeit, Skalierung. Score < 30 → kein zweites Projekt. Score 70+ → 5% Bonus auf Block-Rewards.

### 2.4 Automatisierte Scam-Erkennung (`x/guardian`)
Prüft bei jeder Transaktion: Creator-Reputation, Token-Alter (< 48h), Liquidität (< 100 INPI), Halter-Verteilung (> 90% Creator), plötzliche Supply-Änderung (> 50%/1h).

---

## 3. RECOVERY

### 3.1 Genesis-Hash-Events
Jeder Block schreibt:
event: recovery_anchor
• genesis_hash: <sha256(Genesis-Block)>
• merkle_root: <merkle_root(alle TX seit Genesis)>
• block_height: <Höhe>


### 3.2 Pyramid-Recovery-Rat (Chain-Master-Idee)
- 12 Guardians in 3 Gruppen zu je 4
- 3-von-4 Multisig pro Gruppe
- 2-von-3 Gruppen können Chain wiederherstellen
- Rotation alle 4 Jahre (durch Chain-Bürger gewählt)
- Qualifikation: 5 Jahre Chain-Bürger, kein Slashing

---

## 4. 12 SUPER-IDEEN (Ökonomie)

1. Dynamische Inflation (Blockbelohnung ∝ Transaktionsvolumen)
2. Creator-Scale-Reputation (1% + 0,1% pro 1000 INPI Liquidität, max 10%)
3. Merkle-Proof-Recovery
4. IBC-Eureka für native ETH/USDC/SOL/BTC-Pools
5. Burn-mit-Rückkauf
6. Genesis-Hash-NFT (Proof of Origin)
7. Block-Cap pro Epoche (max 1% Supply/Jahr)
8. Creator-Pool-Distribution alle 100 Blöcke
9. First-Creator-Bonus mit Vesting
10. Token-Gebühr in INPI (50% Burn)
11. Pyramiden-Slot als Creator-Identität
12. Automatisierte Scam-Erkennung (`x/guardian`)

---

## 5. 7 COMMUNITY-IDEEN

1. Quadratisches Funding
2. Pyramid-Reputation-NFTs (nicht-transferierbar)
3. Dezentrale Botschafter-Validatoren (100 × 10.000 INPI Self-Stake)
4. Regionale Sub-DAOs (1% an Haupt-Chain)
5. On-Chain-Bounty-System (Escrow + 3 Reviewer)
6. Reputation-basiertes Lending
7. Chain-Bürger-Programm (1000 INPI gelockt für 12 Monate)

---

## 6. CHAIN-MASTER-IDEE

**Pyramid-Recovery-Rat** (siehe 3.2)

---

## 7. 3 ULTRA-IDEEN

### Ultra 1 — Pyramid-Evolution (Selbst-Optimierung)
`x/evolution` analysiert alle 1000 Blöcke: Raritäts-Muster, Creator-Slots, Pool-Wachstum. Passt Raritäts-Gewichte on-chain an (max. ±5% pro Epoche). Die Chain lernt aus ihrer Nutzung.

### Ultra 2 — Proof-of-Contribution (PoC) statt PoS
Validator-Power = Stake × (1 + PoC-Score). PoC aus Code-Commits, Moderation, Bounty-Erfüllung, Relayer-Aktivität. Entkoppelt Sicherheit von reinem Kapital.

### Ultra 3 — Genesis-Resonanz (Multi-Chain-Witness-Recovery)
Alle 1000 Blöcke wird `merkle_root` an Osmosis, Injective und Ethereum geschickt. Bei Totalausfall Rekonstruktion aus externen Ankern. Erste Chain mit „Multi-Chain-Witness-Recovery".

---

## 8. TECHNISCHE PHASEN

| Phase | Inhalt | Status |
|---|---|---|
| 1 | Build reparieren (SDK v0.55.1) | ⏳ |
| 2 | Chain starten (Ignite v30) | ⏳ |
| 3 | Module scaffolden (`pyramid`, `tokenomics`, `guardian`, `recovery`, `evolution`, `poc`) | ⏳ |
| 4 | Genesis-Hash-Events (`x/recovery`) | ⏳ |
| 5 | Tokenomics (`x/mint` + `x/distribution`) | ⏳ |
| 6 | `x/tokenfactory` + `x/guardian` | ⏳ |
| 7 | IBC zu Osmosis/Injective (USDC/ETH/SOL/BTC) | ⏳ |
| 8 | PoC + Evolution + Ultra 3 | ⏳ |
| 9 | Testnet mit 12 Guardians | ⏳ |
| 10 | Mainnet | ⏳ |

---

## 9. CHECKLISTE

**Wichtig:** Ein Haken in dieser Konzept-Checkliste bedeutet ausschließlich,
dass die jeweilige Idee im Master-Konzept beschrieben ist. Er bedeutet nicht,
dass sie bereits programmiert, auditiert oder auf einer Blockchain aktiviert
wurde.

### Konzeptuell beschrieben

- [x] Cap: 100 Mrd. INPI (Konzept)
- [x] Epoche 0: 100 INPI/Block (Konzept)
- [x] Halving alle ~95 Jahre (Konzept)
- [x] Verteilung: 45/20/10/15/10 (Konzept)
- [x] Token-Gebühr: 1000 INPI (50% Burn) (Konzept)
- [x] 1 Projekt pro Creator (Konzept)
- [x] Wallet-Block: 1–12 Monate (Konzept)
- [x] Erstprojekt-Analyse: 12 Monate (Konzept)
- [x] Genesis-Hash-Events (Konzept)
- [x] Pyramid-Recovery-Rat (Konzept)
- [x] 12 Super-Ideen, 7 Community-Ideen und 3 Ultra-Ideen beschrieben

### Technisch noch offen

- [ ] Emissionsmodell mathematisch präzisiert und mit hartem Cap getestet
- [ ] Genesis-Konfiguration für Cosmos SDK erstellt und reproduzierbar
- [ ] Build läuft
- [ ] Lokale Chain produziert Blöcke
- [ ] Transaktionen werden angenommen und Zustandsänderungen verifiziert
- [ ] `x/pyramid` implementiert und getestet
- [ ] Tokenomics, Guardian und Recovery als deterministische Module implementiert
- [ ] Testnet mit mehreren unabhängigen Validatoren getestet
- [ ] Sicherheitsreview und Mainnet-Freigabe