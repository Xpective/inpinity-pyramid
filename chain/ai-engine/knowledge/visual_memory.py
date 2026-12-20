"""Private visual episodes. Descriptors are supplied by the local client, not attested."""
from contextlib import closing
import json
import re
import sqlite3
import unicodedata
from pathlib import Path
from secrets import token_hex

LANGS = frozenset("de en el grc he ru la arc got goh gmh".split())
TEMPLATES = {"Kreis", "Dreieck", "Quadrat", "Rechteck", "Ellipse", "Ring", "Raute"}


def require(ok):
    if not ok:
        raise ValueError("Ungültige Bildanfrage")


def clean(value, limit=64, optional=False):
    require(isinstance(value, str) and value.isprintable() and len(value) <= limit)
    text = unicodedata.normalize("NFC", value.strip())
    require(optional or text)
    return text


def validate(q):
    require(isinstance(q, dict))
    op = q.get("op")
    keys = {
        "status": "", "motif": "language word", "word": "language word",
        "observe": "id mask vector template", "forget": "id revision confirm",
        "review": "id revision verdict word language note confirm",
    }
    require(isinstance(op, str) and op in keys and set(q) == {"op", *keys[op].split()})
    q = q.copy()
    if "id" in q:
        require(isinstance(q["id"], str) and re.fullmatch("[0-9a-f]{64}", q["id"]))
    if "revision" in q:
        require(isinstance(q["revision"], str) and re.fullmatch("[0-9a-f]{32}", q["revision"]))
        require(q["confirm"] is True)
    if "language" in q:
        require(isinstance(q["language"], str) and q["language"] in LANGS)
        q["word"] = clean(q["word"], optional=op == "review")
    if op == "observe":
        mask, vector = q["mask"], q["vector"]
        require(mask is None or (isinstance(mask, str) and re.fullmatch("[01]{1024}", mask) and "1" in mask))
        require(isinstance(vector, list) and len(vector) == 64 and
                all(type(n) is int and 0 <= n <= 255 for n in vector) and any(vector[3::4]))
        require(q["template"] is None or (mask and isinstance(q["template"], str) and q["template"] in TEMPLATES))
    if op == "review":
        require(q["verdict"] in ("yes", "partial", "no", "correct"))
        q["note"] = clean(q["note"], 360, True)
    return q


def initialize(db):
    db.execute("""CREATE TABLE IF NOT EXISTS images(
      id TEXT PRIMARY KEY, mask TEXT, vector TEXT NOT NULL, template TEXT,
      revision TEXT NOT NULL, shown TEXT NOT NULL, created TEXT DEFAULT CURRENT_TIMESTAMP)""")
    db.execute("""CREATE TABLE IF NOT EXISTS reviews(
      seq INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL REFERENCES images ON DELETE CASCADE,
      verdict TEXT NOT NULL, word TEXT NOT NULL, language TEXT NOT NULL,
      note TEXT NOT NULL, shown TEXT NOT NULL, created TEXT DEFAULT CURRENT_TIMESTAMP)""")
    db.execute("CREATE INDEX IF NOT EXISTS reviews_id ON reviews(id,seq)")
    db.execute("""CREATE VIEW IF NOT EXISTS latest AS
      SELECT r.* FROM reviews r WHERE seq=(SELECT max(seq) FROM reviews WHERE id=r.id)""")


def rotations(mask):
    for _ in range(4):
        yield int(mask, 2)
        mask = "".join(mask[(31-x)*32+y] for y in range(32) for x in range(32))


def predict(db, image):
    # A decision applies to a single image. Only the current accepted label can teach others.
    last = db.execute("SELECT * FROM latest WHERE id=?", (image["id"],)).fetchone()
    if last:
        if last["verdict"] in ("yes", "correct"):
            return dict(reason="recall", word=last["word"], language=last["language"])
        return dict(reason=last["verdict"])
    variants = list(rotations(image["mask"])) if image["mask"] else []
    vector = json.loads(image["vector"])
    ranked = {}
    for row in db.execute("""SELECT i.mask,i.vector,l.word,l.language,i.id FROM images i
        JOIN latest l ON l.id=i.id WHERE l.verdict IN ('yes','correct')"""):
        if variants:
            if not row["mask"]:
                continue
            target = int(row["mask"], 2)
            score = max(bin(target & a).count("1") / bin(target | a).count("1") for a in variants)
        else:
            if row["mask"]:
                continue
            sample = json.loads(row["vector"])
            score = 1 - sum(abs(a-b) for a,b in zip(vector, sample)) / (64*255)
        key = (row["word"], row["language"])
        ranked[key] = max(ranked.get(key, (0, "")), (score, row["id"]))
    choices = sorted(ranked.items(), key=lambda p: p[1], reverse=True)
    if choices and choices[0][1][0] >= (0.90 if variants else 0.96):
        (word, lang), (score, source) = choices[0]
        if len(choices)>1 and score - choices[1][1][0] < 0.06:
            return dict(reason="ambiguous", alternatives=[word, choices[1][0][0]])
        return dict(reason="shape" if variants else "color", score=round(score, 4),
                    word=word, language=lang, source=source)
    if image["template"]:
        return dict(reason="template", word=image["template"], language="de")
    return dict(reason="unknown")


def stats(db):
    count = db.execute("SELECT count(*) FROM images").fetchone()[0]
    steps = db.execute("SELECT count(*) FROM reviews").fetchone()[0]
    active = dict(db.execute("SELECT verdict,count(*) FROM latest GROUP BY verdict"))
    return dict(images=count, steps=steps, accepted=active.get("yes", 0)+active.get("correct", 0),
                partial=active.get("partial", 0), rejected=active.get("no", 0),
                pending=count-sum(active.values()))


def process(home, request):
    q = validate(request)
    directory = Path(home) / "visual-memory"
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    with closing(sqlite3.connect(directory / "examples.sqlite", timeout=5)) as db, db:
        db.row_factory = sqlite3.Row
        db.execute("PRAGMA foreign_keys=ON")
        db.execute("BEGIN IMMEDIATE")
        initialize(db)
        result = dict(kind="visual-memory-v1", changed=False, consensus_mutated=False)
        op = q["op"]
        if op == "motif":
            result["models"] = [dict(id=uid, mask=mask, vector=json.loads(vector), note=note)
                for uid,mask,vector,note in db.execute("""SELECT i.id,i.mask,i.vector,l.note
                FROM images i JOIN latest l ON i.id=l.id WHERE l.word=? AND l.language=?
                AND l.verdict IN ('yes','correct') ORDER BY l.seq DESC LIMIT 8""",
                (q["word"],q["language"]))]
        if op == "word":
            result["examples"] = [dict(r) for r in db.execute("""SELECT id,note,created FROM latest
                WHERE word=? AND language=? AND verdict IN ('yes','correct') ORDER BY seq DESC LIMIT 8""",
                (q["word"],q["language"]))]
        if "id" in q:
            uid = q["id"]
            row = db.execute("SELECT * FROM images WHERE id=?", (uid,)).fetchone()
            if op == "observe":
                data = json.dumps(q["vector"], separators=(",",":"))
                if row is None:
                    db.execute("INSERT INTO images(id,mask,vector,template,revision,shown) VALUES(?,?,?,?,?,?)",
                               (uid,q["mask"],data,q["template"],token_hex(16),"{}"))
                    row = db.execute("SELECT * FROM images WHERE id=?", (uid,)).fetchone()
                    result["changed"] = True
                elif row["mask"] != q["mask"] or row["vector"] != data:
                    return dict(result, error="descriptor_changed")
            elif row is None or q["revision"] != row["revision"]:
                return dict(result, error="stale")
            if op == "forget":
                db.execute("DELETE FROM images WHERE id=?", (uid,))
                result["changed"] = True
            else:
                if op == "review":
                    shown = json.loads(row["shown"])
                    if shown != predict(db, row):
                        return dict(result, error="stale")
                    verdict = q["verdict"]
                    if verdict == "correct":
                        require(q["word"])
                    else:
                        require(shown.get("word") and not q["word"] and q["language"] == shown["language"])
                        q["word"] = shown["word"]
                    new = (verdict,q["word"],q["language"],q["note"])
                    old = db.execute("SELECT verdict,word,language,note FROM latest WHERE id=?", (uid,)).fetchone()
                    if not old or tuple(old) != new:
                        db.execute("INSERT INTO reviews(id,verdict,word,language,note,shown) VALUES(?,?,?,?,?,?)",
                                   (uid,*new,row["shown"]))
                        result["changed"] = True
                suggestion = predict(db,row)
                shown_json = json.dumps(suggestion,sort_keys=True)
                revision = row["revision"]
                if row["shown"] != shown_json or result["changed"]:
                    revision = token_hex(16)
                    db.execute("UPDATE images SET revision=?,shown=? WHERE id=?", (revision,shown_json,uid))
                history = [dict(r) for r in db.execute("""SELECT seq,verdict,word,language,note,created
                    FROM reviews WHERE id=? ORDER BY seq DESC LIMIT 6""", (uid,))]
                result.update(id=uid, revision=revision, suggestion=suggestion, history=history)
        result["stats"] = stats(db)
        return result
