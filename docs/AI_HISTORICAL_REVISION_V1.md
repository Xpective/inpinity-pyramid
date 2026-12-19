# D05 / S11 historical evidence graph and revisions

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run python -B historical_revision_lab.py twice from chain/ai-engine.
The CLI checks the pinned context and gap reports, rebuilds the plan,
then reads only the referenced pages from historical.sqlite in read-only
mode. It checks each source, page text digest, window and focus span.
The result is stored under ~/.inpinity-ai/historical-revisions.
matched_existing refers to the source graph. The graph connects forms,
routes, cases, original occurrences and scan pages. A possible_reference
edge is a heuristic flag. It makes no claim about the destination entry.

A scoped check on scan page 298 looks for the supplied ferah passage.
It keeps Geiß exactly as transcribed. Geist is a question supplied for
this passage, pending inspection of the original scan. The same text span
in overlapping windows produces one node. No general spelling replacement
is inferred. A hash check on OCR cannot verify the printed reading.

## Optional local annotations

Inspect the graph JSON for case or reading_question node keys. Only after
review, create a separate local JSON object with the following fields

    {
      "parent": "<current head digest>",
      "node": "<graph node key>",
      "reviewer": "<reviewer ID>",
      "decision": "uncertain",
      "reading": "",
      "locator": "<source, scan page and line>",
      "note": "<what was checked and what remains uncertain>"
    }

Use python -B historical_revision_lab.py --head DIGEST --event FILE.
Use --head DIGEST alone to replay a saved history of up to 100 events.
The first head is the graph digest. Without --head each run starts from
the source graph. Store the returned head to resume the chosen history.
Alternative histories are allowed. Earlier files remain unchanged.
The head is a local artifact digest, unrelated to Git branches.

Reading decisions are retain, uncertain or propose. Only propose takes a
nonempty replacement differing from the original. Case decisions are
supports, different_sense, reference or uncertain with empty reading.
A revision records a declared observation. The lab does not authenticate
reviewers, modify OCR, approve readings, train models or write chain state.
