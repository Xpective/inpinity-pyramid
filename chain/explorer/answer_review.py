"""Read-only, deterministic follow-up for a saved free-text answer.

Reuse the current Curiosity/Counter-Mind flags. This does not classify truth,
verify sources, or invoke the structured-candidate immune admission preflight.
"""
import re
import unicodedata
from answer_inbox import HEX, digest, snapshot


def normalized(value):
    return " ".join(re.findall(r"\w+", unicodedata.normalize("NFKC", value).casefold()))


def contains(haystack, needle):
    return bool(needle) and (" " + needle + " ") in (" " + haystack + " ")


def validate_request(data):
    if (not isinstance(data, dict) or set(data) != {"answer_id"}
            or not isinstance(data["answer_id"], str) or not HEX.fullmatch(data["answer_id"])):
        raise ValueError("invalid answer ID")
    return data["answer_id"]


def assess(record, report):
    if record.get("id") != digest({k:v for k,v in record.items() if k != "id"}):
        raise ValueError("invalid inbox record digest")
    if record.get("status") != "pending_review":
        raise ValueError("unexpected answer status")
    if report.get("kind") != "inpinity-contextual-questions" or report.get("local_only") is not True:
        raise ValueError("invalid contextual report")
    queue = report["queue"]
    matches = [q for q in report["questions"] if q["id"] == record["task_id"] and q.get("resolved") is True]
    tasks = [t for t in queue["tasks"] if t["id"] == record["task_id"]]
    result = {"schema":1, "kind":"inpinity-answer-review", "answer_id":record["id"],
              "decision":"needs_human_review", "flags":[], "prior_review_flags":[],
              "matched_references":[], "followups":[], "source_verified":False,
              "immune_preflight":"not_run_unstructured_answer",
              "admitted":False, "learning_mutated":False, "reward_reserved":False,
              "real_payment":False}
    if (len(matches) != 1 or len(tasks) != 1
            or snapshot(report, matches[0]) != record["snapshot_sha256"]):
        result["decision"] = "stale_question"
        result["flags"] = ["question_snapshot_changed"]
        result["followups"] = ["Der Wissensstand hat sich geändert. Bitte prüfe die aktuelle Frage und den gespeicherten Beitrag erneut."]
        return result

    task, question = tasks[0], matches[0]
    kind = task["kind"]
    result["prior_review_flags"] = sorted(set(task.get("flags", [])))
    text = normalized(record["answer"] + " " + record["source"])
    for row in question["evidence"]:
        for field in ("locator", "source"):
            value = row.get(field, "")
            if isinstance(value, str) and len(normalized(value)) >= 4 and contains(text, normalized(value)):
                match = {"version":row["version"], "field":field, "value":value}
                if match not in result["matched_references"]:
                    result["matched_references"].append(match)
    if result["matched_references"]:
        result["flags"].append("existing_reference_mentioned")
        result["followups"].append("Diese Referenz kommt bereits in meinem lokalen Wissensnetz vor. Welche konkrete Passage oder zusätzliche Information stützt oder widerlegt die Aussage?")
    if not record["source"].strip():
        result["flags"].append("source_field_empty")
    if kind in ("inference_review","blocked_inference","source_check","link_conflict"):
        result["flags"].append("source_independence_not_established")
        if not result["matched_references"]:
            result["followups"].append("Welche konkrete Fundstelle oder welches Zitat belegt deine Antwort, und wie hängt es mit der Aussage zusammen?")
        result["followups"].append("Unterscheide bitte, was die Quelle tatsächlich aussagt, was daraus gefolgert wird und ob es unabhängige Belege oder Gegenbelege gibt.")
    elif kind in ("review","lesson_conflict","missing_sense","dna_drift","invalid_context"):
        result["followups"].append("Welche Wörter oder grammatischen Merkmale im Satz stützen deine Zuordnung?")
        result["followups"].append("Kannst du ein weiteres Beispiel oder einen Gegenbeispielsatz nennen, der die Zuordnung verständlich macht?")
    else:
        result["followups"].append("Welche Begründung oder überprüfbaren Beispiele helfen, die Antwort zu beurteilen?")
    result["flags"].append("human_review_required")
    return result
