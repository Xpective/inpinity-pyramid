# INPinity AI Engine — off-chain language laboratory

> [Stand 20.12.2026 · Lernkern](../../docs/PROJECT_STATUS_2026-12-20.md#lernkern)

Python 3.11+, standard library only. Run from this directory:
    python3 -m unittest -v
    python3 run_lab.py --row 2 --limit 8

Read-only genesis artifact verification; row r spans [(r-1)^2,r^2) in the integer-prefixed digit streams. No chain writes. Partitions are contiguous and bounded to groups of at most three digits; full theoretical count is 2^(n-1), not the number emitted. Leading zeros are retained in groups; numeral rendering may lose them. Hybrids choose Pi or Phi independently per position and deduplicate equal digits. Reverse reading is explicit. Hebrew standard gematria and Greek Milesian numerals are numeric conventions, not phonetic encodings. Lexical matching uses decimal concatenations of individual letter values, distinct from additive numeral rendering. No claim of semantic equivalence. Shuffled controls are exploratory, not statistical significance tests. Report hashes are off-chain only.

Next: licensed lexicon with source and root annotations, held-out curriculum, matched control experiments, training and evaluation, speech and vision, knowledge graph, independent verification, keeper query/genesis/app integration. No trained model yet.

## AIC-039 Memory Pyramid V1

Read-only local inventory: `python -B ai_core.py memory`. `python -B -m unittest test_memory_pyramid -v` uses temporary synthetic ledgers. See [spec](../../docs/AI_MEMORY_PYRAMID_V1.md). No automatic promotion, new storage or AI rights.

## AIC-042 Knowledge Immune V1

`python -B ai_core.py immune --demo` is a synthetic preflight, `immune --file PATH` inspects one candidate without admission. See [spec](../../docs/AI_KNOWLEDGE_IMMUNE_V1.md). Existing writes remain unchanged.

## AIC-041 Counter-Mind V1

`python -B ai_core.py counter` reviews local V6 hypotheses without writes. `counter --demo` uses synthetic fixtures. See [spec](../../docs/AI_COUNTER_MIND_V1.md).

## AIC-038 Curiosity Engine V1

`python -B ai_core.py curiosity --limit 12 --minutes 60` suggests local review tasks without execution. `curiosity --demo` is synthetic. See [spec](../../docs/AI_CURIOSITY_V1.md).

## AIC-037 Dream Engine V1

`python -B ai_core.py dream` compares historical revisions and current review suggestions. `dream --demo` is isolated. See [spec](../../docs/AI_DREAM_V1.md). No autonomous execution.

## AIC-043 Evolution DNA V1

`python -B ai_core.py evolution` creates a read-only checkpoint report; `evolution --demo` is synthetic. Optional pinned parent checks append-only ledger continuity. See [spec](../../docs/AI_EVOLUTION_DNA_V1.md). No new genome, promotion or storage.

## AIC-053 Constitutional Watchdog V1

`python -B ai_core.py watchdog` prints repository reference and a synthetic scenario template. `watchdog --demo` reports deliberately invalid control weights; `watchdog --file PATH` reviews a hypothetical scenario. No approval or live chain inspection. See [spec](../../docs/AI_CONSTITUTIONAL_WATCHDOG_V1.md).

## Initial AIC integration V1

`python -B ai_core.py integrate` checks shared local reports; `integrate --demo` evaluates all seven with synthetic inputs. Optional --candidate/--scenario for separate advisory reviews. See [spec](../../docs/AI_AIC_INTEGRATION_V1.md). No authority.

## AIC-040 Truth Triangulation V1

`python -B ai_core.py truth` reviews local V6 hypotheses along Pi/Phi/Axis; `truth --demo` is synthetic. No verified truth or promotion. See [spec](../../docs/AI_TRUTH_TRIANGULATION_V1.md).

## Holdout protocol V1

`python -B ai_core.py holdout` reports readiness; `holdout --demo` is synthetic. External two-stage pinned prediction and grading, separate answer key. See [spec](../../docs/AI_HOLDOUT_PROTOCOL_V1.md). No independent competence attestation.

## Examiner preflight V1

`python -B ai_core.py examiner --demo` is a synthetic end-to-end example; examiner-side real inputs require --questions, --answers, --rubric and global --expected HEAD. See [private workflow](../../docs/AI_EXAMINER_PREFLIGHT_V1.md). No independent attestation.

## AIC-047 Skill Tree V1

`python -B ai_core.py skills` shows the proposed competency catalog; `skills --demo` attaches synthetic scoped evidence. Optional pinned preflight/grade pair. See [spec](../../docs/AI_SKILL_TREE_V1.md). No skill or rights automatically granted.

## AIC-044 Specialization V1

`python -B ai_core.py specialize` proposes learning goals and assessment designs for the seven existing tracks. Optional `--track linguist --language de` or `--track guardian`; `--demo` is synthetic. Reuses pinned Skill Tree evidence. See [spec](../../docs/AI_SPECIALIZATION_V1.md). No credentials or execution.

## Dictionary practice V1

`python -B ai_core.py practice` previews up to 20 contexts (default: 12 public German training sentences); `practice --demo` is temporary synthetic learning. Review one eligible context using `--review N --plan-sha256 PLAN_PIN --source personal-review`. Only the existing explicit dialog confirmation saves. See [spec](../../docs/AI_DICTIONARY_PRACTICE_V1.md).

## Lokaler Lerndialog

[Bedienung, Buchimport und Speichergrenzen](../../docs/AI_WORD_COACH_V1.md).
Mit `--enable-word-coach` im Explorer verfügbar. Berechnungen und persönliche
Erfahrung bleiben getrennt von freigegebenen Sinnlektionen.
