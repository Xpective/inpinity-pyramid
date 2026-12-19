import json
import subprocess
import sys
import unittest

import test_role_paths as fixtures
from ai_core import DATA
from knowledge import role_paths, role_continuity as rc
from pyramid_language import commitment


class ContinuityTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.PathTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.readings = {("s", 1, 0): ({"A small coin."}, {"coin"}),
                         ("s", 2, 0): ({"An elementary particle."}, {"particle"})}

    def compare(self, context, limited=False):
        return rc.compare("mite", "lepton", context, self.readings, limited)

    def test_lepton(self):
        r = self.compare("A lepton, a small coin used in Judea.")
        self.assertEqual(r["status"], "review_overlap")
        self.assertEqual([a["exclusive"] for a in r["alternatives"]], [["coin"], []])

    def test_anchors(self):
        self.assertEqual(self.compare("A lepton, a small mite.")["status"], "no_distinct_cue")

    def test_competing(self):
        self.assertEqual(self.compare("A coin or particle.")["status"], "competing_cues")

    def test_negated(self):
        self.assertEqual(self.compare("Not a coin.")["status"], "check_negation")

    def test_limited(self):
        self.assertEqual(self.compare("A coin.", True)["status"], "incomplete")

    def test_missing(self):
        self.readings["s", 2, 0][0].clear()
        self.assertEqual(self.compare("A coin.")["status"], "incomplete")

    def test_shared(self):
        self.readings["s", 2, 0][0].add("coin")
        self.assertEqual(self.compare("A coin.")["shared"], ["coin"])
        self.assertEqual(self.compare("A coin.")["status"], "no_distinct_cue")

    def reports(self):
        self.f.f.add(senses=[dict(glosses=["A lepton, a coin."])])
        for word in ("coin", "elementary particle"):
            self.f.add(word)
            self.f.add("lepton", senses=[dict(glosses=["The " + word + "."])])
        defs = self.f.f.result()
        return defs, role_paths.build(self.f.db, defs)

    def test_replay(self):
        result = rc.build(self.f.db, *self.reports())
        self.assertEqual(result["counts"], {"review_overlap": 1})
        self.assertFalse(result["alignment_verified"] or result["activated"])

    def test_changed(self):
        defs, paths = self.reports()
        defs["rows"].pop()
        with self.assertRaises(ValueError):
            rc.build(self.f.db, defs, paths)

    def test_cli(self):
        exam = self.f.f.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(exam.f.engine.home), "role-exam", "continuity", "--exam-id", "new",
               "--prediction-sha256", exam.pin]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report["convergence_sha256"], exam.f.stage("convergence", pin=exam.pin)["report_sha256"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
