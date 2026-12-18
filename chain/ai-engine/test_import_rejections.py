import hashlib
import json
import tempfile
import unittest
from pathlib import Path
from dictionaries.registry import Registry

class RejectionTests(unittest.TestCase):
    def test_quarantine_and_resume(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/"data.jsonl"
            p.write_text("".join(json.dumps({"lang_code":"de","word":w})+"\n" for w in ["Wort","",None,"Baum"]),encoding="utf-8")
            sha=hashlib.sha256(p.read_bytes()).hexdigest()
            db=Registry(":memory:")
            try:
                args=(p,"fixture","de",sha,"synthetic")
                with self.assertRaises(ValueError):
                    db.ingest(*args)
                with self.assertRaises(ValueError):
                    db.ingest(*args,expected_count=5)
                self.assertEqual(db.db.execute("SELECT count(*) FROM dictionary_sources").fetchone()[0],0)
                self.assertEqual(db.ingest(*args,expected_count=4),2)
                self.assertEqual(db.ingest(*args,expected_count=4),2)
                self.assertEqual(db.db.execute("SELECT line FROM dictionary_rejections ORDER BY line").fetchall(),[(2,),(3,)])
                self.assertEqual(len(db.search("Baum")),1)
            finally:
                db.close()
