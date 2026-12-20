"""Private, explicitly saved lexical profiles. No writes to the discovery or learning ledgers."""
from contextlib import closing
import json
import re
import sqlite3

from dictionaries.normalization import normalize
from knowledge import morphology_graph, numeric_index, root_evolution, sense_graph, word_coach, word_family
from knowledge.semantic_bridge import lookup
from pyramid_language import commitment


def lexical(home, word, language):
    result = dict(entries=[], historical=[], history_available=False, family=dict(rows=[], limited=False))
    dictionary = home / "dictionaries.sqlite"
    history = home / "historical.sqlite"
    if history.is_file():
        with closing(numeric_index.readonly(history)) as hist:
            hits = root_evolution.historical_matches(hist, [word], 4)
        result["history_available"] = True
        for hit in hits:
            body = hit["text"]
            match = re.search(re.escape(word), body, re.I)
            start = max(0, match.start()-100) if match else 0
            result["historical"].append(dict(source=hit["source"], page=hit["scan_page"],
                                             text=body[start:start+300], digest=hit["text_sha256"]))
    if not dictionary.is_file():
        return result
    with closing(numeric_index.readonly(dictionary)) as db:
        entries = lookup(db, word, language, 8)
        result["entries"] = read_entries(db, entries)
        result["family"] = word_family.explore(home, db, word, language, result["entries"], read_entries)
    return result


def read_entries(db, entries):
    result = []
    for entry, root in zip(entries, root_evolution.source_records(entries)):
        origin = root["origin"]
        forms, links, stems, bases = [], [], [], []
        graph = morphology_graph.build(sense_graph.graph([entry]))
        for form in graph["forms"]:
            surface = form["word"].strip()
            if "stem" in form["tags"]:
                stems.append(surface)
            elif surface not in forms and len(surface) <= 64:
                forms.append(surface)
        for item in root["form_of"]:
            target = item["target"]
            if isinstance(target, dict) and isinstance(target.get("word"), str):
                bases.append(target["word"][:64])
        payload = json.loads(db.execute("SELECT payload FROM dictionary_entries WHERE source=? AND line=?",
                                        (origin["source"], origin["line"])).fetchone()[0])
        for field, kind in (("synonyms","Synonym"), ("hypernyms","Oberbegriff"),
                            ("hyponyms","Unterbegriff"), ("related","Verwandter Eintrag"),
                            ("derived","Ableitung"), ("antonyms","Gegenwort")):
            seen = set()
            for source in [payload, *entry["senses"]]:
                for value in source.get(field) or []:
                    term = value.get("word") if isinstance(value, dict) else None
                    if isinstance(term,str) and 0 < len(term) <= 64 and term not in seen and len(seen)<6:
                        seen.add(term)
                        links.append(dict(kind=kind, word=term))
        named_roots = []
        for template in payload.get("etymology_templates") or []:
            if isinstance(template,dict) and template.get("name") == "root":
                args = template.get("args")
                if isinstance(args,dict) and args.get("1") == origin["language"] and isinstance(args.get("3"),str):
                    named_roots.append(args["3"][:100])
        # Only a spelling cue for a citation form extended by observed endings.
        lemma = entry["word"]
        hint = None
        if not stems and not bases and len(lemma)>=3 and any(
                normalize(f).startswith(normalize(lemma)) and normalize(f)!=normalize(lemma)
                and f.isalpha() for f in forms):
            hint = lemma
        result.append(dict(origin=origin, forms=forms[:32], stems=stems[:6],
            stem_hint=hint, bases=list(dict.fromkeys(bases))[:8], roots=named_roots[:6],
            etymology=(root["etymology_text"] or "")[:1200], relations=links))
    return result


def profile(home, report):
    data = {k:report[k] for k in ("word", "language", "sentence", "explanation", "books", "archive",
                                   "links", "learned", "local", "question", "conflict")}
    data["schema"] = 3
    data["reading_review"] = report["reading_review"]
    data["lexical"] = lexical(home, data["word"], data["language"])
    data["senses"] = [dict(text=o["text"], origin=o["origin"], examples=o["examples"])
                      for o in report["options"]]
    data["translations"] = [dict(word=t["word"], language=t["language"], origin=t["origin"])
                            for t in report["dictionary_data"]["translations"]]
    data["measurement"] = {k:v for k,v in (report["measurement"] or {}).items() if k != "added"}
    data["followups"] = word_family.questions(data)
    return data


def terms(data):
    lang = data["language"]
    yield lang, data["word"], "Stichwort"
    if data["measurement"]:
        yield lang, data["measurement"]["digits"], "Zahlencode"
    for e in data["lexical"]["entries"]:
        for name, kind in (("forms","Wortform"), ("stems","Stamm"), ("bases","Grundform"), ("roots","Wurzel")):
            for term in e[name]:
                yield lang, term, kind
        for link in e["relations"]:
            yield lang, link["word"], link["kind"]
    for row in data["lexical"].get("family", {}).get("rows", []):
        if row["depth"] == 2:
            yield lang, row["word"], "Indirekter Verweis"
    for t in data["translations"]:
        yield t["language"], t["word"], "Übersetzung"


def search(home, query="", language=""):
    path = home/"word-coach"/"profiles.sqlite"
    if not path.is_file():
        return []
    with closing(numeric_index.readonly(path)) as db:
        key = normalize(query)
        if not key:
            rows = db.execute("""SELECT id,word,lang,created,seq,'Stichwort' FROM profiles
                                  ORDER BY seq DESC LIMIT 50""")
        else:
            rows = db.execute("""SELECT p.id,p.word,p.lang,p.created,p.seq,
                      group_concat(DISTINCT t.kind) FROM terms t JOIN profiles p ON p.id=t.id
                      WHERE t.term=? AND (?='' OR t.lang=?)
                      GROUP BY p.seq ORDER BY p.seq DESC LIMIT 50""", (key,language,language))
        return [dict(id=i,word=w,language=l,created=c,number=n,match=m) for i,w,l,c,n,m in rows]


def compare_last(home, data, rows):
    """Compare only like-for-like snapshots, never different example sentences."""
    for row in rows:
        if row["word"] != data["word"] or row["language"] != data["language"]:
            continue
        old = process(home, dict(op="open", id=row["id"]))["profile"]
        if old["sentence"] != data["sentence"]:
            continue
        def facts(p):
            facts = set()
            for group, items in (("Lesart", p["senses"]), ("Buch", p["books"]),
                                 ("Historisch", p["lexical"]["historical"])):
                for item in items:
                    name = item.get("source") or item.get("origin", {}).get("source") or "Unbekannt"
                    facts.add((group, name, item["text"], commitment(item)))
            for link in p["lexical"].get("family", {}).get("rows", []):
                label = f'{link["parent"]} → {link["word"]} ({link["relation"]})'
                facts.add(("Wortnetz", link["origin"]["source"], label, commitment(link)))
            return facts
        before, now = facts(old), facts(data)
        def summary(changed):
            return dict(count=len(changed), items=[dict(kind=k, source=s, text=t[:120])
                        for k,s,t,_ in sorted(changed)[:6]])
        return dict(number=row["number"], created=row["created"], added=summary(now-before),
                    removed=summary(before-now), previous_schema=old["schema"])
    return None


def attach(home, report):
    try:
        data = profile(home, report)
        report["indexed"] = search(home, data["word"], data["language"])
        report["comparison"] = compare_last(home, data, report["indexed"])
    except (sqlite3.Error, ValueError, OSError, KeyError, TypeError):
        # A broken optional archive must not hide an already committed lesson.
        report["index_unavailable"] = True
        return report
    report["profile_id"] = commitment(data)
    report["lexical"] = data["lexical"]
    report["followups"] = data["followups"]
    return report


def process(home, q):
    if not isinstance(q,dict):
        raise ValueError("invalid index request")
    op = q.get("op")
    if op == "search" and set(q)=={"op","query"} and isinstance(q["query"],str) and len(q["query"])<=100:
        return dict(rows=search(home,q["query"]))
    uid = q.get("id")
    if not isinstance(uid,str) or not re.fullmatch("[a-f0-9]{64}",uid):
        raise ValueError("invalid profile")
    path = home/"word-coach"/"profiles.sqlite"
    if op=="open" and set(q)=={"op","id"}:
        with closing(numeric_index.readonly(path)) as db:
            row = db.execute("SELECT payload FROM profiles WHERE id=?", (uid,)).fetchone()
            if not row or commitment(json.loads(row[0])) != uid:
                raise ValueError("missing or changed profile")
            return dict(profile=json.loads(row[0]),id=uid)
    if op!="save" or set(q)!={"op","id","word","language","sentence","confirm"} or q["confirm"] is not True:
        raise ValueError("explicit confirmation required")
    if any(not isinstance(q[k],str) for k in ("language","word","sentence")):
        raise ValueError("invalid index fields")
    report = word_coach.explain(home,q["language"],q["word"],q["sentence"])
    data = profile(home, report)
    if commitment(data)!=uid:
        return dict(error="stale")
    payload = json.dumps(data,ensure_ascii=False)
    if len(payload.encode())>512000:
        raise ValueError("profile too large")
    with closing(sqlite3.connect(path)) as db, db:
        db.execute("BEGIN IMMEDIATE")
        db.execute("""CREATE TABLE IF NOT EXISTS profiles(seq INTEGER PRIMARY KEY,id TEXT UNIQUE,
                     word TEXT,lang TEXT,created TEXT DEFAULT CURRENT_TIMESTAMP,payload TEXT)""")
        db.execute("""CREATE TABLE IF NOT EXISTS terms(term TEXT,lang TEXT,kind TEXT,id TEXT,
                     PRIMARY KEY(term,lang,kind,id))""")
        added = db.execute("INSERT OR IGNORE INTO profiles(id,word,lang,payload) VALUES(?,?,?,?)",
                           (uid,data["word"],data["language"],payload)).rowcount
        db.executemany("INSERT OR IGNORE INTO terms VALUES(?,?,?,?)",
                        ((normalize(w),l,k,uid) for l,w,k in terms(data)))
    return dict(added=bool(added),id=uid,learning_mutated=False)
