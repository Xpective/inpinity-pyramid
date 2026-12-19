"""Review lexical continuity across visible alternative middle senses."""
from collections import Counter, defaultdict
import re

from dictionaries.normalization import normalize
from knowledge import role_convergence, role_definitions, role_paths
from pyramid_language import commitment


STOP = set("""the and are was has had with that this those these from for which who whose
any one into they their its other used use using also especially such often usually
very more most many some type kind form part small large than may can etc""".split())
NEGATIVE = {"no", "not", "never", "without", "except", "neither", "nor", "unlike"}
POLICY = dict(kind="role-continuity-de-en-v30", parent=commitment(role_convergence.POLICY),
              stop=sorted(STOP), negative=sorted(NEGATIVE), rule="exclusive visible gloss tokens")


def tokens(text):
    return set(re.findall(r"[a-z]+", normalize(text)))


def compare(term, middle, context, readings, limited=False, *, full_context=False):
    excluded = STOP | tokens(term) | tokens(middle)
    words = tokens(context)
    cues = {w for w in words - excluded if len(w) >= 3}
    alternatives = []
    hits = []
    incomplete = limited or (not full_context and len(context) >= role_definitions.POLICY["preview"])
    negative = bool(words & NEGATIVE)
    for ref, (texts, ends) in sorted(readings.items()):
        vocabulary = tokens(" ".join(texts))
        negative |= bool(vocabulary & NEGATIVE)
        incomplete |= not bool(vocabulary)
        hits.append(cues & vocabulary)
        alternatives.append(dict(source=ref[0], line=ref[1], sense=ref[2], ends=sorted(ends)))
    counts = Counter(w for match in hits for w in match)
    for item, match in zip(alternatives, hits):
        item["exclusive"] = sorted(w for w in match if counts[w] == 1)
    supported = sum(bool(a["exclusive"]) for a in alternatives)
    if incomplete or len(alternatives) < 2:
        status = "incomplete"
    elif negative:
        status = "check_negation"
    elif supported == 1:
        status = "review_overlap"
    elif supported:
        status = "competing_cues"
    else:
        status = "no_distinct_cue"
    return dict(term=term, middle=middle, status=status, alternatives=alternatives,
                shared=sorted(w for w,n in counts.items() if n > 1))


def build(db, definitions, paths):
    review = role_convergence.build(paths)
    body = {k:v for k,v in definitions.items() if k != "report_sha256"}
    if (definitions["kind"] != role_definitions.POLICY["kind"]
            or definitions["policy_sha256"] != commitment(role_definitions.POLICY)
            or commitment(body) != paths["definitions_sha256"]
            or definitions.get("report_sha256") != paths["definitions_sha256"]):
        raise ValueError("V27 definitions changed")
    by_term = {r["term"]: r for r in definitions["rows"]}
    flagged = {r["middle"] for r in review["sense_reviews"]}
    lex = role_paths.Lexicon(db)
    rows = []
    for row in paths["rows"]:
        term, middle = row["term"], row["middle"]
        if middle not in flagged:
            continue
        origin = by_term[term]
        candidate = origin["candidates"][row["group"]-1]
        records = {(e["source"], e["line"]): e for e in lex.get(middle)}
        readings = defaultdict(lambda: (set(), set()))
        for link in row["extensions"]:
            key = link["source"], link["line"]
            i = link["sense"]
            if key not in records or not 0 <= i < len(records[key]["senses"]):
                raise ValueError("missing middle sense")
            glosses = records[key]["senses"][i].get("glosses") or []
            texts, ends = readings[(*key, i)]
            ends.add(link["end"])
            if link["via"] == "hypernym":
                texts.update(g for g in glosses[:3] if isinstance(g, str))
            else:
                j = int(link["via"].split("-")[1])
                texts.add(glosses[j])
        limited = (row["more"] or origin["truncated"] or middle in lex.truncated
                   or middle in paths["truncated_terms"] or paths["deferred_count"] > 0)
        result = compare(term, middle, candidate["preview"], readings, limited)
        rows.append(dict(result, group=row["group"], context=candidate["preview"]))
    rows.sort(key=lambda r: (r["status"] != "review_overlap", r["middle"], r["term"], r["group"]))
    result = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                  convergence_sha256=review["report_sha256"], lookup_sha256=commitment(lex.digests),
                  lesson_head=paths["lesson_head"], link_head=paths["link_head"],
                  scope="visible_alternative_middle_glosses", middle_count=len(flagged),
                  counts=dict(Counter(r["status"] for r in rows)), rows=rows,
                  decision="human_review_required", requires_human_review=True,
                  alignment_verified=False, source_verified=False, automatic_learning=False,
                  activated=False, independent_exam=False, privacy="local_only")
    return dict(result, report_sha256=commitment(result))
