# Pyramid Genesis Identity Fingerprint v1

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

**Status:** Implemented as an off-chain encoding; review required before production publication.  
**Consensus status:** Not consensus state. Does not alter Genesis, the Merkle root, or module storage.

## Purpose

Bind one deployment's Chain-ID to the already validated Pyramid Genesis identity. The fingerprint is a consistency identifier, not proof of authenticity. Auditors must compare it with an independently trusted publication or verify a trusted signature.

The Chain-ID is deployment metadata. It is not derived from the Merkle root. The manifest digest is SHA-256 over the exact raw bytes of the selected `manifest.json`, including whitespace and final newline.

## Canonical encoding

The fingerprint is SHA-256 over the following byte sequence, in exactly this order:

1. ASCII domain separator `INPFINITY-PYRAMID-IDENTITY\0`.
2. Identity encoding version: unsigned 32-bit big-endian integer; v1 is `1`.
3. Genesis schema version: unsigned 32-bit big-endian integer.
4. Chain-ID: unsigned 32-bit big-endian UTF-8 byte length, then UTF-8 bytes.
5. Merkle specification identifier: unsigned 32-bit big-endian UTF-8 byte length, then UTF-8 bytes.
6. Genesis slot root: exactly 32 raw bytes.
7. Complete rows: unsigned 64-bit big-endian integer.
8. Slot count: unsigned 64-bit big-endian integer.
9. Pi stored digit byte length: unsigned 64-bit big-endian integer.
10. Pi SHA-256: exactly 32 raw bytes.
11. Phi stored digit byte length: unsigned 64-bit big-endian integer.
12. Phi SHA-256: exactly 32 raw bytes.
13. Raw manifest.json SHA-256: exactly 32 raw bytes.

The fingerprint is not included in its own input. Hexadecimal digests in JSON or CLI interfaces use lowercase hex without a prefix. All lengths are byte lengths, not character counts.

## Genesis length semantics

For the current 1,000,000-slot Genesis, the keeper stores exactly 999,999 fractional digit bytes for Pi and Phi because the first slot contains the integer parts (Pi=3, Phi=1). The committed transport manifest can describe 1,000,000 source digits. These are different quantities and must not be conflated. The identity v1 record binds the exact stored keeper byte lengths and their hashes; it separately binds the raw manifest through its digest.

## Merkle specification metadata

The current Merkle encoding remains **DRAFT / NOT FROZEN**. The `merkle_spec_id` must identify that draft explicitly (for example, `draft-merkle-v1`) and must not imply a final protocol freeze. Do not change the existing leaf encoding, tree shape, padding, hash domains, coordinate mapping, or root to produce an identity fingerprint.

## Implementations and test vector

- Go: `chain/x/pyramid/types/identity.go`
- Python: `scripts/genesis_identity.py`

Both implementations independently encode the same byte sequence. The fixed vector in their tests must produce a 228-byte canonical payload and fingerprint:

```text
47f9eb74b7f882eaab401ab9a91e02f5f1316479768dab5e4afdadc3e3a43592
```

The test vector is synthetic and is not the production Genesis fingerprint. Production publication must use the actual Chain-ID, validated keeper values, raw manifest bytes, and an explicitly labelled Merkle draft identifier.

## Security and compatibility

- Changing any encoded field changes the fingerprint.
- The fingerprint alone does not establish who created the record or whether declared source data is truthful.
- A signature or trusted registry is a separate layer and must define its trust and key-rotation policy.
- Changes to this encoding require a new identity version and new cross-language test vectors.
- This format is an off-chain certificate format only; it adds no protobuf fields and no consensus state.
