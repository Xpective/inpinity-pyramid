import gzip
import json
import tempfile
import unittest
from pathlib import Path
from importers.split_snapshot import split
from import_snapshot import ingest_snapshot
from dictionaries.registry import Registry

class SnapshotTests(unittest.TestCase):
    def test_roundtrip(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            raw=root/"raw.jsonl.gz"
            with gzip.open(raw,"wt",encoding="utf-8") as f:
                for lang,word in [("de","Mutter"),("he","שלום"),("en","peace")]:
                    f.write(json.dumps({"lang_code":lang,"word":word})+"\n")
            target=root/"subset"
            split(raw,target,"fixture","synthetic test")
            db=Registry(":memory:")
            try:
                self.assertEqual(ingest_snapshot(target,db),{"de":1,"he":1})
                self.assertEqual(ingest_snapshot(target,db),{"de":1,"he":1})
                self.assertEqual(db.search("Mutter")[0]["entry"]["word"],"Mutter")
                self.assertEqual(db.search("peace"),[])
            finally:
                db.close()
            with self.assertRaises(FileExistsError):
                split(raw,target,"fixture","test")
