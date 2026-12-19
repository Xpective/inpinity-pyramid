# Knowledge Genome V3 verification in Go

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

The offline tool checks the frozen Python proof bundle against compiled
commitments. It reads one file, with a 64 KiB limit. It needs no database,
node or private OCR text. From the chain directory run

```sh
go test -count=1 ./x/ai/commitment ./cmd/knowledgeverify
go run ./cmd/knowledgeverify x/ai/commitment/testdata/genome_v3.json
go run ./cmd/knowledgeverify "$HOME/.inpinity-ai/genomes-v3/proofs/cd659ee1ca3bf574264f5cea32498131d0d35fcb371c2f717baffa9f452388fd.json"
```

Both inputs should yield 26 verified proofs and root
`71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8`.
Failures exit nonzero. The shared fixture is generated from the repository
pins using the Python V3 manifest, bundle and persist format.

The bundle digest covers compact sorted Python JSON prefixed by
`inpinity-language-report-v1\0` (final bytes 5c 30). Go removes insignificant
whitespace and requires the original key order and string encoding. It checks
the digest before decoding, so duplicate fields also change the commitment.

Verify takes an expected key and artifact digest. It checks the fixed index,
26-leaf count, domain and lowercase hex. Leaves hash byte 00 followed by
the compact JSON record. Parents hash byte 01 followed by two raw SHA-256
digests. The largest power of two below each subtree size determines the
split. Each sibling must occur on the prescribed side, including short paths.

The root commits to artifact digests. Source authenticity, historical
readings and semantic accuracy require separate review. The existing model
state update interface remains dedicated to model state. This package has
no keeper, transaction, genesis or consensus integration. A future snapshot
needs separately reviewed pins and vectors.
