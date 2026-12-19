import json
import subprocess
import sys
import unittest
from unittest.mock import patch

import maus02
import test_role_exam as fixtures
from knowledge import immune, role_transfer


class MausBatchTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ExamTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.home = self.f.engine.home
        self.folder = self.home / "role-transfer" / "maus02"
        self.db = self.f.engine.db
        line = 1000
        for pool in maus02.POOLS.values():
            for word in pool.split()[:5]:
                line += 1
                self.db.execute("INSERT INTO dictionary_entries VALUES('s',?,?,?)",
                                (line,word.lower(),json.dumps(dict(word=word,pos="noun"))))
        self.db.commit()

    def add_senses(self):
        data = dict(word="Maus",pos="noun",senses=[dict(glosses=[s]) for s in maus02.GLOSSES.values()])
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',2000,'maus',?)",(json.dumps(data),))
        self.db.commit()

    def test_roundtrip(self):
        self.add_senses()
        before = self.f.engine.path.read_bytes()
        result = maus02.run(self.home)
        self.assertEqual(len(set(result["sentences"])),15)
        self.assertEqual(result["grade"]["trials"],dict(negative_object=8,control=7))
        self.assertFalse(result["grade"]["independent_exam"])
        key = immune.read_candidate(self.folder/"answers.json")["answers"]
        self.assertEqual(list(key.values()).count(None),3)
        self.assertEqual(self.f.engine.path.read_bytes(),before)
        self.assertEqual(self.folder.stat().st_mode & 0o077,0)

    def test_aligned_senses(self):
        with patch.object(maus02,"GLOSSES",{"device":"device","animal":"animal"}):
            result = maus02.run(self.home)
        grade = result["grade"]
        self.assertEqual(grade["gained"],[2,4,6,8,10,12])
        self.assertEqual(grade["new_wrong_answers"],[14,15])

    def test_repeat(self):
        self.add_senses()
        r = maus02.run(self.home)
        files = {f:f.read_bytes() for f in self.folder.iterdir()}
        again = maus02.run(self.home)
        self.assertTrue(again["reused"])
        self.assertEqual(r["grade"],again["grade"])
        self.assertEqual(files,{f:f.read_bytes() for f in self.folder.iterdir()})

    def test_conflict(self):
        self.add_senses()
        self.folder.mkdir(parents=True)
        file = self.folder/"questions.json"
        file.write_text("{}")
        with self.assertRaises(ValueError):
            maus02.run(self.home)
        self.assertEqual(file.read_text(),"{}")

    def test_missing(self):
        with self.assertRaises(ValueError):
            maus02.run(self.home)
        self.assertFalse(self.folder.exists())

    def test_skip(self):
        self.add_senses()
        excluded = {role_transfer.tokens("Der Webdesigner benutzt eine Maus.")}
        packet,_,_ = maus02.generate(self.db,self.f.engine.core,set(),excluded)
        self.assertTrue(all("Webdesigner" not in q["sentence"] for q in packet["questions"]))

    def test_altered(self):
        self.add_senses()
        maus02.run(self.home)
        (self.folder/"predictions.json").write_text(json.dumps({"report_sha256":"0"*64}))
        with self.assertRaises(ValueError):
            maus02.run(self.home)

    def test_cli(self):
        self.add_senses()
        r = json.loads(subprocess.check_output([sys.executable,"-B",maus02.__file__,"--home",str(self.home)]))
        self.assertEqual(r["grade"]["total"],15)
