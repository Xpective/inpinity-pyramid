# Product Studio V17: ordered source Merkle proofs, University and evolution lab

Local study extending V16; not a consensus tree, distributed network, or authorization.
The existing Community Library stays the source of truth. No new ledger for rewards,
no native mint, no pool spending, no actual AI inference or training.

## Source archive

For each approved active public publication, preserve exact UTF-8 bytes in the
existing content-addressed replica directories. File leaf descriptors are sorted
by basename and bind `name`, `sha256` and byte count. Leaf = SHA256(0x00 ||
canonical UTF-8 JSON); internal node = SHA256(0x01 || left || right). Split a tree
at the largest power of two strictly smaller than its size. This matches the
ordered offchain `knowledge.merkle.Accumulator` shape, not chain state roots.
Manifest header commits to schema, publication, algorithm, count and root; its
pin must be retained by an independent trusted host. Compact membership proof
contains index, file descriptor and sibling hashes. Count and index determine
left/right directions; raw bytes verify before decoding or writing. No hash can
be decoded to recover its preimage. Missing all replicas means source unavailable.

Example from chain/product-bundles, after creating/populating a local library:

```
mkdir -p archive-a archive-b
python3 ../scripts/contract_code_merkle.py archive community.sqlite PUBLICATION_PIN archive-a archive-b > manifest.json
python3 ../scripts/contract_code_merkle.py open community.sqlite manifest.json TRUSTED_MANIFEST_PIN craft.py archive-a archive-b --output editable-craft.py
```

The `TRUSTED_MANIFEST_PIN` must be obtained independently, not merely accepted
from an untrusted manifest. Output refuses overwrite. Edit the resulting copy,
then submit a new bundle revision through the existing publish/review process.
Withdrawn or superseded versions fail active access, but already distributed
public bytes and historical proofs cannot be revoked. Private encrypted storage,
access control, network replication, signed chain anchoring, and chunking remain
future work. V17 does not remove original scripts from the SQLite catalogue.

## University, Computing Scheduler, Evolution Branches

`contract_evolution_lab.upgrade(path)` explicitly adds local V17 tables to a
backed-up V16 database. University registers an externally pinned salted holdout
commitment, then commits the candidate before grading against revealed cases.
The independently retained submission pin is required at grade time. Actors,
examiner identities and timestamps are host declarations, not authenticated.
The local scheduler deduplicates compute scope, selects two available workers
with different declared economic groups, excludes the reviewer group, checks
expiry, and reproduces both claimed results locally using the restricted V15
interpreter. It does not dispatch network work, authenticate remote workers or
prove their compute. No reassignment, heartbeat or distributed lease yet.

Evolution branches compare up to eight externally pinned source proposals using
the identical regression and bug-fix cases. The original must show a real bug;
all eligible candidates pass both suites. No auto winner, model training, release,
or execution outside the restricted integer semantics. Exams are not certifications;
no automatic progression of existing AI Skill Tree. Database rollback and trusted
host compromise remain open. No payment or production permission is created.
