import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_syntax_review as fixtures
from ai_core import DATA
from knowledge import learning_core, role_check

TEXT = "Die Maus benutzt der Grafiker."


class CheckTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ReviewTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.f
        self.add("3", "Die Maus bewegt den Zeiger.", "Der Zeiger folgt der Maus.")
        self.add("1", "Die Maus sitzt im Schrank.", "Hinter dem Schrank lebt die Maus.")
        self.save()

    def save(self):
        self.f.review(["1", "1", "fixture", "ja"])

    def add(self, index, *texts):
        core = self.engine.core
        items = [dict(core.events[index], id=str(len(core.events)+i), sentence=text)
                 for i, text in enumerate(texts)]
        self.engine.core = learning_core.transact(self.engine.path, items)[0]

    def ask(self, cue=None, text=TEXT):
        args = SimpleNamespace(word="Maus", sentence=text, expected=None, cue=cue)
        return role_check.run(self.engine.path, self.f.db, args)

    def test_sensitive(self):
        r = self.ask()
        self.assertEqual(r["v12_suggestion"]["glosses"], ["device"])
        self.assertEqual(r["reason"], "partner_sensitive")
        self.assertIsNone(r["suggestion"])
        self.assertEqual([x["sufficient"] for x in r["omissions"]], [False, False])

    def test_agreement(self):
        r = self.ask("Zeiger")
        self.assertEqual(r["suggestion"]["glosses"], ["device"])
        self.assertEqual(r["cue_evidence"]["contexts"], 2)
        self.assertFalse(r["role_counts_stable"])
        self.assertFalse(r["activated"])

    def test_opposition(self):
        r = self.ask("Schrank")
        self.assertEqual(r["reason"], "opposing_cue")
        self.assertIsNone(r["suggestion"])

    def test_reverse_evidence(self):
        r = self.ask("Zeiger", "Der Hund jagt die Maus.")
        self.assertEqual(r["reason"], "opposing_cue")

    def test_abstention(self):
        for text in ["Der Grafiker benutzt keine Maus.", "Die Katze jagt eine Maus."]:
            r = self.ask("Zeiger", text)
            self.assertEqual(r["reason"], "v12_abstained")
            self.assertIsNone(r["suggestion"])

    def test_exclusions(self):
        for term in ["Maus", "benutzt", "eine", "zwei Wörter"]:
            with self.assertRaises(ValueError):
                self.ask(term)
        self.assertEqual(self.ask("Unbekannt")["reason"], "no_exclusive_cue")
        self.assertEqual(self.ask("Informatiker")["cue_evidence"]["contexts"], 0)

    def test_single(self):
        self.assertEqual(self.ask("folgt")["reason"], "insufficient_extra_contexts")

    def test_shared(self):
        self.add("1", "Die Maus frisst den Zeiger.")
        self.save()
        self.assertEqual(self.ask("Zeiger")["reason"], "no_exclusive_cue")

    def test_stable(self):
        self.add("3", "Der Hund benutzt die Maus.")
        self.save()
        r = self.ask()
        self.assertEqual(r["reason"], "role_counts_stable")
        self.assertEqual(len(r["omissions"]), 3)

    def test_duplicate_partner(self):
        self.add("3", "Der Informatiker benutzt eine Maus.")
        self.save()
        self.assertEqual(len(self.ask()["omissions"]), 2)

    def test_cli(self):
        files = self.f.db, self.engine.path, self.f.store
        before = [p.read_bytes() for p in files]
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "contrast", "--word", "Maus", "--sentence", TEXT, "--cue", "Zeiger"]
        self.assertNotEqual(subprocess.run(cmd, capture_output=True).returncode, 0)
        self.assertEqual(json.loads(subprocess.check_output(cmd+["--role-check"])), self.ask("Zeiger"))
        self.assertEqual(before, [p.read_bytes() for p in files])
