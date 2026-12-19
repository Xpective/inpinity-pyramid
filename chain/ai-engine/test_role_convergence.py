import json
import subprocess
import sys
import unittest

import test_role_paths as fixtures
from ai_core import DATA
from knowledge import role_convergence as rc, role_paths
from pyramid_language import commitment


class ConvergenceTests(unittest.TestCase):
    def setUp(self):
        self.rows = []

    def add(self, term, middle, *ends, group=1, more=False, line=7):
        links = [dict(end=end, via="hypernym", source="s", line=line, sense=i)
                 for i, end in enumerate(ends)]
        self.rows.append(dict(term=term, middle=middle, extensions=links, group=group, more=more))

    def packet(self):
        body = dict(kind=role_paths.POLICY["kind"], policy_sha256=commitment(role_paths.POLICY),
                    rows=self.rows, lesson_head="lesson", link_head="graph", deferred_count=1,
                    truncated_terms=["x"])
        return dict(body, report_sha256=commitment(body))

    def build(self):
        return rc.build(self.packet())

    def test_animal(self):
        for term, middle in [("worm","invertebrate"), ("grub","insect"), ("maggot","larva")]:
            self.add(term, middle, "animal")
        item = self.build()["shared"][0]
        self.assertEqual((item["distinct_terms"],item["distinct_middles"],item["distinct_source_ids"]), (3,3,1))
        self.assertEqual(item["status"], "different_middles")

    def test_reuse(self):
        self.add("worm","dragon","monster","monster")
        self.add("lindworm","dragon","monster")
        report = self.build()
        self.assertEqual(report["distinct_routes"], 2)
        self.assertEqual(report["shared"][0]["status"], "reused_middle")
        self.assertEqual(report["sense_reviews"], [])

    def test_repeat(self):
        for i in [2,3]:
            self.add("grub","person","individual","individual","individual",group=i)
        self.add("editor","person","individual")
        r = self.build()
        self.assertEqual(r["visible_extensions"], 7)
        self.assertEqual(r["distinct_routes"], 2)
        self.assertEqual(len(r["shared"][0]["routes"][1]["references"]), 6)

    def test_single_term(self):
        self.add("worm","wire","piece")
        self.add("worm","dance","piece",group=2)
        self.assertEqual(self.build()["shared"], [])

    def test_homonyms(self):
        self.add("mite","lepton","coin",line=39158)
        self.add("mite","lepton","elementary particle",line=39159,group=2)
        r = self.build()["sense_reviews"][0]
        self.assertEqual([x["ends"] for x in r["readings"]], [["coin"],["elementary particle"]])

    def test_same_sense(self):
        self.add("worm","invertebrate","animal","creature")
        self.rows[0]["extensions"][1]["sense"] = 0
        self.assertEqual(self.build()["sense_reviews"], [])

    def test_limits(self):
        self.add("worm","dragon","monster",more=True)
        r = self.build()
        self.assertEqual(r["limited_groups"], [["worm",1]])
        self.assertEqual(r["deferred_count"], 1)
        self.assertEqual(r["truncated_terms"], ["x"])

    def test_empty(self):
        r = self.build()
        self.assertEqual(r["shared_end_count"], 0)
        self.assertFalse(r["automatic_learning"] or r["alignment_verified"] or r["source_independence_verified"])

    def test_modified(self):
        packet = self.packet()
        packet["lesson_head"] = "changed"
        with self.assertRaises(ValueError):
            rc.build(packet)

    def test_cli(self):
        f = fixtures.PathTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        exam = f.f.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(f.f.f.f.f.home), "role-exam", "convergence", "--exam-id", "new",
               "--prediction-sha256", exam.pin]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report["paths_sha256"], exam.f.stage("paths", pin=exam.pin)["report_sha256"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
