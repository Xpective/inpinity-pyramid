import hashlib
import tempfile
import unittest
from pathlib import Path
from dictionaries.registry import Registry

class DictionaryTests(unittest.TestCase):
    def test_import(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)/"sample.jsonl"
            p.write_text('{"word":"Mutter","lang_code":"de","senses":[{"glosses":["mother"]}]}\n',encoding="utf-8")
            digest = hashlib.sha256(p.read_bytes()).hexdigest()
            db = Registry(":memory:")
            try:
                self.assertEqual(db.ingest(p,"fixture","de",digest,"synthetic test"),1)
                self.assertEqual(db.ingest(p,"fixture","de",digest,"synthetic test"),1)
                self.assertEqual(db.search("MUTTER")[0]["entry"]["word"],"Mutter")
                with self.assertRaises(ValueError):
                    db.ingest(p,"bad","de","0"*64,"test")
            finally:
                db.close()
