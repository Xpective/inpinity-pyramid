import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_reviewed_syntax as fixtures
from ai_core import DATA
from knowledge import learning_core, syntax_questions

TARGET = fixtures.TARGET
CUSTOM = "Der Grafiker benutzt die Maus."


class SearchTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ReviewedTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.reviews = self.f.f
        self.engine = self.reviews.f
        self.home = self.engine.home

    def plan(self, sentence=TARGET):
        args = SimpleNamespace(word="Maus", sentence=sentence, auto_review=True, expected=None,
                               expected_links=None, limit=1, minutes=5)
        return syntax_questions.run(self.engine.path, self.reviews.db, args)

    def test_no_review(self):
        self.assertEqual(self.plan()["tasks"][0]["kind"], "dictionary_check")
        self.assertFalse(self.reviews.store.exists())

    def test_probe_transfer(self):
        self.f.save()
        paths = self.reviews.db, self.reviews.store, self.engine.path
        before = [p.read_bytes() for p in paths]
        report = self.plan()
        self.assertEqual(report["review"]["checks"][0]["origin"], "probe")
        self.assertEqual(report["review"]["conditional_replay"],
                         self.f.plan()["review"]["conditional_replay"])
        self.assertEqual(report["tasks"][0]["kind"], "role_example")
        self.assertFalse(report["activated"])
        self.assertFalse(report["review"]["source_verified"])
        self.assertEqual(report, self.plan())
        self.assertEqual(before, [p.read_bytes() for p in paths])

    def test_unavailable(self):
        self.f.save(CUSTOM)
        report = self.plan()
        self.assertEqual(report["review"]["search"]["unavailable"], 1)
        self.assertEqual(report["tasks"][0]["kind"], "dictionary_check")
        self.assertTrue(self.f.plan(source=CUSTOM)["review"]["checks"][0]["applied"])

    def test_active(self):
        f = self.engine
        item = dict(next(iter(f.core.events.values())), sentence=CUSTOM, id="added")
        f.core = learning_core.transact(f.path, [item])[0]
        self.f.save(CUSTOM)
        check = self.plan()["review"]["checks"][0]
        self.assertEqual(check["origin"], "active_lesson")
        self.assertTrue(check["applied"])

    def test_stale(self):
        self.f.save()
        db = self.engine.db
        db.execute("UPDATE dictionary_sources SET digest='other'")
        db.commit()
        self.assertEqual(self.plan()["review"]["checks"][0]["status"], "recheck")

    def test_unknown_conflict(self):
        self.f.save()
        self.f.save(CUSTOM, "2")
        self.assertFalse(self.plan()["review"]["checks"][0]["applied"])
        self.f.save(CUSTOM)
        self.assertTrue(self.plan()["review"]["checks"][0]["applied"])

    def test_choice(self):
        self.f.save(fixtures.CASE)
        self.assertEqual(self.plan(fixtures.CASE)["syntax_candidates"], 0)
        self.assertEqual(self.plan("Die Maus jagt die Katze.")["tasks"][0]["kind"], "case_choice")

    def test_negation(self):
        self.f.save()
        self.assertEqual(self.plan("Der Grafiker benutzt keine Maus.")["tasks"][0]["kind"],
                         "negation_scope")

    def test_cli(self):
        self.f.save()
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home", str(self.home),
               "curiosity", "--auto-review", "--word", "Maus", "--sentence", TARGET,
               "--limit", "1", "--minutes", "5"]
        self.assertNotEqual(subprocess.run(cmd, capture_output=True).returncode, 0)
        cmd.append("--syntax")
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.plan())
        self.assertNotEqual(subprocess.run(cmd + ["--reviewed-from", TARGET],
                                           capture_output=True).returncode, 0)
