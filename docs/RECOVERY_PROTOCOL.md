# INPINITY RECOVERY PROTOCOL

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

Version: 1.0.0-draft3
Status: **Draft — NOT FROZEN**
Branch-Herkunft des ursprünglichen Entwurfs: `work/testchain-bootstrap` (historische Provenienz; aktuelle Pflege erfolgt auf `main`).
Date: 2026-12

> This document specifies the technical recovery and checkpoint layer only. It does not define economic claim rules. No production implementation or protocol freeze is implied by this draft.

## 0. Meta and scope

### 0.1 Normative language

The terms MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are used in their RFC 2119 sense.

### 0.2 Included in v1.0

- Commitment to exactly 1,000,000 Genesis slots.
- Canonical slot-leaf encoding and one canonical Merkle tree.
- Mathematical mirror relation; no second mirror tree.
- Checkpoint data and height H / H+1 semantics.
- CometBFT commit verification references.
- Independent, off-chain Guardian attestations.
- Bitcoin and Ethereum external witnesses.
- Voluntary archive and snapshot guidance.
- Recovery verification principles that do not authorize rewriting finalized history.

### 0.3 Explicitly excluded from v1.0

- On-demand activation of slots beyond row 1,000.
- Wallet migration or transfer of claims.
- Claim fees, citizen eligibility, creator rights, vesting and axis auctions.
- Quadratic citizen voting.
- On-chain archive slashing.
- Guardian-controlled halting, censorship, account freezing or state changes.
- Taproot-specific Bitcoin anchoring.
- Automatic replacement of the running chain after a catastrophic failure.

Economic and claim rules are specified separately in `docs/SLOT_CLAIM_SPEC.md`. The citizen-lock rule is a claim-eligibility rule and therefore belongs there, not in this technical recovery specification.

### 0.4 Protocol parameters

| Parameter | Draft value |
|---|---:|
| Chain ID | `inpinity-pyramid-1` |
| Hash function | SHA-256 |
| Integer byte order | Big-endian |
| Target block interval | 6 seconds (operational target, not a consensus guarantee) |
| Checkpoint interval | 1,000 blocks |
| Target blocks per 365-day year at 6 seconds | 5,256,000 |
| Target checkpoints per 365-day year | 5,256 |
| Regular Guardian rotation | 4 years; exact activation height must be fixed in genesis |
| Genesis slots | 1,000,000 |
| Genesis rows | 1 through 1,000 |

### 0.5 Freeze criteria

This document remains a draft until all of the following are complete:

1. Canonical byte encodings and tree construction rules are fully specified.
2. Published test vectors cover normal, boundary and invalid cases.
3. Independent Python and Go implementations produce identical results.
4. CometBFT commit verification is tested against real CometBFT data structures and fixtures.
5. The specification receives independent review.
6. The chain owner explicitly approves the freeze.

A Git tag `v1.0.0` MUST NOT be created before these conditions are met.

---

## 1. Genesis commitment

### 1.1 Slot definition and digit indexing

A slot is identified by `(row, position)`:

- `row` is a positive, 1-indexed integer.
- Row `n` contains `2n - 1` positions.
- `position` is in the inclusive range `[1, 2n - 1]`.
- Each digit is an integer from 0 through 9, encoded as one byte.

The first slot is the integer-part special case:

- `(row=1, position=1)`: Pi digit = 3; Phi digit = 1.

For every row `n >= 2`, the zero-based decimal digit index is:

```text
digit_index = (row - 1)^2 + position - 2
```

The index addresses the fractional decimal digits, with the first digit after the decimal point at index zero.

Required boundary example:

| Row | Position | Zero-based digit index | Pi | Phi |
|---:|---:|---:|---:|---:|
| 2 | 1 | 0 | 1 | 6 |
| 2 | 2 | 1 | 4 | 1 |
| 2 | 3 | 2 | 1 | 8 |

Thus row 2 is Pi `[1, 4, 1]` and Phi `[6, 1, 8]`.

The Genesis set contains exactly 1,000,000 slots. Since

[
sum_{n=1}^{1000}(2n-1)=1,000,000,
]

the committed set consists of rows 1 through 1,000, in row-major order. No slot beyond row 1,000 is part of the v1.0 Genesis commitment.

The zero-based global Merkle-leaf index for a valid slot is:

```text
leaf_index = (row - 1)^2 + (position - 1)
```

This is the slot's position in the complete row-major Genesis leaf array. It is distinct from the zero-based fractional digit index used for Pi / Phi in rows 2 and later.

### 1.2 Canonical leaf encoding

For a valid slot, the draft leaf preimage is:

```text
ASCII("inpinity.slot.v1")
|| uint64_be(row)
|| uint64_be(position)
|| byte(pi_digit)
|| byte(phi_digit)
```

The leaf hash is:

```text
LeafHash = SHA256(preimage)
```

Encoding requirements:

- The domain separator is exactly the 16 ASCII bytes shown; no NUL terminator is appended.
- `row` and `position` are unsigned 64-bit integers in big-endian order.
- Digits are single bytes with values 0x00 through 0x09, not ASCII characters `'0'` through `'9'`.
- Invalid coordinates, out-of-range digits, truncated inputs and non-canonical encodings MUST be rejected.
- Rarity flags, scores, claims, owners and other mutable metadata MUST NOT be included in the Genesis leaf.

This encoding is a draft until test vectors confirm every byte and resulting hash.

### 1.3 Canonical Genesis Merkle tree

The draft tree is a complete binary tree with (2^{20}=1,048,576) leaves:

- Leaves 0 through 999,999 are the real Genesis slots in row-major order.
- Leaves 1,000,000 through 1,048,575 are padding leaves.
- There are 48,576 padding leaves.
- The tree has 20 hashing levels above the leaves and one 32-byte root.

Padding leaf:

```text
PaddingHash = SHA256(ASCII("inpinity.padding.v1"))
```

All padding leaves use the same 32-byte padding hash. The exact ASCII domain is 19 bytes, without a NUL terminator.

Internal node:

```text
InternalHash = SHA256(
    ASCII("inpinity.internal.v1")
    || left_hash_32_bytes
    || right_hash_32_bytes
)
```

The internal-node domain is exactly 20 ASCII bytes. Left and right order is significant. The tree is built pairwise from the ordered leaf array until one root remains.

There is exactly one canonical `genesis_slot_root`. A different root represents a different Genesis commitment and MUST NOT be treated as an equivalent representation.

### 1.4 Mirror relation

The mirror relation is mathematical and does not create a second Merkle tree.

For row `n` and position `p`:

```text
mirror(n, p) = (n, 2*n - p)
```

The axis position `p=n` mirrors to itself.

To verify a mirror pair, a verifier obtains and validates two inclusion proofs against the same canonical Genesis root, then compares the relevant digit values:

- Equal Pi digits establish the Pi mirror property.
- Equal Phi digits establish the Phi mirror property.

A mirror relation is not independent storage and MUST NOT be described as a backup.

### 1.5 Physical replication

Availability requires independent physical copies, not a second deterministic tree.

The project SHOULD maintain at least two independent archive operators. Operators SHOULD use separate administrative control, storage providers and credentials. Archive requirements in v1.0 are voluntary and are not a consensus condition.

---

## 2. Genesis root binding

### 2.1 Genesis state

The Genesis document MUST contain the canonical root and the associated schema parameters in the Pyramid module's initial state. Draft shape:

```json
{
  "app_state": {
    "pyramid": {
      "params": {
        "genesis_slot_root": "<64 lowercase hex characters>",
        "genesis_rows": 1000,
        "genesis_slots": 1000000,
        "manifest_version": "1"
      }
    }
  }
}
```

The example is illustrative; the final JSON structure MUST match the actual Cosmos SDK module genesis schema.

### 2.2 InitChain and AppHash

The application initializes module state from the agreed Genesis document. The application hash is computed by the application / CometBFT integration according to the exact Cosmos SDK and CometBFT versions used by the chain.

The `genesis_slot_root` MUST be present in the initialized Pyramid state so that it is committed by the application's state commitment. The exact block-zero and first-header semantics MUST be verified against the pinned SDK / CometBFT versions before implementation.

Chain ID alone does not cryptographically commit to the Genesis root. Nodes MUST compare the configured Genesis commitment and the resulting application state commitment when joining the network.

---

## 3. Claims and non-transferability reference

Claims, citizen eligibility, creator rights, fees, vesting and axis auctions are outside this document and are specified in `docs/SLOT_CLAIM_SPEC.md`.

Claims are non-transferable in v1.0. Wallet migration is not supported in v1.0. No recovery procedure in this document can reassign a claim to another address.

---

## 4. Block events and checkpoints

### 4.1 Recovery anchor event

The application MAY emit a `recovery_anchor` event for indexing. The event MUST NOT claim to contain the final AppHash of the block currently executing.

Draft event attributes:

```text
event_type: recovery_anchor
attributes:
  genesis_slot_root: hex(32 bytes)
  block_height:      uint64
  block_time:        int64 Unix seconds
  chain_id:          string
  protocol_version:  string
```

There is no activated-slot root in v1.0 because on-demand activation is excluded. The block_height field identifies a committed chain height only; it does not imply a Pyramid slot reference, slot consumption, activation or claim. Those semantics remain separate under DEC-002 / ADR-0003. Events are indexing aids; they are not a substitute for block headers, commits or application-state verification.

### 4.2 Checkpoint height semantics

A checkpoint references a block at height `H`, where `H mod 1000 == 0`.

The checkpoint record is submitted / stored in block `H+1`. The AppHash after execution of block `H` is read from the CometBFT header at height `H+1` (`Header.AppHash` under the applicable CometBFT version). This value is named `app_hash_after_H`.

The checkpoint MUST NOT be written into block H as a state object that includes the final AppHash of H; doing so would create a circular commitment.

### 4.3 Draft checkpoint record

The following is a logical field inventory, not yet a frozen wire encoding:

```text
checkpoint {
    checkpoint_height:          uint64   // H
    stored_at_height:           uint64   // H+1
    block_time_H:                int64
    genesis_slot_root:           bytes32
    app_hash_after_H:            bytes32 // Header.AppHash at H+1
    commit_round_H:              int32
    commit_block_id_hash_H:      bytes32
    validator_set_hash_H:        bytes32
    commit_signatures_hash_H:    bytes32
    commit_voting_power_sum:     uint64
    commit_total_voting_power:   uint64
    checkpoint_hash:             bytes32
}
```

The checkpoint does NOT contain a Guardian URI, Guardian signatures or any Guardian-controlled state.

The final canonical serialization, integer widths, field ordering, optional-field rules and checkpoint hash preimage remain OPEN. They MUST be fixed before checkpoint test vectors are generated.

### 4.4 CometBFT commit verification

A verifier MUST validate the actual CometBFT commit for height H against the validator set applicable to that commit. It is not sufficient to trust a claimed voting-power sum or a block ID hash.

The verifier MUST:

1. Obtain the complete block, commit and relevant validator-set data from an archive or trusted CometBFT RPC / archive source.
2. Validate the commit signatures and block ID using the exact CometBFT verification rules for the pinned version.
3. Recompute the applicable validator-set hash using the canonical CometBFT representation.
4. Recompute the commit-signature commitment from the actual commit data.
5. Recompute signed voting power and total voting power from the verified validator set.
6. Confirm that the commit satisfies CometBFT's greater-than-two-thirds voting-power requirement.
7. Compare all recomputed values with the checkpoint fields.

The checkpoint MUST NOT invent a custom signature ordering that conflicts with CometBFT's canonical commit representation. The exact hash preimages for `validator_set_hash_H` and `commit_signatures_hash_H` are OPEN until tied to the pinned CometBFT types and verified fixtures.

A `commit_signatures_hash_H` is a compact commitment to retrieved commit data; it is not itself a substitute for the signatures or their cryptographic verification.

### 4.5 Checkpoint frequency

A checkpoint is targeted every 1,000 blocks. At a constant six-second block interval this corresponds to approximately 1 hour 40 minutes per checkpoint, 5,256 checkpoints per 365-day year, and 21,024 checkpoints per four years. Actual elapsed time depends on observed block production.

---

## 5. Guardian attestation — off-chain only

### 5.1 Guardian set and threshold

The proposed Guardian set consists of 12 members arranged as three groups of four:

- 3-of-4 signatures within each group.
- At least 2-of-3 groups for a valid group-level attestation.

The final key registration, key rotation, signature scheme, message encoding and revocation rules require separate security review and MUST be specified before the Guardian attestation format is frozen.

### 5.2 Exclusive role

Guardians provide an independent, optional attestation or warning about a checkpoint. Guardians:

- MUST NOT propose or vote on CometBFT blocks.
- MUST NOT halt or censor the chain.
- MUST NOT rewrite finalized history.
- MUST NOT freeze accounts or control token creation.
- MUST NOT alter application state.
- MUST NOT be required for block production, transaction inclusion or state transitions.

The chain MUST continue operating if all Guardians are offline indefinitely.

### 5.3 Off-chain publication

Guardian signatures are collected and published off-chain, for example through independently operated endpoints or content-addressed storage.

There is no `MsgGuardianAttestation` in v1.0. The chain does not validate Guardian signatures and does not store a Guardian URI or Guardian signature hash in consensus state.

An off-chain attestation SHOULD identify the chain ID, checkpoint height, checkpoint hash, Guardian group, signer key identifier and signature. The final signed-message encoding and key lifecycle remain OPEN pending a separate security review.

A Guardian attestation MUST NOT be presented as a substitute for the CometBFT commit. Absence of an attestation does not invalidate a checkpoint or affect chain liveness.

### 5.4 Rotation

The proposed regular rotation interval is four years. Exact activation heights, successor selection, key publication and emergency replacement rules are not frozen in this draft.

Any rotation mechanism MUST NOT grant Guardians authority over consensus or application state. Emergency Guardian statements are warnings / attestations only; they do not automatically start a replacement chain.

---

## 6. External witnesses

### 6.1 Bitcoin witness

The v1.0 proposal uses a Bitcoin transaction with an `OP_RETURN` output carrying the 32-byte checkpoint hash.

Draft script form:

```text
OP_RETURN
PUSHDATA(32)
<32-byte checkpoint_hash>
```

The exact transaction construction, fee policy, wallet custody, broadcaster responsibilities and maximum relay / standardness constraints MUST be specified before implementation. Taproot-specific anchoring is deferred beyond v1.0.

Six confirmations are an operational confidence threshold, not absolute finality. A Bitcoin reorganization remains possible.

### 6.2 Ethereum witness

The v1.0 proposal uses a transaction calling a designated witness contract that emits a checkpoint-hash event.

Ethereum finality MUST be checked through a Beacon Chain light-client verification path. A fixed number of execution-layer blocks, including a 32-block heuristic, MUST NOT be treated as proof of finality.

The contract address, chain ID, event ABI, light-client implementation, trust assumptions and update procedure are OPEN and require independent review.

### 6.3 Independent network status fields

Bitcoin and Ethereum status are tracked independently. They are not collapsed into a single mutable status field.

Draft values:

```text
bitcoin_status:
    pending | confirmed | delayed | failed

ethereum_status:
    pending | finalized | delayed | failed
```

Rules:

- Bitcoin becomes `confirmed` after the configured six-confirmation policy is met.
- Ethereum becomes `finalized` only after the Beacon light-client path verifies finality.
- Each network's `delayed` and `failed` thresholds are evaluated independently.
- A successful anchor on one network remains useful even if the other network is delayed or fails.
- Timeouts and anchor failures MUST NOT change chain history, cause a rollback or halt CometBFT.

Derived overall status (not consensus state):

| Bitcoin | Ethereum | Derived status |
|---|---|---|
| pending | pending | pending |
| confirmed | pending / delayed / failed | single-anchored-btc |
| pending / delayed / failed | finalized | single-anchored-eth |
| confirmed | finalized | double-anchored |
| failed | failed | failed |
| delayed | delayed | delayed |

If both networks are not successful but one has not yet reached a terminal status, the derived status MUST retain the pending / delayed / single-anchor distinction rather than prematurely report failure.

The precise timeout clock, retry schedule and transition precedence remain operational parameters to be fixed before production use.

### 6.4 Retry policy

External anchor submission SHOULD be retried by independent operators. Retries MUST be idempotent with respect to the checkpoint hash. Re-anchoring the same checkpoint hash in a new transaction does not create a new chain checkpoint.

---

## 7. Archives, snapshots and recovery

### 7.1 Voluntary archive policy

Archive operation is voluntary in v1.0 and is not a consensus requirement.

The project SHOULD seek at least two independent archive operators. Operators SHOULD maintain copies across multiple storage providers and SHOULD support independent verification and restore drills. IPFS content is not considered durable merely because a CID exists; independent pinning and retrieval checks are required.

There is no on-chain archive slashing in v1.0. Reputation and publicly verifiable restore-test results MAY be used. Any community bounty requires separate governance and treasury rules.

### 7.2 Snapshot policy

The operational proposal is:

- Full state snapshot every 10,000 blocks.
- Keep the latest 100 snapshots readily available.
- Preserve older snapshots in long-term archives where feasible.
- Use a `tar.gz` package containing a `manifest.json`.
- Record SHA-256 hashes for snapshot artifacts.
- Conduct periodic restore tests with independent operators.

A hash of a `tar.gz` file is sensitive to archive metadata, file ordering, timestamps and compression settings. Therefore, the archive format MUST be made reproducible or the manifest MUST define canonical per-file hashes and a canonical manifest hash before cross-operator hash comparison is relied upon.

Any on-chain snapshot-commit transaction is outside the minimum recovery consensus rules and requires a separately specified module and message. No such module is implied to exist by this document.

### 7.3 Recovery verification

To verify a candidate recovery height H:

1. Identify a checkpoint for a height C where `C <= H`.
2. Verify the checkpoint hash from its canonical bytes.
3. Verify the complete CometBFT commit for C and its validator-set context.
4. Verify `app_hash_after_C` against the CometBFT header at C+1 and the replayed application state at C.
5. Verify the checkpoint's Genesis root equals the independently recomputed root for the exact 1,000,000 Genesis slots.
6. Verify external Bitcoin / Ethereum anchors according to their respective independent status and evidence.
7. Obtain the complete block history required for replay from an archive.
8. Replay from a verified state / snapshot and compare the resulting AppHash at the target height with independently obtained CometBFT evidence.

A double-anchored checkpoint is useful evidence, but the highest external anchor is not automatically the highest valid chain state. Commit validity, validator-set context, AppHash and data availability MUST all be checked.

If blocks after the last verifiable checkpoint are unavailable, recovery can only be claimed up to that checkpoint. The missing later history MUST NOT be fabricated or silently rewritten.

### 7.4 Catastrophic chain replacement

A catastrophic replacement is not an ordinary recovery operation and is not automatic in v1.0.

If the community independently chooses to launch a replacement chain, it MUST use a new chain ID and publish a transparent migration / replay record. The original Genesis slot root remains a distinct immutable commitment. The recovered application-state hash is a separate value and MUST NOT replace the original Genesis slot root.

No Guardian threshold alone can authorize or execute a chain replacement.

---

## 8. Threat model and limitations

### 8.1 Security assumptions

- SHA-256 is collision-resistant for the intended use.
- CometBFT's BFT assumptions hold, including the greater-than-two-thirds voting-power requirement for a valid commit.
- External Bitcoin and Ethereum evidence is independently verified under each network's rules.
- Archive availability is an operational assumption, not a cryptographic guarantee.
- Guardian attestations are optional supplementary evidence, not consensus.

### 8.2 Threats and mitigations

| Threat | Mitigation / limitation |
|---|---|
| One archive operator is compromised | Compare independent copies and recompute hashes |
| Guardian keys are compromised | Attestations are advisory; they cannot control consensus or state |
| More than one-third / greater than two-thirds validator-power failure conditions | CometBFT's stated BFT assumptions; external witnesses do not repair invalid consensus |
| Bitcoin reorganization | Six confirmations are heuristic; retain transaction and header evidence |
| Ethereum finality failure | Light-client verification and independent Bitcoin witness |
| Snapshot tampering | Canonical manifest and file hashes; independent restore tests |
| Missing archive history | Recovery limited to the last fully verifiable available checkpoint |

### 8.3 Out of scope

- On-demand activation beyond the first million slots.
- Wallet migration.
- Quadratic citizen voting and Sybil-resistant identity.
- On-chain archive slashing.
- Guardian control over the running chain.
- Automatic chain replacement.
- Quantum-resistant migration.

---

## 9. Versioning and compatibility

- This document is `1.0.0-draft3` and is NOT FROZEN.
- Changes to leaf encoding, padding, internal-node encoding, tree ordering, Genesis root derivation or checkpoint canonical bytes require a versioned specification change.
- The Genesis slot root is immutable for this chain.
- A later protocol version may add functionality, but it MUST NOT silently reinterpret the v1.0 Genesis commitment.
- A chain upgrade and a replacement chain are distinct operations and MUST be documented separately.

---

## 10. Test vectors and cross-verification

Planned vector directory:

```text
tests/vectors/
├── genesis_leaves.json
├── genesis_root.json
├── boundary_cases.json
├── mirror_pairs.json
├── invalid_cases.json
├── checkpoint.json
├── checkpoint_guardian.json
└── README.md
```

The Guardian vector is an off-chain signature fixture over a checkpoint hash; it MUST NOT imply an on-chain Guardian message or state transition.

Python and Go implementations MUST produce identical results for every frozen vector. Checkpoint vectors MUST wait until checkpoint serialization and CometBFT commit hashing are fully specified. No expected hash may be invented or copied from an unverified implementation.

---

## Appendix A. Draft domain-separation strings

| Purpose | ASCII string | Byte length |
|---|---|---:|
| Slot leaf | `inpinity.slot.v1` | 16 |
| Padding leaf | `inpinity.padding.v1` | 19 |
| Internal node | `inpinity.internal.v1` | 20 |
| Checkpoint | `inpinity.checkpoint.v1` | 22 |
| Witness | `inpinity.witness.v1` | 19 |

Checkpoint and witness domains are reserved names in this draft. Their exact preimages and use are not frozen until their encodings are specified.

## Appendix B. Slot encoding example

For `row=2, position=2`, the row-2 table gives Pi digit 4 and Phi digit 1:

```text
domain  = 69 6e 70 69 6e 69 74 79 2e 73 6c 6f 74 2e 76 31
row     = 00 00 00 00 00 00 00 02
position= 00 00 00 00 00 00 00 02
pi      = 04
phi     = 01

leaf = SHA256(domain || row || position || pi || phi)
```

For `row=1, position=1`, the digits are Pi 3 and Phi 1, with both coordinates encoded as unsigned 64-bit big-endian value 1.

---

End of INPINITY RECOVERY PROTOCOL v1.0.0-draft3

## Entwicklungsnachtrag 085–099 (21.12.2026)

`chain/cmd/checkpointverify` verwendet die gepinnten CometBFT-Typen
Header.Hash, SignedHeader.ValidateBasic, ValidatorSet.Hash, VerifyCommit
und Commit.Hash für H und H+1. Prüft echte Signaturen relativ zu den
mitgelieferten Validator-Sets, >2/3 Power, LastBlockID, LastCommitHash,
NextValidatorsHash und die Hash-Kette der historischen Header. Kein
Light Client oder unabhängig verankertes Validator-Set; die Genesis-
Root ist eine separat geprüfte Profilidentität, kein State-Proof.
`chain/scripts/recovery_checkpoint.py` verwendet bestehende Witness-
Checkpoint- und ISBP-Rebuild-Funktionen. Bindet geordnete Tx-Bytes an
DataHash der Header, den SQLite-Index, Roots und Archiv-SHA256. Result-
Codes bleiben archivierte RPC-Beobachtungen, nicht gegen LastResultsHash
verifiziert; kein AppState-Replay durch den Checkpoint selbst.
Hash-Kandidat: SHA256(ASCII(inpinity.recovery-checkpoint.study.v1) ||
0x00 || sortiertes kompaktes ASCII-JSON des body). Externer Pin nötig;
kein eingefrorenes Wire-Format, keine selbstbeglaubigte Finalität.
Live-Capture nur historische 1000er-Grenzen, maximal 1000 Header,
H+1 muss historisch sein. Disposable Drill H=101 ausdrücklich keine
reguläre Grenze. Header H+1 beobachtet, NICHT stored_at_height behauptet.
On-chain Anchor-Event und State-Checkpoint bleiben nicht aktiviert.
CLI schreibt nur neue Evidenzdateien; kein Reset/Export/Keyzugriff.

### Ergänzung: deterministische Ausführungsergebnisse

Der Kandidat wird vor erster Abnahme um CometBFT types.NewResults(...).Hash
für jeden Block des Archivfensters erweitert. Der Hash muss dem
LastResultsHash im jeweiligen Folgeheader entsprechen, nicht nur H+1.
RPC-Result-Codes werden exakt mit den ISBP-Archiveinträgen verglichen;
leere Blöcke benötigen einen passenden leeren Result-Commitment.
Dies ersetzt die oben genannte offene Result-Code-Authentifizierung
für den Kandidaten relativ zur geprüften Header-Kette. Nichtdeterministische
Events, Logtexte und andere vom CometBFT-Hash ausgeschlossene Felder
werden dadurch nicht authentifiziert. Kein eigener State-Replay, keine
Light-Client-Vertrauensverankerung. Der Restore-Drill prüft veränderte
Signatur- und Ergebnisbytes und verifiziert den gleichen Checkpoint
nach Cold Restore erneut. Neue CI offen.

## Entwicklungsnachtrag 100–108 — Guardian-Studie

Standalone `chain/offchain/guardian` und `cmd/guardianverify`: 12 eindeutige
Identitäten und Ed25519-Schlüssel, genau vier pro Gruppe, mindestens drei
Signaturen in mindestens zwei Gruppen. Alle 4096 Signermengen werden
getestet. Null Stimmen ergeben NO_QUORUM, keinen Konsensfehler. Keine
SDK-Abhängigkeit, kein Msg, kein Keeper, kein Reward, kein Chain-State.
Versionierte Registry-Historie mit extern gepinntem Head, aufsteigenden
Epochs und Hash-Verkettung. Studienzeit: 365-Tage-Jahre, vier Jahre pro
Epoch, fünf Jahre Bürgerstatus und No-Slashing als **nicht authentifizierte**
Qualifikationsassertionen. Historische Registry nach Blockzeit, exklusive
Obergrenze; keine Aussage zum tatsächlichen Signaturzeitpunkt. Rotation
und alte Schlüssel im Replay geprüft. Emergency-Replacement und Widerruf
bleiben offene Governance-/Trust-Regeln; keine automatische Sanktion.
Signatur-Domain bindet Registry-Hash, Netzwerk, Genesis-Root, Fingerprint,
Höhe, Blockzeit (Unix-Sekunden) und vollständigen Checkpoint-Pin sowie ID.
Der Python-Adapter re-verifiziert das vorhandene Archiv und vergleicht
alle Target-Felder. Go verwendet feste Struct-JSON-Reihenfolge plus
Domain/NUL, noch kein gefrorenes Wire-Format. Doppelte Schlüssel, Stimmen,
falscher Pin, Cross-Checkpoint- und Epoch-Replay werden abgelehnt.
Konfliktfunktion liefert überlappende Signer bei abweichenden Pins am
selben Ziel, nur Review-Signal (auch unterschiedliche Archivfenster
können Pins ändern). Schlüssel-Enrollment, echte Bürger-/Slashing-Proofs,
Trust-Anker, Kompromittierungszeitpunkt und Widerruf bleiben offen.
Demo erzeugt ausschließlich flüchtige Testschlüssel, kein privater
Schlüssel wird ausgegeben. Kein Guardian ist Voraussetzung für Recovery,
Blockproduktion oder Finalität. CI und Betreiberabnahme noch offen.

Ergänzung: Demo-Registry-Pin wird direkt vom Go-Encoder geliefert,
nicht durch unabhängige JSON-Rekonstruktion im Python-Adapter. Der
Adapter testet exakten Target-Abgleich und Pin-Pflicht. Cross-Context-
Replay, historische Schlüssel-Neuzuordnung und eine kompromittierte
Einzelgruppe werden separat geprüft. Konfliktvergleich akzeptiert
verschiedene Blockzeiten innerhalb derselben Registry-Epoche am selben
Height als Prüfhinweis; keine automatische Revocation oder Chain-Folge.

## Entwicklungsnachtrag 109–116 — Cross-chain Witness Study

`chain/scripts/witness_external.py prepare` re-verifiziert das vorhandene
Recovery-Archiv gegen externen Pin; OP_RETURN ist exakt 6a20 || 32 Byte
Checkpoint-Hash. Kein Wallet, keine Zahlung, kein Broadcast. Bitcoin-
Verifier `witness_bitcoin.py` parst stripped Tx-Serialisierung, verlangt
exakt einen Nullwert-Anchor-Output, prüft TXID, Merkle-Pfad inkl.
Odd-Padding, Header-Ancestry und PoW gegen nBits/Netzwerk-Limit.
Bestätigungen nur relativ zu einem separat vertrauenswürdig gepinnten
Tip. Keine vollständige Difficulty-/Retarget-/UTXO-/Fork-Choice-Prüfung,
keine Aussage über aktuell kanonische Chain oder absolute Finalität.
Regtest-Fixtures sind keine Mainnet-Belege. Bitcoin-Referenz:
https://developer.bitcoin.org/reference/block_chain.html und
https://developer.bitcoin.org/reference/transactions.html.
Ethereum-Adapter `witness_ethereum.py`: vorgeschlagene ABI anchor(bytes32)
und CheckpointAnchored(bytes32), Chain-ID/Contract/Trust-Root als explizite
Eingabe. Fordert Proof-Komponenten an, verweigert finalized stets bis
fork-aware Beacon-BLS-/SSZ-/Execution-Ancestry-/Receipt-MPT-Verifikation
implementiert und geprüft ist. Keine Boolean-/32-Block-Heuristik.
Referenz: https://github.com/ethereum/consensus-specs/tree/master/specs/altair/light-client
und fork-spezifische Nachfolger. Kein Contract deployt.
Retry-Studie: pro Netzwerk getrennte Zustände, fünf Versuche insgesamt
inklusive initialer Einreichung, Mindestabstand 21600 Sekunden, failed
nach letzter Frist. Geordneter Hash-Journal-Replay und idempotente
Event-IDs, Konflikt bei gleicher ID mit verändertem Inhalt. Success und
Reorg ausdrücklich synthetische Fixtures, nicht an echten Proof gekoppelt.
Kein aktiver Scheduler, keine automatisch gesendeten Transaktionen.
Simulator 4/20/250/1000 Jahre, 365 Tage, fixe Gebühr-Annahmen in Sats/Wei,
Vergleich direkter Anchor mit 144 Checkpoints je hypothetischer Gruppe;
Rest nicht verankert. Gruppierung keine aktive Policy, Merkle-Batch-
Format separat zu entscheiden. Keine Änderungen an Chain-Historie.

Zusatz 109–116: `witness_batch.py` implementiert einen separat
versionierten, hypothetischen Merkle-Batch-Kandidaten für fortlaufende
1000er-Höhen. Domain-getrennte SHA256-Leaf/Node/Root, Profil und Fenster
im Root gebunden, Mitgliedschaftsprüfung, Padding und Manipulationstests.
Keine veröffentlichte Batch-Root; keine Änderung des direkten
OP_RETURN-Formats. Demo liefert synthetisches Journal samt Head und
Batch-Proof. `journal-verify` erlaubt extern gepinnten Replay aus Datei;
kein persistenter Transaktionssender, keine echten Netzwerkbeobachtungen.

## Entwicklungsnachtrag 117–120 — persistenter Event-Index

`chain/scripts/event_index.py` verwendet vorhandene Block-Evidence und
ISBP-Transaktionshashes. Geordnete lokale RPC-Erfassung in Fenstern von
100–1000 historischen Blöcken, atomare SQLite-Append-Transaktion,
block-/AppHash-Verkettung, Tx-ID/Code/Position und geordnete Eventtypen
mit Hash der Attribute (keine Attributwerte gespeichert). Fehlende
Checkpoint-Eventdaten bleiben null. RPC-Beobachtung ist nicht unabhängig
authentifiziert, Events sind nicht Teil des deterministischen Result-Hashes.
Separater Checkpoint-Import re-verifiziert das vollständige Archiv und
externen Pin; keine Mischung beider Quellen in einer Datenbank. Keine
automatische Lückenüberbrückung. Wiederholung identischer Zeilen ist
idempotent, abweichende Wiederholung und Lücken werden abgelehnt.
Vollständiger Journal-Hash-Audit mit optional externem Head; API prüft
nur die letzten 20 Zeilen, kein unabhängiger Trust-/Finalitätsbeweis.
SQLite-Datei außerhalb des Repos, CLI explizit, kein Hintergrunddienst.
Portable logische SQL-Tabellen als PostgreSQL-Vorbereitung; kein
PostgreSQL-Treiber oder produktiver Backend-Wechsel implementiert.
GET /api/v1/events und Explorer events.html sind lesend; bestehende
Rarity/Creator/Subbatch-API bleibt erhalten und wird verlinkt, keine
künstliche Slot-Zuweisung. Guardian/Witness/Checkpoint-Evidenz bleibt
separate CLI-Prüfung; keine vereinheitlichte echte Attestierungs-Datenbank.
AI `ai_core.py chain-events` liest begrenzten Bericht vom lokalen
Explorer und liefert Beobachtungen, keine Lernmutation oder Rewards.
Neue Tests/Browserabnahme offen. Keine Genesis-/Konsensänderung.

Zusatz 117–120: neue SQLite-Datei wird vollständig in temporärem
Verzeichnis gebaut und exklusiv veröffentlicht; fehlgeschlagene
Erstaufnahme hinterlässt keine leere Datenbank. Fenster-Reihenfolge
wird auch beim Replay geprüft. Der vorhandene signed-TX-Restore-Drill
importiert das kryptografisch nachgeprüfte Archiv, erwartet exakt
20 Transaktionen (10 Erfolg/10 Code 5), vergleicht fortgesetzten Index
mit unabhängigem Neuaufbau und prüft idempotente Wiederholung.
Append führt derzeit einen vollständigen Audit durch; Skalierung auf
langjährige Archive benötigt segmentierte Journals/Checkpoints und
ist nicht nachgewiesen. Keine PostgreSQL-Ausführung behauptet.

136–143: optionale Guardian-Qualifikationsstudie verbindet bestehendes
Citizen-Replay und optional Creator-Passport mit Registry-Member-Digest.
Slash-Abdeckung explizit, historische Wahrheit nicht authentifiziert.
Keine Änderung an 3/4, 2/3, Rotation, Attestierung oder Konsens.

144–156: `multichain_witness.py checkpoint` verifiziert das bestehende
Checkpoint-Archiv und bereitet vier getrennte Kandidatenprofile vor:
Bitcoin, Ethereum, Osmosis, Injective. Externe IDs zunächst unkonfiguriert;
angegebene Receipt-Referenzen bleiben Behauptungen, auch bei Übereinstimmung.
Divergenzvergleich, keine Light-Client-/ICS23-/Beacon-Authentifizierung,
kein Broadcast. `exports` verwendet vorhandene Fragment-Recovery und
externen Manifest-Pin für mehrere Kopien; rekonstruiert Exportbytes,
kein Nachweis eines wiederhergestellten AppHash und keine Chain-Mutation.
Ein Hash allein enthält keine Zustandsdaten.

Export-Recovery-Adapter-Test verwendet zwei getrennte lokale
Fixture-Archive: bei einer beschädigten Kopie rekonstruierbar, bei
beiden beschädigten Kopien Fehler. Keine unabhängige externe
Verankerung oder wiederhergestellte Chain behauptet.

## Update 249–265: deployment and portable recovery

Event portable v1 reads a single SQLite snapshot against an external head,
checks every row and link, and imports into a new PostgreSQL schema in a
single transaction; re-import into an existing schema is rejected. CI
adds a disposable PostgreSQL 16 service and synthetic event roundtrip.
No automatic backend switch, production connection or database deletion.
Window bounded to 10000 rows/64 MiB of canonical row bodies. State sync
remains distinct from exported state and cold restore. Archive network
reconstructs pinned fragment bytes from several local copies, verifies
full export with existing recovery_witness, and tests missing fragments.
Actual disposable SDK export drill also uses this adapter. No independent
providers, remote storage proof, IPFS pin or original AppHash restore
claimed. Bounty allocation is synthetic, capped, not payment.
Read-only scheduler reports missing 1000/10000 boundaries as ranges,
requires historical successor, accepts supplied heights only, no deletion
or autonomous execution. Docker candidate requires explicit base images;
no image build, state-sync network or deployment yet demonstrated.

Follow-up 249–265: actual signed-TX event journal drill now compares
portable bytes/digest from continued and rebuilt SQLite instances.
PostgreSQL fixture injects readback failure after inserts to verify atomic
schema rollback; live PostgreSQL operation remains disabled. Archive
fragments and manifest expose CIDv1 raw/sha2-256 candidates (not UnixFS or
published IPFS pins). Bounty candidate requires an external report pin
and bounded fragment accounting. Scheduler can fully reverify supplied
checkpoint directories against expected network/fingerprint; the missing
ranges mean missing from supplied inventory only, not global absence.

P0 trust candidate: genesis_trust.py combines reverified H/H+1 checkpoint
and archive with a pinned master and compiled profile. Optional explicit
validator hash pin, no inferred trusted source. The build describes the
reviewed binary, not a historically authenticated block executable. No
state sync or release is authorized. Persistent range registry SQLite is
separate from existing event journals and node homes.

Adjacent verifier follows a caller-retained trusted header hash through
signed consecutive headers, validates next validator-set commitment and
strict time/height links. Explicit time and bounded candidate trust period.
No automatic trust bootstrap, bisection, network state-sync or release.

Separate state_sync_drill.py builds a disposable binary, creates three
fresh homes and uses actual Comet/SDK snapshot synchronization, not JSON
export/import. Requires restored snapshot marker, truncated history and
AppHash equality from both source RPCs plus restored Pyramid API checks.
CI execution pending; no state sync claim for existing live chain.

CI 50990715336: first real snapshot follower timed out; config unit test,
Go/Vet/Build, native wide and four-validator tests succeeded. Exact root
cause unknown. Retry explicitly sets SDK snapshot flags on disposable
providers, checks nonempty snapshot chunk presence, connects both peers,
and adds bounded sanitized diagnostic markers. No success threshold
relaxed; actual snapshot/short-history/AppHash proof remains required.

3c93fae snapshot discovery failure confirmed after both providers created
chunks. Enable duplicate loopback IP peers only in three disposable homes
(CometBFT default false); retain actual restore marker, truncated history,
AppHash equality and check provider peer identity. Fix not yet verified.

New authentic block receipt report re-verifies entire pinned checkpoint
and archive and binds exact block/tx index/hash and execution code; paid
fees and signer authority are NOT inferred from unauthenticated events.

Range state-proof candidate binds both row-index and segment KV membership
through IAVL/multistore proof to signed successor AppHash. Exact stored
range bytes and V1 score rederived. Explicit trusted successor hash required;
not an independently authenticated light-client root.

Paid-bank proof candidate adds four actual bank memberships (both owners
before/after sole successful native MsgSend) against linked signed header
AppHashes. Exact SDK key and balance codec, restricted signer/fee shape,
exact delta checks; trusted successor hash required. Does not confer
Rarity payout authority or independent chain trust.

Disposable state-sync regression now retains all snapshots during its
bounded test and requires a common available snapshot above/equal trust
anchor before launching follower. Filesystem readiness is not proof;
real snapshot restore and two-RPC AppHash reconciliation remain mandatory.
Targeted mitigation for failed chunk fetch, root cause not confirmed.

Cold restore's 20 signed-transfer fixture now waits for a committed
successor (ABCI Info and Comet status) and verifies actual execution code
before signing the next transfer. First 100-block archive unchanged.
Only disposable release-check interval changed to 400ms. Targeted stale
sequence mitigation after CheckTx rejection; root cause unconfirmed.
