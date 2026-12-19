import json
import subprocess
import sys
import unittest
from contextlib import closing
import sqlite3

import test_role_exercises as fixtures
from ai_core import DATA
from knowledge import role_exercises, role_plausibility as rp, syntax_review


class PlausibilityTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ExercisesTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.saved = self.f.run_stage(export_practice=True)

    def assess(self, **kw):
        return self.f.f.f.stage("plausibility", pin=self.f.f.pin, **kw)

    def test_replay(self):
        result = self.assess()
        self.assertEqual(result["packet_sha256"], self.saved["packet_sha256"])
        self.assertEqual(result["plan_sha256"], self.saved["plan_sha256"])
        self.assertEqual([r["review"] for r in result["rows"]],
                         ["review_sense", "review_sense", "clarify_context"])
        self.assertFalse(result["plausibility_verified"])

    def test_pairs(self):
        engine = self.f.f.f.engine
        head, events = syntax_review.ledger(engine.path.with_name("syntax-reviews.sqlite"))
        with closing(sqlite3.connect(self.f.home / "dictionaries.sqlite")) as db:
            items, groups, _, digest = role_exercises.generate(db, self.f.tasks, set(), set())
            path = self.f.home / "pairs.json"
            path.write_text(json.dumps(dict(schema=1, kind="dictionary-practice", contexts=items)))
            result = rp.report(db, engine.core, head, events, dict(report_sha256="fixture"),
                               path, items, groups, digest)
        rows = result["rows"]
        self.assertEqual([r["number"] for r in rows if r["review"] == "compare_negation"], [5,7])
        self.assertEqual(rows[7]["review"], "check_event")
        self.assertEqual(rows[8]["review"], "check_reversal")
        self.assertEqual(rows[8]["paired_with"], [8])
        self.assertEqual(rows[8]["subject"], rows[7]["object"])
        self.assertEqual(rows[10]["review"], "check_reversal")

    def test_modified(self):
        self.f.out.write_text(self.f.out.read_text().replace("Designer", "Fotograf"))
        with self.assertRaisesRegex(ValueError, "differs"):
            self.assess()

    def test_budget(self):
        with self.assertRaises(ValueError):
            self.assess(minutes=0)

    def test_export(self):
        with self.assertRaises(ValueError):
            self.assess(export_practice=True)

    def test_conflict(self):
        self.assertEqual(rp.classify("contrast", {}, "competing_labels"), "resolve_conflict")

    def test_no_support(self):
        self.assertEqual(rp.classify("hunter", {"negation_markers":[]}, "need_distinct_partners"),
                         "check_evidence")

    def test_read_only(self):
        paths = [self.f.out, self.f.f.f.engine.path] + list(self.f.f.f.folder.iterdir())
        before = [p.read_bytes() for p in paths]
        first = self.assess()
        self.assertEqual(first, self.assess())
        self.assertEqual(before, [p.read_bytes() for p in paths])
        self.assertFalse(first["automatic_learning"])
        self.assertNotIn("privat", json.dumps(first))

    def test_pin(self):
        with self.assertRaises(ValueError):
            self.f.f.f.stage("plausibility", pin="0"*64)

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.home), "role-exam", "plausibility", "--exam-id", "new",
               "--prediction-sha256", self.f.f.pin]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.assess())
