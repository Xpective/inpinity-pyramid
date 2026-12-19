# Corpus and learning baseline

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Extends the existing five-language pipeline to eleven languages through prepare_corpus.py. Includes English, Latin, Aramaic, Gothic, Old High German and Middle High German. Zero counts mean absent data, not successful acquisition. Original source and attribution are required. Existing importer commits per language; not atomic across languages. Use a new snapshot directory for the expanded manifest. Do not commit raw corpora.

PDF pages: python -m importers.pdf_pages INPUT OUTPUT --source SOURCE. Requires pypdf in a local virtual environment. Preserves extracted text and scan page, not printed page; OCR errors remain unreviewed. Output is exclusive-create; interrupted extraction can leave partial output, inspect before reuse. No automatic headword extraction.

Learning baseline: python learning_baseline.py --db PATH --language he. Fits character bigram counts on distinct normalized words and evaluates on a disjoint deterministic hash split, comparing perplexity to uniform prediction. This is actual statistical fitting, not semantic comprehension or an LLM. Alphabetically bounded sample may be biased; related word forms can cross the split. No independent corpus evaluation, model persistence or chain activation yet. All tests pending local execution.
