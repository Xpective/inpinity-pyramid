# Contrastive German role questions V14

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with active sense lessons and any applicable
local syntax reviews.

```sh
python -B ai_core.py contrast --role-questions --word Maus --sentence "Der Arzt benutzt eine Maus."
```

The diagnostic first runs [V13](AI_ROLE_CHECK_V13.md) without a supplied
cue. It preserves that result. For partner-sensitive suggestions it looks
for one possible cue supporting the V12 label and one for a different
observed dictionary sense. It asks which, if any, fits the actual situation.
An option is a memory association. It supplies no new observation.

V2 excludes shared cues. V13 excludes the role evidence and contexts with
the same verb token. V14 additionally filters marked negatives and likely
verb slots in five-token examples. These filters are heuristics. At least
two distinct normalized contexts must remain per cue. The highest count
wins on each side with lexical tie breaking. Up to 128 candidates are
considered. If a pair cannot be formed, the general context question
remains. Each option shows up to two supporting groups of lesson IDs.
The agrees field compares with V12, not with a human answer.

Negation and case ambiguity prompt separate questions. Other V12 blocks
remain visible through v12_reason. A stable V13 hypothesis stays unchanged.
The command neither prompts interactively nor records an answer. Reports
can include private text. No automatic activation or independent exam.
