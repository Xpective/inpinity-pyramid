import json
import subprocess
import sys
import unittest

import test_role_exam as fixtures
from ai_core import DATA
from knowledge import role_analysis, role_holdout


class AnalysisTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ExamTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.f.stage()
        self.pin = self.f.stage("predict")["report_sha256"]

    def analyze(self):
        return self.f.stage("analyze", pin=self.pin)

    def test_grade_binding(self):
        grade = self.f.stage("grade", pin=self.pin)
        result = self.analyze()
        self.assertEqual(result["grade_sha256"], grade["report_sha256"])
        self.assertEqual(result["correct_withheld"], 1)
        self.assertEqual(result["findings"][0]["reason"], "partner_sensitive")
        self.assertEqual(result["findings"][0]["cases"], [1])
        self.assertFalse(result["automatic_learning"])

    def test_private_read_only(self):
        files = list(self.f.folder.iterdir()) + [self.f.engine.path]
        before = {p: p.read_bytes() for p in files}
        report = self.analyze()
        self.assertEqual(report, self.analyze())
        for text in ("privat", "tester", fixtures.TEXT, self.f.engine.core.events["3"]["label"]):
            self.assertNotIn(text, json.dumps(report))
        self.assertEqual(before, {p: p.read_bytes() for p in files})

    def test_pin(self):
        with self.assertRaises(ValueError):
            self.f.stage("analyze", pin="0"*64)

    def test_changed_answers(self):
        (self.f.folder / "answers.json").write_text("{}")
        with self.assertRaises(ValueError):
            self.analyze()

    def test_changed_rubric(self):
        (self.f.folder / "rubric.json").write_text("{}")
        with self.assertRaises(ValueError):
            self.analyze()

    def test_changed_predictions(self):
        (self.f.folder / "predictions.json").write_text("{}")
        with self.assertRaises(ValueError):
            self.analyze()

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.engine.home), "role-exam", "analyze", "--exam-id", "new",
               "--prediction-sha256", self.pin]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.analyze())

    def test_grouping(self):
        rows, labels = [], {}
        for i, (a, b, expected) in enumerate([(None,None,"x"), (None,None,None), ("x",None,"y"),
                                              ("x","x","x"), ("x","x","y"), (None,None,"y")]):
            rows.append(dict(id=i, v12=dict(answer=a, reason="negation_scope" if not a else "proposal"),
                             v13=dict(answer=b, reason="partner_sensitive" if a else "v12_abstained")))
            labels[i] = expected
        grade = dict(report_sha256="g", prediction_sha256="p", lesson_head="h", total=len(rows),
                     **role_holdout.score(rows, labels))
        result = role_analysis.summarize(grade, rows, labels)
        groups = {r["outcome"]: r for r in result["findings"]}
        self.assertEqual(groups["missed_answer"]["cases"], [1,6])
        self.assertEqual(groups["missed_answer"]["reason"], "negation_scope")
        self.assertEqual(groups["errors_avoided"]["cases"], [3])
        self.assertNotIn("question", groups["correct_abstention"])
        self.assertIn("question", groups["wrong_answer"])
        self.assertEqual(sum(r["count"] for r in groups.values()), 6)
