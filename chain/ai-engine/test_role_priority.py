import json
import subprocess
import sys
import unittest

import test_curiosity
import test_role_deepen
from ai_core import DATA
from knowledge import curiosity, role_priority as rp, role_gain
from pyramid_language import commitment


class PriorityTests(unittest.TestCase):
    def setUp(self):
        self.f = test_curiosity.CuriosityTests()
        self.f.setUp()
        self.core, self.graph = self.f.core, self.f.graph
        self.rows = [
            self.row(3, "no_distinct_cue"),
            self.row(2, "review_overlap"),
            self.row(8, "check_negation", marker_locations=["other_reading"]),
            self.row(4, "competing_cues", newly_competing=True, gained=["sea","serpent"]),
            self.row(5, "check_negation", lost=["coin"], marker_locations=["other_reading"]),
        ]

    def row(self, group, after, **changes):
        item = dict(term="example", middle="word", group=group, after=after, cue_change="none",
                    marker_locations=[], lost=[], gained=[], newly_competing=False, limits=[])
        return dict(item, **changes)

    def gain(self):
        body = dict(kind=role_gain.POLICY["kind"], policy_sha256=commitment(role_gain.POLICY),
                    rows=self.rows, deferred=23, lesson_head=self.core.head, link_head=self.graph.head)
        return dict(body, report_sha256=commitment(body))

    def plan(self, **kw):
        return rp.build(self.core, self.graph, self.gain(), **kw)

    def test_order(self):
        r = self.plan()
        self.assertEqual([t["kind"] for t in r["tasks"]], [
            "role_cue_loss","role_competition","role_negation","role_overlap","role_external"])
        self.assertEqual(r["budget"]["estimated_minutes_selected"],40)
        self.assertEqual((r["role_candidates"],r["deferred_before_gain"]), (5,23))

    def test_marker(self):
        t = self.plan()["tasks"][0]
        self.assertIn("marker_other_reading", t["flags"])
        self.assertIn("Verneinung", t["question"])
        self.assertEqual(t["lost"],["coin"])

    def test_prefix(self):
        r = self.plan(minutes=15)
        self.assertEqual((len(r["tasks"]),r["deferred_count"]), (1,4))
        self.assertEqual(self.plan(minutes=0)["decision"], "budget_limited")

    def test_conflict(self):
        self.graph.append(self.f.edge)
        self.graph.append(dict(self.f.edge, source="other", stance="denies"))
        self.assertEqual(self.plan(limit=1)["tasks"][0]["kind"], "link_conflict")

    def test_empty(self):
        self.rows.clear()
        self.graph.append(self.f.edge)
        self.assertEqual(self.plan()["tasks"],curiosity.build(self.core,self.graph)["tasks"])

    def test_duplicate(self):
        self.rows.append(self.rows[0])
        with self.assertRaises(ValueError):
            self.plan()

    def test_checkpoint(self):
        gain = self.gain()
        self.graph.append(self.f.edge)
        with self.assertRaises(ValueError):
            rp.build(self.core,self.graph,gain)

    def test_digest(self):
        gain = self.gain()
        self.rows.clear()
        with self.assertRaises(ValueError):
            rp.build(self.core,self.graph,gain)

    def test_incomplete(self):
        self.assertEqual(rp.classify(self.row(1,"incomplete")), "role_incomplete")

    def test_budget(self):
        with self.assertRaises(ValueError):
            self.plan(limit=0)

    def test_cli(self):
        f = test_role_deepen.DeepTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        exam = f.f.f.f.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(exam.f.engine.home), "role-exam"]
        args = ["--exam-id","new","--prediction-sha256",exam.pin]
        opt = ["--queue-limit","2","--queue-minutes","10"]
        def run(stage, extra):
            return json.loads(subprocess.check_output(cmd+[stage]+args+extra))
        gain = run("gain",[])
        report = run("prioritize",opt)
        self.assertEqual(report["gain_sha256"], gain["report_sha256"])
        self.assertEqual(report, run("prioritize",opt))
        self.assertFalse(report["activated"] or report["executed"] or report["automatic_learning"])
        self.assertEqual(report.pop("report_sha256"),commitment(report))
        self.assertNotEqual(subprocess.run(cmd+["gain"]+args+opt,capture_output=True).returncode,0)
