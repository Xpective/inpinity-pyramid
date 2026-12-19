import json
import subprocess
import sys
import unittest

import test_role_pivots as fixtures
from ai_core import DATA
from knowledge import role_alignment as ra, role_pivots
from pyramid_language import commitment


class AlignmentTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.PivotTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.review = self.f.f.report()
        self.glosses = ["mouse (animal)", "mouse (input device)"]

    def reports(self):
        self.review["vocabulary"]["maus"]["senses"] = [
            dict(sense_id=str(i), glosses=[g]) for i,g in enumerate(self.glosses)]
        self.review.pop("report_sha256")
        self.review["report_sha256"] = commitment(self.review)
        return role_pivots.build(self.f.db, self.review)

    def checks(self):
        report = ra.build(self.review, self.reports())
        self.assertFalse(report["alignment_verified"] or report["automatic_learning"])
        return [r["checks"][0] for r in report["rows"] if r["word"] == "maus"]

    def test_duplicates(self):
        self.f.add(senses=[dict(hypernyms=[dict(word="animal")])]*4)
        one, two = self.checks()
        self.assertEqual(one["matches"][0]["indices"], [0,1,2,3])
        self.assertEqual(one["status"], "review_overlap")
        self.assertEqual(two["matches"], [])

    def test_separate(self):
        self.f.add()
        one, two = self.checks()
        self.assertEqual(one["status"], "no_qualifier_match")
        self.assertEqual(two["matches"][0]["overlap"], ["input device"])

    def test_entry_only(self):
        self.f.add(senses=[dict(synonyms=[dict(word="double bogey")])])
        self.assertTrue(all(not c["matches"] for c in self.checks()))

    def test_unqualified(self):
        self.glosses = ["mouse"]
        self.f.add()
        self.assertEqual(self.checks()[0]["status"], "no_qualifier")

    def test_shared(self):
        self.glosses = ["mouse (input device)"]*2
        self.f.add()
        self.assertTrue(all(c["status"] == "ambiguous_match" for c in self.checks()))

    def test_distinct_entries(self):
        self.f.add()
        self.f.add(2)
        self.assertEqual(self.checks()[1]["status"], "ambiguous_match")

    def test_truncated(self):
        self.f.add(senses=[dict(hypernyms=[dict(word="animal")])]*13)
        self.assertTrue(self.checks()[0]["truncated"])

    def test_binding(self):
        r = self.reports()
        r["pivots"].pop()
        with self.assertRaises(ValueError):
            ra.build(self.review, r)

    def test_empty(self):
        self.assertEqual(self.checks()[0]["status"], "no_noun")

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.f.home), "role-exam", "alignment", "--exam-id", "new",
               "--prediction-sha256", self.f.exam.pin]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report["pivots_sha256"], self.f.stage()["report_sha256"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
