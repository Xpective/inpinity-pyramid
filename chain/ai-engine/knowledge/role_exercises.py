"""Generate unlabeled practice candidates for three German Maus exercises."""
from contextlib import closing
import sqlite3

from knowledge import holdout, immune, learning_core, practice, role_holdout, role_plan
from knowledge import role_review, syntax_contrast, syntax_review
from pyramid_language import commitment


POOLS = {
    "user": "Designer Fotograf Redakteur Techniker Entwickler Autor Mitarbeiter Journalist Kaufmann",
    "hunter": "Bussard Habicht Luchs Marder Uhu Kojote Panther Dachs Rabe Reiher",
    "contrast": "Forscher Biologe Wissenschaftler Tierarzt",
    "swap": "Wurm Schmetterling Floh Frosch Skorpion Fisch Vogel Spatz",
}
SLOTS = {"partner_sensitive": ["user", "hunter", "contrast"],
         "negation_scope": ["user", "hunter"], "need_distinct_partners": ["swap", "swap"]}
POLICY = dict(kind="role-exercises-de-v21", parent=commitment(role_plan.POLICY),
              pools=POOLS, slots=SLOTS, word="Maus", max_exams=128)


def variants(reason, slot, partner):
    if slot == "swap":
        return [f"Die Maus jagt den {partner}.", f"Der {partner} jagt die Maus."]
    verb = "jagt" if slot == "hunter" else "benutzt"
    articles = ["eine", "keine"] if reason == "negation_scope" else ["eine"]
    return [f"Der {partner} {verb} {article} Maus." for article in articles]


def exclusions(home, packet, core):
    if {q["word"] for q in packet["questions"]} != {"Maus"}:
        raise ValueError("V21 supports Maus only")
    texts = list(role_holdout.DEMO + role_holdout.PREVIOUS) + syntax_contrast.PROBES
    texts.extend(e["sentence"] for e in core.events.values() if e["language"] == "de")
    folders = [p for p in (home / "role-exams").iterdir() if p.is_dir()]
    if len(folders) > POLICY["max_exams"]:
        raise ValueError("too many local exams to screen")
    for folder in folders:
        manifest = immune.read_candidate(folder / "manifest.json")
        if not isinstance(manifest, dict):
            raise ValueError("invalid exam manifest")
        other = immune.read_candidate(folder / "questions.json")
        questions = holdout.questions_of(other, manifest.get("question_sha256"))
        texts.extend(q["sentence"] for q in questions if q["language"] == "de")
    texts.extend(q["sentence"] for q in packet["questions"])
    return {token for text in texts for token in learning_core.context("intent", "de", "", text)[1]}


def generate(conn, tasks, used, reviews):
    cache, items, groups, missing = {}, [], [], []
    for task in tasks:
        rank, reason = task["rank"], task["reason"]
        if reason not in SLOTS:
            missing.append(dict(rank=rank, reason="unsupported_task"))
            continue
        for slot in SLOTS[reason]:
            for partner in POOLS[slot].split():
                if partner.casefold() in used:
                    continue
                texts = variants(reason, slot, partner)
                if any(commitment(["Maus", text]) in reviews for text in texts):
                    continue
                parses = [syntax_contrast.analyze(conn, "Maus", text, cache) for text in texts]
                if any(p["status"] != "case_hypothesis" for p in parses):
                    continue
                if len(items) + len(texts) > practice.POLICY["max_contexts"]:
                    missing.append(dict(rank=rank, slot=slot, reason="packet_limit"))
                    break
                used.add(partner.casefold())
                numbers = []
                for text in texts:
                    number = len(items)+1
                    numbers.append(number)
                    items.append(dict(id=f"role21-{number}", language="de", word="Maus", sentence=text))
                groups.append(dict(rank=rank, reason=reason, slot=slot, numbers=numbers,
                                   roles=[p["readings"][0]["focus_role"] for p in parses]))
                break
            else:
                missing.append(dict(rank=rank, slot=slot, reason="no_eligible_partner"))
    return items, groups, missing, commitment(cache)


def run(path, home, packet, plan, export, *, assess=False, relations=False, pivots=False, alignment=False,
        definitions=False, paths=False, continuity=False, deep=None, gain=False, phrase_queue=None,
        composition=False):
    if composition and phrase_queue is None:
        raise ValueError("composition requires phrases")
    if phrase_queue is not None and not gain:
        raise ValueError("phrases requires gain")
    if gain and deep is None:
        raise ValueError("gain requires deepen")
    if deep is not None and not continuity:
        raise ValueError("deepen requires continuity")
    if continuity and not paths:
        raise ValueError("continuity requires paths")
    if paths and not (assess and definitions):
        raise ValueError("paths requires definition review")
    core = learning_core.transact(path, expected=plan["lesson_head"])[0]
    syntax_head, syntax = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    _, roles = syntax_review.ledger(path.with_name("role-reviews.sqlite"), start=role_review.START)
    used = exclusions(home, packet, core)
    db = home / "dictionaries.sqlite"
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        items, groups, missing, digest = generate(conn, plan["tasks"], used,
                                                  {e["query"] for e in syntax + roles})
        if assess:
            from knowledge import role_plausibility
            if export:
                raise ValueError("plausibility is read-only")
            file = home / "role-practice" / (packet["exam_id"] + ".json")
            review = role_plausibility.report(conn, core, syntax_head, syntax, plan, file,
                                              items, groups, digest)
            if relations or pivots or alignment or definitions:
                from knowledge import role_relations, links
                graph = links.load(path.with_name("links.sqlite"))
                result = role_relations.report(conn, graph, review)
                if pivots or alignment or definitions:
                    from knowledge import role_pivots
                    probes = role_pivots.build(conn, result)
                    if definitions:
                        from knowledge import role_definitions
                        report = role_definitions.build(conn, result, probes)
                        if paths:
                            from knowledge import role_paths
                            routes = role_paths.build(conn, report)
                            if continuity:
                                from knowledge import role_continuity
                                baseline = role_continuity.build(conn, report, routes)
                                if deep is not None:
                                    return finish_review(conn, core, graph, report, routes, baseline,
                                                         deep, gain, phrase_queue, composition)
                                return baseline
                            return routes
                        return report
                    if alignment:
                        from knowledge import role_alignment
                        return role_alignment.build(result, probes)
                    return probes
                return result
            return review
    output = None
    if items:
        output = dict(schema=1, kind="dictionary-practice", contexts=items)
        practice.contexts(output)
        if export:
            from knowledge.role_exam import save
            directory = home / "role-practice"
            directory.mkdir(mode=0o700, exist_ok=True)
            save(directory / (packet["exam_id"] + ".json"), output)
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), plan_sha256=plan["report_sha256"],
                dictionary_sha256=digest, groups=groups, missing=missing, count=len(items),
                contexts=items, packet_sha256=commitment(output) if output else None,
                exported=bool(export and items), decision="review_candidates" if items else "no_candidates",
                automatic_learning=False, activated=False, independent_exam=False,
                requires_human_review=True, plausibility_verified=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))


def finish_review(conn, core, graph, report, routes, baseline, deep, gain, phrase_queue, composition):
    from knowledge import role_deepen, role_gain
    contexts = {} if phrase_queue is not None else None
    expanded = role_deepen.build(conn, report, routes, baseline, *deep, contexts=contexts)
    if not gain:
        return expanded
    changes = role_gain.build(baseline, expanded)
    if phrase_queue is None:
        return changes
    from knowledge import role_priority, role_phrases
    queue = role_priority.build(core, graph, changes, *phrase_queue)
    cache = {}
    phrases = role_phrases.build(conn, queue, expanded, changes, contexts, cache=cache)
    if not composition:
        return phrases
    from knowledge import role_composition
    return role_composition.build(conn, phrases, contexts, cache)
