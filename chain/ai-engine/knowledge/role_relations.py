"""One-hop lexical candidates and directional event checks for V22."""
from collections import defaultdict

from dictionaries.normalization import normalize
from knowledge import role_plausibility, semantic_bridge
from pyramid_language import commitment


POLICY = dict(kind="role-relations-de-v23", parent=commitment(role_plausibility.POLICY),
              fields=["hypernyms", "synonyms"], predicates=["jagt", "benutzt"],
              max_entries=20, max_senses=12, max_targets=6, max_versions=8)


def lexical(conn, word):
    entries = semantic_bridge.lookup(conn, word, "de", POLICY["max_entries"]+1, lexical_links=True)
    nodes, truncated = [], len(entries) > POLICY["max_entries"]
    for entry in entries[:POLICY["max_entries"]]:
        if entry["pos"] != "noun" or normalize(entry["word"]) != word:
            continue
        origin = {k: entry[k] for k in ("source", "line", "language", "word", "source_sha256")}
        senses = entry["senses"]
        truncated |= len(senses) > POLICY["max_senses"]
        for index, sense in enumerate(senses[:POLICY["max_senses"]]):
            sid = commitment(dict(origin=origin, index=index, sense=sense))
            node = dict(sense_id=sid, line=entry["line"], source=entry["source"],
                        glosses=[g[:140] for g in sense.get("glosses", [])[:2]])
            for field in POLICY["fields"]:
                targets = set()
                for link in sense.get(field, []):
                    if not isinstance(link, dict) or link.get("lang_code", "de") != "de":
                        continue
                    target = link.get("word")
                    if (isinstance(target, str) and target.isalpha() and len(target) <= 80
                            and normalize(target) != word):
                        targets.add(normalize(target))
                if targets:
                    truncated |= len(targets) > POLICY["max_targets"]
                    node[field] = sorted(targets)[:POLICY["max_targets"]]
            nodes.append(node)
    return dict(senses=nodes, truncated=truncated, lookup_sha256=commitment(entries))


def event_index(graph):
    index = defaultdict(list)
    for edge in graph.query()["links"]:
        if edge["language"] != "de" or edge["target_language"] != "de":
            continue
        if edge["predicate"] in POLICY["predicates"]:
            key = normalize(edge["subject"]), edge["predicate"], normalize(edge["value"])
            index[key].append(edge)
    return index


def check(row, index):
    text = row["sentence"]
    verb = text.split()[2]
    if verb not in POLICY["predicates"]:
        raise ValueError("unexpected V21 predicate")
    key = row["subject"], verb, row["object"]
    # General claims cannot resolve a negated event or an exact sentence.
    exact, general = [], []
    for edge in index.get(key, []):
        if edge["sentence"] == text:
            exact.append(edge)
        elif not edge["sentence"]:
            general.append(edge)
    stances = {e["stance"] for e in exact}
    if row["negation"]:
        status = "review_negation"
    elif len(stances) > 1:
        status = "contested"
    elif stances:
        status = "local_support" if "supports" in stances else "local_denial"
    else:
        status = "no_exact_claim"
    reverse = index.get(key[::-1], [])
    return dict(number=row["number"], subject=key[0], verb=verb, object=key[2],
                negated=bool(row["negation"]), review=row["review"], status=status,
                exact_count=len(exact), exact_versions=[e["version"] for e in exact[:POLICY["max_versions"]]],
                general_count=len(general), reverse_count=len(reverse), event_verified=False)


def report(conn, graph, review):
    words = sorted({row[k] for row in review["rows"] for k in ("subject", "object")})
    vocabulary = {word: lexical(conn, word) for word in words}
    index = event_index(graph)
    rows = [check(row, index) for row in review["rows"]]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                plausibility_sha256=review["report_sha256"], packet_sha256=review["packet_sha256"],
                lesson_head=review["lesson_head"], link_head=graph.head, vocabulary=vocabulary,
                rows=rows, total=len(rows), scope="sense_candidates_and_exact_local_claims",
                decision="human_review_required", requires_human_review=True,
                source_verified=False, automatic_learning=False, activated=False,
                independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
