import gzip
import hashlib
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

from dictionaries.registry import Registry
from knowledge import dictionary_snapshot as d


class DictionarySnapshotTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.db=self.root/"dictionary.sqlite"
        self.raw=self.root/"de.jsonl.gz"
        rows=[{"lang_code":"de","word":"Haus","senses":[{"glosses":["building"]}]},
              {"lang_code":"de","word":"Häuser"},{"lang_code":"he","word":"בית"},
              {"lang_code":"de","word":""}]
        with gzip.open(self.raw,"wt",encoding="utf-8") as f:
            for r in rows:f.write(json.dumps(r,ensure_ascii=False)+"\n")
        self.he=self.root/"he.jsonl"
        self.he.write_text(json.dumps(rows[2],ensure_ascii=False)+"\n",encoding="utf-8")
        self.mapping={"de-fixture":str(self.raw),"he-fixture":str(self.he)}
        db=Registry(self.db)
        try:
            for sid,path,lang,count in (("de-fixture",self.raw,"de",3),("he-fixture",self.he,"he",1)):
                db.ingest(path,sid,lang,hashlib.sha256(path.read_bytes()).hexdigest(),"synthetic attribution",
                          expected_count=count)
            self.hits=db.search("HAUS")
        finally:db.close()

    def test_roundtrip(self):
        package=self.root/"package"
        result=d.capture(self.db,self.mapping,package)
        pin=result["manifest_sha256"]
        self.assertEqual(result["state"]["dictionary_entries"]["count"],3)
        self.assertEqual(result["state"]["dictionary_rejections"]["count"],1)
        self.assertEqual(result,d.verify(package,pin))
        recovered=self.root/"recovered"
        self.assertEqual(d.verify(package,pin,recovered),result)
        self.assertEqual(d.database_state(recovered/"dictionary.sqlite"),d.database_state(self.db))
        registry=Registry(recovered/"dictionary.sqlite")
        try:self.assertEqual(registry.search("HAUS"),self.hits)
        finally:registry.close()
        with self.assertRaises(FileExistsError):d.verify(package,pin,recovered)
        with self.assertRaises(ValueError):d.verify(package,"0"*64)
        self.assertFalse(result["source_truth_verified"])
        self.assertFalse(result["stored_on_chain"])
        obj=next((package/"sources").iterdir())
        with obj.open("ab") as f:f.write(b"x")
        with self.assertRaises(ValueError):d.verify(package,pin)

    def test_source_coverage_and_original_state(self):
        with self.assertRaises(ValueError):
            d.capture(self.db,{"de-fixture":str(self.raw)},self.root/"missing")
        with sqlite3.connect(self.db) as db:
            db.execute("UPDATE dictionary_entries SET normalized='forged' WHERE source='de-fixture' AND line=1")
        with self.assertRaises(ValueError):d.capture(self.db,self.mapping,self.root/"forged")
        self.assertFalse((self.root/"forged").exists())
        self.raw.write_bytes(b"not original")
        with self.assertRaises(ValueError):d.capture(self.db,self.mapping,self.root/"altered")
        self.assertFalse((self.root/"altered").exists())

    def test_missing_database(self):
        with self.assertRaises(ValueError):d.database_state(self.root/"missing.sqlite")
        self.assertFalse((self.root/"missing.sqlite").exists())


if __name__=="__main__":
    unittest.main()
