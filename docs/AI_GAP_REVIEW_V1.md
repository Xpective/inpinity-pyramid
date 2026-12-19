# S02 / S06 / S11 historical review tasks

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine run python -B gap_review_lab.py twice. Only the pinned
context report under ~/.inpinity-ai/context-reviews is read. The CLI checks
its commitment and the IDs of its OCR occurrences. It stores a separate
plan under ~/.inpinity-ai/gap-reviews/<sha256>.json. No database changes.

Intersecting context intervals for the same spelling and source page form
one cluster, including transitive overlaps. Disjoint intervals stay separate.
Each route gets one question per matching cluster. All original IDs, offsets,
contexts and the parent commitment remain available. These clusters are
review units. They can span dictionary entries and do not count independent
sources. The rule flags possible references ending in a period after zu,
s. or the possible OCR rendering f. with up to three intervening comma items.
A reference flag takes precedence over mere target proximity. An English
part-of-speech mismatch takes precedence over both. No OCR correction occurs.

The reported excerpts suggest two noun-route mismatches, three possible
references and one same-entry question. Check the original scan, particularly
page 298, before interpreting noisy OCR. Scan page numbers may differ from
printed pages. No automatic labels or learning updates are made.

Optional human review uses python -B gap_review_lab.py --answers FILE.
Use the exact plan digest and task IDs in a separate local JSON file.

    {
      "plan": "<plan digest>",
      "reviewer": "<reviewer ID>",
      "answers": [
        {"id":"<task ID>", "decision":"uncertain", "note":"Check original scan"}
      ]
    }

Decisions are supports, different_sense, reference or uncertain. Use supports
only for the specific proposed meaning. Notes should cite the source passage.
Partial submissions are independent snapshots. Each receives an immutable
report listing unanswered and uncertain IDs. The reviewer is self-declared.
No answers are merged or used to train a model automatically.
