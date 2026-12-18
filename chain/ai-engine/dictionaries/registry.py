import json
import sqlite3
from dictionaries.normalization import normalize
from importers.source_validator import verify
from importers.jsonl_importer import records

class Registry:
    def __init__(self,path):
        self.db = sqlite3.connect(path)
        self.db.executescript("""
        CREATE TABLE IF NOT EXISTS dictionary_sources(id TEXT PRIMARY KEY, digest TEXT NOT NULL, language TEXT NOT NULL, attribution TEXT NOT NULL);
        CREATE TABLE IF NOT EXISTS dictionary_entries(source TEXT NOT NULL, line INTEGER NOT NULL, word TEXT NOT NULL, normalized TEXT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(source,line));
        CREATE INDEX IF NOT EXISTS dictionary_lookup ON dictionary_entries(normalized,source);
        CREATE TABLE IF NOT EXISTS dictionary_rejections(source TEXT NOT NULL, line INTEGER NOT NULL, reason TEXT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(source,line));
        """)

    def close(self):
        self.db.close()

    def ingest(self,path,source,language,digest,attribution,expected_count=None):
        if not source.strip() or not attribution.strip():
            raise ValueError("source and attribution required")
        digest = verify(path,digest)
        def reject(line,e,reason):
            self.db.execute("INSERT INTO dictionary_rejections VALUES (?,?,?,?)",(source,line,reason,json.dumps(e,ensure_ascii=False)))
        def check_count(count):
            rejected=self.db.execute("SELECT count(*) FROM dictionary_rejections WHERE source=?",(source,)).fetchone()[0]
            if expected_count is not None and count+rejected!=expected_count:
                raise ValueError("subset count mismatch")
            return count
        with self.db:
            old = self.db.execute("SELECT digest,language,attribution FROM dictionary_sources WHERE id=?",(source,)).fetchone()
            if old is not None:
                if old != (digest,language,attribution):
                    raise ValueError("source ID already bound to another snapshot")
                return check_count(self.db.execute("SELECT count(*) FROM dictionary_entries WHERE source=?",(source,)).fetchone()[0])
            self.db.execute("INSERT INTO dictionary_sources VALUES (?,?,?,?)",(source,digest,language,attribution))
            count = 0
            for line,e in records(path,language,reject if expected_count is not None else None):
                self.db.execute("INSERT INTO dictionary_entries VALUES (?,?,?,?,?)",(source,line,e["word"],normalize(e["word"]),json.dumps(e,ensure_ascii=False)))
                count += 1
                if count%100000==0:
                    import sys
                    print(f"{language}: {count} valid entries",file=sys.stderr,flush=True)
            if not count:
                raise ValueError("no matching entries")
            verify(path,digest)
            return check_count(count)

    def search(self,word,limit=20):
        if not 1 <= limit <= 1000:
            raise ValueError("invalid limit")
        rows = self.db.execute("SELECT e.source,e.line,e.payload,s.digest,s.attribution FROM dictionary_entries e JOIN dictionary_sources s ON e.source=s.id WHERE normalized=? ORDER BY e.source,e.line LIMIT ?",(normalize(word),limit))
        return [{"source":s,"line":n,"entry":json.loads(e),"sha256":d,"attribution":a} for s,n,e,d,a in rows]
