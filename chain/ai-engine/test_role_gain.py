import json
import subprocess
import sys
import unittest

import test_role_deepen as fixtures
from ai_core import DATA
from knowledge import role_gain as gain, role_deepen
from pyramid_language import commitment


class GainTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.DeepTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()

    def reports(self, *args, minutes=5):
        data = self.f.inputs(*args)
        return data[2], role_deepen.build(self.f.db, *data, 1, minutes)

    def test_other_marker(self):
        r = gain.build(*self.reports())["rows"][0]
        self.assertEqual(r["marker_locations"], ["other_reading"])
        self.assertEqual(r["after"], "check_negation")
        self.assertEqual(r["cue_change"], "stable")

    def test_context(self):
        r = gain.build(*self.reports("A lepton, not a coin.", "An elementary particle."))
        self.assertEqual(r["rows"][0]["marker_locations"], ["context"])

    def test_more_same(self):
        r = gain.build(*self.reports("A lepton, a coin " + "small "*30, "An elementary particle."))
        self.assertEqual((r["rows_with_more_data"], r["status_changes"], r["review_candidates"]), (1,1,1))
        self.assertEqual(r["cue_changes"], {"stable":1})

    def test_gain(self):
        r = gain.build(*self.reports("A lepton, " + "small "*30 + "coin.", "An elementary particle."))
        self.assertEqual(r["rows"][0]["gained"], ["coin"])

    def test_competing(self):
        r = gain.build(*self.reports("A lepton, a coin " + "small "*30 + "particle.", "An elementary particle."))
        self.assertEqual(r["newly_competing"], 1)
        self.assertEqual(r["review_candidates"], 0)

    def test_loss(self):
        self.f.f.f.add("lepton", senses=[dict(glosses=["Also called coin."])])
        r = gain.build(*self.reports())
        self.assertEqual(r["rows"][0]["lost"], ["coin"])
        self.assertEqual(r["cue_changes"], {"lost":1})

    def test_shift(self):
        base, deep = self.reports()
        new = deep["rows"][0]
        new["cue_candidates"][0]["line"] += 100
        self.assertEqual(gain.compare(base["rows"][0],new)["cue_change"], "shifted")

    def test_zero(self):
        r = gain.build(*self.reports(minutes=0))
        self.assertEqual((r["deferred"], r["rows"], r["cue_changes"]), (1,[],{}))

    def test_changed(self):
        base, deep = self.reports()
        for r in (base, deep):
            sha = r.pop("report_sha256")
            with self.assertRaises(ValueError):
                gain.build(base, deep)
            r["report_sha256"] = sha

    def test_parent(self):
        base, deep = self.reports()
        deep.pop("report_sha256")
        deep["continuity_sha256"] = "0"*64
        deep["report_sha256"] = commitment(deep)
        with self.assertRaises(ValueError):
            gain.build(base, deep)

    def test_cli(self):
        exam = self.f.f.f.f.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(exam.f.engine.home), "role-exam", "gain", "--exam-id", "new",
               "--prediction-sha256", exam.pin, "--deep-limit", "1", "--deep-minutes", "5"]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report, json.loads(subprocess.check_output(cmd)))
        self.assertFalse(report["activated"] or report["automatic_learning"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
