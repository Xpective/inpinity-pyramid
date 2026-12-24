# Product Studio V3 — security passport, logic and governance

Status: detached offline study; no new keeper, permission, deployment, fee or balance mutation. Build on existing project manifests, Harmony profiles and product dependency graph. Preserve the first-project Citizen rule, F/H controls and all production gates.

## Security passport
Bind component fingerprints to declared audit references, risks, roles and predecessor reference. Reject stale fingerprints and malformed declarations. Declared critical/high/unknown risks block the passport review. Even an empty risk list is REVIEW_REQUIRED, not certified. Independently validate audit scope, provenance, roles, chain bytecode, proxy implementation and predecessor history before production use.

## Visual logic
Use existing typed links and deterministic DAG ordering. Compare canonical integer base units or booleans from pinned fixture outputs against explicit conditions; propagate blocked parents. No conversion, dynamic evaluation, loop, signing or VM execution. Fixture outcomes are not predictions; mandatory input coverage and actual execution are future work.

## Product governance
Declared policy has action-specific threshold and positive delay; proposal pins bind product, policy, change, nonce and time window. Distinct member labels count once. Delay begins when the declared threshold is reached; expired proposals never pass. No authenticated signatures, clock, persistent replay prevention or execution. A declared threshold result is not authorization. Future adapter must bind authenticated actors, current policy/version, actual chain time, consumed nonce and exact execution effects in one atomic state transition. No native monetary permissions.

## Acceptance
Run detached Python tests, full existing repository CI after integration, then separate actual runtime/role/security review. Do not activate production or merge while current baseline CI remains unresolved.
