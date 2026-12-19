import json
import subprocess
import sys
import unittest

import test_role_continuity as fixtures
from ai_core import DATA
from knowledge import role_deepen as rd, role_continuity as rc, role_paths
from pyramid_language import commitment


class DeepTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ContinuityTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.db = self.f.f.db

    def inputs(self, context="A lepton, a coin.", other="An elementary particle, without further details."):
        self.f.f.f.add(senses=[dict(glosses=[context])])
        for word, text in [("coin","A coin."), ("elementary particle",other)]:
            self.f.f.add(word)
            self.f.f.add("lepton", senses=[dict(glosses=[text])])
        defs = self.f.f.f.result()
        paths = role_paths.build(self.db, defs)
        return defs, paths, rc.build(self.db, defs, paths)

    def test_marker(self):
        r = rd.build(self.db, *self.inputs(), 1, 5)["rows"][0]
        self.assertEqual(r["context_markers"], [])
        self.assertEqual(r["reading_markers"][0]["words"], ["without"])
        self.assertNotEqual(r["reading_markers"][0]["line"], r["cue_candidates"][0]["line"])
        self.assertEqual(r["after"], "check_negation")

    def test_full(self):
        data = self.inputs("A lepton, " + "small "*30 + "coin.", "An elementary particle.")
        r = rd.build(self.db, *data, 1, 5)["rows"][0]
        self.assertEqual((r["before"],r["after"]), ("incomplete","review_overlap"))
        self.assertGreater(r["added_characters"], 0)

    def test_context_marker(self):
        r = rd.build(self.db,*self.inputs("A lepton, not a coin."),1,5)
        self.assertEqual(r["rows"][0]["context_markers"], ["not"])

    def test_new_sense(self):
        self.f.f.add("lepton", senses=[dict(glosses=["Also called coin."])])
        r = rd.build(self.db,*self.inputs(),1,5)["rows"][0]
        self.assertEqual(r["added_senses"], 1)
        self.assertEqual(r["cue_candidates"], [])

    def test_zero(self):
        r = rd.build(self.db,*self.inputs(),1,0)
        self.assertEqual((r["deferred"],r["extra_lookups"]), (1,0))

    def test_budget(self):
        r = rd.build(self.db,*self.inputs(),3,4)
        self.assertEqual(r["selected"], 0)

    def test_invalid(self):
        with self.assertRaises(ValueError):
            rd.build(self.db,*self.inputs(),0,5)

    def test_binding(self):
        data = self.inputs()
        data[2]["rows"].clear()
        with self.assertRaises(ValueError):
            rd.build(self.db,*data,1,5)

    def test_repeat(self):
        data = self.inputs()
        r = rd.build(self.db,*data,1,5)
        self.assertEqual(r,rd.build(self.db,*data,1,5))
        self.assertFalse(r["automatic_learning"] or r["activated"])

    def test_cli(self):
        exam = self.f.f.f.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(exam.f.engine.home), "role-exam", "deepen", "--exam-id", "new",
               "--prediction-sha256", exam.pin, "--deep-limit", "1", "--deep-minutes", "5"]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report["continuity_sha256"], exam.f.stage("continuity", pin=exam.pin)["report_sha256"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
