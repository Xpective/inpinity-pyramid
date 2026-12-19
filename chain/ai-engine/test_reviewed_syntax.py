import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_syntax_review as fixtures
from knowledge import syntax_questions

SOURCE = fixtures.TEXT
TARGET = "Die Maus benutzt der Grafiker."
CASE = "Die Katze jagt eine Maus."


class ReviewedTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ReviewTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()

    def save(self, text=SOURCE, answer="1", reviewer="tester"):
        return self.f.review(["1", answer, "fixture", "ja"], source=reviewer, text=text)

    def plan(self, sentence=TARGET, source=SOURCE):
        args = SimpleNamespace(word="Maus", sentence=sentence, reviewed_from=source,
                               limit=1, minutes=5, expected=None, expected_links=None)
        return syntax_questions.run(self.f.f.path, self.f.db, args)

    def test_empty(self):
        self.assertEqual(self.plan()["tasks"][0]["kind"], "dictionary_check")
        self.assertFalse(self.f.store.exists())

    def test_transfer(self):
        self.save()
        paths = self.f.db, self.f.f.path, self.f.store
        before = [p.read_bytes() for p in paths]
        report = self.plan()
        detail = report["review"]
        self.assertTrue(detail["checks"][0]["applied"])
        self.assertEqual(detail["original"]["status"], "check_dictionary")
        self.assertEqual(detail["conditional_replay"]["readings"],
                         [dict(subject="grafiker", object="maus", focus_role="object")])
        self.assertFalse(detail["source_verified"])
        self.assertEqual(report["tasks"][0]["kind"], "role_example")
        self.assertEqual(len(report["tasks"]), 1)
        self.assertEqual(self.plan(source=None)["tasks"][0]["kind"], "dictionary_check")
        self.assertEqual(report, self.plan())
        self.assertEqual(before, [p.read_bytes() for p in paths])

    def test_stale(self):
        self.save()
        self.f.f.db.execute("UPDATE dictionary_sources SET digest='other'")
        self.f.f.db.commit()
        self.assertEqual(self.plan()["review"]["checks"][0]["status"], "recheck")

    def test_conflict(self):
        self.save()
        self.save(answer="2", reviewer="other")
        self.assertEqual(self.plan()["review"]["checks"][0]["status"], "disagreement")
        self.save(reviewer="other")
        self.assertTrue(self.plan()["review"]["checks"][0]["applied"])

    def test_target_uncertain(self):
        self.save()
        self.save(TARGET, "2")
        self.assertEqual(self.plan()["tasks"][0]["kind"], "dictionary_check")

    def test_unrelated(self):
        self.save()
        self.assertEqual(self.plan("Der Testmann benutzt eine Maus.")["tasks"][0]["kind"],
                         "dictionary_check")

    def test_choice(self):
        self.save(CASE)
        self.assertEqual(self.plan(CASE, CASE)["syntax_candidates"], 0)
        self.assertEqual(self.plan(CASE, CASE)["review"]["conditional_replay"]["status"],
                         "declared_reading")
        other = self.plan("Die Maus jagt die Katze.", CASE)
        self.assertEqual(other["tasks"][0]["kind"], "case_choice")

    def test_note(self):
        text = "Die Katze jagt keine Maus."
        self.save(text, "fixture note")
        self.assertEqual(self.plan(text, text)["tasks"][0]["kind"], "negation_scope")

    def test_cli(self):
        self.save()
        cmd = [sys.executable, "-B", str(fixtures.DATA.parent / "ai_core.py"),
               "--home", str(self.f.f.home), "curiosity", "--reviewed-from", SOURCE,
               "--word", "Maus", "--sentence", TARGET, "--limit", "1", "--minutes", "5"]
        self.assertNotEqual(subprocess.run(cmd, capture_output=True).returncode, 0)
        self.assertEqual(json.loads(subprocess.check_output(cmd + ["--syntax"])), self.plan())

    def test_numeric_retry(self):
        r = self.f.review(["1", "1 für noun", "1", "fixture", "ja"])
        self.assertEqual(r["version"], 1)
        self.assertEqual(r["checks"][0]["answers"][0]["answer"], "noun")
