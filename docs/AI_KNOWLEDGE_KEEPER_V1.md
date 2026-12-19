# Knowledge receipt keeper V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

This internal x/ai transition is a draft for the first reviewed V3 receipt.
Only keeper package tests call it. No transaction, RPC, application wiring,
genesis migration or live registration is included.

## State and transition

Collections prefix 6 is reserved for knowledge receipts. The key is a
Uint64Key registry version. The sole admitted key is 1. Its BytesValue
contains an eight-byte big-endian nonnegative block height, one byte of
canonical address length, that many address bytes, and the complete receipt
including the final LF. The receipt is bounded to 1024 bytes and must equal
the reviewed V3 vector. Its digest covers only the receipt. Height and actor
are separate store metadata.

The claimed actor must decode to the configured authority. A future SDK
message must authenticate the signer before invoking this code. The only
valid expected prior version is zero. An occupied key always blocks a second
valid insertion, even when the value is damaged. A cached write remains
subject to rollback by the caller. The reader rechecks framing, address
encoding and the receipt against compiled constants. No future version is
implicitly trusted.

The offline Go tool verifies the bundle before checking the optional receipt.
The keeper validates the receipt alone. It performs no filesystem access,
training or semantic evaluation. A local Python registration never submits
a transaction. See [local registry](AI_KNOWLEDGE_REGISTRY_V1.md).

## Verification

Run from chain with the project Go toolchain.

```sh
GOMAXPROCS=2 go test -count=1 ./x/ai/... ./cmd/knowledgeverify
GOMAXPROCS=2 go vet ./x/ai/... ./cmd/knowledgeverify
```

Before activation, review the state layout, signer contract, upgrade path,
nonempty genesis export/import, query and transaction integration. Keep
model versions, dataset commitments and Pyramid genesis independent.
