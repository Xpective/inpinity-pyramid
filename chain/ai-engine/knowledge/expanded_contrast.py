"""Opt-in comparison of short alternative glosses against V4."""
from contextlib import closing
import json
import re
import sqlite3

from knowledge import gloss_bridge, pivot_contrast as v4
from pyramid_language import commitment

POLICY = dict(v4.POLICY, kind="expanded-contrast-de-en-v5", shared_gloss=True,
              parent_v4=commitment(v4.POLICY), extraction="short-alternatives-v1")


def alternatives(gloss):
    if not isinstance(gloss, str) or len(gloss) > 240:
        return
    text = gloss.strip().rstrip(".")
    match = re.fullmatch(r"(?:an? )?([a-z]+) or (?:anything|something) [a-z][^;:()]*", text)
    if match:
        yield match[1], "leading_alternative"
    elif re.fullmatch(r"[a-z]+(?:(?:, |; | or )[a-z]+){1,2}", text):
        terms = set(re.split(r", |; | or ", text))
        if terms.intersection({"anything", "something", "someone", "anyone", "other", "etc", "not"}):
            return
        for term in sorted(terms):
            yield term, "short_list"


def extract(entries):
    yield from v4.pivots(entries)
    for entry in v4.nouns(entries):
        for i, sense in enumerate(entry["senses"]):
            if sense.get("form_of") or sense.get("alt_of"):
                continue
            for gloss in sense.get("glosses", []):
                for term, rule in alternatives(gloss):
                    yield term, dict(origin=gloss_bridge._origin(entry), sense=i, gloss=gloss, rule=rule)


def compare(core, db, word, sentence):
    before = v4.report(core, db, word, sentence)
    after = v4.compare(core, db, word, sentence, POLICY, extract, v4.relations)
    body = dict(kind="contrast-comparison-v5", activated=False, independent_exam=False,
                requires_human_review=True, v4=before, v5=after)
    return dict(body, report_sha256=commitment(body))


def summary(core, db, cases):
    rows = []
    counts = dict(v4=0, v5=0, added=0, lost=0, changed=0)
    for number, (word, sentence) in enumerate(cases, 1):
        pair = compare(core, db, word, sentence)
        old, new = pair["v4"], pair["v5"]
        a, b = old["suggestion"], new["suggestion"]
        counts["v4"] += bool(a)
        counts["v5"] += bool(b)
        counts["added"] += bool(b and not a)
        counts["lost"] += bool(a and not b)
        counts["changed"] += bool(a and b and a["label"] != b["label"])
        links = sorted({(p["neighbor"], *p["english"], p["cue"], p["relation"]["field"])
                        for p in new["paths"]})
        rows.append(dict(number=number, sentence=sentence, v4=old["reason"], v5=new["reason"],
                         before=a and a["glosses"], after=b and b["glosses"], links=links,
                         missing_english=new["missing_english"], comparison_sha256=pair["report_sha256"]))
    body = dict(kind="contrast-probes-v5", mode="known_development_cases", activated=False,
                independent_exam=False, requires_human_review=True, lesson_head=core.head,
                cases_sha256=commitment(cases), suggestion_counts=counts, rows=rows)
    return dict(body, report_sha256=commitment(body))


def run(core, path, data, word, sentence):
    with closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)) as db:
        db.execute("BEGIN")
        if word is None and sentence is None:
            cases = json.loads((data / "contrast_probes_de_v5.json").read_text(encoding="utf-8"))
            return summary(core, db, cases)
        if not word or not sentence:
            raise ValueError("--expanded needs both --word and --sentence or neither")
        return compare(core, db, word, sentence)
