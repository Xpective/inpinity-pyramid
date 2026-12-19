# Dictionary acquisition V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Official discovery page: https://kaikki.org/dictionary/rawdata.html
Download the English Wiktionary raw JSONL gzip locally, retain the exact dump date and URL, license and attribution. Do not commit the corpus. CC BY-SA and GFDL terms apply; see https://en.wiktionary.org/wiki/Wiktionary:Copyrights. Glosses are primarily English. The full compressed snapshot is several GB; allow ample disk space for subsets and SQLite.

From chain/ai-engine, use python3 -m importers.split_snapshot --help and python3 import_snapshot.py --help. The splitter streams the compressed input, writes five language subsets and records hashes and counts. Import is atomic per language, not across the entire snapshot; reruns are idempotent. Local hashes identify bytes, not independent publisher authentication. No download or external corpus import has yet been performed.

Schade catalogue: https://www.zvdd.de/dms/load/met/?PPN=PPN64018944X
Volume 2: https://www.zvdd.de/dms/load/met/?PPN=PPN640191711
Keep both scans and their page mappings separately. Historical ingestion remains pending. No consensus changes.
