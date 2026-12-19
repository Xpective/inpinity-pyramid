import json
import subprocess
import sys
import unittest

import test_role_analysis as fixtures
from ai_core import DATA
from knowledge import role_plan


class PlanTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.AnalysisTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.analysis = self.f.analyze()

    def plan(self, **kw):
        return self.f.f.stage("plan", pin=self.f.pin, **kw)

    def test_binding(self):
        self.assertEqual(self.plan()["analysis_sha256"], self.analysis["report_sha256"])
        self.assertEqual(self.plan()["tasks"][0]["reason"], "partner_sensitive")

    def test_private(self):
        paths = list(self.f.f.folder.iterdir()) + [self.f.f.engine.path]
        before = [p.read_bytes() for p in paths]
        report = self.plan()
        self.assertEqual(before, [p.read_bytes() for p in paths])
        self.assertNotIn("privat", json.dumps(report))
        self.assertNotIn("tester", json.dumps(report))
        self.assertFalse(report["executed"])
        self.assertFalse(report["automatic_learning"])

    def test_pin(self):
        with self.assertRaises(ValueError):
            self.f.f.stage("plan", pin="0"*64)

    def test_rubric(self):
        (self.f.f.folder / "rubric.json").write_text("{}")
        with self.assertRaises(ValueError):
            self.plan()

    def test_zero(self):
        result = self.plan(minutes=0)
        self.assertEqual(result["tasks"], [])
        self.assertEqual(result["decision"], "budget_limited")
        self.assertEqual(result["deferred_ranks"], [1])

    def test_invalid(self):
        for params in (dict(limit=0), dict(minutes=-1), dict(minutes=241)):
            with self.assertRaises(ValueError):
                self.plan(**params)
        with self.assertRaises(ValueError):
            self.f.f.stage("analyze", pin=self.f.pin, minutes=10)

    def test_controls(self):
        self.analysis["findings"] = [dict(outcome="correct_abstention", reason="ambiguous_case", cases=[1])]
        result = role_plan.build(self.analysis)
        self.assertEqual(len(result["controls"]), 1)
        self.assertEqual(result["decision"], "no_gaps_observed")

    def test_priorities(self):
        self.analysis["findings"] += [
            dict(outcome="wrong_answer", reason="proposal", cases=[2], count=1, question="?"),
            dict(outcome="missed_answer", reason="negation_scope", cases=[3,4], count=2, question="?"),
            dict(outcome="correct_abstention", reason="negation_scope", cases=[5])]
        self.analysis["total"] = 5
        result = role_plan.build(self.analysis, limit=2)
        self.assertEqual([t["cases"] for t in result["tasks"]], [[2], [3,4]])
        self.assertEqual(result["controls"][0]["cases"], [5])
        self.assertEqual(result["deferred_ranks"], [3])

    def test_budget_fit(self):
        self.analysis["findings"].append(dict(outcome="missed_answer", reason="check_dictionary",
                                             count=1, cases=[2], question="?"))
        self.analysis["total"] = 2
        result = role_plan.build(self.analysis, minutes=5)
        self.assertEqual(result["tasks"][0]["cases"], [2])
        self.assertEqual(result["budget"]["estimated_minutes_selected"], 5)

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.f.engine.home), "role-exam", "plan", "--exam-id", "new",
               "--prediction-sha256", self.f.pin, "--minutes", "15"]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.plan(minutes=15))
