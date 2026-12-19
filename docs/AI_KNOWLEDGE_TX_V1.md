# Knowledge receipt transaction candidate

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run `bash scripts/test_ai_knowledge_tx.sh` from the repository root.
It uses Go, Python 3, Buf v1.50.0 and the existing gogo template. Module
and Buf dependency downloads may be required. Generated code is staged
in a temporary directory. A Go overlay provides knowledge_tx.pb.go for
the tagged keeper tests. An existing differing file stops the run.
No generated files are installed. Ordinary go test omits the tagged code.

The separate inpinity.ai.v1.KnowledgeMsg service takes a canonical receipt,
an expected prior registry version and the authority address. The signer
annotation names authority. Only the reviewed version-1 receipt and prior
version zero can pass the current keeper. The service delegates authorization
and atomic storage to the existing keeper. It must run behind authenticated
SDK dispatch. Never expose a direct public gRPC write endpoint.

TestKnowledgeDirectSignature uses an ephemeral secp256k1 test key and
SIGN_MODE_DIRECT. It checks SDK signer extraction, a transaction encoding
round trip, the decoded public key address, sequence, signature and negative
controls for another chain ID, another key and modified receipt bytes.
A valid account signature cannot satisfy the separate governance authority
check. A test-only keeper accepts the ephemeral authority and rejects a
duplicate. TestKnowledgeMsgGuards covers malformed requests and version drift.

This is an isolated signing and handler test. The app ante handler, governance
proposal execution, fee checks, live account sequence and network broadcast
remain outside its scope. Before enabling the service, review generated
bindings and registration, genesis import/export, query and upgrade behavior.
No wallet, real chain ID, production key or node is needed.
