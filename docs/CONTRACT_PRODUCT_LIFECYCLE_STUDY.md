# Product Studio lifecycle extensions — offline study

Base: `31315f334616f40fc3bf54a451196d414d818321`. Builds on the detached Studio candidate and existing multichain manifest. No live migration, native issuance, balance, permission or production gate change.

## Component Marketplace

Review a pinned, ordered catalog of immutable listing revisions. Require a stable declared publisher, sequential revisions and an exact predecessor fingerprint. Bind artifact and interface pins, license declaration and optional audit reference. The host must authenticate identity and the external catalog pin; neither a declared publisher, audit pin nor license text proves provenance, audit quality or license rights. No publication, payment, sales or entitlement logic.

## Digital Product Twin

Recompile a Studio template and bind fixture outcomes to the exact product report. Determine a stable execution order from typed links, reject cycles, and propagate errors to descendants. This is a declared dataflow rehearsal, not a VM, transaction rollback, fee simulation, economic conservation or state fork. A future real twin should reuse the existing Composer, an isolated VM/network fork and explicit state/bank assertions. DAO template is a useful candidate: test snapshots, vote weights, quorum, timelock and unauthorized execution in that future VM.

## Smart Dependency Upgrade Manager

Compare existing parsed manifest snapshots, pinned profiles, network versions and dependency edges. A change to an asset or NFT collection referenced by a port changes the dependent fingerprint; propagate re-review through the union of old and new dependency graphs. No approval or automatic replacement. The `review_manifest_upgrade` adapter uses the existing `_parse` entry point; standalone tests exercise the snapshot core, not the full repository parser. Require full integration tests before merge.

## Acceptance

Run `python -m unittest -v test_contract_product_lifecycle test_contract_product_studio test_contract_harmony test_event_finality_gateway` in chain/scripts. Current tests cover synthetic profiles, all five templates, stale product pins, dependency closure, changed network, changed collection, catalog history tampering. Real publisher attestations, actual artifact and ABI checks, persistent catalog/replay, executable VM, wallet approval, policy gates and full CI remain outstanding. Keep all existing F/H and 94 production gates.
