# Unique Prompt DNA and session gateway — V20 local candidate

The existing native Citizen eligibility authority remains unchanged: 1,000 INPI in custody and at least 365 days of uninterrupted maturity. The first public project remains accessible without Citizen. Refund/underfunding revokes new Unique access; relock restarts maturity. No extra deposit, token issuance, or reward authorization.

## Prompt DNA

The existing V19 authenticated encrypted envelope now optionally binds an explicit fork to the exact active source item/revision/envelope. Fork creation checks the parent inside the same local transaction and preserves the new owner's separate identity; subsequent revisions cannot change their fork. Older V19 envelopes remain readable. The gated DNA view validates up to 1,024 revisions, predecessor continuity, owner and fork reference. Withdrawn originals cannot be newly forked; independently published derivatives remain restricted and active until withdrawn separately. No historical plaintext is returned by DNA. No public hash of the plaintext is exposed.

## Session and proof boundary

A bounded local registry issues 60-second, random one-use challenges binding the compressed secp256k1 public key, native address derived as RIPEMD160(SHA256(pubkey)), chain, genesis, audience and expiration. Verify canonical low-S DER ECDSA over deterministic JSON; this is a custom test challenge, not ADR-036 or a Cosmos transaction. Sessions expire after 300 seconds and may be revoked. Host clock must be monotonic. Each access requires a trusted head no older than 60 seconds and a matching owner view; detect in-process head rollback/equivocation. The host still must independently verify consensus, app hash, custody and current eligibility. No RPC, light-client proof, external wallet connector, TLS service, durable monotonic anchor, rate limiting, or key rotation implementation. Session storage is process-local; restart invalidates sessions.

## Knowledge firewall

Public retrieval uses the existing public catalogue. Unique retrieval only supports Citizen editor and Citizen AI context, not public index, training, explorer, export or shared cache. Derived publication through this gateway is an explicitly restricted fork. These are service boundaries and flags; an untrusted client or model cannot be trusted to enforce them. Deployment must prevent direct DB/key access, use independent per-session context/cache isolation, disable public tool routes for restricted data, and ensure outputs inherit the restriction. This cannot prevent a person who has read plaintext from copying it, nor certify that a caller did not manually relabel copied text. No automatic publication or payment.

## Acceptance

Local tests use real secp256k1 signatures and synthetic trusted head/state callbacks. They test wrong key, audience binding, replay, expiry, revoked access, clock/head rollback, stale view, denied destinations, fork history and backward compatibility. Production wallet integration and native SDK proof verification remain open. No live migration or production gate closure.
