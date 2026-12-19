"""Read-only preflight of an existing local word answer, never a truth classifier."""
from knowledge import pyramid_word_answers as wa, pyramid_word_dna as dna
from knowledge.pyramid_archive import checked, hash_id
from pyramid_language import commitment


def assess(record,report):
    checked(record,"answer_sha256")
    q=wa.verify_question(record["question"])
    if (record["question_id"]!=q["id"] or record["status"]!="pending_review"
            or any(record.get(k) is not v for k,v in wa.FLAGS.items())):
        raise ValueError("invalid answer record")
    checks=[dict(key="answer_integrity",status="pass",text="Gespeicherte Antwort und ursprüngliche Frage stimmen mit ihren Prüfsummen überein.")]
    current=False
    if report is not None:
        checked(report,"report_sha256")
        if (report.get("kind")!="inpinity-pyramid-word-dna" or report.get("schema")!=1
                or report.get("local_only") is not True
                or any(report.get(k) is not False for k in ("learning_mutated","consensus_mutated",
                   "reward_reserved","semantic_evidence","real_payment","source_verified"))):
            raise ValueError("unexpected word DNA report")
        matches=[x for x in report["research_questions"] if x["id"]==q["id"]]
        current=report["report_sha256"]==record["report_sha256"] and matches==[q]
    checks.append(dict(key="report_binding",status="pass" if current else "blocked",
        text="Ursprünglicher Forschungsbericht unverändert reproduziert." if current else
        "Ursprünglicher Forschungsbericht konnte nicht unverändert reproduziert werden. Keine Freigabe auf diesem Stand."))
    # The report is rebuilt internally by dna.run, which verifies Genesis,
    # archived representative slot digits and exact dictionary encodings.
    checks.append(dict(key="genesis_and_dictionary",status="pass" if current else "not_confirmed",
        text="Archivierte Ziffernfolge und zugehörige Wörterbuchreferenzen erneut abgeglichen." if current else
        "Die ursprüngliche Zuordnung ist in dieser Prüfung nicht bestätigt."))
    checks.extend([
        dict(key="answer_meaning",status="human_required",text="Freitextinhalt, mögliche Widersprüche und tatsächliche sprachliche Bedeutung müssen fachlich geprüft werden."),
        dict(key="submitted_source",status="human_required",text="Die vom Menschen angegebene Quelle oder Rechnung ist nicht unabhängig verifiziert."),
        dict(key="statistical_scope",status="not_assessed",text="Keine statistische Signifikanzprüfung; ein Zahlentreffer belegt keine Wortbedeutung."),
    ])
    result=dict(schema=1,kind="inpinity-pyramid-word-preflight",
        question_id=q["id"],answer_sha256=record["answer_sha256"],
        original_report_sha256=record["report_sha256"],
        current_report_sha256=None if report is None else report["report_sha256"],
        decision="human_review_required" if current else "blocked_stale_report",
        checks=checks,question=q,answer=record["answer"],source=record["source"],
        requires_human_review=True,source_verified=False,answer_verified=False,
        **wa.FLAGS)
    return dict(result,preflight_sha256=commitment(result))


def run(home,qid,answer_id,language,word,related=None,related_language=None):
    hash_id(qid)
    hash_id(answer_id)
    dna.validate(language,word)
    if related is not None:
        dna.validate(related_language or language,related)
    elif related_language is not None:
        raise ValueError("unexpected related language")
    record=wa.run(home,"status",qid=qid)["answer_record"]
    if record is None or record["answer_sha256"]!=answer_id:
        raise ValueError("stored answer missing or changed")
    try:
        report=dna.run(home,language,word,related,related_language)
    except (ValueError,OSError):
        # A missing or changed source is a blocker, not evidence against the answer.
        report=None
    return assess(record,report)
