"""Opt-in local questions from V7 observations, sharing the Curiosity budget."""
from knowledge import curiosity, learning_core, links, syntax_contrast
from pyramid_language import commitment

RULES = {"dictionary_check": (82, 5), "negation_scope": (78, 5),
         "case_choice": (76, 5), "structure_check": (72, 5), "role_example": (68, 5)}
POLICY = dict(kind="syntax-curiosity-de-v8", base=commitment(curiosity.POLICY),
              syntax=commitment(syntax_contrast.POLICY), rules=RULES, templates=1)


def questions(report):
    tasks = {}
    word = report["word"]

    def add(kind, prompt, refs, flags=()):
        priority, minutes = RULES[kind]
        uid = commitment([POLICY["kind"], kind, refs, prompt])
        tasks[uid] = dict(id=uid, kind=kind, priority=priority, estimated_review_minutes=minutes,
                          question=prompt, references=refs, flags=sorted(set(flags)),
                          requires_human_review=True)

    def dictionary(issue):
        term = issue["term"]
        pos = {"noun": "Substantiv", "verb": "Verb"}[issue["expected"]]
        if issue["reason"] == "entry_limit":
            prompt = f"Welche Einträge für „{term}“ müssen über das Suchlimit hinaus geprüft werden?"
        else:
            prompt = f"Welche Quelle belegt „{term}“ als {pos} im Deutschen?"
        add("dictionary_check", prompt, issue, [issue["reason"]])

    for lesson in report["lesson_checks"]:
        for issue in lesson["issues"]:
            dictionary(issue)
    for row in report["rows"]:
        text, syntax = row["sentence"], row["syntax"]
        refs = dict(sentence_sha256=commitment(text), v6_sha256=row["v6_sha256"])
        for issue in syntax["issues"]:
            dictionary(issue)
        if syntax["negation_markers"]:
            markers = ", ".join(syntax["negation_markers"])
            add("negation_scope", f"Was wird in „{text}“ durch „{markers}“ verneint?",
                refs, ["scope_unverified"])
        status = syntax["status"]
        if status == "ambiguous_case":
            first, second = (r["subject"] for r in syntax["readings"])
            add("case_choice", f"Welches Wort ist in „{text}“ als Subjekt gemeint, "
                f"„{first}“ oder „{second}“? Ist das ohne Kontext entscheidbar?",
                refs, ["article_ambiguity"])
        elif status == "case_hypothesis":
            if syntax["negation_markers"]:
                continue
            if row["v6_reason"] in ("opposite_position_only", "need_distinct_partners", "unsupported_frame"):
                role = {"object": "Objekt", "subject": "Subjekt"}[syntax["readings"][0]["focus_role"]]
                add("role_example", f"Welche Bedeutung hat „{word}“ in „{text}“? "
                    f"Gibt es einen weiteren Satz mit „{syntax['verb']}“ und „{word}“ als {role}?",
                    refs, [row["v6_reason"], "conditional_case"])
        elif status not in ("check_dictionary", "declared_reading"):
            add("structure_check", f"Wie lässt sich „{text}“ in einem einfachen Aktivsatz ausdrücken?",
                refs, [status])
    return tasks


def run(path, db, args):
    curiosity.validate_budget(args.limit, args.minutes)
    core = learning_core.transact(path, expected=args.expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=args.expected_links)
    if getattr(args, "auto_review", False):
        from knowledge import review_search
        return review_search.plan(core, graph, path, db, args)
    if getattr(args, "reviewed_from", None) is not None:
        from knowledge import reviewed_syntax
        return reviewed_syntax.plan(core, graph, path, db, args)
    report = syntax_contrast.run(core, db, args.word, args.sentence)
    tasks = questions(report)
    metadata = dict(syntax_sha256=report["report_sha256"], syntax_candidates=len(tasks),
                    mode="known_development_cases" if args.word is None else "local_query",
                    independent_exam=False, contains_local_text=True, omitted_lessons=report["omitted"])
    return curiosity._plan(core, graph, args.limit, args.minutes, tasks, POLICY, metadata)
