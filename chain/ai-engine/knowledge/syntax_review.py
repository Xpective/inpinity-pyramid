"""Local V8 annotations, isolated from prediction, dictionaries and the link ledger."""
from contextlib import closing
import json
import sqlite3

from knowledge import learning_core, syntax_contrast as syntax, syntax_questions
from pyramid_language import commitment

START = commitment(["syntax-review-de-v9", 1])
FIELDS = {"query", "scope", "question", "kind", "source", "answer", "locator", "evidence"}


def validate(event):
    if not isinstance(event, dict) or set(event) != FIELDS or event["kind"] not in syntax_questions.RULES:
        raise ValueError("invalid review record")
    for field in FIELDS:
        learning_core.checked(event[field], 512 if field in ("answer", "locator") else 128)


def ledger(path, event=None, expected=None, *, start=START):
    if event is not None:
        validate(event)
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    head, rows = start, []
    if event is None and not path.exists():
        return head, rows
    uri = path.resolve().as_uri() + ("?mode=ro" if event is None else "?mode=rwc")
    with closing(sqlite3.connect(uri, uri=True)) as db, db:
        db.execute("BEGIN" if event is None else "BEGIN IMMEDIATE")
        if event is not None:
            db.execute("CREATE TABLE IF NOT EXISTS reviews(seq INTEGER PRIMARY KEY, payload TEXT, head TEXT)")
        for seq, payload, pin in db.execute("SELECT seq,payload,head FROM reviews ORDER BY seq"):
            item = json.loads(payload)
            validate(item)
            head = commitment([head, seq, item])
            if seq != len(rows)+1 or pin != head:
                raise ValueError("review replay mismatch")
            rows.append(item)
        if event is not None:
            if expected != head or len(rows) >= learning_core.LIMIT:
                raise ValueError("review changed or full")
            seq = len(rows)+1
            head = commitment([head, seq, event])
            db.execute("INSERT INTO reviews VALUES(?,?,?)", (seq, json.dumps(event), head))
            rows.append(event)
    return head, rows


def prepare(core, db, word, sentence):
    report = syntax.run(core, db, word, sentence)
    return report, review_tasks(report)


def review_tasks(report):
    word = report["word"]
    row = report["rows"][0]
    sentence = row["sentence"]
    tasks = []
    for task in syntax_questions.questions(report).values():
        refs, kind = task["references"], task["kind"]
        if kind == "dictionary_check" and refs not in row["syntax"]["issues"]:
            continue  # An issue in a different training sentence cannot patch this query.
        scope = commitment(["syntax-review-v9", word, sentence, kind,
                            refs.get("term"), refs.get("expected")])
        options = []
        if kind == "case_choice":
            options = [r["subject"] for r in row["syntax"]["readings"]] + ["unbestimmt"]
        if kind == "dictionary_check" and refs["reason"] == "missing_entry":
            options = [refs["expected"], "unbestimmt"]
        tasks.append(dict(scope=scope, id=task["id"], kind=kind, question=task["question"],
                          options=options, refs=refs, priority=task["priority"]))
    return sorted(tasks, key=lambda x: (-x["priority"], x["id"]))


def active(rows, task, evidence):
    latest = {e["source"]: e for e in rows if e["scope"] == task["scope"]}
    if not latest:
        return "open", []
    if any(e["evidence"] != evidence or e["question"] != task["id"] for e in latest.values()):
        return "recheck", list(latest.values())
    values = {e["answer"] for e in latest.values()}
    if len(values) > 1:
        return "disagreement", list(latest.values())
    return "recorded", list(latest.values())


def run(path, db, args, read=input, write=print):
    query = commitment([args.word, args.sentence])
    store = path.with_name("syntax-reviews.sqlite")
    core = learning_core.transact(path, expected=args.expected)[0]
    report, tasks = prepare(core, db, args.word, args.sentence)
    pin = report["report_sha256"]
    head, rows = ledger(store)
    decision = "preview"
    if args.source is not None:
        source = learning_core.checked(args.source, 128)
        if args.history:
            raise ValueError("history is read-only")
        decision = "skipped"
        for i, t in enumerate(tasks, 1):
            write(f"{i}. {t['question']} [{active(rows, t, pin)[0]}]")
        pick = read("Frage Nr. oder Enter zum Abbrechen > ").strip() if tasks else ""
        if pick:
            if pick not in [str(i) for i in range(1, len(tasks)+1)]:
                raise ValueError("invalid question number")
            t = tasks[int(pick)-1]
            for i, opt in enumerate(t["options"], 1):
                write(f"{i}. {opt}")
            answer = read("Antwortnummer (nur Ziffern) > " if t["options"] else "Antwort als Prüfnotiz > ").strip()
            if t["options"]:
                while answer not in [str(i) for i in range(1, len(t["options"])+1)]:
                    write(f"Bitte nur eine Zahl von 1 bis {len(t['options'])} eingeben.")
                    answer = read("Antwortnummer (nur Ziffern) > ").strip()
                answer = t["options"][int(answer)-1]
            locator = read("Fundstelle oder Begründung > ").strip()
            event = dict(query=query, scope=t["scope"], question=t["id"], kind=t["kind"], source=source,
                         answer=answer, locator=locator, evidence=pin)
            validate(event)
            _, prior = active(rows, t, pin)
            if event in prior:
                decision = "unchanged"
            else:
                for old in prior:
                    write(f"Bisher von {old['source']} — {old['answer']}")
                write(f"{t['question']} → {answer} ({source}, {locator})")
                if read("Lokal im Klartext speichern? [ja/N] > ").strip().lower() == "ja":
                    fresh = learning_core.transact(path, expected=core.head)[0]
                    if prepare(fresh, db, args.word, args.sentence)[0]["report_sha256"] != pin:
                        raise ValueError("syntax evidence changed")
                    head, rows = ledger(store, event, head)
                    decision = "saved"
    original = report["rows"][0]["syntax"]
    cache, checks, subject = {}, [], None
    for task in tasks:
        status, events = active(rows, task, pin)
        checks.append(dict(question=task["question"], kind=task["kind"], status=status,
                           answers=[dict(source=e["source"], answer=e["answer"], locator=e["locator"])
                                    for e in events]))
        if status != "recorded":
            continue
        value = events[0]["answer"]
        refs = task["refs"]
        if task["kind"] == "dictionary_check" and refs["reason"] == "missing_entry" and value == refs["expected"]:
            cache[refs["term"]] = [dict(pos=value)]
        if task["kind"] == "case_choice" and value != "unbestimmt":
            subject = value
    replay = original
    if cache:
        with closing(sqlite3.connect(db.resolve().as_uri()+"?mode=ro", uri=True)) as conn:
            conn.execute("BEGIN")
            replay = syntax.analyze(conn, args.word, args.sentence, cache)
    if subject:
        replay = dict(original, status="declared_reading",
                      readings=[r for r in original["readings"] if r["subject"] == subject])
    body = dict(kind="syntax-review-de-v9", decision=decision, lesson_head=core.head,
                version=len(rows), head=head, evidence=pin, checks=checks,
                original=original, conditional_replay=replay, declared_subject=subject,
                activated=False, source_verified=False, privacy="local_plaintext")
    if args.history:
        body["history"] = [dict(version=i, **e) for i, e in enumerate(rows, 1)
                           if e["query"] == query]
    return dict(body, report_sha256=commitment(body))
