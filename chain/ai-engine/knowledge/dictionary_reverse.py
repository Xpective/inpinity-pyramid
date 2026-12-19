"""Bounded read-only reverse lookup in existing local dictionary snapshots."""
from contextlib import closing
from pathlib import Path
from itertools import combinations
import unicodedata
import sqlite3

from knowledge import pyramid_lab as lab, research
from linguistics.numeral_systems import encode
from knowledge_search import search
from pyramid_language import commitment, load_genesis

PAGE = 1000
DISPLAY = 24
MIN_CODE = 4
MAX_CODE = 24


def group_entries(entries):
    """Preserve distinct capitalization and all source line references."""
    groups = {}
    for c in entries:
        key = (unicodedata.normalize("NFC", c["word"]), c["code"], tuple(c["fields"]))
        if key not in groups:
            groups[key] = dict(c, entry_lines=[], spellings=[])
        group = groups[key]
        group["entry_lines"].append(c["line"])
        if c["word"] not in group["spellings"]:
            group["spellings"].append(c["word"])
    return list(groups.values())


def geometry(pi, phi, rows, code):
    """Count physical chains once, irrespective of direction or mode.

    Hybrid includes pure matches. Classify availability, not probability.
    For the 30-row bound each mode has at most 900 windows.
    """
    physical = {}
    for mode in lab.PATHS:
        for reverse in (False, True):
            for hit in search(pi, phi, code, rows=rows, mode=mode,
                              source="hybrid", reverse=reverse, limit=1000):
                slots = tuple(hit["slots"])
                key = min(slots, slots[::-1])
                item = physical.setdefault(key, {"pi":False,"phi":False})
                item["pi"] |= all(s in ("pi","both") for s in hit["sources"])
                item["phi"] |= all(s in ("phi","both") for s in hit["sources"])
    return physical


def geometry_summary(physical):
    return {"unique_physical_paths":len(physical),
            "pi_possible":sum(p["pi"] for p in physical.values()),
            "phi_possible":sum(p["phi"] for p in physical.values()),
            "hybrid_only":sum(not p["pi"] and not p["phi"] for p in physical.values())}


def shared_geometry(by_code):
    """Compare displayed distinct codes only; exact full chains, not partial overlaps."""
    result = []
    for a,b in combinations(sorted(by_code),2):
        shared = sorted(by_code[a].keys() & by_code[b].keys())
        if shared:
            result.append({"codes":[a,b],"shared_physical_paths":len(shared),
                           "example_slots":list(shared[0]),"reverse_code":a==b[::-1]})
    return result


def build(db, pi, phi, language, source=None, after_line=0, digits=None, rows=30):
    if language not in lab.SYSTEMS:
        raise ValueError("unsupported language")
    if type(after_line) is not int or not 0 <= after_line < 2**53:
        raise ValueError("invalid cursor")
    if source is not None and (not isinstance(source,str) or not 1<=len(source)<=256):
        raise ValueError("invalid source")
    if source is None and after_line:
        raise ValueError("continuation requires explicit source")
    if digits is not None and (not isinstance(digits,str) or not 1<=len(digits)<=MAX_CODE
                               or not digits.isascii() or not digits.isdigit()):
        raise ValueError("invalid target")
    if type(rows) is not int or not 1<=rows<=30:
        raise ValueError("invalid row budget")
    sources = db.execute(
        "SELECT id,digest,attribution FROM dictionary_sources WHERE language=? ORDER BY id LIMIT 33",
        (language,)).fetchall()
    if not sources or len(sources)>32:
        raise ValueError("missing or too many dictionary sources")
    choices = {r[0]:r[1:] for r in sources}
    selected = source if source is not None else sources[0][0]
    if selected not in choices:
        raise ValueError("source not registered for selected language")
    sha, attribution = choices[selected]
    entries = db.execute(
        "SELECT line,word FROM dictionary_entries WHERE source=? AND line>? ORDER BY line LIMIT ?",
        (selected,after_line,PAGE+1)).fetchall()
    more = len(entries)>PAGE
    entries = entries[:PAGE]
    tables = lab.board(pi,phi,rows)
    system = lab.SYSTEMS[language]
    candidates = []
    skipped = 0
    for line, word in entries:
        if not isinstance(word,str) or not 1<=len(word)<=64:
            skipped += 1
            continue
        try:
            enc = encode(word,system)
        except (ValueError,KeyError):
            skipped += 1
            continue
        if digits is None:
            code = enc["digits"]
            if not MIN_CODE<=len(code)<=MAX_CODE or len(enc["values"])<2:
                skipped += 1
                continue
            fields = ["digits"]
        else:
            code = digits
            fields = [k for k in ("digits","sum") if str(enc[k])==code]
            if not fields:
                continue
        candidates.append(dict(line=line,word=word,encoding=enc,fields=fields,code=code))
    # Scan every distinct eligible code in the page; no result-dependent
    # early stopping. Discovery does not use additive sums.
    codes = sorted({c["code"] for c in candidates} | ({digits} if digits is not None else set()))
    found = {}
    for code in codes:
        paths = lab.examine(pi,phi,rows,tables,code,with_samples=False)
        hits = [p for p in paths if p["hits"]]
        found[code] = {"positive_queries":len(hits), "first":hits[0] if hits else None}
    matched = [c for c in candidates if found[c["code"]]["first"] is not None]
    groups = group_entries(candidates if digits is not None else matched)
    ordered = sorted(groups,key=lambda c:(-len(c["code"]),c["line"]))
    examples = []
    by_code = {}
    for c in ordered[:DISPLAY]:
        info = found[c["code"]]
        p = info["first"]
        sample = None
        if p:
            m = next(search(pi,phi,c["code"],rows=rows,mode=p["mode"],source=p["source"],
                            reverse=p["reverse"],limit=1))
            sample = dict(m,coordinates=[dict(lab.coordinate(s),pi=int(pi[s-1]),phi=int(phi[s-1]))
                                         for s in m["slots"]])
        if c["code"] not in by_code:
            by_code[c["code"]] = geometry(pi,phi,rows,c["code"]) if p else {}
        examples.append(dict(c,positive_queries=info["positive_queries"],sample=sample,
                             geometry=geometry_summary(by_code[c["code"]])))
    target_paths = (lab.examine(pi,phi,rows,tables,digits,with_samples=True)
                    if digits is not None else None)
    report = dict(schema=2,kind="inpinity-dictionary-reverse",mode="target" if digits is not None else "discover",
                  language=language,system=system,source=selected,source_sha256=sha,attribution=attribution,
                  available_sources=[{"id":s[0],"sha256":s[1]} for s in sources],
                  rows=rows,slots=rows**2,prefix_sha256=commitment([pi[:rows**2],phi[:rows**2]]),
                  after_line=after_line,next_after_line=entries[-1][0] if more else None,
                  scanned=len(entries),skipped=skipped,eligible_candidates=len(candidates),
                  distinct_codes=len(codes),path_queries=30*len(codes),matched_entries=len(matched),
                  matching_dictionary_entries=len(candidates) if digits is not None else None,
                  distinct_matched_codes=len({c["code"] for c in matched}),
                  unique_matched_words=len(group_entries(matched)),
                  unique_display_candidates=len(groups),
                  display_truncated=len(ordered)>DISPLAY,results=examples,target_paths=target_paths,
                  shared_display_paths=shared_geometry(by_code),
                  geometry_scope="displayed codes only; exact chains canonicalized under reversal",
                  selection="source line page; group exact NFC spelling and code; display longer codes first then source line",
                  statistical_control="not_run; descriptive screening only",
                  learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                  source_verified=False,local_only=True)
    return dict(report,report_sha256=commitment(report))


def run(path,language,source=None,after_line=0,digits=None):
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    with closing(sqlite3.connect(Path(path).resolve().as_uri()+"?mode=ro",uri=True)) as db:
        db.execute("PRAGMA query_only=ON")
        db.execute("BEGIN")
        return build(db,pi,phi,language,source,after_line,digits)
