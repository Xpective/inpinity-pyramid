# Dictionary extensions D01–D07 (77 catalogue ideas)

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

D01 JSONL/gzip ingestion and local text/TEI/PDF extraction helpers. D02 historical annotations. D03 Schade source metadata and preservation rules. D04 explicit Latin and Russian ordinal encodings (modern research conventions, not historical gematria). D05 source-linked etymology hypotheses and bounded traversal. D06 source-separated comparison, not consensus verification. D07 numeric atlas lookup through existing UKEE search.

No external dictionary snapshot has been downloaded or imported. Verify exact source license, attribution and version before ingestion. The source catalogue is a discovery list, not a license grant. XML helper is for trusted local input; PDF helper needs Poppler and a text layer. Historical extraction helpers are not yet wired into the JSONL registry. No automatic OCR, verified etymology, model training or consensus changes.

Run from chain/ai-engine:
    PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v
    python3 dictionary_cli.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --help

Import a verified local JSONL snapshot using import-jsonl --path PATH --source VERSIONED_ID --language LANG --sha256 HASH --attribution ATTRIBUTION. Search using search WORD. Keep datasets outside Git. New tests pending execution.
