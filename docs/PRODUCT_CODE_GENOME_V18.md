# Product Studio V18 — code fragments, private vault, function genome

Status: isolated study candidate on the V17 repository baseline. All modules
use the existing public catalogue and archive object format. There is no
new registry, consensus state, economic authority, reward or activation.

## Fragment storage

Chunk exact UTF-8 bytes at fixed 4096-byte boundaries. Reuse SHA-256 object
keys and atomic local replica writes from the V15 archive. Each file retains
its V17 full-byte digest; ordered chunk descriptors bind index, length and
hash to an ordered Merkle root. The fragment manifest binds the publication
and original V17 source-manifest pin. Proofs require an independently pinned
manifest; they do not prove consensus or long-term availability. Recovery
reconstructs bytes in order, validates against the active catalogue and can
read individual intact chunks from different trusted replica directories.

The fixed-size scheme deduplicates aligned identical chunks, not arbitrary
shifted content. It does not update only affected Merkle paths in persistent
storage: it rebuilds a bounded manifest and reuses existing object files.
No content-defined chunking, object GC, data deletion, remote storage or
catalogue plaintext migration. The existing public database is untouched.

## Private vault

AES-256-GCM with a fresh random 96-bit nonce per envelope, owner/project/
revision bound as authenticated associated data. Store ciphertext envelopes
by hash only in an explicitly separate private directory, mode 0700. No
plaintext hash is published or used for private deduplication. No key is
persisted by the module. Owner/project metadata and lengths are visible in
an envelope; encryption does not conceal this metadata. A trusted host must
supply the secret key, authenticated scope and independently retained current
object/envelope pins. Key possession is not user authentication. No KMS,
sharing ACL, revocation of already disclosed keys, key rotation, encrypted
memory, rollback-proof trusted head or remote service is implemented.
Never send real secrets to the public catalogue, CI or AI context. Use the
already pinned cryptography dependency (46.0.3 in repository CI).

## Function graph

For active Python files, inventory top-level functions (including async),
exact file hash, syntax pin, source-line range and publication-specific ID.
Record same-file syntactic references to known function names. Dynamic
binding, shadowing, nested definitions and cross-file imports are not resolved;
these edges are hints, not execution traces. Retrieve exact original function
lines only against a current pinned graph and active publication. No source
execution, auto-composition, Solidity/TypeScript/Rust parsing or private code
indexing. A later semantic parser and reviewed cross-bundle links are needed.

## Acceptance

Run `python -B -m unittest discover -s chain/scripts -p test_contract_code_genome.py -v`
then the complete existing Product Studio regression. New tests include chunk
proof tampering, aligned deduplication, cross-replica restoration, missing chunks,
withdrawal, encryption, key/scope tampering, private file permissions and source
retrieval. Full repository acceptance is separate from local tests. No production
gate closure.
