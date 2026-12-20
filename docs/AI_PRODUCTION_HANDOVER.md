# INPinity Chain — AI production handover (2026-12-18)

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Übergabe nach V11. Explorer per Ctrl+C beendet, Node-Stopp separat prüfen. Der Arbeitstag endet mit der Dokumentation. Nächster Bildschritt ist ein Entwurf für zwei bestätigte Motive in einer Szene. Keine automatische Übernahme ins Lernprotokoll.

## Mandatory workflow
Repository https://github.com/Xpective/inpinity-pyramid. User authorizes direct writes to main for reviewed changes. Verify actual connector permissions and remote HEAD before writes; never create branches, force push, or overwrite concurrent changes. Local checkout ~/Desktop/inpinity-pyramid-main. All chain implementation under chain/; retain existing docs/ and scripts/ conventions. Pull --ff-only before work, push local approved changes to main, verify 0/0 and clean status. Do not create another checkout. German instructions, small changesets, actual commits and local verification. Read all existing MD idea catalogs, ADRs and specifications before implementation; preserve original IDs and distinguish partial implementations from completed features.

## Verified baseline
9876745: 58 Python tests passed, local main clean 0/0. 71ccc21 adds cross-language relations and two tests, confirmed locally (60 tests at 489eb72). No chain activation or genesis change in this step.
Local data under ~/.inpinity-ai; activate venv/bin/activate. 11 languages (he,el,grc,ru,de,en,la,arc,got,goh,gmh), 3,411,770 dictionary entries, one quarantined record, 1,582 historical Schade pages, 33 n-gram model artifacts. Do not re-download or re-import unnecessarily. Dictionary root 2a91d65bfbabd26ebf39a04c7759156a9f593be5ed15fcbd7153e195ed2d24b1.
Data: dictionaries.sqlite, historical.sqlite, knowledge.sqlite; directories models, curricula, senses, morphology, phonetics, roots, genomes, genomes-v2, controller, adaptive. Inspect actual paths before use.
Genome V1 5c96f8a854c9c4c1d285f541b03d0704aa3e9ce97752dba989d30dd81748c8ed.
Genome V2 ed6868a01a1c7553d512aa20ce9281316601eff66e268fbd654cce3ab00781d9 reproduced twice. Learning Merkle 2418063ea0c7d1969cdb60f5e35781d585324a870013436145f5dcc0b306f917. Memory count 6, checkpoint a7efc972a26f87996e521c37a953f2ba0eef56763bbe77552fcc370a1dd6066d. Logos four attempts, six resolved error episodes, zero open; Shalom zero attempts. Synthetic recall tests are not model mastery.

## Artifacts (filename = hash + .json)
| Layer | Logos | Shalom | Liebe |
|---|---|---|---|
| senses | 0e2c806944d8ee5042ace9d79663215ca9378a742987f271c518d70164dd02be | 36dd418a4f463c1e5761c45d6e96e25e453793b3bed13e8e5f0f03bc6d7834c7 | cb06a572d434e823c7c5eefc71c9d21495709e49fcbb70809efae247c962f1ec |
| morphology | a7385fc61abc46b213020664f143f03c3f698ccf5124e97789bd9c22003fe8b5 | 58a567fd3717cf9d8bb7b1b81794115d89ea6e201c4b4cef03c49933d554a794 | e1f21c09da3c9ce17742d06a41a6e8ed1c0bedc3a26c9165518d387af338f1f7 |
| phonetics | b61d3d05659f0c2f1c358659f8a59bf68d181243c79910f8ddbf288dde6c5b27 | 1a1f9e33b2b70cd07a679cc3acb3bc884ae3cd9c0311eff1b0369d7ca646f250 | befdf126e689b0c1fdebaf9dd42464e11d7737e83e335df316fc4f3c13881867 |
| roots | 8939c50062cf9838b2336e775a416d749179ffbadfeb4cc20f494b6c80ed7760 | 5a93cf28e9cb2255076ae935c760bf6528ef1b76c1673c90d96542fc5cc31e85 | cad0709388ae2463ee54095f7b70ba1f51aa62b12cef24a8c44798a2f409130d |

Curricula: Logos b25b3f698d3a341f997ff445539e0e09f58e37c3e29bc32f72096b1c8b6409e8 (6 tasks), Shalom 24f407555af5dd50b9df81d9d0b29b2a15fc08cd595c8ce0443e0bca9a5cb80b (8 tasks).
146 sense graph nodes, 138 edges, 25 sense entries, 51 morphology records, 39 IPA records. Historical Liebe report 24 query/page pairs, 22 distinct pages; literal OCR matches, not ancestry proof.

## Implemented offchain layers
Pyramid language engine, UKEE numeric search, alphabet/word/sentence curricula, source registry/import/rejections, historical page index, Merkle roots/proofs, baseline and higher n-gram models, semantic bridge and shuffled controls, genome V1/V2, sense graph, recall evaluation, adaptive learning, explicit sessions, consolidation and evolution controller, morphology, phonetics, root evolution, reciprocal translation evidence. Read corresponding AI_*.md for exact interfaces. No general-purpose neural language model training or independent semantic mastery demonstrated.

## Next production order
1. Original probes completed. Run Word DNA diagnostics below. Missing translations are not disproof.
2. S04 knowledge conflict: compare explicitly scoped claims, preserve conflicting sources; do not treat different senses as contradiction.
3. S05 confidence: evidence tiers, source dependence, review provenance; no invented probabilities.
4. S02 context intelligence: source examples, morphological ambiguity, held-out contextual evaluation.
5. L01/S01 unified Word DNA: validate artifact hashes and shared lexical provenance; include morphology, phonetics, roots, relations, context and numeric hypotheses.
6. M02/P01-P10 numeric integration with negative controls and multiple-testing discipline; no linguistic inference from gematria alone.
7. E11/S10 Genome V3 and inclusion proofs; preserve V1/V2 compatibility.
8. K03/E10 blockchain commitment bridge; inspect Go keeper, bounded queries/index, full genesis validation/import/export, app wiring and migration tests. Do not activate without reviewed ADR.
9. Continue remaining A/B/C/M/K/L/P/D/E/S ideas using original catalogs. Meta-Architect audit code/spec/tests and record gaps; prioritize actual implementation over new speculative catalogs.

## Safety and verification
Genesis draft root ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356, 1000 rows/1m slots. DEC-002 Block-to-Slot open, DEC-003 rarity open; verify current ADRs. No changes to genesis artifacts, node homes, keys, consensus, slot claims or rewards. AI offchain; chain stores bounded deterministic commitments only. Source licenses and independent linguistic review remain open.
Python: cd chain/ai-engine; PYTHONDONTWRITEBYTECODE=1 python -m unittest -v.
Go: cd chain; GOMAXPROCS=2 go test ./... -count=1; GOMAXPROCS=2 go vet ./...; GOMAXPROCS=2 go build ./...; go mod verify.
Do not claim tests passed until output is observed. Update docs and handover after each milestone.

## Update 2026-12-18 — Word DNA V1
User confirmed clean 0/0 at 489eb72 and 60 passing tests. Liebe, λόγος and שלום
had 3, 1 and 4 entries with no requested explicit links. The empty V1 reports
commit only counts and query parameters for those probes. Fixture reproduction
does not identify the missing field or prove corpus identity.
72 Python tests passed in the isolated test environment including CLI replay.
Mac verification of this increment and actual payload diagnostics remain open.
See [Word DNA V1](AI_WORD_DNA_V1.md) for S04/S05/S02/L01/S01 initial implementation.
Next inspect diagnostics, align source claims, obtain independently labelled sentences
and review the output before extending numerical tests or Genome V3. The roadmap
above remains in effect for the outstanding work. No import, genesis or Go changes.

## Update 2026-12-18 — S09
Mac confirmed 72 tests and clean 0/0 at 30b53b1. Two runs each of Liebe
(3 entries, 11 senses) and λόγος (1 entry, 6 senses) reproduced the DNA hashes
pinned in chain/ai-engine/datasets/word_dna_probes.json. All four entries lacked
top-level translations and had zero senses with nonempty translations.
No explicit --verify run or new שלום DNA output was supplied. No claims were
submitted. This says nothing about corpus-wide translation coverage.
Run the [English gloss bridge batch](AI_WORD_RELATIONS_V1.md) twice. Examine
English headwords, entries with translations and labelled paths before selecting
alignment cases. 79 tests passed in the isolated environment. Mac replay pending.

## Update 2026-12-18 — production probes and S09 V2
User confirmed ebf8438 clean 0/0 and 79 tests. Both batch runs produced
identical DNA and V1 bridge hashes for all three probes, now pinned in
chain/ai-engine/datasets/word_dna_probes.json. All eight source entries lacked
top-level translations. V1 found 0 direct links and 0 back-listing entries.
English entries with translations were 4/6 for Liebe, 12/17 for λόγος and
10/24 for שלום. These counts do not measure semantic agreement.
Run the V2 command in AI_WORD_RELATIONS_V1.md twice. Check new_search_terms,
source_language_listings, unmarked_only_samples and back_listings before
reviewing sense alignment. 85 tests passed in isolation. Real V2 results pending.

## Update 2026-12-18 — V2 replay and S09 alignment
Mac at c35ea4c confirmed clean 0/0, 85 tests and identical DNA and bridge
commitments on both V2 runs. No direct links. English entries with translations
were 7/13, 28/44 and 11/27 respectively. V2 bridge commitments

- Liebe 48d8445ab66cd40dd52c5d19d0031cb6904e4a15a97d9ae41cc5f1c4822739e4 (love line 2114)
- λόγος 2619f88f460447b12b1facd2c6522f07897ee91e34739bc7ecc8ab4ba3690cb3 (word 22, speech 18394, story 24827)
- שלום b768acc7fdbf6bffa53fe1783faed79e5e5acd46dd3d01c7c1d3f0cdba3544e4 (five unmarked-only matches across peace, hello, goodbye and shalom)

Next run [candidate alignment](AI_SENSE_ALIGNMENT_V1.md) twice. 92 tests passed
in isolation. Production evidence for the seven proposed groups remains pending.
Review label separation, spelling variants and local sense IDs before promotion.

## Update 2026-12-18 — S09 replay and numeric baseline
Mac confirmed 92 tests at e046f49, clean 0/0, seven matching groups on replay.
Batch 4952e3923a314e3490f02a1db8caf7c5c0378864668c019d1550f2868d44b073
was reconstructed from the seven user-reported commitments. No missing or
truncated lookups. 16 shared labels including variants, two all-three-exact
labels (word and truth). Hebrew wisdom and Greek light need local gloss review.
Run [alignment numbers](AI_ALIGNMENT_NUMBERS_V1.md) twice to verify private
reports and numeric replay. 98 tests passed in isolation. Keep lexical review
separate from numeric controls. Genome V3 and chain integration remain open.

## Update 2026-12-18 — multidirectional controls
Mac confirmed 98 tests and clean 0/0 at a5c058a. Three V1 runs reproduced
4e66899c1dc23f4d76137e76bc2efdacac1aa4e721b6fc8f8bb5f575482fcd3f
with 152/336 queries having hits and none passing adjusted 0.05.
[Alignment Paths V2](AI_ALIGNMENT_PATHS_V2.md) ran in isolation against the
reconstructed parent. 104 tests passed. All 1344 counts checked via search.
Run alignment_paths_lab.py twice locally to check private artifacts and replay.
Next review Hebrew wisdom and Greek light gloss gaps, historical evidence
and independent context cases before Genome V3. No chain changes.

## Update 2026-12-18 — paths replay and evidence audit
Mac confirmed 104 tests, clean 0/0 at f1638ab and two matching path reports
dcdd0fbe26176dd745b295241c266d98a3a3f41c7e8840fe56da357c545cf893.
604 of 1344 queries had hits. None passed the adjusted threshold.
The [evidence audit](AI_EVIDENCE_AUDIT_V1.md) passed 111 tests in isolation
with the full suite. Next run evidence_audit_lab.py twice, inspect the Hebrew
wisdom and Greek light reason maps, explicit links, candidate spellings and
historical page coverage. Production audit results pending. Preserve the S09
batch for numeric replay. Independent contextual evaluation remains open.

## Update 2026-12-18 — private audit replay and variant review
Mac at e858c23 clean 0/0, 111 tests. Two identical evidence audits
6ba24d04d8ba4cf122c3a5c07f343fa62cea32c60b51f261cf791febc696270c.
1582 pages checked. Liebe 108, Wort 305, Frieden 16, Weisheit 24,
Wahrheit 41, Licht 65, Leben 174 occurrences. Total 733 occurrences,
480 word/page pairs. Hebrew חכמה points to חוכמה with one parser hit.
Greek φῶς mentions light in a gloss and links to φᾰ́ος with zero parser hits.
The [variant review](AI_VARIANT_REVIEW_V1.md) passed the 119-test suite
in isolation. Next run twice locally and review the Greek quantity fallback,
Hebrew spelling components and historical leads before context evaluation.

## Update 2026-12-18 — variant replay and context review
Mac clean 0/0 at eb57fd1 with 119 tests. Two identical variant reviews
19d468749f43d6b09597943a2f9e235621992ea79ac9e42b2abbe53470798ea5.
1582 pages, 426 distinct modern pages, six distinct variant pages.
Hebrew alternative חוכמה had one parser hit and five listing components.
Greek φᾰ́ος had no entry, φάος had one entry and three parser hits.
The English lead enzünden had zero gloss hits and two OCR pages, ferah one
gloss hit and four pages. Neither is confirmed as an ancestor or equivalent.
[Context review V2](AI_CONTEXT_REVIEW_V2.md) separates POS, sense labels and
nearby target occurrences. 126 tests passed in isolation. Next run twice on
Mac and review routes and OCR samples before labelling any learning cases.

## Update 2026-12-18 — context replay and historical review tasks
Mac at c33c29b confirmed 126 tests, clean 0/0 and two matching reports
cdddddbe66799c44db39c99ec0eeda1fa6517cb97b66c0d1dd7e439aaec1bd46.
Seven occurrences over six pages. The two enzünden contexts refer to an
English verb route. Five ferah occurrences include overlapping windows on
page 298 and a likely cross-entry neighbor on page 317. The OCR excerpt
on page 298 needs scan review. Preserve raw text.
[Gap review V1](AI_GAP_REVIEW_V1.md) passed 134 tests in isolation.
Run twice on the Mac and compare the plan digest and six expected tasks.
No human reviews, memory promotions or chain changes in this increment.

## Update 2026-12-18 — historical evidence graph
Mac confirmed 134 tests, clean 0/0 at 3d72815 and two identical plans
cb6ed68eb03f2967b883b944027c5fd1082acd6a1613c80feddbd614182ae2d7.
Seven occurrences grouped into six cases with two POS mismatches, three
possible references and one same-entry question. [Historical revisions](AI_HISTORICAL_REVISION_V1.md)
passed the 142-test suite in isolation. Next run twice on Mac. Verify the
graph digest and scan page 298 before any reading decision. No historical
reading has been accepted or original text changed.

## Update 2026-12-18 — historical replay and Knowledge Genome V3
Mac confirmed 142 tests and clean 0/0 at b3cacc5. Two identical graph runs
0fd0293c329a7a3757a2973ef5b0add92969802f28e87f7da944570582d5ea1a.
26 nodes, 26 edges, zero annotations. Scan 298 Geiß / Geist remains unverified.
[Genome V3](AI_KNOWLEDGE_GENOME_V3.md) pins 26 artifact commitments, with
150 suite tests passed in isolation and all reference proofs checked.
Expected root 71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8.
Run twice on Mac, then --verify graph. Private artifact replay outstanding.
Keep the reference snapshot fixed. No consensus or Go changes.

## 2026-12-18 — V3 Mac replay and offline Go verifier

Mac at 13123a8 reported clean 0/0, 150 passing tests, 26 verified proofs
and identical replay. Individual checks passed for graph, dna.he,
alignment.truth and numeric.paths. Genome digest
fbcf6827bb06628e6b18cc460e659720df5d3f516c809a11ca780af988457707.
[Go verifier](AI_COMMITMENT_BRIDGE_V1.md) adds a shared reference bundle.
152 Python tests passed in isolation. Independent Node SHA-256 checks
reproduced the bundle digest and all 26 paths. Go compilation, Go tests
and CLI replay on the local Mac bundle remain pending. No node changes.

## 2026-12-18 — commitment bridge replay and local registry

Mac at de8fb37 reported clean 0/0, 152 Python tests and passing Go commitment
tests on go1.27.4 darwin/amd64. Both Go CLI runs verified 26 proofs with
identical root, genome and bundle commitments.
[Registry V1](AI_KNOWLEDGE_REGISTRY_V1.md) adds an exclusive local receipt
and optional Go receipt check. 159 Python tests passed in isolation.
Mac registration, audit and updated Go tests remain pending. No on-chain entry.

## 2026-12-18 — local registration and knowledge keeper draft

Mac at 54c3c5e reported clean 0/0, 159 Python tests, successful Go commitment
and CLI tests and registry version 1 with 26 proofs. Registration, repeat
and audit returned the same receipt digest
03abff8ff54bda9d3e83c7499055d87f50577f9aa27830c719de77d43c00e6ad.
Joint Go CLI replay of the two private files was absent from the log.
[Keeper V1](AI_KNOWLEDGE_KEEPER_V1.md) adds an internal transition only.
159 Python tests passed in isolation. Go compilation, keeper tests, vet and
joint Mac file verification remain pending. No submitted receipt or activation.

## 2026-12-18 — keeper verification and candidate knowledge transaction

Mac at a0e6275 reported clean 0/0, 159 Python tests, four keeper tests,
AI vet, full Go tests, build without diagnostics and all modules verified.
Joint CLI replay verified 26 proofs and local receipt 1 with matching pins.
[Knowledge transaction](AI_KNOWLEDGE_TX_V1.md) adds an isolated SDK signing
test and handler. The 159 Python tests, shell syntax and temporary overlay
path checks passed here. Run bash scripts/test_ai_knowledge_tx.sh on Mac.
Buf generation and tagged Go execution remain pending. No node activation.

## 2026-12-18 — signed transaction test confirmed and receipt query staged

Mac at c8e4b97 reported clean 0/0, 159 Python tests, six tagged Go tests
including message guards and direct signing, full Go tests, AI vet and build
without diagnostics, and verified modules. The shell errors after PASS were
test names entered as commands. The [receipt query](AI_KNOWLEDGE_QUERY_V1.md)
adds three tests to the same script. Python tests, shell syntax and dual
overlay checks passed here. The nine-test Mac run remains pending.
Genesis import/export, app wiring and activation remain open.

## 2026-12-18 — query leaf count conversion

Mac at a95ba41 reported clean 0/0, 159 passing Python tests and successful
ordinary Go checks. Tagged compilation stopped before tests because len(keys)
has type int and the Protobuf field requires uint64. The query now converts
at the response boundary. Snapshot and receipt bytes are unchanged.
159 Python tests passed here. Re-run bash scripts/test_ai_knowledge_tx.sh
on Mac to verify all nine tagged tests before proceeding to genesis work.

## 2026-12-18 — query confirmed and AI genesis candidate staged

Mac at 447f464 reported clean 0/0 and all nine tagged tests passed,
including the three receipt query tests. [AI genesis](AI_KNOWLEDGE_GENESIS_V1.md)
adds five top-level tests and a temporary third Protobuf binding.
159 Python tests, shell syntax and overlay path and conflict checks passed
here. Go compilation and the 14-test tagged Mac run remain pending.
The envelope covers the four implemented maps under a fixed authority.
No app wiring or live genesis modification. Height resets remain unsupported.

## 2026-12-18 — genesis tests confirmed and app harness staged

Mac at d5b5e27 reported clean 0/0, 14 tagged tests with 13 rejection
subtests, 159 Python tests, ordinary Go tests, AI vet and build without
diagnostics and verified modules. The [app harness](AI_APP_INTEGRATION_V1.md)
adds an opt-in SDK module and a temporary app configuration.
159 Python tests, shell syntax and overlay selection passed here.
The Go application run is pending on Mac. Run
`GOMAXPROCS=2 bash scripts/test_ai_knowledge_tx.sh --app`.
No production activation or migration.

## 2026-12-18 — app lifecycle confirmed and governance test staged

Mac at f5ebc53 reported clean 0/0, 14 keeper tests, application lifecycle
and chain/Pyramid compatibility tests passing. Ordinary Go tests passed,
vet and build showed no diagnostics, all modules verified.
[Governance test](AI_GOVERNANCE_TEST_V1.md) adds four in-memory cases
to the existing --app run. Python suite passed here (159 tests), shell
syntax and test selection checked. Go execution is pending on Mac.
No live proposal, production mint, app activation or migration.

## 2026-12-18 — local learning before governance

Governance paused. The prior isolated governance test remains pending.
[Learning Core V1](AI_LEARNING_CORE_V1.md) adds an offline console, explicit
feedback, Word DNA candidate selection, replay and a temporary demo.
174 Python tests passed here. The demo moved from 4 correct, 1 wrong and
1 abstention to 5 correct and 1 abstention after one correction. Replay matched.
Mac dictionary smoke test pending. No changes to Go, consensus or live data.

## 2026-12-18 — guided sense feedback

Mac confirmed cfafb80 at 0/0, 174 tests, demo replay and 11/6/8 candidates
for Liebe, λόγος and שלום. Personal ledger empty. The only overlap for
ὁ λόγος was the article. [Dialog V2](AI_DIALOG_V2.md) separates raw and
filtered hints and adds a temporary practice mode. 183 Python tests passed
here with a synthetic dictionary. Mac dialog check pending. Governance paused.

## 2026-12-18 — local statement graph and numeric feedback

Mac reported 183 tests at b41c95e. The old menu rejected 888 and saved
nothing. [V3](AI_LINKS_V3.md) adds explicit numeric and statement feedback
with a separate local ledger. All 195 Python tests passed here, including
an isolated German dialog with a synthetic dictionary. Demo replay matched.
Real Mac V3 run pending. No node, governance or consensus changes.

## 2026-12-18 — local study queue

Mac confirmed 195 tests at 24fe29d. Two persistent links shared a context
without a saved sense. [Study V4](AI_STUDY_V4.md) groups this into one
question. All 205 Python tests passed here including an isolated CLI test.
Real Mac study confirmation pending. No data migration or chain changes.

## 2026-12-18 — V4 recall confirmed and V5 path research

Mac confirmed 205 tests, one recalled sense, two active links and no missing
sense. [V5](AI_RESEARCH_V5.md) reads local numeric links and records bounded
paired controls. 213 Python tests passed here. Two runs over reconstructed
input matched. Mac research replay pending. No lesson or chain writes.

## 2026-12-18 — V5 replay confirmed and V6 scoped reasoning

Mac confirmed 213 tests and identical V5 reports with 27 zero-hit tests
and no adjusted threshold crossings. [V6](AI_REASONING_V6.md) adds scoped
reference review, one-step inference and explicit local counterchecks.
223 Python tests passed here. Reconstructed ledger heads matched in an
isolated CLI run. Mac V6 test pending. Governance remains paused.

## 2026-12-18 — V6 confirmed and V7 strategy comparison

Mac confirmed 223 tests, one lesson, three active links and a transfer
hypothesis from versions 3 and 2. [V7](AI_IMPROVEMENT_V7.md) compares
two context strategies without promotion. The synthetic run rejected the
candidate for no test gain. 236 Python tests passed here. Mac run pending.
The study plan now distinguishes internal reference IDs from outside sources.

## 2026-12-18 — AI Citizen / Federation / Human Sovereignty

Project owner accepted the 72 AIC citizenship ideas as development direction, open external AI participation under equal qualification and the aggregate 37/63 human sovereignty principle. The detailed implementation parameters remain open. Read [AI Citizen Masterplan](AI_CITIZEN_MASTERPLAN.md), [AIC catalog](AI_CITIZEN_IDEAS_001-072.md) and [production roadmap](AI_CITIZEN_PRODUCTION_ROADMAP.md) before further work. Keep main-only workflow; no changes to Genesis, node homes, keys, supply, consensus, or default AI module activation. V7 Mac confirmation (236 tests expected) still pending unless actual new output provided. CI does not yet execute the Python AI suite, tagged AI app/governance tests or standalone preflight test module. Learning core first: Memory Pyramid, Immune System, Counter-Mind, Curiosity, Dream, Evolution DNA, read-only Watchdog; compare existing functions before implementing. Human-only AI rights decisions; 37% never a CometBFT voting-power cap. Existing governance test remains pending and governance paused. No new operational rights granted by this documentation change.

## 2026-12-18 — AIC-039 Memory Pyramid V1 candidate

New `chain/ai-engine/knowledge/memory_pyramid.py`, `test_memory_pyramid.py`, `ai_core.py memory`. Reuses replay-validated local ledgers, does not persist or promote knowledge. Five layers, explicit conflicts/counterevidence/withdrawal, separate lesson and link heads; insights and DNA verification not yet integrated. Ten synthetic tests added; 246 expected total from prior 236, actual Mac/CI confirmation pending. See [spec](AI_MEMORY_PYRAMID_V1.md). Governance remains paused; no Genesis, consensus, keys or economics changes.

## 2026-12-18 — AIC-039 acceptance and AIC-042 candidate

Mac terminal evidence at a0cce41: 10/10 Memory Pyramid tests, 246/246 total (5.244 s); main synchronized 0/0 and clean. Read-only report: 1 explicit lesson, 3 links, 4 active records, no recorded conflicts, no independently reviewed insights in this view. V7 personal diagnostic need_external_cases, activated=false. GitHub go-ci 50346186055 and repository-checks 50346186820 both success; no private hashes persisted. V7 demo separately still open.

New `knowledge/immune.py`, `test_immune.py`, `ai_core.py immune --demo/--file`. [Spec](AI_KNOWLEDGE_IMMUNE_V1.md). Reuses validation/provenance, catches exact conflicts and revisions; reports quarantine only, no actual write gating. 14 new tests, 260 expected, Mac and CI pending. Governance remains paused.

## 2026-12-18 — AIC-042 acceptance and AIC-041 candidate

Mac terminal at 2b76da4: immune 14/14, full suite 260/260 (5.349s), clean main 0/0. Synthetic immune demo quarantined prospective_conflict/source_unverified with admitted=false, activated=false. Personal memory unchanged (4 records). V7 synthetic demo confirmed: development gain, no held-out test gain, reject_candidate, activated=false; V7 local tests and both diagnostics now confirmed. GitHub repository-checks 50347020223 and go-ci 50347020455 success. No private hashes stored.

New `knowledge/counter_mind.py`, `test_counter_mind.py`, `ai_core.py counter`. [Spec](AI_COUNTER_MIND_V1.md). Separate read-only critique of V6, no independent source authentication or automatic promotion. 12 new tests, 272 expected; Mac/CI pending. Governance paused.

## 2026-12-18 — AIC-041 demo correction (acceptance pending)

Mac evidence at dc49975: 11/12 Counter-Mind tests and 271/272 total passed; one TypeError in synthetic demo because links.edge omitted target_language. repository-checks 50347622409 failed. Personal counter reported two needs_review, zero blocked; memory unchanged (4 records), no promotion/activation; clean main 0/0. Fixed synthetic denial with explicit keyword arguments and strengthened the existing CLI regression assertions. Test count remains 272; full Mac and CI rerun required before AIC-038. No private hashes stored.

## 2026-12-18 — AIC-041 acceptance and AIC-038 candidate

Mac evidence at fa7d0d2: Counter-Mind 12/12, total 272/272 (5.262 s), main clean 0/0. Synthetic demo blocked one conclusion with one counterevidence; personal review two needs_review, zero blocked, activated=false, promoted=false. repository-checks 50348035118 success; go-ci 50348035327 in progress at verification. No private hashes stored. AIC-041 V1 local and Python CI acceptance confirmed.

New `knowledge/curiosity.py`, `test_curiosity.py`, `ai_core.py curiosity`. [Spec](AI_CURIOSITY_V1.md). Priority/budget review queue, no execution or storage. 14 new tests, 286 expected, Mac/CI pending. Governance paused.

## 2026-12-18 — AIC-038 acceptance and AIC-037 candidate

Mac evidence at 730c06b: Curiosity 14/14, total 286/286 (5.270 s), clean main 0/0. Synthetic budget 2 tasks/20 estimated minutes selected from 4; conflict first, inference second. Personal queue 6 tasks/40 estimated minutes: 2 inference reviews, 3 source checks, 1 repetition; no deferred tasks, execution, promotion or activation. Both CI workflows success (repository-checks 50348625401, go-ci 50348625504). Earlier fix fa7d0d2 also both workflows success (50348035118/50348035327). No private hashes stored.

New `knowledge/dream.py`, `test_dream.py`, `ai_core.py dream`. [Spec](AI_DREAM_V1.md). Retrospective lesson/link changes plus current review queue, no writes, new inference rules or promotion. 14 new tests, 300 expected, Mac/CI pending. Governance paused.

## 2026-12-18 — AIC-037 acceptance and AIC-043 candidate

Mac evidence at 3faeee8: Dream 14/14, total 300/300 (5.402 s), main clean 0/0. Synthetic retrospective identified one lesson label revision, one link stance revision and one withdrawal, 5 events/1 active memory. Personal snapshot unchanged: 1 lesson, 3 links, 0 transitions, 6 tasks/40 estimated minutes, no execution/promotion/activation. Memory and Curiosity reports reproduced. repository-checks 50349348309 success; go-ci 50349349114 in progress at verification. No private hashes stored.

New `knowledge/evolution_dna.py`, `test_evolution_dna.py`, `ai_core.py evolution`. [Spec](AI_EVOLUTION_DNA_V1.md). Read-only checkpoint reports, one pinned parent, append-only prefix verification, existing Genome V3 reference (not full local artifact verification). 16 new tests, 316 expected; Mac/CI pending. Governance paused.

## 2026-12-18 — AIC-043 acceptance and AIC-053 candidate

Mac evidence at be408cc: Evolution DNA 16/16, total 316/316 (5.375 s), main clean 0/0. Synthetic generation 2 with one added lesson and link; personal initial checkpoint generation 1, 1 lesson/3 links, 6 review tasks, Genome V3 manifest 26 commitments unchanged. No promotion, execution or authorization; no private hashes stored. Both GitHub workflows success (go-ci 50350176149, repository-checks 50350176171). Dream 3faeee8 also both workflows success (50349348309/50349349114).

New `knowledge/watchdog.py`, `test_watchdog.py`, `ai_core.py watchdog`. [Spec](AI_CONSTITUTIONAL_WATCHDOG_V1.md). Exact 37/63 and strict BFT bounds on declared aggregate weights, unknown not human, human-only rights and declared safeguards. Not a live audit, enforcement or approval. 16 new tests, 332 expected; Mac/CI pending. Governance paused.

## 2026-12-18 — seven AIC V1 packages accepted; integration candidate

Mac evidence at 65827d3: Watchdog 16/16, total 332/332 (5.496 s), main clean 0/0. Synthetic scenario reported six violations, no approval, activation or execution. Reference-only command returned no_scenario_submitted, not a live audit. Both GitHub workflows success (repository-checks 50351123794, go-ci 50351123915). All first seven partial AIC V1 packages now Mac/CI accepted; P1 is not complete. No private hashes stored.

New `knowledge/integration.py`, `test_integration.py`, `ai_core.py integrate`. [Spec](AI_AIC_INTEGRATION_V1.md). Five shared snapshot reports plus optional Immune and Watchdog. Cross-binding and no-authority checks. 12 tests added, 344 expected; actual Mac/CI pending. Remaining P0 and P1 gates open.

## 2026-12-18 — Integration accepted; P0 CI extension candidate

Mac evidence at 19b106a: integration 12/12, total 344/344 (5.415 s), clean main 0/0. Synthetic demo: all seven components evaluated, 14/14 bindings, quarantine recommendation and two declared constitutional violations; personal report: five evaluated, two explicitly skipped, 12/12 bindings, four active memories, two inferences requiring review, six tasks/40 estimated minutes. No execution, promotion, approval or activation. Both CI workflows success (repository-checks 50351832174, go-ci 50351832221). No private hashes stored.

[CI gates](AI_P0_CI_GATES.md): added root preflight unit and full artifact checks, isolated tagged Go AI --app, staged read-only Pyramid query protobuf comparison. 344 AI tests unchanged. New checks pending Mac/CI acceptance. No production governance activation. Remaining node-level and full protobuf reproducibility gates open.

## Abnahme auf macOS und offener Linux-Befund — 18.12.2026

Nachweis für `d040853` laut Terminalausgabe: 6/6 Preflight-Tests, Offline-Produktionsprofil PASS (1.000 Reihen, 1.000.000 Slots, 999.999 gespeicherte fraktionale Ziffern je Konstante), Root `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`, Merkle weiterhin DRAFT_NOT_FROZEN. Beide Pyramid-Query-Dateien lokal byteidentisch, 14 Go-Keeper- und 3 App-Haupttests einschließlich Governance-Untertests bestanden; 344/344 Python-AI-Tests (5.274 s); main 0/0, sauber.

GitHub: [repository-checks](https://github.com/Xpective/inpinity-pyramid/actions/runs/50354698357) erfolgreich. [go-ci](https://github.com/Xpective/inpinity-pyramid/actions/runs/50354698318) fehlgeschlagen: regulärer Build/Test/Vet erfolgreich, isolierter Job 155340835272 scheiterte beim Vergleich von query.pb.go unter Go 1.26.11 linux/amd64. Der nachfolgende AI-Test wurde übersprungen; Checkout blieb sauber. Die genaue Differenz ist aus diesem Log nicht erkennbar. Eine Go-Versions- oder Plattformursache ist noch nicht nachgewiesen. Die lokale Toolchain war in der früheren Dokumentation Go 1.27.4 darwin/amd64; diese Terminalausgabe nennt keine aktuelle Version.

Diagnostik-Änderung: --check meldet Go-Version, OS/Architektur und Unified Diff für jede abweichende der beiden Dateien, behält Fehlerstatus und verändert nichts. Der isolierte AI-Test läuft auch nach einem fehlgeschlagenen Protobuf-Schritt, sofern dieser gestartet wurde und der Job nicht abgebrochen ist. Fehler werden nicht als Erfolg gewertet. Keine Änderung an generierten Dateien, Go-Abhängigkeiten, Genesis oder App-Wiring. Erneute CI-Abnahme erforderlich. Lokal zusätzlich mit GOTOOLCHAIN=go1.26.11 prüfen, um den Versionsfaktor einzugrenzen; keine Toolchain-Änderung am Projekt.

Gezielter Statusabgleich: PROJECT_STATUS_2026-12-18.md, CHAIN_MODULE_INVENTORY, PROTOCOL_ROADMAP, README, Traceability 8/32. Nächster Schritt: tatsächliche Linux-Diff prüfen, keine automatische Protobuf-Ersetzung; erst nach CI-Abnahme AIC-040. Governance bleibt pausiert.

## Go-Generator-Pin und verifizierte Descriptor-Differenz — 18.12.2026

Nachweis bei 67e401b: macOS amd64 mit Go 1.27.4 reproduzierte beide Dateien; Go 1.26.11 auf demselben Mac und Linux amd64 in CI erzeugte exakt dieselbe Abweichung ausschließlich im gzip-Descriptor von query.pb.go (523 -> 526 Bytes). query.pb.gw.go war in allen Fällen byteidentisch. Die aus dem bisherigen Git-Blob und dem beobachteten Diff rekonstruierten gzip-Streams wurden unabhängig mit Python dekomprimiert: beide ergeben dieselben 1.057 Bytes, SHA-256 8e3054cec357e1eb450eaa12cec21e9c5f8c98918abf46432df16f94a503454a. Keine Schema-, Feld-, RPC- oder Genesis-Änderung.

CI bei 67e401b: repository-checks 50355750752 erfolgreich; go-ci 50355750632 weiterhin rot wegen Bytevergleich, regulärer Go-Job erfolgreich; isolierter AI-Schritt in Job 155344495855 erfolgreich (14 Keeper-/3 App-Haupttests einschließlich Governance-Untertests). Checkout unverändert. AI-CI-Gate damit für diesen Stand nachgewiesen, keine produktive Governance-Aktivierung.

Entscheidung für diesen Generator: scripts/proto_gen.sh setzt GOTOOLCHAIN explizit auf go1.26.11 (wie chain/go.mod), überprüft GOVERSION und vererbt den Pin an Buf und dessen lokale Go-Plugins. Buf bleibt v1.50.0; Plugin-Versionen unverändert. Host-Go und go.mod bleiben unverändert. Der Pin gilt auch bei expliziter Regeneration; externe GOTOOLCHAIN-Werte werden für dieses Skript bewusst überschrieben. Versionserhöhung künftig als gezielte Toolchain-Änderung mit neuem Vergleich.

query.pb.go übernimmt ausschließlich die zwei Zeilen aus dem übereinstimmenden Mac-/Linux-Generator-Diff. Kein manuelles Ändern der dekomprimierten Protobuf-Daten. --check bleibt strikt bytegenau, ohne Installation. Neue Mac-/CI-Abnahme erforderlich. Kein Nachweis vollständiger Protobuf- oder Binary-Reproduzierbarkeit.

Nächster Schritt: erneute Abnahme des gepinnten Query-Generators und CI, danach AIC-040. Kein produktiver AI-Governance-Start.

## 2026-12-18 — pinned generator accepted; AIC-040 candidate

Mac evidence at 517d9af: pinned Go 1.26.11 darwin/amd64 reproduces both Pyramid Query files byte-for-byte; host remains Go 1.27.4. Regular Go tests, module verification, isolated 14 keeper and 3 app main tests passed; no vet/build errors reported. Python AI 344/344 (5.265 s), main clean 0/0. Both GitHub workflows success: repository-checks 50357104108, go-ci 50357103544. Recently added CI gates accepted, not full P0 completion. No production governance activation or private hashes stored.

New `knowledge/triangulation.py`, `test_triangulation.py`, `ai_core.py truth`. [Spec](AI_TRUTH_TRIANGULATION_V1.md). Existing V6 and Counter-Mind, scoped source distinctions, no truth promotion or external verification. 16 tests, 360 expected, Mac/CI pending. Governance paused.

## V6 premise-identity regression and correction — 2026-12-18

Local evidence at 0fe3285: Truth Triangulation 12/16 passed, total 356/360 passed (four failures); personal report has one internal_review_only, one hypothesis_only and zero verified truths. Existing integration report reproduced (five evaluated components, twelve bindings, no writes or authority). Main clean 0/0. GitHub repository-checks 50358037163 failed; go-ci 50358037122 succeeded. AIC-040 is not accepted. No private commitments stored here.

Root cause in the existing reasoning.build loop: the outer identity fixes its value, but for instance_of/refers_to the inner loop iterated all supported identities with the same subject/predicate/sentence. The second hop used the outer value while the first premise could be another relation. This incorrectly merged the direct conclusion into its own premises, falsely attributed direct support to premise sources and could also borrow support for a denial-only relation. This is a real V6 defect, not merely a Truth Triangulation test expectation problem.

Fix the producer by iterating only rows of the exact outer identity. Retain the by_subject index for the second hop, existing rule/claim IDs, active support/denial checks, same-scope rules and conservative merging of genuine alternative derivations. No ledger rewrite, no changes to truth-promotion policy. Existing four failing test assertions retained; strengthen direct-support regression in Truth and Counter-Mind. Five new V6 tests cover separation of direct conclusion, multiple class targets, denial-only target, multiple reference targets and legitimate alternative paths with multiple source records. Reports derived from affected histories may change their digest; old reports are historical and not silently reinterpreted. The existing V6 alternative-path union is still conservative, not full proof search. Mac and CI acceptance pending: 15 V6 tests, 16 Truth tests, 12 Counter-Mind tests and 365 total expected. Continue to independent evidence protocol only after actual acceptance.

## 2026-12-18 — AIC-040 accepted; Holdout V1 candidate

Mac evidence at 73ea499: V6 15/15, Counter-Mind 12/12, Truth 16/16, total 365/365 (5.483 s), clean main 0/0. Demo blocked/hypothesis/external review one each, zero verified truths; exact two premise groups for direct evidence. Personal report unchanged: one internal review and one hypothesis, integration digest reproduced, six review tasks. Both CI workflows success (repository-checks 50358935142, go-ci 50358935133). AIC-040 partial V1 accepted, no private hashes stored.

New `knowledge/holdout.py`, `test_holdout.py`, `ai_core.py holdout`. [Spec](AI_HOLDOUT_PROTOCOL_V1.md). Two-stage read-only prediction and grading, precommitted pins, no claimed independence or competence. 17 new tests, 382 expected; Mac/CI pending. External exam still required. Governance paused.

## 2026-12-18 — Holdout accepted; examiner preparation candidate

Mac evidence at bfe2928: 17/17 Holdout tests, 382/382 full AI suite (5.652 s), clean main 0/0. Synthetic counts: 1 correct answer, 0 wrong, 2 missed, 1 correct abstention. Personal status awaiting_external_exam, no competence attestation. Both CI workflows success (repository-checks 50360470828, go-ci 50360470368). Holdout V1 accepted, not an actual independent exam. No private hashes stored.

New `knowledge/examiner.py`, `test_examiner.py`, `ai_core.py examiner`; shared answer-key validator in holdout.py supports optional nonce (required in examiner preflight). [Spec](AI_EXAMINER_PREFLIGHT_V1.md). 12 tests added, 394 expected; Mac/CI pending. Independent exam not obtained. No rights or production activation.

## 2026-12-18 — Examiner accepted; Skill Tree candidate

Mac evidence at 33f09a5: Holdout 17/17, Examiner 12/12, total 394/394 (5.658 s), clean main 0/0. Nonce-bound synthetic preflight and grade: 1 correct answer, 0 wrong, 2 missed, 1 correct abstention. Personal status awaiting_external_exam, no competence attestation. Both CI workflows success (repository-checks 50361764111, go-ci 50361764053). Examiner V1 accepted, no real independent exam yet. No private hashes stored.

New `knowledge/skill_tree.py`, `test_skill_tree.py`, `ai_core.py skills`; [spec](AI_SKILL_TREE_V1.md). Read-only 21-node proposed catalog and 33 language scopes, single pinned preflight/grade pair, counts and checkpoint binding. No verified or unlocked skill, no actual independent evidence. 16 new tests, 410 expected; acceptance pending. Governance paused.

## 2026-12-18 — Skill Tree CI/report accepted; Specialization candidate

Mac output at 9e87790 confirms synthetic skill report (7 tracks, 21 nodes, 33 language/task scopes, 2 scopes with synthetic evidence, 0 verified/unlocked), personal report (0 evidence, 0 verified/unlocked), clean main 0/0. Local unittest summaries were not included and are not claimed. Both CI workflows succeeded: repository-checks 50373972673, go-ci 50373972676. AI job 155407925697 logs independently confirm 16/16 Skill Tree tests, 410/410 total (3.797 s). AIC-047 V1 CI/report acceptance, full local test summary still to confirm. No real competence attestation; no private hashes stored.

New `knowledge/specialization.py`, `test_specialization.py`, `ai_core.py specialize`. [Spec](AI_SPECIALIZATION_V1.md). Read-only profiles based on existing Skill Tree; optional track/language filter; no credentials or agent execution. 16 tests added, 426 expected, acceptance pending. Next actual independent pilot and assessment development, licenses and recovery. Governance paused.

## 2026-12-18 — Specialization local/Python accepted; actual practice candidate

Mac evidence at d032c7c: Skill Tree regression 16/16, Specialization 16/16, full AI suite 426/426 (5.810 s), clean main 0/0. Synthetic profiles 7/21/33 with two scopes of evidence; personal profiles 7/21/33 with zero evidence; German filter 1 track, 3 skills, 3 scopes. Zero verified skills and qualified specializations. Full local AIC-047 regression now confirmed. repository-checks 50377562830 succeeded. go-ci 50377562742 regular Go build/test/vet succeeded; isolated job 155420587677 failed at checkout (connection to github.com:443). Retried failed jobs (attempt 2); isolated job 155424025353 again failed at checkout (connection/HTTP 503), no tagged tests or protobuf check executed for this revision. Do not mark entire CI green. Previous full CI accepted at 9e87790. AIC-044 local/Python acceptance; isolated CI remains open. No private hashes stored.

New `knowledge/practice.py`, `test_practice.py`, `datasets/practice_de_v1.json`, `ai_core.py practice`. [Spec](AI_DICTIONARY_PRACTICE_V1.md). Preview then explicitly pinned individual dialog review, no automatic learning or novel writer. 18 tests added, 444 expected; Mac/CI pending. Real dictionary availability and personal training preview unknown. Next controlled reviewed learning and independent exam, backup/restore. Governance paused.

## Local and CI acceptance — 2026-12-18

Mac evidence at b0a8bb0: Practice 18/18, full AI suite 444/444 (5.897 s), clean main 0/0. Synthetic temporary demo learned two explicit contexts and transferred expected labels in two new sentences. Personal read-only plan: 12/12 ready_for_review, zero already_labeled, zero lesson_conflict, zero no_candidates, all prediction reasons unknown. Candidate counts per word (two contexts each): Bank 6, Schloss 6, Leiter 3, Flügel 7, Birne 3, Maus 5. Personal lesson version remains 1; no new personal lesson has yet been confirmed. Both CI workflows succeeded at this exact revision: repository-checks 50379226223, go-ci 50379226153. The previously blocked isolated Go CI gate has now passed on this newer revision; do not retroactively mark the failed older run successful. No private commitments stored here. Dictionary Practice V1 technical and real lookup acceptance complete; actual human-reviewed learning and independent competence evaluation remain open.

Next operational step: first human-confirmed dictionary practice lesson, then replan and verify the learned stable sense ID. No additional code required for the initial round. Preserve private ledger and do not commit personal reports or pins. Independent examiner and recovery remain open.

## 2026-12-18 — German practice and contrast diagnostics

Mac logs show 12 practice contexts reviewed, five revisions and 13 active
lesson contexts without conflicts. The harder German probe gave 3 correct,
6 wrong and 9 abstentions under the intended readings. [Contrast V1](AI_CONTRAST_DE_V1.md)
adds a read-only comparison. 456 Python tests passed in the development
workspace including 12 new tests. Personal comparison and independent evaluation
remain open. No private pins, policy activation or governance changes.

## 2026-12-18 — Contrast V1 confirmed and learned contrast V2

Mac at 2719224 passed 456 tests and reproduced V1 baseline 3/6/9 and
candidate 12/0/6 (correct/wrong/abstained) on known development cases.
[Learned contrast](AI_LEARNED_CONTRAST_V2.md) derives scoped cues from
active lessons and adds an optional second practice packet. Development
suite passed 468 tests. Personal V2 and independent evaluation pending.
No private identifiers, automatic training or consensus changes.

## 2026-12-18 — V2 practice completed and V3 dictionary probes

Mac at 5763102 passed 468 tests. After the second practice packet all six
target words had repeated cues for both meanings. Three probes agreed with
the baseline. [V3](AI_SEMANTIC_CONTRAST_V3.md) adds opt-in dictionary
hypotheses. Development suite passed 481 tests with synthetic V3 fixtures.
Local dictionary coverage and independent evaluation remain open.

## 2026-12-18 — V3 Mac results and V4 English pivot

The Mac passed 481 tests at 8c7e95e. Two plural probes produced V3
hypotheses. The eagle probes lacked a direct path, including the concert
hall distractor. [V4](AI_PIVOT_CONTRAST_V4.md) adds an opt-in English noun
comparison. All 491 development tests passed. Local English coverage and
independent evaluation remain open. No reimport or policy activation.

## 2026-12-18 — V4 Mac observations and V5 comparison

Mac at 6719204 passed 491 tests. Twelve development probes produced
three English hyponym hypotheses, two retained morphological hypotheses,
one conflict and six missing paths. [V5](AI_EXPANDED_CONTRAST_V5.md)
compares expanded gloss rules against V4 on these same probes.
Development suite passed 499 tests. V5 Mac coverage remains unverified.

## 2026-12-18 — V5 Mac comparison and V6 positional review

The Mac passed 499 tests at 92fa6ee. V5 added one shared-gloss suggestion
on twelve known probes, with none lost or changed. [V6](AI_ROLE_CONTRAST_V6.md)
compares focus positions around verbs. Its optional practice packet requires
individual confirmation. Development tests passed 507 cases. Personal
dictionary coverage and independent evaluation remain open.

## 2026-12-18 — V6 Mac observations and V7 case diagnostics

Mac passed 507 tests at a659f8e. Four confirmed lessons supported the
cat query via two hunting examples. The reversal lacked positional support.
The graphic designer and negative determiner probes were unsupported.
[V7](AI_SYNTAX_CONTRAST_V7.md) separates dictionary coverage, negation
markers and article-based case readings. Development tests passed 516 cases.
Local diagnostics and independent evaluation remain open.

## 2026-12-18 — V7 Mac diagnostics and V8 review questions

The Mac passed 516 tests at 66b7563. The local German lookup lacked Grafiker.
The four practice sentences passed dictionary checks. Two allowed both
case assignments. [V8](AI_SYNTAX_QUESTIONS_V8.md) optionally adds local
questions to the Curiosity queue. Development suite passed 524 tests.
No automatic answers, dictionary patches or activation.

## 2026-12-18 — V8 Mac results and local syntax reviews

Mac passed 524 tests at 32d89bf. Seven syntax candidates added to 34
ordinary candidates yielded 41 in the optional queue. Integration still
uses the ordinary queue. [V9](AI_SYNTAX_REVIEW_V9.md) records explicitly
confirmed local annotations and compares conditional syntax readings.
Development suite passed 535 tests. Mac replay remains open.

## 2026-12-19 — Conditional syntax questions

Mac passed 535 tests at 02ebcce. One local V9 review produced a conditional
case reading and left lesson version 34 unchanged. [V10](AI_REVIEWED_SYNTAX_V10.md)
reuses a matching reviewed word class on request. Numeric answer errors
now prompt again. Development suite passed 545 tests. Mac replay pending.

## 2026-12-19 — Automatic local review lookup

Mac passed 545 tests at 5c5c603. All three explicit replays identified
Grafiker as subject and Maus as object. The meaning question remained open.
[V11](AI_REVIEW_SEARCH_V11.md) locates reproducible reviews automatically
on request. Development suite passed 554 tests. Mac validation pending.

## 2026-12-19 — Conditional role and sense comparison

Mac passed 554 tests at 6bd3c4d. V11 found the reviewed probe for both
word orders and preserved the negation question. [V12](AI_ROLE_MEANING_V12.md)
compares V11 readings with active lessons in a separate diagnostic.
Development suite passed 566 tests. Mac dictionary validation pending.

## 2026-12-19 — Role sensitivity checks

Mac passed 566 tests at d7f97d7. Eight proposals in twelve development
cases all relied on two partners including one unambiguous partner.
[V13](AI_ROLE_CHECK_V13.md) checks those counts and optional contextual
cues. Development suite passed 577 tests. Mac validation pending.

## 2026-12-19 — Contrastive context questions

Mac passed 577 tests at 5dfb6f5. Twelve development runs with repeated
sentences yielded ten V12 and four V13 suggestions. All four used
supplied cues. [V14](AI_ROLE_QUESTIONS_V14.md) retrieves contrasting
examples to ask about missing context. Development suite passed 587
tests. Local Mac validation pending.

## 2026-12-19 — Local role answers

Mac passed 587 tests at 0b0efb3. Ten questions appeared in eleven probes.
[V15](AI_ROLE_REVIEW_V15.md) adds an interactive local answer history
and requests a role example when partner evidence is insufficient.
Development suite passed 600 tests. Mac validation pending.

## 2026-12-19 — Comparing selected role answers

Mac passed 600 tests at d34b3e5 and replayed one recorded cue.
[V16](AI_ROLE_COMPARE_V16.md) compares selected local previews and reports
shared evidence, missing support and conflicts. The development suite
passed 611 tests. Mac validation pending.

## 2026-12-19 — Paired German role evaluation

Mac passed 611 tests at 20bc864. Two partners reused two cue contexts
under one reviewer name. [V17](AI_ROLE_HOLDOUT_V17.md) adds paired V12
and V13 predictions and separate grading. Development suite passed 623
tests. Mac validation and independently authored cases remain pending.

## 2026-12-19 — Local examiner workflow

Mac passed 623 tests at 58f3eda. In eight ungraded demo cases V12 made
five proposals and V13 withheld all five. [V18](AI_ROLE_EXAM_V18.md)
prepares private cases and runs V17 prediction and grading separately.
Development suite passed 633 tests. Mac validation remains pending.

## 2026-12-19 — Read-only role diagnostics

The Mac completed V18 grading on twelve AI-assisted development cases.
Seven correct answers were withheld and zero errors avoided. Independent
validation remains open. [V19](AI_ROLE_ANALYSIS_V19.md) groups replayed
outcomes by reason. Development suite passed 641 tests. Mac run pending.

## 2026-12-19 — Budgeted role practice planning

Mac passed 641 tests and reproduced the V19 analysis. [V20](AI_ROLE_PLAN_V20.md)
schedules manual follow-up exercises from verified findings and preserves
successful cases as controls. Development suite passed 651 tests.
Mac validation pending.

## 2026-12-19 — Unlabeled role exercises

Mac passed 651 tests and confirmed the 35 and 25 minute plans.
[V21](AI_ROLE_EXERCISES_V21.md) previews dictionary-checked templates
and optionally exports an unlabeled practice packet. Development suite
passed 661 tests. Local dictionary coverage remains to be checked.

## 2026-12-19 — Exercise review prompts

Mac passed 661 tests and exported eleven unlabeled exercises with no
missing groups. [V22](AI_ROLE_PLAUSIBILITY_V22.md) compares the saved
packet with replay and flags context, polarity and role reversal checks.
Development suite passed 671 tests. Mac validation pending.

## 2026-12-19 — Dictionary and graph review

Mac passed 671 tests and reproduced eleven V22 review cases.
[V23](AI_ROLE_RELATIONS_V23.md) lists sense-specific lexical candidates
and checks directional local assertions. Development suite passed 681
tests. Mac dictionary and graph coverage pending.

## 2026-12-19 — Evidence gaps

Mac passed 681 tests with 19 visible noun senses and no exact local
claims for eleven V23 exercises. [V24](AI_ROLE_GAPS_V24.md) adds a
read-only gap report. Development suite passed 696 tests including
the contextual questions changes. Mac replay pending.

## 2026-12-19 — English noun probes

Mac passed 696 tests with V24 reporting 19 senses without hypernyms,
nine without synonyms and eleven missing exact claims. [V25](AI_ROLE_PIVOTS_V25.md)
adds read-only English candidate search. Development suite passed 706
tests. Local dictionary coverage on Mac remains to be measured.

## 2026-12-19 — Sense comparison

Mac V25 reported 21 probes, 19 noun hits and seven terms with links.
[V26](AI_ROLE_ALIGNMENT_V26.md) groups repeated visible evidence and
flags exact qualifier overlaps for review. Development suite passed
716 tests. Mac replay pending.

## 2026-12-19 — English definition review

Mac passed 716 tests and returned one V26 overlap for animal.
[V27](AI_ROLE_DEFINITIONS_V27.md) examines definition openings,
including unlinked senses. Development suite passed 726 tests.
Mac dictionary coverage pending.

## 2026-12-19 — Two-step English candidate paths

The Mac V27 excerpt exposed adjective fragments at commas.
[V28](AI_ROLE_PATHS_V28.md) checks English nouns and limits follow-up
lookups to a single additional step. Development suite passed 736 tests.
Mac path coverage pending.

## 2026-12-19 — Compare candidate routes

Mac V28 showed three routes to animal and distinct lepton entries.
[V29](AI_ROLE_CONVERGENCE_V29.md) compares visible endpoints, collapses
duplicate routes and flags alternatives. Development suite passed 746
tests. Full Mac comparison pending.

## 2026-12-19 — Intermediate definition overlap

Mac V29 showed distinct coin and particle readings for lepton.
[V30](AI_ROLE_CONTINUITY_V30.md) flags exclusive lexical cues and
incomplete evidence. Development suite passed 756 tests. Mac replay pending.

## 2026-12-19 — Additional review pass

Mac V30 showed a truncated imago context and a lepton negation flag.
[V31](AI_ROLE_DEEPEN_V31.md) reports marker locations and before/after
statuses. Development suite passed 766 tests. Mac replay pending.

## V32 — review changes
Run role-exam gain with the V31 packet, prediction pin and both budgets.
Check the deepen_sha256 against the equivalent V31 replay. Inspect lost
and shifted cues and newly competing readings before interpreting a status
change. See AI_ROLE_GAIN_V32.md. No activation or database migration.

## V33 — combined Curiosity queue
Use role-exam prioritize with the V32 settings and separate queue limits.
Compare gain_sha256 with V32. Inspect deferred_before_gain separately from
combined deferred_count. The opt-in report is local and read-only.
See AI_ROLE_PRIORITY_V33.md.

## V34 — local phrase review
Run role-exam phrases with all three V33 budgets. Check priority_sha256
and inspect cross_reading, noun_entries, skipped and truncated together.
No import or memory change is required. See AI_ROLE_PHRASES_V34.md.

## V35 — phrase and component review
Run role-exam composition with V34 budgets. Compare phrases_sha256
and inspect missing component readings, limits and markers before using
any visible overlap. See AI_ROLE_COMPOSITION_V35.md.

## V36 — private negation trial
Use role-exam prepare, predict and grade with --transfer and a fresh ID.
Keep the prediction pin. Inspect new wrong answers and regressions before
interpreting gains. See AI_ROLE_TRANSFER_V36.md. No production activation.

## V36 synthetic batch
Run python -B maus02.py from chain/ai-engine to prepare and grade 15
synthetic cases without prompts. Keep manual exams under separate IDs.
See AI_ROLE_TRANSFER_V36.md for storage and replay behavior.

## Lokaler Lerndialog nach 2e88d20

Siehe [AI_WORD_COACH_V1](AI_WORD_COACH_V1.md). Der Explorer nutzt den
bestehenden Sinnkatalog, Wort-DNA und ein separates persönliches Lernprotokoll.
Offen bleiben der Test mit den privaten Bänden, ein unabhängiger Transfervergleich
sowie die fachliche Quellenprüfung. Bestehende Node-Homes bleiben unverändert.

## KI-Studio und Bildwerkstatt

[Modulabgleich, Katalogzuordnung, Pixelkodierung und Browserprüfung](AI_STUDIO_V1.md). Persönliche Lektionen, Forschungsprüfung und simulierte Vergütung bleiben getrennt.

## 20.12.2026 · Lokale Prüfung im Lerndialog

Basis db0ae24. [Katalog, Quellen und Befehle](AI_WORKERS_AND_PROJECTS.md). AIC-038/041/044/047, Vorarbeit zu AIC-027. Im Verzeichnis `chain/ai-engine` prüfen `python3 -B -m unittest test_coach_workers test_reading_library` den Kontextvergleich, den Projektbericht und den simulierten Import. Gesamtlauf im Entwicklungsarbeitsbereich mit 1.029 KI-Tests und 71 Explorer-Tests bestanden. `chain/explorer/studio_browser_check.py` lief in Chromium mit simulierten Stimmen. Hörtest und echter Abruf des neuen Themenpakets auf dem Mac stehen aus. Keine Go-Änderung, keine Chain-Freigabe. Nächster Nachweis ist der Transfer auf zurückgehaltene Formulierungen.
