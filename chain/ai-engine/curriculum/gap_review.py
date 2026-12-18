"""Generate review tasks without treating overlapping OCR windows as votes."""
import re
from collections import Counter, defaultdict

from dictionaries.normalization import normalize
from pyramid_language import commitment


def _reference(task):
    """Flag possible cross-references. OCR often renders s. as f."""
    offset = task["start"] - task["context_start"]
    before = task["context"][:offset]
    after = task["context"][offset + len(task["surface"]):]
    return bool(re.match(r"\s*\.", after) and re.search(
        r"(?:\bzu|\b[sf]\.(?:\s+[\w-]+,){0,3})\s*$", before, re.I))


def _clusters(tasks):
    """Merge overlapping windows only within a single source, page and spelling."""
    buckets = defaultdict(list)
    seen = set()
    for task in tasks:
        body = {k: v for k, v in task.items() if k != "id"}
        if commitment(body) != task["id"] or task["id"] in seen:
            raise ValueError("invalid or duplicate OCR task")
        seen.add(task["id"])
        offset = task["start"] - task["context_start"]
        if (offset < 0 or task["end"] - task["start"] != len(task["surface"])
                or task["context"][offset:offset+len(task["surface"])] != task["surface"]):
            raise ValueError("invalid focus offset")
        ref = task["ref"]
        buckets[task["word"], ref["pdf_sha256"], ref["page"], commitment(ref)].append(task)
    for key in sorted(buckets):
        cluster = []
        end = -1
        for task in sorted(buckets[key], key=lambda x: (x["context_start"], x["start"], x["id"])):
            start = task["context_start"]
            if cluster and start >= end:
                yield cluster
                cluster = []
            end = max(end, start + len(task["context"]))
            cluster.append(task)
        if cluster:
            yield cluster


def _case(route, cluster):
    references = [t["id"] for t in cluster if _reference(t)]
    near = [t["id"] for t in cluster if t["id"] in route["nearby_task_ids"]]
    if route["status"] == "english_pos_mismatch":
        reason = "pos_mismatch"
        prompt = "Welche Wortart belegt die Quelle und welche Übersetzung passt dazu?"
    elif route["status"] != "noun_candidate_for_review":
        reason = "incomplete_listing"
        prompt = "Welche Angaben fehlen, um die Wortbedeutung zuzuordnen?"
    elif references:
        reason = "possible_reference"
        prompt = "Verweist die Stelle auf ein anderes Stichwort? Wo beginnt der nächste Eintrag?"
    elif near:
        reason = "check_same_entry"
        prompt = "Steht das Zielwort als Bedeutung im selben Wörterbucheintrag?"
    else:
        reason = "no_target_in_window"
        prompt = "Welchen Eintrag oder Seitenverweis braucht die Prüfung noch?"
    item = {"word": route["word"], "target": route["de"], "route_id": commitment(route),
            "ref": cluster[0]["ref"], "source_ids": [t["id"] for t in cluster],
            "reference_flags": references, "near_target": near, "reason": reason, "prompt": prompt,
            "contexts": [{"start": t["start"], "context_start": t["context_start"],
                          "text": t["context"]} for t in cluster]}
    return {"id": commitment(item), **item}


def build(parent):
    clusters = list(_clusters(parent["scan"]["tasks"]))
    tasks = [_case(route, c) for route in parent["routes"] for c in clusters
             if c[0]["word"] == route["word"]]
    if len({t["id"] for t in tasks}) != len(tasks):
        raise ValueError("duplicate review task")
    return {"schema": 1, "kind": "gap-review", "parent": commitment(parent),
            "occurrences": len(parent["scan"]["tasks"]), "clusters": len(clusters),
            "tasks": tasks, "status": "review prompts only; no automatic labels"}


def review(plan, submission):
    if (not isinstance(submission, dict) or set(submission) != {"plan", "reviewer", "answers"}
            or submission["plan"] != commitment(plan)
            or not isinstance(submission["reviewer"], str)
            or not 1 <= len(submission["reviewer"].strip()) <= 128):
        raise ValueError("wrong plan or reviewer")
    pending = {t["id"]: t for t in plan["tasks"]}
    answers = submission["answers"]
    if not isinstance(answers, list) or not answers or len(answers) > len(pending):
        raise ValueError("invalid answer count")
    for a in answers:
        if (not isinstance(a, dict) or set(a) != {"id", "decision", "note"}
                or not isinstance(a["id"], str) or a["id"] not in pending
                or a["decision"] not in ("supports", "different_sense", "reference", "uncertain")
                or not isinstance(a["note"], str) or not 1 <= len(a["note"].strip()) <= 2000):
            raise ValueError("invalid or duplicate review")
        del pending[a["id"]]
    return {"schema": 1, "kind": "gap-review-submission", "plan": submission["plan"],
            "reviewer": submission["reviewer"], "answers": sorted(answers, key=lambda a: a["id"]),
            "unanswered": sorted(pending),
            "revisit": sorted(a["id"] for a in answers if a["decision"] == "uncertain"),
            "status": "declared review only; identity and conclusions unverified"}


def summary(plan):
    return {"sha256": commitment(plan), "occurrences": plan["occurrences"],
            "clusters": plan["clusters"], "tasks": len(plan["tasks"]),
            "reasons": dict(Counter(t["reason"] for t in plan["tasks"])),
            "cases": [{"word": t["word"], "page": t["ref"]["page"],
                       "occurrences": len(t["source_ids"]), "reason": t["reason"]}
                      for t in plan["tasks"]]}
