"""Review explicit gloss qualifiers against visible English sense links."""
from collections import Counter
import re

from dictionaries.normalization import normalize
from knowledge import role_gaps, role_pivots
from pyramid_language import commitment


POLICY = dict(kind="role-alignment-de-en-v26", parent=commitment(role_pivots.POLICY),
              rule="single headword with trailing qualifier equals visible English hypernym",
              grouping="same visible glosses and links within one entry")


def qualifiers(node, term):
    result = set()
    for gloss in node["glosses"]:
        if not isinstance(gloss, str) or len(gloss) >= 140:
            continue
        match = re.fullmatch(r"([^(),;:]+) \(([a-z]+(?:[ -][a-z]+){0,3})\)\.?", normalize(gloss))
        if match and match[1] == term:
            result.add(match[2])
    return result


def groups(probe):
    for entry in probe["entries"]:
        seen = {}
        for sense in entry["linked_senses"]:
            visible = {k: sense.get(k, []) for k in ("glosses", "hypernyms", "synonyms")}
            key = commitment(visible)
            if key not in seen:
                seen[key] = dict(visible, indices=[], line=entry["origin"]["line"],
                                 source=entry["origin"]["source"], back=entry["entry_back_listings"])
            seen[key]["indices"].append(sense["index"])
        yield from seen.values()


def compare(row, term, probe, candidates, cues, shared):
    base = dict(term=term, qualifiers=sorted(cues))
    if probe is None:
        return dict(base, status="deferred")
    relevant = [c for c in candidates if any(c[f] for f in row["missing"])]
    matches = [c for c in relevant if cues.intersection(c["hypernyms"])]
    if not probe["entries"]:
        status = "no_noun"
    elif not relevant:
        status = "no_visible_requested_link"
    elif not cues:
        status = "no_qualifier"
    elif not matches:
        status = "no_qualifier_match"
    elif len(matches) > 1 or shared or len(cues) > 1:
        status = "ambiguous_match"
    else:
        status = "review_overlap"
    return dict(base, status=status, truncated=probe["truncated"], relevant_groups=len(relevant),
                matches=[dict(line=c["line"], source=c["source"], indices=c["indices"],
                              entry_back_listing=row["word"] in c["back"],
                              overlap=sorted(cues.intersection(c["hypernyms"])),
                              glosses=c["glosses"]) for c in matches])


def build(relations, probes):
    gaps = role_gaps.build(relations)
    body = {k: v for k,v in probes.items() if k != "report_sha256"}
    if (probes["kind"] != role_pivots.POLICY["kind"] or probes["policy_sha256"] != POLICY["parent"]
            or probes["gaps_sha256"] != gaps["report_sha256"] or commitment(body) != probes.get("report_sha256")):
        raise ValueError("invalid V25 report or V24 binding")
    index = {p["term"]: p for p in probes["pivots"]}
    visible = {term: list(groups(p)) for term,p in index.items()}
    cue_sets = {}
    uses = Counter()
    for row in probes["source_gaps"]:
        node = relations["vocabulary"][row["word"]]["senses"][row["position"]-1]
        if node["sense_id"] != row["sense_id"]:
            raise ValueError("German sense changed")
        for term in row["terms"]:
            cues = qualifiers(node, term)
            cue_sets[row["sense_id"], term] = cues
            uses.update((row["word"], term, cue) for cue in cues)
    rows, counts = [], Counter()
    for row in probes["source_gaps"]:
        checks = []
        for term in row["terms"]:
            cues = cue_sets[row["sense_id"], term]
            shared = any(uses[row["word"], term, cue] > 1 for cue in cues)
            check = compare(row, term, index.get(term), visible.get(term, []), cues, shared)
            checks.append(check)
            counts[check["status"]] += 1
        if not checks:
            counts["no_term"] += 1
        rows.append(dict(word=row["word"], position=row["position"], checks=checks))
    all_groups = [g for items in visible.values() for g in items]
    result = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                  pivots_sha256=probes["report_sha256"], lesson_head=gaps["lesson_head"],
                  link_head=gaps["link_head"], scope="visible_qualifier_hypernym_overlap",
                  linked_senses=sum(len(g["indices"]) for g in all_groups),
                  visible_groups=len(all_groups), counts=counts, rows=rows,
                  decision="human_review_required", requires_human_review=True,
                  alignment_verified=False, source_verified=False, automatic_learning=False,
                  activated=False, independent_exam=False, privacy="local_only")
    return dict(result, report_sha256=commitment(result))
