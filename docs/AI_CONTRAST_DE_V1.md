# German contrast comparison V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine after human review of all twelve default practice contexts.

    python -B ai_core.py contrast
    python -B ai_core.py contrast --word Bank --sentence "Die Bank erhöht die Zinsen."

The default report compares article-filter-v2 with an offline candidate on 18
known German development sentences. A single query requires both arguments.
Use global --expected before contrast to pin a lesson head. This command only
reads lessons and repository data. It does not import dictionaries, store
feedback, switch policy, attest competence or interact with the chain.

The curated cue sets link to practice IDs. Each ID uses the current active
lesson label for its own sentence. The two labels must exist, be unambiguous
and differ for transfer. Exact recall and exact conflicts take precedence.
An active lesson with the same normalized German sentence blocks batch scoring.
The check cannot detect mislabeled but distinct anchors or paraphrase leakage.
The report measures agreement against these local anchors. It does not check
dictionary freshness. Keep reports private.

Each cue is a whole normalized token scoped to one focus word. One matching
group suggests its label, competing groups or no cues yield abstention.
For Leiter a sentence-initial masculine article can challenge a ladder clue.
This narrow heuristic cannot resolve German case generally. Weak-only flags
describe the visible baseline support (up to 12 records) using a finite list.
A flag never changes the active answer.

The sentences, target readings and cue lists were curated together after
observing baseline errors. The last six have intended readings but contain
distractors and can admit alternative interpretations. Abstentions are counted
separately. Fixture replay with distinct practice labels gives baseline 3 correct,
6 wrong and 9 abstentions, candidate 12 correct, 0 wrong and 6 abstentions.
This is development evidence only. Keep these cases out of independent exams.
A new examiner should supply unseen contexts, counterexamples and ambiguous
controls before any policy decision.
