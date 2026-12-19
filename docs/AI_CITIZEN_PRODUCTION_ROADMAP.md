# AI Citizen Production Roadmap

[20 Lernideen und vier übergreifende Vorschläge](AI_LEARNING_EPOCHS.md) · Ziel ist messbarer Lernfortschritt bei erhaltenem Vorwissen und weniger falschen Antworten. Der 12-Block-Takt ist als Berichtsintervall vorgeschlagen. Die bestehende Freigaberegel bleibt unverändert.

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen) — Zehn lokale V1-Teilabnahmen sind im [AIC-Katalog](AI_CITIZEN_IDEAS_001-072.md) markiert. Zu den ersten sieben kamen 040, 047 und 044. Die Freigaben für Identität, Geld, Föderation und Konsens bleiben getrennt.

Stand 2026-12-18. Verbindliche Vorgehensweise ab Commit dieses Dokuments; bestehende Protokoll-Gates bleiben unverändert. Alle neuen Funktionen zunächst Vorschläge, keine unreviewte Produktion. User arbeitet ausschließlich auf main; lokale Kopie ~/Desktop/inpinity-pyramid-main, Quellcode unter chain/, docs und scripts in vorhandenen Pfaden. Vor Änderung remote HEAD/permissions prüfen, git pull --ff-only origin main, Diff klein halten, Tests beobachtbar dokumentieren, gezielt committen, push main, 0/0 und clean bestätigen. Keine weiteren Branches, Force-Pushes, Node-Homes, Secrets oder lokalen AI-Daten in Git.

## P0 — Konsolidieren (unmittelbar)

- [x] V7 Mac-Abnahme: 236 Tests laut isolierter Übergabe erwartet, improve und improve --demo, tatsächliche Ausgabe dokumentieren. Keine persönlichen Daten neu importieren. Governance bleibt bis Abschluss der Lernkern-Priorität pausiert; isolierten Governance-Test als offenen Nachweis erhalten.
- [x] Python AI suite in Root-CI (seit a0cce41; 332 Tests bei 65827d3 bestätigt).
- [x] Production Preflight lokal und Root-CI bestätigt bei d040853.
- [x] Tagged Go AI --app lokal und CI bestätigt (67e401b, isolierter Schritt erfolgreich).
- [x] Pyramid Query-Generator Go 1.26.11: beide Dateien bytegenau auf Mac und Linux bestätigt (517d9af). [CI gates](AI_P0_CI_GATES.md). Vollständige Protobuf-Reproduzierbarkeit bleibt offen.
- [x] Gezielter [Statusabgleich 18.12.](PROJECT_STATUS_2026-12-18.md): Digits, gRPC-In-Memory, audit, identity, preflight, rarity und Lifecycle-Wiring. Keine vollständige Katalogprüfung. Branch fix/genesis-canonical-digits nicht blind mergen.
- [ ] AIC-001–072 einzeln gegen bestehende 391 und AI-Masterplan prüfen; frühere 34 Lebendigkeit-/Infrastrukturideen im Original wiederfinden. Keine erfundenen IDs/Inhalte.
- [ ] Bestehende Genesis- und Sicherheits-Gates nicht überspringen: Node-Level Export/Import, 100 Blöcke, Restart/Restore, unabhängiger Multi-Node AppHash, direkte Live-gRPC/REST, Proto-Reproduzierbarkeit.

## P1 — Lernkern zuerst, rein lokal

Reihenfolge: Memory Pyramid (039), Knowledge Immune System (042), Counter-Mind (041), Curiosity (038), Dream (037), Evolution DNA (043), Constitutional Watchdog (053, nur read-only). Vor jedem Paket bestehende Implementierung und A/B/C/M/K/L/P/D/E/S prüfen und wiederverwenden; kleine Fixtures, Tests, Replay, Grenzen, keine eigenmächtige Modellaktivierung. Danach Truth Triangulation, Skill Tree, Fachkompetenzen, unabhängige Holdouts, Sprachprüfung, Lizenzen und Backup/Restore. Forschung/Reflexion nur in genehmigtem Aufgabenumfang und Budget. Keine neuen Netzwerk-/Schreib-/Signer-Rechte für AI.

## P2 — Identität und überprüfbare Reife (Sandbox)

DID/Record/Passport, Memory Continuity, Rechteversionierung, Proof of Wisdom und jährlicher Review zunächst lokal simulieren. Kein echtes Geld, keine reale Rechteausweitung, keine Signierschlüssel. DEC-024/027/030, Quoten und unabhängige Audits spezifizieren. Unveränderliche Geburtsreferenz, Versionen, kontrollierte Recovery, Widerruf, keine Replikation ohne menschliche Genehmigung. V3 Registry ist fest gepinnt/erste Receipt; Versionierung getrennt entwickeln, keine Rückwirkung auf Genesis.

## P3 — Föderation in Sandbox

Externe synthetische AI-Identitäten, gemeinsame Forschung, Wissensangebot, Quarantäne, unabhängige Reviewer, Anti-Sybil/Kollusion und Datenschutz prüfen. Gleichberechtigung, menschliche Autorisierung, kein automatisches Recht, kein echter Datenaustausch vor Review. AIC-061–072. Festlegen, welche Kontrollrechte tatsächlich messbar sind und wie menschliche Identität datenschutzfreundlich geprüft wird.

## P4 — Governance, Rechte, Verfassung (spätere getrennte Abnahme)

DEC-028/029/031; drei Governance-Ebenen, menschliche Exklusiventscheidungen über AI-Rechte, 37/63 aggregiert, Quorum/Timelock/Appeal, Snapshot, Ausführung, Revocation, Proxy/Delegation/verbundene Parteien. Testfälle 0/37/38 %, fehlendes Menschenquorum, AI-Selbstermächtigung, unbekannte Kontrolle, Race, Replay, Freeze/Restore, Migration. Keine alleinige Entscheidung durch AI, keine unbefugte Änderung von Caps. On-chain Aktivierung erfordert explizite menschliche Freigabe und geprüfte Migration; keine automatische AI-Integration.

## P5 — Wirtschaft und Validatoren (nach Blockchain-Gates)

DEC-008/025/026, native uinpi, Supply, Treasury und alle Spending-Pfade. Standard-Staking-/Mint-/Gov-Integration prüfen. Multi-Validator-Tests mit Ausfällen und korrelierten AI-Betreibern, konsenssicherer Cap strikt <1/3, keine freien Modell-Konsenssignaturen. 37 % niemals Konsens-Cap. Zunächst nur Testnetz, kein realer Wert. Öffentliches Netz erst nach unabhängiger Sicherheitsprüfung, veröffentlichten Artefakten und menschlicher Freigabe.

## Dauerhafte Abschlussregel

Jeder Arbeitsschritt nennt Idee/DEC, Codepfade, Tests, Beobachtung, Restarbeiten und Freigabestatus. Markdown-Dokumentation und Handover nach jedem Milestone aktualisieren. Kein Konsenscode aus einem unbestätigten Vorschlag. Das off-chain Lernen kann parallel zur Chain-Stabilisierung fortgeführt werden, ohne deren Sicherheits-Gates zu umgehen.

## P1 candidate 2026-12-18 — AIC-039

[Memory Pyramid V1](AI_MEMORY_PYRAMID_V1.md) adds a read-only five-layer inventory of existing lesson/link ledgers. It is partial: raw corpus, independent insight review and genome validation are not implemented in this view. Ten synthetic tests added; local/CI acceptance pending. P0 V7 Mac gate remains open. Next P1 candidate after acceptance: AIC-042, reuse existing evidence and provenance.

## P1 progress — AIC-039 accepted locally; AIC-042 candidate

Mac terminal evidence at a0cce41: 10/10 Memory Pyramid tests, 246/246 total (5.244 s); main synchronized 0/0 and clean. Read-only report: 1 explicit lesson, 3 links, 4 active records, no recorded conflicts, no independently reviewed insights in this view. V7 personal diagnostic need_external_cases, activated=false. GitHub go-ci 50346186055 and repository-checks 50346186820 both success; no private hashes persisted. V7 demo separately still open.

[Knowledge Immune V1](AI_KNOWLEDGE_IMMUNE_V1.md) adds read-only candidate preflight, not persistent quarantine or enforcement. 14 tests added, expected total 260; actual acceptance pending. After acceptance, AIC-041 Counter-Mind; do not activate any rights or write gate without review.

## P1 progress — AIC-042 accepted; AIC-041 candidate

Mac terminal at 2b76da4: immune 14/14, full suite 260/260 (5.349s), clean main 0/0. Synthetic immune demo quarantined prospective_conflict/source_unverified with admitted=false, activated=false. Personal memory unchanged (4 records). V7 synthetic demo confirmed: development gain, no held-out test gain, reject_candidate, activated=false; V7 local tests and both diagnostics now confirmed. GitHub repository-checks 50347020223 and go-ci 50347020455 success. No private hashes stored.

[Counter-Mind V1](AI_COUNTER_MIND_V1.md) reviews V6 hypotheses without promotion. 12 tests added, 272 expected, pending acceptance. Next AIC-038. P0 V7 Mac confirmation complete; other P0 gates remain open.

## 2026-12-18 — AIC-041 demo correction (acceptance pending)

Mac evidence at dc49975: 11/12 Counter-Mind tests and 271/272 total passed; one TypeError in synthetic demo because links.edge omitted target_language. repository-checks 50347622409 failed. Personal counter reported two needs_review, zero blocked; memory unchanged (4 records), no promotion/activation; clean main 0/0. Fixed synthetic denial with explicit keyword arguments and strengthened the existing CLI regression assertions. Test count remains 272; full Mac and CI rerun required before AIC-038. No private hashes stored.

## P1 progress — AIC-041 accepted; AIC-038 candidate

Mac evidence at fa7d0d2: Counter-Mind 12/12, total 272/272 (5.262 s), main clean 0/0. Synthetic demo blocked one conclusion with one counterevidence; personal review two needs_review, zero blocked, activated=false, promoted=false. repository-checks 50348035118 success; go-ci 50348035327 in progress at verification. No private hashes stored. AIC-041 V1 local and Python CI acceptance confirmed.

[Curiosity V1](AI_CURIOSITY_V1.md): bounded, deterministic Study/Counter-Mind review suggestions. 14 tests added, 286 expected, acceptance pending. Next AIC-037 only after acceptance. No scheduler or autonomous actions.

## P1 progress — AIC-038 accepted; AIC-037 candidate

Mac evidence at 730c06b: Curiosity 14/14, total 286/286 (5.270 s), clean main 0/0. Synthetic budget 2 tasks/20 estimated minutes selected from 4; conflict first, inference second. Personal queue 6 tasks/40 estimated minutes: 2 inference reviews, 3 source checks, 1 repetition; no deferred tasks, execution, promotion or activation. Both CI workflows success (repository-checks 50348625401, go-ci 50348625504). Earlier fix fa7d0d2 also both workflows success (50348035118/50348035327). No private hashes stored.

[Dream V1](AI_DREAM_V1.md): bounded retrospective of same-source revisions and current Curiosity suggestions, without replaying inactive information into knowledge. 14 tests added, 300 expected, acceptance pending. Next AIC-043 after acceptance.

## P1 progress — AIC-037 accepted; AIC-043 candidate

Mac evidence at 3faeee8: Dream 14/14, total 300/300 (5.402 s), main clean 0/0. Synthetic retrospective identified one lesson label revision, one link stance revision and one withdrawal, 5 events/1 active memory. Personal snapshot unchanged: 1 lesson, 3 links, 0 transitions, 6 tasks/40 estimated minutes, no execution/promotion/activation. Memory and Curiosity reports reproduced. repository-checks 50349348309 success; go-ci 50349349114 in progress at verification. No private hashes stored.

[Evolution DNA V1](AI_EVOLUTION_DNA_V1.md): local checkpoint lineage referencing the existing Genome V3 manifest, externally pinned parent and ledger-prefix replay. 16 tests added, 316 expected; Mac/CI pending. Next AIC-053 after acceptance. No automatic deployment or rights.

## P1 progress — AIC-043 accepted; AIC-053 candidate

Mac evidence at be408cc: Evolution DNA 16/16, total 316/316 (5.375 s), main clean 0/0. Synthetic generation 2 with one added lesson and link; personal initial checkpoint generation 1, 1 lesson/3 links, 6 review tasks, Genome V3 manifest 26 commitments unchanged. No promotion, execution or authorization; no private hashes stored. Both GitHub workflows success (go-ci 50350176149, repository-checks 50350176171). Dream 3faeee8 also both workflows success (50349348309/50349349114).

[Watchdog V1](AI_CONSTITUTIONAL_WATCHDOG_V1.md): read-only declared scenario arithmetic and safeguards, no live enforcement. 16 tests added, 332 expected, acceptance pending. After acceptance consolidate the first seven partial V1 packages and remaining P0 gates; Truth Triangulation and independent evaluation follow. Governance remains paused.

## P1 milestone — seven V1 packages accepted; integration candidate

Mac evidence at 65827d3: Watchdog 16/16, total 332/332 (5.496 s), main clean 0/0. Synthetic scenario reported six violations, no approval, activation or execution. Reference-only command returned no_scenario_submitted, not a live audit. Both GitHub workflows success (repository-checks 50351123794, go-ci 50351123915). All first seven partial AIC V1 packages now Mac/CI accepted; P1 is not complete. No private hashes stored.

[Integration V1](AI_AIC_INTEGRATION_V1.md) checks shared ledger heads and report bindings. 12 tests added, 344 expected, acceptance pending. After acceptance close remaining P0 CI/preflight/protobuf and Chain gates, then Truth Triangulation and independent evaluation per P1. Governance paused.

## P0 progress — integration accepted; CI extension candidate

Mac evidence at 19b106a: integration 12/12, total 344/344 (5.415 s), clean main 0/0. Synthetic demo: all seven components evaluated, 14/14 bindings, quarantine recommendation and two declared constitutional violations; personal report: five evaluated, two explicitly skipped, 12/12 bindings, four active memories, two inferences requiring review, six tasks/40 estimated minutes. No execution, promotion, approval or activation. Both CI workflows success (repository-checks 50351832174, go-ci 50351832221). No private hashes stored.

[CI gates](AI_P0_CI_GATES.md) implemented, first Mac/CI execution pending. Partial protobuf comparison covers two Pyramid query outputs only. Remaining full reproducibility and node gates stay open. Next status/traceability reconciliation and Truth Triangulation after CI acceptance.

## Abnahme auf macOS und offener Linux-Befund — 18.12.2026

Nachweis für `d040853` laut Terminalausgabe: 6/6 Preflight-Tests, Offline-Produktionsprofil PASS (1.000 Reihen, 1.000.000 Slots, 999.999 gespeicherte fraktionale Ziffern je Konstante), Root `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`, Merkle weiterhin DRAFT_NOT_FROZEN. Beide Pyramid-Query-Dateien lokal byteidentisch, 14 Go-Keeper- und 3 App-Haupttests einschließlich Governance-Untertests bestanden; 344/344 Python-AI-Tests (5.274 s); main 0/0, sauber.

GitHub: [repository-checks](https://github.com/Xpective/inpinity-pyramid/actions/runs/50354698357) erfolgreich. [go-ci](https://github.com/Xpective/inpinity-pyramid/actions/runs/50354698318) fehlgeschlagen: regulärer Build/Test/Vet erfolgreich, isolierter Job 155340835272 scheiterte beim Vergleich von query.pb.go unter Go 1.26.11 linux/amd64. Der nachfolgende AI-Test wurde übersprungen; Checkout blieb sauber. Die genaue Differenz ist aus diesem Log nicht erkennbar. Eine Go-Versions- oder Plattformursache ist noch nicht nachgewiesen. Die lokale Toolchain war in der früheren Dokumentation Go 1.27.4 darwin/amd64; diese Terminalausgabe nennt keine aktuelle Version.

Diagnostik-Änderung: --check meldet Go-Version, OS/Architektur und Unified Diff für jede abweichende der beiden Dateien, behält Fehlerstatus und verändert nichts. Der isolierte AI-Test läuft auch nach einem fehlgeschlagenen Protobuf-Schritt, sofern dieser gestartet wurde und der Job nicht abgebrochen ist. Fehler werden nicht als Erfolg gewertet. Keine Änderung an generierten Dateien, Go-Abhängigkeiten, Genesis oder App-Wiring. Erneute CI-Abnahme erforderlich. Lokal zusätzlich mit GOTOOLCHAIN=go1.26.11 prüfen, um den Versionsfaktor einzugrenzen; keine Toolchain-Änderung am Projekt.

## Go-Generator-Pin und verifizierte Descriptor-Differenz — 18.12.2026

Nachweis bei 67e401b: macOS amd64 mit Go 1.27.4 reproduzierte beide Dateien; Go 1.26.11 auf demselben Mac und Linux amd64 in CI erzeugte exakt dieselbe Abweichung ausschließlich im gzip-Descriptor von query.pb.go (523 -> 526 Bytes). query.pb.gw.go war in allen Fällen byteidentisch. Die aus dem bisherigen Git-Blob und dem beobachteten Diff rekonstruierten gzip-Streams wurden unabhängig mit Python dekomprimiert: beide ergeben dieselben 1.057 Bytes, SHA-256 8e3054cec357e1eb450eaa12cec21e9c5f8c98918abf46432df16f94a503454a. Keine Schema-, Feld-, RPC- oder Genesis-Änderung.

CI bei 67e401b: repository-checks 50355750752 erfolgreich; go-ci 50355750632 weiterhin rot wegen Bytevergleich, regulärer Go-Job erfolgreich; isolierter AI-Schritt in Job 155344495855 erfolgreich (14 Keeper-/3 App-Haupttests einschließlich Governance-Untertests). Checkout unverändert. AI-CI-Gate damit für diesen Stand nachgewiesen, keine produktive Governance-Aktivierung.

Entscheidung für diesen Generator: scripts/proto_gen.sh setzt GOTOOLCHAIN explizit auf go1.26.11 (wie chain/go.mod), überprüft GOVERSION und vererbt den Pin an Buf und dessen lokale Go-Plugins. Buf bleibt v1.50.0; Plugin-Versionen unverändert. Host-Go und go.mod bleiben unverändert. Der Pin gilt auch bei expliziter Regeneration; externe GOTOOLCHAIN-Werte werden für dieses Skript bewusst überschrieben. Versionserhöhung künftig als gezielte Toolchain-Änderung mit neuem Vergleich.

query.pb.go übernimmt ausschließlich die zwei Zeilen aus dem übereinstimmenden Mac-/Linux-Generator-Diff. Kein manuelles Ändern der dekomprimierten Protobuf-Daten. --check bleibt strikt bytegenau, ohne Installation. Neue Mac-/CI-Abnahme erforderlich. Kein Nachweis vollständiger Protobuf- oder Binary-Reproduzierbarkeit.

## P0 CI accepted; P1 AIC-040 candidate

Mac evidence at 517d9af: pinned Go 1.26.11 darwin/amd64 reproduces both Pyramid Query files byte-for-byte; host remains Go 1.27.4. Regular Go tests, module verification, isolated 14 keeper and 3 app main tests passed; no vet/build errors reported. Python AI 344/344 (5.265 s), main clean 0/0. Both GitHub workflows success: repository-checks 50357104108, go-ci 50357103544. Recently added CI gates accepted, not full P0 completion. No production governance activation or private hashes stored.

[Truth Triangulation V1](AI_TRUTH_TRIANGULATION_V1.md): local rule, declared evidence and critical reconciliation; 16 tests added, 360 expected; acceptance pending. Next independent evidence/holdouts. Remaining node, full protobuf and catalog gates open.

## P1 correction — AIC-040 acceptance blocked by V6 regression

## V6 premise-identity regression and correction — 2026-12-18

Local evidence at 0fe3285: Truth Triangulation 12/16 passed, total 356/360 passed (four failures); personal report has one internal_review_only, one hypothesis_only and zero verified truths. Existing integration report reproduced (five evaluated components, twelve bindings, no writes or authority). Main clean 0/0. GitHub repository-checks 50358037163 failed; go-ci 50358037122 succeeded. AIC-040 is not accepted. No private commitments stored here.

Root cause in the existing reasoning.build loop: the outer identity fixes its value, but for instance_of/refers_to the inner loop iterated all supported identities with the same subject/predicate/sentence. The second hop used the outer value while the first premise could be another relation. This incorrectly merged the direct conclusion into its own premises, falsely attributed direct support to premise sources and could also borrow support for a denial-only relation. This is a real V6 defect, not merely a Truth Triangulation test expectation problem.

Fix the producer by iterating only rows of the exact outer identity. Retain the by_subject index for the second hop, existing rule/claim IDs, active support/denial checks, same-scope rules and conservative merging of genuine alternative derivations. No ledger rewrite, no changes to truth-promotion policy. Existing four failing test assertions retained; strengthen direct-support regression in Truth and Counter-Mind. Five new V6 tests cover separation of direct conclusion, multiple class targets, denial-only target, multiple reference targets and legitimate alternative paths with multiple source records. Reports derived from affected histories may change their digest; old reports are historical and not silently reinterpreted. The existing V6 alternative-path union is still conservative, not full proof search. Mac and CI acceptance pending: 15 V6 tests, 16 Truth tests, 12 Counter-Mind tests and 365 total expected. Continue to independent evidence protocol only after actual acceptance.

## P1 progress — AIC-040 accepted; independent evaluation protocol candidate

Mac evidence at 73ea499: V6 15/15, Counter-Mind 12/12, Truth 16/16, total 365/365 (5.483 s), clean main 0/0. Demo blocked/hypothesis/external review one each, zero verified truths; exact two premise groups for direct evidence. Personal report unchanged: one internal review and one hypothesis, integration digest reproduced, six review tasks. Both CI workflows success (repository-checks 50358935142, go-ci 50358935133). AIC-040 partial V1 accepted, no private hashes stored.

[Holdout V1](AI_HOLDOUT_PROTOCOL_V1.md): separate questions/answer key and frozen predictions, all-history exact overlap check. 17 tests added, 382 expected, acceptance pending. Real independent examiner/dataset, source and language validation remain open. No skill or rights automatically granted.

## P1 progress — Holdout accepted; examiner preparation candidate

Mac evidence at bfe2928: 17/17 Holdout tests, 382/382 full AI suite (5.652 s), clean main 0/0. Synthetic counts: 1 correct answer, 0 wrong, 2 missed, 1 correct abstention. Personal status awaiting_external_exam, no competence attestation. Both CI workflows success (repository-checks 50360470828, go-ci 50360470368). Holdout V1 accepted, not an actual independent exam. No private hashes stored.

[Examiner preflight V1](AI_EXAMINER_PREFLIGHT_V1.md): private rubric, per-question provenance/rights declarations, secret nonce key, separate preflight and prediction. Proposed pilot German sense disambiguation; actual human-authored external questions and review remain required. 12 tests added, 394 expected. Skill Tree may be designed separately but no skills granted without evidence.

## P1 progress — Examiner accepted; AIC-047 candidate

Mac evidence at 33f09a5: Holdout 17/17, Examiner 12/12, total 394/394 (5.658 s), clean main 0/0. Nonce-bound synthetic preflight and grade: 1 correct answer, 0 wrong, 2 missed, 1 correct abstention. Personal status awaiting_external_exam, no competence attestation. Both CI workflows success (repository-checks 50361764111, go-ci 50361764053). Examiner V1 accepted, no real independent exam yet. No private hashes stored.

[Skill Tree V1](AI_SKILL_TREE_V1.md): 7 tracks, 21 proposed nodes and 33 language/task scopes. Pinned preflight/grade pair, scoped evidence only, zero verified/unlocked skills. 16 tests added, 410 expected, Mac/CI pending. Real external exams and human-reviewed criteria remain required. Next AIC-044 profiles, not credentials.

## P1 progress — AIC-047 CI/report accepted; AIC-044 candidate

Mac output at 9e87790 confirms synthetic skill report (7 tracks, 21 nodes, 33 language/task scopes, 2 scopes with synthetic evidence, 0 verified/unlocked), personal report (0 evidence, 0 verified/unlocked), clean main 0/0. Local unittest summaries were not included and are not claimed. Both CI workflows succeeded: repository-checks 50373972673, go-ci 50373972676. AI job 155407925697 logs independently confirm 16/16 Skill Tree tests, 410/410 total (3.797 s). AIC-047 V1 CI/report acceptance, full local test summary still to confirm. No real competence attestation; no private hashes stored.

[Specialization V1](AI_SPECIALIZATION_V1.md): seven advisory profiles with 21 proposed learning goals and exam designs, scoped evidence, explicit selection and no qualification. 16 tests added, 426 expected; acceptance pending. Actual independent language exam, domain adapters, licenses and backup/restore remain open.

## P1 progress — specialization local/Python accepted; dictionary practice candidate

Mac evidence at d032c7c: Skill Tree regression 16/16, Specialization 16/16, full AI suite 426/426 (5.810 s), clean main 0/0. Synthetic profiles 7/21/33 with two scopes of evidence; personal profiles 7/21/33 with zero evidence; German filter 1 track, 3 skills, 3 scopes. Zero verified skills and qualified specializations. Full local AIC-047 regression now confirmed. repository-checks 50377562830 succeeded. go-ci 50377562742 regular Go build/test/vet succeeded; isolated job 155420587677 failed at checkout (connection to github.com:443). Retried failed jobs (attempt 2); isolated job 155424025353 again failed at checkout (connection/HTTP 503), no tagged tests or protobuf check executed for this revision. Do not mark entire CI green. Previous full CI accepted at 9e87790. AIC-044 local/Python acceptance; isolated CI remains open. No private hashes stored.

[Dictionary practice V1](AI_DICTIONARY_PRACTICE_V1.md): bounded contextual lesson plan, Word DNA and explicit existing dialog, 12 public German training contexts, 18 new tests (444 expected). Real learning requires manual review; no independent exam or skill granted. Recheck isolated Go CI infrastructure failure; no weakened gates. Recovery and rights review remain open.

## P1 progress — Dictionary Practice V1 accepted

## Local and CI acceptance — 2026-12-18

Mac evidence at b0a8bb0: Practice 18/18, full AI suite 444/444 (5.897 s), clean main 0/0. Synthetic temporary demo learned two explicit contexts and transferred expected labels in two new sentences. Personal read-only plan: 12/12 ready_for_review, zero already_labeled, zero lesson_conflict, zero no_candidates, all prediction reasons unknown. Candidate counts per word (two contexts each): Bank 6, Schloss 6, Leiter 3, Flügel 7, Birne 3, Maus 5. Personal lesson version remains 1; no new personal lesson has yet been confirmed. Both CI workflows succeeded at this exact revision: repository-checks 50379226223, go-ci 50379226153. The previously blocked isolated Go CI gate has now passed on this newer revision; do not retroactively mark the failed older run successful. No private commitments stored here. Dictionary Practice V1 technical and real lookup acceptance complete; actual human-reviewed learning and independent competence evaluation remain open.

Continue actual reviewed learning with the existing practice command before adding further advisory modules. No credentials, rights or chain activation.
