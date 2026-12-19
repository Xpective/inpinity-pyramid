"""One local, explicitly confirmed observation per V14 question and reviewer."""
from knowledge import learning_core, role_check, role_questions, syntax_review
from pyramid_language import commitment

START = commitment(["role-review-de-v15", 1])
POLICY = dict(kind="role-review-de-v15", parent=commitment(role_questions.POLICY),
              ledger=START, scope="exact_query", automatic_learning=False)


def prompt(report, prior, word, sentence):
    question, choices = report["question"], {}
    kind = "role_example"
    if report["options"]:
        choices = {"cue:" + o["cue"]: o["cue"] for o in report["options"]}
        choices.update(both="beide", neither="keiner", unclear="unklar")
    elif prior["reason"] == "ambiguous_case":
        kind = "case_choice"
        choices = {"subject:" + r["subject"]: r["subject"] for r in prior["syntax"]["readings"]}
        choices.update(unclear="unklar")
    elif prior["reason"] == "negation_scope":
        kind = "negation_scope"
    elif prior["reason"] in ("need_distinct_partners", "need_unambiguous_role"):
        reading = prior["syntax"]["readings"][0]
        role = "Subjekt" if reading["focus_role"] == "subject" else "Objekt"
        question = (f"Kennst du zu „{sentence}“ einen weiteren Satz mit „{prior['syntax']['verb']}“ "
                    f"und „{word}“ eindeutig als {role}, mit einem anderen Satzpartner?")
    return kind, question, choices


def get_answer(choices, read, write):
    if not choices:
        return read("Prüfnotiz oder Enter zum Abbrechen > ").strip()
    options = list(choices)
    for i, label in enumerate(choices.values(), 1):
        write(f"{i}. {label}")
    while True:
        pick = read("Nur die Nummer oder Enter zum Abbrechen > ").strip()
        if not pick:
            return ""
        if pick in map(str, range(1, len(options)+1)):
            return options[int(pick)-1]
        write(f"Bitte eine Zahl von 1 bis {len(options)} eingeben.")


def run(path, db, args, read=input, write=print):
    if args.history and args.source is not None:
        raise ValueError("history is read-only")
    core, prior, report = role_questions.prepare(path, db, args)
    store = path.with_name("role-reviews.sqlite")
    head, rows = syntax_review.ledger(store, start=START)
    return evaluate(core, prior, report, args, head, rows, editor=(path, db, read, write))


def evaluate(core, prior, report, args, head, rows, *, editor=None):
    kind, question, choices = prompt(report, prior, args.word, args.sentence)
    query = commitment([args.word, args.sentence])
    scope = commitment([START, query])
    task = dict(id=commitment([POLICY, query, kind, question, list(choices)]), scope=scope)
    pin = report["report_sha256"]
    status, active = syntax_review.active(rows, task, pin)
    decision = "preview"
    if editor and question and args.source is not None:
        path, db, read, write = editor
        store = path.with_name("role-reviews.sqlite")
        source = learning_core.checked(args.source, 128)
        write(question)
        decision = "skipped"
        answer = get_answer(choices, read, write)
        if answer:
            locator = read("Kontext oder Begründung > ").strip()
            event = dict(query=query, scope=scope, question=task["id"], kind=kind,
                         source=source, answer=answer, locator=locator, evidence=pin)
            syntax_review.validate(event)
            if event in active:
                decision = "unchanged"
            else:
                for old in active:
                    write(f"Bisher von {old['source']} — {old['answer']}")
                write(f"{source} — {choices.get(answer, answer)} — {locator}")
                if read("Lokal im Klartext speichern? [ja/N] > ").strip().lower() == "ja":
                    if role_questions.run(path, db, args)["report_sha256"] != pin:
                        raise ValueError("role evidence changed")
                    head, rows = syntax_review.ledger(store, event, head, start=START)
                    status, active = syntax_review.active(rows, task, pin)
                    decision = "saved"
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), query=query,
                lesson_head=core.head, evidence=pin, head=head, version=len(rows),
                decision=decision, question=question, choices=list(choices.values()),
                status=status if question or active else "no_question",
                answers=[dict(source=e["source"], answer=e["answer"], locator=e["locator"])
                         for e in active], suggestion=None, declared_subject=None,
                reason="no_question" if not question else status, activated=False,
                automatic_learning=False, requires_human_review=True, independent_exam=False,
                source_verified=False, privacy="local_plaintext")
    if question and status == "recorded":
        value = active[0]["answer"]
        if not choices:
            body["reason"] = "note_only"
        elif value not in choices:
            raise ValueError("invalid stored choice")
        elif value.startswith("cue:"):
            result = role_check.check(core, prior, args.word, args.sentence, choices[value])
            body.update(reason=result["reason"], suggestion=result["suggestion"],
                        cue_evidence=result["cue_evidence"], check_sha256=result["report_sha256"])
        elif value.startswith("subject:"):
            body.update(reason="declared_reading", declared_subject=choices[value])
        else:
            body["reason"] = value
    if args.history:
        body["history"] = [dict(version=i, **row) for i, row in enumerate(rows, 1)
                           if row["query"] == query]
    return dict(body, report_sha256=commitment(body))
