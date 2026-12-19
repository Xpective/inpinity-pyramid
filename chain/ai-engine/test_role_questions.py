import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_role_check as fixtures
from ai_core import DATA
from knowledge import role_questions


class QuestionTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.CheckTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.engine

    def ask(self, sentence=fixtures.TEXT):
        args = SimpleNamespace(word="Maus", sentence=sentence, expected=None)
        return role_questions.run(self.engine.path, self.f.f.db, args)

    def test_pair(self):
        r = self.ask()
        self.assertEqual(r["reason"], "ask_context")
        self.assertEqual([o["cue"] for o in r["options"]], ["schrank", "zeiger"])
        self.assertEqual([o["agrees"] for o in r["options"]], [False, True])
        self.assertTrue(all(o["contexts"] == 2 for o in r["options"]))
        self.assertIn("unklar", r["question"])
        self.assertIsNone(r["suggestion"])
        self.assertIsNone(r["observed_cue"])
        self.assertEqual(r["v13_sha256"], self.f.ask()["report_sha256"])

    def test_animal(self):
        r = self.ask("Der Hund jagt die Maus.")
        self.assertEqual([o["agrees"] for o in r["options"]], [True, False])

    def test_shared(self):
        self.f.add("3", "Die Maus liegt im Schrank.")
        self.f.save()
        r = self.ask()
        self.assertEqual(r["reason"], "need_contrasting_contexts")
        self.assertEqual(r["options"], [])
        self.assertIsNotNone(r["question"])

    def test_rank(self):
        self.f.add("3", "Die Maus braucht Strom.", "Strom versorgt die Maus.",
                   "Ohne Strom versagt die Maus.")
        self.f.save()
        self.assertIn("strom", [o["cue"] for o in self.ask()["options"]])

    def test_negated_examples(self):
        self.f.add("3", "Die Maus braucht keinen Strom.", "Strom fehlt der Maus nicht.",
                   "Die Maus verbraucht keinen Strom.")
        self.f.save()
        self.assertNotIn("strom", [o["cue"] for o in self.ask()["options"]])

    def test_negation(self):
        r = self.ask("Der Grafiker benutzt keine Maus.")
        self.assertIn("verneint", r["question"])
        self.assertEqual(r["options"], [])

    def test_ambiguity(self):
        r = self.ask("Die Katze jagt eine Maus.")
        self.assertIn("Wer handelt", r["question"])
        self.assertIsNone(r["suggestion"])

    def test_stable(self):
        self.f.add("3", "Der Hund benutzt die Maus.")
        self.f.save()
        r = self.ask()
        self.assertEqual(r["reason"], "role_counts_stable")
        self.assertIsNone(r["question"])

    def test_stale(self):
        self.f.add("1", "Die Maus schläft.")
        self.assertEqual(self.ask()["v12_reason"], "check_dictionary")
        self.assertEqual(self.ask()["options"], [])

    def test_cli(self):
        files = self.f.f.db, self.engine.path, self.f.f.store
        before = [p.read_bytes() for p in files]
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "contrast", "--role-questions", "--word", "Maus",
               "--sentence", fixtures.TEXT]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.ask())
        self.assertNotEqual(subprocess.run(cmd+["--cue", "Zeiger"], capture_output=True).returncode, 0)
        self.assertEqual(before, [p.read_bytes() for p in files])
