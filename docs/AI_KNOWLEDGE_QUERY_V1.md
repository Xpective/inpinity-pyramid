# Knowledge receipt query V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

The candidate gRPC method `/inpinity.ai.v1.KnowledgeQuery/Receipt` takes
one positive registry version. Registry version 1 records Genome schema 3.
Zero is invalid and never selects a default. Only the first version is
currently supported. Lookups use the caller's SDK context and a single
keeper key. No list scan, local files or external network access is needed.

The keeper validates the stored header, address and exact receipt before
the query returns a copy. The response includes registration height,
authority, canonical receipt bytes, receipt SHA-256, genome and bundle
commitments, Merkle root and leaf count. Only the receipt bytes are covered
by the receipt digest. The registration metadata belongs to the store.
The leaf count describes the committed tree. Querying does not recheck
inclusion proofs or establish blockchain inclusion for a remote client.

| Condition | gRPC code |
| --- | --- |
| Missing request or zero version | InvalidArgument |
| Absent or unknown version | NotFound |
| Invalid stored record | DataLoss |
| Other storage error | Internal |

Run `GOMAXPROCS=2 bash scripts/test_ai_knowledge_tx.sh` from the repository
root. The script stages both Protobuf bindings and runs the existing six
tests plus three query tests. They cover an in-memory SDK router round trip
from the message handler, error codes, response isolation and visibility
before and after a cache commit. The tests use artificial registration
height 10 and query height 42. The ordinary build excludes the candidate
services. No live endpoint, transaction or node configuration is added.
