"""Offline learning console. Learn, train, link and confirmed dialog choices can persist data."""
import argparse
from contextlib import closing
import json
from pathlib import Path
import sqlite3
from tempfile import TemporaryDirectory

from knowledge import dialog, learning_core, links, study, word_dna
from pyramid_language import commitment

DATA = Path(__file__).resolve().parent / "datasets"


def read_cases(path):
    if path.stat().st_size > 16_000_000:
        raise ValueError("input too large")
    cases = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(cases, list) or not cases:
        raise ValueError("expected nonempty JSON list")
    return cases


def dictionary(path, language, word, sentence):
    targets = [x for x in ("en", "el", "grc", "he", "ru", "de") if x != language]
    with closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)) as db:
        db.execute("BEGIN")
        report = word_dna.build(db, word, language, targets, sentence=sentence)
    layers = report["layers"]
    senses = {n["id"]: n for n in layers["senses"]["nodes"] if n["kind"] == "sense"}
    return {"dna_sha256": commitment(report), "layers": report["layer_sha256"],
            "raw_example_suggestion": layers["context"]["suggestion"],
            "example_suggestion": dialog.suggestion(language, layers["context"]["candidates"]),
            "numeric": layers["numeric"],
            "candidates": [{"sense": c["sense"], "pos": c["pos"], "overlap": c["overlap"],
                            "origin": senses[c["sense"]]["origin"],
                            "glosses": senses[c["sense"]]["sense"].get("glosses", [])[:3]}
                           for c in layers["context"]["candidates"]]}


def demo():
    lessons = read_cases(DATA / "core_lessons.json")
    cases = read_cases(DATA / "core_exam.json")
    with TemporaryDirectory() as folder:
        path = Path(folder) / "demo.sqlite"
        initial = learning_core.Core().exam(cases)
        model, _ = learning_core.transact(path, lessons[:-1])
        first = model.exam(cases)
        model, changes = learning_core.transact(path, lessons[-1:], model.head)
        final = model.exam(cases)
        replay, repeats = learning_core.transact(path, lessons, model.head)
        return {"initial": initial, "trained": first, "correction": changes[0],
                "corrected": final, "next_word": model.complete("de", "Bank im"),
                "matched_existing": all(x["replayed"] for x in repeats) and replay.exam(cases) == final}


def run(args):
    if args.command == "flower-symmetry":
        from knowledge import flower_symmetry
        if args.expected is not None:
            raise ValueError("flower-symmetry is a read-only study")
        return flower_symmetry.run(args.cell)
    if args.command == "celestial-lab":
        from knowledge import celestial_lab
        if args.expected is not None:
            raise ValueError("celestial-lab uses an explicit catalogue pin")
        return celestial_lab.run(args.catalogue, args.catalogue_pin, args.star, args.slots)
    if args.command in ("visual-memory", "visual-status", "visual-word"):
        import sys
        from knowledge import visual_memory
        if args.command == "visual-memory":
            data = json.loads(sys.stdin.buffer.read(8192))
        elif args.command == "visual-word":
            data = dict(op="word", word=args.word, language=args.language)
        else:
            data = dict(op="status")
        return visual_memory.process(args.home, data)
    if args.command == "image-check":
        from knowledge import tripixel
        return tripixel.inspect(args.file, args.expected_root)
    if args.command == "coach-archive":
        import sys
        from knowledge import word_index
        return word_index.process(args.home, json.loads(sys.stdin.buffer.read(8192)))
    if args.command == "coach-reading":
        from knowledge import word_coach
        return word_coach.reading(args.home, args.language, args.word)
    if args.command in ("coach", "coach-index", "coach-discover"):
        from knowledge import word_coach
        if args.expected is not None:
            raise ValueError("coach uses a separate preview pin")
        if args.command == "coach-index":
            return word_coach.index_book(args.home, args.file, args.source)
        if args.command == "coach-discover":
            return word_coach.discover(args.home, args.language)
        if args.confirm != bool(args.preview) or args.preview == "":
            raise ValueError("explicit confirmation and preview required together")
        from knowledge import word_index
        result = word_coach.explain(args.home, args.language, args.word, args.sentence,
                                  pin=args.preview, choice=args.choice, experience=args.experience)
        return word_index.attach(args.home, result)
    if args.command == "demo":
        return demo()
    path = args.home / "learning-core" / "lessons.sqlite"
    network = path.with_name("links.sqlite")
    if args.command == "contrast":
        if args.role_check:
            from knowledge import role_check
            return role_check.run(path, args.home / "dictionaries.sqlite", args)
        if args.cue is not None:
            raise ValueError("--cue requires --role-check")
        if args.role_questions:
            from knowledge import role_questions
            return role_questions.run(path, args.home / "dictionaries.sqlite", args)
        if args.syntax:
            from knowledge import syntax_contrast
            core = learning_core.transact(path, expected=args.expected)[0]
            return syntax_contrast.run(core, args.home / "dictionaries.sqlite", args.word, args.sentence)
        if args.role_meaning:
            from knowledge import role_meaning
            return role_meaning.run(path, args.home / "dictionaries.sqlite", args)
        if args.roles:
            from knowledge import role_contrast
            core = learning_core.transact(path, expected=args.expected)[0]
            return role_contrast.run(core, args.home / "dictionaries.sqlite", args.word, args.sentence)
        if args.expanded:
            from knowledge import expanded_contrast
            core = learning_core.transact(path, expected=args.expected)[0]
            return expanded_contrast.run(core, args.home / "dictionaries.sqlite", DATA, args.word, args.sentence)
        if args.pivot:
            from knowledge import pivot_contrast
            core = learning_core.transact(path, expected=args.expected)[0]
            return pivot_contrast.run(core, args.home / "dictionaries.sqlite", args.word, args.sentence)
        if args.semantic:
            from knowledge import semantic_contrast
            core = learning_core.transact(path, expected=args.expected)[0]
            return semantic_contrast.run(core, args.home / "dictionaries.sqlite", args.word, args.sentence)
        if args.learned:
            from knowledge import learned_contrast
            core = learning_core.transact(path, expected=args.expected)[0]
            return learned_contrast.report(core, args.word, args.sentence)
        from knowledge import contrast
        core = learning_core.transact(path, expected=args.expected)[0]
        return contrast.report(core, DATA, args.word, args.sentence)
    if args.command == "practice":
        from knowledge import practice
        if args.demo:
            if any(x is not None for x in (args.file, args.expected, args.review, args.plan_sha256, args.source)):
                raise ValueError("practice demo uses only synthetic fixtures")
            return practice.demo()
        lookup = lambda language, word, sentence: dictionary(args.home / "dictionaries.sqlite", language, word, sentence)
        return practice.run(path, lookup, args.file or DATA / "practice_de_v1.json",
                            args.expected, args.review, args.plan_sha256, args.source)
    if args.command == "specialize":
        from knowledge import specialization
        values = (args.preflight, args.preflight_sha256, args.grade, args.grade_sha256, args.expected)
        if args.demo:
            if any(x is not None for x in values):
                raise ValueError("specialize demo uses only synthetic fixtures")
            return specialization.demo(args.track, args.language)
        return specialization.run(path, *values, track=args.track, language=args.language)
    if args.command in ("skills", "project-review"):
        from knowledge import skill_tree
        values = (args.preflight, args.preflight_sha256, args.grade, args.grade_sha256, args.expected)
        if args.demo:
            if any(x is not None for x in values):
                raise ValueError("skills demo uses only synthetic fixtures")
            if args.command == "skills":
                return skill_tree.demo()
            skills = skill_tree.demo()["skill_tree"]
        else:
            skills = skill_tree.run(path, *values)
        if args.command == "skills":
            return skills
        from knowledge import project_review
        return project_review.review(skills, args.project, args.language, demo=args.demo)
    if args.command == "examiner":
        from knowledge import examiner
        values = (args.questions, args.answers, args.rubric, args.expected)
        if args.demo:
            if any(x is not None for x in values):
                raise ValueError("examiner demo uses only synthetic fixtures")
            return examiner.demo()
        if not all(x is not None for x in values):
            raise ValueError("examiner requires questions, answers, rubric and expected head")
        return examiner.run(*values)
    if args.command == "holdout":
        from knowledge import holdout
        if args.demo:
            if any(x is not None for x in (args.expected, args.questions, args.question_sha256, args.answer_sha256, args.predictions, args.prediction_sha256, args.answers)):
                raise ValueError("holdout demo uses only synthetic fixtures")
            return holdout.demo()
        return holdout.run(path, args.questions, args.question_sha256, args.answer_sha256,
                           args.expected, args.predictions, args.prediction_sha256, args.answers)
    if args.command == "truth":
        from knowledge import triangulation
        if args.demo:
            if any(x is not None for x in (args.expected, args.expected_links, args.word)):
                raise ValueError("truth demo uses only synthetic fixtures")
            return triangulation.demo()
        return triangulation.run(path, args.word, args.expected, args.expected_links)
    if args.command == "integrate":
        from knowledge import integration
        if args.demo:
            if any(x is not None for x in (args.expected, args.expected_links, args.candidate, args.scenario, args.expected_digest)):
                raise ValueError("integration demo uses only synthetic fixtures")
            return integration.demo()
        return integration.run(path, args.candidate, args.scenario, args.expected_digest,
                               args.expected, args.expected_links)
    if args.command == "watchdog":
        from knowledge import watchdog
        if args.expected is not None:
            raise ValueError("watchdog does not use lesson ledger pins")
        return watchdog.demo() if args.demo else watchdog.run(args.file)
    if args.command == "evolution":
        from knowledge import evolution_dna
        if args.demo:
            if any(x is not None for x in (args.expected, args.expected_links, args.parent, args.parent_sha256)):
                raise ValueError("evolution demo uses only synthetic fixtures")
            return evolution_dna.demo()
        return evolution_dna.run(path, args.parent, args.parent_sha256, args.expected, args.expected_links)
    if args.command == "dream":
        from knowledge import dream
        if args.demo:
            if args.expected is not None or args.expected_links is not None:
                raise ValueError("dream demo uses only synthetic fixtures")
            return dream.demo(args.limit, args.minutes)
        return dream.run(path, args.limit, args.minutes, args.expected, args.expected_links)
    if args.command == "role-exam":
        from knowledge import role_exam
        return role_exam.run(path, args)
    if args.command == "role-holdout":
        from knowledge import role_holdout
        return role_holdout.run(path, args.home / "dictionaries.sqlite", args)
    if args.command == "role-compare":
        from knowledge import role_compare
        return role_compare.run(path, args.home / "dictionaries.sqlite", args)
    if args.command == "role-review":
        from knowledge import role_review
        return role_review.run(path, args.home / "dictionaries.sqlite", args)
    if args.command == "syntax-review":
        from knowledge import syntax_review
        return syntax_review.run(path, args.home / "dictionaries.sqlite", args)
    if args.command == "pyramid-decoder":
        from knowledge import pyramid_decoder
        if args.expected is not None:
            raise ValueError("pyramid-decoder is read-only research")
        return pyramid_decoder.run(args.home,pyramid_decoder.parse_slots(args.slots),args.source_mode,args.languages)
    if args.command == "research-control":
        from knowledge import research_control
        if args.expected is not None:
            raise ValueError("research control is read-only")
        return research_control.run(args.home)
    if args.command == "pyramid-word-reward":
        from knowledge import pyramid_word_reward
        if args.expected is not None:
            raise ValueError("simulation does not change the learning ledger")
        return pyramid_word_reward.run(args.home,args.action,args.question_id,args.answer_id,
                    args.review_id,args.language,args.word,args.sentence,args.related,
                    args.related_language,args.preview_id,args.confirm)
    if args.command == "pyramid-word-lesson":
        from knowledge import pyramid_word_lesson
        return pyramid_word_lesson.run(args.home,args.action,args.question_id,args.answer_id,
                    args.review_id,args.language,args.word,args.sentence,args.related,
                    args.related_language,args.expected,args.preview_id,args.confirm)
    if args.command == "pyramid-word-review":
        from knowledge import pyramid_word_review
        if args.expected is not None:
            raise ValueError("word review does not change the learning ledger")
        return pyramid_word_review.run(args.home,args.action,args.question_id,args.answer_id,
                    args.preflight_id,args.decision,args.note,args.confirm,
                    args.language,args.word,args.related,args.related_language)
    if args.command == "pyramid-word-preflight":
        from knowledge import pyramid_word_preflight
        if args.expected is not None:
            raise ValueError("word preflight is read-only")
        return pyramid_word_preflight.run(args.home,args.question_id,args.answer_id,
                    args.language,args.word,args.related,args.related_language)
    if args.command == "pyramid-word-answers":
        from knowledge import pyramid_word_answers
        if args.expected is not None:
            raise ValueError("word answers do not change the learning ledger")
        return pyramid_word_answers.run(args.home,args.action,args.question_id,args.report_id,
                    args.language,args.word,args.related,args.related_language,args.answer,args.source,args.confirm)
    if args.command == "pyramid-sense-lesson":
        from knowledge import pyramid_sense_lesson
        return pyramid_sense_lesson.run(args.home,args.action,args.question_id,args.answer_id,
                    args.review_id,args.language,args.word,args.sentence,args.sense_id,
                    args.expected,args.preview_id,args.confirm)
    if args.command == "pyramid-sense-catalog":
        from knowledge import pyramid_sense_catalog
        if args.expected is not None:
            raise ValueError("pyramid-sense-catalog is read-only research")
        return pyramid_sense_catalog.run(args.home,args.languages)
    if args.command == "pyramid-sense-context-audit":
        from knowledge import pyramid_sense_context_audit
        if args.expected is not None:
            raise ValueError("pyramid-sense-context-audit is read-only research")
        return pyramid_sense_context_audit.run(args.home)
    if args.command == "pyramid-sense-contrast":
        from knowledge import pyramid_sense_contrast
        if args.expected is not None:
            raise ValueError("pyramid-sense-contrast is read-only research")
        return pyramid_sense_contrast.run(args.home)
    if args.command == "pyramid-word-senses":
        from knowledge import pyramid_word_senses
        if args.expected is not None:
            raise ValueError("pyramid-word-senses is read-only research")
        return pyramid_word_senses.run(args.home,args.language,args.word,args.sentence)
    if args.command == "pyramid-word-dna":
        from knowledge import pyramid_word_dna
        if args.expected is not None:
            raise ValueError("pyramid-word-dna is read-only research")
        return pyramid_word_dna.run(args.home,args.language,args.word,args.related,args.related_language)
    if args.command == "pyramid-word-network":
        from knowledge import pyramid_word_network
        if args.expected is not None:
            raise ValueError("pyramid-word-network is read-only research")
        return pyramid_word_network.run(args.home,args.languages,args.word)
    if args.command == "pyramid-register":
        from knowledge import pyramid_register
        if args.expected is not None:
            raise ValueError("pyramid-register is separate from the learning ledger")
        return pyramid_register.run(args.home,args.action,args.language,args.source,args.after_code,args.snapshot)
    if args.command == "pyramid-discovery":
        from knowledge import pyramid_discovery
        if args.expected is not None:
            raise ValueError("pyramid-discovery is read-only research")
        return pyramid_discovery.run(args.home,args.language,args.source,args.after_code,args.snapshot)
    if args.command == "pyramid-scan":
        from knowledge import pyramid_scan
        if args.expected is not None:
            raise ValueError("pyramid-scan is read-only research")
        return pyramid_scan.run(args.home,args.digits)
    if args.command == "pyramid-word-context":
        from knowledge import pyramid_word_context
        if args.expected is not None:
            raise ValueError("pyramid-word-context is read-only research")
        return pyramid_word_context.run(args.home,args.digits)
    if args.command == "pyramid-archive":
        from knowledge import pyramid_archive
        if args.expected is not None:
            raise ValueError("pyramid-archive is separate from the learning ledger")
        return pyramid_archive.run(args.home,args.action,args.report_id,args.question_id,
                                   args.decision,args.note,args.confirm)
    if args.command == "pyramid-review":
        from knowledge import pyramid_review
        if args.expected is not None:
            raise ValueError("pyramid-review is read-only research")
        return pyramid_review.run(args.trials)
    if args.command == "pyramid-controls":
        from knowledge import pyramid_controls
        if args.expected is not None:
            raise ValueError("pyramid-controls is read-only research")
        return pyramid_controls.run(args.trials)
    if args.command == "mathematical-execution-journal":
        if args.expected is not None:raise ValueError("execution journal uses explicit pins")
        from knowledge import mathematical_execution_journal as journal
        if args.action=="init":
            if args.plan_pin is not None or args.head is not None or args.max_new is not None:
                raise ValueError("init uses queue and budget pins")
            return journal.init(args.home,args.inventory,args.inventory_pin,args.queue_pin,args.max_tasks,args.max_limit_sum,args.directory,args.confirm)
        if any(v is not None for v in (args.inventory_pin,args.queue_pin,args.max_tasks,args.max_limit_sum)):
            raise ValueError("inspect/resume use stored plan budgets")
        return journal.run(args.home,args.inventory,args.directory,args.plan_pin,args.action,args.head,args.max_new,args.confirm)
    if args.command == "mathematical-execute":
        if args.expected is not None:raise ValueError("executor uses explicit queue pin")
        from knowledge import mathematical_executor
        return mathematical_executor.run(args.home,args.inventory,args.inventory_pin,args.queue_pin,args.max_tasks,args.max_limit_sum,args.confirm)
    if args.command == "mathematical-patterns":
        if args.expected is not None:raise ValueError("pattern study uses explicit pins")
        from knowledge import mathematical_patterns
        return mathematical_patterns.run(args.home,args.selection,args.selection_pin,args.request,args.request_pin)
    if args.command == "mathematical-dashboard":
        if args.expected is not None:raise ValueError("dashboard uses explicit component pins")
        from knowledge import mathematical_dashboard
        return mathematical_dashboard.run(args.home,args.selection,args.selection_pin,args.base,args.base_pin,args.requests,args.request_pin)
    if args.command == "mathematical-queue":
        if args.expected is not None:raise ValueError("queue uses explicit inventory pin")
        from knowledge import mathematical_queue
        return mathematical_queue.run(args.home,args.inventory,args.inventory_pin)
    if args.command == "mathematical-geometry":
        if args.expected is not None:raise ValueError("geometry uses explicit evidence pins")
        from knowledge import mathematical_geometry
        return mathematical_geometry.run(args.home,args.selection,args.selection_pin,args.request,args.request_pin)
    if args.command == "mathematical-cycle":
        if args.expected is not None:raise ValueError("research cycle uses explicit pins")
        from knowledge import mathematical_cycle
        return mathematical_cycle.run(args.home,args.action,args.selection,args.selection_pin,args.request,args.request_pin,
                                      args.journal,args.head,args.cycle_pin,args.reason,args.confirm)
    if args.command == "mathematical-hypothesis":
        if args.expected is not None:raise ValueError("hypotheses use explicit pins")
        from knowledge import mathematical_hypotheses
        return mathematical_hypotheses.run(args.home,args.selection,args.selection_pin,args.request,args.request_pin,args.report,args.report_pin)
    if args.command == "mathematical-recovery":
        if args.expected is not None:raise ValueError("paired recovery uses explicit archive pins")
        from knowledge import mathematical_archive as archive
        return archive.open_pair(args.base_archive,args.base_ciphertext_pin,args.capture_pin,args.base_pin,args.base_identity,
                                 args.math_archive,args.math_ciphertext_pin,args.companion_pin,args.math_identity,args.destination)
    if args.command == "mathematical-archive":
        if args.expected is not None:raise ValueError("archive uses explicit pins")
        from knowledge import mathematical_archive as archive
        if args.action=="seal":
            if args.selection is None or args.selection_pin is None or not args.recipient or args.identity is not None or args.ciphertext_pin is not None or args.destination is not None:
                raise ValueError("seal requires selection and recipients only")
            return archive.seal(args.home,args.selection,args.selection_pin,args.base,args.base_pin,args.companion_pin,args.recipient,args.archive)
        if args.identity is None or args.ciphertext_pin is None or args.selection is not None or args.selection_pin is not None or args.recipient:
            raise ValueError("open requires identity and ciphertext pin")
        return archive.open_sidecar(args.archive,args.ciphertext_pin,args.base,args.base_pin,args.companion_pin,args.identity,args.destination)
    if args.command == "mathematical-graph":
        if args.expected is not None:raise ValueError("mathematical-graph uses an explicit selection pin")
        from knowledge import mathematical_graph
        return mathematical_graph.run(args.home,args.selection,args.selection_pin)
    if args.command == "mathematical-genome":
        if args.expected is not None:raise ValueError("mathematical-genome uses explicit component pins")
        from knowledge import mathematical_genome
        return mathematical_genome.run(args.home,args.action,args.selection,args.selection_pin,args.base,args.base_pin,args.manifest,args.companion_pin)
    if args.command == "mathematical-evidence":
        if args.expected is not None:raise ValueError("mathematical-evidence uses explicit certificate and authority pins")
        from knowledge import mathematical_evidence
        return mathematical_evidence.run(args.home,args.action,args.task,args.task_pin,args.authority,args.authority_pin,
                                         args.certificate,args.certificate_pin,args.sources,args.confirm)
    if args.command == "mathematical-contributions":
        if args.expected is not None:raise ValueError("mathematical-contributions is read-only research")
        from knowledge import mathematical_contributions
        return mathematical_contributions.run(args.job,args.pin,args.roster,args.roster_pin,args.archive,args.assignment,args.assignment_pin,args.history,args.head)
    if args.command == "range-observation":
        import sys
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        import range_observation
        if args.expected is not None:
            raise ValueError("range-observation is read-only research")
        if args.frontier_report is not None or args.frontier_pin is not None:
            if not args.canonical or args.frontier_report is None or args.frontier_pin is None:
                raise ValueError("paired frontier requires canonical review, file and retained pin")
            from frontier_pair import pair
            from block_evidence import digest
            from native_migration_inventory import unique
            with args.frontier_report.open("rb") as f:raw=f.read(256*1024+1)
            if len(raw)>256*1024:raise ValueError("frontier report size")
            envelope=json.loads(raw,object_pairs_hook=unique)
            body=envelope["body"]
            if digest(body)!=args.frontier_pin or envelope["checkpoint_sha256"]!=args.frontier_pin:
                raise ValueError("frontier report pin mismatch")
            context=range_observation.canonical_context(args.database,args.cursor_pin,args.slot)
            canonical=body["canonical"]
            if canonical is None or canonical["review"]!=context["review"] or pair(body["native"],canonical)!=envelope:
                raise ValueError("frontier report differs from local recomputation")
            return dict(context,paired_checkpoint_sha256=args.frontier_pin,paired_plan=body["plan"],
                        native_evidence_reverified_by_ai=False,learning_mutated=False)
        if args.canonical:
            return range_observation.canonical_context(args.database,args.cursor_pin,args.slot)
        return range_observation.inspect_slot(args.database,args.cursor_pin,args.slot)
    if args.command == "chain-evolution":
        from knowledge import chain_evolution
        if args.expected is not None:
            raise ValueError("chain-evolution is read-only research")
        return chain_evolution.run(args.report, args.report_sha256)
    if args.command == "economic-observation":
        from knowledge import economic_observation
        if args.expected is not None:
            raise ValueError("economic-observation is read-only research")
        return economic_observation.run(args.port)
    if args.command == "chain-events":
        from knowledge import chain_events
        if args.expected is not None:
            raise ValueError("chain-events is read-only research")
        return chain_events.run(args.port)
    if args.command == "pyramid-symmetry":
        from knowledge import pyramid_symmetry
        if args.expected is not None:
            raise ValueError("pyramid-symmetry is read-only research")
        return pyramid_symmetry.run(args.row)
    if args.command == "pyramid-patterns":
        from knowledge import pyramid_patterns
        if args.expected is not None:
            raise ValueError("pyramid-patterns is read-only research")
        return pyramid_patterns.run(args.home,args.language,args.digits,args.source)
    if args.command == "pyramid-arithmetic":
        from knowledge import pyramid_relations
        if args.expected is not None:
            raise ValueError("pyramid-arithmetic is read-only research")
        return pyramid_relations.run(args.home,args.language,args.digits,args.source)
    if args.command == "indexed-pyramid":
        from knowledge import indexed_pyramid
        if args.expected is not None:
            raise ValueError("indexed-pyramid uses its own index snapshot")
        return indexed_pyramid.run(args.home,args.language,args.source,args.digits,
                                    args.after_code,args.snapshot)
    if args.command == "numeric-index":
        from knowledge import numeric_index
        if args.expected is not None:
            raise ValueError("numeric-index is separate from the learning ledger")
        return numeric_index.run(args.home,args.action,args.language,args.source,
                                 args.pages,args.digits,args.after_line)
    if args.command == "dictionary-reverse":
        from knowledge import dictionary_reverse
        if args.expected is not None:
            raise ValueError("dictionary-reverse uses its own dictionary snapshot")
        return dictionary_reverse.run(args.home / "dictionaries.sqlite", args.language,
                                      args.source, args.after_line, args.digits)
    if args.command == "pyramid-lab":
        from knowledge import pyramid_lab
        if args.expected is not None:
            raise ValueError("pyramid-lab uses its own snapshot checks")
        return pyramid_lab.run(path, args.word, args.system, args.digits)
    if args.command == "contextual-questions":
        from knowledge import contextual_questions
        lookup = lambda language, word, sentence: dictionary(args.home / "dictionaries.sqlite", language, word, sentence)
        return contextual_questions.run(path, lookup)
    if args.command == "curiosity":
        from knowledge import curiosity
        if (args.reviewed_from is not None or args.auto_review) and not args.syntax:
            raise ValueError("--reviewed-from and --auto-review require --syntax")
        if args.syntax:
            if args.demo:
                raise ValueError("--syntax cannot use demo")
            from knowledge import syntax_questions
            return syntax_questions.run(path, args.home / "dictionaries.sqlite", args)
        if args.word is not None or args.sentence is not None:
            raise ValueError("--word and --sentence require --syntax")
        if args.demo:
            if args.expected is not None or args.expected_links is not None:
                raise ValueError("curiosity demo uses only synthetic fixtures")
            return curiosity.demo(args.limit, args.minutes)
        return curiosity.run(path, args.limit, args.minutes, args.expected, args.expected_links)
    if args.command == "counter":
        from knowledge import counter_mind
        if args.demo:
            if any(x is not None for x in (args.expected, args.expected_links, args.word)):
                raise ValueError("counter demo uses only synthetic fixtures")
            return counter_mind.demo()
        return counter_mind.run(path, args.word, args.expected, args.expected_links)
    if args.command == "immune":
        from knowledge import immune
        if args.demo:
            if any(x is not None for x in (args.expected, args.expected_links, args.expected_digest)):
                raise ValueError("immune demo does not use personal pins")
            return immune.demo()
        return immune.run(path, args.file, args.expected, args.expected_links, args.expected_digest)
    if args.command == "memory":
        from knowledge import memory_pyramid
        return memory_pyramid.run(path, args.expected, args.expected_links)
    if args.command == "improve":
        from knowledge import improvement
        return improvement.run(path, DATA, args.demo, args.file, args.expected)
    if args.command == "reason":
        from knowledge import reasoning
        core = learning_core.transact(path, expected=args.expected)[0]
        return reasoning.run(network, core, args.word, args.review_as)
    if args.command == "research":
        from knowledge import research
        return research.run(network, args.word, args.expected)
    if args.command == "plan":
        return study.plan(learning_core.transact(path, expected=args.expected)[0], links.load(network))
    if args.command == "study":
        def lookup(language, word, sentence):
            return dictionary(args.home / "dictionaries.sqlite", language, word, sentence)
        return study.study(path, lookup, args.source, args.expected, args.review, pick=args.pick)
    if args.command == "number":
        return links.number(args.language, args.word)
    if args.command == "links":
        graph = links.load(network, expected=args.expected)
        if args.proof is not None:
            return graph.proof(args.proof)
        return graph.query(args.word, args.language, args.total, args.history)
    if args.command == "link":
        item = links.edge(args.language, args.subject, args.predicate, args.target_language or args.language,
                          args.value, args.source, args.locator, args.stance, args.sentence, focus=args.focus)
        return links.load(network, item, args.expected).query(args.subject, args.language, history=True)
    if args.command == "dialog":
        if args.expected is not None:
            raise ValueError("dialog checks the current head separately for each answer")
        def lookup(language, word, sentence):
            return dictionary(args.home / "dictionaries.sqlite", language, word, sentence)
        return dialog.start(path, lookup, args.source, args.sandbox)
    items = []
    if args.command == "learn":
        items = [{k: getattr(args, k) for k in ("id", "task", "language", "word", "sentence", "label", "source")}]
    elif args.command == "train":
        items = read_cases(args.file)
    if args.command == "learn" and args.sense_id:
        if args.task != "sense":
            raise ValueError("sense IDs require the sense task")
        report = dictionary(args.home / "dictionaries.sqlite", args.language, args.word, args.sentence)
        if args.sense_id not in {c["sense"] for c in report["candidates"]}:
            raise ValueError("unknown dictionary sense for word")
        items[0]["label"] = args.sense_id
    core, changes = learning_core.transact(path, items, args.expected)
    if items:
        return {"state": core.state(), "added": sum(not x["replayed"] for x in changes),
                "last": changes[-1]}
    if args.command == "ask":
        result = core.predict(args.task, args.language, args.word, args.sentence)
        if args.task == "sense":
            result["links"] = links.load(network).query(args.word, args.language)["links"]
        if args.dictionary:
            if args.task == "intent":
                raise ValueError("dictionary requires focus word")
            result["dictionary"] = dictionary(args.home / "dictionaries.sqlite", args.language,
                                              args.word, args.sentence)
            result["learned_candidate"] = next((c for c in result["dictionary"]["candidates"]
                                                if args.task == "sense" and c["sense"] == result["answer"]), None)
            if args.task == "sense" and result["answer"] and not result["learned_candidate"]:
                from knowledge import word_coach
                result["learned_candidate"] = word_coach.resolve_sense(
                    args.home, args.language, args.word, result["answer"])
        return result
    if args.command == "next":
        return core.complete(args.language, args.sentence)
    if args.command == "review":
        return core.due()
    if args.command == "history":
        return core.history(args.id)
    if args.command == "proof":
        return core.proof(args.id)
    if args.command == "exam":
        return core.exam(read_cases(args.file))
    state = core.state()
    if network.exists():
        state["network"] = {k: v for k, v in links.load(network).query().items() if k != "links"}
    return state


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--expected", help="require this previous ledger head")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("visual-memory", help="local visual episode as JSON on stdin")
    commands.add_parser("visual-status")
    flower = commands.add_parser("flower-symmetry", help="exact D6 axial symmetry study")
    flower.add_argument("--cell", action="append", required=True, help="q,t axial coordinates; use --cell=-1,0 for negative values")
    from knowledge import celestial_lab
    sky = commands.add_parser("celestial-lab", help="read-only geometric hypotheses and alternative triples")
    sky.add_argument("--catalogue", type=Path, default=celestial_lab.CATALOG)
    sky.add_argument("--catalogue-pin", required=True)
    sky.add_argument("--star", action="append", required=True)
    sky.add_argument("--slots", type=int, default=1000000)
    ej=commands.add_parser("mathematical-execution-journal",help="init, inspect or resume a pinned unsigned research plan")
    ej.add_argument("action",choices=("init","inspect","resume"))
    for name in ("inventory","directory"):ej.add_argument("--"+name,type=Path,required=True)
    for name in ("inventory-pin","queue-pin","plan-pin","head"):ej.add_argument("--"+name)
    for name in ("max-tasks","max-limit-sum","max-new"):ej.add_argument("--"+name,type=int)
    ej.add_argument("--confirm",action="store_true")
    ex=commands.add_parser("mathematical-execute",help="explicit bounded unsigned task execution")
    ex.add_argument("--inventory",type=Path,required=True)
    for name in ("inventory-pin","queue-pin"):ex.add_argument("--"+name,required=True)
    ex.add_argument("--max-tasks",type=int,required=True)
    ex.add_argument("--max-limit-sum",type=int,required=True)
    ex.add_argument("--confirm",action="store_true")
    pat=commands.add_parser("mathematical-patterns",help="descriptive celestial control census")
    for name in ("selection","request"):pat.add_argument("--"+name,type=Path,required=True)
    for name in ("selection-pin","request-pin"):pat.add_argument("--"+name,required=True)
    dash=commands.add_parser("mathematical-dashboard",help="replay geometry and Genome evidence in one report")
    for name in ("selection","base","requests"):dash.add_argument("--"+name,type=Path,required=True)
    for name in ("selection-pin","base-pin","request-pin"):dash.add_argument("--"+name,required=True)
    mq=commands.add_parser("mathematical-queue",help="prioritize pending tasks from replayed finding journals")
    mq.add_argument("--inventory",type=Path,required=True)
    mq.add_argument("--inventory-pin",required=True)
    geo=commands.add_parser("mathematical-geometry",help="compare existing geometry with certified rational bounds")
    geo.add_argument("--selection",type=Path,required=True)
    geo.add_argument("--selection-pin",required=True)
    geo.add_argument("--request",type=Path,required=True)
    geo.add_argument("--request-pin",required=True)
    mc=commands.add_parser("mathematical-cycle",help="review, explicitly record or replay versioned mathematical findings")
    mc.add_argument("action",choices=("review","record","verify"))
    for name in ("selection","request","journal"):mc.add_argument("--"+name,type=Path)
    for name in ("selection-pin","request-pin","head","cycle-pin","reason"):mc.add_argument("--"+name)
    mc.add_argument("--confirm",action="store_true")
    mh=commands.add_parser("mathematical-hypothesis",help="review a bounded mathematical question")
    mh.add_argument("--selection",type=Path,required=True)
    mh.add_argument("--selection-pin",required=True)
    mh.add_argument("--request",type=Path,required=True)
    mh.add_argument("--request-pin",required=True)
    mh.add_argument("--report",type=Path)
    mh.add_argument("--report-pin")
    mr=commands.add_parser("mathematical-recovery",help="verify both encrypted Genome archives and optionally recover a fresh package")
    for field in ("base-archive","base-identity","math-archive","math-identity"):
        mr.add_argument("--"+field,type=Path,required=True)
    for field in ("base-ciphertext-pin","capture-pin","base-pin","math-ciphertext-pin","companion-pin"):
        mr.add_argument("--"+field,required=True)
    mr.add_argument("--destination",type=Path)
    ma=commands.add_parser("mathematical-archive",help="seal or replay a source-free mathematical Genome sidecar")
    ma.add_argument("action",choices=("seal","open"))
    ma.add_argument("--archive",type=Path,required=True)
    ma.add_argument("--base",type=Path,required=True)
    ma.add_argument("--base-pin",required=True)
    ma.add_argument("--companion-pin",required=True)
    ma.add_argument("--selection",type=Path)
    ma.add_argument("--selection-pin")
    ma.add_argument("--recipient",action="append")
    ma.add_argument("--identity",type=Path)
    ma.add_argument("--ciphertext-pin")
    ma.add_argument("--destination",type=Path)
    mathgraph=commands.add_parser("mathematical-graph",help="recompute selected mathematical evidence relations")
    mathgraph.add_argument("--selection",type=Path,required=True)
    mathgraph.add_argument("--selection-pin",required=True)
    mathgenome=commands.add_parser("mathematical-genome",help="build or replay mathematical companion to existing unified Genome")
    mathgenome.add_argument("action",choices=("build","verify"))
    mathgenome.add_argument("--selection",type=Path,required=True)
    mathgenome.add_argument("--selection-pin",required=True)
    mathgenome.add_argument("--base",type=Path,required=True)
    mathgenome.add_argument("--base-pin",required=True)
    mathgenome.add_argument("--manifest",type=Path,required=True)
    mathgenome.add_argument("--companion-pin")
    evidence=commands.add_parser("mathematical-evidence",help="explicit admission or reverified lookup of typed research evidence")
    evidence.add_argument("action",choices=("admit","read"))
    evidence.add_argument("--task",type=Path,required=True)
    evidence.add_argument("--task-pin",required=True)
    evidence.add_argument("--authority",type=Path,required=True)
    evidence.add_argument("--authority-pin",required=True)
    evidence.add_argument("--certificate",type=Path)
    evidence.add_argument("--certificate-pin",required=True)
    evidence.add_argument("--sources",type=Path)
    evidence.add_argument("--confirm",action="store_true")
    contributions=commands.add_parser("mathematical-contributions",help="read-only signed mathematical contribution context")
    contributions.add_argument("--job",type=Path,required=True)
    contributions.add_argument("--pin",required=True)
    contributions.add_argument("--roster",type=Path,required=True)
    contributions.add_argument("--roster-pin",required=True)
    contributions.add_argument("--archive",type=Path,required=True)
    contributions.add_argument("--assignment",type=Path)
    contributions.add_argument("--assignment-pin")
    contributions.add_argument("--history",type=Path)
    contributions.add_argument("--head")
    range_read = commands.add_parser("range-observation")
    range_read.add_argument("--database",type=Path,required=True)
    range_read.add_argument("--cursor-pin",required=True)
    range_read.add_argument("--slot",type=int,required=True)
    range_read.add_argument("--canonical",action="store_true",help="recompute mathematical provenance before read-only knowledge context")
    range_read.add_argument("--frontier-report",type=Path,help="optional exported paired checkpoint; no native signature verification here")
    range_read.add_argument("--frontier-pin",help="separately retained checkpoint SHA256")
    evolution = commands.add_parser("chain-evolution")
    evolution.add_argument("--report", type=Path, required=True)
    evolution.add_argument("--report-sha256", required=True)
    econ = commands.add_parser("economic-observation")
    econ.add_argument("--port", type=int, default=8001)
    events = commands.add_parser("chain-events")
    events.add_argument("--port", type=int, default=8001)
    visual = commands.add_parser("visual-word")
    visual.add_argument("--word", required=True)
    visual.add_argument("--language", default="de")
    image = commands.add_parser("image-check")
    image.add_argument("--file", type=Path, required=True)
    image.add_argument("--expected-root")
    index = commands.add_parser("coach-index")
    index.add_argument("--file", type=Path, required=True)
    index.add_argument("--source", required=True)
    discover = commands.add_parser("coach-discover")
    discover.add_argument("--language", required=True)
    commands.add_parser("coach-archive")
    reading = commands.add_parser("coach-reading")
    reading.add_argument("--language", required=True)
    reading.add_argument("--word", required=True)
    coach = commands.add_parser("coach")
    for field in ("language", "word", "sentence"):
        coach.add_argument("--"+field, required=True)
    coach.add_argument("--preview")
    coach.add_argument("--confirm", action="store_true")
    answer = coach.add_mutually_exclusive_group()
    answer.add_argument("--choice")
    answer.add_argument("--experience")
    for name in ("demo", "memory", "immune", "counter", "syntax-review", "role-review", "role-compare", "role-holdout", "role-exam", "curiosity", "contextual-questions", "pyramid-lab", "dictionary-reverse", "numeric-index", "indexed-pyramid", "pyramid-arithmetic", "pyramid-patterns", "pyramid-symmetry", "pyramid-controls", "pyramid-review", "pyramid-archive", "pyramid-word-context", "pyramid-scan", "pyramid-discovery", "pyramid-register", "pyramid-word-network", "pyramid-word-dna", "pyramid-word-senses", "pyramid-sense-catalog", "pyramid-sense-contrast", "pyramid-sense-context-audit", "pyramid-sense-lesson", "pyramid-word-answers", "pyramid-word-preflight", "pyramid-word-review", "pyramid-word-lesson", "pyramid-word-reward", "research-control", "pyramid-decoder", "dream", "evolution", "watchdog", "integrate", "truth", "holdout", "examiner", "skills", "project-review", "specialize", "contrast", "practice", "improve", "reason", "research", "plan", "study", "number", "links", "link", "dialog", "audit", "review", "learn", "ask", "next", "proof", "history", "train", "exam"):
        p = commands.add_parser(name)
        if name in ("learn", "ask", "next"):
            p.add_argument("--language", default="de")
            p.add_argument("--sentence", required=True)
        if name in ("learn", "ask"):
            p.add_argument("--task", default="sense", choices=("sense", "pos", "intent"))
            p.add_argument("--word", default="")
        if name in ("pyramid-word-context", "pyramid-scan"):
            p.add_argument("--digits", required=True)
        if name == "pyramid-archive":
            p.add_argument("action", choices=("prepare","status","show","review"))
            p.add_argument("--report-id")
            p.add_argument("--question-id")
            p.add_argument("--decision", choices=("confirmed_observation","needs_revision","rejected"))
            p.add_argument("--note")
            p.add_argument("--confirm", action="store_true")
        if name in ("pyramid-controls", "pyramid-review"):
            p.add_argument("--trials", type=int, choices=(99,999,9999), default=9999)
        if name == "pyramid-symmetry":
            p.add_argument("--row", type=int, required=True)
        if name == "pyramid-patterns":
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--digits", required=True)
            p.add_argument("--source")
        if name == "pyramid-arithmetic":
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--digits", required=True)
            p.add_argument("--source")
        if name == "pyramid-decoder":
            p.add_argument("--slots", required=True)
            p.add_argument("--source-mode", choices=("pi","phi","hybrid"), default="hybrid")
            p.add_argument("--languages", nargs="+", choices=("de","en","la","he","el","grc","ru"), default=["de","grc","he"])
        if name == "pyramid-word-reward":
            p.add_argument("action",choices=("status","preview","record"))
            p.add_argument("--question-id")
            p.add_argument("--answer-id")
            p.add_argument("--review-id")
            p.add_argument("--language",choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word")
            p.add_argument("--sentence")
            p.add_argument("--related")
            p.add_argument("--related-language",choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--preview-id")
            p.add_argument("--confirm",action="store_true")
        if name == "pyramid-word-lesson":
            p.add_argument("action",choices=("preview","apply"))
            p.add_argument("--question-id",required=True)
            p.add_argument("--answer-id",required=True)
            p.add_argument("--review-id",required=True)
            p.add_argument("--language",required=True,choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word",required=True)
            p.add_argument("--sentence",required=True)
            p.add_argument("--related")
            p.add_argument("--related-language",choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--preview-id")
            p.add_argument("--confirm",action="store_true")
        if name == "pyramid-word-review":
            p.add_argument("action",choices=("status","decide"))
            p.add_argument("--question-id",required=True)
            p.add_argument("--answer-id",required=True)
            p.add_argument("--preflight-id")
            p.add_argument("--decision",choices=("accepted_proposal","needs_revision","rejected"))
            p.add_argument("--note")
            p.add_argument("--confirm",action="store_true")
            p.add_argument("--language",choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word")
            p.add_argument("--related")
            p.add_argument("--related-language",choices=("de","en","la","he","el","grc","ru"))
        if name == "pyramid-word-preflight":
            p.add_argument("--question-id",required=True)
            p.add_argument("--answer-id",required=True)
            p.add_argument("--language",required=True,choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word",required=True)
            p.add_argument("--related")
            p.add_argument("--related-language",choices=("de","en","la","he","el","grc","ru"))
        if name == "pyramid-word-answers":
            p.add_argument("action", choices=("status","submit","list"))
            p.add_argument("--question-id")
            p.add_argument("--report-id")
            p.add_argument("--language", choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word")
            p.add_argument("--related")
            p.add_argument("--related-language", choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--answer")
            p.add_argument("--source")
            p.add_argument("--confirm", action="store_true")
        if name == "pyramid-sense-lesson":
            p.add_argument("action",choices=("preview","apply"))
            p.add_argument("--question-id",required=True)
            p.add_argument("--answer-id",required=True)
            p.add_argument("--review-id",required=True)
            p.add_argument("--language",required=True,choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word",required=True)
            p.add_argument("--sentence",required=True)
            p.add_argument("--sense-id",required=True)
            p.add_argument("--preview-id")
            p.add_argument("--confirm",action="store_true")
        if name == "pyramid-sense-catalog":
            p.add_argument("--languages",nargs="+",choices=("de","en","la","he","el","grc","ru"))
        if name == "pyramid-word-senses":
            p.add_argument("--language",required=True,choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word",required=True)
            p.add_argument("--sentence")
        if name == "pyramid-word-dna":
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word", required=True)
            p.add_argument("--related")
            p.add_argument("--related-language", choices=("de","en","la","he","el","grc","ru"))
        if name == "pyramid-word-network":
            p.add_argument("--languages", nargs="+", choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--word")
        if name in ("pyramid-discovery","pyramid-register"):
            if name == "pyramid-register":
                p.add_argument("action", choices=("next","status","show","catalog"))
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--source")
            p.add_argument("--after-code", default="" if name=="pyramid-discovery" else None)
            p.add_argument("--snapshot")
        if name == "indexed-pyramid":
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--source")
            p.add_argument("--digits")
            p.add_argument("--after-code", default="")
            p.add_argument("--snapshot")
        if name == "numeric-index":
            p.add_argument("action", choices=("build","status","lookup"))
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--source")
            p.add_argument("--pages", type=int, default=1)
            p.add_argument("--digits")
            p.add_argument("--after-line", type=int, default=0)
        if name == "dictionary-reverse":
            p.add_argument("--language", required=True, choices=("de","en","la","he","el","grc","ru"))
            p.add_argument("--source")
            p.add_argument("--after-line", type=int, default=0)
            p.add_argument("--digits")
        if name == "pyramid-lab":
            mode = p.add_mutually_exclusive_group()
            mode.add_argument("--word")
            mode.add_argument("--digits")
            p.add_argument("--system", choices=("latin-ordinal","russian-ordinal","gr","he"))
        if name in ("number", "links"):
            p.add_argument("--word", required=name == "number")
            p.add_argument("--language", required=name == "number")
        if name == "links":
            p.add_argument("--proof", type=int)
            p.add_argument("--total", type=int)
            p.add_argument("--history", action="store_true")
        if name == "link":
            for key in ("subject", "predicate", "value", "source", "locator"):
                p.add_argument("--" + key, required=True)
            p.add_argument("--language", default="de")
            p.add_argument("--target-language")
            p.add_argument("--sentence", default="")
            p.add_argument("--focus", default="")
            p.add_argument("--stance", choices=("supports", "denies", "withdraw"), default="supports")
        if name == "immune":
            group = p.add_mutually_exclusive_group(required=True)
            group.add_argument("--demo", action="store_true")
            group.add_argument("--file", type=Path)
            p.add_argument("--expected-digest")
        if name == "project-review":
            from knowledge import project_review
            p.add_argument("--project", choices=tuple(project_review.PROJECTS), required=True)
            p.add_argument("--language", default="de")
        if name in ("skills", "specialize", "project-review"):
            p.add_argument("--demo", action="store_true")
            p.add_argument("--preflight", type=Path)
            p.add_argument("--preflight-sha256")
            p.add_argument("--grade", type=Path)
            p.add_argument("--grade-sha256")
        if name == "contrast":
            mode = p.add_mutually_exclusive_group()
            mode.add_argument("--learned", action="store_true")
            mode.add_argument("--semantic", action="store_true")
            mode.add_argument("--syntax", action="store_true", help="Inspect German article cases and dictionary coverage")
            mode.add_argument("--role-questions", action="store_true", help="Find contrastive context questions from active lessons")
            mode.add_argument("--role-check", action="store_true", help="Check sensitivity of V12 role suggestions")
            p.add_argument("--cue", help="One extra context word for --role-check")
            mode.add_argument("--role-meaning", action="store_true", help="Compare reviewed roles with active sense lessons")
            mode.add_argument("--roles", action="store_true", help="Review German noun positions around a verb")
            mode.add_argument("--expanded", action="store_true", help="Compare V4 and V5 on known cases or one query")
            mode.add_argument("--pivot", action="store_true", help="Review German cues via English noun glosses")
            p.add_argument("--word")
            p.add_argument("--sentence")
        if name == "practice":
            p.add_argument("--demo", action="store_true")
            p.add_argument("--file", type=Path)
            p.add_argument("--review", type=int)
            p.add_argument("--plan-sha256")
            p.add_argument("--source")
        if name == "specialize":
            p.add_argument("--track")
            p.add_argument("--language")
        if name == "examiner":
            p.add_argument("--demo", action="store_true")
            p.add_argument("--questions", type=Path)
            p.add_argument("--answers", type=Path)
            p.add_argument("--rubric", type=Path)
        if name == "role-exam":
            p.add_argument("stage", choices=("prepare", "predict", "grade", "analyze", "plan", "exercises", "plausibility", "relations", "gaps", "pivots", "alignment", "definitions", "paths", "convergence", "continuity", "deepen", "gain", "prioritize", "phrases", "composition"))
            p.add_argument("--exam-id", required=True)
            p.add_argument("--transfer", action="store_true", help="Separate V36 German negation trial")
            p.add_argument("--export-practice", action="store_true")
            p.add_argument("--limit", type=int, help="Maximum plan tasks")
            p.add_argument("--minutes", type=int, help="Plan review budget")
            p.add_argument("--deep-limit", type=int, help="Maximum additional reviews")
            p.add_argument("--deep-minutes", type=int, help="Additional review minutes")
            p.add_argument("--queue-limit", type=int, help="Maximum combined Curiosity tasks")
            p.add_argument("--queue-minutes", type=int, help="Combined Curiosity review minutes")
            p.add_argument("--word")
            p.add_argument("--source")
            p.add_argument("--prediction-sha256")
        if name in ("holdout", "role-holdout"):
            p.add_argument("--demo", action="store_true")
            p.add_argument("--questions", type=Path)
            p.add_argument("--question-sha256")
            p.add_argument("--answer-sha256")
            p.add_argument("--predictions", type=Path)
            p.add_argument("--prediction-sha256")
            p.add_argument("--answers", type=Path)
        if name in ("counter", "truth"):
            p.add_argument("--demo", action="store_true")
            p.add_argument("--word")
        if name == "role-compare":
            p.add_argument("--word", required=True)
            p.add_argument("--sentence", action="append", required=True, help="Repeat for 2–12 distinct queries")
        if name in ("syntax-review", "role-review"):
            p.add_argument("--word", required=True)
            p.add_argument("--sentence", required=True)
            p.add_argument("--source", help="Interactively review one local question")
            p.add_argument("--history", action="store_true")
        if name == "curiosity":
            reuse = p.add_mutually_exclusive_group()
            reuse.add_argument("--auto-review", action="store_true", help="Find replayable local syntax reviews")
            reuse.add_argument("--reviewed-from", help="Replay local German syntax reviews from this sentence")
            p.add_argument("--syntax", action="store_true", help="Include local German syntax questions")
            p.add_argument("--word")
            p.add_argument("--sentence")
        if name in ("curiosity", "dream"):
            p.add_argument("--demo", action="store_true")
            p.add_argument("--limit", type=int, default=12)
            p.add_argument("--minutes", type=int, default=60)
        if name == "integrate":
            p.add_argument("--demo", action="store_true")
            p.add_argument("--candidate", type=Path)
            p.add_argument("--scenario", type=Path)
            p.add_argument("--expected-digest")
        if name == "watchdog":
            group = p.add_mutually_exclusive_group()
            group.add_argument("--demo", action="store_true")
            group.add_argument("--file", type=Path)
        if name == "evolution":
            p.add_argument("--demo", action="store_true")
            p.add_argument("--parent", type=Path)
            p.add_argument("--parent-sha256")
        if name in ("memory", "immune", "counter", "curiosity", "dream", "evolution", "integrate", "truth"):
            p.add_argument("--expected-links", help="require this link ledger head")
        if name == "improve":
            group = p.add_mutually_exclusive_group()
            group.add_argument("--demo", action="store_true")
            group.add_argument("--file", type=Path)
        if name == "reason":
            p.add_argument("--review-as")
        if name in ("reason", "research"):
            p.add_argument("--word")
        if name == "study":
            p.add_argument("--source", required=True)
            p.add_argument("--review", action="store_true")
            p.add_argument("--pick", type=int, default=1)
        if name == "dialog":
            p.add_argument("--source", required=True)
            p.add_argument("--sandbox", action="store_true")
        if name == "ask":
            p.add_argument("--dictionary", action="store_true")
        if name in ("learn", "proof", "history"):
            p.add_argument("--id", required=True)
        if name == "learn":
            choice = p.add_mutually_exclusive_group(required=True)
            choice.add_argument("--label")
            choice.add_argument("--sense-id")
            p.add_argument("--source", required=True)
        if name in ("train", "exam"):
            p.add_argument("--file", type=Path, required=True)
    try:
        print(json.dumps(run(parser.parse_args()), ensure_ascii=False, indent=2))
    except (ValueError, sqlite3.Error, OSError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
