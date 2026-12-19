# E10 / E11 / S10 — Knowledge Genome V3

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the existing local artifact store

    python -B knowledge_genome_v3.py
    python -B knowledge_genome_v3.py
    python -B knowledge_genome_v3.py --verify graph

The default root is ~/.inpinity-ai. Use --home DIR to select a different
artifact store. No import, database access or chain transaction occurs.
V3 writes a new manifest under genomes-v3 and a bundle under genomes-v3/proofs.
The second successful build should show matched_existing true. Existing
artifacts are compared with the canonical persisted representation.
Retain older versions and investigate any missing or mismatched input.

## Selection and validation

datasets/genome_v3_snapshot.json pins the 26 commitments from the handover
and confirmed runs. V1 can be recovered in memory from the embedded V2 base
if the standalone file is absent. If the file exists, it must agree.
The builder checks V2 lineage and replays its ordered learning root, checks
three Word DNA layer maps and six English gloss bridge links, seven alignment
reports and their batch order, two numeric report links, audit, variants,
context, gap plan replay and historical graph node IDs and edge endpoints.
This selection ends at the original graph with zero annotations. The pending
reading question remains unverified. Future annotations need a new snapshot.

## Merkle semantics

One ordered-v1 leaf per [domain, key, artifact commitment], sorted by key.
The domain is inpinity-genome-v3. Commitment refers to pyramid_language.commitment
on parsed JSON. Ordered-v1 uses the existing knowledge.merkle conventions.
The snapshot does not contain raw OCR, dictionaries, models or full reports.
It commits their selected reports. It does not rescan the databases, reproduce
training, establish source independence or verify linguistic claims.

Reference values calculated from pins before private-store replay

- Manifest fbcf6827bb06628e6b18cc460e659720df5d3f516c809a11ca780af988457707
- Root 71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8
- Proof bundle cd659ee1ca3bf574264f5cea32498131d0d35fcb371c2f717baffa9f452388fd

--verify KEY checks the saved manifest and proof bundle against the repository
snapshot and verifies inclusion for that key. Examples include graph, dna.he,
alignment.truth and numeric.paths. This does not re-open the underlying local
artifact. Run the default command for full artifact verification.
For individual proofs use knowledge.genome_v3.verify(proof, trusted, key)
with trusted built from independently trusted pins. Never derive trust from
a root in a supplied proof. The inclusion unit is an entire report digest.
The root is off-chain and is distinct from the Pyramid genesis root.
