"""Compare visible English noun glosses for a phrase and its parts."""
from collections import Counter

from knowledge import role_continuity as rc, role_gain, role_phrases, semantic_bridge
from pyramid_language import commitment


POLICY = dict(kind="role-composition-de-en-v35", parent=commitment(role_phrases.POLICY),
              entries=role_phrases.POLICY["entries"], senses=64, glosses=6, chars=4096,
              ignore=sorted(rc.STOP | rc.NEGATIVE | {"example", "but", "and", "which"}),
              negatives=sorted(rc.NEGATIVE), min_length=3, examples=3)


def evidence(word, entries, cues, anchors):
    limits = set()
    if len(entries) > POLICY["entries"]:
        limits.add("entries")
    matches, markers, hits = [], set(), set()
    count = 0
    for entry in entries[:POLICY["entries"]]:
        if entry["word"] != word or entry["pos"] != "noun":
            continue
        if len(entry["senses"]) > POLICY["senses"]:
            limits.add("senses")
        for index, sense in enumerate(entry["senses"][:POLICY["senses"]]):
            if sense.get("form_of") or sense.get("alt_of") or "form-of" in (sense.get("tags") or []):
                continue
            texts = sense.get("glosses")
            if not isinstance(texts, list) or not texts:
                limits.add("missing_gloss")
                continue
            if len(texts) > POLICY["glosses"]:
                limits.add("glosses")
            words = set()
            for text in texts[:POLICY["glosses"]]:
                if not isinstance(text, str) or not text.strip():
                    limits.add("missing_gloss")
                    continue
                if len(text) > POLICY["chars"]:
                    limits.add("characters")
                words.update(rc.tokens(text[:POLICY["chars"]]))
            if not words:
                limits.add("missing_gloss")
                continue
            count += 1
            markers.update(words & rc.NEGATIVE)
            overlap = words & cues
            hits.update(overlap)
            if overlap or words & anchors:
                matches.append(dict(source=entry["source"], line=entry["line"], sense=index,
                                    cues=sorted(overlap), anchors=sorted(words & anchors),
                                    markers=sorted(words & rc.NEGATIVE)))
    matches.sort(key=lambda m: -len(m["cues"]))
    return dict(word=word, scanned=count, cues=sorted(hits), markers=sorted(markers),
                limits=sorted(limits), matching_senses=len(matches), examples=matches[:POLICY["examples"]])


def compare(row, finding, context, lookup):
    phrase = finding["phrase"]
    start, end = finding["start"], finding["end"]
    if not 0 <= start < end <= len(context) or " ".join(context[start:end].lower().split()) != phrase:
        raise ValueError("phrase span changed")
    words = rc.tokens(context[:start] + " " + context[end:])
    anchors = (rc.tokens(row["term"]) | rc.tokens(row["middle"])) - rc.tokens(phrase)
    cues = {w for w in words if len(w) >= POLICY["min_length"]} - set(POLICY["ignore"])
    cues -= anchors | rc.tokens(phrase)
    whole = evidence(phrase, lookup(phrase), cues, anchors)
    parts = [evidence(w, lookup(w), cues, anchors) for w in dict.fromkeys(phrase.split())]
    a = set(whole["cues"])
    b = set().union(*(p["cues"] for p in parts))
    readings = [whole] + parts
    if row["limits"] or any(not r["scanned"] or r["limits"] for r in readings):
        status = "incomplete"
    elif words & rc.NEGATIVE or any(r["markers"] for r in readings) or any(
            flag.startswith("marker_") or flag == "check_negation" for flag in row["flags"]):
        status = "check_negation"
    elif a - b:
        status = "review_phrase_cues"
    elif a:
        status = "shared_only"
    elif b:
        status = "parts_only"
    else:
        status = "no_overlap"
    return dict(task_id=row["task_id"], term=row["term"], group=row["group"], middle=row["middle"],
                flags=row["flags"], limits=row["limits"], cross_reading=finding["cross_reading"],
                context_markers=sorted(words & rc.NEGATIVE), status=status, whole=whole, parts=parts,
                visible_phrase_only=sorted(a-b), shared=sorted(a & b), visible_parts_only=sorted(b-a))


def build(db, phrases, contexts, cache):
    role_gain.check(phrases, role_phrases.POLICY)
    if commitment(cache) != phrases["lookup_sha256"]:
        raise ValueError("changed phrase lookups")
    extra = {}

    def lookup(word):
        if word in cache:
            return cache[word]
        if word not in extra:
            extra[word] = semantic_bridge.lookup(db, word, "en", POLICY["entries"]+1)
        return extra[word]

    rows = []
    for row in phrases["rows"]:
        context = contexts.get((row["term"], row["group"], row["middle"]))
        if context is None or commitment(context) != row["context_sha256"]:
            raise ValueError("changed phrase context")
        for finding in row["findings"]:
            if finding["noun_entries"]:
                rows.append(compare(row, finding, context, lookup))
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                phrases_sha256=phrases["report_sha256"], component_lookup_sha256=commitment(extra),
                lesson_head=phrases["lesson_head"], link_head=phrases["link_head"],
                compared=len(rows), extra_lookups=len(extra), counts=dict(Counter(r["status"] for r in rows)),
                skipped_windows=sum(r["skipped"] for r in phrases["rows"]), rows=rows,
                scope="visible_english_noun_gloss_overlap", decision="human_review_required",
                requires_human_review=True, alignment_verified=False, source_verified=False,
                source_independence_verified=False, independent_exam=False, authorization="none",
                automatic_learning=False, activated=False, executed=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
