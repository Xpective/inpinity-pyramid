import json
import sqlite3
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_role_check as fixtures
from ai_core import DATA
from knowledge import role_review


class AnswerTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.CheckTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.engine
        self.store = self.engine.path.with_name("role-reviews.sqlite")

    def ask(self, answers=(), text=fixtures.TEXT, source="tester", history=False):
        args = SimpleNamespace(word="Maus", sentence=text, source=source if answers else None,
                               expected=None, history=history)
        stream = iter(answers)
        return role_review.run(self.engine.path, self.f.f.db, args, lambda _: next(stream), lambda _: None)

    def test_preview_cancel(self):
        self.assertEqual(self.ask()["status"], "open")
        self.assertEqual(self.ask([""])["decision"], "skipped")
        self.ask(["2", "fixture", "N"])
        self.assertFalse(self.store.exists())

    def test_support(self):
        paths = self.engine.path, self.f.f.store, self.f.f.db
        before = [p.read_bytes() for p in paths]
        r = self.ask(["2 mit Text", "2", "fixture", "ja"])
        self.assertEqual(r["suggestion"]["glosses"], ["device"])
        self.assertFalse(r["automatic_learning"])
        self.assertEqual(r["suggestion"], self.ask()["suggestion"])
        self.assertEqual(before, [p.read_bytes() for p in paths])

    def test_opposing(self):
        r = self.ask(["1", "fixture", "ja"])
        self.assertEqual(r["reason"], "opposing_cue")
        self.assertIsNone(r["suggestion"])

    def test_abstain(self):
        for i, reason in enumerate(["both", "neither", "unclear"], 3):
            r = self.ask([str(i), "fixture", "ja"])
            self.assertEqual(r["reason"], reason)
            self.assertIsNone(r["suggestion"])

    def test_revision(self):
        self.ask(["2", "fixture", "ja"])
        self.assertEqual(self.ask(["2", "fixture"])["decision"], "unchanged")
        self.ask(["1", "revision", "ja"])
        r = self.ask(history=True)
        self.assertEqual(len(r["history"]), 2)
        self.assertIsNone(r["suggestion"])

    def test_disagree(self):
        self.ask(["2", "fixture", "ja"])
        r = self.ask(["1", "other", "ja"], source="second")
        self.assertEqual(r["status"], "disagreement")
        self.assertIsNone(r["suggestion"])

    def test_case(self):
        r = self.ask(["1", "reading", "ja"], "Die Katze jagt eine Maus.")
        self.assertEqual(r["declared_subject"], "katze")
        self.assertIsNone(r["suggestion"])

    def test_negation(self):
        r = self.ask(["cue:zeiger", "fixture", "ja"], "Der Grafiker benutzt keine Maus.")
        self.assertEqual(r["reason"], "note_only")
        self.assertIsNone(r["suggestion"])

    def test_example(self):
        r = self.ask(["Die Maus jagt den Käfer.", "fixture", "ja"], "Die Maus jagt den Hund.")
        self.assertIn("Subjekt", r["question"])
        self.assertEqual(r["reason"], "note_only")

    def test_scope(self):
        self.ask(["2", "fixture", "ja"])
        r = self.ask(text="Der Grafiker benutzt die Maus.", history=True)
        self.assertEqual(r["history"], [])
        self.assertIsNone(r["suggestion"])

    def test_stale(self):
        self.ask(["2", "fixture", "ja"])
        self.f.add("1", "Die Maus schläft.")
        self.assertEqual(self.ask()["status"], "recheck")
        self.assertIsNone(self.ask()["suggestion"])

    def test_integrity(self):
        self.ask(["2", "fixture", "ja"])
        db = sqlite3.connect(self.store)
        db.execute("UPDATE reviews SET head='bad'")
        db.commit()
        db.close()
        with self.assertRaises(ValueError):
            self.ask()

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "role-review", "--word", "Maus", "--sentence", fixtures.TEXT]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.ask())
        self.assertNotEqual(subprocess.run(cmd+["--source", "tester", "--history"],
                                           capture_output=True).returncode, 0)
