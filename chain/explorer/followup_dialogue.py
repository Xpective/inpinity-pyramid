"""Local follow-up replies. No knowledge admission or payment."""
from contextlib import closing
import json

from answer_inbox import HEX, LIMIT, digest
from answer_review import assess

MAX_PER_ANSWER = 3


def validate(data):
    if not isinstance(data, dict) or set(data) != {
            "answer_id", "review_sha256", "index", "answer", "source"}:
        raise ValueError("invalid follow-up fields")
    for key in ("answer_id", "review_sha256"):
        if not isinstance(data[key], str) or not HEX.fullmatch(data[key]):
            raise ValueError("invalid follow-up reference")
    if type(data["index"]) is not int or not 0 <= data["index"] < MAX_PER_ANSWER:
        raise ValueError("invalid follow-up index")
    for key, limit in (("answer", 800), ("source", 200)):
        value = data[key]
        if not isinstance(value, str) or len(value) > limit or any(
                not ch.isprintable() and ch not in "\n\r\t" for ch in value):
            raise ValueError("invalid follow-up text")
    if not data["answer"].strip():
        raise ValueError("empty follow-up answer")
    return dict(data, answer=data["answer"].strip(), source=data["source"].strip())


def read(inbox, answer_id):
    if not inbox.path.exists():
        return []
    with closing(inbox.connect()) as db, db:
        db.execute("BEGIN")
        if db.execute("SELECT 1 FROM sqlite_master WHERE type='table' AND name='followup_replies'").fetchone() is None:
            return []
        rows = db.execute("SELECT payload FROM followup_replies WHERE answer_id=? ORDER BY idx LIMIT ?",
                          (answer_id, MAX_PER_ANSWER+1)).fetchall()
        if len(rows) > MAX_PER_ANSWER:
            raise ValueError("follow-up limit exceeded")
        result = []
        for (payload,) in rows:
            row = json.loads(payload)
            if row["answer_id"] != answer_id or row["id"] != digest({k:v for k,v in row.items() if k != "id"}):
                raise ValueError("invalid saved follow-up")
            result.append(row)
        return result


def view(inbox, record, report):
    review = assess(record, report)
    replies = read(inbox, record["id"])
    review_hash = digest(review)
    current = [r for r in replies if r["review_sha256"] == review_hash]
    # Old replies remain visible, but are never treated as current evidence.
    historical = [r for r in replies if r["review_sha256"] != review_hash]
    return dict(review, review_sha256=review_hash, replies=current,
                historical_replies=historical,
                can_reply=review["decision"] == "needs_human_review" and not historical,
                dialogue_complete=review["decision"] == "needs_human_review"
                    and bool(review["followups"]) and len(current) == len(review["followups"]))


def submit(inbox, record, report, data):
    data = validate(data)
    review = assess(record, report)
    if (data["answer_id"] != record["id"] or review["decision"] != "needs_human_review"
            or data["review_sha256"] != digest(review)
            or not data["index"] < len(review["followups"])):
        raise ValueError("stale or invalid follow-up")
    row = dict(data, question=review["followups"][data["index"]],
               status="pending_review", learning_mutated=False, reward_reserved=False,
               real_payment=False)
    row["id"] = digest(row)
    payload = json.dumps(row, ensure_ascii=True)
    with closing(inbox.connect()) as db, db:
        db.execute("BEGIN IMMEDIATE")
        db.execute("CREATE TABLE IF NOT EXISTS followup_replies (answer_id TEXT NOT NULL, idx INTEGER NOT NULL, review_hash TEXT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(answer_id,idx))")
        old = db.execute("SELECT payload FROM followup_replies WHERE answer_id=? AND idx=?",
                         (record["id"], data["index"])).fetchone()
        if old:
            if json.loads(old[0]) == row:
                return row
            raise ValueError("follow-up already answered")
        hashes = db.execute("SELECT DISTINCT review_hash FROM followup_replies WHERE answer_id=?", (record["id"],)).fetchall()
        if any(h[0] != data["review_sha256"] for h in hashes):
            raise ValueError("prior review changed")
        if db.execute("SELECT count(*) FROM followup_replies").fetchone()[0] >= LIMIT*MAX_PER_ANSWER:
            raise ValueError("follow-up inbox full")
        db.execute("INSERT INTO followup_replies VALUES(?,?,?,?)",
                   (record["id"],data["index"],data["review_sha256"],payload))
    return row
