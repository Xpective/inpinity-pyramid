# INPINITY SLOT CLAIM SPECIFICATION

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

Version: 1.0.0-draft1
Status: **Draft — NOT FROZEN**
Origin branch: `work/testchain-bootstrap` (historical)
Current development branch: `main`
Date: 2026-12

> This document defines proposed claim eligibility and economic / creator rules. It is separate from the technical recovery protocol. No rule in this document is frozen for mainnet until reviewed, implemented and explicitly approved.

## 0. Meta and scope

### 0.1 Relationship to the recovery protocol

- Technical Genesis commitment, Merkle proofs, checkpoint verification, Guardian role boundaries and recovery are specified in `docs/RECOVERY_PROTOCOL.md`.
- This document covers citizen eligibility for claims, claim fees, creator rights, project limits, vesting and axis-slot auctions.
- A claim does not change the immutable Genesis slot digits or Genesis Merkle root.
- Genesis slot identity, a possible block reference, slot activation and a claim are separate concepts; a block reference does not create or consume a claim.
- Mutable claim/ownership state belongs in a separately specified domain module (target: x/creator), not in the immutable Genesis identity held by x/pyramid.
- A slot is not automatically a wallet asset, token, NFT or source of token issuance merely because it exists in Genesis.

### 0.2 v1.0 scope

The following are proposed v1.0 rules, subject to review:

- Citizen eligibility based on a continuous INPI lock.
- A claim fee and its proposed split.
- Slot claim records and non-transferability.
- Creator identity and one-active-project limit.
- Vesting and axis auction details, which remain OPEN.

Wallet migration is excluded. Quadratic citizen voting is excluded. No Guardian may act as a tokenfactory gatekeeper.

### 0.3 Normative language

MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are used in their RFC 2119 sense. Since this is a draft, normative wording describes the proposal and does not imply deployment.

---

## 1. Citizen status

### 1.1 Eligibility rule

An account is a Citizen at a given block height only if all of the following hold:

1. Its continuously locked balance is at least 1,000 INPI.
2. The continuous lock began at least 31,536,000 seconds before the current block time.
3. The qualifying lock has not been withdrawn or interrupted.

The time interval is exactly 31,536,000 seconds (365 × 24 × 60 × 60), not a calendar-month calculation.

### 1.2 Continuous lock tracking

The proposed state field is `continuous_lock_start_time`.

- Set it to the current block time when the qualifying locked balance first rises from below 1,000 INPI to at least 1,000 INPI.
- Keep it unchanged while the qualifying locked balance remains at or above 1,000 INPI.
- Reset it to null when the qualifying locked balance falls below 1,000 INPI or the qualifying lock is withdrawn / interrupted.
- A later top-up MUST NOT retroactively count toward the earlier period. If the account had 500 INPI locked and later increases to 1,000 INPI, the qualifying period starts at the time the threshold is first reached.

The exact lock module, denomination conversion, unbonding behavior and treatment of slashing / forced reductions MUST be specified against the implemented token and staking modules before this rule is implemented.

### 1.3 Non-transferability

Citizen status is account-bound and non-transferable. No wallet migration or claim transfer is supported in v1.0.

---

## 2. Claim fee

### 2.1 Proposed fee

The proposed claim fee is 1,000 INPI, paid atomically with a successful claim.

Proposed distribution:

- 500 INPI burned.
- 500 INPI transferred to the community pool.

The exact denomination, integer precision, burn mechanism, community-pool module address and failure atomicity MUST be specified before implementation.

### 2.2 OPEN items

- Confirm whether the fee is fixed or parameter-governed.
- Define behavior if the community pool transfer fails.
- Define whether a failed claim transaction incurs ordinary network gas only or any additional fee.

---

## 3. Slot claim

### 3.1 Eligibility

A claim transaction (proposed message name: `MsgClaimSlot`) must identify a Genesis slot by `(row, position)`.

A successful claim requires:

- The slot is within the committed Genesis set.
- The slot has not already been claimed or reserved.
- The claimant has Citizen status under §1.
- The claim fee under §2 is paid atomically.

No slot beyond row 1,000 can be claimed in v1.0.

**Axis-slot note:** Axis slots are identified geometrically by position == row. Their claim eligibility or any separate auction treatment is unresolved under DEC-013; this draft does not activate an auction or grant axis privileges.

### 3.2 Proposed claim record

Logical draft structure:

```text
claim_record {
    row:                 uint64
    position:            uint64
    claimer_address:     address
    claim_tx_hash:       bytes32
    claim_height:        uint64
    claim_tx_index:      uint64  // proposed deterministic ordering metadata
    claim_message_index: uint64  // proposed deterministic ordering metadata
    creator_pubkey:      bytes
    rarity_table_version: uint8
    flags_at_claim:      uint8
    score_at_claim:      uint8
    vesting_record:      optional
}
```

The final serialization, address format, public-key requirements, rarity table and score calculation are OPEN and must be specified separately. Rarity metadata MUST NOT alter the Genesis leaf or Genesis root.

### 3.3 Claim effects

A successful claim is proposed to:

1. Create a separate claim/ownership record in the future claim/creator state owner; do not mutate the Genesis slot record or Genesis root.
2. Bind the claim record to the claimant address.
3. Register the creator association for that slot.
4. Mint a non-transferable Proof-of-Origin NFT only if the final NFT semantics and module implementation are approved.

The Proof-of-Origin NFT is not assumed to be implemented by this draft.

### 3.4 Deterministic claim ordering — OPEN

If more than one claim is included in a committed block, ordering must derive from the committed transaction order and the message index within each transaction. Mempool order, CheckTx results and uncommitted proposals do not reserve slots. The exact Cosmos SDK execution and rollback semantics must be tested against the pinned SDK version. Failed claims must not leave partial claim state. The proposed claim_tx_index and claim_message_index fields above are design placeholders, not frozen serialization. Idea 388 records this requirement; no claim implementation is authorized by this draft.

---

## 4. Creator rights

A creator is an account associated with at least one valid claimed slot.

Proposed rights:

- Create a creator token through the chain's tokenfactory integration, subject to §5.
- Maintain a creator identity associated with the claimed slot.
- Receive a Proof-of-Origin credential only if §3.3 is approved and implemented.

A claimed slot and its creator association are permanently non-transferable in v1.0. There is no `MsgTransferClaim` and no wallet-migration procedure.

The creator module, not the Guardian layer, enforces creator permissions before invoking tokenfactory functionality.

---

## 5. Creator project limit

### 5.1 Proposed rule

A creator MAY hold multiple claimed slots, but may have at most one active token project at a time.

A project is considered active when a creator token denomination is registered as active against one of that creator's claimed slots.

Before a creator token is created, the creator module checks whether that creator already has an active project. If so, creation is rejected until the existing project is formally deprecated, burned or migrated under a separately defined rule.

### 5.2 OPEN implementation details

- Define the exact state relation between creator, slot and token denomination.
- Define who may deprecate a project and under what conditions.
- Define whether token migration counts as deprecation or continuation.
- Define how a project can be reactivated.
- Define whether a creator can transfer token administration independently of the non-transferable slot claim.

Guardians MUST NOT participate in this authorization path.

---

## 6. Vesting — OPEN

The earlier proposal mentioned 25% immediately and 75% linearly over 12 months, but the underlying amount and asset have not been approved.

The following decisions remain OPEN:

| Question | Option A | Option B | Option C |
|---|---|---|---|
| Vesting amount | 25% of claim fee returned | 25% of a defined creator reward allocation | Fixed bonus budget |
| Vesting asset | INPI | Creator token | Mixed assets |
| Vesting schedule | 25% immediate + 75% linear over 12 months | Different schedule | No vesting |

No vesting amount, asset, beneficiary rule or payout is active in this draft. The first-100-claims condition also requires a precise ordering rule (block height, transaction index and deterministic tie-breaking).

The recommendation to return 250 INPI immediately and vest 750 INPI over 12 months is NOT adopted unless explicitly confirmed by the chain owner.

---

## 7. Axis-slot auctions — OPEN

Axis slots are positions where `position == row`. Under accepted architecture principle 387, this is initially only a geometric property; it creates no automatic privilege or ownership rule. The auction below is an unapproved economic proposal under DEC-013, not an active v1.0 rule.

The following parameters remain OPEN:

| Parameter | Earlier proposal | Status |
|---|---|---|
| Eligibility | Citizen | Proposed |
| Auction type | English auction | Proposed |
| Duration | 24 hours | OPEN |
| Opening bid | 10,000 INPI | Proposed |
| Minimum increment | 5% over prior bid | Proposed |
| Anti-sniping | Extend by 10 minutes for a bid in the final 10 minutes | Proposed |
| Payment | Full payment in INPI | Proposed |
| Proceeds | 50% burn / 50% community pool | Proposed |
| Winner's right | Temporary use or permanent claim | OPEN |
| Term / renewal | 12 months then re-auction, or other term | OPEN |
| Proof-of-Origin NFT | Yes / no | OPEN |

No axis auction may be implemented from this draft until the term, rights, renewal, settlement, failed-payment handling, anti-Sybil rules and NFT treatment are explicitly approved.

The recommendation of a 12-month temporary usage right with no Proof-of-Origin NFT is NOT adopted unless explicitly confirmed by the chain owner.

---

## 8. Non-transferability

Claims, creator identity associated with a claim and any Proof-of-Origin credential are non-transferable in v1.0.

- No `MsgTransferClaim`.
- No wallet migration.
- No Guardian override.
- No governance exception that silently reassigns a claim.

A catastrophic chain replacement is a separate process and does not constitute a wallet migration within the original chain.

---

## 9. Open decisions for later drafts

Before this document can be frozen, the project MUST resolve:

1. Exact lock module and lock-accounting semantics.
2. Exact INPI denomination and fee atomicity.
3. Proof-of-Origin NFT implementation and transfer restrictions.
4. Rarity table versioning and deterministic score calculation.
5. Creator token lifecycle and deprecation semantics.
6. Vesting amount, asset, eligibility, timing and first-100 ordering.
7. Axis auction term, rights, settlement, renewal and NFT treatment.
8. Governance authority and upgrade path for future changes.

---

End of INPINITY SLOT CLAIM SPECIFICATION v1.0.0-draft1

## Nachtrag 20.12.2026 — Creator Lifecycle

Projektinhaber bestätigt die Claim-Richtung und ein Projekt pro Wallet,
wünscht einen Monat Wartefrist, ein Jahr Projekt-/LP-Lock-Audit und
optionalen frühen unabhängigen Audit. [Idee 401](CREATOR_ASSURANCE_V1.md)
konkretisiert die vorgeschlagene zusätzliche 30-Tage-Frist nach Claim
und Archivierung. Kein Ersatz der bisherigen Citizen-Lock-Frist,
keine Freigabe des konkreten DEC-002-Modells, Axis-/Vesting-/Fee- oder
SDK-Vertrags. Frühreview/Score umgehen keine Claim- oder Projektgrenze.

## Isolierte Prüfung der Ideen 209–211 und 388

Das Go-Paket [claim](../chain/x/creator/claim/replay.go) rekonstruiert
aus synthetischen Transaktionsergebnissen eine separate Zuordnung von
Slot-ID zu Konto und Ausführungsposition. Die Eingabe umfasst eine
statische Reservierungsliste und eine geordnete Historie ab leerem Bestand.

- [x] 209 Pro Slot ist nur ein Konto zulässig. Eine fremde Belegung
  ergibt ErrOwner, eine Reservierung ErrReserved.
- [x] 210 Die Geometrie prüft Reihe und Position. Die ID ist der
  nullbasierte GlobalIndex plus eins. Der Test durchläuft 1 bis 1.000.000
  und prüft ungültige Randwerte. Die Achse bleibt rein geometrisch.
- [x] 211 Eine erneute Belegung durch dasselbe Konto ergibt ErrRepeat,
  auch innerhalb einer Transaktion und an einer späteren Höhe.
- [x] 388 Im Testmodell steigen Höhe und Transaktionsindex lexikografisch.
  Innerhalb der Transaktion steigen die Nachrichtenindizes strikt. Lücken
  erlauben andere Nachrichten. Alle Transaktionen einer Höhe verwenden
  dieselbe Zeit. Fehlgeschlagene Transaktionen belegen keine Slots.
  Ein widersprüchlicher Erfolg verwirft die gesamte abgeleitete Ansicht.

Die Eingabe liefert pro Transaktion ein Konto mit synthetischer Lock-Historie.
Das Paket prüft diese Historie zur Blockzeit mit x/citizen/lock. Es setzt
die Richtigkeit der Eingaben voraus, einschließlich der Zuordnung des
Kontos, der Vorgeschichte und des gemeldeten Ausführungsergebnisses.
Die Ausgabe ist eine lokale Prüfansicht ohne persistente Schreibrechte.

- [ ] SDK-Integration mit authentifiziertem Absender, verbindlichem Lock-State,
  Gebühren, Ante-Fehlern, Gas, Rollback, Restart und autorisierter Aktivierung.
  Keine Aktivierung von MsgClaimSlot, NFTs, Auktionen oder Projektfreigaben.

Aus dem Verzeichnis chain ausführen

```bash
GOMAXPROCS=2 go test ./x/creator/claim -count=1 -v
```

### Betreiberlauf auf 0329b38 am 20.12.2026

Alle vier Go-Tests des Pakets claim bestanden auf dem Mac des Betreibers.
TestExclusiveOwnerAndReplay, TestGenesisBoundsAndLateFailure,
TestFailedTxAndStableOrder und TestCitizenBoundary prüfen das isolierte
Modell. Der Begleitlauf der Testchain bis Höhe 13.344 enthält keine
Claim-Transaktion als Nachweis.

### Isolierter Keeper für signierte Claims

Im Testpaket `chain/x/creator/store` nimmt Keeper.ClaimBlock pro Höhe
einen geordneten Stapel aus dem Testtreiber entgegen. Der SDK-Kontext
liefert Chain-ID, Höhe und Blockzeit. ClaimBytes kodiert mit Go json.Marshal
die Felder Domain, Network, Height und Slot in dieser Reihenfolge.
Die Domain lautet `inpinity.creator.fixture.v1`. Slot ist die geprüfte
einsbasierte ID. Das SDK prüft die secp256k1-Signatur über diese Bytes.
Die Adresse ergibt sich aus dem öffentlichen Schlüssel als 40 kleine
Hexzeichen. Der Antrag enthält kein frei wählbares Eigentümerfeld.

- [x] 209 und 211 im SDK-Test. Eine andere Chain, eine andere Höhe,
  ein veränderter Slot oder ein fremder Schlüssel machen die Freigabe
  ungültig. Auch eine neue gültige Signatur für einen belegten Slot
  scheitert an der Eigentumsprüfung.
- [x] 308 als Teilversuch. Maximal 16 Einträge im Stapel und einer pro
  Adresse. Die Grenze ist ein Testwert. Ein ungültiger Eintrag verwirft
  den gesamten Stapel. Der alte Export bleibt unverändert.
- [ ] Mehrere Schlüssel derselben Person, Gebühren, Mempool und die
  Behandlung voneinander unabhängiger SDK-Transaktionen bleiben offen.

Der Testtreiber muss alle Claims einer Höhe gemeinsam übergeben.
Die Speicherregel verlangt strikt steigende Unix-Sekunden zwischen
Claim-Stapeln. Auch zwei Höhen in derselben Sekunde wären damit blockiert.
Die Lock-Historie stammt aus Testdaten. Der Store archiviert abgeleitete
Claims ohne Signaturen. Ein Genesis-Import prüft die Historie, kann aber
die ursprünglichen Signaturen nicht erneut prüfen. Das Verfahren ist
kein öffentlicher Signierstandard und in chaind nicht registriert.

### Bankdeckung des Test-Claims

- [x] ClaimFundedBlock in `chain/x/creator/store/funded.go` liest für
  jede Adresse die [Citizen-Einzahlung](CITIZEN_VALIDATOR_STUDY_V1.md)
  aus dem getrennten SDK-Store und prüft das zugehörige Bankkonto.
  Ein Widerspruch zur gespeicherten Historie bricht den Stapel ab.
  Erst nach erfolgreicher Signatur- und Slot-Prüfung veröffentlicht der
  äußere Cache die Historie und den Claim gemeinsam.

### Signierte SDK-Nachrichten in der Test-App

- [x] Der Test in `chain/app/citizen_messages_test.go` registriert
  einen handgeschriebenen Protobuf-Deskriptor für den Dienst
  `inpinity.citizen.fixture.v1.Msg`. Beide Nachrichten markieren
  owner (Feld 1, Bech32-String) als SDK-Signer. MsgClaimSlot enthält
  auch row und position (Felder 2 und 3, uint64). MsgReleaseCitizen
  verwendet ausschließlich owner.
- [x] TestCitizenBankClaim sendet die kodierten Transaktionen durch
  die SDK-App. Er prüft Gas, Wiederholung, doppelte Belegung, Rückzahlung
  und erneute Bindung. Der Test setzt keine positive Mindestgebühr.
- [x] ClaimFromSDK prüft die Deckung und verlangt, dass die gespeicherte
  Historie ein unveränderter Anfang der neuen Historie ist.
- [ ] Generierte öffentliche Bindings, Gebührenpolitik, verbindliche
  Migration und Aktivierung in chaind bleiben offen.

### SDK-Reihenfolge und Eigentümerbelege · 21.12.2026

- [x] 388. ClaimFromSDK speichert Höhe, TxIndex und MsgIndex aus dem
  SDK-Kontext. Beide Indizes beginnen bei null. Die Test-App akzeptiert
  in Block 10 zwei getrennt signierte Claims verschiedener Konten.
  In Block 20 scheitert die zweite Claim-Nachricht desselben Kontos.
  Block 21 kombiniert Claim und Freigabe. Die Freigabe ist frühestens
  in einer späteren Unix-Sekunde zulässig, damit ein Replay der
  Lock-Ereignisse den früheren Anspruch weiterhin nachvollziehen kann.
  Beide fehlgeschlagenen Transaktionen lassen Slot 5 frei.
- [x] 308. Im Test sind höchstens 16 erfolgreiche Claims pro Höhe und
  einer je Konto und Höhe vorgesehen. TestClaimBlockCapacity prüft die
  Zählung einschließlich fehlgeschlagener Einträge und Höhenwechsel.
  Das ist kein Lasttest mit 16 Wallets. Schutz gegen mehrere Adressen
  desselben Betreibers bleibt offen.
- [x] 303. In Block 22 gewinnt der erste erfolgreiche Antrag auf Slot 5.
  Er steht nach einer Banknachricht an Position 22/0/1. Das andere Konto
  scheitert. Der Test liest den Beleg nach Commit, signiert ihn mit dem
  Eigentümerschlüssel und prüft ihn gegen die wiederhergestellte App.
  Der unveränderte Pyramid-Export wird mit den Git-Artefakten verglichen.

Der Beleg in `chain/x/creator/store/receipt.go` verwendet die JSON-Ausgabe
von Go json.Marshal in Deklarationsreihenfolge. Die Domäne lautet
`inpinity.claim.receipt.v1`. Signiert werden auch Chain-ID, Genesis-Root,
Eigentümer, Slot-ID, Reihe, Position, Höhe und beide Indizes. Der Aufrufer
muss den Root unabhängig validieren und ReceiptFor mit einem bestätigten
Zustand aufrufen. Verify erwartet einen separat rekonstruierten Beleg.
Die Signatur belegt die Erklärung des Eigentümers. Für die Blockaufnahme
braucht ein unabhängiger Client weiterhin einen vertrauenswürdigen
Zustand oder einen verifizierbaren Inklusionsnachweis. Das Testverfahren
liest die gesamte Historie und stellt keinen öffentlichen RPC bereit.

Aus dem Verzeichnis chain

```bash
go test ./x/creator/store -run 'TestReceiptBinding|TestClaimBlockCapacity' -count=1 -v
go test ./app -run '^TestCitizenBankClaim$' -count=1 -v
```

[CI auf 5a862ce](https://github.com/Xpective/inpinity-pyramid/actions/runs/50694192718/job/156428156867) mit Go-Gesamttests, Vet, Build und separater Node-Wiederherstellung bestanden.

## Rollendes Claim-Limit und Einsprüche (307–308)

- [x] Im isolierten Test zählen `ClaimBlock` und `ClaimFromSDK` die
  erfolgreichen Claims eines Kontos aus der gespeicherten Historie.
  Für Höhe H umfassen die zehn Höhen H−9 bis H einschließlich des
  Antrags höchstens drei Claims. Ein Claim je Konto und höchstens
  16 Claims insgesamt pro Block gelten weiterhin. Fehlgeschlagene
  Transaktionen verbrauchen keine Plätze.
- [x] `TestRollingClaimWindow` signiert Claims bei 10, 11 und 12,
  importiert die Genesis erneut und prüft die Ablehnung bei 19 mit
  unverändertem Export. Bei 20 fällt Höhe 10 aus dem Fenster.
- [x] [Einsprüche](CREATOR_REGISTRY_MODEL_V1.md) halten eine gesonderte
  Erklärung zum Ursprungsslot fest. Sie übertragen kein Eigentum.

Die Grenzen sind Versuchsparameter für die beiden Eingangswege.
Der synthetische Import und `Store.Apply` bleiben für historische
Testdaten verfügbar. Das Fenster erkennt keine gemeinsam kontrollierten
Konten. Die öffentliche Chain erhält keine neue Regel.

Aus `chain/` mit `go test ./x/creator/store -run 'TestRollingClaimWindow|TestClaimBlockCapacity' -count=1 -v` prüfen.

[CI auf f8fadbf](https://github.com/Xpective/inpinity-pyramid/actions/runs/50737254318/job/156564180838) hat Go-Tests, Vet, Build und die isolierte Wiederherstellung bestanden.

## Idee 387 · Gleichbehandlung der Achse

- [x] `TestAxisHasNoClaimPrivilege` vergleicht Mitte und beide Nachbarn in Reihe 2, 500 und 1.000. Die isolierte Claim-Wiederholung prüft Wartezeit, Reservierung, Besitzerkonflikt und erfolgreiche Zuordnung identisch.
- [ ] Keine Freigabe für eine Achsenauktion, wirtschaftliche Sonderrechte oder einen produktiven Claim-Pfad. ISBP-Positionen sind keine Slot-IDs.

## Nachtrag 026–033 — isoliertes Lifecycle-Modell (keine Freigabe)

Die separate Studie `chain/scripts/slot_lifecycle_study.py` modelliert
sparse Reservierungen und aktivierte/benutzte Records, geordnete
synthetische Transaktionen und atomare Overlays. Sie enthält weder
Citizen-Berechtigung noch Signer, Gebühren, Claim- oder NFT-State.
Monotone Zustände und keine Wiederverwendung sind Studienannahmen;
Freigabe/Expiry/Transfer/Ownership und produktiver State-Owner sind
weiter zu entscheiden. Der Audit-Hash ist keine Chain-Finalität.
