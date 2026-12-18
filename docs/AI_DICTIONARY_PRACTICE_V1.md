# Dictionary-backed practice V1 — P1 actual learning

2026-12-18. Builds on the existing local context learner, Word DNA lookup, confirmed dialog and Skill Tree/Specialization. The purpose is to expand explicitly reviewed contextual lessons, rather than count imported dictionary entries as learned knowledge. No new AIC ID, prediction strategy, learner ledger schema, autonomous training or activation.

## Inputs and plan

Default public authored training contexts: chain/ai-engine/datasets/practice_de_v1.json, 12 sentences, two different contexts each for Bank, Schloss, Leiter, Flügel, Birne, Maus. These are practice material, NOT independent evaluation, and have no supplied answer labels. Review their actual meaning and the candidate definitions before choosing. More contexts later require explicit authoring; source rights and actual dictionary sense coverage remain to be reviewed. Optional --file accepts the same bounded JSON shape, outside Git for private material:

    {"schema":1,"kind":"dictionary-practice","contexts":[{"id":"my-practice-1","language":"de","word":"Bank","sentence":"Die Bank vergibt einen Kredit."}]}

1..20 contexts, supported 11 language codes, existing sense context validation, no answer fields, unique IDs and normalized focus/context pairs. Read-only dictionary snapshots use the existing Word DNA lookup (including its lexical entry/candidate coverage limitations), no new imports. The plan reads the lesson ledger, lists each context, prediction reason, candidate count and a commitment to the dictionary response. Already labeled and conflicting exact contexts are not eligible for new lessons; corrections remain in existing dialog/study. A transferred prediction never counts as an explicit lesson. Missing lexical evidence, unknown surface, or exact source example reuse mark the individual row no_candidates with a reason; unexpected lookup failures propagate, including missing DB. Plans contain local training sentences, not anonymized; keep private files and reports outside Git.

## Confirmed review

The operator selects a numbered eligible context and supplies the previously inspected plan_sha256 and a human review source label. The CLI recomputes the plan and verifies the pin, reloads the pinned lesson head, checks eligibility, and reuses dialog.turn(lesson_only=True). The dictionary response is pinned both when displaying the options and before the explicit save confirmation. The existing dialog writes at most one explicit sense lesson and guards the lesson head at write. Select the appropriate dictionary sense by number, then explicitly type ja to save; Enter or decline skips. The stable dictionary sense ID is the label. No automatic selection, no training by preview, no alternative writer, no new link created. The review source is a declaration, not verified identity. This is the existing explicitly human-reviewed admission route, not an automatic Knowledge Immune admission decision. Dictionary and lesson DBs are not cross-database atomic; there is still a narrow race between the last dictionary read and lesson write. Review returns observed before/after ledger states (not attribution of all concurrent changes to the review). A new plan is needed after a write. No automatic feedback, scheduling, external exam, credentials or rights.

## CLI (chain/ai-engine)

    python -B -m unittest test_practice -v
    python -B -m unittest
    python -B ai_core.py practice --demo
    python -B ai_core.py practice

After inspecting a real plan, replace PLAN_PIN with its actual plan_sha256 and N with an eligible context number:
    python -B ai_core.py practice --review N --plan-sha256 PLAN_PIN --source personal-review

Optional global --expected pins the current lesson head. --file may be supplied for a custom packet in both steps. Demo uses a temporary ledger, synthetic dictionary and scripted confirmations (not real human review): two learned contexts, expected transferred labels Sitzplatz and Geldinstitut in two new sentences. No access to personal data. 18 new tests, including actual read-only SQLite dictionary fixture through Word DNA, expected total 444 (426 confirmed locally); execution pending. The real personal plan has not yet been run; available candidates may differ. Public training sentences and demo are never independent holdout tasks. Real examiner, license review, recovery, remaining domain assessments and blockchain gates still open.
