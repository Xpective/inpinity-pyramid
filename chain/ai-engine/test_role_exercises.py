import json
import sqlite3
import subprocess
import sys
import unittest
from contextlib import closing

import test_role_analysis as fixtures
from ai_core import DATA
from knowledge import practice, role_exercises as ex
from pyramid_language import commitment


class ExercisesTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.AnalysisTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.home = self.f.f.engine.home
        self.out = self.home / "role-practice" / "new.json"
        self.tasks = [dict(reason=k, rank=i) for i,k in enumerate(ex.SLOTS, 1)]
        with closing(sqlite3.connect(self.home / "dictionaries.sqlite")) as db:
            for i, word in enumerate("Designer Fotograf Bussard Habicht Forscher Wurm Floh".split()):
                db.execute("INSERT INTO dictionary_entries VALUES('s',?,?,?)",
                           (800+i, word.lower(), json.dumps(dict(word=word, pos="noun"))))
            db.commit()

    def run_stage(self, **kw):
        return self.f.f.stage("exercises", pin=self.f.pin, **kw)

    def test_preview(self):
        before = self.f.f.engine.path.read_bytes()
        result = self.run_stage()
        self.assertEqual(result["count"], 3)
        self.assertEqual(result, self.run_stage())
        self.assertFalse(self.out.exists())
        self.assertFalse(result["automatic_learning"])
        self.assertNotIn("privat", json.dumps(result))
        self.assertEqual(before, self.f.f.engine.path.read_bytes())

    def test_export(self):
        result = self.run_stage(export_practice=True)
        packet = json.loads(self.out.read_text())
        self.assertEqual(practice.contexts(packet), result["contexts"])
        self.assertEqual(commitment(packet), result["packet_sha256"])
        with self.assertRaises(FileExistsError):
            self.run_stage(export_practice=True)

    def test_all(self):
        with closing(sqlite3.connect(self.home / "dictionaries.sqlite")) as db:
            items, groups, missing, _ = ex.generate(db, self.tasks, set(), set())
        self.assertEqual(len(items), 11)
        self.assertFalse(missing)
        self.assertEqual(groups[-1]["roles"], ["subject", "object"])
        self.assertEqual(items[3]["sentence"].replace(" eine ", " keine "), items[4]["sentence"])
        self.assertEqual(len({i["sentence"] for i in items}), 11)

    def test_review_excludes_pair(self):
        reviews = {commitment(["Maus", "Der Designer benutzt keine Maus."])}
        with closing(sqlite3.connect(self.home / "dictionaries.sqlite")) as db:
            items, _, _, _ = ex.generate(db, self.tasks[1:2], set(), reviews)
        self.assertNotIn("Designer", str(items))
        self.assertIn("Fotograf", str(items))

    def test_missing(self):
        with closing(sqlite3.connect(self.home / "dictionaries.sqlite")) as db:
            items, _, missing, _ = ex.generate(db, self.tasks, {"designer", "fotograf"}, set())
        self.assertEqual(len(missing), 2)
        self.assertNotIn("Designer", str(items))

    def test_other_exam(self):
        other = self.home / "role-exams" / "second"
        other.mkdir()
        packet = json.loads((self.f.f.folder / "questions.json").read_text())
        packet["exam_id"] = "second"
        packet["questions"][0]["sentence"] = "Die Maus benutzt der Designer."
        (other / "questions.json").write_text(json.dumps(packet))
        (other / "manifest.json").write_text(json.dumps(dict(question_sha256=commitment(packet))))
        result = self.run_stage()
        self.assertNotIn("Designer", str(result))
        self.assertIn("Fotograf", str(result))

    def test_budget(self):
        self.assertEqual(self.run_stage(minutes=0, export_practice=True)["count"], 0)
        self.assertFalse(self.out.exists())

    def test_bad_pin(self):
        with self.assertRaises(ValueError):
            self.f.f.stage("exercises", pin="0"*64, export_practice=True)
        self.assertFalse(self.out.exists())

    def test_wrong_stage(self):
        with self.assertRaises(ValueError):
            self.f.f.stage("grade", pin=self.f.pin, export_practice=True)

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.home), "role-exam", "exercises", "--exam-id", "new",
               "--prediction-sha256", self.f.pin]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.run_stage())
