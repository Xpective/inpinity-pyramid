"""Bounded review of leading noun phrases in English dictionary definitions."""
import re

from dictionaries.normalization import normalize
from knowledge import role_alignment, role_pivots, semantic_bridge
from pyramid_language import commitment


OPENING = (r"^(?:an?|any|the) ([a-z]+(?:-[a-z]+)*(?: [a-z]+(?:-[a-z]+)*){0,3}?)"
           r"(?=$|[.,;:]| (?:of|who|which|that|with|used|designed|for|in|having|belonging)\b| \()")
SKIP = {"synonym", "abbreviation", "form", "plural", "spelling", "variant", "name",
        "term", "kind", "type", "one", "part", "and", "or", "not", "no", "without"}
POLICY = dict(kind="role-definitions-de-en-v27", parent=commitment(role_alignment.POLICY),
              senses=64, glosses=3, opening=OPENING, skip=sorted(SKIP), preview=140)


def phrase(gloss):
    if not isinstance(gloss, str):
        return None
    match = re.match(OPENING, normalize(gloss))
    if match and not SKIP.intersection(match[1].split()):
        return match[1]


def inspect(db, probe, cues):
    term = probe["term"]
    limit = role_pivots.POLICY["entries"]
    entries = semantic_bridge.lookup(db, term, "en", limit + 1)
    if commitment(entries) != probe["lookup_sha256"]:
        raise ValueError("English dictionary changed since pivot lookup")
    truncated = len(entries) > limit
    groups = []
    scanned = 0
    for entry in entries[:limit]:
        if entry["pos"] != "noun" or entry["word"] != term:
            continue
        seen = {}
        truncated |= len(entry["senses"]) > POLICY["senses"]
        for i, sense in enumerate(entry["senses"][:POLICY["senses"]]):
            if sense.get("form_of") or sense.get("alt_of") or "form-of" in (sense.get("tags") or []):
                continue
            scanned += 1
            glosses = sense.get("glosses") or []
            if not isinstance(glosses, list):
                continue
            truncated |= len(glosses) > POLICY["glosses"]
            for j, gloss in enumerate(glosses[:POLICY["glosses"]]):
                head = phrase(gloss)
                if not head or head == term:
                    continue
                if gloss not in seen:
                    seen[gloss] = dict(line=entry["line"], source=entry["source"],
                                       phrase=head, preview=gloss[:POLICY["preview"]],
                                       references=[], qualifier_overlaps=cues.get(head, []))
                seen[gloss]["references"].append([i,j])
        groups.extend(seen.values())
    return dict(term=term, scanned_senses=scanned, truncated=truncated, candidates=groups)


def build(db, relations, probes):
    alignment = role_alignment.build(relations, probes)
    cues = {}
    for row in alignment["rows"]:
        for check in row["checks"]:
            for cue in check.get("qualifiers", []):
                cues.setdefault(check["term"], {}).setdefault(cue, []).append(
                    dict(word=row["word"], position=row["position"], previous=check["status"]))
    rows = [inspect(db, p, cues.get(p["term"], {})) for p in probes["pivots"]]
    groups = [c for row in rows for c in row["candidates"]]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                alignment_sha256=alignment["report_sha256"], lesson_head=alignment["lesson_head"],
                link_head=alignment["link_head"], scope="english_definition_openings",
                searched=len(rows), terms_with_candidates=sum(bool(r["candidates"]) for r in rows),
                candidate_groups=len(groups), groups_with_overlap=sum(bool(c["qualifier_overlaps"]) for c in groups),
                deferred_terms=probes["deferred_terms"], no_term_count=probes["no_term_count"], rows=rows,
                decision="human_review_required", requires_human_review=True,
                alignment_verified=False, source_verified=False, automatic_learning=False,
                activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
