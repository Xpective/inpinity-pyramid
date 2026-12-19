"""Read-only inventory of evidence gaps in the bounded V23 view."""
from collections import defaultdict

from knowledge import role_relations
from pyramid_language import commitment


POLICY = dict(kind="role-gaps-de-v24", parent=commitment(role_relations.POLICY),
              order=["contested", "review_negation", "no_exact_claim", "local_denial", "local_support"],
              sense_reference="one_based_position_in_v23_word")


def lexical(word, entry, cases):
    senses = entry["senses"]
    missing = {field: [i for i, sense in enumerate(senses, 1) if not sense.get(field)]
               for field in role_relations.POLICY["fields"]}
    questions = []
    if entry["truncated"]:
        questions.append("Welche weiteren Einträge oder Beziehungen fehlen im begrenzten Auszug?")
    if not senses:
        questions.append("Welche Quelle belegt dieses Substantiv?")
    if len(senses) > 1:
        questions.append("Welche Lesart passt jeweils zum Satz?")
    if missing["hypernyms"]:
        questions.append("Welcher Oberbegriff ist für die jeweilige Lesart belegt?")
    if missing["synonyms"]:
        questions.append("Gibt es ein belegtes Synonym für die jeweilige Lesart?")
    return dict(word=word, cases=sorted(cases), visible_senses=len(senses),
                truncated=entry["truncated"], missing=missing, questions=questions)


def event(row):
    direction = " → ".join([row["subject"].capitalize(), row["verb"], row["object"].capitalize()])
    prompts = {
        "contested": "Wie erklären sich die widersprüchlichen lokalen Aussagen?",
        "review_negation": "Was wird verneint und bleibt die Wortbedeutung gleich?",
        "no_exact_claim": "Welche Quelle belegt diese Handlung in dieser Richtung im konkreten Satz?",
        "local_support": "Welche unabhängige Quelle bestätigt die lokale Aussage?",
        "local_denial": "Worauf stützt sich der lokale Widerspruch?"
    }
    status = row["status"]
    return dict(number=row["number"], status=status, direction=direction,
                negated=row["negated"], exact_missing=row["exact_count"] == 0,
                general_count=row["general_count"], reverse_count=row["reverse_count"],
                question=prompts[status])


def build(review):
    parent = {k: v for k, v in review.items() if k != "report_sha256"}
    if (review["kind"] != role_relations.POLICY["kind"] or review["policy_sha256"] != POLICY["parent"]
            or commitment(parent) != review.get("report_sha256")):
        raise ValueError("invalid V23 relations report")
    cases = defaultdict(set)
    events = []
    for row in review["rows"]:
        for key in ("subject", "object"):
            cases[row[key]].add(row["number"])
        events.append(event(row))
    events.sort(key=lambda e: (POLICY["order"].index(e["status"]), e["number"]))
    words = [lexical(w, review["vocabulary"][w], cases[w]) for w in sorted(cases)]
    counts = {field: sum(len(w["missing"][field]) for w in words)
              for field in role_relations.POLICY["fields"]}
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                relations_sha256=review["report_sha256"], lesson_head=review["lesson_head"],
                link_head=review["link_head"], scope="visible_v23_candidates_and_local_claims",
                total=len(events), exact_missing_count=sum(e["exact_missing"] for e in events),
                visible_senses=sum(w["visible_senses"] for w in words),
                missing_by_field=counts, sense_reference=POLICY["sense_reference"],
                vocabulary=words, events=events, decision="human_review_required",
                requires_human_review=True, source_verified=False, automatic_learning=False,
                activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
