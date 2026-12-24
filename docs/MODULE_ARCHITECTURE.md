# INPinity Pyramid — Zielarchitektur der Module

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- Stand: 17.12.2026
- Branch: `main`
- Chain-Quellbaum: `chain/`
- Leitentscheidung: PYRAMID-FIRST
- Status: Modulplan für die Katalogideen 1–353 und die separat gekennzeichneten Assistentenvorschläge 354–371; die zwölf Ökonomieideen 122–133 sind bereits im Ursprungskatalog enthalten.
- Wichtig: Dieser Plan ordnet Zuständigkeiten zu. Er legt keine offenen Tokenomics-, Governance- oder Konsensentscheidungen fest und ist keine Freigabe, alle Module sofort anzulegen.

## 1. Grundregeln

Die Architektur-Leitlinien 385–391 sind angenommen; die konkrete Block-/Slot-Regel bleibt OPEN. Eine Blockreferenz ist kein Claim und kein Slot-State-Übergang. Es wird deshalb kein zusätzlicher EndBlock-Hook in x/pyramid allein für diese Referenz eingeführt.

1. **Eine Chain:** Alle Cosmos-SDK-Module und konsensrelevanten Implementierungen liegen ausschließlich unter `chain/`.
2. **Ein State-Owner pro Domäne:** Jedes dauerhaft gespeicherte Feld hat genau ein zuständiges Modul. Andere Module greifen nur über definierte Keeper-/Query-Schnittstellen darauf zu.
3. **Pyramid-first:** `x/pyramid` bleibt Ursprung der unveränderlichen Genesis-Identität. Kein anderes Modul darf den Genesis-Root oder historische Pi-/Phi-Daten verändern.
4. **Keine leeren Scaffolds:** Ein neues `x/*`-Modul entsteht erst, wenn ein vollständiger vertikaler Anwendungsfall, Protobuf-Vertrag, State-Modell, Genesis-Verhalten, Tests und Abnahmekriterien feststehen.
5. **Off-chain vor on-chain:** Indexer, Medien, Reputationsermittlung, Guardian-Signaturen, Scam-Signale, Relayer-Monitoring und Dashboards bleiben zunächst außerhalb des Konsenspfads.
6. **Konsens-Gates:** Block-/Slot-Zuordnung, Epochengrenzen, Emissionsregeln, Gebühren, Claims, Slashing und automatische Sanktionen brauchen jeweils eine eigene Spezifikation/ADR, deterministische Tests, Upgrade-Analyse und ausdrückliche Freigabe. Die angenommenen Leitlinien 385–391 entscheiden DEC-002 nicht.
7. **Keine zweite Genesis-Wahrheit:** Recovery, NFT-Zertifikate, Explorer und externe Anker referenzieren die kanonische Chain-ID und den Pyramid-Genesis-Root; sie erzeugen keinen konkurrierenden Root.

## 2. Zielmodule und Zuständigkeiten

| Modul / Domäne | Alleinige Zuständigkeit | Zugeordnete Ideen | Status und Grenze |
|---|---|---|---|
| `x/pyramid` | Genesis-Identität, Geometrie, Pi-/Phi-Daten, kanonischer Root, später Slot-Proof-Queries | 1–33, 179–190, 295–302, 206–213 | **Bestehend / V1-KERN.** Genesis- und Merkle-Freeze-/Node-Gates bleiben offen. |
| `x/creator` | Creator-Registry, Projektstatus, Slot-Referenzen, Claims, Konflikte, Herkunftsreferenzen und eigener mutable Slot-State | 61–84, 303–318, 127, 132, 385–391 | **SPÄTER.** Erst nach Block-/Slot- und Claim-Spezifikation. x/pyramid bleibt read-only Autorität für Genesis-Identität; keine Änderung des Genesis-Roots. |
| `x/recovery` | Checkpoint-Metadaten, Recovery-Anträge/Protokollzustand, Restore-Referenzen | 85–120, 327–334, 124 | **SPÄTER.** Proof-Format, Finalität und Restore-Vertrag müssen zuerst feststehen. |
| Guardian / Witness (off-chain) | Externe Attestationen, unabhängige Witness-Belege und Signaturen | 100–120, 141–143, 329–333 | **OFF-CHAIN.** Kein Konsens-Gatekeeper, kein automatischer Chain-State-Eingriff. Deshalb zunächst kein Cosmos-SDK-State-Modul `x/guardian`. |
| `x/evolution` | Versionierte Epochen-/Regelwechsel, nur falls später ausdrücklich on-chain erforderlich; Analyse zunächst off-chain | 144–156, 200–202, 128 | **FORSCHUNG / SPÄTER.** Epochengrenzen und Block-Caps sind konsensrelevant und brauchen eine ADR. |
| `x/poc` | Nachweisbare Beiträge/Proof-of-Creator, Evidenzreferenzen und Review-Zustände | 123, 319–326, 148–153 | **ZUNÄCHST OFF-CHAIN.** Keine Auswirkung auf Validator-Voting-Power, Slashing oder automatische Sperren. |
| `x/tokenfactory` | Token-Denom-Erzeugung, Creator-Admin, Namespace- und Berechtigungsregeln | 170, 191–193, 54–55, 131 | **SPÄTER.** Abhängig von Creator-Regeln, Gebührenmodell und Supply-Invarianten. |
| Cosmos SDK `x/mint` (bestehend) + ggf. klar abgegrenzte INPI-Erweiterung | INPI-Minting, Emissionsplan, Supply-Cap und Burn-Regeln; vorhandenes SDK-Modul zuerst konfigurieren/prüfen | 34–60, 122, 126, 368 | **SPÄTER / OFFEN.** Kein separates Custom-`x/mint`-Scaffold anlegen, solange das SDK-Mint-Modul den Bedarf abdeckt. Dynamische Inflation und Burn-/Buyback-Mechanik benötigen ein gemeinsames Supply-Modell. |
| Cosmos SDK `x/distribution` (bestehend) + ggf. Erweiterung | Validator-/Community-Rewards und ggf. klar abgegrenzte Creator-Pool-/Vesting-Erweiterung | 49–60, 129–131 | **SPÄTER / OFFEN.** Das vorhandene SDK-Modul zuerst nutzen und seine Grenzen prüfen; kein paralleles Custom-`x/distribution` ohne belegte Notwendigkeit. Beträge, Asset, Anspruchsregeln, Rundung und Zeitplan sind nicht freigegeben. |
| IBC-Go-Module in `chain/app` (bestehend) + ggf. INPI-spezifische Adapter | IBC-Clients, Transfers, Asset-Mapping und Replay-Schutz | 125, 195–199, 335–342 | **SPÄTER.** IBC-Go v11 ist bereits integriert. Kein zusätzliches Custom-`x/ibc`-Scaffold, solange keine eigene Chain-State-Verantwortung nachgewiesen ist. Eine produktive Verbindung braucht pro Gegenstelle ein Threat Model. |
| `x/evm` (optional) | EVM-Ausführungsumgebung und Kompatibilität | 174, 237, 252 | **OPTIONAL / NICHT V1-KERN.** Nicht parallel zum schlanken Pyramid-first-Kern einführen. |
| Off-chain Explorer / Indexer | Suche, Proof-Viewer, Analytics, Netzwerkstatus, Daten-Provenienz | 120, 343–350, 348–350 | **OFF-CHAIN.** Projektion und Diagnose, niemals Autorität über kanonischen Chain-State. |


## 2.1 Bereits vorhandene Cosmos-SDK-/IBC-Basismodule

Die Zielarchitektur darf vorhandene SDK-Funktionen nicht als neue Custom-Module duplizieren. Der aktuelle App-Quellbaum bindet bereits Cosmos-SDK-Module wie `x/mint`, `x/distribution`, `x/staking`, `x/bank`, `x/gov`, `x/epochs` und IBC-Go-Komponenten ein. Deshalb gilt:

- Vor einer neuen Implementierung wird zuerst geprüft, ob ein vorhandenes SDK-/IBC-Modul die Funktion bereits abdeckt.
- INPI-spezifische Regeln werden, soweit möglich, über Konfiguration, bestehende Hooks/Keepers oder eine kleine klar abgegrenzte Erweiterung umgesetzt.
- Ein eigenes Modul wird nur angelegt, wenn es eine eigenständige State-Domäne besitzt und die SDK-Erweiterung nicht ausreichend ist.
- Insbesondere sind `x/mint`, `x/distribution` und IBC-Go nicht als drei leere neue Custom-Module zu scaffolden.

Diese Regel ändert keine Tokenomics-Parameter und erteilt keine Freigabe zur Aktivierung der Produktions-Denomination.

## 2.2 Deterministische Pyramid-Analyse

Ideen 17–25 sind als versionierte read-only Referenz unter `chain/x/pyramid/analysis` umgesetzt; siehe `PYRAMID_ANALYSIS.md`. Der Rarity-Score bleibt off-chain und verändert weder Genesis noch Konsenszustand; on-chain Aktivierung und wirtschaftliche Nutzung bleiben ADR-/Freigabe-pflichtig.

## 3. Die zwölf Ökonomie-Erweiterungen 122–133

Die zwölf Ideen stehen bereits im ursprünglichen Katalog unter 121–133; sie werden hier **nicht dupliziert oder neu nummeriert**. Die Nummer 121 ist die Überschrift/Sammelposition, die zwölf konkreten Vorschläge sind 122–133.

| Idee | Vorschlag | Primärer Ort | Abhängigkeit / Schutzgrenze |
|---:|---|---|---|
| 122 | Dynamische Inflation nach Volumen | `x/mint` | Volumenquelle, deterministische Messperiode, Supply-Cap und Integer-Arithmetik definieren; externe Preise/Oracles nicht ungeprüft in Konsenslogik. |
| 123 | Creator-Scale-Reputation | `x/poc` → `x/creator` | Zunächst off-chain; Evidenz, Sybil-Schutz, Einspruch und Manipulationsschutz; kein Voting-Power-Bonus. |
| 124 | Merkle-Proof-Recovery | `x/recovery` + `x/pyramid`-Proof-Schnittstelle | Erst nach Merkle-Freeze und unabhängig geprüfter Proof-Spezifikation. |
| 125 | IBC-Eureka / Multichain-Pools | `x/ibc` | Light-Client-, Upgrade-, Asset-Mapping- und Bridge-Threat-Model. |
| 126 | Burn-Gebühren mit Rückkaufmechanismus | `x/mint` für Burn; Buyback außerhalb des Konsenspfads | Burn und Rückkauf sind getrennte Vorgänge. Rückkauf benötigt Treasury-/DEX-Regeln und darf keine ungeprüfte Preisquelle in den Konsens bringen. |
| 127 | Genesis-Hash-NFT als Proof of Origin | `x/creator` mit Referenz auf `x/pyramid` | Zertifikat referenziert Chain-ID und Genesis-Root; es besitzt oder verändert nicht die Genesis. |
| 128 | Block-Cap pro Epoche | `x/evolution` (ggf. Schnittstelle zu `x/mint`) | Bedeutung von „Cap“, Epochengrenze und Wirkung auf Blockproduktion/Emission zuerst in ADR definieren. |
| 129 | Creator-Pool-Verteilung alle 100 Blöcke | `x/distribution` | Snapshot-Höhe, Anspruchsberechtigung, Rundung und Replay-Schutz festlegen; 100 Blöcke sind derzeit nur Vorschlag. |
| 130 | First-Creator-Bonus mit Vesting | `x/distribution` | Offene Entscheidungen 291/292 zu Betrag und Asset zuerst lösen; keine Werte voraussetzen. |
| 131 | Token-Gebühr in INPI mit Burn-Anteil | `x/tokenfactory` + `x/distribution` / `x/mint` | Gebührenhöhe, Aufteilung, Denomination, Rundung und Gebührenbefreiung festlegen. |
| 132 | Pyramiden-Slot als Creator-Identität | `x/creator` referenziert `x/pyramid` | Eindeutigkeit, Claim-Konflikte und Slot-Zuweisung erst nach Block-/Slot-ADR. |
| 133 | Automatisierte Scam-Erkennung | Off-chain Analyse für `x/creator` / `x/poc` | Signale erklären und Einspruch ermöglichen; kein automatischer dauerhafter Bann, Slashing oder Konsensveto. |

## 4. Modul-Abhängigkeiten und Reihenfolge

```text
Cosmos SDK / CometBFT App
          |
          v
      x/pyramid
          |
          v
Produktions-Genesis + Node-/AppHash-/Restore-Nachweis
          |
          v
Merkle-Proof-Spezifikation + Block-to-Slot-ADR
          |
    +-----+-------------------+
    |                         |
    v                         v
 x/creator              Explorer / Indexer
    |                         |
    v                         v
 x/tokenfactory          Proof-Verifikation
    |
    +--------------------------+
    |
    v
 x/mint <------> x/distribution
    |
    v
 x/recovery <---- Guardian/Witness (off-chain)
    |
    v
 x/ibc
```

`x/evolution` und `x/poc` beginnen als Analyse-/Spezifikationsarbeit außerhalb des Konsenspfads. Ein späterer on-chain Anteil wird separat begründet. `x/evm` bleibt optional.

## 5. Was jetzt tatsächlich gebaut wird

**Jetzt:** nur das bestehende `x/pyramid` und die gemeinsame App-/Chain-Basis vervollständigen. Die bestätigten lokalen Go-Tests, `go vet` und `go build` sind ein guter Stand; sie ersetzen noch nicht die offenen Produktions-Node-, 100-Block-, Neustart-, Restore- und unabhängigen AppHash-Gates.

**Danach, in dieser Reihenfolge:**

1. Produktions-Genesis in isoliertem Node-Home, 100 Blöcke, Neustart/Restore und unabhängige AppHash-Reproduktion nachweisen.
2. Merkle-Encoding unabhängig reviewen und erst nach ausdrücklicher Freigabe einfrieren; Block-to-Slot-ADR entscheiden.
3. `x/creator` als erstes neues On-chain-Domänenmodul spezifizieren und einen vollständigen Claim-/Registry-Vertikalschnitt testen.
4. Guardian/Witness und Recovery zunächst off-chain bzw. mit minimalen, klar spezifizierten Checkpoint-Referenzen entwickeln.
5. Tokenfactory-Integration und INPI-spezifische Erweiterungen erst nach einem konsistenten, simulierten Supply-/Fee-/Vesting-Modell implementieren; vorhandene SDK-Module zuerst konfigurieren/prüfen.
6. `x/ibc` erst nach Asset-Mapping, Light-Client- und Upgrade-Sicherheitsprüfung integrieren.
7. `x/evolution`, `x/poc` und optional `x/evm` nur nach separater Spezifikation und Freigabe.

## 6. Ablösung von x/chain

Das vorhandene `chain/x/chain` ist weiterhin ein generisches Scaffold und derzeit in App-Wiring, Depinject und Modul-Lifecycle eingebunden. Es wird **nicht jetzt gelöscht**. Erst wenn die Zielmodule ihre tatsächlich benötigten Verantwortlichkeiten übernommen haben, alle Referenzen entfernt und Genesis-/Versionierungs-/Build-Tests bestanden sind, wird die Ablösung als eigener, überprüfter Commit durchgeführt.

## 7. Freigabestatus

- **Bestätigte Leitplanken:** Pyramid-first; CometBFT; ein kanonischer Genesis-Merkle-Baum; Guardians off-chain; keine On-Demand-Aktivierung und keine Wallet-Migration in v1.0.
- **Vom Projektinhaber bestätigte Zielmodule:** `x/pyramid`, `x/recovery`, `x/guardian` (nur off-chain), `x/evolution`, `x/poc`, `x/creator`, `x/tokenfactory` sowie vorhandene SDK-/IBC-Go-Module `x/mint`, `x/distribution` und IBC-Go; `x/evm` optional.
- **Nicht beschlossen:** konkrete Emissionswerte, dynamische Inflationsformel, Rückkaufmechanik, Gebühren, Vesting, Epochengrenzen, Block-Cap, Claims und Sanktionen.
- **Implementierungsregel:** Aufnahme in diesen Modulplan ist keine automatische Freigabe für konsensrelevanten Code. Jede Funktion erhält Spezifikation, Tests, Sicherheits-/Upgrade-Review und erforderliche ausdrückliche Freigabe.

## AI Citizen Zielmodul (18.12.2026)

[AI Citizen Masterplan](AI_CITIZEN_MASTERPLAN.md): x/ai bleibt Knowledge Registry; x/citizenship und entsprechende Proto-Pfade sind ein Modulvorschlag, kein bestehendes Wiring. Identität, Rechte, Treasury, menschliche Citizen Governance, Audit und Validator-Eligibility getrennt; Standardmodule prüfen. Off-chain unter chain/ai-engine; 37/63 und separater BFT-Cap gemäß [Sovereignty](HUMAN_SOVEREIGNTY_63_37.md). DEC-024–031 und Produktions-Gates vor Umsetzung.

## Tokenfactory-Kandidat (20.12.2026)

[Idee 400](NATIVE_TOKENFACTORY_V1.md): rein funktionales Go-Paket
unter chain/x/tokenfactory/policy, kein registriertes SDK-Modul.
Cap-/Burn-/Admin-/Namespace-Regeln als Entwurf, x/creator und x/bank
bleiben die vorgesehenen Autoritäten. Keine Konsensaktivierung.

## App-Wiring-Readback (23.12.2026, P0-Teilprüfung)

Quelle: `03b2b504aa593f76c96a29525027f1cd76a6ea3b`, `chain/app/app.go`, `chain/app/app_config.go`, `NATIVE_TOKENFACTORY_V1.md`, `CREATOR_REGISTRY_V1.md`. Historischer Zielplan oben bleibt erhalten; dies ist ein Quelltextabgleich, keine Runtime-Abnahme.

| Domäne | Beobachtete Quelle / Zielautorität | Offene Grenze |
|---|---|---|
| Bank / Supply | SDK BankKeeper ist im App-Wiring eingebunden | Alle tatsächlichen Mint-/Burn-Aufrufer und Module-Accounts pro Release-Profil abgleichen |
| Native Emission | SDK Mint und Distribution eingebunden; app.go setzt im nativen Pfad NativeMintRestriction | Vollständiger Supply-Pfad, Emissions-/Burn-/Reward-Konservation und atomarer Settlement-Nachweis |
| Pyramid | PyramidKeeper und Pyramid-Modul im App-Wiring | Genesis unveränderlich; DEC-002/007/008 normative Auswahl und Freigabe offen |
| Creator / Tokenfactory | In diesen beiden App-Dateien keine entsprechende App-Modulregistrierung; Tokenfactory Policy laut Spezifikation isoliert | Persistenter Creator-State, authentifizierte Claim-/Projektberechtigung, native Msg-/Query-/Bank-Wiring |
| Generisches x/chain | ChainKeeper und Modul-Lifecycle weiterhin eingebunden | Nicht löschen oder durch zweites Modul ersetzen ohne vollständige Abhängigkeitsprüfung |
| Vault / LP / Credit | Kandidaten und getrennte Zielzuständigkeiten; Bank bleibt Bestandsautorität | Keine doppelte Budgetbuchung oder ungesicherte LP-/Kreditansprüche; tatsächliches Wiring separat abnehmen |
| KI / Indexer | Kein Ersatz für Bank-, Claim- oder Konsensautorität | Signierte Evidenz ist keine alleinige Finanzfreigabe |

Nächster Schritt: tatsächliche Store-/Keeper-/Msg-/Module-Account-Lesepfade pro Profil inventarisieren, dann normative DEC-002-Freigabe und Integrationstests. Keine Aktivierung aus dieser Tabelle ableiten.

### P0 State Harmony — executable compiled-profile boundary (23.12.2026)

Existing `InspectArchitecture` now validates the unchanged v1 JSON profile against a review-only contract. Source areas: ai, chain, citizen, creator, monetary, pyramid, subbatch, tokenfactory, validator (9). Regular compiled own modules: pyramid and chain; guarded native review adds inpinity_monetary. Candidate names and creator_fixture must remain outside both review profiles until explicit integration. The probe list is not an exhaustive store census. Duplicate configured module accounts, module/genesis/probe duplicates, absent critical core modules/genesis, core version/store drift, profile contamination and unexpected or missing mint/burn permissions are rejected. Monetary has a native review lifecycle but no complete module Genesis export/import contract; do not infer one from store recovery.

```mermaid
flowchart TD
  A[Ordinary compiled app] --> B[SDK Bank]
  A --> P[Pyramid and x/chain]
  A --> M[SDK mint]
  N[Guarded native review] --> B2[Scoped Bank ports]
  N --> K[Monetary keeper]
  N --> D[Legacy mint disabled]
  K --> B2
  B2 --> I[IBC voucher path]
  C[Creator fixture / Tokenfactory policy] -. separate candidates .-> P
```

| Authority | Ordinary profile | Native review profile |
|---|---|---|
| SDK mint account | minter | present, no mint/burn permission |
| inpinity_monetary | absent | minter/burner; sole intended native issuance path |
| transfer | minter/burner | minter/burner; scoped voucher port, not uinpi issuance |
| gov, bonded/not bonded pool, key rotation fee pool | burner | burner; scoped native burn DI |
| Creator, TokenFactory, AI, Citizen | no registered account in this contract | no registered account in this contract |

Source references: `app/native_release.go`, `app/native_candidate.go`, `app/ibc.go`, `x/monetary/keeper/mint_restriction.go`, `burn_di.go`, `x/creator/store/module.go`. Native mint restriction protects the app bank copy, not all prior DI copies; configured permissions do not prove runtime call coverage. Existing `cmd/supplypaths` remains the lexical inventory owner. Creator store has fixture Genesis/lifecycle; Tokenfactory policy has no native bank Msg. Future signed vertical slice must reuse Bank, preserve immutable Pyramid and settle in one cache with authoritative Creator state. DEC-002 remains open; no new state owner, migration or activation.


### Generational runtime and Contract Studio target (H9 / SC.1–SC.8; 24.12.2026)

Design only; current compiled profile and deny guards unchanged. Existing SDK x/upgrade and governed releases remain sole consensus upgrade owner. Runtime release/fork/schema/capability versions are pinned and deterministic; compiler/ABI artifacts are client metadata, never consensus fork selectors. EVM candidate uses native BankKeeper for INPI; no second native ledger. Historical execution and event decoding respect fork/code/ABI at the relevant height. Optional runtimes require separate review. Studio/AI services are outside consensus; wallets retain keys and sign every write. Generic contract deployment is distinct from Creator economic admission.

```mermaid
flowchart TD
  U[User wallet and explicit approval] --> S[Contract Studio]
  AI[AI code and test suggestions] -. reviewed diff .-> S
  S --> C[Pinned compiler and artifacts]
  S --> R[Version-aware JSON-RPC]
  C --> T[Disposable simulation]
  R --> E[EVM candidate]
  E --> B[Scoped native Bank and Keeper ports]
  G[Existing H9 governance and SDK upgrade] --> E
  G --> B
  E --> I[Derived event and ABI index]
  I --> S
```

H9 old/new binary tests must exercise deployed contracts and native invariants before activation; no auto-upgrades, arbitrary native mint, AI financial authority, or live migration implied. Detailed acceptance criteria in CRITICAL_PRODUCTION_MASTERPLAN_V1.md.


### Project compatibility and dependency impact candidate (H9 / SC.3–SC.5)

`chain/scripts/project_compatibility.py` compares pinned before/after project declarations with same origin/genesis and calculates reverse transitive impact across changed components and edges (cycles allowed). Component identity, artifact/interface digests and versions are declared observations, not verified deployed code. Report deliberately never certifies compatibility or authorizes upgrade. Future Contract Studio uses independently derived authoritative registry/artifact references; no new state owner. Native launch funding ID remains separate from generic contract dependencies. See masterplan K3.2B.3e.


### Multichain project compatibility V2 (H9 / SC.3–SC.7)

Single immutable native project origin, per-network capability declarations and per-network deployment/asset locators. Candidate Cosmos chain ID, EVM decimal chain ID and Solana full genesis reference plus canonical genesis digest, never infer network equivalence from label or address. V2 offline `project_multichain.py` reuses V1 dependency traversal. Local edges stay on one network; cross-network edges require explicitly pinned external observation or bridge route. Profiles/manifest pins are not proof, network capability detection, custody or authority. Future readers use network-specific receipts/instructions/finality and independently verified ownership/deployment associations; native bank and IBC backing remain authoritative. No external payment or contract launch enabled. See K3.2B.3f in masterplan.


### Multichain ownership and transaction evidence (SC.3–SC.7 / H9)

Native/Solana dual-signature challenge candidate in Creator store; external wallets never inherit native owner permissions. Actual wallet linking must atomically consume nonce, support revocation and preserve original origin. EVM wallet verification remains separate. Offline `transaction_evidence.py` normalizes native message/event, EVM receipt log, Solana outer/inner instruction and IBC source packet observations with versioned adapter allowlist; reuses network ID and EVM reader. Stable identity independent of adapter revision, observation/report pin includes runtime/context. No evidence format authorizes execution or financial settlement. Future adapter updates require historical compatibility tests and independently verified network capabilities/finality. Native funding identity is separate and unchanged. See masterplan K3.2B.3i.


### Multichain event routing and finality boundary (SC.5 / SC.7 / H9)

Offline `multichain_event_router.py` consumes pinned manifest, observations and declared trust profiles through existing adapters, preserving stable event IDs and all divergent variants. Graph edges remain declarations, not ownership or decoded execution evidence. Explicit CometBFT/Ethereum PoS/rollup/Solana trust models yield checkpoint consistency and missing-verifier requirements only. IBC adds packet/client evidence requirements. No finality or settlement from checkpoint equality, no second economic identity or persistent event store; actual network-specific proof integration and runtime adapters follow. See masterplan K3.2B.3j.


### Visual Contract Composer candidate (SC.3–SC.5 / H9)

Offline `contract_composer.py` compiles a bounded pinned DAG over existing multichain project components and exact interface references. Separate pinned fixture outcomes rehearse dependency failure propagation; cross-network edges always form non-atomic barriers. Event risk analysis reuses existing router and keeps all execution/finality/authority flags false. Graph read model is future UI input, not a visual editor or VM. Actual compiler/ABI/IDL, runtime sandbox, transaction preview and wallet consent remain required. See masterplan K3.2B.3k and explicit Python CI suite coverage.
