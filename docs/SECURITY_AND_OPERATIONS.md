# INPinity Pyramid Chain — Sicherheits- und Betriebsgrundlagen

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

- **Status:** Betriebsentwurf
- **Geltung:** Repository, lokale Entwicklung, Testnet-Vorbereitung
- **Priorität:** Secrets-Schutz und sichere Reproduzierbarkeit

## 1. Umgang mit historischen Schlüsseln und Secrets

Historische Deployer-Adressen, Contract-Keys, Treasury-Keys, Token-Keys und API-Secrets wurden in früheren Projektgesprächen erwähnt. Einige Werte können bereits offengelegt worden sein.

**Regel: kein historischer Schlüssel und kein früheres Secret wird erneut verwendet.** Ein öffentlich sichtbarer Wert wird als kompromittiert behandelt, bis eine unabhängige Prüfung das Gegenteil belegt. Private Schlüssel, Seed-Phrasen, Passphrases, API-Tokens oder vollständige Secret-Werte gehören weder in dieses Dokument noch in Git.

Wenn ein Secret möglicherweise veröffentlicht wurde:

1. betroffenen Dienst/Key identifizieren;
2. Berechtigungen und Assets prüfen;
3. Key widerrufen oder ersetzen;
4. Assets kontrolliert migrieren, falls erforderlich;
5. Logs und Zugriffshistorie prüfen;
6. Vorfall dokumentieren, ohne das Secret erneut zu kopieren.

Eine Adresse ist nicht automatisch ein privater Schlüssel; trotzdem werden hier keine historischen sensiblen Werte wiederholt.

## 2. Repository-Schutz

- `.env`, `.env.*` mit Ausnahme sicherer Beispielvorlagen ignorieren.
- Keine Mnemonics, Keystores, Validator-Privkeys, RPC-Schlüssel, API-Tokens oder Wallet-Backups committen.
- Keine lokalen Node-Homes, Datenbanken, Snapshots oder Testnet-Privatdaten versionieren.
- `.env.example` enthält ausschließlich leere Platzhalter.
- GitHub 2FA und dedizierte SSH-Schlüssel verwenden.
- Branch-Schutz und Review vor Merge aktivieren.
- `main` bleibt geschützt; Entwicklung über Feature-Branch und PR.

Ein vorgeschlagener grep-Pre-Commit-Check ist nur ein einfacher Zusatz. Er erkennt nicht alle Secrets und kann harmlose Treffer liefern. Ein dedizierter Secret-Scanner und serverseitige Secret-Scanning-Regeln sind vorzuziehen.

## 3. Wallet- und Signaturhierarchie

Zielbild für spätere Produktionsphasen:

- getrennte Identitäten für Validator, Governance, Treasury, Deployment und Betrieb;
- Hardware-Wallets für kritische administrative Schlüssel;
- 2-of-3 Multisig als zu prüfendes Ziel für Treasury-/Admin-Aktionen;
- BIP-39-Passphrase nur als zusätzliche Schutzschicht, nicht als Ersatz für sichere Backups;
- Offline-Backups an getrennten, kontrollierten Orten;
- dokumentierter Wiederherstellungs- und Rotationsprozess.

Diese Zielarchitektur ist kein Bestandteil der ersten lokalen Testchain. Testvalidator-Schlüssel müssen eigens für Testzwecke erzeugt werden.

## 4. Cosmos-SDK-/CometBFT-Konsenssicherheit

- Alle konsensrelevanten Berechnungen müssen deterministisch sein.
- Keine Netzwerkaufrufe, Systemzeit, Zufallsquelle oder externe Oracle-Abfrage im Konsenspfad.
- Keine Float-Arithmetik für Token, Scores oder Reward-Buchungen.
- Alle Eingaben begrenzen und kanonisch serialisieren.
- Integer-Überläufe und ungültige Koordinaten explizit testen.
- PrepareProposal und ProcessProposal müssen deterministisch zusammenpassen.
- Upgrade- und Genesis-Parameter versionieren.
- AppHash-Abweichungen zwischen Nodes sind ein Stop-Signal.

CometBFTs BFT-Sicherheitsannahmen dürfen nicht durch externe Reputation, GitHub-Commits oder Guardian-Verfügbarkeit ersetzt werden.

## 5. Anti-Scam und Oracles

Preisverlust, Liquidität, Holder-Verteilung und Wallet-Funding sind externe oder aus Marktdaten abgeleitete Signale. Sie sind manipulierbar.

Daher:

- keine dauerhafte Sperre aufgrund eines einzelnen Preis-Oracles;
- Datenquellen, Zeitfenster und Manipulationsschutz spezifizieren;
- Schutzmaßnahmen von Strafen trennen;
- betroffenen Accounts Einspruch und unabhängige Prüfung ermöglichen;
- Oracle-Ausfall darf den normalen Konsens nicht stoppen;
- Creator-Sanktionen gehören später in x/creator, nicht in x/guardian.

## 6. Backups und Recovery

- regelmäßige verschlüsselte Backups;
- mindestens zwei unabhängige Archivbetreiber als Ziel;
- getrennte administrative Konten und Storage-Provider;
- Snapshots mit Manifest, Versionskennung und SHA-256-Prüfsumme;
- Restore-Tests in isolierter Umgebung;
- kein automatisches Löschen alter Snapshots während eines Vorfalls;
- Recovery darf den ursprünglichen genesis_slot_root nicht ersetzen.

Externe Witnesses sind zusätzliche Belege, keine alleinige Quelle für die Chain-Wahrheit.

## 7. Infrastruktur

Die ursprünglichen Minimalwerte (4–6 CPU-Kerne, 16–32 GB RAM, 250–500 GB NVMe, 10+ Mbit/s, Ubuntu 22.04) sind Planungswerte, keine validierten Produktionsanforderungen.

Vor Providerwahl und Mainnet:

- Lasttests mit realistischer Transaktionsrate;
- Disk-Wachstum und State-Bloat messen;
- Netzwerk- und Peer-Anforderungen dokumentieren;
- Monitoring für CPU, RAM, Disk, Peer-Zahl, Height, AppHash und Validator-Signierstatus;
- Alarmierung und Incident-Runbooks;
- Betriebssystem- und Paketupdates kontrolliert einspielen.

Docker-Images müssen auf eine konkrete Go-/SDK-kompatible Toolchain und möglichst auf Image-Digests festgelegt werden. Der bewegliche Tag `golang:1.25-bookworm` ist nicht automatisch kompatibel mit dem lokal beschriebenen Scaffold.

## 8. Produktionsfreigabe

Kein Mainnet vor:

- reproduzierbarem Clean-Checkout-Build;
- mehreren unabhängigen Nodes;
- längerem Testnet-Betrieb;
- Snapshot-/Restore-Proben;
- externer Sicherheitsprüfung;
- dokumentiertem Incident- und Key-Rotation-Verfahren;
- Governance- und Upgrade-Prozess;
- ausdrücklicher Freigabe.

## Update 206–225: redacted Git snapshot and invariant review

`chain/scripts/secret_guard.py` examines committed blobs (HEAD and pinned
baseline 12dcd8350e5a7b25ddcc02f60fb6151ad5ce6d05), narrow credential formats and sensitive filenames.
CI rejects new matches relative to that baseline. Only aggregate counts,
revision and skip counts are emitted: no matched text, credential digests,
paths, working-tree files, env variables, or private node homes. Oversized
blobs and non-blobs are counted as skipped. This is supplementary detection,
not a complete history scan, entropy scanner, mnemonic detector or proof
of safe keys. Baseline matches are not approved or automatically removed.
If findings occur, review locally with a trusted redacting scanner; revoke
or rotate exposed credentials through their original provider. Do not
paste secrets into tickets/chat or rewrite shared history automatically.
Production key inventory must contain public identifiers and role only.
Validator consensus signing, node P2P identity, operator wallet, treasury,
CI deployment and external anchor roles remain separate. Verify new keys
and backup offline before any rotation; avoid running two validators with
one consensus key, preserve signing state, rehearse on disposable nodes.
No production rotation, revocation or transfer is performed by this code.

Security-Report bindet das Journal zusätzlich an denselben Genesis-
Fingerprint und verlangt den externen Journal-Pin. Optional wird ein
älterer Recovery-Checkpoint vollständig mit dem bestehenden Verifier
nachgeprüft und auf dieselbe Identität geprüft. Keine lückenlose
historische Verbindung zwischen diesen separaten Fenstern behauptet.

## Update 226–248: key lifecycle, multisig and staging guard

Public-only P-256 registry study in chain/offchain/keypolicy: pinned epoch
history, separated roles, immutable key identity/role, retired keys cannot
return, exact 2-of-3 treasury review signatures, 48h proposed-time delay,
expiry and ordered synthetic budget/nonces. P-256 is a laboratory choice,
not the Cosmos SDK transaction format or hardware-wallet compatibility.
Supplied observation time, registry identity and funding are assertions;
no proof that approvals existed before the delay, no signing/broadcast or
live treasury authority. Registry rotation invalidates pending intents.

Secret Guard --staged scans Git index objects only and rejects unmerged or
changed indexes; optional pre_commit_security.sh is not installed automatically.
Use an existing pre-commit hook integration rather than overwrite it.
Existing .env.example remains the reference, use placeholders only; keep
BIP-39 passphrases separate from seed backups, verify recovery offline,
use hardware signing and account 2FA where supported. No real key changes.

Legacy assets: registry study binds source asset, transaction/index and
funded allocation; no proof of ownership/finality or asset transfer.
contracts-legacy remains reference only; UUPS not a Cosmos SDK migration.
Infrastructure plan models 1/10/100 TPS, 6s blocks, 365-day years, 4/20/250/1000
years, three archive copies and 30-day hot retention. Excludes SDK state,
compression, consensus network traffic and operational overhead. Provider
names are comparison candidates only, no current verification or purchase.

Follow-up: signed intents additionally bind the precise synthetic budget and
per-intent limit. A different budget cannot reuse the same approvals.
The staged/HEAD fail-new gate now also rejects skipped objects (large
blobs or non-blobs) rather than silently marking incomplete coverage as
passing; independent full-history and credential audits remain necessary.
Infrastructure JSON can be archived with --output (exclusive creation).

249–265: chain/ops/Dockerfile is a candidate, not an installed service.
Build from a tracked Git archive only, supply independently reviewed
GO_BUILD_IMAGE and RUNTIME_IMAGE digest references. Keep private node
homes outside build context; runtime uses UID 10001. No exposed ports,
no automatic init or start. Validator/RPC/archive roles from deployment
profile remain review-only. Actual build compatibility, image provenance,
state-sync, networking and production hardening require separate checks.

Container candidate downloads pinned Go module dependencies before
verification and build. Base-image digest references require independent
review; no build or runtime compatibility asserted yet.

### 2026-12-25 — Deep Mainnet Audit

> **Deep Mainnet Audit 25.12.2026:** [Modul-Scores, fehlende Fähigkeiten, Mermaid, 50 Verbesserungen und Arbeitsbatches](PRODUCTION_HARMONIZATION.md#25122026--deep-mainnet-audit-und-superierung). Basis `580413c`: alle drei Workflows erfolgreich, 13 Jobs PASS/1 übersprungen, 12/12 EVM-Kandidatentests und separater H=90-Boundary-Replay PASS. Keine Produktionsfreigabe. DEC-022 Scope explizit entscheiden.
Nächste P0: vollständige Custody-Quellen und Write-Journal; reguläre VM erst nach Scope und Kompatibilitätsabnahme. Keine Gate-Promotion.


### 2026-12-25 — P0 validator restart CI repair (feature work paused)

At predecessor `eaefaf6`, Go job [160288829320](https://github.com/Xpective/inpinity-pyramid/actions/runs/51846399314/job/160288829320) failed in `native_validator_drill.py:170` during the loopback restart wait. All four fresh observations reported H40 with common H38 AppHash, block hashes and archive pin; the old timeout output did not include requested height, actual authenticated peer lists or the second sampled snapshot. Thus the exact cause of the missing full-mesh gate is not proven. The signed SDK test passed its recorded Citizen/funding stages before the drill. CometBFT v0.40.1 [switch.go](https://github.com/cometbft/cometbft/blob/v0.40.1/p2p/switch.go) documents initial asynchronous dialing and retry behavior including handshake failure and duplicate dial exit; an incomplete peer edge is a plausible liveness risk.

Three repair-only changes: (1) local/private review validator periodically retries absent pinned peer endpoints (five-second cadence, deterministic smaller NodeID owns each edge, existing Comet transport/filters retained); no new endpoints, public RPC, signer exception or production config. `TestMissingValidatorRepairPeers` covers missing/connected/duplicate/unknown/wrong-IP endpoints and ownership. (2) Strict drill gate compares the same accepted monitor/snapshot point including archive pin and all three authenticated enrolled peer links per node, verifies the exact accepted proof snapshots, rejects inconsistent/advanced samples; timeout includes reason, minimum height and peer sample rather than relaxing the 80-second bound or proof requirements. (3) Add negative gate regressions to existing `test_native_local_tools.py` CI discovery. Tests authored; exact revision Go build, private/loopback drill and CI pending. No new Custody feature or audit gate closed. Scores remain 70/25/35. Resume positive Rarity, cross-segment claim provenance and economic liability classification only after green required CI. No mainnet or economic-policy changes.

### 2026-12-26 — Production Testnet Master Audit

> **Production Testnet Master Audit 26.12.2026:** [Bewertung, Prioritäten, 66 Verbesserungen, Vergleiche und automatisierter Release-Pfad](PRODUCTION_HARMONIZATION.md#26122026--production-testnet-master-audit-und-automatisierter-release-pfad). Basis `5aeaafb`, 12/12 EVM-Kandidatentests, 16 Economic-Ausführungen und neuer H30-Upgrade-Schritt PASS; Custody 2/5, Testnet-Index 47.84 (heuristisch), keine formale Freigabe. Vollständigen Head-CI-Status gesondert prüfen.
P0 zuerst: exact CI, Scope/DEC, 5/5 owning sources, native Monetary, complete writes, reguläre VM. Kein Gate oder Runtime durch diesen Audit aktiviert.

[Release-Umfang und Protocol DNA](PRODUCTION_HARMONIZATION.md#release-umfang-und-protocol-dna) · Der Explorer prüft drei CI-Meldungen. Das Testnet-Profil verbindet Genesis, Supply, Binary, Modulversionen und den H2.1-Nachweis. DEC-022 bleibt für 1.0 deaktiviert. Alle Freigaben bleiben gesperrt.

### 2026-12-26 — Abend-Audit

> **Abend-Audit 26.12.2026:** [Fünf Custody-Quelltypen, Scores, 45 Korrekturen und native/EVM-Release-Lanes](PRODUCTION_HARMONIZATION.md#26122026--abend-audit-fünf-custody-quelltypen-und-regulärer-release-pfad). Basis 7b3053f; letzter bei Erstprüfung vollständig grüner Stand 1c29e8a, 5/5 private Quelltypen und 17 Bewegungen, keine produktive Freigabe. Testnet-Planungsindex 51.64 (heuristisch); DEC-022 EVM für 1.0 deaktiviert, SC-CI bleibt Pflicht. Head-CI gesondert prüfen.
5/5 private Quelltypen sind kein vollständiger produktiver Custody-Kern. P0: reguläres natives Wiring, authentifizierte vollständige Multi-Owner-Quellen, bounded Proof-Collector, Write- und Fee-Coverage. Keine Runtime-/Gate-/DEC-Aktivierung.

### 2026-12-26 — Nacht-Audit

> **Nacht-Audit 26.12.2026:** [Native Flow, Proof-Skalierung und 45 Korrekturen](PRODUCTION_HARMONIZATION.md#26122026--nacht-audit-native-flow-integrität-proof-skalierung-und-produktionskomposition). Basis 9eb84d3, f930848 alle drei Workflows grün, 22 gemeinsame private Bewegungen, 147 sends in elf Performance-Übergängen, median −46.04% ns/op; Testnet-Planungsindex 54.36 (heuristisch). Private Runtime, 256-Flow-Window und 4096-Konten-Cap bleiben Blocker. Head-CI gesondert prüfen.
Keine Runtime-, Parameter-, Scope- oder Gate-Aktivierung.
