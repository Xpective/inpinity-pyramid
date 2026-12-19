"""Opt-in local answer inbox; no learning, rewards, wallet, or chain access."""
from contextlib import closing
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3

LIMIT = 100
HEX = re.compile(r"[a-f0-9]{64}")


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, ensure_ascii=False,
                                     separators=(",", ":")).encode()).hexdigest()


def validate(data):
    if not isinstance(data, dict) or set(data) != {"task_id", "snapshot_sha256", "answer", "source"}:
        raise ValueError("invalid answer fields")
    for k in ("task_id", "snapshot_sha256"):
        if not isinstance(data[k], str) or not HEX.fullmatch(data[k]):
            raise ValueError("invalid question reference")
    for k, limit in (("answer", 1000), ("source", 300)):
        v = data[k]
        if not isinstance(v, str) or len(v) > limit or any(
                not ch.isprintable() and ch not in "\n\r\t" for ch in v):
            raise ValueError("invalid answer text")
    if not data["answer"].strip():
        raise ValueError("answer required")
    return dict(data, answer=data["answer"].strip(), source=data["source"].strip())


def snapshot(report, question):
    return digest([report["queue"]["lesson_head"], report["queue"]["link_head"],
                   {k: v for k, v in question.items() if k != "snapshot_sha256"}])


def annotate(report):
    if report.get("kind") != "inpinity-contextual-questions":
        raise ValueError("invalid context report")
    for q in report["questions"]:
        q["snapshot_sha256"] = snapshot(report, q)
    return report


class Inbox:
    def __init__(self, path):
        self.path = Path(path)

    def connect(self):
        folder = self.path.parent
        folder.mkdir(mode=0o700, parents=True, exist_ok=True)
        if folder.is_symlink() or folder.stat().st_mode & 0o077:
            raise OSError("private inbox directory required")
        fd = os.open(self.path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
        try:
            if os.fstat(fd).st_mode & 0o077:
                raise OSError("private inbox file required")
        finally:
            os.close(fd)
        return sqlite3.connect(self.path, timeout=5)

    def list(self):
        if not self.path.exists():
            return []
        with closing(self.connect()) as db, db:
            db.execute("BEGIN")
            if db.execute("SELECT 1 FROM sqlite_master WHERE type='table' AND name='answers'").fetchone() is None:
                return []
            rows = db.execute("SELECT payload FROM answers ORDER BY seq LIMIT ?", (LIMIT+1,)).fetchall()
            if len(rows) > LIMIT:
                raise ValueError("inbox limit exceeded")
            return [json.loads(r[0]) for r in rows]

    def submit(self, data, report):
        data = validate(data)
        if report.get("kind") != "inpinity-contextual-questions" or report.get("local_only") is not True:
            raise ValueError("invalid context report")
        matches = [q for q in report["questions"] if q["id"] == data["task_id"] and q.get("resolved") is True]
        if len(matches) != 1 or snapshot(report, matches[0]) != data["snapshot_sha256"]:
            raise ValueError("question changed; reload")
        q = matches[0]
        record = dict(data, question=q["question"], context=q["context"], evidence=q["evidence"],
                      lesson_head=report["queue"]["lesson_head"], link_head=report["queue"]["link_head"],
                      status="pending_review", learning_mutated=False, reward_reserved=False)
        record["id"] = digest(record)
        payload = json.dumps(record, ensure_ascii=True)
        if len(payload) > 65536:
            raise ValueError("answer record too large")
        with closing(self.connect()) as db, db:
            db.execute("BEGIN IMMEDIATE")
            db.execute("CREATE TABLE IF NOT EXISTS answers(seq INTEGER PRIMARY KEY, task TEXT UNIQUE, payload TEXT NOT NULL)")
            existing = db.execute("SELECT payload FROM answers WHERE task=?", (data["task_id"],)).fetchone()
            if existing:
                saved = json.loads(existing[0])
                if saved == record:
                    return saved
                raise ValueError("answer already submitted for this task")
            if db.execute("SELECT count(*) FROM answers").fetchone()[0] >= LIMIT:
                raise ValueError("inbox full")
            db.execute("INSERT INTO answers(task,payload) VALUES(?,?)", (data["task_id"],payload))
        return record


def default():
    return Inbox(Path.home()/".inpinity-ai"/"explorer-answers"/"inbox.sqlite")
