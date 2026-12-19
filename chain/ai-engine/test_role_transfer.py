import json
import subprocess
import sys
import unittest

import test_role_exam as fixtures
from ai_core import DATA
from knowledge import role_transfer as trial
from pyramid_language import commitment


NEG = "Der Hund benutzt keine Maus."


class TransferTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ExamTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.folder = self.f.engine.home / "role-transfer" / "new"

    def prepare(self, sentence=NEG, choice="2"):
        return self.f.stage(transfer=True, inputs=["Deutsch","Test",sentence,choice,"Grund","","ja"])

    def predict(self):
        return self.f.stage("predict",transfer=True)

    def grade(self, pin):
        return self.f.stage("grade",transfer=True,pin=pin)

    def test_gain(self):
        before = self.f.engine.path.read_bytes()
        self.prepare()
        pred = self.predict()
        self.assertEqual(pred["rows"][0]["trial"],"negative_object")
        r = self.grade(pred["report_sha256"])
        self.assertEqual(r["gained"],[1])
        self.assertEqual(r["counts"]["v12"]["missed_answer"],1)
        self.assertEqual(r["counts"]["v36"]["correct_answer"],1)
        self.assertFalse(r["automatic_learning"] or r["activated"] or r["independent_exam"])
        self.assertEqual(before,self.f.engine.path.read_bytes())
        self.assertFalse(self.f.folder.exists())

    def test_abstention(self):
        self.prepare(choice="0")
        r = self.grade(self.predict()["report_sha256"])
        self.assertEqual(r["regressed"],[1])
        self.assertEqual(r["new_wrong_answers"],[1])

    def test_wrong(self):
        self.prepare(choice="1")
        r = self.grade(self.predict()["report_sha256"])
        self.assertEqual(r["regressed"],[])
        self.assertEqual(r["decision"],"review_errors")

    def test_control(self):
        self.prepare(fixtures.TEXT)
        r = self.grade(self.predict()["report_sha256"])
        self.assertEqual(r["trials"],{"control":1})
        self.assertEqual(r["changed"],[])

    def test_ambiguous(self):
        self.prepare("Die Maus benutzt keine Katze.")
        self.assertEqual(self.predict()["rows"][0]["trial"],"control")

    def test_double(self):
        self.prepare("Kein Hund benutzt keine Maus.")
        self.assertEqual(self.predict()["rows"][0]["trial"],"control")

    def test_separation(self):
        self.prepare()
        for name in ("answers","rubric"):
            (self.folder/(name+".json")).rename(self.folder/name)
        self.assertEqual(self.predict()["mode"],"prediction_only")

    def test_pin(self):
        self.prepare()
        self.predict()
        with self.assertRaises(ValueError):
            self.grade("0"*64)

    def test_altered(self):
        self.prepare()
        pin = self.predict()["report_sha256"]
        (self.folder/"predictions.json").write_text("{}")
        with self.assertRaises(ValueError):
            self.grade(pin)

    def test_previous_exam(self):
        self.f.stage()
        r = self.f.stage(transfer=True, inputs=["Deutsch","Test",NEG,""])
        self.assertEqual(r["decision"],"cancelled")

    def test_reverse_overlap(self):
        self.f.stage(inputs=["Deutsch","Test",NEG,"2","Grund","","ja"])
        r = self.f.stage(transfer=True, inputs=["Deutsch","Test",fixtures.TEXT,""])
        self.assertEqual(r["decision"],"cancelled")

    def test_practice(self):
        self.prepare()
        folder = self.f.engine.home / "role-practice"
        folder.mkdir(exist_ok=True)
        packet = dict(schema=1,kind="dictionary-practice",contexts=[
            dict(id="a",word="Maus",language="de",sentence=fixtures.TEXT)])
        (folder/"old.json").write_text(json.dumps(packet))
        with self.assertRaises(ValueError):
            self.predict()

    def test_cli(self):
        cmd = [sys.executable,"-B",str(DATA.parent/"ai_core.py"),"--home",
               str(self.f.engine.home),"role-exam"]
        args = ["--exam-id","new","--transfer"]
        self.prepare()
        r = json.loads(subprocess.check_output(cmd+["predict"]+args))
        grade = json.loads(subprocess.check_output(cmd+["grade"]+args+["--prediction-sha256",r["report_sha256"]]))
        self.assertEqual(grade.pop("report_sha256"),commitment(grade))
        self.assertEqual(grade["kind"],trial.POLICY["kind"])
