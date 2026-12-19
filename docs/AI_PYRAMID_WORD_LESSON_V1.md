# Controlled word lesson transfer V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 49075a3: operator confirmed 940 AI / 61 Explorer tests, JS
PASS, main 0/0, live height 6206, Genesis matched, 34 lessons, 29
contexts, five candidates, unchanged memory. Actual word answer list
empty; no live human review confirmed.

First narrow transfer: lexical_context questions only, one explicit
part-of-speech lesson per accepted review. Reproduce the original
DNA report and preflight, require the stored answer and accepted review
digests, choose exactly the archived profile bound to the question.
The POS label is the original source tag (no automatic translation
or invention). All selected archived records must agree. The operator
chooses an example sentence occurring verbatim in the reviewed answer;
the existing core requires the focus exactly once. Numerical relations
and general free-text claims are not converted into linguistic labels.
No automatic relation or sense learning.

Use existing immune.assess for read-only schema/provenance/conflict
checks. Existing contexts (even same label) and conflicts block a
new lesson; identical existing event is already_recorded. Preview
does not write. Apply is CLI-only, requires explicit --confirm,
--expected previous lesson head (global before command), exact
--preview-id and fresh matching report. Existing learning_core.transact
serializes and pins the write; no second learning ledger. Source ID
links back to stored review. The preview is a local snapshot, not
cross-database atomicity or independent source verification.
No Explorer write endpoint, autonomous learning, reward, signing or
consensus changes. No real local data changed by implementation.

From repository root:
python3 -B chain/ai-engine/ai_core.py pyramid-word-lesson --help

Preview with real question/answer/review hashes, original DNA query
--language/--word (and --related/--related-language if applicable),
and --sentence from the accepted answer. To apply, repeat exact
arguments, add global --expected HEAD, use action apply instead of
preview, and add --preview-id DIGEST --confirm. Only after personal
inspection. Preview is sufficient for initial live acceptance.

Five synthetic tests; expected 945 AI / 61 Explorer tests.
Live admission and independent source review not confirmed.
