import json
import sqlite3
import subprocess
import sys
import unittest
from types import SimpleNamespace

from ai_core import DATA
from knowledge import syntax_review as sr
import test_syntax_questions as fixtures

TEXT = "Der Grafiker benutzt eine Maus."


class ReviewTests(unittest.TestCase):
    def setUp(self):
        f = fixtures.QuestionTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        self.f = f
        self.db = f.home / "dictionaries.sqlite"
        self.store = f.path.with_name("syntax-reviews.sqlite")

    def review(self, answers=(), source="tester", text=TEXT, history=False):
        stream = iter(answers)
        args = SimpleNamespace(word="Maus", sentence=text, source=source if answers else None,
                               expected=self.f.core.head, history=history)
        return sr.run(self.f.path, self.db, args, lambda _: next(stream), lambda _: None)

    def test_preview(self):
        r = self.review()
        self.assertEqual(r["checks"][0]["status"], "open")
        self.assertFalse(self.store.exists())

    def test_confirm(self):
        before = self.db.read_bytes(), self.f.path.read_bytes()
        r = self.review(["1", "1", "fixture", "ja"])
        self.assertEqual(r["original"]["status"], "check_dictionary")
        self.assertEqual(r["conditional_replay"]["status"], "case_hypothesis")
        self.assertEqual(r["version"], 1)
        self.assertEqual(before, (self.db.read_bytes(), self.f.path.read_bytes()))
        self.assertEqual(self.review()["conditional_replay"], r["conditional_replay"])

    def test_cancel(self):
        self.review(["1", "1", "fixture", ""])
        self.assertFalse(self.store.exists())

    def test_multiple(self):
        self.review(["1", "1", "fixture", "ja"])
        r = self.review(["1", "2", "uncertain", "ja"], source="second")
        self.assertEqual(r["checks"][0]["status"], "disagreement")
        self.assertEqual(r["original"], r["conditional_replay"])
        self.review(["1", "1", "updated", "ja"], source="second")
        self.assertEqual(len(self.review(history=True)["history"]), 3)

    def test_duplicate(self):
        self.review(["1", "1", "fixture", "ja"])
        self.assertEqual(self.review(["1", "1", "fixture"])["decision"], "unchanged")

    def test_scope(self):
        self.review(["1", "1", "fixture", "ja"])
        self.assertEqual(self.review(text="Der Grafiker benutzt die Maus.")["checks"][0]["status"], "open")

    def test_choice(self):
        r = self.review(["1", "1", "reading", "ja"], text="Die Katze jagt eine Maus.")
        self.assertEqual(len(r["original"]["readings"]), 2)
        self.assertEqual(r["conditional_replay"]["readings"][0]["subject"], "katze")
        self.assertEqual(len(r["conditional_replay"]["readings"]), 1)

    def test_note(self):
        r = self.review(["1", "Prüfnotiz", "reading", "ja"], text="Die Katze jagt keine Maus.")
        self.assertEqual(r["conditional_replay"], r["original"])

    def test_stale(self):
        self.review(["1", "1", "fixture", "ja"])
        self.f.db.execute("UPDATE dictionary_sources SET digest='other'")
        self.f.db.commit()
        self.assertEqual(self.review()["checks"][0]["status"], "recheck")

    def test_integrity(self):
        self.review(["1", "1", "fixture", "ja"])
        _, items = sr.ledger(self.store)
        with self.assertRaises(ValueError):
            sr.ledger(self.store, items[0], sr.START)
        conn = sqlite3.connect(self.store)
        conn.execute("UPDATE reviews SET head='bad'")
        conn.commit()
        conn.close()
        with self.assertRaises(ValueError):
            self.review()

    def test_cli(self):
        out = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                                       "--home", str(self.f.home), "syntax-review",
                                       "--word", "Maus", "--sentence", TEXT])
        self.assertEqual(json.loads(out), self.review())
