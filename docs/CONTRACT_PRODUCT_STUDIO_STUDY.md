# INPINITY Contract Product Studio – offline candidate

Base: `31315f334616f40fc3bf54a451196d414d818321`. This patch adds the detached event gateway, Harmony and Studio code, not a second registry. Apply only after baseline CI and code review. No execution, funds, deployment or permissions are authorized.

## Flow

1. Existing project_multichain manifest supplies pinned components, networks and declared dependencies.
2. A host supplies independently pinned interface profiles. Profiles are declarations, not ABI/IDL parsing or bytecode verification.
3. `review_product` invokes the existing `_parse`, then suggests matching declared local ports or binds explicit template roles. No cross-network connection, auto-approval or automatic selection. Ambiguous choices are returned separately. All output links retain existing Harmony fingerprints and review format.
4. Review the connections and then hand them to a future Composer integration. Do not equate compatible ports with callable or safe contracts.

Adapter catalog covers ERC-20, ERC-721, ERC-1155, SPL token, native bank and module hints. It does not discover deployed standard support. ERC-1155 needs an explicit resource ID + collection + amount schema before actual resource transfer. NFT-ID ports now bind the collection and reject nonzero decimals or different collections. Token amounts in templates bind the selected asset and unsigned type. Same-network linkage is not atomic execution. Cross-network dependencies remain explicit barriers.

Five example templates: crafting, NFT marketplace, staking, DEX quote-request and DAO governance. Ports are named *declarations*, not inferred ABI methods. DEX minimum-out needs a separate slippage/quote policy; voting power needs an independently defined governance/snapshot policy; NFT transfer/ownership and ERC-1155 quantities need actual contract-specific adapter proofs. Templates never implement these economics or auto-sign transactions.

## Local verification and outstanding integration

The detached modules and tests can be run with `python -m unittest -v test_contract_product_studio test_contract_harmony test_event_finality_gateway` in `chain/scripts`. Tests use synthetic parsed component fixtures. The existing `_parse` integration entry point is not exercised by these standalone tests. Full repository integration requires actual manifest fixture, ABI/IDL and code verification, persistent replay, real VM simulation, capability/approval enforcement and complete CI. Existing K3, F/H and 94 production gates remain unchanged.
