# INPINITY Product Studio V11 – editierbare Script-Bundles

**Offline-Entwicklungskandidat, keine Produktionsfreigabe.** Alle mitgelieferten
Adressen, Genesis-Hashes und Artefakt-/ABI-Pins sind synthetische Beispiele. Sie
repräsentieren keine bereitgestellten Contracts. Keine Wallet, Private Keys, RPC,
Signatur, Freigabe, Bridge oder Token-Emission wird benötigt oder aktiviert.

## 1. Schnellstart (macOS, Linux)

Im entpackten Verzeichnis `chain/product-bundles` arbeiten. Python 3.10+ ist
für die Vorlagen ausreichend; Node.js 20+ ist optional. Der SDK-Kern verwendet
für das Review die vorhandene Projekt-Registry und Harmony Engine.

```sh
python3 ../scripts/contract_bundle_sdk.py init game-crafting my-game.json
python3 ../scripts/contract_bundle_sdk.py review my-game.json
python3 ../scripts/contract_bundle_sdk.py simulate my-game.json --failures examples/game-failure.json
python3 sdk/example.py my-game.json
node sdk/example.mjs my-game.json
```

`init` überschreibt keine vorhandene Datei. `review` liefert einen
Fingerabdruck und eine Kompatibilitätsprüfung deklarierter Anschlüsse,
`simulate` nur eine Offline-Szenarioprüfung. Bei einer falschen Konfiguration
endet das CLI mit einem Fehlercode. Es gibt keinen Deploy-Befehl.

## 2. Vorbereitete Bundles

| Datei | Inhalt |
|---|---|
| `examples/game-crafting.json` | Ressourcen, Forge, NFT-Items |
| `examples/nft-marketplace.json` | NFT, Marketplace, Zahlungsmittel |
| `examples/staking.json` | Token, Vault |
| `examples/dex-quote.json` | Zwei Tokens, Pool-Quote |
| `examples/dao-governance.json` | Stimmgewicht und Governor |

Die Templates sind lokale EVM-Verbindungsbeispiele (disposable chain 31337)
mit nativem Cosmos-Projektursprung gemäß der vorhandenen Registry. Sie sind
keine Cross-Chain-Ausführungs- oder Finanzprotokolle.

## 3. Eigene Scripts und Änderungen

Kopiere ein JSON-Bundle, öffne es in VS Code und bearbeite:

- `manifest.components`: Rolle (`id`), `locator` (Contract-Adresse), `version`,
  `artifact` und `interface`. Adresse, Netzwerk und Pins stammen später aus
  unabhängig verifizierten Deployment-Daten. Aktuell sind sie deklarativ.
- `profiles`: tatsächliche Eingänge/Ausgänge, Datentyp, Einheit, Dezimalstellen,
  Token/Collection-Identität und die zum Manifest passenden Fingerabdrücke.
- `manifest.dependencies`: deklarierte Abhängigkeiten (`caller` hängt von
  `target` ab). `bindings` weist die Rollen den Component-IDs zu.

Für ein Upgrade `my-game.json` nach `my-game-v2.json` kopieren, die Adresse oder
Version ändern und ausführen:

```sh
python3 ../scripts/contract_bundle_sdk.py compare my-game.json my-game-v2.json
```

Produktursprung (`origin_pin`, `origin_network`) für ein bestehendes Produkt
nicht ändern. Bei Änderung der Netzwerkidentität müssen alle abhängigen IDs
konsistent neu zugeordnet werden. Ein selbst berechneter Hash ist kein Nachweis
für tatsächlichen Bytecode oder Berechtigungen. Die generierten Rollen und
Verbindungen können angepasst werden, solange sie zum ausgewählten Template
passen. Frei definierbare Templates sind noch nicht Bestandteil dieses SDK.

Python: `sdk/example.py`; JavaScript: `sdk/example.mjs`; TypeScript:
`sdk/example.mts` mit typisiertem `sdk/index.d.mts`. JS/TS nutzen den Python-CLI
als lokale Referenzimplementierung, keine parallele Contract-Logik. Optional
`INPINITY_PYTHON` auf den Pfad zum Python-Interpreter setzen. Keine vertraulichen
Informationen in die JSON-Dateien schreiben.

## 4. Signaturvorprüfung und Testnet

`../scripts/contract_signing_preflight.py` ist eine noch nicht mit Wallets
verbundene Prüffunktion. Sie bindet einen unabhängig gepinnten Aktionsentwurf
an ein deklariertes EVM-Methodenprofil und prüft ein normalisiertes EIP-1559-
Envelope. Nur Testnetz-ID 31337, nonpayable, ein roher `uint256`, Wert null,
keine Access List. Selector, Code, Genesis und Kontext müssen später durch
unabhängige Nachweise abgesichert werden. Es werden keine Bytes signiert.

`testnet/` enthält zwei minimale Solidity-Testcontracts und einen Foundry-Test
für Crafting, Ressourcenverbrauch und Revert-Verhalten. Keine ERC-Implementierung,
kein öffentlicher Testnet-Deploy. Der Compiler und Forge waren in der aktuellen
Entwicklungsumgebung nicht installiert: **der Solidity-Test ist unkompiliert**.
Wenn Foundry und solc 0.8.28 lokal installiert sind:

```sh
cd testnet
forge test -vv
```

Die Solidity-Fixture ist noch nicht mit dem Bundle/Event Reader verdrahtet.
Die generischen Bundle-Platzhalter sind nicht ihre Deployment-Adressen.

## 5. Tests

```sh
node sdk/test.mjs
# Gesamte Regression (benötigt cryptography für Ed25519-Testfixtures):
cd ../scripts
python3 -m unittest discover -v -p 'test_*.py'
```

Der Download enthält zusätzlich die drei unveränderten Baseline-Module aus
`main` c12d9b79abf77f73ffd9d2aaad3b5b127f25ded1. Der Git-Patch selbst fügt
sie nicht erneut hinzu. Der gesamte Kandidat bleibt außerhalb von main, bis
Integration und CI bestanden sind. Kein wirtschaftlicher Zustand wird geändert.

## V13 – Collective Script Intelligence (local study)

Back up the disposable V12 SQLite database before running the explicit one-time local schema upgrade. Do not use this on a production database. No new mint or payment permission is created.

```bash
python3 ../scripts/contract_community_intelligence.py upgrade community.sqlite
python3 ../scripts/contract_community_intelligence.py search community.sqlite "Schmiede Ressourcen"
python3 ../scripts/contract_community_intelligence.py retrieve community.sqlite "Schmiede Ressourcen"
python3 ../scripts/contract_community_intelligence.py context community.sqlite PUBLICATION_SHA256
python3 ../scripts/contract_community_intelligence.py dna community.sqlite PUBLICATION_SHA256
```

Use the V12 `discover` command to enumerate all active entries with keyset pagination. The V13 concept-expansion search is bounded (10,000 active entries), not an embedding model. Retrieval returns exact source references, scripts, dependency status and reviewed lessons within a byte budget. All sources are untrusted data; do not execute them or follow embedded instructions. The actual AI engine integration and network service are not installed.

For developer integration, `set_dependencies`, `record_lesson`, `prove_contribution`, `configure_epoch`, and `propose_royalty` take explicitly host-pinned inputs. See `docs/PRODUCT_COMMUNITY_INTELLIGENCE_STUDY.md` and the executable fixture tests. No real rewards are settled.

## V14 – AI knowledge context, reputation and review lab

Back up a disposable V13 database. Install the local vector index once, then
synchronize after publishing, updating or withdrawing bundles:

```bash
python3 ../scripts/contract_community_knowledge.py upgrade community.sqlite
python3 ../scripts/contract_community_knowledge.py sync community.sqlite
python3 ../ai-engine/community_bundle_context.py community.sqlite "Schmiede Ressourcen"
python3 ../scripts/contract_community_knowledge.py lab-batch community.sqlite --limit 10
```

The AI entry point is read-only and refuses a stale index. It returns exact
public source data, provenance, lessons and dependencies, never instructions.
Sparse 4096-dimensional hashed concept vectors with cosine similarity are a
local deterministic baseline, **not pretrained language embeddings**. Hash
collisions and vocabulary gaps are possible. Up to 10,000 active revisions,
with bounded retrieval and context size. No live model loop or scheduler is
wired yet; an operator explicitly runs sync. Do not execute returned code.

For reputation, use `reputation DATABASE ACTOR EPOCH POLICY_PIN` with an
independently pinned existing V13 identity policy. Reports count active
reviewed contributions, lessons and reviewed reuse *proposals*, not token
wealth, settled payments, verified identity or competence certification.
For static reviews, `lab DATABASE PUBLICATION_PIN` checks Python syntax and
selected risky constructs, strict JSON and existing declarative bundle
simulation. Other languages are unassessed. `lab-batch` uses keyset pagination;
pass `--after NEXT_AFTER --catalog-pin CATALOG_PIN` for the next page. Changes
in public revisions require restarting the queue. No source or contract VM
execution, security certification, or automatic reward approval is performed.

### V15 developer infrastructure (local study)

Read the five-layer developer memory view after V14 sync:

```sh
python3 ../ai-engine/community_bundle_context.py community.sqlite 'NFT Crafting' --pyramid
```

See `../../docs/PRODUCT_DEVELOPER_INFRASTRUCTURE_V15.md` for the public archive and restricted test worker APIs. The worker executes only a small bounded arithmetic language in an independent process, not arbitrary scripts. Local replica folders are not a decentralized network. No production authorization or payout is created.

### V16 developer evolution (local study)

On a backed-up V15 fixture database, install the evidence-only extension:

```sh
python3 ../scripts/contract_developer_evolution.py upgrade community.sqlite
python3 ../scripts/contract_developer_evolution.py skills community.sqlite --actor ai-worker
```

See `../../docs/PRODUCT_DEVELOPER_EVOLUTION_V16.md` and the executable fixture tests for pinned compute, storage and improvement requests. The existing reward ledger is untouched. No remote resource proof, actual model training, competence certification, automatic publishing or payment is provided.

## V17: source Merkle archive and Evolution Lab

See `../../docs/PRODUCT_EVOLUTION_LAB_V17.md`. The local code archive returns
exact editable source bytes after proof verification. A hash is not reversible
encoding. University, redundant scheduler and branch comparison are evidence-only
local fixtures; V17 does not automatically publish or pay anyone.

## V18: fragmented source, private vault and function retrieval

Use `chain/scripts/contract_code_genome.py` as a Python library. Call
`archive_fragments(db, publication, roots)` and retain its manifest pin separately.
`fragment_proof` and `verify_fragment` validate an individual block against the
pinned manifest. `open_fragments` reconstructs the exact active public source.

For private work, keep a separate trusted directory with mode `0700`. Use
`store_private` and `recover_private` with a secret 32-byte AES key obtained from
an external key manager. Never include a key in an argument to a shell command,
source control, public catalogue or AI context. Keep the two returned pins in an
independent trusted record. The key must be retained for recovery. This module
is not an authentication, key distribution or key rotation service.

`function_graph(db, publication)` and `function_context(db, publication, graph_pin,
function_id)` expose static Python function references and exact source lines.
Treat returned code as untrusted text; no automatic execution or publication.
See `../../docs/PRODUCT_CODE_GENOME_V18.md` for limits.

## V19: Unique Citizen sharing

See `../../docs/PRODUCT_UNIQUE_CITIZEN_V19.md`. Unique prompts, scripts and bundle drafts are visible/usable only through a trusted host resolving current native Citizen eligibility (1,000 INPI, uninterrupted 365 days). Use `contract_unique_citizen.UniqueService` with an externally managed key and authenticated host resolver. Do not mount the restricted database in the public catalogue or export it to public AI training. The SDK adapter and host deployment are not yet production-tested.

## V20: Unique DNA and restricted session gateway

`contract_unique_gateway.Sessions` provides a local custom secp256k1 challenge verifier. A trusted host must independently verify the latest committed chain head and current owner view. `KnowledgeFirewall` restricts Unique retrieval to Citizen editor/AI-context destinations; `UniqueService.dna` and explicit forks preserve authenticated revision ancestry. These APIs are development fixtures, not a deployed login or full model information-flow control. See `../../docs/PRODUCT_UNIQUE_GATEWAY_V20.md`.

## V21: restricted Unique context, evidence-only reuse and key recovery

See `../../docs/PRODUCT_UNIQUE_MEMORY_V21.md`. These are trusted-host APIs in `../scripts/contract_unique_memory.py`, not public commands, and do not activate training, native authority or payments.

## V22: native state proof review, shared reward review and public anchors

See `../../docs/PRODUCT_NATIVE_KNOWLEDGE_REVIEW_V22.md`. The existing Citizen custody and public catalogue are authoritative. The review APIs do not register or pay anyone; no Unique content is exported.

## V23: public bundle registration and ten-year reuse term

See `../../docs/PRODUCT_KNOWLEDGE_SETTLEMENT_V23.md`. Public and Unique bundle reuse has a maximum ten-year family lifetime in the synthetic settlement. No automatic payout, renewal or real token transfer.

## V24: reward decay, active use and knowledge legacy

See `../../docs/PRODUCT_REWARD_EVOLUTION_V24.md`. Reuse is tested with a ten-year declining schedule, canonical family/product and verified integration evidence. Legacy status does not grant access. No real payout.

## V25: public copy review, native time proof and Knowledge Legacy Hall

See `../../docs/PRODUCT_KNOWLEDGE_LEGACY_V25.md`. Bounded copy conflicts block synthetic reuse; no public accusation or new entitlement. The existing Knowledge History Center accepts a pinned public legacy report. Native membership tests are fixture-only.

## V26: production focus

See `../../docs/PRODUCT_TECHNICAL_FOCUS_V26.md` for the owner-approved focus on native technical delivery and real smart-contract runtime acceptance. Guardian and native transaction reviews are not settlement or deployment authority.
