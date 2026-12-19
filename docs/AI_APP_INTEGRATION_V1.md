# Isolated Cosmos SDK AI application integration

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from the repository root with the same Go and Buf environment as the
keeper suite.

```sh
GOMAXPROCS=2 bash scripts/test_ai_knowledge_tx.sh --app
```

The existing command without the flag still runs only the tagged keeper
suite. The flag adds a temporary Go overlay for app/app_config.go. It
imports x/ai, supplies the Module configuration and puts AI before Pyramid
in the initialization order. The script requires unique insertion points
and aborts on unexpected configuration. Both build tags are required for
the application adapter. The ordinary node configuration stays unchanged.

The candidate provides an AI store and keeper through dependency injection.
An empty configured authority selects the governance module address.
Explicit overrides must be canonical account addresses. The SDK registers
the model messages, knowledge message and receipt query. The adapter exposes
consensus version 1 for the test application only. It delegates JSON state
transfer to the [genesis candidate](AI_KNOWLEDGE_GENESIS_V1.md). Basic
validation checks structure and authority without a target height. Import
enforces the actual SDK height. REST and model query endpoints remain open.

## Test coverage and boundaries

TestKnowledgeAppLifecycle builds the existing application with temporary
homes and in-memory databases. The default genesis helper allows the known
empty validator set condition. The test checks store and service registration,
authority rejection, registration and duplicate rejection through the SDK
message router. It reads through the application query router, exports AI
at height 10, restores just that module at height 11 in a fresh app, and
compares the receipt and exported JSON. The existing compatibility test also
runs with the overlay to check the chain and Pyramid modules.

Router calls bypass ante processing. The separate signature test does not
exercise a governance proposal or a live transaction. No production key,
node restart, testnet broadcast or state migration is involved. Before
activation, review governance dispatch, store upgrades, export height policy,
state growth limits and the transition from the old bootstrap format.
