# Semantic and statistical research increment

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

E07/E08/E09, D05/D06/D07, A15, M02: source-linked lexical lookup, explicit Wiktextract translation links, historical literal page search and bounded paired-digit permutation controls. No inferred cognates, sense alignment, OCR correction or semantic neural training. Controls preserve joint digit frequencies but destroy positional structure; exploratory p-values are not corrected for multiple searches and cannot establish linguistic meaning. Default 30 rows, max 100; max 199 trials. Read-only databases. No consensus changes.

Observed local benchmark: 30 passing tests; 33 model artifacts; trigram improves 9/11, four-gram 7/11. Best observed orders: 2 he/arc; 3 en/el/grc/got/gmh/goh; 4 de/la/ru. No automatic promotion.

Run from chain/ai-engine:
    python knowledge_lab.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --word Haus --language de --target en --historical-db "$HOME/.inpinity-ai/historical.sqlite"
    python knowledge_lab.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --word שלום --language he --numeric --rows 30 --trials 99

Tests pending local execution. E10/E11/E12 remain planned.
