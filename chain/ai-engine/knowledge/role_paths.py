"""Bounded two-step English candidate paths. Intermediate senses remain open."""
from collections import Counter
import re

from dictionaries.normalization import normalize
from knowledge import role_definitions as definitions, role_pivots, semantic_bridge
from pyramid_language import commitment


POLICY = dict(kind="role-paths-de-en-v28", parent=commitment(definitions.POLICY),
              max_terms=256, entries=10, senses=24, per_group=3, sample=16)
STOP = definitions.SKIP | {"of", "at", "by", "on", "from", "to", "into", "formerly"}


class Lexicon:
    def __init__(self, db):
        self.db = db
        self.cache = {}
        self.digests = {}
        self.truncated = set()
        self.deferred = set()

    def get(self, word, pos="noun"):
        if word not in self.cache:
            if len(self.cache) >= POLICY["max_terms"]:
                self.deferred.add(word)
                return []
            n = POLICY["entries"]
            rows = semantic_bridge.lookup(self.db, word, "en", n+1)
            self.digests[word] = commitment(rows)
            if len(rows) > n:
                self.truncated.add(word)
            self.cache[word] = [e for e in rows[:n] if e["word"] == word]
        return [e for e in self.cache[word] if e["pos"] == pos]


def head(lex, phrase, preview):
    words = phrase.split()
    if words[0] in STOP:
        return None
    # In "a soft, legless larva" the comma separates modifiers.
    text = normalize(preview)
    if re.match(r"^(?:an?|the|any) " + re.escape(phrase) + ",", text) and lex.get(words[-1], "adj"):
        tail = text.split(",", 1)[1].strip()
        match = re.match(r"^([a-z-]+) ([a-z-]+)(?=[.,;]| (?:of|with|that|who)\b)", tail)
        if not match or not lex.get(match[1], "adj"):
            return None
        words = [match[2]]
    for i, word in enumerate(words):
        if word in STOP:
            words = words[:i]
            break
    if not words:
        return None
    full = " ".join(words)
    if lex.get(full):
        return full
    if len(words) > 1 and lex.get(words[-1]):
        return words[-1]
    return None


def extensions(lex, start, middle):
    seen = set()
    for entry in lex.get(middle):
        if len(entry["senses"]) > POLICY["senses"]:
            lex.truncated.add(middle)
        for i, sense in enumerate(entry["senses"][:POLICY["senses"]]):
            if sense.get("form_of") or sense.get("alt_of") or "form-of" in (sense.get("tags") or []):
                continue
            targets = [(t, "hypernym") for t in role_pivots.targets(sense, "hypernyms", middle)[:5]]
            for j, gloss in enumerate((sense.get("glosses") or [])[:3]):
                phrase = definitions.phrase(gloss)
                if phrase:
                    targets.append((head(lex, phrase, gloss), "definition-" + str(j)))
            for end, via in targets:
                if not end or end in (start, middle) or not lex.get(end):
                    continue
                key = (entry["source"], entry["line"], end, via, commitment(sense.get("glosses")))
                if key in seen:
                    continue
                seen.add(key)
                yield dict(end=end, via=via, source=entry["source"], line=entry["line"], sense=i)


def build(db, report):
    parent = {k:v for k,v in report.items() if k != "report_sha256"}
    if (report["kind"] != definitions.POLICY["kind"] or report["policy_sha256"] != POLICY["parent"]
            or commitment(parent) != report.get("report_sha256")):
        raise ValueError("invalid V27 report")
    lex = Lexicon(db)
    counts = Counter()
    pending = []
    # Resolve first steps before spending the remaining budget on extensions.
    for row in report["rows"]:
        for n, c in enumerate(row["candidates"], 1):
            middle = head(lex, c["phrase"], c["preview"])
            if not middle or middle == row["term"]:
                counts["unresolved_or_self"] += 1
                continue
            pending.append((row["term"], n, middle))
    rows = []
    for term, n, middle in pending:
        links = []
        for link in extensions(lex, term, middle):
            links.append(link)
            if len(links) > POLICY["per_group"]:
                break
        counts["with_paths" if links else "no_visible_extension"] += 1
        rows.append(dict(term=term, group=n, middle=middle, more=len(links)>POLICY["per_group"],
                         extensions=links[:POLICY["per_group"]]))
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                definitions_sha256=report["report_sha256"], lesson_head=report["lesson_head"],
                link_head=report["link_head"], lookup_sha256=commitment(lex.digests),
                scope="english_two_step_review", counts=dict(counts), lookups=len(lex.cache),
                truncated_terms=sorted(lex.truncated), deferred_count=len(lex.deferred),
                deferred_sample=sorted(lex.deferred)[:POLICY["sample"]], rows=rows,
                decision="human_review_required", requires_human_review=True,
                alignment_verified=False, source_verified=False, automatic_learning=False,
                activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
