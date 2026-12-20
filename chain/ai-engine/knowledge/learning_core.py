"""Local online context learning. Rebuild all derived weights from explicit lessons."""
from collections import Counter, defaultdict
from contextlib import closing
import json
import re
import sqlite3

from dictionaries.normalization import normalize
from knowledge import proofs, repetition, word_dna
from knowledge.merkle import Accumulator
from pyramid_language import commitment

POLICY = {"kind": "inpinity-learning-core", "schema": 1, "features": "unique-context-v1",
          "prediction": "positive-unique-maximum", "next": "two-token-backoff-v1"}
LIMIT = 4096

# Narrow, versioned exclusion for sense transfer. Keep the original text for recall.
ARTICLES = {lang: frozenset(word_dna.tokens(text)) for lang, text in {
    "grc": "ὁ ἡ τό τὸ τοῦ τῆς τῷ τῇ τόν τὸν τήν τὴν οἱ αἱ τά τὰ τῶν τοῖς ταῖς τούς τοὺς τάς τὰς",
    "el": "ο η το του της τον την οι τα των τους τις",
    "de": "der die das den dem des ein eine einer einen einem eines",
    "en": "a an the",
}.items()}


def checked(value, size):
    if not isinstance(value, str) or not 0 < len(value) <= size or value.strip() != value or not value.isprintable():
        raise ValueError("invalid or oversized text")
    return value


def context(task, language, word, sentence):
    if task not in ("sense", "pos", "intent") or not re.fullmatch("[a-z]{2,3}", checked(language, 3)):
        raise ValueError("unsupported task or language code")
    words = word_dna.tokens(checked(sentence, 1024))
    if not 1 <= len(words) <= 100:
        raise ValueError("expected 1 to 100 tokens")
    if task == "intent":
        if word != "":
            raise ValueError("intent takes no focus word")
        focus = ""
    else:
        focus = word_dna.tokens(checked(word, 100))
        if task == "sense" and len(focus) > 1:
            # Previously invalid phrases form a separate scope. Keep every
            # existing single-token key and its replay behaviour unchanged.
            term = normalize(word)
            text = normalize(sentence)
            starts = []
            for match in re.finditer("(?=" + re.escape(term) + ")", text):
                before, after = text[:match.start()], text[match.start()+len(term):]
                prefix = word_dna.tokens(before)
                if prefix + focus + word_dna.tokens(after) == words:
                    starts.append(len(prefix))
            if len(starts) != 1:
                raise ValueError("focus expression must occur exactly once")
            start = starts[0]
            words[start:start+len(focus)] = [term]
            focus = term
        else:
            if len(focus) != 1 or words.count(focus[0]) != 1:
                raise ValueError("focus word must occur exactly once")
            focus = focus[0]
    return (task, language, focus), tuple(words)


def features(scope, words):
    focus = scope[2]
    items = {"word:" + w for w in words if w != focus}
    if focus:
        i = words.index(focus)
        if i:
            items.add("left:" + words[i-1])
        if i+1 < len(words):
            items.add("right:" + words[i+1])
    return items


def lesson_key(item):
    return context(item["task"], item["language"], item["word"], item["sentence"])


def validate(item):
    fields = {"id", "task", "language", "word", "sentence", "label", "source"}
    if not isinstance(item, dict) or set(item) != fields:
        raise ValueError("invalid lesson fields")
    for field in ("id", "label", "source"):
        checked(item[field], 128)
    return lesson_key(item)


class Core:
    def __init__(self):
        self.events = {}
        self.active = defaultdict(dict)
        self.schedule = {}
        self.index = defaultdict(dict)
        self.conflicts = 0
        self.tree = Accumulator()
        self.head = commitment(POLICY)

    def state(self):
        return {"version": len(self.events), "head": self.head, "root": self.tree.root(),
                "policy": commitment(POLICY), "contexts": len(self.active),
                "conflicts": self.conflicts}

    def labels(self, key):
        return {self.events[i]["label"] for i in self.active.get(key, {}).values()}

    def predict(self, task, language, word, sentence, *, legacy=False):
        key = context(task, language, word, sentence)
        scope, words = key
        query = features(scope, words)
        blocked = ARTICLES.get(language, ()) if task == "sense" and not legacy else ()
        query = {f for f in query if f.partition(":")[2] not in blocked}
        scores = Counter()
        evidence = []
        candidates = {}
        for feature in sorted(query):
            candidates.update(self.index.get((scope, feature), {}))
        if key in self.active:
            candidates[key] = None
        for other in candidates:
            sources = self.active[other]
            overlap = query & features(*other)
            labels = self.labels(other)
            if other == key or overlap:
                evidence.append({"ids": sorted(sources.values()), "matches": sorted(overlap),
                                 "labels": sorted(labels)})
                if len(labels) == 1:
                    scores[next(iter(labels))] += len(overlap)
        exact = self.labels(key)
        best = max(scores.values(), default=0)
        winners = sorted(k for k, v in scores.items() if v and v == best)
        if exact:
            answer = next(iter(exact)) if len(exact) == 1 else None
            reason = "recall" if answer else "conflict"
        else:
            answer = winners[0] if len(winners) == 1 else None
            reason = "context" if answer else "tie" if winners else "unknown"
        return {"prediction_policy": "v1" if legacy else "article-filter-v2",
                "answer": answer, "reason": reason, "votes": dict(scores),
                "support": evidence[:12], "support_count": len(evidence), "head": self.head}

    def apply(self, item):
        key = validate(item)
        uid, source = item["id"], item["source"]
        if uid in self.events:
            if self.events[uid] != item:
                raise ValueError("lesson ID conflict")
            return {"replayed": True, **self.state()}
        if len(self.events) >= LIMIT:
            raise ValueError("ledger limit reached")
        # V1 review intervals must replay identically for pre-dialog ledgers.
        args = item["task"], item["language"], item["word"], item["sentence"]
        before = self.predict(*args)
        scheduling_answer = self.predict(*args, legacy=True)["answer"] if args[0] == "sense" else before["answer"]
        if key not in self.active:
            for feature in features(*key):
                self.index[key[0], feature][key] = None
        self.conflicts -= int(len(self.labels(key)) > 1)
        previous_root = self.tree.root()
        old = self.active[key].get(source)
        self.events[uid] = dict(item)
        self.active[key][source] = uid
        self.conflicts += int(len(self.labels(key)) > 1)
        self.tree.append(["core-v1", uid, commitment(item)])
        self.head = commitment([self.head, self.tree.root(), len(self.events)])
        # Only a new explicit review advances the schedule, never a prediction alone.
        prior = self.schedule.get(key)
        correct = scheduling_answer == item["label"] and len(self.labels(key)) == 1
        self.schedule[key] = repetition.review(prior, correct, len(self.events))
        return {"replayed": False, "previous": before["answer"], "previous_head": before["head"],
                "previous_root": previous_root, "supersedes": old, "lesson_sha256": commitment(item), **self.state()}

    def due(self):
        rows = []
        for key, s in self.schedule.items():
            conflict = len(self.labels(key)) > 1
            if conflict or s["due_day"] <= len(self.events)+1:
                item = self.events[next(iter(self.active[key].values()))]
                rows.append({**{k: item[k] for k in ("task", "language", "word", "sentence")},
                             "conflict": conflict, "due_cycle": s["due_day"],
                             "reviews": s["reviews"], "ids": sorted(self.active[key].values())})
        return sorted(rows, key=lambda x: (not x["conflict"], x["due_cycle"], x["ids"]))

    def complete(self, language, prefix):
        _, words = context("intent", language, "", prefix)
        # One sentence contributes once even if annotated for several tasks.
        corpus = {w for (task, lang, focus), w in self.active if lang == language}
        for n in range(min(2, len(words)), 0, -1):
            counts = Counter(w[i] for w in corpus for i in range(n, len(w))
                             if w[i-n:i] == words[-n:])
            if counts:
                ranked = sorted(counts.items(), key=lambda x: (-x[1], x[0]))
                unique = len(ranked) == 1 or ranked[0][1] > ranked[1][1]
                return {"next": ranked[0][0] if unique else None, "context_length": n,
                        "counts": ranked[:8]}
        return {"next": None, "context_length": 0, "counts": []}

    def history(self, uid):
        if uid not in self.events:
            raise ValueError("unknown lesson ID")
        key = lesson_key(self.events[uid])
        return [{"version": v, "active": self.active[key][item["source"]] == i,
                 "lesson": dict(item), "lesson_sha256": commitment(item)}
                for v, (i, item) in enumerate(self.events.items(), 1) if lesson_key(item) == key]

    def proof(self, uid):
        records = [["core-v1", i, commitment(item)] for i, item in self.events.items()]
        result = proofs.prove(records, list(self.events).index(uid))
        if not proofs.verify(result, self.tree.root()):
            raise ValueError("invalid inclusion proof")
        return result

    def exam(self, cases):
        if not isinstance(cases, list) or not 1 <= len(cases) <= 500:
            raise ValueError("invalid exam size")
        seen = {(s[1], words) for s, words in self.active}
        ids = set(self.events)
        results = []
        for item in cases:
            scope, words = validate(item)
            key = (scope[1], words)
            if key in seen or item["id"] in ids:
                raise ValueError("exam overlaps training or repeats a case")
            seen.add(key)
            ids.add(item["id"])
            p = self.predict(item["task"], item["language"], item["word"], item["sentence"])
            results.append({"id": item["id"], "answer": p["answer"], "reason": p["reason"],
                            "correct": p["answer"] == item["label"]})
        correct = sum(r["correct"] for r in results)
        skipped = sum(r["answer"] is None for r in results)
        return {"prediction_policy": "article-filter-v2", "exam_sha256": commitment(cases), "head": self.head, "correct": correct,
                "wrong": len(results)-correct-skipped, "abstained": skipped, "results": results}


def transact(path, items=(), expected=None):
    """Serialize writes. A separately saved head detects replacement or truncation."""
    if len(items) > LIMIT:
        raise ValueError("oversized batch")
    core = Core()
    if not items and not path.exists():
        if expected is not None and expected != core.head:
            raise ValueError("missing ledger")
        return core, []
    if items:
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    uri = path.resolve().as_uri() + ("?mode=rwc" if items else "?mode=ro")
    with closing(sqlite3.connect(uri, uri=True)) as db, db:
        db.execute("BEGIN IMMEDIATE" if items else "BEGIN")
        if items:
            db.execute("CREATE TABLE IF NOT EXISTS lessons(seq INTEGER PRIMARY KEY, payload TEXT, head TEXT)")
        for seq, payload, head in db.execute("SELECT seq,payload,head FROM lessons ORDER BY seq"):
            if seq != len(core.events)+1 or not isinstance(payload, str) or len(payload) > 16000:
                raise ValueError("invalid ledger row")
            result = core.apply(json.loads(payload))
            if result["replayed"] or core.head != head:
                raise ValueError("ledger replay mismatch")
        if expected is not None and core.head != expected:
            raise ValueError("unexpected ledger head")
        changes = []
        for item in items:
            result = core.apply(item)
            if not result["replayed"]:
                db.execute("INSERT INTO lessons VALUES(?,?,?)",
                           (len(core.events), json.dumps(item, ensure_ascii=False), core.head))
            changes.append(result)
    return core, changes
