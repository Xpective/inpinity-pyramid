import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

from ai_core import DATA
from knowledge import curiosity, learning_core, syntax_questions as sq
import test_role_contrast as fixtures


class QuestionTests(unittest.TestCase):
    def setUp(self):
        f = fixtures.RoleTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        self.db = f.f.db
        self.db.execute("DELETE FROM dictionary_entries WHERE normalized='grafiker'")
        self.db.commit()
        self.home = f.f.path.parent
        self.path = self.home / "learning-core" / "lessons.sqlite"
        self.core = learning_core.transact(self.path, list(f.core.events.values()))[0]

    def plan(self, sentence=None, minutes=60, limit=12):
        args = SimpleNamespace(limit=limit, minutes=minutes, expected=self.core.head,
                               expected_links=None, word="Maus" if sentence else None, sentence=sentence)
        return sq.run(self.path, self.home / "dictionaries.sqlite", args)

    def test_missing(self):
        r = self.plan("Der Grafiker benutzt eine Maus.")
        self.assertEqual(r["syntax_candidates"], 1)
        self.assertEqual(r["tasks"][0]["kind"], "dictionary_check")
        self.assertIn("grafiker", r["tasks"][0]["question"])
        self.assertEqual(r["tasks"][0]["flags"], ["missing_entry"])

    def test_negation(self):
        r = self.plan("Die Katze jagt keine Maus.")
        self.assertEqual([t["kind"] for t in r["tasks"][:2]], ["negation_scope", "case_choice"])
        self.assertIn("keine", r["tasks"][0]["question"])
        self.assertEqual(r["syntax_candidates"], 2)

    def test_roles(self):
        for article, role in (("der", "Objekt"), ("den", "Subjekt")):
            r = self.plan(f"Die Maus jagt {article} Hund.")
            self.assertIn(role, r["tasks"][0]["question"])

    def test_supported(self):
        self.assertEqual(self.plan("Der Hund jagt die Maus.")["syntax_candidates"], 0)

    def test_budget(self):
        self.assertEqual(self.plan(minutes=0)["tasks"], [])
        r = self.plan(minutes=5)
        self.assertEqual(len(r["tasks"]), 1)
        self.assertEqual(r["budget"]["estimated_minutes_selected"], 5)
        self.assertEqual(r["deferred_count"], r["candidate_count"]-1)
        with self.assertRaises(ValueError):
            self.plan(limit=0)

    def test_dedup(self):
        self.db.execute("DELETE FROM dictionary_entries WHERE normalized='benutzt'")
        self.db.commit()
        r = self.plan()
        self.assertEqual(sum(t["references"].get("term") == "benutzt" for t in r["tasks"]), 1)

    def test_conflict_priority(self):
        one = next(iter(self.core.events.values()))
        self.core = learning_core.transact(self.path, [dict(one, id="other", source="other", label="other")])[0]
        self.assertEqual(self.plan(limit=1)["tasks"][0]["kind"], "lesson_conflict")

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home", str(self.home), "curiosity"]
        before = curiosity.run(self.path)
        self.assertEqual(json.loads(subprocess.check_output(cmd + ["--syntax"])), self.plan())
        self.assertEqual(json.loads(subprocess.check_output(cmd)), before)
        self.assertFalse(self.plan()["executed"])
        for bad in (["--syntax", "--demo"], ["--syntax", "--word", "Maus"], ["--word", "Maus"]):
            self.assertNotEqual(subprocess.run(cmd + bad, capture_output=True).returncode, 0)
