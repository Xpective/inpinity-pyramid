"""Compare visible English routes without inferring sense equivalence."""
from collections import defaultdict

from knowledge import role_paths
from pyramid_language import commitment


POLICY = dict(kind="role-convergence-de-en-v29", parent=commitment(role_paths.POLICY),
              route=["term", "middle", "end"], sense=["source", "line", "sense"])


def build(paths):
    parent = {k: v for k, v in paths.items() if k != "report_sha256"}
    if (paths["kind"] != role_paths.POLICY["kind"] or paths["policy_sha256"] != POLICY["parent"]
            or commitment(parent) != paths.get("report_sha256")):
        raise ValueError("invalid V28 paths report")
    routes = defaultdict(lambda: defaultdict(list))
    senses = defaultdict(lambda: defaultdict(set))
    limited = []
    for row in paths["rows"]:
        term, middle = row["term"], row["middle"]
        if row["more"]:
            limited.append([term, row["group"]])
        for i, link in enumerate(row["extensions"], 1):
            end = link["end"]
            routes[end][term, middle].append((row["group"], i, link))
            ref = tuple(link[k] for k in POLICY["sense"])
            senses[middle][ref].add(end)

    # Differences between sense records are review signals, never contradictions.
    alternatives = []
    flagged = set()
    for middle, records in sorted(senses.items()):
        if len({frozenset(ends) for ends in records.values()}) > 1:
            flagged.add(middle)
            alternatives.append(dict(middle=middle, readings=[
                dict(source=s, line=line, sense=i, ends=sorted(ends))
                for (s, line, i), ends in sorted(records.items())]))

    shared = []
    for end, pairs in routes.items():
        terms = {term for term, _ in pairs}
        if len(terms) < 2:
            continue
        middles = {middle for _, middle in pairs}
        details = []
        sources = set()
        for (term, middle), refs in sorted(pairs.items()):
            sources.update(link["source"] for _, _, link in refs)
            details.append(dict(term=term, middle=middle, sense_review=middle in flagged,
                                via=sorted({link["via"] for _, _, link in refs}),
                                references=[[group, i] for group, i, _ in refs]))
        shared.append(dict(end=end, distinct_terms=len(terms), distinct_middles=len(middles),
                           distinct_source_ids=len(sources), routes=details,
                           status="different_middles" if len(middles) > 1 else "reused_middle"))
    shared.sort(key=lambda r: (-r["distinct_middles"], -r["distinct_terms"], r["end"]))
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                paths_sha256=paths["report_sha256"], lesson_head=paths["lesson_head"],
                link_head=paths["link_head"], scope="visible_english_routes_only",
                visible_extensions=sum(len(r["extensions"]) for r in paths["rows"]),
                distinct_routes=sum(len(pairs) for pairs in routes.values()),
                shared_end_count=len(shared), shared=shared, sense_reviews=alternatives,
                limited_groups=limited, truncated_terms=paths["truncated_terms"],
                deferred_count=paths["deferred_count"], decision="human_review_required",
                requires_human_review=True, source_independence_verified=False,
                alignment_verified=False, source_verified=False, automatic_learning=False,
                activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
