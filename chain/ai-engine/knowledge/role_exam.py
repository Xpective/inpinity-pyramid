"""Private, examiner-authored German role packets for the V17 protocol."""
from contextlib import closing
import json
import re
import secrets
import sqlite3
import sys
from types import SimpleNamespace

from knowledge import examiner, holdout, immune, learning_core, role_holdout, role_review
from knowledge import sense_graph, syntax_review
from pyramid_language import commitment


def save(path, data):
    raw = json.dumps(data, ensure_ascii=False, indent=2).encode("utf-8")
    if len(raw) > immune.MAX_BYTES:
        raise ValueError("exam file too large")
    with path.open("xb") as stream:
        stream.write(raw)


def prepare(path, args, folder, read, write):
    word = learning_core.checked(args.word, 100)
    author = learning_core.checked(args.source, 128)
    core = learning_core.transact(path, expected=args.expected)[0]
    _, syntax = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    _, roles = syntax_review.ledger(path.with_name("role-reviews.sqlite"), start=role_review.START)
    reviews = {e["query"] for e in syntax + roles}
    if getattr(args, "transfer", False):
        from knowledge import role_transfer
        excluded = role_transfer.exclusions(args.home, folder)
    db = args.home / "dictionaries.sqlite"
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        senses = [n for n in sense_graph.query(conn, word, "de")["nodes"] if n["kind"] == "sense"]
    if not senses:
        raise ValueError("no dictionary senses")
    write("Nur eigene neue Sätze verwenden. Leere Eingabe beim Satz beendet die Liste.")
    expertise = learning_core.checked(read("Sprachkenntnisse > ").strip(), 256)
    sampling = learning_core.checked(read("Wie wurden die Fälle ausgewählt? > ").strip(), 256)
    questions, answers, items, seen = [], {}, [], set()
    while len(questions) < role_holdout.POLICY["max_cases"]:
        uid = f"{args.exam_id}-{len(questions)+1}"
        sentence = read(f"Satz {len(questions)+1} > ").strip()
        if not sentence:
            break
        q = dict(id=uid, task="sense", language="de", word=word, sentence=sentence)
        try:
            learning_core.checked(sentence, 256)
            tokens = learning_core.context("sense", "de", word, sentence)[1]
            if tokens in seen:
                raise ValueError("duplicate sentence")
            if getattr(args, "transfer", False):
                role_transfer.screen(core, [q], reviews, excluded)
            else:
                role_holdout.screen(core, [q], reviews)
        except ValueError as exc:
            write(f"Bitte anderen Satz eingeben ({exc}).")
            continue
        write("0. Enthaltung erwartet")
        for i, node in enumerate(senses, 1):
            gloss = " / ".join(node["sense"].get("glosses", []))
            write(f"{i}. {gloss} (Zeile {node['origin']['line']})")
        while True:
            choice = read("Erwartete Bedeutung, nur Nummer > ").strip()
            if choice in map(str, range(len(senses)+1)):
                break
            write("Ungültige Nummer.")
        reason = learning_core.checked(read("Begründung > ").strip(), 256)
        answers[uid] = senses[int(choice)-1]["id"] if choice != "0" else None
        items.append(dict(id=uid, rationale=reason, source=author, rights="original",
                          rights_reference="Author declared original example during local preparation"))
        questions.append(q)
        seen.add(tokens)
    if not questions or read(f"{len(questions)} eigene Fälle lokal im Klartext speichern? [ja/N] > ").strip() != "ja":
        return dict(decision="cancelled", activated=False)
    packet = dict(schema=1, kind="holdout-questions", exam_id=args.exam_id, author=author, questions=questions)
    key = dict(schema=1, kind="holdout-answer-key", question_sha256=commitment(packet),
               nonce=secrets.token_hex(32), answers=answers)
    rubric = dict(schema=1, kind="holdout-rubric", examiner=author, expertise=expertise,
                  sampling=sampling, items=items)
    report = examiner.prepare(packet, key, rubric, core.head)
    folder.mkdir(mode=0o700, parents=True, exist_ok=False)
    for name, data in (("questions", packet), ("answers", key), ("rubric", rubric), ("manifest", report)):
        save(folder / (name + ".json"), data)
    return report


def prompt(text):
    print(text, end="", file=sys.stderr, flush=True)
    return input()


def run(path, args, read=prompt, write=None):
    if not re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}", args.exam_id):
        raise ValueError("invalid exam ID")
    transfer = getattr(args, "transfer", False)
    if transfer and args.stage not in ("prepare", "predict", "grade"):
        raise ValueError("--transfer requires prepare, predict or grade")
    folder = args.home / ("role-transfer" if transfer else "role-exams") / args.exam_id
    assess = args.stage in ("plausibility", "relations", "gaps", "pivots", "alignment", "definitions", "paths", "convergence", "continuity", "deepen", "gain", "prioritize", "phrases", "composition")
    deep = getattr(args, "deep_limit", None), getattr(args, "deep_minutes", None)
    if args.stage in ("deepen", "gain", "prioritize", "phrases", "composition"):
        from knowledge import curiosity
        deep = (5 if deep[0] is None else deep[0], 25 if deep[1] is None else deep[1])
        curiosity.validate_budget(*deep)
    elif deep != (None, None):
        raise ValueError("--deep-limit and --deep-minutes require deepen, gain, prioritize, phrases or composition")
    else:
        deep = None
    queue = getattr(args, "queue_limit", None), getattr(args, "queue_minutes", None)
    if args.stage in ("prioritize", "phrases", "composition"):
        queue = (12 if queue[0] is None else queue[0], 60 if queue[1] is None else queue[1])
        curiosity.validate_budget(*queue)
    elif queue != (None, None):
        raise ValueError("--queue-limit and --queue-minutes require prioritize, phrases or composition")
    exercises = args.stage == "exercises"
    export = getattr(args, "export_practice", False)
    if export and not exercises:
        raise ValueError("--export-practice requires exercises")
    planning = args.stage == "plan" or exercises or assess
    limit, minutes = getattr(args, "limit", None), getattr(args, "minutes", None)
    if not planning and (limit is not None or minutes is not None):
        raise ValueError("--limit and --minutes require plan, exercises, plausibility, relations, gaps, pivots, alignment, definitions, paths, convergence, continuity, deepen, gain, prioritize, phrases or composition")
    if args.stage == "prepare":
        if not args.word or not args.source or args.prediction_sha256 or folder.exists():
            raise ValueError("prepare requires --word, --source and a fresh exam ID")
        try:
            return prepare(path, args, folder, read, write or (lambda s: print(s, file=sys.stderr)))
        except EOFError:
            return dict(decision="cancelled", activated=False)
    grading = planning or args.stage in ("grade", "analyze")
    if args.source or args.word or grading != (args.prediction_sha256 is not None):
        raise ValueError("use --prediction-sha256 only and always for grade, analyze, plan, exercises, plausibility, relations, gaps, pivots, alignment, definitions, paths, convergence, continuity, deepen, gain, prioritize, phrases or composition")
    manifest = immune.read_candidate(folder / "manifest.json")
    if not isinstance(manifest, dict):
        raise ValueError("invalid exam manifest")
    holdout.require_pin({k: v for k, v in manifest.items() if k != "report_sha256"},
                        manifest.get("report_sha256"), "manifest")
    head = manifest.get("lesson_head")
    if args.expected is not None and head != args.expected:
        raise ValueError("lesson head mismatch")
    questions = folder / "questions.json"
    packet = immune.read_candidate(questions)
    if not isinstance(packet, dict) or packet.get("exam_id") != args.exam_id:
        raise ValueError("exam ID mismatch")
    predictions = folder / "predictions.json"
    request = SimpleNamespace(demo=False, expected=head, questions=questions,
                              question_sha256=manifest.get("question_sha256"),
                              answer_sha256=manifest.get("answer_key_sha256"),
                              predictions=predictions if grading else None,
                              prediction_sha256=args.prediction_sha256,
                              answers=folder / "answers.json" if grading else None)
    result = role_holdout.run(path, args.home / "dictionaries.sqlite", request,
                              analyze=planning or args.stage == "analyze", transfer=transfer)
    if grading:
        rubric = immune.read_candidate(folder / "rubric.json")
        if examiner.prepare(packet, immune.read_candidate(request.answers), rubric, head) != manifest:
            raise ValueError("examiner preflight changed")
        if planning:
            from knowledge import role_plan
            plan = role_plan.build(result, 12 if limit is None else limit, 60 if minutes is None else minutes)
            if exercises or assess:
                from knowledge import role_exercises
                review = role_exercises.run(path, args.home, packet, plan, export, assess=assess,
                                            relations=args.stage in ("relations", "gaps"),
                                            pivots=args.stage == "pivots",
                                            alignment=args.stage == "alignment",
                                            definitions=args.stage in ("definitions", "paths", "convergence", "continuity", "deepen", "gain", "prioritize", "phrases", "composition"),
                                            paths=args.stage in ("paths", "convergence", "continuity", "deepen", "gain", "prioritize", "phrases", "composition"),
                                            continuity=args.stage in ("continuity", "deepen", "gain", "prioritize", "phrases", "composition"), deep=deep,
                                            gain=args.stage in ("gain", "prioritize", "phrases", "composition"),
                                            phrase_queue=queue if args.stage in ("phrases", "composition") else None,
                                            composition=args.stage == "composition")
                if args.stage == "prioritize":
                    from knowledge import role_priority
                    return role_priority.run(path, review, *queue)
                if args.stage == "convergence":
                    from knowledge import role_convergence
                    return role_convergence.build(review)
                if args.stage == "gaps":
                    from knowledge import role_gaps
                    return role_gaps.build(review)
                return review
            return plan
    else:
        save(predictions, result)
    return result
