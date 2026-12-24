# INPinity Pyramid Query API Contract

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain) — Der lokale Mac-Lauf prüfte über den Explorer GenesisInfo sowie Digits für pi und phi mit Start 0 und Länge 10. Die direkte gRPC-Abfrage am laufenden Prozess bleibt ein eigener Nachweis.

- **API package:** `inpinity.pyramid.v1`
- **Service:** `inpinity.pyramid.v1.Query`
- **Version:** v1
- **Status:** contract for the currently implemented read-only query surface.

## QueryGenesisInfo

- **gRPC:** `inpinity.pyramid.v1.Query.GenesisInfo`
- **REST:** `GET /inpinity/pyramid/v1/genesis_info`
- **Request:** `QueryGenesisInfoRequest` (currently has no fields).
- **State effect:** read-only; does not write or initialize state.

### Response fields

| Protobuf field | Wire type | Meaning | Stability |
|---|---|---|---|
| `complete_rows` | `uint64` | Number of complete rows in canonical Genesis geometry. | STABLE |
| `slot_count` | `uint64` | Total number of Genesis slots. | STABLE |
| `pi_digits_length` | `uint64` | Byte length of canonical stored fractional Pi digit sequence. | STABLE |
| `phi_digits_length` | `uint64` | Byte length of canonical stored fractional Phi digit sequence. | STABLE |
| `pi_digits_sha256` | `bytes` | SHA-256 of canonical uncompressed Pi digit bytes. | STABLE |
| `phi_digits_sha256` | `bytes` | SHA-256 of canonical uncompressed Phi digit bytes. | STABLE |
| `genesis_slot_root` | `bytes` | Stored Genesis Merkle root. | STABLE |

Digest/root fields are protobuf `bytes`, not protobuf strings. Standard gRPC-Gateway JSON encodes byte fields as Base64 strings. Clients wanting hexadecimal display must Base64-decode and then hex-encode; the JSON value is not already hex.

Lengths describe exact byte sequences stored by the keeper. Do not silently redefine them as the number of digits consumed by slot indexing; those are distinct concepts in the Genesis model.

### Error semantics

| gRPC status | Meaning |
|---|---|
| `FailedPrecondition` | Pyramid Genesis state has not been initialized. |
| `Internal` | Keeper state could not be inspected/read, or stored root has an invalid length. |

There is currently no `InvalidArgument` case because the request has no user-supplied fields. The implementation does not return `NotFound` for uninitialized state; it returns `FailedPrecondition`. Clients must follow actual service behavior.

### QueryDigits

- **gRPC:** `inpinity.pyramid.v1.Query.Digits`
- **REST:** `GET /inpinity/pyramid/v1/digits/{sequence}/{start_index}/{limit}`
- **Request:** `QueryDigitsRequest`
- **State effect:** read-only; reads canonical stored fractional-digit bytes and never initializes or mutates state.
- **Sequence:** exactly `pi` or `phi`.
- **start_index:** zero-based byte offset into the selected stored fractional-digit sequence.
- **limit:** integer from 1 through 1,024 inclusive.
- **Response:** echoes `sequence` and `start_index`; `digits` contains exactly the requested ASCII decimal digits.
- **Proof semantics:** this endpoint does not return or imply a Merkle proof.

### Error semantics

| gRPC status | Meaning |
|---|---|
| `InvalidArgument` | Missing request, unknown sequence, zero limit, or limit greater than 1,024. |
| `OutOfRange` | Start index is at/beyond the stored sequence length, or the requested range exceeds the remaining bytes. |
| `FailedPrecondition` | Pyramid Genesis state has not been initialized. |
| `Internal` | Keeper state could not be inspected/read or is incomplete/corrupt. |

Bounds validation is overflow-safe: the implementation first checks the start index against the stored length, then compares the requested limit against the remaining length. It does not calculate an unchecked `start_index + limit`.

## REST HTTP error mapping

The following gRPC-to-HTTP mappings are verified by REST gateway tests:

| Query | gRPC status | HTTP status | Verified case |
|---|---|---:|---|
| `GenesisInfo` | `FailedPrecondition` | `400 Bad Request` | Genesis state is uninitialized. |
| `Digits` | `InvalidArgument` | `400 Bad Request` | Unknown sequence or limit greater than 1,024. |
| `Digits` | `OutOfRange` | `400 Bad Request` | Start index is at the stored sequence length. |

These mappings describe the tested grpc-gateway behavior. Other status mappings, including `Internal`, must not be inferred from this table without dedicated tests.

## Compatibility rules

1. Existing protobuf field numbers, wire types, and meanings are stable and must not be reused or silently changed.
2. New response fields are additive and use new field numbers.
3. Changing the meaning/encoding of an existing field is breaking. Introduce a new API package/version or separately versioned method.
4. Error behavior is part of the public contract; intentional changes require compatibility review and tests.
5. REST JSON follows protobuf JSON mapping; bytes remain Base64 unless a separately versioned presentation layer documents otherwise.
6. Queries remain read-only and bounded. Range queries require explicit hard limits and overflow-safe validation; proof queries require a separately reviewed contract.
7. GenesisInfo is descriptive metadata, not proof that a remote RPC endpoint is honest. Independent verification requires checking hashes/root against trusted artifacts or a separately specified proof API.

## Required tests

- Initialized state returns every documented field with correct lengths and hashes.
- Uninitialized state returns `FailedPrecondition`.
- Keeper read failures and invalid stored root length return `Internal`.
- gRPC and REST-gateway responses preserve field semantics.
- Tests verify JSON Base64 representation of protobuf `bytes` fields.
- Future additive fields do not change existing field numbers or meanings.

## Contract event observation candidate (SC.5)

Offline CLI (from repo root):

```bash
python3 -B chain/scripts/contract_event_reader.py --receipt receipt.json --context expected.json --address 0x1111111111111111111111111111111111111111
python3 -B -m unittest discover -s chain/scripts -p test_contract_event_reader.py -v
```

Receipt input is the JSON-RPC **result object**, not the response envelope. Context must independently pin chain_id (positive hex quantity), genesis_hash, block_hash, tx_hash (32-byte lowercase 0x hex), block_number and transaction_index (canonical hex quantities). Optional address (20-byte lowercase 0x hex) and topic0 (32-byte lowercase 0x hex) filters; validate the full receipt first. Return stable receipt-local event_id and content_sha256 (SHA-256, not Ethereum log hash), raw topics/data, emitter address, block/tx identity and observed global index. No ABI decoding. No network request, actual deployment, chain authentication or finality. False proof and settlement flags are mandatory. Never use as bank or bridge authority. Conflicting block/content for same event_id requires quarantine, not overwrite. Bounds 4 MiB per JSON file, 4096 logs, 1 MiB aggregate decoded data; canonical lowercase inputs only. Synthetic tests only. See Critical Production Masterplan SC for real RPC, persisted event cursor, ABI/code-version binding and runtime acceptance.
