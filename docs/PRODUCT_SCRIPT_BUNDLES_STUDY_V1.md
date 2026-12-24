# Product Studio – editable bundle SDK / signing preflight / fixture harness

2026-12-24, base `c12d9b79abf77f73ffd9d2aaad3b5b127f25ded1`.
User-approved directions: Universal Contract SDK with editable ready-made script
bundles, Transaction Signing Gateway, and Product Integration Testnet.
The candidate adds five editable manifest/profile examples, a Python CLI and
Node wrapper with TypeScript declarations; uses existing `project_multichain`,
`review_product`, Harmony, `rehearse_product`, and `review_manifest_upgrade`.
The actual baseline parser/dependencies were locally restored and verified
against their Git blob IDs. No additional product registry. All inputs are
unverified declarations, no transaction authority. Templates are EVM fixtures
with a native origin, not live adapters.

Signing preflight: exact normalized unsigned EIP-1559 envelope, raw uint256
calldata, method/fingerprint and trusted context pins, fee ceiling, no signing.
Restrict to chain reference 31337, no extra rollup fee model, no selector/code
verification. The unsigned envelope is not serialized transaction bytes.
Foundry fixture sources/test supplied, not compiled or executed here. No live
RPC, VM, ABI artifact binding, Event Reader integration, deployment or funds.
Next gate: compile real fixtures, execute local VM transactions and inspect raw
receipts, connect actual artifacts and event reader to one full product flow.
No live migration or permission expansion. All 94 production gates retained.
