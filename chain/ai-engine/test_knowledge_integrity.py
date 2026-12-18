import hashlib
import json
import sqlite3
import tempfile
import unittest
from pathlib import Path
from knowledge.merkle import Accumulator,leaf,parent
from knowledge.historical_index import ingest,search
from learning_cycle import persist

class IntegrityTests(unittest.TestCase):
    def test_merkle(self):
        a=Accumulator()
        for x in [1,2,3]:
            a.append(x)
        self.assertEqual(a.root(),parent(parent(leaf(1),leaf(2)),leaf(3)).hex())
        a.append(4)
        self.assertEqual(a.root(),parent(parent(leaf(1),leaf(2)),parent(leaf(3),leaf(4))).hex())
    def test_pages(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/"pages"
            r={"pdf_sha256":"a"*64,"scan_page":1,"source":"fixture","text":"Wort","text_sha256":hashlib.sha256(b"Wort").hexdigest()}
            path.write_text(json.dumps(r)+"\n",encoding="utf-8")
            db=sqlite3.connect(":memory:")
            try:
                self.assertEqual(ingest(db,path),1)
                self.assertEqual(ingest(db,path),1)
                self.assertEqual(len(search(db,"wort")),1)
                r["text"]="changed"
                path.write_text(json.dumps(r)+"\n",encoding="utf-8")
                with self.assertRaises(ValueError):
                    ingest(db,path)
            finally:
                db.close()
    def test_persist(self):
        with tempfile.TemporaryDirectory() as d:
            self.assertEqual(persist(d,{"a":1}),persist(d,{"a":1}))
            self.assertNotEqual(persist(d,{"a":1}),persist(d,{"a":2}))
