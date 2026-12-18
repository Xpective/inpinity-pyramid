"""Local sourced edges. Numeric evidence never votes in the sense classifier."""
from contextlib import closing
import json
from pathlib import Path
import re
import sqlite3
import unicodedata

from dictionaries.normalization import normalize
from knowledge import proofs
from knowledge.learning_core import checked, LIMIT
from knowledge.merkle import Accumulator
from pyramid_language import commitment, gematria, GR, HE

FORMS = Path(__file__).resolve().parents[1] / "datasets" / "script_forms.json"
SCRIPTS = {"grc": "gr", "el": "gr", "he": "he"}
START = commitment(["local-links", 1])


def number(language, form):
    script = SCRIPTS.get(language)
    if not script:
        raise ValueError("Erwartet grc, el oder he")
    chars = unicodedata.normalize("NFD", checked(form, 128).upper())
    table = GR if script == "gr" else HE
    base = [c for c in chars if not unicodedata.combining(c) and not c.isspace()]
    if not base or any(c not in table for c in base):
        raise ValueError("Schreibweise passt nicht zur Zahlentabelle")
    return {"script": script, "form": form, "language": language,
            "letters": [[c, table[c]] for c in base], "total": gematria(form, script),
            "map_sha256": commitment(table)}


def proposals(language, word):
    forms = json.loads(FORMS.read_text(encoding="utf-8"))
    options = [(lang, form) for src, name, lang, form in forms
               if language == src and normalize(word) == normalize(name)]
    if language in SCRIPTS:
        options.insert(0, (language, word))
    return [number(lang, form) for lang, form in options]


def edge(language, subject, predicate, target_language, value, source, locator,
         stance="supports", sentence="", dna="", focus=""):
    for lang in (language, target_language):
        if not re.fullmatch("[a-z]{2,3}", checked(lang, 3)):
            raise ValueError("Ungültiger Sprachcode")
    if stance not in ("supports", "denies", "withdraw"):
        raise ValueError("Ungültige Bewertung")
    if dna and not re.fullmatch("[a-f0-9]{64}", dna):
        raise ValueError("Ungültige Wort-DNA")
    return dict(language=language, subject=checked(subject, 128), predicate=checked(predicate, 80),
                target_language=target_language, value=checked(value, 128),
                source=checked(source, 128), locator=checked(locator, 512), stance=stance,
                focus=checked(focus, 100) if focus else "",
                sentence=checked(sentence, 1024) if sentence else "", dna=dna,
                calculation=number(target_language, value) if predicate == "script_form" else None)


def identity(item):
    return tuple(item[k] for k in ("language", "subject", "predicate", "target_language", "value", "sentence"))


class Graph:
    def __init__(self):
        self.events = []
        self.latest = {}
        self.head = START
        self.tree = Accumulator()

    def append(self, item):
        data = dict(item)
        data.pop("calculation")
        if edge(**data) != item:
            raise ValueError("Ungültige Berechnung")
        key = identity(item) + (item["source"], item["locator"])
        old = self.latest.get(key)
        if old is not None and self.events[old] == item:
            return False
        if item["stance"] == "withdraw" and (old is None or self.events[old]["stance"] == "withdraw"):
            raise ValueError("Keine aktive Angabe dieser Quelle")
        if len(self.events) >= LIMIT:
            raise ValueError("Speichergrenze erreicht")
        self.latest[key] = len(self.events)
        self.events.append(item)
        self.tree.append(["link-v1", len(self.events), commitment(item)])
        self.head = commitment([self.head, self.tree.root(), len(self.events)])
        return True

    def proof(self, version):
        if not 1 <= version <= len(self.events):
            raise ValueError("Unbekannte Version")
        result = proofs.prove([["link-v1", i, commitment(e)]
                               for i, e in enumerate(self.events, 1)], version-1)
        if not proofs.verify(result, self.tree.root()):
            raise ValueError("Ungültiger Nachweis")
        return result

    def query(self, word=None, language=None, total=None, history=False):
        active = {i for i in self.latest.values() if self.events[i]["stance"] != "withdraw"}
        votes = {}
        for i in active:
            e = self.events[i]
            votes.setdefault(identity(e), set()).add(e["stance"])
        rows = []
        for i, e in enumerate(self.events):
            if not history and i not in active:
                continue
            ends = [(e["language"], e["subject"]), (e["target_language"], e["value"])]
            if e["focus"]:
                ends.append((e["language"], e["focus"]))
            if not any((not language or lang == language) and (not word or normalize(w) == normalize(word))
                       for lang, w in ends):
                continue
            if total is not None and (e["calculation"] or {}).get("total") != total:
                continue
            rows.append(dict(e, version=i+1, active=i in active,
                             contested=len(votes.get(identity(e), ())) > 1))
        return {"version": len(self.events), "head": self.head, "root": self.tree.root(),
                "active": len(active), "conflicts": sum(len(v) > 1 for v in votes.values()), "links": rows}


def load(path, item=None, expected=None):
    graph = Graph()
    if item is None and not path.exists():
        if expected is not None and expected != START:
            raise ValueError("Wissensnetz fehlt")
        return graph
    if item is not None:
        path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
    uri = path.resolve().as_uri() + ("?mode=ro" if item is None else "?mode=rwc")
    with closing(sqlite3.connect(uri, uri=True)) as db, db:
        db.execute("BEGIN" if item is None else "BEGIN IMMEDIATE")
        if item is not None:
            db.execute("CREATE TABLE IF NOT EXISTS links(seq INTEGER PRIMARY KEY, payload TEXT, head TEXT)")
        for seq, payload, head in db.execute("SELECT seq,payload,head FROM links ORDER BY seq"):
            try:
                valid = (seq == len(graph.events)+1 and len(payload) <= 32000
                         and graph.append(json.loads(payload)) and graph.head == head)
            except (TypeError, KeyError, ValueError):
                valid = False
            if not valid:
                raise ValueError("Fehler im Wissensnetz bei Ereignis " + str(seq))
        if expected is not None and graph.head != expected:
            raise ValueError("Wissensnetz geändert, bitte erneut prüfen")
        if item is not None and graph.append(item):
            db.execute("INSERT INTO links VALUES(?,?,?)",
                       (len(graph.events), json.dumps(item, ensure_ascii=False), graph.head))
    return graph
