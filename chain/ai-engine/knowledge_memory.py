"""Local append-only evidence ledger. Hashes detect changes, not truth."""
import json
import sqlite3
from pyramid_language import commitment

class Memory:
    def __init__(self, path):
        self.db = sqlite3.connect(path)
        self.db.execute("CREATE TABLE IF NOT EXISTS evidence (seq INTEGER PRIMARY KEY, digest TEXT UNIQUE NOT NULL, payload TEXT NOT NULL)")
        self.db.commit()

    def close(self):
        self.db.close()

    def append(self, claim, source, status="hypothesis", previous=None):
        if status not in ("hypothesis", "supported", "rejected"):
            raise ValueError("invalid status")
        if not isinstance(claim, dict) or not isinstance(source, str) or not source.strip():
            raise ValueError("claim and source required")
        if status != "hypothesis" and previous is None:
            raise ValueError("review requires previous record")
        with self.db:
            if previous is not None:
                old = self.db.execute("SELECT payload FROM evidence WHERE digest=?", (previous,)).fetchone()
                if old is None or json.loads(old[0])["claim"] != claim:
                    raise ValueError("review must reference same claim")
            record = {"schema": 1, "claim": claim, "source": source,
                      "status": status, "previous": previous}
            digest = commitment(record)
            self.db.execute("INSERT OR IGNORE INTO evidence(digest,payload) VALUES (?,?)",
                            (digest, json.dumps(record, ensure_ascii=False, sort_keys=True)))
        return digest

    def checkpoint(self):
        entries = []
        seen = set()
        for digest, payload in self.db.execute("SELECT digest,payload FROM evidence ORDER BY seq"):
            record = json.loads(payload)
            if commitment(record) != digest or (record["previous"] is not None and record["previous"] not in seen):
                raise ValueError("ledger integrity failure")
            entries.append(digest)
            seen.add(digest)
        return {"count": len(entries), "sha256": commitment({"schema": 1, "entries": entries})}
